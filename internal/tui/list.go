package tui

import (
	"context"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/paginator"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/hamstah/beans/internal/ui"
	"github.com/hamstah/beans/pkg/bean"
	"github.com/hamstah/beans/pkg/beancore"
	"github.com/hamstah/beans/pkg/beangraph"
	"github.com/hamstah/beans/pkg/config"
)

type planningMode int

const (
	treeMode planningMode = iota
	backlogMode
	boardMode
	modeCount
)

var modeNames = [modeCount]string{"Tree", "Backlog", "Board"}
var laneStatuses = [modeCount][]string{{""}, {"todo", "draft"}, {"todo", "in-progress", "completed"}}

type lane struct {
	rows      []laneRow
	control   list.Model
	roots     []*ui.TreeNode
	page      []string
	pageStart int
	idWidth   int
	hasTags   bool
	active    bool
	cols      ui.ResponsiveColumns
}

type listModel struct {
	filterMode    filterMode
	links         map[string]*relations
	resolver      *beangraph.CoreResolver
	config        *config.Config
	all           []*bean.Bean
	byID          map[string]*bean.Bean
	children      map[string][]*bean.Bean
	focusID       string
	mode          planningMode
	lanes         []lane
	column        int
	selectedBeans map[string]bool
	collapsed     [modeCount]map[string]bool
	showArchived  bool
	tagFilter     string
	filter        textinput.Model
	beforeFilter  string
	statusMessage string
}

func newListModel(resolver *beangraph.CoreResolver, cfg *config.Config) listModel {
	filter := textinput.New()
	filter.Prompt = "/ "
	filter.Placeholder = "Title, ID, type, status or tag"
	styleFilter(&filter)
	return listModel{resolver: resolver, config: cfg, selectedBeans: make(map[string]bool), filter: filter}
}

func styleFilter(filter *textinput.Model) {
	styles := filter.Styles()
	styles.Focused.Prompt = listTitleStyle
	filter.SetStyles(styles)
}

func isArchived(b *bean.Bean) bool {
	return strings.HasPrefix(filepath.ToSlash(b.Path), beancore.ArchiveDir+"/")
}

func (m *listModel) current() *bean.Bean {
	if len(m.lanes) == 0 {
		return nil
	}
	l := &m.lanes[m.column]
	if len(l.rows) == 0 {
		return nil
	}
	return l.rows[l.control.Index()].Bean
}

func (m *listModel) currentID() string {
	if b := m.current(); b != nil {
		return b.ID
	}
	return ""
}

func (m *listModel) filtered() bool {
	return m.filterMode != 0 || m.tagFilter != "" || m.filter.Value() != ""
}

func matchesText(b *bean.Bean, query string) bool {
	if query == "" {
		return true
	}
	for _, field := range []string{b.Title, b.ID, b.Status, b.Type} {
		if strings.Contains(strings.ToLower(field), query) {
			return true
		}
	}
	for _, tag := range b.Tags {
		if strings.Contains(strings.ToLower(tag), query) {
			return true
		}
	}
	return false
}

// Reload only on store changes. Typing in the filter uses the same sorted snapshot.
func (m *listModel) reload(id string) error {
	beans, err := m.resolver.Beans(context.Background(), nil)
	if err != nil {
		return err
	}
	m.all = beans
	m.indexBeans()
	m.indexRelations()
	m.rebuild(id)
	return nil
}

func (m *listModel) rebuild(id string) {
	statuses := laneStatuses[m.mode]
	if len(m.lanes) != len(statuses) {
		m.lanes = make([]lane, len(statuses))
		for i := range m.lanes {
			m.lanes[i].control = newLaneList()
		}
	}
	for i := range m.lanes {
		m.lanes[i].rows = nil
	}
	m.column = min(m.column, len(statuses)-1)
	query := strings.ToLower(strings.TrimSpace(m.filter.Value()))
	subtree := m.subtree()
	var visible, matched []*bean.Bean
	for _, b := range m.all {
		if subtree != nil && !subtree[b.ID] {
			continue
		}
		if !m.showArchived && isArchived(b) {
			continue
		}
		match := (m.tagFilter == "" || b.HasTag(m.tagFilter)) && matchesText(b, query) && m.matchesFilter(b)
		if m.mode == boardMode {
			if i := slices.Index(statuses, b.Status); i >= 0 && match {
				m.lanes[i].rows = append(m.lanes[i].rows, laneRow{TreeNode: &ui.TreeNode{Bean: b, Matched: true}})
			}
			continue
		}
		visible = append(visible, b)
		if match {
			matched = append(matched, b)
		}
	}
	if m.mode != boardMode {
		sortBeans := func(group []*bean.Bean) {
			if len(group) > 1 {
				bean.SortByStatusPriorityAndType(group, m.config.StatusNames(), m.config.PriorityNames(), m.config.TypeNames())
			}
		}
		roots := ui.BuildTree(matched, visible, sortBeans, nil)
		for i, status := range statuses {
			group := roots
			if m.mode == backlogMode {
				group = nil
				for _, node := range roots {
					if node.Bean.Status == status {
						group = append(group, node)
					}
				}
			}
			m.lanes[i].roots = group
		}
	}
	m.indexLanes(id)
}

// Keep Bubbles' cursor and pagination for all modes. Only the board uses
// the list's renderer; hierarchical lanes are drawn by Lip Gloss trees.
func (m *listModel) indexLanes(id string) {
	var marked map[string]bool
	if len(m.selectedBeans) > 0 {
		marked = make(map[string]bool)
	}
	for i := range m.lanes {
		l := &m.lanes[i]
		cursor := -1
		if m.mode != boardMode {
			cursor = m.indexTree(l, id)
		}
		items := make([]list.Item, len(l.rows))
		for j := range l.rows {
			row := &l.rows[j]
			b := row.Bean
			if m.mode == boardMode {
				items[j] = boardItem{row, m, l}
				if b.ID == id {
					cursor = j
				}
			} else {
				items[j] = row
			}
			if m.selectedBeans[b.ID] {
				marked[b.ID] = true
			}
		}
		if cursor >= 0 {
			m.column = i
		} else {
			cursor = min(l.control.Index(), max(0, len(l.rows)-1))
		}
		l.control.SetItems(items)
		l.control.Select(cursor)
		l.sizeColumns()
	}
	if marked != nil {
		m.selectedBeans = marked
	}
	if m.current() == nil {
		for i := range m.lanes {
			if len(m.lanes[i].rows) != 0 {
				m.column = i
				break
			}
		}
	}
}

func (m *listModel) updateFilter(msg tea.Msg) tea.Cmd {
	old := m.filter.Value()
	var cmd tea.Cmd
	if k, ok := msg.(tea.KeyPressMsg); ok && key.Matches(k, applyKey, cancelKey) {
		if key.Matches(k, cancelKey) {
			m.filter.SetValue(m.beforeFilter)
		}
		m.filter.Blur()
	} else {
		m.filter, cmd = m.filter.Update(msg)
	}
	if old != m.filter.Value() {
		m.rebuild(m.currentID())
	}
	return cmd
}

func (m *listModel) targets() []*bean.Bean {
	if len(m.selectedBeans) == 0 {
		if b := m.current(); b != nil {
			return []*bean.Bean{b}
		}
		return nil
	}
	var result []*bean.Bean
	for _, b := range m.all {
		if m.selectedBeans[b.ID] {
			result = append(result, b)
		}
	}
	return result
}

func (m *listModel) navigate(msg tea.KeyPressMsg) tea.Cmd {
	l := &m.lanes[m.column]
	switch {
	case key.Matches(msg, branchKey, foldKey):
		key := msg.String()
		if m.mode == treeMode || (m.mode == backlogMode && key == "z") {
			m.branchKey(key)
		} else if key == "left" || key == "h" {
			m.column = max(0, m.column-1)
		} else if key == "right" || key == "l" {
			m.column = min(len(m.lanes)-1, m.column+1)
		}
	case key.Matches(msg, markKey):
		if b := m.current(); b != nil {
			if m.selectedBeans[b.ID] {
				delete(m.selectedBeans, b.ID)
			} else {
				m.selectedBeans[b.ID] = true
			}
			l.page = nil
			l.control.CursorDown()
		}
	case key.Matches(msg, clearKey):
		if len(m.selectedBeans) > 0 {
			clear(m.selectedBeans)
			for i := range m.lanes {
				m.lanes[i].page = nil
			}
		} else if m.filtered() {
			m.filter.Reset()
			m.tagFilter = ""
			m.filterMode = 0
			m.rebuild(m.currentID())
		} else if m.focusID != "" {
			m.focusBranch()
		}
	default:
		var cmd tea.Cmd
		l.control, cmd = l.control.Update(msg)
		return cmd
	}
	return nil
}

// Filtering is shared across columns so that matches retain their ancestors.
func newLaneList() list.Model {
	l := list.New(nil, list.NewDefaultDelegate(), 1, 1)
	l.SetShowTitle(false)
	l.SetShowStatusBar(false)
	l.SetShowPagination(false)
	l.SetShowHelp(false)
	l.SetFilteringEnabled(false)
	l.DisableQuitKeybindings()
	l.SetStatusBarItemName("bean", "beans")
	l.Styles.NoItems = helpStyle.PaddingLeft(2)
	l.Paginator.Type = paginator.Arabic
	l.KeyMap.NextPage.SetKeys("pgdown", "ctrl+f")
	l.KeyMap.PrevPage.SetKeys("pgup", "ctrl+b")
	return l
}

type boardItem struct {
	*laneRow
	owner *listModel
	lane  *lane
}

func (item boardItem) Title() string { return item.owner.beanTitle(item.Bean) }

func (m *listModel) beanTitle(b *bean.Bean) string {
	title := detailLine(b.Title)
	if badges := m.links[b.ID].badges(); badges != "" {
		title = badges + "  " + title
	}
	if isArchived(b) {
		title = "[archived] " + title
	}
	if m.selectedBeans[b.ID] {
		title = "✓ " + title
	}
	return title
}

func (item boardItem) Description() string {
	b := item.Bean
	colors := item.owner.config.GetBeanColors(b.Status, b.Type, b.Priority)
	prefix := b.ID + " · "
	if symbol := ui.RenderPrioritySymbol(b.Priority, colors.PriorityColor); symbol != "" {
		prefix = symbol + " " + prefix
	}
	// The list delegate reserves two cells for the selection gutter.
	available := item.lane.control.Width() - 2 - lipgloss.Width(prefix)
	return prefix + ui.RenderTypeText(typeLabel(b.Type, available >= lipgloss.Width(b.Type)+2), colors.TypeColor)
}

func selectedRowStyle(width int) lipgloss.Style {
	// Nested field colors end with an ANSI reset that also clears the row background.
	return lipgloss.NewStyle().Transform(ansi.Strip).
		Border(lipgloss.ThickBorder(), false, false, false, true).
		BorderForeground(accent).PaddingLeft(1).Width(width).Background(selection)
}

func laneDelegate(board, active bool, width, height int) list.DefaultDelegate {
	d := list.NewDefaultDelegate()
	d.ShowDescription = board
	if !board || height < 9 {
		d.SetSpacing(0)
	}
	d.Styles.NormalTitle = lipgloss.NewStyle().PaddingLeft(2)
	d.Styles.NormalDesc = helpStyle.PaddingLeft(2)
	d.Styles.SelectedTitle = d.Styles.NormalTitle
	d.Styles.SelectedDesc = d.Styles.NormalDesc
	if active && board {
		s := selectedRowStyle(width)
		d.Styles.SelectedTitle = s.Foreground(ink).Bold(true)
		d.Styles.SelectedDesc = s.Foreground(accent)
	}
	return d
}

func (m *listModel) singleLane(width int) bool {
	return len(m.lanes) > 1 && (width+1)/len(m.lanes) < 24
}

func (l *lane) sizeColumns() {
	// Account for the widest ID and its tree indentation, even when folded.
	l.cols = ui.CalculateResponsiveColumns(l.control.Width()-l.idWidth+ui.ColWidthID, l.hasTags)
}

func (m *listModel) resize(width, height int) {
	n := len(m.lanes)
	if m.singleLane(width) {
		n = 1
	}
	innerHeight := max(1, height-3) // borders and lane heading
	if height >= 12 {
		innerHeight--
	}
	for i := range m.lanes {
		l := &m.lanes[i]
		w := (width+1)/n - 3 // gutter and borders
		if i == n-1 || n == 1 {
			w += (width + 1) % n
		}
		w = max(3, w)
		active := i == m.column
		if l.control.Width() == w && l.control.Height() == innerHeight && active == l.active {
			continue
		}
		l.active = active
		l.page = nil
		l.control.SetDelegate(laneDelegate(m.mode == boardMode, active, w, innerHeight))
		l.control.SetSize(w, innerHeight)
		l.sizeColumns()
	}
}

func (m *listModel) header(width int) string {
	if m.filter.Focused() {
		return ansi.Truncate(m.filter.View(), width, "…")
	}
	var extra string
	if m.singleLane(width) {
		extra = fmt.Sprintf("  ‹ %d/%d ›", m.column+1, len(m.lanes))
	}
	if m.showArchived {
		extra += "  + archive"
	}
	if m.focusID != "" {
		extra += "  ↳ " + m.focusID
	}
	if label := m.filterLabel(); label != "" {
		extra += "  " + label
	}
	if m.tagFilter != "" {
		extra += "  #" + m.tagFilter
	}
	if m.filter.Value() != "" {
		extra += "  /" + m.filter.Value()
	}
	var tabs []string
	for i, name := range modeNames {
		active := planningMode(i) == m.mode
		if !active && width-lipgloss.Width(extra) < 32 {
			continue
		}
		style := helpStyle.Padding(0, 1)
		if active {
			style = detailTitleStyle
		}
		tabs = append(tabs, style.Render(fmt.Sprintf("%d %s", i+1, name)))
	}
	return ansi.Truncate(strings.Join(tabs, " ")+helpKeyStyle.Render(extra), width, "…")
}

var laneLabels = map[string]string{"": "Beans", "todo": "Todo", "draft": "Draft", "in-progress": "In Progress", "completed": "Completed"}

func (m *listModel) view(width, height int, focused bool) (string, string) {
	parts := make([]string, 0, len(m.lanes)*2-1)
	for i := range m.lanes {
		l := &m.lanes[i]
		if !l.active && m.singleLane(width) {
			continue
		}
		if len(parts) > 0 {
			parts = append(parts, " ")
		}
		status := laneStatuses[m.mode][i]
		count := len(l.rows)
		if m.mode == backlogMode {
			count = len(l.roots)
		}
		w := l.control.Width()
		label := fmt.Sprintf(" ● %s (%d)", laneLabels[status], count)
		heading := statusStyles[status].Bold(true).Render(ansi.Truncate(label, w, "…"))
		if p := &l.control.Paginator; p.TotalPages > 1 {
			page := p.View() + " "
			if gap := w - lipgloss.Width(heading) - len(page); gap > 0 {
				heading += strings.Repeat(" ", gap) + helpStyle.Render(page)
			}
		}
		if height >= 12 {
			heading += "\n"
		}
		frame := panelFrame(focused && l.active).Width(w + 2).Height(height).MaxHeight(height)
		parts = append(parts, frame.Render(heading+"\n"+m.laneView(l)))
	}
	return m.header(width), lipgloss.JoinHorizontal(lipgloss.Top, parts...)
}

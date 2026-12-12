package tui

import (
	"context"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/hmans/beans/internal/ui"
	"github.com/hmans/beans/pkg/bean"
	"github.com/hmans/beans/pkg/beancore"
	"github.com/hmans/beans/pkg/beangraph"
	"github.com/hmans/beans/pkg/config"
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
	rows    []ui.FlatItem
	cursor  int
	roots   int
	idWidth int
	hasTags bool
}

type listModel struct {
	resolver      *beangraph.CoreResolver
	config        *config.Config
	all           []*bean.Bean
	mode          planningMode
	lanes         []lane
	column        int
	selectedBeans map[string]bool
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
	filter.PromptStyle = listTitleStyle
	return listModel{resolver: resolver, config: cfg, selectedBeans: make(map[string]bool), filter: filter}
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
	return l.rows[l.cursor].Bean
}

func (m *listModel) currentID() string {
	if b := m.current(); b != nil {
		return b.ID
	}
	return ""
}

func (m *listModel) filtered() bool { return m.tagFilter != "" || m.filter.Value() != "" }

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
	m.rebuild(id)
	return nil
}

func (m *listModel) rebuild(id string) {
	statuses := laneStatuses[m.mode]
	prev := m.lanes
	m.lanes = make([]lane, len(statuses))
	m.column = min(m.column, len(statuses)-1)
	query := strings.ToLower(strings.TrimSpace(m.filter.Value()))
	var visible, matched []*bean.Bean
	for _, b := range m.all {
		if !m.showArchived && isArchived(b) {
			continue
		}
		match := (m.tagFilter == "" || b.HasTag(m.tagFilter)) && matchesText(b, query)
		if m.mode == boardMode {
			if i := slices.Index(statuses, b.Status); i >= 0 && match {
				m.lanes[i].rows = append(m.lanes[i].rows, ui.FlatItem{Bean: b, Matched: true})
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
			m.lanes[i].roots = len(group)
			m.lanes[i].rows = ui.FlattenTree(group)
		}
	}
	var marked map[string]bool
	if len(m.selectedBeans) > 0 {
		marked = make(map[string]bool)
	}
	for i := range m.lanes {
		l := &m.lanes[i]
		if i < len(prev) {
			l.cursor = min(prev[i].cursor, max(0, len(l.rows)-1))
		}
		for j := range l.rows {
			row := &l.rows[j]
			b := row.Bean
			if b.ID == id {
				m.column, l.cursor = i, j
			}
			if m.selectedBeans[b.ID] {
				marked[b.ID] = true
			}
			if b.Parent != "" && m.mode != boardMode {
				row.ImplicitStatus, _ = m.resolver.Core.ImplicitStatus(b.ID)
			}
			l.idWidth = max(l.idWidth, len(b.ID)+row.Depth*3+1)
			l.hasTags = l.hasTags || len(b.Tags) > 0
		}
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
	if key, ok := msg.(tea.KeyMsg); ok && (key.Type == tea.KeyEnter || key.Type == tea.KeyEsc) {
		if key.Type == tea.KeyEsc {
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

func (m *listModel) navigate(key string, height int) {
	l := &m.lanes[m.column]
	switch key {
	case "left", "h":
		m.column = max(0, m.column-1)
	case "right", "l":
		m.column = min(len(m.lanes)-1, m.column+1)
	case "k", "up":
		l.cursor--
	case " ":
		if b := m.current(); b != nil {
			if m.selectedBeans[b.ID] {
				delete(m.selectedBeans, b.ID)
			} else {
				m.selectedBeans[b.ID] = true
			}
			l.cursor++
		}
	case "j", "down":
		l.cursor++
	case "pgdown", "ctrl+f":
		l.cursor += m.pageSize(height)
	case "pgup", "ctrl+b":
		l.cursor -= m.pageSize(height)
	case "home", "g":
		l.cursor = 0
	case "end", "G":
		l.cursor = len(l.rows) - 1
	case "esc", "backspace":
		if len(m.selectedBeans) > 0 {
			clear(m.selectedBeans)
		} else if m.filtered() {
			m.filter.Reset()
			m.tagFilter = ""
			m.rebuild(m.currentID())
		}
	}
	l.cursor = max(0, min(l.cursor, len(l.rows)-1))
}

func (m *listModel) pageSize(height int) int {
	rows := max(1, height-3) // two borders and the lane title
	if m.mode == boardMode {
		return max(1, rows/2)
	}
	return rows
}

func (m *listModel) view(width, height int) (string, string) {
	header := fmt.Sprintf("%d %s", m.mode+1, modeNames[m.mode])
	if m.showArchived {
		header += " + archive"
	}
	if m.tagFilter != "" {
		header += "  #" + m.tagFilter
	}
	if m.filter.Focused() {
		header = m.filter.View()
	} else if m.filter.Value() != "" {
		header += "  /" + m.filter.Value()
	}
	if len(m.lanes) > 1 && width/len(m.lanes) < 23 {
		header += fmt.Sprintf("  ‹ %d/%d ›", m.column+1, len(m.lanes))
		return listTitleStyle.Render(ansi.Truncate(header, width, "…")), m.renderLane(m.column, width, height)
	}
	parts := make([]string, 0, len(m.lanes))
	for i := range m.lanes {
		w := width / len(m.lanes)
		if i == len(m.lanes)-1 {
			w = width - i*w
		}
		parts = append(parts, m.renderLane(i, w, height))
	}
	return listTitleStyle.Render(ansi.Truncate(header, width, "…")), lipgloss.JoinHorizontal(lipgloss.Top, parts...)
}

func (m *listModel) renderLane(i, width, height int) string {
	l := &m.lanes[i]
	active := i == m.column
	color := ui.ColorMuted
	if active {
		color = ui.ColorPrimary
	}
	inner := max(1, width-2)
	border := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(color).Width(inner).Height(height - 2).MaxHeight(height)
	status := laneStatuses[m.mode][i]
	count := len(l.rows)
	if m.mode == backlogMode {
		count = l.roots
	}
	label := map[string]string{"": "Beans", "todo": "Todo", "draft": "Draft", "in-progress": "In Progress", "completed": "Completed"}[status]
	var content strings.Builder
	content.WriteString(lipgloss.NewStyle().Foreground(color).Bold(active).Render(ansi.Truncate(fmt.Sprintf(" %s (%d)", label, count), inner, "…")))
	if len(l.rows) == 0 {
		content.WriteString("\n" + ui.Muted.Render(ansi.Truncate(" No beans", inner, "…")))
	}
	page := m.pageSize(height)
	start := max(0, min(l.cursor-page/2, len(l.rows)-page))
	cols := ui.CalculateResponsiveColumns(inner, l.hasTags)
	for j := start; j < min(len(l.rows), start+page); j++ {
		row := l.rows[j]
		b := row.Bean
		colors := m.config.GetBeanColors(b.Status, b.Type, b.Priority)
		selected := active && l.cursor == j
		title := strings.ReplaceAll(b.Title, "\n", " ")
		if isArchived(b) {
			title = "[archived] " + title
		}
		content.WriteByte('\n')
		if m.mode == boardMode {
			cursor := " "
			if selected {
				cursor = "▌"
				title = listTitleStyle.Render(title)
			}
			id := ui.ID.Render(b.ID)
			if m.selectedBeans[b.ID] {
				id = lipgloss.NewStyle().Foreground(ui.ColorWarning).Render("*" + b.ID)
			}
			content.WriteString(ansi.Truncate(cursor+title, inner, "…"))
			content.WriteByte('\n')
			content.WriteString(ansi.Truncate(" "+id+" "+ui.RenderTypeText(b.Type, colors.TypeColor)+" "+ui.RenderPrioritySymbol(b.Priority, colors.PriorityColor), inner, "…"))
			continue
		}
		titleWidth := 0
		if cols.ShowTags {
			titleWidth = max(1, inner-l.idWidth-24-cols.Tags-5)
		}
		line := ui.RenderBeanRow(b.ID, b.Status, b.Type, title, ui.BeanRowConfig{
			StatusColor: colors.StatusColor, TypeColor: colors.TypeColor, PriorityColor: colors.PriorityColor, Priority: b.Priority, IsArchive: colors.IsArchive,
			ShowCursor: true, IsSelected: selected, IsMarked: m.selectedBeans[b.ID], TreePrefix: row.TreePrefix, Dimmed: !row.Matched,
			IDColWidth: l.idWidth, UseFullNames: cols.UseFullTypeStatus, ImplicitStatus: row.ImplicitStatus, MaxTitleWidth: titleWidth,
			Tags: b.Tags, ShowTags: cols.ShowTags, TagsColWidth: cols.Tags, MaxTags: cols.MaxTags,
		})
		content.WriteString(ansi.Truncate(line, inner, "…"))
	}
	return border.Render(content.String())
}

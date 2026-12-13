package tui

import (
	"fmt"
	"io"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"

	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/glamour/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/hamstah/beans/internal/ui"
	"github.com/hamstah/beans/pkg/bean"
	"github.com/hamstah/beans/pkg/config"
)

// Keep just the most recent width. A terminal resize shouldn't leave a renderer
// cached for every intermediate size, and the renderer itself is stateful.
type renderedBody struct {
	body, text string
	width      int
	dark       bool
}

var markdownRenderer struct {
	sync.Mutex
	width  int
	term   *glamour.TermRenderer
	dark   bool
	next   int
	recent [16]renderedBody
}

func renderMarkdownBody(body string, width int) string {
	if width < 1 {
		return ""
	}
	if strings.TrimSpace(body) == "" {
		return ui.Muted.Render(ansi.Wrap("No description", width, ""))
	}

	// At very narrow widths Glamour's margins alone can consume the whole line.
	if width < 12 {
		return ansi.Wrap(body, width, "")
	}

	markdownRenderer.Lock()
	defer markdownRenderer.Unlock()
	for i := range markdownRenderer.recent {
		e := &markdownRenderer.recent[i]
		if e.width == width && e.dark == darkBackground && e.body == body {
			return e.text
		}
	}
	if markdownRenderer.width != width || markdownRenderer.dark != darkBackground {
		term, err := glamour.NewTermRenderer(
			glamour.WithStyles(markdownStyle()),
			glamour.WithWordWrap(width),
		)
		if err != nil {
			return ansi.Wrap(body, width, "")
		}
		markdownRenderer.term = term
		markdownRenderer.width = width
		markdownRenderer.dark = darkBackground
	}
	rendered, err := markdownRenderer.term.Render(body)
	if err != nil {
		return ansi.Wrap(body, width, "")
	}
	// Glamour can start a list or code block with a padded blank line.
	// Keep the first content line's indentation, including literal code.
	rendered = strings.TrimRight(rendered, " \t\r\n")
	if first, rest, ok := strings.Cut(rendered, "\n"); ok && strings.TrimSpace(first) == "" {
		rendered = rest
	}
	// Long unbroken strings and code blocks may exceed Glamour's wrap width.
	if lipgloss.Width(rendered) > width {
		rendered = ansi.Hardwrap(rendered, width, true)
	}
	// Bound retained Markdown and terminal escapes even for very large descriptions.
	if len(body)+len(rendered) <= 128<<10 {
		markdownRenderer.recent[markdownRenderer.next] = renderedBody{body, rendered, width, darkBackground}
		markdownRenderer.next = (markdownRenderer.next + 1) % len(markdownRenderer.recent)
	}
	return rendered
}

// markdownReferences returns existing IDs in order of first mention. Resolve
// whole tokens rather than assuming a particular prefix or generated ID length:
// an existing custom ID is just as navigable as a generated one.
func markdownReferences(body string, byID map[string]*bean.Bean) []*bean.Bean {
	var refs []*bean.Bean
	seen := make(map[string]bool)
	for token := range strings.FieldsFuncSeq(body, func(r rune) bool {
		return r != '-' && r != '_' && !unicode.IsLetter(r) && !unicode.IsDigit(r)
	}) {
		if seen[token] {
			continue
		}
		b := byID[token]
		if b == nil {
			// A Markdown link may point at an ID--slug.md file.
			if id, _, ok := strings.Cut(token, "--"); ok && id != "" {
				token = id
				b = byID[id]
			}
		}
		// Bean also accepts unprefixed shorthand. Don't turn ordinary prose
		// into links just because a word matches the suffix of a project ID.
		if b != nil && b.ID == token && !seen[b.ID] {
			seen[b.ID] = true
			refs = append(refs, b)
		}
	}
	return refs
}

// backToListMsg signals navigation back to the list
type backToListMsg struct{}

// resolvedLink represents a link with the target bean resolved
type resolvedLink struct {
	label string
	bean  *bean.Bean
}

func (l resolvedLink) FilterValue() string {
	return l.bean.Title + " " + l.bean.ID + " " + l.label
}

// linkDelegate handles rendering of link list items
type linkDelegate struct {
	cfg  *config.Config
	cols ui.ResponsiveColumns
}

func (d linkDelegate) Height() int                             { return 1 }
func (d linkDelegate) Spacing() int                            { return 0 }
func (d linkDelegate) Update(_ tea.Msg, _ *list.Model) tea.Cmd { return nil }

func (d linkDelegate) Render(w io.Writer, m list.Model, index int, listItem list.Item) {
	link, ok := listItem.(resolvedLink)
	if !ok {
		return
	}

	// Cursor indicator
	cursor := "  "
	if index == m.Index() {
		cursor = ui.Primary.Render("▸ ")
	}

	b := link.bean
	width := m.Width()
	title := detailLine(b.Title)
	label := lipgloss.NewStyle().Width(12).Render(ui.Muted.Render(link.label + ":"))
	if width < 42 {
		if width < 16+len(b.ID) {
			label = ""
		}
		fmt.Fprint(w, ansi.Truncate(cursor+label+typeLabel(b.Type, false)+" "+ui.ID.Render(b.ID)+" "+title, width, "…"))
		return
	}

	colors := d.cfg.GetBeanColors(b.Status, b.Type, b.Priority)
	full := width >= 70
	row := ui.RenderRowWithType(b.ID, b.Status, typeLabel(b.Type, full), title, ui.BeanRowConfig{
		StatusColor:   colors.StatusColor,
		TypeColor:     colors.TypeColor,
		PriorityColor: colors.PriorityColor,
		Priority:      b.Priority,
		IsArchive:     colors.IsArchive,
		UseFullNames:  full,
	})
	if d.cols.ShowTags {
		row += "  " + ui.RenderTagsCompact(b.Tags, d.cols.MaxTags)
	}
	fmt.Fprint(w, ansi.Truncate(cursor+label+detailLine(row), width, "…"))
}

// detailModel displays a single bean's details
type detailModel struct {
	viewport viewport.Model
	bean     *bean.Bean

	config        *config.Config
	width         int
	height        int
	ready         bool
	links         []resolvedLink
	linkSummary   string
	linkList      list.Model
	linksActive   bool
	header        string // empty if metadata is inside the scrollable viewport
	framed        bool
	singlePane    bool
	statusMessage string
}

func newDetailModel(b *bean.Bean, snapshot *listModel, width, height int) detailModel {
	m := detailModel{
		bean:     b,
		config:   snapshot.config,
		viewport: viewport.New(viewport.WithWidth(1), viewport.WithHeight(1)),
	}
	m.links, m.linkSummary = m.resolveAllLinks(snapshot)
	m.linksActive = len(m.links) > 0
	m.linkList = m.createLinkList()
	m.resize(width, height)
	return m
}

func (m detailModel) createLinkList() list.Model {
	items := make([]list.Item, len(m.links))
	for i, link := range m.links {
		items[i] = link
	}
	l := list.New(items, linkDelegate{cfg: m.config}, 1, 2)
	l.Title = "Linked Beans"
	l.SetShowStatusBar(false)
	l.SetShowHelp(false)
	l.SetShowPagination(false)
	l.SetFilteringEnabled(true)

	l.Styles.Title = listTitleStyle
	l.Styles.TitleBar = lipgloss.NewStyle().PaddingLeft(1)
	l.Styles.Filter.Focused.Prompt = listTitleStyle
	l.FilterInput.SetStyles(l.Styles.Filter)
	l.Styles.NoItems = lipgloss.NewStyle()

	return l
}

func (m detailModel) Init() tea.Cmd {
	return nil
}

func (m detailModel) Update(msg tea.Msg) (detailModel, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.resize(msg.Width, msg.Height)
		return m, nil

	case tea.KeyPressMsg:
		// If links list is filtering, let it handle all keys except quit
		if m.linksActive && m.linkList.FilterState() == list.Filtering {
			m.linkList, cmd = m.linkList.Update(msg)
			return m, cmd
		}

		switch msg.String() {
		case "esc", "backspace":
			return m, func() tea.Msg {
				return backToListMsg{}
			}

		case "tab":
			// Toggle focus between links and body
			if len(m.links) > 0 {
				m.linksActive = !m.linksActive
			}
			return m, nil

		case "enter":
			// Navigate to selected link
			if m.linksActive {
				if item, ok := m.linkList.SelectedItem().(resolvedLink); ok {
					targetBean := item.bean
					return m, func() tea.Msg {
						return selectBeanMsg{bean: targetBean}
					}
				}
			}

		case "p":
			// Open parent picker
			return m, func() tea.Msg {
				return openParentPickerMsg{
					beanIDs:       []string{m.bean.ID},
					beanTitle:     m.bean.Title,
					beanTypes:     []string{m.bean.Type},
					currentParent: m.bean.Parent,
				}
			}

		case "s":
			// Open status picker
			return m, func() tea.Msg {
				return openStatusPickerMsg{
					beanIDs:       []string{m.bean.ID},
					beanTitle:     m.bean.Title,
					currentStatus: m.bean.Status,
				}
			}

		case "t":
			// Open type picker
			return m, func() tea.Msg {
				return openTypePickerMsg{
					beanIDs:     []string{m.bean.ID},
					beanTitle:   m.bean.Title,
					currentType: m.bean.Type,
				}
			}

		case "P":
			// Open priority picker
			return m, func() tea.Msg {
				return openPriorityPickerMsg{
					beanIDs:         []string{m.bean.ID},
					beanTitle:       m.bean.Title,
					currentPriority: m.bean.Priority,
				}
			}

		case "b":
			// Open blocking picker
			return m, func() tea.Msg {
				return openBlockingPickerMsg{
					beanID:          m.bean.ID,
					beanTitle:       m.bean.Title,
					currentBlocking: m.bean.Blocking,
				}
			}

		case "e":
			// Open editor for this bean
			return m, func() tea.Msg {
				return openEditorMsg{
					beanID:   m.bean.ID,
					beanPath: m.bean.Path,
				}
			}

		case "y":
			// Copy bean ID to clipboard
			return m, func() tea.Msg {
				return copyBeanIDMsg{ids: []string{m.bean.ID}}
			}
		}
	}

	// Forward updates to the appropriate component
	if m.linksActive && len(m.links) > 0 {
		m.linkList, cmd = m.linkList.Update(msg)
	} else {
		m.viewport, cmd = m.viewport.Update(msg)
	}
	return m, cmd
}

// detailLine keeps titles, link rows and diagnostics on one terminal line.
func detailLine(s string) string {
	return strings.Map(func(r rune) rune {
		switch r {
		case '\n', '\r', '\t':
			return ' '
		}
		return r
	}, s)
}

func (m *detailModel) resize(width, height int) {
	m.width, m.height = width, height
	m.framed = width >= 24 && height >= 14
	frameWidth, frame := 0, 0
	if m.framed {
		frameWidth, frame = panelStyle.Padding(0, 1).GetFrameSize()
	}
	inner := max(1, width-frameWidth)
	available := max(1, height-1) // reserve the last row for the footer
	m.singlePane = len(m.links) > 0 && available < 3
	if len(m.links) > 0 {
		hasTags := slices.ContainsFunc(m.links, func(l resolvedLink) bool { return len(l.bean.Tags) > 0 })
		m.linkList.SetDelegate(linkDelegate{cfg: m.config, cols: ui.CalculateResponsiveColumns(inner-14, hasTags)})
		listHeight := 1 + min(len(m.links), max(1, height/3)) // title and visible links
		m.linkList.SetSize(inner, listHeight)
		m.linkList.FilterInput.SetWidth(max(1, m.linkList.FilterInput.Width()))
		if !m.singlePane {
			available -= listHeight + frame
		}
	}

	// Measure actual wrapped metadata. If pinning it would crowd out the
	// description, keep it accessible at the top of the scrollable content.
	header := m.renderHeader(inner)
	headerHeight := lipgloss.Height(header) + frame
	pinned := available-headerHeight-frame >= 3
	reflow := !m.ready || m.viewport.Width() != inner || pinned != (m.header != "")
	m.header = ""
	if pinned {
		m.header = header
		available -= headerHeight
	}
	m.viewport.SetWidth(inner)
	m.viewport.SetHeight(max(1, available-frame))
	if reflow {
		content := renderMarkdownBody(m.bean.Body, inner)
		if !pinned {
			content = header + "\n\n" + content
		}
		m.viewport.SetContent(content)
	}
	m.viewport.SetYOffset(m.viewport.YOffset())
	m.ready = true
}

func (m detailModel) View() string {
	if !m.ready {
		return "Loading..."
	}
	if m.width < 1 || m.height < 1 {
		return ""
	}

	panel := func(content string, active bool) string {
		if !m.framed {
			return lipgloss.NewStyle().MaxWidth(m.width).Render(content)
		}
		return panelFrame(active).Padding(0, 1).Width(m.width).MaxWidth(m.width).Render(content)
	}

	var sections []string
	if m.header != "" {
		sections = append(sections, panel(m.header, false))
	}
	if len(m.links) > 0 && (!m.singlePane || m.linksActive) {
		links := m.linkList.View()
		if m.height <= 2 {
			title, selected, _ := strings.Cut(links, "\n")
			links = selected
			if m.linkList.FilterState() == list.Filtering {
				links = title
			}
		}
		sections = append(sections, panel(links, m.linksActive))
	}
	if !m.singlePane || !m.linksActive {
		sections = append(sections, panel(m.viewport.View(), !m.linksActive))
	}
	if m.height > 1 {
		sections = append(sections, m.renderFooter())
	} else if m.statusMessage != "" {
		return m.renderFooter()
	}
	return strings.Join(sections, "\n")
}

func (m detailModel) renderFooter() string {
	if m.statusMessage != "" {
		return notice(m.width, m.statusMessage)
	}
	if m.linksActive {
		if m.linkList.SettingFilter() {
			return shortHelp(m.width, filterHints)
		}
		return shortHelp(m.width, linkHints)
	}
	keys := bodyHints
	if len(m.links) > 0 {
		keys = linkedBodyHints
	}
	if m.width < 20 {
		return shortHelp(m.width, keys)
	}
	percent := fmt.Sprintf("%3d%%", int(m.viewport.ScrollPercent()*100))
	return shortHelp(m.width-6, keys) + "  " + helpStyle.Render(percent)
}

func (m detailModel) renderHeader(width int) string {
	b := m.bean
	badges := []string{listTitleStyle.Render(b.ID), beanMetadata(b, width-lipgloss.Width(b.ID)-1)}
	if len(b.Tags) > 0 {
		badges = append(badges, ui.RenderTags(b.Tags))
	}
	title := detailTitleStyle.Render(detailLine(b.Title))
	lines := []string{title, strings.Join(badges, " ")}
	if b.Path != "" {
		lines = append(lines, ui.Path.Render("Path: "+b.Path))
	}
	var dates []string
	if b.CreatedAt != nil {
		dates = append(dates, "Created: "+b.CreatedAt.Format(time.RFC3339))
	}
	if b.UpdatedAt != nil {
		dates = append(dates, "Updated: "+b.UpdatedAt.Format(time.RFC3339))
	}
	if len(dates) > 0 {
		lines = append(lines, ui.Muted.Render(strings.Join(dates, "  ")))
	}

	if m.linkSummary != "" {
		lines = append(lines, ui.Muted.Render(m.linkSummary))
	}
	return ansi.Wrap(strings.Join(lines, "\n"), width, "")
}

func (m detailModel) resolveAllLinks(snapshot *listModel) ([]resolvedLink, string) {
	var links []resolvedLink
	var counts []string
	seen := make(map[string]string)
	add := func(label, category string, targets []*bean.Bean) {
		start := len(links)
		for _, b := range targets {
			// Keep distinct explicit relationships to the same bean, but don't
			// duplicate them when the description also mentions that bean.
			if b.ID == m.bean.ID || seen[b.ID] == label || (label == "Reference" && seen[b.ID] != "") {
				continue
			}
			links = append(links, resolvedLink{label: label, bean: b})
			seen[b.ID] = label
		}
		if n := len(links) - start; n > 0 {
			counts = append(counts, fmt.Sprintf("%s: %d", category, n))
		}
	}

	if r := snapshot.links[m.bean.ID]; r != nil {
		add("Blocked by", "Blocked by", snapshot.targetsByID(r.blockers))
		add("Blocking", "Blocking", snapshot.targetsByID(r.blocks))
	}
	add("Child", "Children", snapshot.children[m.bean.ID])
	if parent := snapshot.byID[m.bean.Parent]; parent != nil {
		add("Parent", "Parent", []*bean.Bean{parent})
	}
	add("Reference", "References", markdownReferences(m.bean.Body, snapshot.byID))
	return links, strings.Join(counts, "  ")
}

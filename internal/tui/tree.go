package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/lipgloss/tree"
	"github.com/charmbracelet/x/ansi"
	"github.com/hmans/beans/internal/ui"
)

// The Bubbles cursor indexes only visible nodes. The hierarchy stays intact
// when a branch is closed, including the fold state of its descendants.
type laneRow struct {
	*ui.TreeNode
	parent int
	after  int // first visible node outside this subtree
	depth  int
	folded bool
}

func (r *laneRow) FilterValue() string { return r.Bean.Title }

const branchWidth = 4 // Lip Gloss rounded enumerator and its right padding

func (m *listModel) indexTree(l *lane, id string) int {
	l.rows = l.rows[:0]
	l.page = nil
	l.idWidth, l.hasTags = 0, false
	selected := -1
	folds := m.collapsed[m.mode]
	if m.filtered() {
		folds = nil
	}
	var visit func([]*ui.TreeNode, int, int, bool)
	visit = func(nodes []*ui.TreeNode, parent, depth int, hidden bool) {
		for _, n := range nodes {
			b := n.Bean
			// Measure even closed branches so folding never shifts the columns.
			l.idWidth = max(l.idWidth, lipgloss.Width(b.ID)+depth*branchWidth+3)
			l.hasTags = l.hasTags || len(b.Tags) > 0
			index := parent
			fold := len(n.Children) > 0 && folds[b.ID]
			if !hidden {
				index = len(l.rows)
				l.rows = append(l.rows, laneRow{TreeNode: n, parent: parent, depth: depth, folded: fold})
			}
			if id == b.ID {
				// Clearing a search can hide the selection under a closed ancestor.
				selected = index
			}
			if len(n.Children) > 0 {
				visit(n.Children, index, depth+1, hidden || fold)
			}
			if !hidden {
				l.rows[index].after = len(l.rows)
			}
		}
	}
	visit(l.roots, -1, 0, false)
	return selected
}

func (m *listModel) branchKey(key string) {
	l := &m.lanes[m.column]
	if len(l.rows) == 0 {
		return
	}
	i := l.control.Index()
	row := &l.rows[i]
	switch key {
	case "left", "h":
		if row.folded || len(row.Children) == 0 || m.filtered() {
			if row.parent >= 0 {
				l.control.Select(row.parent)
			}
			return
		}
	case "right", "l":
		if !row.folded {
			if len(row.Children) > 0 {
				l.control.Select(i + 1)
			}
			return
		}
	case "z":
		if len(row.Children) == 0 || m.filtered() {
			return
		}
	}
	if m.collapsed[m.mode] == nil {
		m.collapsed[m.mode] = make(map[string]bool)
	}
	id := row.Bean.ID
	if row.folded {
		delete(m.collapsed[m.mode], id)
	} else {
		m.collapsed[m.mode][id] = true
	}
	m.indexLanes(id)
}

// Include ancestors above the page and one following sibling below it so
// Lip Gloss can draw the right connectors without rendering every descendant.
func (m *listModel) treeBranch(l *lane, index, start, end int) *tree.Tree {
	row := &l.rows[index]
	root := tree.Root(m.nodeLabel(l, row))
	for child := index + 1; child < row.after; child = l.rows[child].after {
		if l.rows[child].after <= start {
			continue
		}
		if child >= end {
			root.Child(m.nodeLabel(l, &l.rows[child]))
			break
		}
		root.Child(m.treeBranch(l, child, start, end))
	}
	return root
}

func (m *listModel) treePage(l *lane) []string {
	start, end := l.control.Paginator.GetSliceBounds(len(l.rows))
	if l.page != nil && l.pageStart == start {
		return l.page
	}
	l.pageStart = start
	l.page = make([]string, 0, end-start)
	i := start
	for l.rows[i].parent >= 0 {
		i = l.rows[i].parent
	}
	for i < end {
		root := m.treeBranch(l, i, start, end).Enumerator(tree.RoundedEnumerator).EnumeratorStyle(helpStyle.PaddingRight(1))
		lines := strings.Split(root.String(), "\n")
		first := max(i, start)
		offset := l.rows[first].depth
		i = l.rows[i].after
		l.page = append(l.page, lines[offset:offset+min(i, end)-first]...)
	}
	return l.page
}

func (m *listModel) nodeLabel(l *lane, n *laneRow) string {
	b := n.Bean
	disclosure := "  "
	if n.folded {
		disclosure = helpKeyStyle.Render("▸ ")
	} else if len(n.Children) > 0 {
		disclosure = helpKeyStyle.Render("▾ ")
	}
	var implicit string
	if links := m.links[b.ID]; links != nil {
		implicit = links.implicit
	}
	colors := m.config.GetBeanColors(b.Status, b.Type, b.Priority)
	line := ui.RenderRowWithIcon(b.ID, b.Status, b.Type, typeIcons[b.Type], m.beanTitle(b), ui.BeanRowConfig{
		StatusColor: colors.StatusColor, TypeColor: colors.TypeColor, PriorityColor: colors.PriorityColor,
		Priority: b.Priority, IsArchive: colors.IsArchive, IsMarked: m.selectedBeans[b.ID],
		Dimmed: !n.Matched, IDColWidth: l.idWidth - n.depth*branchWidth - 2,
		UseFullNames: l.cols.UseFullTypeStatus, ImplicitStatus: implicit,
	})
	if l.cols.ShowTags && len(b.Tags) > 0 {
		line += "  " + ui.RenderTagsCompact(b.Tags, l.cols.MaxTags)
	}
	return disclosure + detailLine(line)
}

func (m *listModel) laneView(l *lane) string {
	if m.mode == boardMode || len(l.rows) == 0 {
		return l.control.View()
	}
	lines := m.treePage(l)
	w := l.control.Width()
	var content strings.Builder
	for i, line := range lines {
		if i > 0 {
			content.WriteByte('\n')
		}
		line = ansi.Truncate(line, w-2, "…")
		if l.active && l.pageStart+i == l.control.Index() {
			content.WriteString(selectedRowStyle(w).Foreground(ink).Bold(true).Render(line))
		} else {
			content.WriteString("  ")
			content.WriteString(line)
		}
	}
	return content.String()
}

package tui

import (
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/hmans/beans/pkg/bean"
)

var (
	jumpKey       = binding("ctrl+p", "find bean")
	paletteKey    = binding(":", "commands")
	subtreeKey    = binding("f", "focus subtree")
	parentJumpKey = binding("-", "jump to parent")
	unfoldKey     = binding("zR", "expand all")
	collapseKey   = binding("zM", "collapse all")
)

func (a *App) palette() tea.Cmd {
	actions := []key.Binding{jumpKey, binding("c", "create or resume"), binding("C", "create child"), binding("E", "edit bean"), editorKey, openKey, subtreeKey, parentJumpKey, unfoldKey, collapseKey, filterKey, tagKey, previewKey, statusKey, typeKey, priorityKey, parentKey, blockingKey, copyKey, archiveKey, archivesKey, binding("1", "tree"), binding("2", "backlog"), binding("3", "board"), helpKey, undoKey, duplicateKey, tagsKey, filtersKey, dependencyKey, checklistKey}
	items := make([]choice, 0, len(actions))
	for _, action := range actions {
		h := action.Help()
		items = append(items, choice{h.Desc + "   " + h.Key, h.Key})
	}
	return a.findChoice("Commands", items, func(shortcut string) tea.Cmd {
		switch shortcut {
		case "ctrl+p":
			return a.findBean()
		case "g t":
			return func() tea.Msg { return openTagPickerMsg{} }
		case "zR", "zM":
			a.list.foldAll(shortcut == "zM")
			a.syncLayout()
			return nil
		}
		k := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(shortcut)}
		if shortcut == "enter" {
			k = tea.KeyMsg{Type: tea.KeyEnter}
		}
		_, cmd := a.Update(k)
		return cmd
	})
}

func (a *App) findBean() tea.Cmd {
	items := make([]choice, 0, len(a.list.all))
	for _, b := range a.list.all {
		if !isArchived(b) || a.list.showArchived {
			items = append(items, choice{b.ID + "  " + detailLine(b.Title), b.ID})
		}
	}
	return a.findChoice("Jump to bean", items, func(id string) tea.Cmd { a.jumpTo(id); return nil })
}

func (a *App) jumpTo(id string) {
	m := &a.list
	b := m.byID[id]
	if b == nil {
		a.notify("Bean not found: " + id)
		return
	}
	for i := range m.lanes {
		for j, row := range m.lanes[i].rows {
			if row.Bean.ID == id {
				m.column = i
				m.lanes[i].control.Select(j)
				a.syncLayout()
				return
			}
		}
	}
	// A filtered or folded branch or a status outside the current lanes can hide the target.
	m.mode = treeMode
	m.filter.Reset()
	m.tagFilter = ""
	m.filterMode = 0
	m.focusID = ""
	if isArchived(b) {
		m.showArchived = true
	}
	for n := 0; b != nil && b.Parent != "" && n < len(m.all); n++ {
		delete(m.collapsed[treeMode], b.Parent)
		b = m.byID[b.Parent]
	}
	m.rebuild(id)
	a.syncLayout()
}

func (m *listModel) focusBranch() {
	id := m.currentID()
	if m.focusID != "" {
		m.focusID = ""
	} else if id != "" {
		m.mode = treeMode
		m.focusID = id
		delete(m.collapsed[treeMode], id)
	}
	m.rebuild(id)
}

func (m *listModel) subtree() map[string]bool {
	if m.focusID == "" {
		return nil
	}
	if root := m.byID[m.focusID]; root == nil || isArchived(root) && !m.showArchived {
		m.focusID = ""
		return nil
	}
	visible := map[string]bool{m.focusID: true}
	queue := []string{m.focusID}
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		for _, child := range m.children[id] {
			if !visible[child.ID] {
				visible[child.ID] = true
				queue = append(queue, child.ID)
			}
		}
	}
	return visible
}

func (m *listModel) indexBeans() {
	m.byID = make(map[string]*bean.Bean, len(m.all))
	m.children = make(map[string][]*bean.Bean)
	for _, b := range m.all {
		m.byID[b.ID] = b
		if b.Parent != "" {
			m.children[b.Parent] = append(m.children[b.Parent], b)
		}
	}
}

func (m *listModel) foldAll(closed bool) {
	if m.mode == boardMode || m.filtered() {
		return
	}
	folds := make(map[string]bool)
	if closed {
		for id := range m.children {
			folds[id] = true
		}
	}
	m.collapsed[m.mode] = folds
	m.indexLanes(m.currentID())
}

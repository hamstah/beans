package tui

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"github.com/atotto/clipboard"
	"github.com/hamstah/beans/pkg/bean"
	"github.com/hamstah/beans/pkg/beangraph/model"
	"github.com/hamstah/beans/pkg/safepath"
)

func (a *App) planningKey(msg tea.KeyPressMsg) tea.Cmd {
	m := &a.list
	b := m.current()
	shortcut := msg.String()
	if a.pendingKey == "z" {
		a.pendingKey = ""
		if shortcut == "R" || shortcut == "M" {
			m.foldAll(shortcut == "M")
			return nil
		}
	}
	if a.pendingKey == "g" {
		a.pendingKey = ""
		switch shortcut {
		case "t":
			return func() tea.Msg { return openTagPickerMsg{} }
		case "g":
			m.lanes[m.column].control.GoToStart()
		}
		return nil
	}
	switch {
	case key.Matches(msg, undoKey):
		a.undoLast()
	case key.Matches(msg, duplicateKey):
		return a.duplicate(b)
	case key.Matches(msg, tagsKey):
		return a.editTags()
	case key.Matches(msg, filtersKey):
		return a.chooseFilter()
	case key.Matches(msg, dependencyKey):
		return a.dependencies()
	case key.Matches(msg, checklistKey):
		return a.checklist()
	case key.Matches(msg, jumpKey):
		return a.findBean()
	case key.Matches(msg, paletteKey):
		return a.palette()
	case key.Matches(msg, subtreeKey):
		m.focusBranch()
	case key.Matches(msg, parentJumpKey):
		if b != nil && b.Parent != "" {
			a.jumpTo(b.Parent)
		}
	case key.Matches(msg, foldKey):
		if !a.preview.focused && m.mode != boardMode {
			m.branchKey(shortcut)
			a.pendingKey = shortcut
		}
	case key.Matches(msg, viewsKey):
		a.saved.Selection[m.mode] = m.currentID()
		m.mode = planningMode(shortcut[0] - '1')
		m.column = 0
		m.lanes = nil
		a.preview.focused = false
		m.rebuild(a.saved.Selection[m.mode])
	case key.Matches(msg, focusKey):
		if a.previewWidth() > 0 && b != nil {
			a.preview.focused = !a.preview.focused
		} else {
			a.notify("No preview available · v toggles preview")
		}
	case key.Matches(msg, previewKey):
		a.saved.HidePreview = a.previewWidth() > 0
		if !a.saved.HidePreview && a.width < TwoColumnMinWidth {
			a.saved.PreviewWidth = max(32, a.width*2/5)
		}
		if !a.saved.HidePreview && a.previewWidth() == 0 {
			a.notify("Widen the terminal to show the preview")
		}
	case key.Matches(msg, resizeKey):
		if w := a.previewWidth(); w > 0 {
			if shortcut == "[" {
				w -= 4
			} else {
				w += 4
			}
			a.saved.PreviewWidth = max(32, w)
			a.saved.PreviewWidth = a.previewWidth()
		}
	case key.Matches(msg, filterKey):
		a.preview.focused = false
		m.beforeFilter = m.filter.Value()
		m.filter.CursorEnd()
		return m.filter.Focus()
	case shortcut == "g":
		a.pendingKey = shortcut
	case key.Matches(msg, archivesKey):
		m.showArchived = !m.showArchived
		m.rebuild(m.currentID())
	case key.Matches(msg, archiveKey):
		a.requestArchive(m.targets())
	case key.Matches(msg, archiveAllKey):
		var targets []*bean.Bean
		for i := range m.lanes {
			for _, row := range m.lanes[i].rows {
				if row.Matched && a.canArchive(row.Bean) {
					targets = append(targets, row.Bean)
				}
			}
		}
		a.requestArchive(targets)
	case key.Matches(msg, reorderKey):
		if b == nil {
			break
		}
		if m.filtered() {
			a.notify("Clear filters to reorder")
			break
		}
		if isArchived(b) {
			a.notify("Archived beans cannot be reordered")
			break
		}
		delta := 1
		if shortcut == "K" {
			delta = -1
		}
		a.report(a.moveBean(b, delta, m.mode == boardMode))
		a.refresh(b.ID)
	case key.Matches(msg, shiftKey):
		if b == nil || m.mode == treeMode {
			break
		}
		if isArchived(b) {
			a.notify("Archived beans cannot be moved")
			break
		}
		if m.mode == backlogMode && b.Parent != "" {
			a.notify("Move the root bean or change the parent first")
			break
		}
		i := m.column + 1
		if shortcut == "H" {
			i = m.column - 1
		}
		if i >= 0 && i < len(m.lanes) {
			status := laneStatuses[m.mode][i]
			order := ""
			a.batch([]string{b.ID}, func(id string) error { return a.updateBean(id, model.UpdateBeanInput{Status: &status, Order: &order}) })
		}
	case shortcut == "c":
		return a.resumeDraft()
	case shortcut == "C":
		return a.createChild(b)
	case key.Matches(msg, editKey):
		if b != nil {
			return a.openForm(b)
		}
	case key.Matches(msg, editorKey):
		if b != nil {
			return a.openEditor(openEditorMsg{b.ID, b.Path})
		}
	case key.Matches(msg, openKey):
		if b != nil {
			return func() tea.Msg { return selectBeanMsg{b} }
		}
	case key.Matches(msg, blockingKey):
		if b != nil {
			return func() tea.Msg {
				return openBlockingPickerMsg{beanID: b.ID, beanTitle: b.Title, currentBlocking: b.Blocking}
			}
		}
	case key.Matches(msg, parentKey, statusKey, typeKey, priorityKey, copyKey):
		targets := m.targets()
		if len(targets) == 0 {
			break
		}
		ids := make([]string, len(targets))
		for i, t := range targets {
			ids[i] = t.ID
		}
		if shortcut == "y" {
			a.copyIDs(ids)
			break
		}
		first := targets[0]
		if len(ids) > 1 {
			first = &bean.Bean{Title: fmt.Sprintf("%d selected beans", len(ids))}
		}
		return func() tea.Msg {
			switch shortcut {
			case "s":
				return openStatusPickerMsg{beanIDs: ids, beanTitle: first.Title, currentStatus: first.Status}
			case "t":
				return openTypePickerMsg{beanIDs: ids, beanTitle: first.Title, currentType: first.Type}
			case "P":
				return openPriorityPickerMsg{beanIDs: ids, beanTitle: first.Title, currentPriority: first.Priority}
			default:
				types := make([]string, len(targets))
				for i, t := range targets {
					types[i] = t.Type
				}
				return openParentPickerMsg{ids, first.Title, types, first.Parent}
			}
		}
	default:
		if a.preview.focused {
			if shortcut == "esc" {
				a.preview.focused = false
				break
			}
			var cmd tea.Cmd
			a.preview.viewport, cmd = a.preview.viewport.Update(msg)
			return cmd
		}
		return m.navigate(msg)
	}
	return nil
}

func (a *App) openForm(b *bean.Bean) tea.Cmd {
	f := newBeanForm(b, a.config, a.width, a.height)
	if b != nil {
		etag, err := a.core.StoredETag(b.ID)
		if err != nil {
			a.report(err)
			return nil
		}
		f.etag = etag
	} else if current := a.list.current(); current != nil && !isArchived(current) {
		f.highlightedID = current.ID
	}
	a.form = f
	a.previousState, a.state = a.state, viewForm
	return a.form.Init()
}

func (a *App) updateBean(id string, input model.UpdateBeanInput) error {
	if input.IfMatch == nil && a.config.Beans.RequireIfMatch {
		etag, err := a.core.StoredETag(id)
		if err != nil {
			return err
		}
		input.IfMatch = &etag
	}
	_, err := a.resolver.UpdateBean(context.Background(), id, input)
	return err
}

func (a *App) apply(ids []string, input model.UpdateBeanInput) {
	a.state = a.previousState
	a.batch(ids, func(id string) error { return a.updateBean(id, input) })
}

// Keep failed selections marked for retry and surface the first actionable error.
func (a *App) batch(ids []string, mutate func(string) error) {
	var first error
	failed := 0
	current := a.list.currentID()
	record := a.beginUndo(ids)
	for _, id := range ids {
		if err := mutate(id); err != nil {
			record.skip(id)
			failed++
			if first == nil {
				first = fmt.Errorf("%s: %w", id, err)
			}
		} else {
			delete(a.list.selectedBeans, id)
		}
	}
	a.finishUndo(record)
	a.refresh(current)
	if failed > 1 {
		first = fmt.Errorf("%d failed · %w", failed, first)
	}
	a.report(first)
}

func (a *App) canArchive(b *bean.Bean) bool {
	return b != nil && !isArchived(b) && a.config.IsArchiveStatus(b.Status)
}

func (a *App) requestArchive(targets []*bean.Bean) {
	if len(targets) == 0 {
		a.notify("No matching beans to archive")
		return
	}
	ids := make([]string, 0, len(targets))
	for _, b := range targets {
		if !a.canArchive(b) {
			a.notify("Select only completed or scrapped beans not already archived")
			return
		}
		ids = append(ids, b.ID)
	}
	a.openArchive(ids)
}

func (a *App) confirmArchive() {
	a.state = a.previousState
	a.batch(a.archiveIDs, func(id string) error {
		b, err := a.resolver.Bean(context.Background(), id)
		if err != nil {
			return err
		}
		if !a.canArchive(b) {
			return fmt.Errorf("no longer eligible to archive")
		}
		_, err = a.resolver.ArchiveBean(context.Background(), id)
		if err == nil && a.state == viewDetail {
			a.state = viewList
			a.history = nil
		}
		return err
	})
	a.archiveIDs = nil
}

func (a *App) copyIDs(ids []string) {
	if err := clipboard.WriteAll(strings.Join(ids, ", ")); err != nil {
		a.report(err)
		return
	}
	if len(ids) == 1 {
		a.notify("Copied " + ids[0])
		return
	}
	a.notify(fmt.Sprintf("Copied %d IDs", len(ids)))
}

func (a *App) openEditor(msg openEditorMsg) tea.Cmd {
	path, err := safepath.SafeJoin(a.core.Root(), msg.beanPath)
	if err != nil {
		a.report(err)
		return nil
	}
	info, err := os.Stat(path)
	if err != nil {
		a.report(err)
		return nil
	}
	a.editingBeanID, a.editingBeanModTime = msg.beanID, info.ModTime()
	a.editorUndo = a.beginUndo([]string{msg.beanID})
	return tea.ExecProcess(exec.Command(getEditor(), path), func(err error) tea.Msg { return editorFinishedMsg{err} })
}

func (a *App) finishEditor(editorErr error) error {
	id := a.editingBeanID
	a.editingBeanID = ""
	if editorErr != nil {
		return fmt.Errorf("editor: %w", editorErr)
	}
	b, err := a.core.Get(id)
	if err != nil {
		return err
	}
	path, err := safepath.SafeJoin(a.core.Root(), b.Path)
	if err != nil {
		return err
	}
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if info.ModTime().Equal(a.editingBeanModTime) {
		return nil
	}
	// Parse just the edited file. A bad edit must not clear the live store.
	version, err := a.core.StoredETag(id)
	if err != nil {
		return err
	}
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	edited, err := bean.Parse(f)
	if err != nil {
		return err
	}
	edited.ID, edited.Path, edited.Slug = b.ID, b.Path, b.Slug
	return a.core.Update(edited, &version)
}

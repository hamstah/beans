package tui

import (
	"context"
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/lipgloss"
)

// Both Huh choice fields support filtering and expose the highlighted option.
type choiceField interface {
	huh.Field
	GetFiltering() bool
	Hovered() (string, bool)
}

type choicePicker struct {
	field   choiceField
	heading string
	rows    int
	result  func() tea.Msg
}

func (a *App) pickOne(title, target, current string, options []huh.Option[string], selected func(string) tea.Msg) tea.Cmd {
	field := huh.NewSelect[string]().Title(title).Options(options...).Value(&current)
	return a.openPicker(field, target, len(options), func() tea.Msg { return selected(current) })
}

func (a *App) pickBlocking(msg openBlockingPickerMsg) tea.Cmd {
	all, err := a.resolver.Beans(context.Background(), nil)
	if err != nil {
		a.report(err)
		return nil
	}
	options := blockingOptions(all, a.config, msg.beanID, msg.currentBlocking)
	if len(options) == 0 {
		a.notify("No other beans to block")
		return nil
	}
	var selected []string
	field := huh.NewMultiSelect[string]().Title("Blocking").Options(options...).Value(&selected)
	return a.openPicker(field, msg.beanTitle, len(options), func() tea.Msg {
		return blockingChanges(msg.beanID, msg.currentBlocking, selected)
	})
}

func (a *App) openPicker(field choiceField, heading string, count int, result func() tea.Msg) tea.Cmd {
	if heading == "" {
		heading = "Beans"
	}
	keys := huh.NewDefaultKeyMap()
	keys.Select.SetFilter.SetKeys("enter", "esc")
	keys.Select.HalfPageDown.SetKeys("ctrl+d", "pgdown")
	keys.Select.HalfPageUp.SetKeys("ctrl+u", "pgup")
	keys.MultiSelect.HalfPageDown = keys.Select.HalfPageDown
	keys.MultiSelect.HalfPageUp = keys.Select.HalfPageUp
	field.WithTheme(formTheme()).WithKeyMap(keys)
	a.picker = choicePicker{field, heading, count + 1, result}
	a.picker.resize(a.width, a.height)
	a.previousState, a.state = a.state, viewPicker
	return field.Focus()
}

func (p *choicePicker) resize(width, height int) {
	w, h := formSize(width, height)
	p.field.WithWidth(w)
	// A fixed height in Huh v1 scrolls the selection to the top, even
	// when there is room for the entire list. Use natural height if it fits.
	if p.rows <= h {
		p.field.WithHeight(0)
		if lipgloss.Height(p.field.View()) <= h {
			p.revealAll()
			return
		}
	}
	p.field.WithHeight(h)
}

// Natural height doesn't clear an old scroll offset (including MultiSelect's
// initial offset for checked items). Huh exposes cursor movement only as keys.
// Re-anchor on resize only for lists that fit in the dialog, never long lists.
func (p *choicePicker) revealAll() {
	current, ok := p.field.Hovered()
	if !ok || p.field.GetFiltering() {
		return
	}
	p.field.Update(tea.KeyMsg{Type: tea.KeyHome})
	for i := 1; i < p.rows; i++ {
		if value, _ := p.field.Hovered(); value == current {
			break
		}
		p.field.Update(tea.KeyMsg{Type: tea.KeyDown})
	}
}

func (a *App) updatePicker(msg tea.Msg) (tea.Model, tea.Cmd) {
	p := &a.picker
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		p.resize(msg.Width, msg.Height)
	case tea.KeyMsg:
		if !p.field.GetFiltering() {
			switch msg.Type {
			case tea.KeyEsc:
				a.picker = choicePicker{}
				return a.Update(closeFormMsg{})
			case tea.KeyEnter:
				p.field.Update(msg)
				result := p.result()
				a.picker = choicePicker{}
				return a.Update(result)
			}
		} else if msg.Type == tea.KeyEsc {
			// Huh's first Esc applies the search, the second clears it.
			p.field.Update(msg)
		} else if _, ok := p.field.Hovered(); !ok {
			// Huh v1 permits moving to index -1 in an empty filtered list.
			switch msg.Type {
			case tea.KeyEnter, tea.KeyUp, tea.KeyDown, tea.KeyCtrlP, tea.KeyCtrlN, tea.KeyCtrlK, tea.KeyCtrlJ, tea.KeyPgDown, tea.KeyCtrlD:
				return a, nil
			}
		}
	}
	_, cmd := p.field.Update(msg)
	return a, cmd
}

func (p choicePicker) view(bg string, width, height int) string {
	w, _ := formSize(width, height)
	hints := pickerHints
	if p.field.GetFiltering() {
		hints = filterHints
	} else if _, multi := p.field.(*huh.MultiSelect[string]); multi {
		hints = blockingHints
	}
	return formModal(bg, p.heading, p.field.View(), shortHelp(w, hints), w, width, height)
}

func (a *App) openArchive(ids []string) {
	target := fmt.Sprintf("%d beans", len(ids))
	if len(ids) == 1 {
		target = ids[0]
	}
	a.archiveIDs = ids
	a.archive = huh.NewConfirm().Title("Archive " + target + "?").Affirmative("Archive").Negative("Cancel")
	keys := huh.NewDefaultKeyMap()
	keys.Confirm.Next.SetKeys("enter")
	keys.Confirm.Prev.SetEnabled(false)
	a.archive.WithTheme(formTheme()).WithKeyMap(keys).Focus()
	a.previousState, a.state = a.state, viewArchive
}

func (a *App) updateArchive(msg tea.KeyMsg) {
	if msg.String() != "esc" && msg.String() != "q" {
		if _, submit := a.archive.Update(msg); submit == nil {
			return
		}
		if a.archive.GetValue().(bool) {
			a.archive = nil
			a.confirmArchive()
			return
		}
	}
	a.state = a.previousState
	a.archive, a.archiveIDs = nil, nil
}

func (a *App) archiveView(bg string) string {
	w, _ := formSize(a.width, a.height)
	field := a.archive.WithWidth(w)
	return formModal(bg, "Confirm archive", field.View(), shortHelp(w, archiveHints), w, a.width, a.height)
}

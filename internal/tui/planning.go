package tui

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/huh"
	"github.com/hmans/beans/internal/ui"
	"github.com/hmans/beans/pkg/bean"
	"github.com/hmans/beans/pkg/beangraph/model"
)

var (
	undoKey       = binding("u", "undo last change")
	duplicateKey  = binding("D", "duplicate")
	tagsKey       = binding("T", "add/remove tags")
	filtersKey    = binding("F", "saved filters")
	dependencyKey = binding("d", "dependency tree")
	checklistKey  = binding("x", "toggle checklist")
)

type textPrompt struct {
	input        *huh.Input
	title, value string
	err          error
	save         func(string) error
}

func (a *App) prompt(title, initial string, onSave func(string) error) tea.Cmd {
	p := &textPrompt{title: title, value: initial, save: onSave}
	p.input = huh.NewInput().Value(&p.value)
	p.input.WithTheme(formTheme()).WithKeyMap(huh.NewDefaultKeyMap())
	a.dialog = p
	return p.input.Focus()
}
func (a *App) updatePrompt(msg tea.Msg) tea.Cmd {
	p := a.dialog
	if k, ok := msg.(tea.KeyMsg); ok {
		switch k.Type {
		case tea.KeyEsc:
			a.dialog = nil
			return nil
		case tea.KeyEnter:
			p.err = p.save(strings.TrimSpace(p.value))
			if p.err == nil {
				a.dialog = nil
			}
			return nil
		}
	}
	_, cmd := p.input.Update(msg)
	return cmd
}
func (p *textPrompt) view(width, height int) string {
	w, _ := formSize(width, height)
	p.input.WithWidth(w)
	footer := shortHelp(w, filterHints)
	if p.err != nil {
		footer = ui.Danger.Render(detailLine(p.err.Error()))
	}
	return formModal("", p.title, p.input.View(), footer, w, width, height)
}

func (a *App) duplicate(b *bean.Bean) tea.Cmd {
	if b == nil {
		return nil
	}
	copyBean := &bean.Bean{Title: "Copy of " + b.Title, Type: b.Type, Status: b.Status, Priority: b.Priority, Parent: b.Parent, Tags: b.Tags, Body: b.Body}
	f := newBeanForm(copyBean, a.config, a.width, a.height)
	f.duplicateBody = &copyBean.Body
	f.initialTags = ""
	f.highlightedID = b.ID
	a.form = f
	a.previousState, a.state = a.state, viewForm
	return f.Init()
}

func (a *App) editTags() tea.Cmd {
	targets := a.list.targets()
	if len(targets) == 0 {
		return nil
	}
	ids := make([]string, len(targets))
	for i, b := range targets {
		ids[i] = b.ID
	}
	return a.prompt(fmt.Sprintf("Tags · %d selected · +add, -remove", len(ids)), "", func(value string) error {
		var add, remove bean.Bean
		for raw := range strings.SplitSeq(value, ",") {
			tag := strings.TrimSpace(raw)
			if tag == "" {
				continue
			}
			op := &add
			if strings.HasPrefix(tag, "-") {
				op = &remove
				tag = tag[1:]
			} else {
				tag = strings.TrimPrefix(tag, "+")
			}
			if err := op.AddTag(tag); err != nil {
				return err
			}
		}
		if len(add.Tags)+len(remove.Tags) == 0 {
			return errors.New("enter a tag to add or remove")
		}
		for _, tag := range add.Tags {
			if slices.Contains(remove.Tags, tag) {
				return fmt.Errorf("cannot add and remove %s", tag)
			}
		}
		a.batch(ids, func(id string) error {
			return a.updateBean(id, model.UpdateBeanInput{AddTags: add.Tags, RemoveTags: remove.Tags})
		})
		return nil
	})
}

func (a *App) dependencies() tea.Cmd {
	m := &a.list
	b := m.current()
	if b == nil {
		return nil
	}
	items := []choice{{b.ID + "  " + detailLine(b.Title), b.ID}}
	// Traverse each direction separately. Repeated links stay navigable but don't expand twice.
	for _, incoming := range []bool{true, false} {
		seen := map[string]bool{b.ID: true}
		var walk func(string, string)
		walk = func(id, prefix string) {
			links := m.links[id]
			ids := links.blocks
			label := "blocks"
			if incoming {
				ids = links.blockers
				label = "blocked by"
			}
			for i, target := range ids {
				edge, next := "├─ ", "│  "
				if i == len(ids)-1 {
					edge, next = "╰─ ", "   "
				}
				child := m.byID[target]
				text := prefix + edge + label + "  " + target + "  " + detailLine(child.Title) + " · " + child.Status
				if seen[target] {
					text += " ↩"
				}
				items = append(items, choice{text, target})
				if !seen[target] {
					seen[target] = true
					walk(target, prefix+next)
				}
			}
		}
		walk(b.ID, "")
		if incoming {
			for p := m.byID[b.Parent]; p != nil && !seen[p.ID]; p = m.byID[p.Parent] {
				seen[p.ID] = true
				if len(m.links[p.ID].blockers) > 0 {
					items = append(items, choice{"Via parent  " + p.ID + "  " + detailLine(p.Title), p.ID})
					walk(p.ID, "  ")
				}
			}
		}
	}
	if len(items) == 1 {
		a.notify("No dependencies")
		return nil
	}
	return a.findChoice("Dependencies · Enter jumps to a bean", items, func(id string) tea.Cmd { a.jumpTo(id); return nil })
}

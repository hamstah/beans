package tui

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/hmans/beans/pkg/bean"
)

func (a *App) createChild(b *bean.Bean) tea.Cmd {
	if b == nil || isArchived(b) {
		a.notify("Select an active parent first")
		return nil
	}
	kind := a.config.GetDefaultType()
	if err := a.core.ValidateParent(&bean.Bean{Type: kind}, b.ID); err != nil {
		kind = "task"
		if err := a.core.ValidateParent(&bean.Bean{Type: kind}, b.ID); err != nil {
			a.report(err)
			return nil
		}
	}
	return a.newDraft(kind, a.config.GetDefaultStatus(), "normal", b.ID, "")
}

func (a *App) newDraft(kind, status, priority, parent, tags string) tea.Cmd {
	f := newBeanForm(&bean.Bean{Type: kind, Status: status, Priority: priority, Parent: parent}, a.config, a.width, a.height)
	f.tags = tags
	f.tagsInput.Value(&f.tags)
	f.highlightedID = parent
	a.previousState, a.state, a.form = a.state, viewForm, f
	return f.Init()
}

func (a *App) resumeDraft() tea.Cmd {
	if a.draft == nil {
		return a.openForm(nil)
	}
	a.form, a.draft = a.draft, nil
	a.previousState, a.state = a.state, viewForm
	a.form.err = nil
	a.form.Update(tea.WindowSizeMsg{Width: a.width, Height: a.height})
	return a.form.model.GetFocusedField().Focus()
}

func (a *App) searchParent() tea.Cmd {
	f := a.form
	all, err := a.resolver.Beans(context.Background(), nil)
	if err != nil {
		f.err = err
		return nil
	}
	options := parentOptions(all, a.config, []string{f.id}, []string{f.kind})
	items := make([]choice, len(options))
	for i, o := range options {
		items[i] = choice{o.Key, o.Value}
	}
	return a.findChoice("Choose a parent", items, func(id string) tea.Cmd {
		f.parent, f.previousParent, f.err = id, "", nil
		f.parentInput.Value(&f.parent)
		if f.options != nil {
			f.options.Update(nil)
		}
		return f.Update(nil)
	})
}

func (a *App) completeTag() bool {
	f := a.form
	if f.model.GetFocusedField() != f.tagsInput {
		return false
	}
	start := strings.LastIndexByte(f.tags, ',') + 1
	prefix := strings.TrimSpace(f.tags[start:])
	if prefix == "" {
		return false
	}
	for _, o := range tagOptions(a.collectTagsWithCounts()) {
		if strings.EqualFold(o.Value, prefix) {
			return false
		}
		if strings.HasPrefix(strings.ToLower(o.Value), strings.ToLower(prefix)) {
			f.tags = strings.TrimSuffix(f.tags, strings.TrimLeft(f.tags[start:], " \t")) + o.Value
			f.tagsInput.Value(&f.tags)
			f.Update(nil)
			return true
		}
	}
	return false
}

type descriptionEditedMsg struct {
	form *beanForm
	text string
	err  error
}

func (f *beanForm) editDescription() tea.Cmd {
	if f.bodyTooLong {
		f.err = errors.New("open the full bean with e to edit a truncated description")
		return nil
	}
	file, err := os.CreateTemp("", "beans-description-*.md")
	if err != nil {
		f.err = err
		return nil
	}
	path := file.Name()
	_, err = file.WriteString(f.body)
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		os.Remove(path)
		f.err = err
		return nil
	}
	return tea.ExecProcess(exec.Command(getEditor(), path), func(err error) tea.Msg {
		defer os.Remove(path)
		var content []byte
		if err == nil {
			content, err = os.ReadFile(path)
		}
		return descriptionEditedMsg{f, string(content), err}
	})
}

func (f *beanForm) applyDescription(msg descriptionEditedMsg) tea.Cmd {
	if msg.err != nil {
		f.err = fmt.Errorf("editor: %w", msg.err)
		return nil
	}
	old := f.body
	f.body = msg.text
	f.description.Value(&f.body)
	f.description.Blur()
	if strings.Count(f.body, "\n") < strings.Count(msg.text, "\n") {
		f.body = old
		f.description.Value(&f.body)
		f.err = errors.New("edited description exceeds the form limit; original retained")
	} else {
		f.err = nil
	}
	if f.writing != nil {
		f.writing.Update(nil)
	}
	cmd := f.model.GetFocusedField().Focus()
	f.Update(nil)
	return cmd
}

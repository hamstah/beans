package tui

import (
	"context"
	"errors"
	"slices"
	"strings"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/hamstah/beans/internal/ui"
	"github.com/hamstah/beans/pkg/bean"
	"github.com/hamstah/beans/pkg/beancore"
	"github.com/hamstah/beans/pkg/beangraph"
	"github.com/hamstah/beans/pkg/beangraph/model"
	"github.com/hamstah/beans/pkg/config"
)

type saveFormMsg struct{ todo, again bool }
type closeFormMsg struct{}

type beanForm struct {
	duplicateBody                 *string
	tagsInput                     *huh.Input
	discard                       bool
	model                         *huh.Form
	first, parentInput            *huh.Input
	description                   *huh.Text
	last, firstOption             huh.Field
	writing, options              *huh.Group
	highlightedID, previousParent string
	width                         int
	paged                         bool

	id, etag, title, kind, status, priority, parent, tags, body string
	initialBody, initialTags                                    string
	bodyTooLong                                                 bool
	err                                                         error
}

func beanChoice(title string, options []huh.Option[string], value *string, optional bool) *huh.Select[string] {
	// Keep unset or legacy metadata intact when editing unrelated fields.
	if *value != "" && !slices.ContainsFunc(options, func(o huh.Option[string]) bool { return o.Value == *value }) {
		options = append(options, huh.NewOption(*value, *value))
	}
	if optional || *value == "" {
		options = append(options, huh.NewOption("None", ""))
	}
	return huh.NewSelect[string]().Title(title).Inline(true).Options(options...).Value(value)
}

func newBeanForm(b *bean.Bean, cfg *config.Config, width, height int) *beanForm {
	f := &beanForm{}
	if b == nil {
		b = &bean.Bean{Type: cfg.GetDefaultType(), Status: cfg.GetDefaultStatus(), Priority: "normal"}
		if b.Type == "" {
			b.Type = "task"
		}
	} else {
		f.id, f.etag = b.ID, b.ETag()
	}
	f.title, f.kind, f.status, f.priority = b.Title, b.Type, b.Status, b.Priority
	f.parent, f.tags, f.body = b.Parent, strings.Join(b.Tags, ", "), b.Body
	f.initialTags = f.tags
	f.first = huh.NewInput().Title("Title").Placeholder("What needs to be done?").Value(&f.title)
	f.description = huh.NewText().Title("Description").Placeholder("Markdown (optional)").ExternalEditor(false).Value(&f.body)
	// Capture the editor's sanitized value, not the original Markdown. A
	// metadata-only edit must preserve tabs and even documents beyond its cap.
	f.description.Blur()
	f.initialBody = f.body
	f.bodyTooLong = strings.Count(f.body, "\n") < strings.Count(b.Body, "\n")

	keys := huh.NewDefaultKeyMap()
	keys.Select.Left.SetKeys("left", "up", "h", "k")
	keys.Select.Right.SetKeys("right", "down", "l", "j", "space")
	keys.Select.Filter.Unbind()
	keys.Select.GotoBottom.Unbind()
	keys.Text.Editor.SetEnabled(false)
	types := huh.NewOptions(cfg.TypeNames()...)
	for i := range types {
		types[i].Key = typeLabel(types[i].Value, true)
	}
	kind := beanChoice("Type", types, &f.kind, false)
	status := beanChoice("Status", huh.NewOptions(cfg.StatusNames()...), &f.status, false)
	priority := beanChoice("Priority", huh.NewOptions(cfg.PriorityNames()...), &f.priority, true)
	f.parentInput = huh.NewInput().Title("Parent").Placeholder("Bean ID (optional)").Value(&f.parent)
	tags := huh.NewInput().Title("Tags").Placeholder("Comma-separated tags").Value(&f.tags)
	f.tagsInput = tags
	f.writing = huh.NewGroup(f.first, f.description)
	f.options = huh.NewGroup(kind, status, priority, f.parentInput, tags)
	f.firstOption, f.last = kind, tags
	f.model = huh.NewForm(f.writing, f.options)
	f.model.WithTheme(formTheme()).WithKeyMap(keys).WithShowHelp(false).WithShowErrors(false)
	f.resize(width, height)
	return f
}

func (f *beanForm) Init() tea.Cmd { return f.model.Init() }

func (f *beanForm) resize(width, height int) {
	w, h := formSize(width, height)
	f.width = w
	if w < 13 {
		f.description.Title("Body")
	} else {
		f.description.Title("Description")
	}

	// The writing group has three label/input lines, the options ten.
	// Use Huh's scrolling single-group view when neither layout fits.
	f.paged = false
	switch {
	case width >= 78 && h >= 10:
		f.width = min(width-10, 98)
		sidebar := max(26, f.width/3)
		// Match the metadata column; longer descriptions scroll in place.
		f.description.Lines(7)
		f.model.WithLayout(huh.LayoutColumns(2)).WithWidth(f.width)
		f.writing.WithWidth(f.width - sidebar)
		f.options.WithWidth(sidebar)
	case h >= 17:
		f.description.Lines(h - 14)
		f.model.WithLayout(huh.LayoutStack).WithWidth(w)
	default:
		f.paged = true
		f.description.Lines(max(1, h-3))
		f.model.WithLayout(huh.LayoutDefault).WithWidth(w)
	}
	f.model.WithHeight(h)
}

func (f *beanForm) Update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		f.resize(msg.Width, msg.Height)
	case tea.KeyPressMsg:
		switch {
		case f.id == "" && msg.String() == "ctrl+n":
			return func() tea.Msg { return saveFormMsg{again: true} }
		case f.id == "" && msg.String() == "ctrl+d":
			f.discard = true
			return func() tea.Msg { return closeFormMsg{} }
		case f.id == "" && key.Matches(msg, todoKey):
			return func() tea.Msg { return saveFormMsg{todo: true} }
		case key.Matches(msg, cancelKey):
			return func() tea.Msg { return closeFormMsg{} }
		case key.Matches(msg, saveKey):
			return func() tea.Msg { return saveFormMsg{} }
		// Use synchronous focus transitions so Tab never submits the draft.
		case msg.String() == "shift+tab":
			if f.model.GetFocusedField() == f.first {
				return f.wrapTo(f.last, f.next)
			}
			return f.prev()
		case key.Matches(msg, applyKey) && f.model.GetFocusedField() == f.description:
			// Huh's textarea limits the newline key to 99 lines, unlike paste.
			_, cmd := f.model.Update(tea.PasteMsg{Content: "\n"})
			return cmd
		case msg.String() == "tab" || key.Matches(msg, applyKey):
			if f.model.GetFocusedField() == f.last {
				return f.wrapTo(f.first, f.prev)
			}
			return f.next()
		}
	}
	_, cmd := f.model.Update(msg)
	return cmd
}

func (f *beanForm) next() tea.Cmd {
	if f.model.GetFocusedField() == f.description {
		f.description.Blur()
		return f.model.NextGroup()
	}
	return f.model.NextField()
}

func (f *beanForm) prev() tea.Cmd {
	if f.model.GetFocusedField() == f.firstOption {
		f.firstOption.Blur()
		return f.model.PrevGroup()
	}
	return f.model.PrevField()
}

func (f *beanForm) wrapTo(target huh.Field, step func() tea.Cmd) tea.Cmd {
	var cmd tea.Cmd
	for f.model.GetFocusedField() != target {
		cmd = step()
	}
	return cmd
}

func (f *beanForm) toggleParent(core *beancore.Core) {
	switch {
	case f.highlightedID == "":
		f.err = errors.New("no bean highlighted")
		return
	case f.parent == f.highlightedID:
		f.parent, f.previousParent = f.previousParent, ""
	default:
		if err := core.ValidateParent(&bean.Bean{Type: f.kind}, f.highlightedID); err != nil {
			f.err = err
			return
		}
		f.previousParent, f.parent = f.parent, f.highlightedID
	}
	f.err = nil
	f.parentInput.Value(&f.parent)
	// Refresh the cached viewport if the metadata group is active.
	f.options.Update(nil)
}

func (f *beanForm) save(r *beangraph.CoreResolver, action saveFormMsg) (*bean.Bean, error) {
	title := strings.TrimSpace(f.title)
	if title == "" {
		return nil, errors.New("title is required")
	}
	parent := strings.TrimSpace(f.parent)
	var tagged bean.Bean
	if f.tags != f.initialTags {
		// An empty (not nil) slice explicitly clears tags on update.
		tagged.Tags = []string{}
		for tag := range strings.SplitSeq(f.tags, ",") {
			if strings.TrimSpace(tag) == "" {
				continue
			}
			if err := tagged.AddTag(tag); err != nil {
				return nil, err
			}
		}
	}
	if f.id == "" {
		body := &f.body
		if f.duplicateBody != nil && f.initialBody == f.body {
			body = f.duplicateBody
		} else if f.bodyTooLong {
			return nil, errors.New("body too long for this form; use the external editor (e)")
		}
		status := f.status
		if action.todo {
			status = "todo"
		}
		return r.CreateBean(context.Background(), model.CreateBeanInput{
			Title: title, Type: &f.kind, Status: &status, Priority: &f.priority,
			Parent: &parent, Tags: tagged.Tags, Body: body,
		})
	}
	input := model.UpdateBeanInput{
		Title: &title, Type: &f.kind, Status: &f.status, Priority: &f.priority,
		Parent: &parent, Tags: tagged.Tags, IfMatch: &f.etag,
	}
	if f.body != f.initialBody {
		if f.bodyTooLong {
			return nil, errors.New("body too long for this form; use the external editor (e)")
		}
		input.Body = &f.body
	}
	return r.UpdateBean(context.Background(), f.id, input)
}

func (f *beanForm) ModalView(bg string, width, height int) string {
	w := f.width
	heading := "New Bean"
	hints := createHints
	if f.id != "" {
		heading = "Edit Bean · " + f.id
		hints = formHints
	} else if f.paged && f.parent != "" {
		heading += " · Parent: " + f.parent
	}
	footer := shortHelp(w, hints)
	if f.bodyTooLong {
		footer = ui.Warning.Render("Body truncated; use the external editor (e) for body edits.")
	}
	if f.err != nil {
		problem := f.err.Error()
		var conflict *beancore.ETagMismatchError
		if errors.As(f.err, &conflict) {
			problem = "Conflict: bean changed. Cancel and reopen to edit the latest version."
		}
		footer = ui.Danger.Render(ansi.Truncate(detailLine(problem), w, "…"))
	}
	content := strings.Trim(f.model.View(), "\n")
	return formModal(bg, heading, content, footer, w, width, height)
}

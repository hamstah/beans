package tui

import (
	"context"
	"errors"
	"slices"
	"strings"

	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/hmans/beans/internal/ui"
	"github.com/hmans/beans/pkg/bean"
	"github.com/hmans/beans/pkg/beancore"
	"github.com/hmans/beans/pkg/beangraph"
	"github.com/hmans/beans/pkg/beangraph/model"
	"github.com/hmans/beans/pkg/config"
)

// beanCreatedMsg is sent when a new bean is created
type beanCreatedMsg struct {
	title string
}

// closeCreateModalMsg is sent when the create modal is cancelled
type closeCreateModalMsg struct{}

// openCreateModalMsg requests opening the create modal
type openCreateModalMsg struct{}

// createModalModel is the model for the create bean modal
type createModalModel struct {
	textInput textinput.Model
	width     int
	height    int
}

func newCreateModalModel(width, height int) createModalModel {
	ti := textinput.New()
	ti.Placeholder = "Enter bean title..."
	ti.CharLimit = 200
	ti.Width = 50
	ti.Focus()
	ti.PromptStyle = lipgloss.NewStyle().Foreground(ui.ColorPrimary)
	ti.TextStyle = lipgloss.NewStyle()
	ti.PlaceholderStyle = lipgloss.NewStyle().Foreground(ui.ColorMuted)
	ti.Prompt = ""

	return createModalModel{
		textInput: ti,
		width:     width,
		height:    height,
	}
}

func (m createModalModel) Init() tea.Cmd {
	return textinput.Blink
}

func (m createModalModel) Update(msg tea.Msg) (createModalModel, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyEnter:
			title := m.textInput.Value()
			if title != "" {
				return m, func() tea.Msg {
					return beanCreatedMsg{title: title}
				}
			}
			// Empty title - just close
			return m, func() tea.Msg {
				return closeCreateModalMsg{}
			}

		case tea.KeyEsc:
			return m, func() tea.Msg {
				return closeCreateModalMsg{}
			}
		}
	}

	m.textInput, cmd = m.textInput.Update(msg)
	return m, cmd
}

func (m createModalModel) View() string {
	if m.width == 0 {
		return "Loading..."
	}

	modalWidth := max(40, min(60, m.width*50/100))

	// Header
	header := lipgloss.NewStyle().Bold(true).Render("Create New Bean")

	// Input field
	inputBox := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(ui.ColorMuted).
		Padding(0, 1).
		Width(modalWidth - 6).
		Render(m.textInput.View())

	// Help text
	help := helpKeyStyle.Render("enter") + " " + helpStyle.Render("create") + "  " +
		helpKeyStyle.Render("esc") + " " + helpStyle.Render("cancel")

	// Assemble content
	content := header + "\n\n" + inputBox + "\n\n" + help

	// Border style
	border := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(ui.ColorPrimary).
		Padding(1, 2).
		Width(modalWidth)

	return border.Render(content)
}

// ModalView returns the modal rendered as a centered overlay
func (m createModalModel) ModalView(bgView string, fullWidth, fullHeight int) string {
	modal := m.View()
	return overlayModal(bgView, modal, fullWidth, fullHeight)
}

type saveFormMsg struct{}
type closeFormMsg struct{}

const (
	formTitle = iota
	formType
	formStatus
	formPriority
	formParent
	formTags
	formBody
)

var formLabels = [...]string{"Title", "Type", "Status", "Priority", "Parent", "Tags", "Body"}

type formField struct {
	input   *textinput.Model
	options []string
	choice  string
}

func formInput(value, placeholder string) formField {
	input := textinput.New()
	input.Prompt = ""
	input.Placeholder = placeholder
	input.PlaceholderStyle = ui.Muted
	input.SetValue(value)
	return formField{input: &input}
}

type beanForm struct {
	id, etag    string
	fields      [formBody]formField
	body        textarea.Model
	initialBody string
	bodyTooLong bool
	initialTags string
	focus       int
	err         error

	frame      lipgloss.Style
	width      int
	height     int
	labelWidth int
	rows       int
}

func newBeanForm(b *bean.Bean, cfg *config.Config, width, height int) beanForm {
	f := beanForm{body: textarea.New()}
	if b == nil {
		b = &bean.Bean{Type: cfg.GetDefaultType(), Status: cfg.GetDefaultStatus(), Priority: "normal"}
		if b.Type == "" {
			b.Type = "task"
		}
	} else {
		// Capture the original version before the watcher can replace the bean.
		f.id, f.etag = b.ID, b.ETag()
	}
	f.fields[formTitle] = formInput(b.Title, "What needs to be done?")
	f.fields[formType] = formField{options: cfg.TypeNames(), choice: b.Type}
	f.fields[formStatus] = formField{options: cfg.StatusNames(), choice: b.Status}
	f.fields[formPriority] = formField{options: append(cfg.PriorityNames(), ""), choice: b.Priority}
	f.fields[formParent] = formInput(b.Parent, "Bean ID (optional)")
	f.initialTags = strings.Join(b.Tags, ", ")
	f.fields[formTags] = formInput(f.initialTags, "Comma-separated tags")
	f.fields[formTitle].input.Focus()

	f.body.Prompt = ""
	f.body.ShowLineNumbers = false
	f.body.MaxHeight = 0
	f.body.Placeholder = "Markdown (optional)"
	if b.Body != "" {
		f.body.SetValue(b.Body)
		// Bubbles expands tabs and sanitizes control characters. Don't rewrite
		// untouched Markdown when editing metadata.
		f.initialBody = f.body.Value()
		// Bubbles v1 caps pasted lines even with MaxHeight disabled. Never
		// replace a longer document with just the portion that fit.
		f.bodyTooLong = f.body.LineCount() <= strings.Count(b.Body, "\n")
	}
	f.resize(width, height)
	return f
}

func (f beanForm) Init() tea.Cmd { return textinput.Blink }

func (f *beanForm) resize(width, height int) {
	f.frame = lipgloss.NewStyle()
	if width >= 28 && height >= 8 {
		f.frame = f.frame.Border(lipgloss.RoundedBorder()).BorderForeground(ui.ColorPrimary).Padding(0, 1)
	}
	f.width = max(1, min(76, width-f.frame.GetHorizontalFrameSize()))
	f.height = max(1, min(22, height-f.frame.GetVerticalFrameSize()))
	f.labelWidth = min(11, f.width/2)
	f.rows = max(1, f.height-2) // heading and shortcuts
	if f.height >= 13 {
		f.rows -= 2 // space below heading and above shortcuts
	}
	for _, field := range f.fields {
		if input := field.input; input != nil {
			input.Width = max(1, f.width-f.labelWidth-1) // leave room for the cursor
			// Recompute the horizontal viewport even for a cursor mid-line.
			position := input.Position()
			input.CursorEnd()
			input.SetCursor(position)
		}
	}
	f.body.SetWidth(max(2, f.width-f.labelWidth))
	f.body.SetHeight(min(f.rows, max(3, f.rows-formBody)))
}

func (f *beanForm) moveFocus(delta int) tea.Cmd {
	if f.focus == formBody {
		f.body.Blur()
	} else if input := f.fields[f.focus].input; input != nil {
		input.Blur()
	}
	f.focus = (f.focus + delta + len(formLabels)) % len(formLabels)
	if f.focus == formBody {
		return f.body.Focus()
	}
	if input := f.fields[f.focus].input; input != nil {
		return input.Focus()
	}
	return nil
}

func (f beanForm) Update(msg tea.Msg) (beanForm, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		f.resize(msg.Width, msg.Height)
	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyEsc:
			return f, func() tea.Msg { return closeFormMsg{} }
		case tea.KeyCtrlS:
			return f, func() tea.Msg { return saveFormMsg{} }
		case tea.KeyShiftTab:
			cmd = f.moveFocus(-1)
			return f, cmd
		case tea.KeyTab, tea.KeyEnter:
			if msg.Type == tea.KeyTab || f.focus != formBody {
				cmd = f.moveFocus(1)
				return f, cmd
			}
		}
		if f.focus != formBody && f.fields[f.focus].input == nil {
			field := &f.fields[f.focus]
			i := slices.Index(field.options, field.choice)
			switch msg.Type {
			case tea.KeyLeft, tea.KeyUp:
				i = max(0, i) - 1
			case tea.KeyRight, tea.KeyDown, tea.KeySpace:
				i++
			default:
				return f, nil
			}
			field.choice = field.options[(i+len(field.options))%len(field.options)]
			return f, nil
		}
	}
	if f.focus == formBody {
		f.body, cmd = f.body.Update(msg)
	} else if input := f.fields[f.focus].input; input != nil {
		*input, cmd = input.Update(msg)
	}
	return f, cmd
}

func (f beanForm) save(r *beangraph.CoreResolver) (*bean.Bean, error) {
	title := strings.TrimSpace(f.fields[formTitle].input.Value())
	if title == "" {
		return nil, errors.New("title is required")
	}
	kind := f.fields[formType].choice
	status := f.fields[formStatus].choice
	priority := f.fields[formPriority].choice
	parent := strings.TrimSpace(f.fields[formParent].input.Value())
	body := f.body.Value()
	var tagged bean.Bean
	if tags := f.fields[formTags].input.Value(); tags != f.initialTags {
		// An empty (not nil) slice explicitly clears tags on update.
		tagged.Tags = []string{}
		for tag := range strings.SplitSeq(tags, ",") {
			if strings.TrimSpace(tag) == "" {
				continue
			}
			if err := tagged.AddTag(tag); err != nil {
				return nil, err
			}
		}
	}
	if f.id == "" {
		return r.CreateBean(context.Background(), model.CreateBeanInput{
			Title: title, Type: &kind, Status: &status, Priority: &priority,
			Parent: &parent, Tags: tagged.Tags, Body: &body,
		})
	}
	input := model.UpdateBeanInput{
		Title: &title, Type: &kind, Status: &status, Priority: &priority,
		Parent: &parent, Tags: tagged.Tags, IfMatch: &f.etag,
	}
	if body != f.initialBody {
		if f.bodyTooLong {
			return nil, errors.New("body too long for this form; use the external editor (e)")
		}
		input.Body = &body
	}
	return r.UpdateBean(context.Background(), f.id, input)
}

func (f beanForm) fieldView(index int) string {
	label := "  " + formLabels[index]
	style := ui.Muted
	if index == f.focus {
		label = "▌ " + formLabels[index]
		style = lipgloss.NewStyle().Bold(true).Foreground(ui.ColorPrimary)
	}
	label = style.Width(f.labelWidth).MaxWidth(f.labelWidth).MaxHeight(1).Render(label)
	if index == formBody {
		return lipgloss.JoinHorizontal(lipgloss.Top, label, f.body.View())
	}
	field := f.fields[index]
	if field.input != nil {
		return label + field.input.View()
	}
	value := field.choice
	if value == "" {
		value = "none"
	}
	return label + "‹ " + value + " ›"
}

func (f beanForm) ModalView(bg string, width, height int) string {
	if width < 1 || height < 1 {
		return ""
	}
	heading := "New Bean"
	if f.id != "" {
		heading = "Edit Bean · " + f.id
	}
	heading = lipgloss.NewStyle().Bold(true).Render(heading)
	var problem string
	if f.bodyTooLong {
		problem = "Body preview truncated; use the external editor (e) for body edits."
	}
	if f.err != nil {
		problem = f.err.Error()
		var conflict *beancore.ETagMismatchError
		if errors.As(f.err, &conflict) {
			problem = "Conflict: bean changed. Cancel and reopen to edit the latest version."
		}
	}
	if problem != "" {
		problem = lipgloss.NewStyle().Inline(true).Foreground(ui.ColorDanger).Render(problem)
	}

	// On short screens scroll the field rows, keeping the focused control visible.
	first := max(0, f.focus+1-f.rows)
	if f.focus == formBody {
		first = max(0, formBody+f.body.Height()-f.rows)
	}
	lines := make([]string, 0, len(formLabels)+4)
	if f.height >= 13 {
		lines = append(lines, heading, "")
	} else if f.height >= 3 {
		if problem != "" {
			heading = problem
		}
		lines = append(lines, heading)
	}
	for i := first; i < min(first+f.rows, len(formLabels)); i++ {
		line := f.fieldView(i)
		if i == formBody {
			line = lipgloss.NewStyle().MaxHeight(first + f.rows - i).Render(line)
		}
		lines = append(lines, line)
	}
	if f.height >= 13 {
		lines = append(lines, problem)
	}
	if f.height >= 2 {
		hints := "ctrl+s save  esc cancel  tab/shift+tab move  ←/→ choose  enter next/newline"
		if f.width < lipgloss.Width(hints) {
			hints = "ctrl+s save  esc cancel  tab/shift+tab  ←/→ choose"
		}
		if f.width < lipgloss.Width(hints) {
			hints = "ctrl+s save  esc cancel  tab  ←/→"
		}
		if f.width < lipgloss.Width(hints) {
			hints = "^S save  esc  tab  ←/→"
		}
		if f.height == 2 && problem != "" {
			hints = problem
		}
		lines = append(lines, helpStyle.Render(hints))
	}
	content := lipgloss.NewStyle().MaxWidth(f.width).Render(strings.Join(lines, "\n"))
	modal := f.frame.Width(f.width + f.frame.GetHorizontalPadding()).Render(content)
	return overlayModal(bg, modal, width, height)
}

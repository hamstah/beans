package tui

import (
	"strings"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

type choice struct{ label, value string }

func (c choice) Title() string       { return c.label }
func (c choice) Description() string { return "" }
func (c choice) FilterValue() string { return c.label }

// Keep search active while moving the cursor; the list owns pagination.
type finder struct {
	title      string
	input      textinput.Model
	results    list.Model
	choices    []choice
	labels     []string
	selectItem func(string) tea.Cmd
}

func (a *App) findChoice(title string, items []choice, selectItem func(string) tea.Cmd) tea.Cmd {
	d := list.NewDefaultDelegate()
	d.ShowDescription = false
	d.SetSpacing(0)
	d.Styles.SelectedTitle = d.Styles.SelectedTitle.Foreground(accent).BorderForeground(accent)
	l := list.New(nil, d, 1, 1)
	l.SetShowHelp(false)
	l.SetShowTitle(false)
	l.SetShowStatusBar(false)
	l.SetShowPagination(false)
	l.SetFilteringEnabled(false)
	l.DisableQuitKeybindings()
	f := &finder{title: title, input: textinput.New(), results: l, choices: items, labels: make([]string, len(items)), selectItem: selectItem}
	for i, item := range items {
		f.labels[i] = item.label
	}
	f.input.Prompt = "/ "
	f.input.Placeholder = "Type to search"
	f.resize(a.width, a.height)
	f.filter()
	a.finder = f
	return f.input.Focus()
}

func (f *finder) resize(width, height int) {
	w, h := formSize(width, height)
	f.input.Width = w - 3
	f.results.SetSize(w, max(1, min(12, h-1)))
}

func (f *finder) filter() {
	query := strings.TrimSpace(f.input.Value())
	var visible []list.Item
	if query == "" {
		visible = make([]list.Item, len(f.choices))
		for i, item := range f.choices {
			visible[i] = item
		}
	} else {
		matches := list.DefaultFilter(query, f.labels)
		visible = make([]list.Item, len(matches))
		for i, m := range matches {
			visible[i] = f.choices[m.Index]
		}
	}
	f.results.SetItems(visible)
	f.results.ResetSelected()
}

func (a *App) updateFinder(msg tea.Msg) tea.Cmd {
	f := a.finder
	if k, ok := msg.(tea.KeyMsg); ok {
		switch k.String() {
		case "esc":
			a.finder = nil
			return nil
		case "enter":
			if item, ok := f.results.SelectedItem().(choice); ok {
				a.finder = nil
				return f.selectItem(item.value)
			}
			return nil
		case "up", "ctrl+p":
			f.results.CursorUp()
			return nil
		case "down", "ctrl+n":
			f.results.CursorDown()
			return nil
		case "pgup":
			f.results.PrevPage()
			return nil
		case "pgdown":
			f.results.NextPage()
			return nil
		}
	}
	before := f.input.Value()
	var cmd tea.Cmd
	f.input, cmd = f.input.Update(msg)
	if before != f.input.Value() {
		f.filter()
	}
	return cmd
}

func (f *finder) view(width, height int) string {
	w, _ := formSize(width, height)
	return formModal("", f.title, f.input.View()+"\n"+f.results.View(), shortHelp(w, filterHints), w, width, height)
}

package tui

import (
	"errors"
	"maps"
	"slices"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/hmans/beans/pkg/bean"
)

type filterMode uint8

const (
	filterNone filterMode = iota
	filterReady
	filterBlocked
	filterRecent
)

var filterLabels = map[filterMode]string{
	filterReady:   "Ready to work",
	filterBlocked: "Blocked",
	filterRecent:  "Recently updated (7 days)",
}

// A named filter can be reused in any planning view, independent of its selection or scope.
type savedFilter struct {
	Query string     `json:"query,omitempty"`
	Tag   string     `json:"tag,omitempty"`
	Mode  filterMode `json:"mode,omitempty"`
}

func (m *listModel) filterLabel() string { return filterLabels[m.filterMode] }

func (m *listModel) matchesFilter(b *bean.Bean) bool {
	switch m.filterMode {
	case filterReady:
		// Match beans list --ready, including terminal status inherited from a parent.
		links := m.links[b.ID]
		return !resolved(b) && b.Status != "in-progress" && b.Status != "draft" && !links.blocked && links.implicit == ""
	case filterBlocked:
		return m.links[b.ID].blocked
	case filterRecent:
		if b.UpdatedAt == nil {
			return false
		}
		age := time.Since(*b.UpdatedAt)
		return age >= 0 && age <= 7*24*time.Hour
	default:
		return true
	}
}

func (a *App) saveFilter(name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return errors.New("enter a filter name")
	}
	if _, exists := a.saved.Filters[name]; exists {
		return errors.New("a filter with that name already exists")
	}
	if a.saved.Filters == nil {
		a.saved.Filters = make(map[string]savedFilter)
	}
	m := &a.list
	a.saved.Filters[name] = savedFilter{Query: m.filter.Value(), Tag: m.tagFilter, Mode: m.filterMode}
	a.notify("Saved filter: " + name)
	return nil
}

func (a *App) chooseFilter() tea.Cmd {
	m := &a.list
	items := make([]choice, 0, len(a.saved.Filters)+6)
	items = append(items,
		choice{filterLabels[filterReady], "ready"},
		choice{filterLabels[filterBlocked], "blocked"},
		choice{filterLabels[filterRecent], "recent"},
	)
	if m.filterMode != filterNone {
		items = append(items, choice{"Clear preset", "clear"})
	}
	items = append(items, choice{"Save current filter…", "save"})
	if len(a.saved.Filters) > 0 {
		items = append(items, choice{"Delete saved filter…", "delete"})
	}
	start := len(items)
	for _, name := range slices.Sorted(maps.Keys(a.saved.Filters)) {
		items = append(items, choice{"Saved: " + name, "saved:" + name})
	}
	return a.findChoice("Filters", items, func(action string) tea.Cmd {
		switch action {
		case "save":
			return a.prompt("Filter name", "", a.saveFilter)
		case "delete":
			return a.findChoice("Delete saved filter", items[start:], func(value string) tea.Cmd {
				name := strings.TrimPrefix(value, "saved:")
				delete(a.saved.Filters, name)
				a.notify("Deleted filter: " + name)
				return nil
			})
		case "ready":
			m.filterMode = filterReady
		case "blocked":
			m.filterMode = filterBlocked
		case "recent":
			m.filterMode = filterRecent
		case "clear":
			m.filterMode = filterNone
		default:
			f := a.saved.Filters[strings.TrimPrefix(action, "saved:")]
			m.filter.SetValue(f.Query)
			m.tagFilter, m.filterMode = f.Tag, f.Mode
		}
		m.rebuild(m.currentID())
		a.syncLayout()
		return nil
	})
}

package tui

import (
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
	"github.com/hamstah/beans/pkg/bean"
	"github.com/hamstah/beans/pkg/config"
)

func TestParentOptions(t *testing.T) {
	all := []*bean.Bean{
		{ID: "z", Type: "epic", Title: "Zulu"},
		{ID: "task", Type: "task"},
		{ID: "f", Type: "feature"},
		{ID: "a", Type: "epic", Title: "alpha"},
		{ID: "m", Type: "milestone"},
		// Even malformed links must not turn a descendant into a parent.
		{ID: "child", Type: "epic", Parent: "task"},
		{ID: "grandchild", Type: "milestone", Parent: "child"},
		{ID: "other-child", Type: "epic", Parent: "f"},
	}
	for _, tt := range []struct {
		name  string
		ids   []string
		types []string
		want  []string
	}{
		{"common parents only", []string{"task", "f"}, []string{"task", "feature"}, []string{"", "m", "a", "z"}},
		{"cannot parent milestone", []string{"task", "m"}, []string{"task", "milestone"}, []string{""}},
		{"self excluded even after type change", []string{"task", "f", "z"}, []string{"task", "feature", "task"}, []string{"", "m", "a"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			options := parentOptions(all, config.Default(), tt.ids, tt.types)
			var got []string
			for _, option := range options {
				got = append(got, option.Value)
			}
			if !slices.Equal(got, tt.want) {
				t.Fatalf("parent IDs = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestBlockingOptions(t *testing.T) {
	all := []*bean.Bean{
		{ID: "current", Type: "task"},
		{ID: "next", Type: "task", Title: "Another task"},
		{ID: "b-42", Type: "bug", Title: "Repair sync"},
	}
	before := []string{"missing", "b-42", "missing"}
	options := blockingOptions(all, config.Default(), "current", before)
	var ids []string
	for _, option := range options {
		ids = append(ids, option.Value)
	}
	if !slices.Equal(ids, []string{"b-42", "next", "missing"}) {
		t.Fatalf("unexpected blocking targets: %v", ids)
	}
	for _, term := range []string{"bug", "Repair sync", "b-42"} {
		if !strings.Contains(options[0].Key, term) {
			t.Errorf("search key %q lacks %q", options[0].Key, term)
		}
	}

	var selected []string
	field := huh.NewMultiSelect[string]().Options(options...).Value(&selected)
	field.Focus()
	if !slices.Equal(selected, []string{"b-42", "missing"}) {
		t.Errorf("preselected IDs = %v, want current links including unavailable beans", selected)
	}
}

func TestBlockingPickerPastedSearch(t *testing.T) {
	a := planningApp(t,
		&bean.Bean{ID: "source", Title: "Source"},
		&bean.Bean{ID: "first", Title: "Alpha"},
		&bean.Bean{ID: "match", Title: "Center"},
	)
	a.Update(openBlockingPickerMsg{beanID: "source", beanTitle: "Source"})
	pressKeys(a, "/")
	a.Update(tea.PasteMsg{Content: "enter"})
	pressKeys(a, "enter", " ", "enter")
	b, err := a.core.Get("source")
	if err != nil || !slices.Equal(b.Blocking, []string{"match"}) {
		t.Fatalf("pasted filter did not select Center: %+v, %v", b, err)
	}
}

func TestBlockingChanges(t *testing.T) {
	for _, tt := range []struct {
		name   string
		before []string
		after  []string
		add    []string
		remove []string
	}{
		{"reordered", []string{"a", "b"}, []string{"b", "a"}, nil, nil},
		{"select", nil, []string{"b", "a"}, []string{"b", "a"}, nil},
		{"clear", []string{"a", "missing"}, nil, nil, []string{"a", "missing"}},
		{"duplicate links", []string{"a", "a", "b"}, []string{"c", "b", "c"}, []string{"c"}, []string{"a"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got := blockingChanges("source", tt.before, tt.after)
			if got.beanID != "source" || !slices.Equal(got.toAdd, tt.add) || !slices.Equal(got.toRemove, tt.remove) {
				t.Errorf("changes = %+v, want source to add %v and remove %v", got, tt.add, tt.remove)
			}
		})
	}
}

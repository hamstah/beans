package tui

import (
	"slices"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/hamstah/beans/pkg/bean"
)

func TestFilterPresets(t *testing.T) {
	a := planningApp(t,
		&bean.Bean{ID: "parent", Title: "Parent", Type: "epic"},
		&bean.Bean{ID: "child", Title: "Child", Parent: "parent"},
		&bean.Bean{ID: "blocker", Title: "Blocker", Status: "in-progress", Blocking: []string{"parent"}},
		&bean.Bean{ID: "draft", Title: "Draft", Status: "draft"},
		&bean.Bean{ID: "done", Title: "Done", Type: "epic", Status: "completed", Blocking: []string{"ready"}},
		&bean.Bean{ID: "terminal", Title: "Implicitly done", Parent: "done"},
		&bean.Bean{ID: "ready", Title: "Ready"},
	)
	now := time.Now()
	recent, old := now.Add(-6*24*time.Hour), now.Add(-8*24*time.Hour)
	for _, b := range a.list.all {
		b.UpdatedAt = nil
	}
	a.list.byID["child"].UpdatedAt = &recent
	a.list.byID["parent"].UpdatedAt = &old
	for _, tt := range []struct {
		query string
		want  []string
	}{
		{"Ready to work", []string{"ready"}},
		{"Blocked", []string{"child", "parent"}},
		{"Recently updated", []string{"child"}},
	} {
		a.chooseFilter()
		pressKeys(a, tt.query, "enter")
		var got []string
		for _, row := range a.list.lanes[0].rows {
			if row.Matched {
				got = append(got, row.Bean.ID)
			}
		}
		slices.Sort(got)
		if !slices.Equal(got, tt.want) {
			t.Errorf("%s matched %v, want %v", tt.query, got, tt.want)
		}
	}
	pressKeys(a, "esc")
	if a.list.filtered() || len(a.list.lanes[0].rows) != len(a.list.all) {
		t.Fatal("Esc did not clear the preset")
	}
}

func TestSavedFilterRoundTrip(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	a := planningApp(t,
		&bean.Bean{ID: "match", Title: "Fix layout", Tags: []string{"ui"}},
		&bean.Bean{ID: "other", Title: "Fix service"},
		&bean.Bean{ID: "wrong", Title: "Sketch layout", Tags: []string{"ui"}},
		&bean.Bean{ID: "busy", Title: "Fix colors", Tags: []string{"ui"}, Status: "in-progress"},
	)
	a.list.tagFilter = "ui"
	pressKeys(a, "/", "FIX", "enter")
	a.chooseFilter()
	pressKeys(a, "Ready", "enter")
	if rows := a.list.lanes[0].rows; len(rows) != 1 || rows[0].Bean.ID != "match" {
		t.Fatal(a.View().Content)
	}
	a.chooseFilter()
	pressKeys(a, "Save current")
	a.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	pressKeys(a, "  delete  ", "enter")
	path, err := statePath(a.core.Root())
	if err != nil {
		t.Fatal(err)
	}
	if err := a.save(path); err != nil {
		t.Fatal(err)
	}
	b := New(a.core, a.config)
	if err := b.restore(path); err != nil {
		t.Fatal(err)
	}
	b.Init()
	b.Update(tea.WindowSizeMsg{Width: 132, Height: 22})
	if b.list.currentID() != "match" || b.list.filterLabel() != "Ready to work" {
		t.Fatal(b.View().Content)
	}
	pressKeys(b, "esc", "3")
	if b.list.filtered() {
		t.Fatal("combined filter still active after Esc")
	}
	if err := b.saveFilter("delete"); err == nil {
		t.Fatal("overwrote a saved filter")
	}
	b.chooseFilter()
	pressKeys(b, "Saved: delete", "enter")
	if b.list.mode != boardMode || len(b.list.lanes[0].rows) != 1 || len(b.list.lanes[1].rows) != 0 || b.list.currentID() != "match" {
		t.Fatal(b.View().Content)
	}
	b.chooseFilter()
	pressKeys(b, "Clear preset", "enter")
	if len(b.list.lanes[0].rows) != 1 || len(b.list.lanes[1].rows) != 1 {
		t.Fatal("clearing the preset should keep text and tag filters")
	}
	b.chooseFilter()
	pressKeys(b, "Delete saved", "enter", "esc")
	if len(b.saved.Filters) != 1 {
		t.Fatal("cancelled deletion removed the saved filter")
	}
	b.chooseFilter()
	pressKeys(b, "Delete saved", "enter", "enter")
	if len(b.saved.Filters) != 0 || !b.list.filtered() {
		t.Fatal("deleting a saved filter should not alter the current view")
	}
}

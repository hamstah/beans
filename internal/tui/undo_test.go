package tui

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/hamstah/beans/pkg/bean"
	"github.com/hamstah/beans/pkg/beancore"
	"github.com/hamstah/beans/pkg/beangraph/model"
)

func TestUndoEditAndLinks(t *testing.T) {
	a := planningApp(t,
		&bean.Bean{ID: "job", Title: "Job", Body: "Notes", Order: "A", Tags: []string{"old"}, Parent: "plan", Blocking: []string{"next"}, BlockedBy: []string{"prev"}},
		&bean.Bean{ID: "plan", Title: "Plan", Type: "epic"},
		&bean.Bean{ID: "next", Title: "Next"},
		&bean.Bean{ID: "prev", Title: "Previous"},
		&bean.Bean{ID: "other", Title: "Other"},
	)
	title, body, clear := "Renamed", "New body", ""
	a.apply([]string{"job"}, model.UpdateBeanInput{
		Title: &title, Body: &body, Order: &clear, Tags: []string{"new"}, Parent: &clear,
		RemoveBlocking: []string{"next"}, AddBlocking: []string{"other"}, RemoveBlockedBy: []string{"prev"},
	})
	if b, err := a.core.Get("job"); err != nil || b.Title != title || b.Parent != "" || !slices.Equal(b.Blocking, []string{"other"}) {
		t.Fatalf("edit failed: %+v, %v", b, err)
	}
	pressKeys(a, "u")
	if err := a.core.Load(); err != nil {
		t.Fatal(err)
	}
	b, err := a.core.Get("job")
	if err != nil || b.Title != "Job" || strings.TrimSpace(b.Body) != "Notes" || b.Order != "A" || b.Parent != "plan" ||
		!slices.Equal(b.Tags, []string{"old"}) || !slices.Equal(b.Blocking, []string{"next"}) || !slices.Equal(b.BlockedBy, []string{"prev"}) {
		t.Fatalf("undo lost bean fields: %+v, %v", b, err)
	}
}

func TestUndoCreateIsOneStep(t *testing.T) {
	a := planningApp(t, &bean.Bean{ID: "one", Title: "One"})
	a.Update(statusSelectedMsg{beanIDs: []string{"one"}, status: "completed"})
	pressKeys(a, "c", "Draft", "ctrl+s")
	created := a.list.current()
	if created == nil || created.Title != "Draft" {
		t.Fatal(a.View().Content)
	}
	pressKeys(a, "u", "u")
	if _, err := a.core.Get(created.ID); !errors.Is(err, beancore.ErrNotFound) {
		t.Fatalf("created bean still in store: %v", err)
	}
	if _, err := os.Stat(a.core.FullPath(created)); !os.IsNotExist(err) {
		t.Fatalf("created file was not removed: %v", err)
	}
	if b := a.list.current(); b == nil || b.ID != "one" || b.Status != "completed" {
		t.Fatal(a.View().Content)
	}
}

func TestUndoCreateProtectsIncomingLinks(t *testing.T) {
	a := planningApp(t)
	pressKeys(a, "c", "New", "ctrl+t")
	created := a.list.current()
	if created == nil {
		t.Fatal(a.View().Content)
	}
	if err := a.core.Create(&bean.Bean{ID: "ref", Title: "Reference", Blocking: []string{created.ID}}); err != nil {
		t.Fatal(err)
	}
	pressKeys(a, "u")
	if _, err := a.core.Get(created.ID); err != nil || len(a.core.FindIncomingLinks(created.ID)) != 1 {
		t.Fatalf("undo removed a referenced bean or its links: %v", err)
	}
}

func TestUndoArchiveToOriginalPath(t *testing.T) {
	path := filepath.Join("project", "done.md")
	a := planningApp(t, &bean.Bean{ID: "done", Title: "Done", Status: "completed", Path: path})
	pressKeys(a, "a", "y")
	if !a.core.IsArchived("done") {
		t.Fatal(a.View().Content)
	}
	original := filepath.Join(a.core.Root(), path)
	if err := os.WriteFile(original, []byte("other file"), 0644); err != nil {
		t.Fatal(err)
	}
	pressKeys(a, "u")
	if data, err := os.ReadFile(original); err != nil || string(data) != "other file" || !a.core.IsArchived("done") {
		t.Fatalf("undo overwrote an occupied destination: %s, %v", data, err)
	}
	if err := os.Remove(original); err != nil {
		t.Fatal(err)
	}
	pressKeys(a, "u")
	if b := a.list.current(); b == nil || b.Path != path {
		t.Fatal(a.View().Content)
	}
	if data, err := os.ReadFile(original); err != nil || !strings.Contains(string(data), "title: Done") {
		t.Fatalf("archive not restored: %s, %v", data, err)
	}
}

func TestUndoOrderRun(t *testing.T) {
	a := planningApp(t, &bean.Bean{ID: "a", Title: "A"}, &bean.Bean{ID: "b", Title: "B"}, &bean.Bean{ID: "c", Title: "C"})
	pressKeys(a, "j", "J")
	if got := persistedOrder(t, a.resolver); got[1].ID != "c" || got[0].Order == "" {
		t.Fatal("expected the move to rank both A and C")
	}
	pressKeys(a, "u")
	for i, b := range persistedOrder(t, a.resolver) {
		if b.Order != "" || b.ID != string("abc"[i]) {
			t.Fatalf("undo left a changed order: %+v", b)
		}
	}
	if a.list.currentID() != "b" {
		t.Fatal(a.View().Content)
	}
}

func TestUndoPartialBatch(t *testing.T) {
	a := planningApp(t, &bean.Bean{ID: "one", Title: "One"}, &bean.Bean{ID: "two", Title: "Two"})
	a.batch([]string{"one", "two"}, func(id string) error {
		if id == "two" {
			return errors.New("failed")
		}
		status := "completed"
		return a.updateBean(id, model.UpdateBeanInput{Status: &status})
	})
	if b, err := a.core.Get("one"); err != nil || b.Status != "completed" {
		t.Fatalf("expected one successful write: %+v, %v", b, err)
	}
	// A failed command must not displace the last successful one.
	a.Update(statusSelectedMsg{beanIDs: []string{"missing"}, status: "draft"})
	pressKeys(a, "u")
	if b, err := a.core.Get("one"); err != nil || b.Status != "todo" {
		t.Fatalf("successful part of batch not undone: %+v, %v", b, err)
	}
}

func TestUndoConflictRefusesWholeBatch(t *testing.T) {
	second := &bean.Bean{ID: "two", Title: "Two"}
	a := planningApp(t, &bean.Bean{ID: "one", Title: "One"}, second)
	a.config.Beans.RequireIfMatch = false
	a.Update(statusSelectedMsg{beanIDs: []string{"one", "two"}, status: "completed"})
	// Simulate an external write before the watcher has delivered the event.
	const external = "---\ntitle: External\nstatus: draft\n---\n"
	if err := os.WriteFile(a.core.FullPath(second), []byte(external), 0644); err != nil {
		t.Fatal(err)
	}
	pressKeys(a, "u")
	if !strings.Contains(a.list.statusMessage, "two") || !strings.Contains(a.list.statusMessage, "changed") {
		t.Fatal(a.list.statusMessage)
	}
	if data, err := os.ReadFile(a.core.FullPath(second)); err != nil || string(data) != external {
		t.Fatalf("external edit lost: %s, %v", data, err)
	}
	if b, err := a.core.Get("one"); err != nil || b.Status != "completed" {
		t.Fatalf("conflicting batch was partially reverted: %+v, %v", b, err)
	}
}

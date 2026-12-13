package tui

import (
	"github.com/charmbracelet/x/ansi"
	"github.com/hamstah/beans/pkg/bean"
	"strings"
	"testing"
	"time"
)

func TestProgressAndActiveLinks(t *testing.T) {
	a := planningApp(t, &bean.Bean{ID: "p", Title: "Project", Type: "epic", BlockedBy: []string{"s"}}, &bean.Bean{ID: "a", Title: "First", Parent: "p", Status: "completed"}, &bean.Bean{ID: "b", Title: "Second", Parent: "p"}, &bean.Bean{ID: "s", Title: "Source", Blocking: []string{"p"}})
	view := ansi.Strip(a.View().Content)
	for _, text := range []string{"1/2", "← blocked", "→ 1", "\uf0e7 epic", "\uf0ae task"} {
		if !strings.Contains(view, text) {
			t.Fatalf("missing %s:\n%s", text, view)
		}
	}
	if !a.list.links["b"].blocked {
		t.Fatal("inherited blocker hidden")
	}
	a.Update(statusSelectedMsg{[]string{"s"}, "completed"})
	if a.list.links["b"].blocked {
		t.Fatal("completed blocker still active")
	}
}
func TestRelativePreview(t *testing.T) {
	now := time.Now()
	when := now.Add(-3 * time.Hour)
	if v := ansi.Strip(newPreviewModel(&bean.Bean{ID: "a", UpdatedAt: &when}, 42, 12).View()); !strings.Contains(v, "updated 3h ago") {
		t.Fatal(v)
	}
}

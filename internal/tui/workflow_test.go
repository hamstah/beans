package tui

import (
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/hamstah/beans/pkg/bean"
	"strings"
	"testing"
)

func TestDuplicateAndUndo(t *testing.T) {
	b := &bean.Bean{ID: "a", Title: "First", Parent: "p", Priority: "high", Body: "\tcode\n\n- [ ] ship", Tags: []string{"maps"}}
	a := planningApp(t, &bean.Bean{ID: "p", Title: "Plan", Type: "epic"}, b)
	a.jumpTo("a")
	pressKeys(a, "D", "ctrl+s")
	c := a.list.current()
	if c == nil || c.ID == "a" || c.Title != "Copy of First" || c.Body != b.Body || c.Parent != "p" || !c.HasTag("maps") || c.Priority != "high" {
		t.Fatal(a.View().Content)
	}
	pressKeys(a, "u")
	if len(a.list.all) != 2 || a.list.byID["a"] == nil {
		t.Fatal(a.View().Content)
	}
}
func TestBulkTagsAndParent(t *testing.T) {
	a := planningApp(t, &bean.Bean{ID: "p", Title: "Plan", Type: "epic"}, &bean.Bean{ID: "a", Title: "First", Tags: []string{"one", "old"}}, &bean.Bean{ID: "b", Title: "Second", Tags: []string{"two", "old"}})
	mark := func() { a.jumpTo("a"); pressKeys(a, " "); a.jumpTo("b"); pressKeys(a, " ") }
	mark()
	pressKeys(a, "T", "+maps, -old", "enter")
	for _, id := range []string{"a", "b"} {
		b := a.list.byID[id]
		if b.HasTag("old") || !b.HasTag("maps") || len(b.Tags) != 2 {
			t.Fatal(a.View().Content)
		}
	}
	pressKeys(a, "u")
	if !a.list.byID["a"].HasTag("one") || !a.list.byID["b"].HasTag("old") {
		t.Fatal(a.View().Content)
	}
	mark()
	_, cmd := a.Update(tea.KeyPressMsg{Code: 'p', Text: "p"})
	a.Update(cmd())
	pressKeys(a, "j", "enter")
	for _, id := range []string{"a", "b"} {
		if a.list.byID[id].Parent != "p" {
			t.Fatal(a.View().Content)
		}
	}
	pressKeys(a, "u")
	if a.list.byID["a"].Parent != "" || a.list.byID["b"].Parent != "" {
		t.Fatal(a.View().Content)
	}
}
func TestDependencyTraversal(t *testing.T) {
	a := planningApp(t, &bean.Bean{ID: "a", Title: "First", BlockedBy: []string{"b"}}, &bean.Bean{ID: "b", Title: "Second", BlockedBy: []string{"c"}}, &bean.Bean{ID: "c", Title: "Third"})
	a.jumpTo("a")
	pressKeys(a, "d")
	if view := ansi.Strip(a.View().Content); !strings.Contains(view, "blocked by") || !strings.Contains(view, "Third") {
		t.Fatal(view)
	}
	pressKeys(a, "third", "enter")
	if a.list.currentID() != "c" {
		t.Fatal(a.View().Content)
	}
}

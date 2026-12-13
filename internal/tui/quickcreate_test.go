package tui

import (
	"errors"
	"slices"
	"testing"

	"github.com/hamstah/beans/pkg/bean"
)

func TestRelatedDrafts(t *testing.T) {
	a := planningApp(t, &bean.Bean{ID: "a", Title: "Atlas", Type: "epic", Tags: []string{"maps"}}, &bean.Bean{ID: "b", Title: "Other", Type: "feature"})
	pressKeys(a, "C", "One", "enter", "Notes", "esc", "c")
	if a.form.parent != "a" || a.form.body != "Notes" || a.form.title != "One" {
		t.Fatal(a.View().Content)
	}
	pressKeys(a, "ctrl+p", "Other", "enter", "tab", "tab", "tab", "tab", "tab", "ui, ma", "tab", "ctrl+n")
	if a.form == nil || a.form.title != "" || a.form.body != "" || a.form.parent != "b" || a.form.tags != "ui, maps" {
		t.Fatal(a.View().Content)
	}
	pressKeys(a, "Two", "ctrl+s")
	if len(a.list.all) != 4 {
		t.Fatal(a.View().Content)
	}
	for _, b := range a.list.all {
		if b.Type == "task" && (b.Parent != "b" || !slices.Contains(b.Tags, "maps")) {
			t.Fatalf("wrong metadata: %+v", b)
		}
	}
	pressKeys(a, "c", "Forget", "ctrl+d", "c")
	if a.form.title != "" {
		t.Fatal("discarded title restored")
	}
}

func TestDraftEditor(t *testing.T) {
	a := planningApp(t)
	pressKeys(a, "c", "Notes", "enter", "Old")
	a.Update(descriptionEditedMsg{form: a.form, err: errors.New("failed")})
	if a.form.body != "Old" || a.form.err == nil {
		t.Fatal(a.View().Content)
	}
	a.Update(descriptionEditedMsg{form: a.form, text: "## Heading\nEdited"})
	pressKeys(a, "ctrl+s")
	if b := a.list.current(); b == nil || b.Body != "## Heading\nEdited" {
		t.Fatal(a.View().Content)
	}
}

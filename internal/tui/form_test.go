package tui

import (
	"errors"
	"github.com/charmbracelet/x/ansi"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/hamstah/beans/pkg/bean"
	"github.com/hamstah/beans/pkg/beancore"
	"github.com/hamstah/beans/pkg/beangraph"
	"github.com/hamstah/beans/pkg/config"
)

func formResolver(t *testing.T, beans ...*bean.Bean) *beangraph.CoreResolver {
	t.Helper()
	cfg := config.DefaultWithPrefix("test-")
	cfg.Beans.RequireIfMatch = true
	core := beancore.New(t.TempDir(), cfg)
	for _, b := range beans {
		if err := core.Create(b); err != nil {
			t.Fatal(err)
		}
	}
	return &beangraph.CoreResolver{Core: core}
}

func formKeys(f *beanForm, keys ...string) tea.Cmd {
	var cmd tea.Cmd
	for _, key := range keys {
		cmd = f.Update(testKey(key))
	}
	return cmd
}

func formText(f *beanForm, text string) {
	f.Update(tea.PasteMsg{Content: text})
}

func TestBeanFormCreateAndRetry(t *testing.T) {
	parent := &bean.Bean{ID: "test-plan", Title: "Plan", Status: "todo", Type: "epic"}
	r := formResolver(t, parent)
	f := newBeanForm(nil, r.Core.Config(), 80, 24)
	f.Init()
	formText(f, "  ")
	if _, err := f.save(r, saveFormMsg{}); err == nil {
		t.Fatal("accepted whitespace-only title")
	}
	formText(f, "Search  ")
	formKeys(f, "enter")
	formText(f, "# Scope")
	formKeys(f, "enter")
	formText(f, "- [ ] Design")
	formKeys(f, "tab", "left", "tab", "right", "tab", "left", "tab")
	formText(f, "missing")
	formKeys(f, "tab")
	formText(f, " UI, search, , ui ")
	if _, ok := formKeys(f, "ctrl+s")().(saveFormMsg); !ok {
		t.Fatal("Ctrl+S did not request a save from the tags field")
	}
	_, f.err = f.save(r, saveFormMsg{})
	if f.err == nil || !strings.Contains(ansi.Strip(f.ModalView("", 80, 24)), f.err.Error()) {
		t.Fatalf("expected a visible parent error, got %v", f.err)
	}
	formKeys(f, "shift+tab", "ctrl+u")
	formText(f, " plan ")
	created, err := f.save(r, saveFormMsg{})
	if err != nil {
		t.Fatal(err)
	}
	if created.Title != "Search" || created.Type != "feature" || created.Status != "draft" || created.Priority != "high" || created.Parent != parent.ID {
		t.Fatalf("unexpected values after correcting parent: %+v", created)
	}
	if !slices.Equal(created.Tags, []string{"ui", "search"}) || created.Body != "# Scope\n- [ ] Design" {
		t.Fatalf("lost tags or Markdown on retry: %+v", created)
	}
}

func TestBeanFormDefaults(t *testing.T) {
	for _, tt := range []struct{ status, kind string }{{"todo", "task"}, {"draft", "bug"}} {
		t.Run(tt.status, func(t *testing.T) {
			r := formResolver(t)
			cfg := r.Core.Config()
			if tt.status == "draft" {
				cfg.Beans.DefaultStatus, cfg.Beans.DefaultType = tt.status, tt.kind
			}
			f := newBeanForm(nil, cfg, 80, 24)
			f.Init()
			formText(f, "Investigate")
			b, err := f.save(r, saveFormMsg{})
			if err != nil {
				t.Fatal(err)
			}
			if b.Status != tt.status || b.Type != tt.kind || b.Priority != "normal" {
				t.Fatalf("unexpected new bean: %+v", b)
			}
		})
	}
}

func TestBeanFormTabWrapKeepsDraft(t *testing.T) {
	r := formResolver(t)
	f := newBeanForm(nil, r.Core.Config(), 80, 24)
	f.Init()
	formKeys(f, "shift+tab")
	formText(f, "urgent")
	formKeys(f, "tab")
	formText(f, "New task")
	formKeys(f, "enter")
	formText(f, "Details")
	b, err := f.save(r, saveFormMsg{})
	if err != nil || b.Title != "New task" || b.Body != "Details" || !slices.Equal(b.Tags, []string{"urgent"}) {
		t.Fatalf("tab wrap lost the draft: %+v, %v", b, err)
	}
}

func TestBeanFormPasteAndSpace(t *testing.T) {
	r := formResolver(t)
	f := newBeanForm(nil, r.Core.Config(), 80, 24)
	f.Init()
	formText(f, "ctrl+s")
	formKeys(f, "enter")
	formText(f, "First\nSecond")
	formKeys(f, "tab", "tab", " ")
	b, err := f.save(r, saveFormMsg{})
	if err != nil || b.Title != "ctrl+s" || b.Body != "First\nSecond" || b.Status != "draft" {
		t.Fatalf("paste or space changed the wrong field: %+v, %v", b, err)
	}
}

func TestBeanFormClearFields(t *testing.T) {
	parent := &bean.Bean{ID: "test-plan", Title: "Plan", Status: "todo", Type: "epic"}
	b := &bean.Bean{ID: "test-work", Title: "Work", Status: "in-progress", Type: "task", Priority: "critical",
		Parent: parent.ID, Tags: []string{"backend"}, Body: "old", Order: "A", Blocking: []string{"test-link"}}
	r := formResolver(t, parent, b)
	f := newBeanForm(b, r.Core.Config(), 80, 24)
	f.Init()
	formKeys(f, "tab", "ctrl+u", "tab", "tab", "tab", "left")
	formKeys(f, "tab", "ctrl+u", "tab", "ctrl+u")
	updated, err := f.save(r, saveFormMsg{})
	if err != nil {
		t.Fatal(err)
	}
	if updated.Parent != "" || len(updated.Tags) != 0 || updated.Body != "" || updated.Priority != "" {
		t.Fatalf("fields not cleared: %+v", updated)
	}
	if updated.ID != b.ID || updated.Status != "in-progress" || updated.Order != "A" || !slices.Equal(updated.Blocking, []string{"test-link"}) {
		t.Fatalf("unrelated fields changed: %+v", updated)
	}
}

func TestBeanFormConcurrentEdit(t *testing.T) {
	b := &bean.Bean{ID: "test-work", Title: "Work", Status: "todo", Type: "task", Priority: "normal"}
	r := formResolver(t, b)
	f := newBeanForm(b, r.Core.Config(), 80, 24)
	f.Init()
	formText(f, " locally")
	etag := b.ETag()
	b.Title = "Changed elsewhere"
	if err := r.Core.Update(b, &etag); err != nil {
		t.Fatal(err)
	}
	_, f.err = f.save(r, saveFormMsg{})
	var conflict *beancore.ETagMismatchError
	if !errors.As(f.err, &conflict) {
		t.Fatalf("expected stale edit rejection, got %v", f.err)
	}
	view := ansi.Strip(f.ModalView("", 80, 24))
	if !strings.Contains(view, "Conflict") || !strings.Contains(view, "Work locally") {
		t.Fatalf("conflict or local edits not visible:\n%s", view)
	}
	if _, ok := formKeys(f, "esc")().(closeFormMsg); !ok {
		t.Fatal("Esc did not cancel the edit")
	}
	stored, err := r.Core.Get(b.ID)
	if err != nil || stored.Title != "Changed elsewhere" {
		t.Fatalf("concurrent edit overwritten: %+v, %v", stored, err)
	}
}

func TestBeanFormDoesNotSaveTruncatedBody(t *testing.T) {
	markdown := strings.Repeat("line\n", 10000) + "last"
	b := &bean.Bean{ID: "test-work", Title: "Work", Status: "todo", Type: "task", Body: markdown}
	r := formResolver(t, b)
	f := newBeanForm(b, r.Core.Config(), 80, 24)
	f.Init()
	formKeys(f, "enter")
	formText(f, " edited")
	if _, err := f.save(r, saveFormMsg{}); err == nil || !strings.Contains(err.Error(), "external editor") {
		t.Fatalf("expected guidance instead of saving a truncated body, got %v", err)
	}
	stored, err := r.Core.Get(b.ID)
	if err != nil || stored.Body != markdown {
		t.Fatalf("long document not preserved: %v", err)
	}
}

func TestBeanFormResizeAndMarkdown(t *testing.T) {
	markdown := "\tindented\n" + strings.Repeat("- [ ] item\n", 110) + "last"
	b := &bean.Bean{ID: "test-work", Title: "Work", Status: "todo", Type: "task", Priority: "normal", Body: markdown}
	r := formResolver(t, b)
	f := newBeanForm(b, r.Core.Config(), 0, 0)
	f.Init()
	formText(f, " more")
	updated, err := f.save(r, saveFormMsg{})
	if err != nil || updated.Body != markdown {
		t.Fatalf("metadata edit rewrote existing Markdown: %v", err)
	}
	f = newBeanForm(updated, r.Core.Config(), 80, 24)
	f.Init()
	formKeys(f, "enter", "enter")
	formText(f, "final")
	for _, size := range []tea.WindowSizeMsg{{Width: 18, Height: 5}, {Width: 36, Height: 9}, {Width: 80, Height: 24}} {
		f.Update(size)
		view := f.ModalView("", size.Width, size.Height)
		label := "Description"
		if size.Width == 18 {
			label = "Body"
		}
		if lipgloss.Width(view) > size.Width || lipgloss.Height(view) > size.Height || !strings.Contains(ansi.Strip(view), label) {
			t.Fatalf("focused field does not fit %v:\n%s", size, view)
		}
	}
	updated, err = f.save(r, saveFormMsg{})
	if err != nil || !strings.HasSuffix(updated.Body, "last\nfinal") {
		t.Fatalf("lost edits in a long body after resize: %v", err)
	}
}

package tui

import (
	"os"
	"strings"
	"testing"

	"github.com/hamstah/beans/pkg/bean"
	"github.com/hamstah/beans/pkg/beangraph/model"
)

func TestChecklistMarkdown(t *testing.T) {
	for _, tc := range []struct {
		name string
		body string
		want string
	}{
		{"nested and ordered", "- [ ] parent\n  * [X] child\n\n1. [x] last", "[ ] parent|[X] child|[x] last"},
		{"literal markers", "Inline `- [ ] example`\n\n- \\[ ] escaped\n- [x](url)\n- not a task [x]\n- [ ] real", "[ ] real"},
		{"code blocks", "    - [x] indented\n\n````md\n```\n- [ ] fenced\n````\n\n+ [ ] real\n\n~~~\n- [x] unclosed", "[ ] real"},
		{"comment", "<!--\n- [x] hidden\n-->\n\n- [ ] visible", "[ ] visible"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var labels []string
			for _, item := range checklistChoices(tc.body) {
				labels = append(labels, item.label)
			}
			if got := strings.Join(labels, "|"); got != tc.want {
				t.Fatalf("offered %q, want %q", got, tc.want)
			}
		})
	}
}

func TestChecklistSelectionAndUndo(t *testing.T) {
	const body = "# Café\r\n\r\n- [X] first\r\n  - [ ] same  \r\n  - [ ] same  \r\n"
	a := planningApp(t, &bean.Bean{ID: "one", Title: "One", Body: body})
	pressKeys(a, "tab", "x", "same", "ctrl+n", "enter")
	const want = "# Café\r\n\r\n- [X] first\r\n  - [ ] same  \r\n  - [x] same  \r\n"
	if b, err := a.core.Get("one"); err != nil || b.Body != want {
		t.Fatalf("wrong duplicate toggled or formatting lost: %+v, %v", b, err)
	}
	if !a.preview.focused || a.preview.bean.Body != want {
		t.Fatal("preview did not refresh in place")
	}
	a.undoLast()
	if b, err := a.core.Get("one"); err != nil || b.Body != body {
		t.Fatalf("undo did not restore original body: %+v, %v", b, err)
	}
}

func TestChecklistFromList(t *testing.T) {
	const body = "- [ ] leave alone\n- [X] reopen"
	a := planningApp(t, &bean.Bean{ID: "one", Title: "One", Body: body})
	pressKeys(a, "x", "esc")
	if b, err := a.core.Get("one"); err != nil || b.Body != body {
		t.Fatalf("cancel changed body: %+v, %v", b, err)
	}
	pressKeys(a, "x", "reopen", "enter")
	if b, err := a.core.Get("one"); err != nil || b.Body != "- [ ] leave alone\n- [ ] reopen" {
		t.Fatalf("did not uncheck filtered task: %+v, %v", b, err)
	}
}

func TestChecklistEmpty(t *testing.T) {
	a := planningApp(t, &bean.Bean{ID: "one", Title: "One", Body: "```\n- [ ] example\n```"})
	pressKeys(a, "x")
	if a.finder != nil || a.list.statusMessage == "" {
		t.Fatalf("expected feedback instead of a picker for a literal example: %s", a.View().Content)
	}
}

func TestChecklistStaleSelection(t *testing.T) {
	a := planningApp(t, &bean.Bean{ID: "one", Title: "One", Body: "- [ ] original"})
	pressKeys(a, "x")
	replacement := "- [ ] another task"
	if err := a.updateBean("one", model.UpdateBeanInput{Body: &replacement}); err != nil {
		t.Fatal(err)
	}
	a.Update(beansChangedMsg{})
	pressKeys(a, "enter")
	if b, err := a.core.Get("one"); err != nil || b.Body != replacement || a.list.statusMessage == "" {
		t.Fatalf("stale selection wasn't rejected: %+v, %v, %s", b, err, a.View().Content)
	}
}

func TestChecklistUnwatchedEdit(t *testing.T) {
	for _, tc := range []struct {
		name           string
		requireIfMatch bool
	}{{"required", true}, {"optional", false}} {
		t.Run(tc.name, func(t *testing.T) {
			b := &bean.Bean{ID: "one", Title: "One", Body: "- [ ] original"}
			a := planningApp(t, b)
			a.config.Beans.RequireIfMatch = tc.requireIfMatch
			pressKeys(a, "x")
			path := a.core.FullPath(b)
			const replacement = "---\ntitle: Edited\nstatus: todo\n---\n\n- [ ] newer\n"
			if err := os.WriteFile(path, []byte(replacement), 0600); err != nil {
				t.Fatal(err)
			}
			pressKeys(a, "enter")
			if data, err := os.ReadFile(path); err != nil || string(data) != replacement || a.list.statusMessage == "" {
				t.Fatalf("disk edit wasn't protected: %q, %v, %s", data, err, a.View().Content)
			}
		})
	}
}

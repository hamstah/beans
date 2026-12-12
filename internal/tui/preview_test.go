package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/hmans/beans/pkg/bean"
)

func TestPreviewView(t *testing.T) {
	b := &bean.Bean{
		ID:       "beans-test",
		Title:    "Test Bean",
		Status:   "todo",
		Type:     "feature",
		Priority: "high",
		Tags:     []string{"frontend", "design"},
		Body:     "## Summary\n\nThis is the body.",
	}

	preview := newPreviewModel(b, 60, 20)
	view := preview.View()

	// Should contain the title
	if !strings.Contains(view, "Test Bean") {
		t.Error("preview should contain bean title")
	}

	// Should contain the ID
	if !strings.Contains(view, "beans-test") {
		t.Error("preview should contain bean ID")
	}

	// Should contain status
	if !strings.Contains(view, "todo") {
		t.Error("preview should contain status")
	}

	// Should contain type
	if !strings.Contains(view, "feature") {
		t.Error("preview should contain type")
	}

	if !strings.Contains(view, "Summary") || strings.Contains(view, "##") {
		t.Errorf("expected a rendered heading in preview:\n%s", view)
	}
}

func TestMarkdownHeadings(t *testing.T) {
	for level := 1; level <= 6; level++ {
		md := strings.Repeat("#", level) + " Changes\n\nFix #42 in `serve.go`."
		lines := strings.Split(ansi.Strip(renderMarkdownBody(md, 40)), "\n")
		if len(lines) != 2 || strings.TrimRight(lines[0], " ") != "Changes" ||
			strings.TrimRight(lines[1], " ") != "Fix #42 in serve.go." {
			t.Errorf("level %d: heading and paragraph should align without markup: %q", level, lines)
		}
	}
}

func TestMarkdownListsAndCode(t *testing.T) {
	md := "## Plan\n\n- First\n  - Nested\n- Last\n\n```sh\n## literal\n  echo hello\n```\n"
	body := ansi.Strip(renderMarkdownBody(md, 24))
	for _, want := range []string{" • First", "   • Nested", " • Last", "  ## literal", "    echo hello"} {
		if !strings.Contains(body, want) {
			t.Errorf("missing %q in:\n%s", want, body)
		}
	}
	code := ansi.Strip(renderMarkdownBody("```text\n  first\n  second\n```", 24))
	if !strings.HasPrefix(code, "    first") || !strings.Contains(code, "\n    second") {
		t.Errorf("leading code block lost indentation: %q", code)
	}
	long := renderMarkdownBody("```go\n"+strings.Repeat("x", 50)+"\n```", 24)
	if lipgloss.Width(long) > 24 || strings.Count(ansi.Strip(long), "x") != 50 {
		t.Fatalf("code did not fit the panel intact: %q", long)
	}
}

func TestPreviewViewEmpty(t *testing.T) {
	preview := newPreviewModel(nil, 60, 20)
	view := preview.View()

	if !strings.Contains(view, "No bean selected") {
		t.Error("empty preview should show 'No bean selected'")
	}
}

func TestPreviewViewWithTags(t *testing.T) {
	b := &bean.Bean{
		ID:     "beans-test",
		Title:  "Bean with Tags",
		Status: "in-progress",
		Type:   "bug",
		Tags:   []string{"urgent", "backend"},
		Body:   "Test body",
	}

	preview := newPreviewModel(b, 60, 20)
	view := preview.View()

	// Should show tags
	if !strings.Contains(view, "urgent") || !strings.Contains(view, "backend") {
		t.Error("preview should display tags")
	}
}

func TestPreviewViewWithPriority(t *testing.T) {
	b := &bean.Bean{
		ID:       "beans-test",
		Title:    "High Priority Bean",
		Status:   "todo",
		Type:     "task",
		Priority: "critical",
		Body:     "Important work",
	}

	preview := newPreviewModel(b, 60, 20)
	view := preview.View()

	// Should show priority
	if !strings.Contains(view, "critical") {
		t.Error("preview should display priority when not normal")
	}
}

func TestPreviewViewEmptyBody(t *testing.T) {
	b := &bean.Bean{
		ID:     "beans-test",
		Title:  "Bean without body",
		Status: "todo",
		Type:   "task",
		Body:   "",
	}

	preview := newPreviewModel(b, 60, 20)
	view := preview.View()

	// Should show placeholder for empty body
	if !strings.Contains(view, "No description") {
		t.Error("preview should show 'No description' for empty body")
	}
}

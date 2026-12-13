package tui

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/hamstah/beans/pkg/bean"
)

var updateScreens = flag.Bool("update-screens", false, "refresh terminal layout snapshots in testdata")

func TestTerminalScreens(t *testing.T) {
	for _, tt := range []struct {
		name          string
		width, height int
		keys          []string
	}{
		{"tree", 46, 11, []string{"j"}},
		{"backlog", 92, 16, []string{"2"}},
		{"board-preview", 148, 19, []string{"3"}},
		{"new-bean", 56, 15, []string{"c"}},
		{"edit-bean", 108, 23, []string{"E"}},
	} {
		t.Run(fmt.Sprintf("%s-%dx%d", tt.name, tt.width, tt.height), func(t *testing.T) {
			a := planningApp(t, &bean.Bean{ID: "ride", Title: "Plan a ride", Type: "epic", Body: "## Route\n\n- [ ] Pick a trail\n- [x] Check the weather"}, &bean.Bean{ID: "map", Title: "Choose the trail", Parent: "ride", Priority: "high", Tags: []string{"outdoors"}, BlockedBy: []string{"gps"}}, &bean.Bean{ID: "gps", Title: "Charge GPS", Status: "in-progress"}, &bean.Bean{ID: "forecast", Title: "Check weather", Status: "completed", Parent: "ride"})
			for _, b := range a.list.all {
				b.CreatedAt, b.UpdatedAt = nil, nil
			}
			a.Update(tea.WindowSizeMsg{Width: tt.width, Height: tt.height})
			a.jumpTo("ride")
			pressKeys(a, tt.keys...)
			screen := a.View().Content
			if lipgloss.Width(screen) > tt.width || lipgloss.Height(screen) > tt.height {
				t.Fatalf("screen overflow: %dx%d\n%s", lipgloss.Width(screen), lipgloss.Height(screen), ansi.Strip(screen))
			}
			// Ignore terminal color capability and padding at the right edge only.
			lines := strings.Split(ansi.Strip(screen), "\n")
			for i, line := range lines {
				lines[i] = strings.TrimRight(line, " ")
			}
			got := strings.Join(lines, "\n") + "\n"
			file := filepath.Join("testdata", filepath.Base(t.Name())+".golden")
			if *updateScreens {
				if err := os.MkdirAll(filepath.Dir(file), 0755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(file, []byte(got), 0644); err != nil {
					t.Fatal(err)
				}
				return
			}
			want, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			if got != string(want) {
				t.Fatalf("%s changed\nwant:\n%s\ngot:\n%s", file, want, got)
			}
		})
	}
}

func TestResponsiveTypeLabels(t *testing.T) {
	a := planningApp(t, &bean.Bean{ID: "plugins-abcd", Title: "Replay", Type: "feature"})
	a.saved.HidePreview = true
	for _, mode := range []string{"1", "2", "3"} {
		pressKeys(a, mode)
		for _, size := range []struct {
			width int
			full  bool
		}{{108, mode != "2"}, {75, false}, {240, true}} {
			a.Update(tea.WindowSizeMsg{Width: size.width, Height: 20})
			view := ansi.Strip(a.View().Content)
			if !strings.Contains(view, "\uf005") || strings.Contains(view, "\uf005 feature") != size.full || (!size.full && strings.Contains(view, "\uf005 f")) {
				t.Fatalf("unexpected type label in view %s at width %d:\n%s", mode, size.width, view)
			}
		}
	}
}

func TestMarkdownRevisit(t *testing.T) {
	for _, test := range []struct {
		body  string
		width int
	}{{"## Original", 40}, {"## Revised", 40}, {strings.Repeat("Wide ", 12), 14}, {"## Original", 40}} {
		view := ansi.Strip(renderMarkdownBody(test.body, test.width))
		if lipgloss.Width(view) > test.width || strings.Join(strings.Fields(view), " ") != strings.TrimSpace(strings.TrimPrefix(test.body, "## ")) {
			t.Fatalf("stale or incorrectly wrapped Markdown: %q", view)
		}
	}
}

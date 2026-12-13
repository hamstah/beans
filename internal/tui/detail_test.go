package tui

import (
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/hamstah/beans/pkg/bean"
	"github.com/hamstah/beans/pkg/beancore"
	"github.com/hamstah/beans/pkg/beangraph"
	"github.com/hamstah/beans/pkg/config"
)

func detailSnapshot(t *testing.T, cfg *config.Config, beans ...*bean.Bean) *listModel {
	t.Helper()
	core := beancore.New(t.TempDir(), cfg)
	t.Cleanup(func() { core.Close() })
	for _, b := range beans {
		if err := core.Create(b, beancore.WithPersist(false)); err != nil {
			t.Fatal(err)
		}
	}
	list := newListModel(&beangraph.CoreResolver{Core: core}, cfg)
	if err := list.reload(""); err != nil {
		t.Fatal(err)
	}
	return &list
}

func TestMarkdownReferences(t *testing.T) {
	for _, tc := range []struct {
		name   string
		prefix string
		length int
		body   string
		ids    []string
	}{
		{
			name:   "configured IDs and custom IDs in first mention order",
			prefix: "team-x-",
			length: 6,
			body:   "See **team-x-a1b2c3**, [design](RFC_alpha-12), `team-x-a1b2c3` and [file](.beans/team-x-d4e5f6--topic.md).",
			ids:    []string{"team-x-a1b2c3", "RFC_alpha-12", "team-x-d4e5f6"},
		},
		{
			name:   "unprefixed IDs and repeated punctuation",
			length: 3,
			body:   "[[a7b]], (a7b) [next](xyz) missing",
			ids:    []string{"a7b", "xyz"},
		},
		{
			name:   "no partial matches or implicit shorthand in prose",
			prefix: "project-",
			length: 4,
			body:   "work notproject-work project-work2 project-work-more project-work_suffix project-unknown",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := config.DefaultWithPrefix(tc.prefix)
			cfg.Beans.IDLength = tc.length
			beans := []*bean.Bean{{ID: "project-work"}}
			for _, id := range tc.ids {
				beans = append(beans, &bean.Bean{ID: id})
			}
			snapshot := detailSnapshot(t, cfg, beans...)
			var ids []string
			for _, ref := range markdownReferences(tc.body, snapshot.byID) {
				ids = append(ids, ref.ID)
			}
			if !slices.Equal(ids, tc.ids) {
				t.Errorf("references = %v, want %v", ids, tc.ids)
			}
		})
	}
}

func TestDetailMetadataAndRelationships(t *testing.T) {
	cfg := config.DefaultWithPrefix("team-")
	b := &bean.Bean{
		ID: "team-main", Title: "Release plan", Status: "in-progress", Type: "feature", Priority: "high",
		Path: "work/team-main--release-plan.md", Tags: []string{"v2", "docs"},
		Parent: "team-root", Blocking: []string{"team-next", "team-next"}, BlockedBy: []string{"team-prev"},
		Body: "See team-root, team-main, team-next, team-prev, team-kid1, team-ref1, team-ref1.",
	}
	snapshot := detailSnapshot(t, cfg, b,
		&bean.Bean{ID: "team-root"}, &bean.Bean{ID: "team-next"},
		&bean.Bean{ID: "team-kid1", Parent: b.ID, Title: "Second child", Status: "todo", Priority: "high"},
		&bean.Bean{ID: "team-kid2", Parent: b.ID, Title: "First child", Status: "todo", Order: "a0"},
		&bean.Bean{ID: "team-prev", Blocking: []string{b.ID}}, &bean.Bean{ID: "team-ref1"},
	)
	created := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	updated := created.Add(2 * time.Hour)
	b.CreatedAt, b.UpdatedAt = &created, &updated
	m := newDetailModel(b, snapshot, 120, 32)
	view := ansi.Strip(m.View())
	for _, text := range []string{
		b.Title, b.Status, b.Type, b.Priority, b.Path, "v2", "docs",
		"Created: 2026-01-02T03:04:05Z", "Updated: 2026-01-02T05:04:05Z",
		"Parent: 1", "Children: 2", "Blocked by: 1", "Blocking: 1", "References: 1",
		"E form", "a archive",
	} {
		if !strings.Contains(view, text) {
			t.Errorf("detail missing %q:\n%s", text, view)
		}
	}
	first, second := strings.Index(view, "First child"), strings.Index(view, "Second child")
	if first < 0 || second < first {
		t.Errorf("linked children should respect manual order before priority:\n%s", view)
	}
	if len(m.links) != 6 {
		t.Fatalf("expected 5 explicit relationships and 1 additional reference, got %d links", len(m.links))
	}
	m, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyTab})
	if _, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter}); cmd != nil {
		t.Fatal("enter in the description should not follow a link")
	}
	m, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyTab})
	for range len(m.links) - 1 {
		m, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	}
	m, _ = m.Update(tea.WindowSizeMsg{Width: 40, Height: 9})
	_, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("enter on a Markdown reference did not navigate")
	}
	selected, ok := cmd().(selectBeanMsg)
	if !ok || selected.bean.ID != "team-ref1" {
		t.Errorf("wrong target after resize: %+v", selected)
	}
}

func TestDetailFitsTerminal(t *testing.T) {
	cfg := config.Default()
	longTitle := strings.Repeat("宽 long title ", 40) + "\nsecond line"
	ref := &bean.Bean{ID: "custom-ID", Title: longTitle}
	snapshot := detailSnapshot(t, cfg, ref)
	b := &bean.Bean{ID: "main", Title: longTitle, Status: "todo", Body: "custom-ID\n\n" + strings.Repeat("word ", 90) + "tail"}
	m := newDetailModel(b, snapshot, 0, 0)
	for _, size := range []tea.WindowSizeMsg{
		{Width: 82, Height: 24}, {Width: 25, Height: 14}, {Width: 32, Height: 6},
		{Width: 9, Height: 3}, {Width: 1, Height: 1}, {Width: 100, Height: 18},
	} {
		m, _ = m.Update(size)
		for range 2 {
			view := m.View()
			if !utf8.ValidString(view) || lipgloss.Width(view) > size.Width || lipgloss.Height(view) > size.Height {
				t.Fatalf("detail %dx%d exceeds %dx%d or contains invalid UTF-8:\n%s", lipgloss.Width(view), lipgloss.Height(view), size.Width, size.Height, ansi.Strip(view))
			}
			m, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyTab})
		}
	}
	m, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyTab})
	m, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyPgDown})
	if !strings.Contains(ansi.Strip(m.View()), "tail") {
		t.Error("end of description is unreachable after resizing")
	}
	m.statusMessage = "Error: edit failed\n" + strings.Repeat("reason ", 40)
	view := ansi.Strip(m.View())
	if !strings.Contains(view, "Error: edit failed") || lipgloss.Width(view) > m.width || lipgloss.Height(view) > m.height {
		t.Errorf("diagnostic did not fit in the footer:\n%s", view)
	}
}

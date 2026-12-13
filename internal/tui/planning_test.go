package tui

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/hamstah/beans/pkg/bean"
	"github.com/hamstah/beans/pkg/beancore"
	"github.com/hamstah/beans/pkg/beangraph/model"
	"github.com/hamstah/beans/pkg/config"
)

func planningApp(t *testing.T, beans ...*bean.Bean) *App {
	t.Helper()
	cfg := config.Default()
	cfg.Beans.RequireIfMatch = true
	core := beancore.New(t.TempDir(), cfg)
	for _, b := range beans {
		if b.Status == "" {
			b.Status = "todo"
		}
		if b.Type == "" {
			b.Type = "task"
		}
		if err := core.Create(b); err != nil {
			t.Fatal(err)
		}
	}
	a := New(core, cfg)
	a.Init()
	a.Update(tea.WindowSizeMsg{Width: 132, Height: 22})
	return a
}

func testKey(k string) tea.KeyPressMsg {
	switch k {
	case "enter":
		return tea.KeyPressMsg{Code: tea.KeyEnter}
	case "tab":
		return tea.KeyPressMsg{Code: tea.KeyTab}
	case "shift+tab":
		return tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift}
	case "esc":
		return tea.KeyPressMsg{Code: tea.KeyEsc}
	case "left":
		return tea.KeyPressMsg{Code: tea.KeyLeft}
	case "right":
		return tea.KeyPressMsg{Code: tea.KeyRight}
	case "up":
		return tea.KeyPressMsg{Code: tea.KeyUp}
	case "down":
		return tea.KeyPressMsg{Code: tea.KeyDown}
	case "backspace":
		return tea.KeyPressMsg{Code: tea.KeyBackspace}
	case "space":
		k = " "
	}
	if sym, ok := strings.CutPrefix(k, "ctrl+"); ok && len(sym) == 1 {
		return tea.KeyPressMsg{Mod: tea.ModCtrl, Code: rune(sym[0])}
	}
	if sym, ok := strings.CutPrefix(k, "alt+"); ok && len(sym) == 1 {
		return tea.KeyPressMsg{Mod: tea.ModAlt, Code: rune(sym[0])}
	}
	return tea.KeyPressMsg{Text: k, Code: []rune(k)[0]}
}

func pressKeys(a *App, keys ...string) {
	for _, key := range keys {
		msg := testKey(key)
		_, cmd := a.Update(msg)
		// Only consume action messages, not asynchronous input blink timers.
		if cmd != nil && (key == "ctrl+s" || key == "ctrl+t" || key == "ctrl+n" || key == "ctrl+d" || (key == "enter" && a.state != viewForm && a.finder == nil) || key == "esc") {
			a.Update(cmd())
		}
	}
}

func TestPickerActions(t *testing.T) {
	a := planningApp(t,
		&bean.Bean{ID: "one", Title: "One", Priority: "normal", Tags: []string{"quick"}},
		&bean.Bean{ID: "plan", Title: "Plan", Type: "epic", Tags: []string{"docs"}},
	)
	ids := []string{"one"}
	a.Update(openStatusPickerMsg{ids, "One", "todo"})
	pressKeys(a, "j", "esc")
	if b, err := a.core.Get("one"); err != nil || b.Status != "todo" || a.state != viewList {
		t.Fatalf("cancel changed status: %+v, %v", b, err)
	}
	a.Update(openStatusPickerMsg{ids, "One", "todo"})
	pressKeys(a, "j", "enter")
	a.Update(openTypePickerMsg{ids, "One", "task"})
	pressKeys(a, "k", "enter")
	a.Update(openPriorityPickerMsg{ids, "One", "normal"})
	pressKeys(a, "k", "enter")
	a.Update(openParentPickerMsg{ids, "One", []string{"feature"}, ""})
	pressKeys(a, "j", "enter")
	b, err := a.core.Get("one")
	if err != nil || b.Status != "draft" || b.Type != "feature" || b.Priority != "high" || b.Parent != "plan" {
		t.Fatalf("unexpected result: %+v, %v\n%s", b, err, a.View().Content)
	}
	a.Update(openTagPickerMsg{})
	pressKeys(a, "/", "q", "enter", "enter")
	rows := a.list.lanes[0].rows
	if a.list.tagFilter != "quick" || len(rows) != 2 || rows[0].Matched || !rows[1].Matched || rows[1].Bean.ID != "one" {
		t.Fatalf("tag search did not apply: %s", a.View().Content)
	}
}

func TestStatusPickerShowsChoicesBeforeCurrent(t *testing.T) {
	a := planningApp(t, &bean.Bean{ID: "one", Title: "One", Status: "completed"})
	a.Update(openStatusPickerMsg{[]string{"one"}, "One", "completed"})
	for _, size := range []tea.WindowSizeMsg{{Width: 40, Height: 11}, {Width: 87, Height: 26}} {
		a.Update(size)
		if view := ansi.Strip(a.View().Content); !strings.Contains(view, "❯ completed") || (size.Width == 87 && !strings.Contains(view, "todo —")) {
			t.Fatalf("missing current status or hidden options at %v:\n%s", size, view)
		}
	}
	pressKeys(a, "/", "missing", "enter")
	if !a.typing() {
		t.Fatal("empty search must not accept a different option")
	}
	pressKeys(a, "esc", "esc")
	if a.state != viewList {
		t.Fatal("Esc should clear search, then dismiss the picker")
	}
}

func TestBlockingPickerFilterAndCancel(t *testing.T) {
	a := planningApp(t,
		&bean.Bean{ID: "task", Title: "Task", Blocking: []string{"old"}},
		&bean.Bean{ID: "old", Title: "Old"},
		&bean.Bean{ID: "new", Title: "New"},
	)
	open := openBlockingPickerMsg{"task", "Task", []string{"old"}}
	a.Update(open)
	pressKeys(a, " ", "esc")
	if b, err := a.core.Get("task"); err != nil || len(b.Blocking) != 1 || b.Blocking[0] != "old" {
		t.Fatalf("cancellation lost existing links: %+v, %v", b, err)
	}
	a.Update(open)
	pressKeys(a, " ", "/", "zzzz")
	a.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	pressKeys(a, "esc", "/", "new", "enter", " ", "enter")
	if b, err := a.core.Get("task"); err != nil || len(b.Blocking) != 1 || b.Blocking[0] != "new" {
		t.Fatalf("incorrect blocking changes: %+v, %v\n%s", b, err, a.View().Content)
	}
}

func TestArchiveDefaultsToCancel(t *testing.T) {
	a := planningApp(t, &bean.Bean{ID: "done", Title: "Done", Status: "completed"})
	pressKeys(a, "a", "enter")
	if a.core.IsArchived("done") || a.state != viewList {
		t.Fatal("Enter should default to cancel")
	}
	pressKeys(a, "a")
	a.Update(tea.KeyPressMsg{Code: tea.KeyLeft})
	pressKeys(a, "enter")
	if !a.core.IsArchived("done") {
		t.Fatal("selecting Archive and pressing Enter should archive")
	}
}

func TestArchiveConfirmationAndToggle(t *testing.T) {
	a := planningApp(t, &bean.Bean{ID: "done", Title: "Done", Status: "completed"}, &bean.Bean{ID: "skip", Title: "Skip", Status: "scrapped"}, &bean.Bean{ID: "active", Title: "Active"})
	pressKeys(a, "a")
	if a.state != viewList || a.core.IsArchived("active") {
		t.Fatal("active bean must not be archived")
	}
	pressKeys(a, "j", " ", " ", "a", "n")
	if a.core.IsArchived("done") || a.core.IsArchived("skip") {
		t.Fatal("cancelled archive moved files")
	}
	pressKeys(a, "a", "y")
	if !a.core.IsArchived("done") || !a.core.IsArchived("skip") || len(a.list.lanes[0].rows) != 1 {
		t.Fatalf("batch archive: %s", a.View().Content)
	}
	pressKeys(a, "A")
	if !strings.Contains(a.View().Content, "[archived] Done") || !strings.Contains(a.View().Content, "[archived] Skip") {
		t.Fatal(a.View().Content)
	}
	pressKeys(a, "A", "3")
	if len(a.list.lanes[2].rows) != 0 {
		t.Fatal("hidden archive leaked onto board")
	}
}

func TestArchiveMatchingFinalStates(t *testing.T) {
	a := planningApp(t,
		&bean.Bean{ID: "done", Title: "Route planner", Status: "completed"},
		&bean.Bean{ID: "skip", Title: "Route export", Status: "scrapped"},
		&bean.Bean{ID: "active", Title: "Route editor", Status: "in-progress"},
		&bean.Bean{ID: "other", Title: "Map search", Status: "scrapped"},
	)
	pressKeys(a, "/", "Route", "enter", "ctrl+a")
	if a.state != viewArchive || len(a.archiveIDs) != 2 {
		t.Fatalf("expected confirmation for both matching final states, got %v", a.archiveIDs)
	}
	pressKeys(a, "y")
	if !a.core.IsArchived("done") || !a.core.IsArchived("skip") || a.core.IsArchived("active") || a.core.IsArchived("other") {
		t.Fatalf("bulk archive ignored status or filter: %s", a.View().Content)
	}
}

func TestArchiveMatchingAndChangedStatus(t *testing.T) {
	a := planningApp(t, &bean.Bean{ID: "one", Title: "Alpha", Status: "completed"}, &bean.Bean{ID: "two", Title: "Beta", Status: "completed"})
	pressKeys(a, "3", "/", "Alpha", "enter", "ctrl+a")
	if a.state != viewArchive || len(a.archiveIDs) != 1 {
		t.Fatalf("archive targets: %v", a.archiveIDs)
	}
	status := "todo"
	if err := a.updateBean("one", model.UpdateBeanInput{Status: &status}); err != nil {
		t.Fatal(err)
	}
	a.Update(beansChangedMsg{})
	pressKeys(a, "y")
	if a.core.IsArchived("one") || !strings.Contains(a.View().Content, "no longer eligible") {
		t.Fatal(a.View().Content)
	}
	pressKeys(a, "esc", "ctrl+a", "y")
	if !a.core.IsArchived("two") || a.core.IsArchived("one") {
		t.Fatal("bulk archive did not respect completed status")
	}
}

func TestPlanningModesAndFilters(t *testing.T) {
	a := planningApp(t, &bean.Bean{ID: "root", Title: "Platform", Type: "epic"}, &bean.Bean{ID: "child", Title: "Keyboard", Type: "bug", Parent: "root", Tags: []string{"quick-fix"}, Status: "in-progress"}, &bean.Bean{ID: "draft", Title: "Sketch", Status: "draft"}, &bean.Bean{ID: "done", Title: "Shipped", Status: "completed"})
	pressKeys(a, "2")
	if len(a.list.lanes[0].rows) != 2 || !strings.Contains(a.View().Content, "Todo (1)") || !strings.Contains(a.View().Content, "Draft (1)") || strings.Contains(a.View().Content, "Shipped") {
		t.Fatal(a.View().Content)
	}
	for _, term := range []string{"BUG", "In-PROGRESS", "quick", "child", "keyboard"} {
		pressKeys(a, "/", term, "enter")
		rows := a.list.lanes[0].rows
		if len(rows) != 2 || rows[0].Matched || !rows[1].Matched || len(a.list.lanes[1].rows) != 0 {
			t.Fatalf("%s: %s", term, a.View().Content)
		}
		pressKeys(a, "esc")
	}
	pressKeys(a, "/", "quick", "enter", "3")
	if a.list.currentID() != "child" || len(a.list.lanes[0].rows) > 0 {
		t.Fatal(a.View().Content)
	}
	pressKeys(a, "esc", "h", "L")
	if a.list.currentID() != "root" || a.list.column != 1 || a.list.current().Status != "in-progress" {
		t.Fatal(a.View().Content)
	}
	pressKeys(a, "J")
	if a.list.lanes[1].control.Index() != 1 || a.list.currentID() != "root" {
		t.Fatal(a.View().Content)
	}
	pressKeys(a, "H")
	if a.list.current().Status != "todo" || a.list.current().Order != "" {
		t.Fatal(a.View().Content)
	}
}

func TestTreeBranchNavigation(t *testing.T) {
	a := planningApp(t,
		&bean.Bean{ID: "root", Title: "Roadmap", Type: "epic"},
		&bean.Bean{ID: "feature", Title: "Search", Type: "feature", Parent: "root"},
		&bean.Bean{ID: "leaf", Title: "Find names", Parent: "feature"},
	)
	pressKeys(a, "l", "l")
	if a.list.currentID() != "leaf" || !strings.Contains(ansi.Strip(a.View().Content), "╰──") {
		t.Fatal(a.View().Content)
	}
	a.Update(tea.KeyPressMsg{Code: tea.KeyLeft})
	if a.list.currentID() != "feature" {
		t.Fatal(a.View().Content)
	}
	pressKeys(a, "h", "h", "h")
	if a.list.currentID() != "root" || strings.Contains(a.View().Content, "Find names") || strings.Contains(a.View().Content, "Search") {
		t.Fatal(a.View().Content)
	}
	a.Update(tea.KeyPressMsg{Code: tea.KeyRight})
	if a.list.currentID() != "root" || !strings.Contains(a.View().Content, "Search") || strings.Contains(a.View().Content, "Find names") {
		t.Fatal(a.View().Content)
	}
	pressKeys(a, "l", "/", "Find names", "enter", "l")
	if a.list.currentID() != "leaf" || !strings.Contains(a.View().Content, "Find names") {
		t.Fatal(a.View().Content)
	}
	pressKeys(a, "esc")
	if a.list.currentID() != "feature" || strings.Contains(a.View().Content, "Find names") {
		t.Fatal(a.View().Content)
	}
	pressKeys(a, "z", "l", "enter")
	if a.state != viewDetail || a.detail.bean.ID != "leaf" {
		t.Fatal(a.View().Content)
	}
}

func TestBacklogFoldsAndMarks(t *testing.T) {
	a := planningApp(t,
		&bean.Bean{ID: "root", Title: "Roadmap", Type: "epic"},
		&bean.Bean{ID: "child", Title: "Nested task", Parent: "root"},
		&bean.Bean{ID: "draft", Title: "Idea", Status: "draft"},
	)
	pressKeys(a, "2", "j", " ", "g", "g", "z", "l")
	if a.list.currentID() != "draft" || strings.Contains(a.View().Content, "Nested task") || len(a.list.selectedBeans) != 0 {
		t.Fatal(a.View().Content)
	}
	pressKeys(a, "1")
	if !strings.Contains(a.View().Content, "Nested task") {
		t.Fatal("backlog fold leaked into tree")
	}
	pressKeys(a, "2", "h")
	a.Update(beansChangedMsg{})
	if a.list.currentID() != "root" || strings.Contains(a.View().Content, "Nested task") {
		t.Fatal(a.View().Content)
	}
	pressKeys(a, "z", "j")
	if a.list.currentID() != "child" {
		t.Fatal(a.View().Content)
	}
}

func TestTreePageKeepsAncestorGuides(t *testing.T) {
	beans := []*bean.Bean{{ID: "root", Title: "Main", Type: "epic"}}
	for i := range 15 {
		beans = append(beans, &bean.Bean{ID: fmt.Sprintf("leaf-%02d", i), Title: fmt.Sprintf("Child %02d", i), Parent: "root"})
	}
	a := planningApp(t, beans...)
	a.Update(tea.WindowSizeMsg{Width: 65, Height: 10})
	pressKeys(a, "G")
	for _, size := range []tea.WindowSizeMsg{{Width: 55, Height: 11}, {Width: 92, Height: 9}} {
		a.Update(size)
		v := ansi.Strip(a.View().Content)
		if !strings.Contains(v, "╰──   leaf-14") || !strings.Contains(v, "Child 14") || lipgloss.Width(v) > size.Width || lipgloss.Height(v) != size.Height {
			t.Fatal(v)
		}
	}
	pressKeys(a, "h", "z")
	if a.list.currentID() != "root" || strings.Contains(a.View().Content, "Child") {
		t.Fatal(a.View().Content)
	}
}

func TestSelectionSpansColoredFields(t *testing.T) {
	// Supply colored fields even when the test runner has no terminal.
	for _, tc := range []struct {
		name, line string
		board      bool
	}{
		{"tree", "\x1b[90m└─\x1b[0m\x1b[35mchild\x1b[0m  \x1b[34mtask\x1b[0m  Fix layout", false},
		{"board", "\x1b[33m!\x1b[0m child · \x1b[34mtask\x1b[0m", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			selected, normal := selectedRowStyle(48), lipgloss.NewStyle()
			if tc.board {
				styles := laneDelegate(true, true, 48, 12).Styles
				selected, normal = styles.SelectedDesc, styles.NormalDesc
			}
			if row := selected.Render(tc.line); !strings.Contains(row, ansi.Strip(tc.line)) {
				t.Errorf("selection interrupted by field styles: %q", row)
			}
			if row := normal.Render(tc.line); !strings.Contains(row, tc.line) {
				t.Errorf("unselected fields lost their colors: %q", row)
			}
		})
	}
}

func TestPlanningPanelsAlign(t *testing.T) {
	a := planningApp(t, &bean.Bean{ID: "one", Title: "Alpha", Body: strings.Repeat("long line\n\n", 40)})
	for _, height := range []int{24, 11} {
		a.Update(tea.WindowSizeMsg{Width: 140, Height: height})
		for i, key := range []string{"1", "2", "3"} {
			pressKeys(a, key)
			lines := strings.Split(a.View().Content, "\n")
			panels := i + 2 // lanes plus preview
			if len(lines) != height || strings.Count(lines[1], "╭") != panels || strings.Count(lines[height-2], "╰") != panels {
				t.Fatalf("misaligned panels at height %d:\n%s", height, a.View().Content)
			}
		}
	}
}

func TestPlanningPageSelection(t *testing.T) {
	var beans []*bean.Bean
	for i := range 25 {
		beans = append(beans, &bean.Bean{ID: fmt.Sprintf("work-%02d", i), Title: fmt.Sprintf("Issue %02d", i)})
	}
	a := planningApp(t, beans...)
	pressKeys(a, "3", "v")
	a.Update(tea.KeyPressMsg{Code: tea.KeyPgDown})
	if id := a.list.currentID(); id == "work-00" || !strings.Contains(ansi.Strip(a.View().Content), id) {
		t.Fatalf("page navigation didn't reveal selection %q:\n%s", id, a.View().Content)
	}
	pressKeys(a, "G")
	for _, size := range []tea.WindowSizeMsg{{Width: 80, Height: 16}, {Width: 45, Height: 9}, {Width: 150, Height: 28}} {
		a.Update(size)
		if a.list.currentID() != "work-24" || !strings.Contains(ansi.Strip(a.View().Content), "Issue 24") {
			t.Fatalf("lost last card on resize: %s", a.View().Content)
		}
	}
	pressKeys(a, "/", "work-01", "enter")
	if a.list.currentID() != "work-01" || strings.Contains(ansi.Strip(a.View().Content), "Issue 24") {
		t.Fatal(a.View().Content)
	}
	pressKeys(a, "esc", "g", "g")
	if a.list.currentID() != "work-00" {
		t.Fatal(a.View().Content)
	}
}

func TestShortcutsReachableInSmallTerminal(t *testing.T) {
	a := planningApp(t, &bean.Bean{ID: "one", Title: "Alpha"})
	a.Update(tea.WindowSizeMsg{Width: 46, Height: 11})
	pressKeys(a, "?")
	if !strings.Contains(ansi.Strip(a.View().Content), "Keyboard shortcuts") {
		t.Fatal(a.View().Content)
	}
	for !a.helpOverlay.body.AtBottom() {
		before := a.helpOverlay.body.YOffset()
		a.Update(tea.KeyPressMsg{Code: tea.KeyPgDown})
		if a.helpOverlay.body.YOffset() <= before {
			t.Fatal("Page Down did not advance help")
		}
	}
	if v := ansi.Strip(a.View().Content); !strings.Contains(v, "toggle archive") || lipgloss.Height(v) > 11 || lipgloss.Width(v) > 46 {
		t.Fatal(v)
	}
	pressKeys(a, "esc")
	if a.state != viewList || a.list.currentID() != "one" {
		t.Fatal(a.View().Content)
	}
}

func TestPlanningSessionAndPreview(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	a := planningApp(t, &bean.Bean{ID: "one", Title: "Alpha"}, &bean.Bean{ID: "two", Title: "Beta", Body: strings.Repeat("long line\n\n", 40)})
	pressKeys(a, "3", "j", "tab", "j")
	if a.preview.viewport.YOffset() == 0 || a.list.currentID() != "two" {
		t.Fatal("focused preview must scroll without moving the card")
	}
	before := a.previewWidth()
	pressKeys(a, "tab", "]", "/", "task", "enter")
	if a.previewWidth() <= before {
		t.Fatal("preview did not resize")
	}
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
	if b.previewWidth() != a.previewWidth() || b.list.currentID() != "two" || b.list.filter.Value() != "task" || b.list.mode != boardMode {
		t.Fatal(b.View().Content)
	}
	for _, width := range []int{132, 80, 40, 160} {
		b.Update(tea.WindowSizeMsg{Width: width, Height: 22})
		if v := b.View().Content; lipgloss.Width(v) > width || lipgloss.Height(v) != 22 {
			t.Fatalf("size %dx%d in %dx22:\n%s", lipgloss.Width(v), lipgloss.Height(v), width, v)
		}
	}
	pressKeys(b, "v")
	if b.previewWidth() != 0 {
		t.Fatal("preview should be hidden")
	}
}

func TestQuickCreate(t *testing.T) {
	for _, tt := range []struct{ key, status string }{{"ctrl+t", "todo"}, {"ctrl+s", "draft"}} {
		t.Run(tt.key, func(t *testing.T) {
			a := planningApp(t, &bean.Bean{ID: "plan", Title: "Project", Type: "epic"})
			a.config.Beans.DefaultStatus = "draft"
			pressKeys(a, "c", "Publish", "enter", "First", "alt+p", "enter", "Second")
			if !strings.Contains(ansi.Strip(a.form.ModalView("", a.width, a.height)), "plan") {
				t.Fatalf("parent not visible:\n%s", a.View().Content)
			}
			pressKeys(a, tt.key)
			if a.state != viewList || len(a.list.all) != 2 {
				t.Fatal(a.View().Content)
			}
			for _, b := range a.list.all {
				if b.ID != "plan" && (b.Title != "Publish" || b.Body != "First\nSecond" || b.Parent != "plan" || b.Status != tt.status) {
					t.Fatalf("quick create lost input or status: %+v", b)
				}
			}
		})
	}
}

func TestQuickCreateRetryAndParent(t *testing.T) {
	a := planningApp(t, &bean.Bean{ID: "plan", Title: "Project", Type: "epic"})
	pressKeys(a, "c", "alt+p", "alt+p", "tab", "tab", "tab", "right", "ctrl+t")
	if a.state != viewForm || a.form.err == nil || a.form.parent != "" || a.form.status != "draft" {
		t.Fatalf("failed Todo submission should retain the draft and parent toggle:\n%s", a.View().Content)
	}
	pressKeys(a, "esc", "c", "Task", "ctrl+t")
	b := a.list.current()
	if b == nil || b.Title != "Task" || b.Status != "todo" {
		t.Fatalf("title-only create failed:\n%s", a.View().Content)
	}
	pressKeys(a, "c", "Another", "alt+p")
	if a.form.err == nil || a.form.parent != "" || !strings.Contains(a.View().Content, "not task") {
		t.Fatalf("incompatible parent should be rejected:\n%s", a.View().Content)
	}
	pressKeys(a, "esc", "E", "ctrl+t")
	if a.state != viewForm || len(a.list.all) != 2 {
		t.Fatal("the create shortcut submitted an edit")
	}
}

func TestQuickCreateLayout(t *testing.T) {
	a := planningApp(t)
	pressKeys(a, "c", "Create", "enter", "alt+p")
	if a.form.err == nil || a.form.parent != "" {
		t.Fatal("an empty list must not assign a parent")
	}
	pressKeys(a, "Some notes")
	for _, size := range []tea.WindowSizeMsg{{Width: 100, Height: 24}, {Width: 55, Height: 24}, {Width: 40, Height: 10}, {Width: 80, Height: 20}} {
		a.Update(size)
		view := ansi.Strip(a.form.ModalView("", size.Width, size.Height))
		if lipgloss.Width(view) > size.Width || lipgloss.Height(view) > size.Height || !strings.Contains(view, "Some notes") {
			t.Fatalf("lost description at %v:\n%s", size, view)
		}
		if size.Width == 40 {
			continue
		}
		title, kind := strings.Index(view, "Title"), strings.Index(view, "Type")
		if title < 0 || kind <= title || !strings.Contains(view, "Tags") || strings.Contains(view[title:kind], "\n") != (size.Width == 55) {
			t.Fatalf("wrong layout at %v:\n%s", size, view)
		}
	}
	pressKeys(a, " here", "ctrl+t")
	if b := a.list.current(); b == nil || b.Body != "Some notes here" {
		t.Fatalf("resize lost focus: %+v", b)
	}
}

func TestFormAndEditorFailures(t *testing.T) {
	a := planningApp(t, &bean.Bean{ID: "one", Title: "Original"})
	pressKeys(a, "c", "ctrl+s")
	if a.state != viewForm || a.form.err == nil {
		t.Fatal("invalid form dismissed")
	}
	pressKeys(a, "Question?", "ctrl+s")
	if len(a.list.all) != 2 || a.list.current().Title != "Question?" {
		t.Fatal(a.View().Content)
	}
	pressKeys(a, "E", " extra")
	b := a.list.current()
	if err := os.WriteFile(filepath.Join(a.core.Root(), b.Path), []byte("---\ntitle: External\nstatus: todo\n---\n"), 0644); err != nil {
		t.Fatal(err)
	}
	pressKeys(a, "ctrl+s")
	if a.state != viewForm || !strings.Contains(a.View().Content, "Conflict") || !strings.Contains(a.View().Content, "extra") {
		t.Fatal(a.View().Content)
	}
	pressKeys(a, "esc")
	a.Update(editorFinishedMsg{err: errors.New("exit status 1")})
	if !strings.Contains(a.View().Content, "editor: exit status 1") {
		t.Fatal(a.View().Content)
	}
	a.Update(statusSelectedMsg{beanIDs: []string{"missing", "one"}, status: "completed"})
	updated, err := a.core.Get("one")
	if err != nil || updated.Status != "completed" || !strings.Contains(a.View().Content, "Error: missing") {
		t.Fatal(a.View().Content)
	}
}

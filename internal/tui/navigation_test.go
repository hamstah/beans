package tui

import (
	"github.com/hamstah/beans/pkg/bean"
	"testing"
)

func TestJumpAndFocus(t *testing.T) {
	a := planningApp(t, &bean.Bean{ID: "p", Title: "Project", Type: "epic"}, &bean.Bean{ID: "f", Title: "Routes", Parent: "p", Type: "feature"}, &bean.Bean{ID: "x", Title: "Water stops", Parent: "f"}, &bean.Bean{ID: "y", Title: "Unrelated"})
	pressKeys(a, "z", "M")
	if len(a.list.lanes[0].rows) != 2 {
		t.Fatal(a.View().Content)
	}
	pressKeys(a, "z", "R")
	if len(a.list.lanes[0].rows) != 4 {
		t.Fatal(a.View().Content)
	}
	pressKeys(a, "z", "M", "ctrl+p", "wtrst", "enter")
	if a.list.currentID() != "x" {
		t.Fatal(a.View().Content)
	}
	pressKeys(a, "-", "f")
	if a.list.currentID() != "f" || len(a.list.lanes[0].rows) != 2 {
		t.Fatal(a.View().Content)
	}
	pressKeys(a, "-")
	if a.list.currentID() != "p" || len(a.list.lanes[0].rows) != 4 {
		t.Fatal(a.View().Content)
	}
	pressKeys(a, ":", "board", "enter")
	if a.list.mode != boardMode {
		t.Fatal(a.View().Content)
	}
	pressKeys(a, "ctrl+p", "unrelated", "esc")
	if a.finder != nil || a.list.currentID() == "y" {
		t.Fatal(a.View().Content)
	}
}

package beancore

import (
	"maps"
	"path/filepath"
	"testing"

	"github.com/hamstah/beans/pkg/bean"
)

// Compare public results (including source snapshots and duplicate edges) with
// a scan. Include empty buckets so leftover entries can't escape detection.
func assertIncomingIndex(t *testing.T, c *Core) {
	t.Helper()
	want := map[string]map[IncomingLink]int{}
	for id := range c.incoming {
		want[id] = make(map[IncomingLink]int)
	}
	for _, b := range c.All() {
		add := func(id, kind string) {
			if want[id] == nil {
				want[id] = make(map[IncomingLink]int)
			}
			want[id][IncomingLink{b, kind}]++
		}
		if b.Parent != "" {
			add(b.Parent, "parent")
		}
		for _, id := range b.Blocking {
			add(id, "blocking")
		}
		for _, id := range b.BlockedBy {
			add(id, "blocked_by")
		}
	}
	for id, links := range want {
		got := make(map[IncomingLink]int)
		for _, link := range c.FindIncomingLinks(id) {
			got[link]++
		}
		if !maps.Equal(got, links) {
			t.Fatalf("incoming to %s: got %v, scan %v", id, got, links)
		}
	}
}

func TestIncomingIndexLifecycle(t *testing.T) {
	c, _ := setupTestCore(t)
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		assertIncomingIndex(t, c)
	}
	check(c.Create(&bean.Bean{ID: "p", Title: "Parent", Status: "todo", Type: "epic"}))
	check(c.Create(&bean.Bean{ID: "q", Title: "Second", Status: "todo", Type: "epic"}))
	b := &bean.Bean{ID: "a", Path: filepath.Join("area", "a.md"), Title: "Child", Status: "todo", Parent: "p", Blocking: []string{"q", "q"}, BlockedBy: []string{"p"}}
	check(c.Create(b))
	if !c.IsBlocked("q") {
		t.Fatal("active incoming blocker not found")
	}
	b.Parent = "q"
	b.Blocking[0] = "p"
	b.BlockedBy = nil
	b.Status = "completed"
	check(c.Update(b, nil))
	if c.IsBlocked("q") {
		t.Fatal("completed blocker still active")
	}
	check(c.Load())
	check(c.Archive("a"))
	if c.mainPaths["a"] != filepath.Join(ArchiveDir, "a.md") {
		t.Fatal("archive path not updated")
	}
	version, err := c.StoredETag("a")
	if err != nil {
		t.Fatal(err)
	}
	check(c.RestoreArchive("a", b.Path, version))
	if c.mainPaths["a"] != b.Path {
		t.Fatal("original subdirectory not restored")
	}
	check(c.Archive("a"))
	check(c.Unarchive("a"))
	check(c.Archive("a"))
	_, err = c.LoadAndUnarchive("a")
	check(err)
	check(c.Delete("p"))
	_, err = c.FixBrokenLinks()
	check(err)
	removed, err := c.RemoveLinksTo("q")
	check(err)
	if removed != 2 {
		t.Fatalf("removed %d, want parent and blocking", removed)
	}
	check(c.Delete("a"))
	if _, ok := c.mainPaths["a"]; ok {
		t.Fatal("deleted main file still indexed")
	}
}

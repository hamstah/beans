package beancore

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/fsnotify/fsnotify"
)

func writeWatcherBean(t *testing.T, path, parent string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	content := fmt.Sprintf(`---
title: Watched
status: todo
created_at: 2025-01-01T00:00:00Z
parent: %[1]s
blocking: [%[1]s-blocked]
blocked_by: [%[1]s-blocker]
---
`, parent)
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}

// Tests dispatch fsnotify batches synchronously, without starting watcher goroutines.
func assertWatcherIndexes(t *testing.T, c *Core, mainPath, runtimePath, parent string) {
	t.Helper()
	if path, ok := c.mainPaths["watched"]; ok != (mainPath != "") || path != mainPath {
		t.Fatalf("indexed main path = %q (present: %t), want %q", path, ok, mainPath)
	}
	b, err := c.Get("watched")
	if runtimePath == "" {
		if err != ErrNotFound {
			t.Fatalf("expected watched bean to be removed, got %v, %v", b, err)
		}
	} else if err != nil || b.Path != runtimePath || b.Parent != parent {
		t.Fatalf("runtime bean = %+v, %v; want path %q, parent %q", b, err, runtimePath, parent)
	}
	assertIncomingIndex(t, c)
}

func TestMainWatcherIndexes(t *testing.T) {
	c, dir := setupTestCore(t)
	c.watching = true
	const original = "watched--original.md"
	oldPath := filepath.Join(dir, original)
	writeWatcherBean(t, oldPath, "first")
	c.handleChanges(map[string]fsnotify.Op{oldPath: fsnotify.Create})
	assertWatcherIndexes(t, c, original, original, "first")

	writeWatcherBean(t, oldPath, "second")
	c.handleChanges(map[string]fsnotify.Op{oldPath: fsnotify.Remove | fsnotify.Write})
	assertWatcherIndexes(t, c, original, original, "second")

	renamed := filepath.Join(ArchiveDir, "watched--renamed.md")
	newPath := filepath.Join(dir, renamed)
	if err := os.MkdirAll(filepath.Dir(newPath), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(oldPath, newPath); err != nil {
		t.Fatal(err)
	}
	events, unsubscribe := c.Subscribe()
	defer unsubscribe()
	c.handleChanges(map[string]fsnotify.Op{oldPath: fsnotify.Rename, newPath: fsnotify.Create})
	assertWatcherIndexes(t, c, renamed, renamed, "second")
	select {
	case batch := <-events:
		if len(batch) != 1 || batch[0].Type != EventUpdated || batch[0].Bean.Path != renamed {
			t.Fatalf("expected one update for rename, got %+v", batch)
		}
	default:
		t.Fatal("missing rename event")
	}

	c.handleChanges(map[string]fsnotify.Op{oldPath: fsnotify.Remove})
	assertWatcherIndexes(t, c, renamed, renamed, "second")
	if err := os.Remove(newPath); err != nil {
		t.Fatal(err)
	}
	c.handleChanges(map[string]fsnotify.Op{newPath: fsnotify.Remove})
	assertWatcherIndexes(t, c, "", "", "")
}

func newIndexWorktree(t *testing.T) *worktreeWatcher {
	t.Helper()
	root := t.TempDir()
	return &worktreeWatcher{worktreePath: root, beansDir: filepath.Join(root, BeansDir)}
}

func TestWorktreeWatcherIndexes(t *testing.T) {
	c, dir := setupTestCore(t)
	c.watching = true
	main := filepath.Join(ArchiveDir, "watched--main.md")
	mainPath := filepath.Join(dir, main)
	writeWatcherBean(t, mainPath, "main")
	c.handleChanges(map[string]fsnotify.Op{mainPath: fsnotify.Create})
	assertWatcherIndexes(t, c, main, main, "main")

	wt := newIndexWorktree(t)
	const local = "watched--local.md"
	path := filepath.Join(wt.beansDir, local)
	writeWatcherBean(t, path, "branch")
	c.loadWorktreeBeansInitial(wt)
	assertWatcherIndexes(t, c, main, local, "branch")

	// Neither an unmodified copy of main nor a copy identical to the active
	// version should redirect subsequent updates to another worktree.
	for _, parent := range []string{"main", "branch"} {
		other := newIndexWorktree(t)
		writeWatcherBean(t, filepath.Join(other.beansDir, local), parent)
		c.loadWorktreeBeansInitial(other)
		assertWatcherIndexes(t, c, main, local, "branch")
		if !c.IsDirty("watched") || c.WorktreeForBean("watched") != wt.worktreePath {
			t.Fatalf("copy matching %s displaced the active worktree", parent)
		}
	}

	// A rebase restores the main path, even though the slugs differ.
	writeWatcherBean(t, path, "main")
	c.handleWorktreeChanges(wt, map[string]fsnotify.Op{path: fsnotify.Write})
	assertWatcherIndexes(t, c, main, main, "main")
	if c.IsDirty("watched") || c.WorktreeForBean("watched") != "" {
		t.Fatal("rebase did not clear the worktree override")
	}

	writeWatcherBean(t, path, "changed")
	c.handleWorktreeChanges(wt, map[string]fsnotify.Op{path: fsnotify.Write})
	assertWatcherIndexes(t, c, main, local, "changed")
	const moved = "watched--moved.md"
	movedPath := filepath.Join(wt.beansDir, moved)
	if err := os.Rename(path, movedPath); err != nil {
		t.Fatal(err)
	}
	c.handleWorktreeChanges(wt, map[string]fsnotify.Op{path: fsnotify.Rename, movedPath: fsnotify.Create})
	assertWatcherIndexes(t, c, main, moved, "changed")

	if err := os.Remove(movedPath); err != nil {
		t.Fatal(err)
	}
	c.handleWorktreeChanges(wt, map[string]fsnotify.Op{movedPath: fsnotify.Remove})
	assertWatcherIndexes(t, c, main, main, "main")
}

func TestWatcherIndexesWorktreeOnlyRemoval(t *testing.T) {
	const local = "watched--local.md"
	for _, tc := range []struct {
		name        string
		main        string
		lateRemoval bool
	}{
		{name: "never on main"},
		{name: "same slug", main: local},
		{name: "different slug", main: "watched--main.md"},
		{name: "main event arrives last", main: "watched--main.md", lateRemoval: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, dir := setupTestCore(t)
			c.watching = true
			mainPath := filepath.Join(dir, tc.main)
			if tc.main != "" {
				writeWatcherBean(t, mainPath, "main")
				c.handleChanges(map[string]fsnotify.Op{mainPath: fsnotify.Create})
				assertWatcherIndexes(t, c, tc.main, tc.main, "main")
			}

			wt := newIndexWorktree(t)
			path := filepath.Join(wt.beansDir, local)
			writeWatcherBean(t, path, "branch")
			c.handleWorktreeChanges(wt, map[string]fsnotify.Op{path: fsnotify.Create})
			assertWatcherIndexes(t, c, tc.main, local, "branch")
			if tc.main != "" {
				if err := os.Remove(mainPath); err != nil {
					t.Fatal(err)
				}
				if !tc.lateRemoval {
					c.handleChanges(map[string]fsnotify.Op{mainPath: fsnotify.Remove})
					assertWatcherIndexes(t, c, "", local, "branch")
				}
			}

			if err := os.Remove(path); err != nil {
				t.Fatal(err)
			}
			c.handleWorktreeChanges(wt, map[string]fsnotify.Op{path: fsnotify.Write | fsnotify.Remove})
			assertWatcherIndexes(t, c, "", "", "")
			if c.IsDirty("watched") || c.WorktreeForBean("watched") != "" {
				t.Fatal("removed worktree-only bean still dirty or linked")
			}
			if tc.lateRemoval {
				c.handleChanges(map[string]fsnotify.Op{mainPath: fsnotify.Remove})
				assertWatcherIndexes(t, c, "", "", "")
			}
		})
	}
}

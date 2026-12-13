---
# beans-omee
title: Build incoming link index to replace O(n) FindIncomingLinks scan
status: completed
type: task
priority: high
created_at: 2026-03-13T17:49:00Z
updated_at: 2026-12-13T00:36:48Z
parent: beans-oyic
---

`FindIncomingLinks` in `pkg/beancore/links.go` scans every bean for each lookup. `BeanChildren` and `BeanBlockedBy` use it, as do CLI deletion and TUI undo. The TUI’s view-local relationship cache does not replace these lookups.

Index incoming links by target and relationship type. Keep the index consistent on load, edits, deletes, archive/restore, watcher reloads and worktree merges. Compare indexed results with scan results after each transition.

## Summary of Changes

Incoming links are indexed by target, source and kind. Lifecycle and watcher tests compare indexed results with a full scan, including duplicate edges and archive restoration.

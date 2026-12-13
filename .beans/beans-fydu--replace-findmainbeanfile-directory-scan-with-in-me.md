---
# beans-fydu
title: Replace findMainBeanFile directory scan with in-memory lookup
status: completed
type: task
priority: normal
created_at: 2026-03-13T17:49:07Z
updated_at: 2026-12-13T00:36:48Z
parent: beans-oyic
---

`findMainBeanFile` in `pkg/beancore/worktree_watcher.go` scans the main directory on worktree events. Avoid that scan while preserving the distinction between the main file and a dirty worktree copy: the runtime bean’s path can belong to the worktree.

Track the main relative path by ID or reuse it only when its origin is known. Cover main-file renames, worktree-only beans, deletion and restoration of the main version.

## Summary of Changes

Worktree events now look up main files by ID independently of dirty paths. Tests cover rename ordering, removed files, worktree-only beans and restoration.

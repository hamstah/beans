---
# beans-rren
title: Avoid disk I/O while holding write lock in Core.Update()
status: todo
type: task
priority: normal
created_at: 2026-03-13T17:49:05Z
updated_at: 2026-12-13T00:25:47Z
parent: beans-oyic
---

`Core.Update` and `RestoreArchive` call `storedETagLocked`, which reads the stored file for non-dirty beans while holding the write lock. Reduce time spent under the lock without weakening conflict detection.

Preserve the hash of the actual file, including its original formatting, and detect external edits even before a watcher reload. Moving the read before locking or caching only on watcher events is insufficient on its own. Cover concurrent writes, dirty worktree state and archive restoration.

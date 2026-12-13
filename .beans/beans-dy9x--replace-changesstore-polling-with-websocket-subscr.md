---
# beans-dy9x
title: Replace ChangesStore polling with WebSocket subscription
status: todo
type: feature
priority: low
created_at: 2026-03-14T15:06:45Z
updated_at: 2026-12-13T10:13:48Z
parent: beans-5txp
---

`frontend/src/lib/changes.svelte.ts` polls `fileChanges`, `allFileChanges` and `branchStatus` every three seconds for the active workspace. The sidebar subscription in beans-1usq provides summary flags, not these details.

Subscribe to workspace-specific updates via `internal/graph/schema.graphqls` and its resolvers. Deliver an initial state, refresh after a discard and on external changes, and clear stale diffs when the tree becomes clean. Stop the old subscription on workspace switches.

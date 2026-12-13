---
# beans-7u0s
title: Improve test coverage for agent manager and GraphQL subscriptions
status: todo
type: task
priority: low
created_at: 2026-03-13T17:49:21Z
updated_at: 2026-12-13T10:13:48Z
parent: beans-oyic
---

Extend the existing manager, process and subscription tests in `internal/agent` and `internal/graph/schema.resolvers_test.go`. The suite already exercises manager state transitions, initial bean snapshots and latest-state delivery.

- [ ] Verify clearing a session sends an explicit empty payload to subscribed clients.
- [ ] Exercise live bean creates, updates and deletions, then cancel and verify cleanup.
- [ ] Cover worktree, workspace status and active agent status subscription changes and cancellation.
- [ ] Test concurrent session changes and process startup, streaming and exit failures.

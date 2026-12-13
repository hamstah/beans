---
# beans-y0by
title: Recover terminated frontend subscriptions and clear stale errors
status: todo
type: bug
priority: normal
created_at: 2026-03-14T15:06:19Z
updated_at: 2026-12-13T10:13:48Z
parent: beans-5txp
---

`frontend/src/lib/graphqlClient.ts` already configures WebSocket retries. Distinguish a transport reconnect from an operation that errors or finishes while the store is still mounted.

- [ ] In `beans.svelte.ts`, `worktrees.svelte.ts`, `agentChat.svelte.ts` and `agentStatuses.svelte.ts`, release stale subscription handles when the stream terminates.
- [ ] Recover transient failures without duplicating live subscriptions or restarting intentionally disposed ones. Clear stale errors on the next successful result.
- [ ] Test reconnect, terminal errors, workspace changes and cleanup during retry.

---
# beans-tx7i
title: Add frontend unit tests for stores and key logic
status: todo
type: task
priority: low
created_at: 2026-03-14T15:06:45Z
updated_at: 2026-12-13T10:13:48Z
parent: beans-5txp
---

Add focused unit tests next to the sources in `frontend/src/lib/`. Keep browser interaction coverage in Playwright.

- `beans.svelte.ts`: sorting, optimistic updates and subscription lifecycle.
- `uiState.svelte.ts`: selection, routing and URL synchronization.
- `dragOrder.ts`, `backlogDrag.svelte.ts` and `fractional.ts`: reparenting, ordering boundaries and rollback.
- `agentChat.svelte.ts`: message updates and subscription cleanup.

---
# beans-yi9w
title: Remove the unused AgentChat store fallback
status: todo
type: task
priority: deferred
created_at: 2026-03-14T15:06:19Z
updated_at: 2026-12-13T10:13:48Z
parent: beans-5txp
---

`WorkspaceView.svelte` already creates, subscribes and disposes the store and passes it to `AgentChat.svelte`. The fallback subscribes only when no store is passed, so the current workspace does not open a second subscription.

Make the store prop required and remove the unused fallback store and lifecycle hooks. Verify that switching workspaces still releases the previous subscription.

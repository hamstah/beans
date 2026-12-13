---
# beans-gkgc
title: Allow attaching images to chat messages
status: completed
type: feature
priority: normal
created_at: 2026-03-09T17:12:08Z
updated_at: 2026-12-13T00:25:47Z
order: z
---

Add the ability to attach images to agent chat messages. Users should be able to drag-and-drop or use a file picker to attach images, which are then sent as part of the prompt to the Claude CLI session.

## Summary of Changes

Delivered in beans-vbap. `AgentComposer.svelte` accepts images by drop, paste or file picker and `sendAgentMessage` passes them to the agent. Image-only messages are covered by beans-j1lw.

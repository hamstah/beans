---
# beans-7cpp
title: Display context usage in agent chat
status: todo
type: feature
priority: low
created_at: 2026-03-09T17:18:01Z
updated_at: 2026-12-13T10:13:48Z
order: zk
---

Show context window usage (tokens used / total capacity) in the agent chat UI. This helps users understand how much context remains in the conversation and when they might need to start a new session. Consider showing a progress bar or percentage indicator, possibly in the chat header or status area.

Distinguish current context occupancy from cumulative token usage or cost. Confirm which values the agent provides, carry them through the session and GraphQL, and handle compaction, clearing and missing capacity without showing a misleading percentage.

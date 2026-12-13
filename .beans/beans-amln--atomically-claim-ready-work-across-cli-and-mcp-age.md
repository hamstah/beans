---
# beans-amln
title: Atomically claim ready work across CLI and MCP agents
status: completed
type: feature
priority: normal
created_at: 2026-12-13T11:27:54Z
updated_at: 2026-12-13T11:36:13Z
---

Prevent two parallel agents sharing a Beans directory from claiming the same ready item. Support a named bean or the next ready bean, reject stale and blocked requests, preserve read-only discovery, and integrate with OMP session recovery. Test contention across independent processes.

## Summary of Changes

Added beans claim [id] and beans_claim for atomic ready selection and transition across agents sharing a Beans directory. Kept next read-only, integrated OMP recovery and updated agent prompts. Verified four processes claimed two beans exactly once each, competing named claims returned one success and one conflict, and Go and live OMP tests passed.

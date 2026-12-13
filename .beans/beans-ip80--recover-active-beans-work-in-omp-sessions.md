---
# beans-ip80
title: Recover active Beans work in OMP sessions
status: completed
type: feature
priority: normal
created_at: 2026-12-13T11:07:10Z
updated_at: 2026-12-13T11:13:33Z
---

Add a project-local OMP extension that remembers beans started through MCP in this session and restores minimal context after resume or compaction. Keep subagent and unrelated work separate. Avoid new tool schemas, full bodies and automatic status changes. Verify both direct tools and OMP command routing.

## Summary of Changes

Added a native OMP extension that records only successful session-owned MCP starts and refreshes the active IDs on resume, branch changes and compaction. Reads dismiss reminders and terminal statuses remove IDs. Verified with an offline test using OMP 19.5.1 and the real Beans MCP server across command and direct tool routes, including a failed start. A separate OMP RPC check confirmed the reminder after manual compaction.

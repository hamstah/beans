---
# beans-1mal
title: Expand beans prime with agent-specific output
status: completed
type: feature
priority: normal
created_at: 2025-12-20T15:53:29Z
updated_at: 2026-12-13T10:20:28Z
order: VN
---

Add an optional agent name to `beans prime` so the workflow can reflect how each agent plans, delegates and resumes work.

## Behavior

- `beans prime` prints a compact shared workflow.
- `beans prime omp`, `beans prime codex`, `beans prime claude` and `beans prime opencode` append agent-specific guidance.
- `--full` includes detailed examples and field values on demand.
- `--mcp` omits CLI recipes. Neither mode includes a GraphQL schema.

## Checklist

- [x] Add optional positional argument for agent name
- [x] Keep agent-specific instructions in the embedded `internal/commands/prompt.tmpl`
- [x] Render the shared workflow and append only the selected guidance
- [x] Cover OMP, Codex, Claude Code and OpenCode
- [x] Update help text, setup instructions and plugin hooks
- [x] Test compact, full and MCP output, agent validation and project discovery

## Summary of Changes

Reduced the default prompt from 8,095 to 790 bytes. Added agent guidance, --mcp and --full. Updated setup and hooks. Verified Go command tests, actual CLI output, Claude hook JSON and the OpenCode plugin build.

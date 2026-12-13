---
# beans-kp3h
title: Wrap beans in an MCP server
status: in-progress
type: feature
priority: normal
tags:
    - idea
created_at: 2025-12-13T12:00:03Z
updated_at: 2026-12-13T10:08:59Z
order: zs
---

Expose Beans through the Model Context Protocol (MCP) so agents can manage issues without shelling out to the CLI.

## Design: focused tools with optional GraphQL

Expose `beans_next`, `beans_search`, `beans_show`, `beans_start`, `beans_update` and `beans_complete` for common workflows. Keep each description short and describe only its own inputs and results. Clients should be able to complete a typical task without learning GraphQL.

For operations these tools cannot express, optionally expose `beans_graphql` as a separate tool accepting `query` and `variables`. Make schema details available on demand, ideally scoped to the requested type or operation. Do not embed the full schema, `beans prime` output or a query catalogue in tool descriptions or startup instructions. Raw GraphQL must respect the same workspace and write restrictions as the focused tools.

## Execution

`beans-serve` already exposes GraphQL over HTTP. For stdio, reuse the local execution path in `internal/commands/graphql.go` without requiring a running server.

## Implementation

- [x] Add `beans mcp` over stdio with the official Go MCP SDK.
- [x] Implement the six focused tools with typed inputs, compact summaries and required `ifMatch` writes.
- [x] Verify discovery omits the GraphQL schema and full usage guide.
- [x] Verify all six tools, stale writes and external edits through OMP against a disposable project.
- [x] Document client setup and verify `--graphql` scoped introspection and `--read-only` permission parity.
- [ ] Run discovery, selection, start, stale-update rejection and completion in Codex (local mise shim currently recurses).
- [ ] Repeat in Claude Code (not available on PATH).

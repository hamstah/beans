---
# beans-tnm4
title: Make beans init idempotent with optional project-local agent setup
status: completed
type: feature
priority: normal
created_at: 2026-12-13T15:30:15Z
updated_at: 2026-12-13T15:37:33Z
---

Let users choose an agent on init. Reruns should supply missing project and agent setup without overwriting existing configuration or duplicating entries.

## Summary of Changes

Added repeatable beans init --agent for OMP, Codex, Claude Code, OpenCode and Warp. Existing project YAML and data paths, ignore entries, server settings, hooks and extensions are preserved. Documented setup and verified fresh installs, reruns without timestamp changes, partial repair, multi-client merging and invalid configuration handling in isolated Go tests. Focused config, core, prompt and MCP tests, the live OMP extension test and documentation checks passed.

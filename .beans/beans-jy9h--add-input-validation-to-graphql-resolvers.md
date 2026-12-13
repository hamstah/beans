---
# beans-jy9h
title: Add input validation to GraphQL resolvers
status: completed
type: task
priority: high
created_at: 2026-03-09T17:01:44Z
updated_at: 2026-12-13T00:36:48Z
order: zy
parent: beans-oe8n
---

Define a shared input policy for bean creation and updates in `pkg/beangraph/mutations.go`. Apply it consistently to the CLI and web UI, including full tag replacement and incremental edits.

- Check status, type and priority against the values in `pkg/config`. Reuse the bean package’s tag validation.
- Validate custom ID prefixes while accepting the project’s existing `beans-` format. Keep file path handling separate (beans-wcnj).
- Decide and document title and body limits (proposed: 1,000 characters and 1 MiB respectively). Cover body modifications as well as direct replacement.
- Test that rejected edits leave both stored and live beans unchanged.

## Summary of Changes

Shared validation covers supplied enum values, custom prefixes, full and incremental tags, nonblank titles up to 1,000 characters and final Markdown bodies up to 1 MiB. Rejection tests check disk and memory.

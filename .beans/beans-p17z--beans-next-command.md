---
# beans-p17z
title: beans next command
status: completed
type: task
priority: normal
created_at: 2025-12-27T21:44:04Z
updated_at: 2026-12-13T00:36:48Z
order: VVg
parent: beans-mmyp
---

Add `beans next` command to show the single most important bean to work on.

## Behavior

- Selects the first result of `beans list --ready --sort priority`, including its inherited status and blocker rules
- Shows full bean details (like `beans show`)
- If nothing is ready, suggests checking `beans list --is-blocked` or `beans list`

## Example

```bash
beans next
# Shows the single most important bean to tackle
```

## Summary of Changes

Added `beans next` using the ready filter and priority ordering. It shows details or an empty-state hint, and returns a full bean or null with `--json`.

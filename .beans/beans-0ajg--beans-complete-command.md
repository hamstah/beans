---
# beans-0ajg
title: beans complete command
status: completed
type: task
priority: normal
created_at: 2025-12-27T21:44:04Z
updated_at: 2026-12-13T00:36:48Z
order: VV
parent: beans-mmyp
---

Add `beans complete <id> [--summary <text>]` command.

## Behavior

- Sets status to `completed`
- Optional `--summary` flag to add a completion note to the bean body
- Shows confirmation message with bean title

## Example

```bash
beans complete beans-abc --summary "Implemented via PR #42"
```

## Summary of Changes

Added `beans complete <id>` with a titled confirmation and optional `--summary` from text or stdin. Status and summary are saved in one conditional update.

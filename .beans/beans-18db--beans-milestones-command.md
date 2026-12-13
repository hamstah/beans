---
# beans-18db
title: beans milestones command
status: todo
type: task
priority: normal
created_at: 2025-12-27T21:44:05Z
updated_at: 2026-12-13T00:25:47Z
order: VVt
parent: beans-mmyp
---

Add `beans milestones` command to list planned milestones.

`beans roadmap` already groups work by milestone and epic. This command would provide a compact progress report rather than another roadmap.

## Behavior

- Lists all beans with type `milestone`
- Shows progress (e.g., "3/10 children completed")
- Sorted by priority or a target date if we add that field
- Excludes completed/scrapped milestones by default (`--all` to include)

## Example

```bash
beans milestones
# Lists active milestones with their progress
```

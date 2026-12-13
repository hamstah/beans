---
# beans-r780
title: beans scrap command
status: completed
type: task
priority: normal
created_at: 2025-12-27T21:44:04Z
updated_at: 2026-12-13T11:04:55Z
order: VVv
parent: beans-mmyp
---

Add `beans scrap <id> --reason <text>` command.

## Behavior

- Sets status to `scrapped`
- **Required** `--reason` flag to document why the bean was scrapped
- Adds a `## Reason for Scrapping` section to the bean body (preserves project memory)
- Shows confirmation message

## Example

```bash
beans scrap beans-abc --reason "Superseded by beans-xyz approach"
```

## Summary of Changes

Added beans scrap with a mandatory nonblank --reason, stdin support, --if-match and --json. The atomic edit appends the established Reasons for Scrapping heading and preserves prior content. Tested rejection of blank reasons and stale writes, and verified persistence in an isolated project.

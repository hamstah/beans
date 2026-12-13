---
# beans-j7hd
title: Research Claude Code plugin/marketplace
status: completed
type: task
priority: normal
created_at: 2025-12-13T01:53:55Z
updated_at: 2026-12-13T00:25:47Z
order: k
---

Wrap up our work in progress Claude Code plugin/marketplace to make installation a little easier.

## Summary of Changes

The marketplace in `.claude-plugin/marketplace.json` registers `beans-prime`. Its hooks in `extras/claude/plugins/beans-prime/` run `beans prime` at session start and before compaction.

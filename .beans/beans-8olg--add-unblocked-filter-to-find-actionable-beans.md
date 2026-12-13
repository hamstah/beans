---
# beans-8olg
title: Filter unblocked beans independently of status
status: draft
type: feature
priority: normal
tags:
    - cli
    - filtering
    - idea
created_at: 2025-12-07T11:29:37Z
updated_at: 2026-12-13T00:25:47Z
order: V
---

Filter by blocker state independently of status. `beans list --ready` already selects actionable todos and `--is-blocked` selects blocked beans. Neither can list unblocked work already in progress.

- Support `beans list --status in-progress --unblocked` without applying the status exclusions from `--ready`.
- Reuse the GraphQL `isBlocked: false` filter so inherited blockers count and completed or scrapped blockers do not.
- Combine with type, tag and search filters. Reject combining `--unblocked` with `--is-blocked`.

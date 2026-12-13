---
# beans-qq9i
title: CLI subscription support for beans query
status: draft
type: feature
priority: normal
tags:
    - idea
created_at: 2025-12-20T09:54:53Z
updated_at: 2026-12-13T00:25:47Z
order: c
---

Stream bean changes from `beans graphql` (alias `beans query`). The schema already has `beanChanged`, but `executeQuery` in `internal/commands/graphql.go` consumes only one response.

```sh
beans query 'subscription { beanChanged { type beanId } }'
```

- Detect the selected subscription operation, including named operations and variables.
- Start the local bean watcher and emit one JSON result per line until interrupted. Keep query and mutation output unchanged.
- Support `includeInitial: true` for one initial snapshot, then stream creates, updates and deletions. Stop watching and release the subscription on cancellation.

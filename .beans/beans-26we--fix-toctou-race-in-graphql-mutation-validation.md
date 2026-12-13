---
# beans-26we
title: Fix TOCTOU race in GraphQL mutation validation
status: completed
type: bug
priority: high
created_at: 2026-03-14T15:06:18Z
updated_at: 2026-12-13T00:36:48Z
parent: beans-5txp
---

`CoreResolver.UpdateBean` in `pkg/beangraph/mutations.go` copies the live bean before applying edits (02ae7c4). That prevents failed edits from leaking into memory. Relationship validation still runs before `Core.Update` acquires its write lock in `pkg/beancore/core.go`.

Test concurrent edits to related beans, such as two parent changes that would form a cycle together. Verify that only a consistent graph can be committed. Keep the existing ETag check for edits to the same bean; it does not cover changes to a different bean.

## Summary of Changes

Relationship edits now validate and publish under the core write lock. Tests cover opposing edges, mixed-direction cycles, concurrent parent type changes and independent additions.

---
# beans-b5gf
title: Cover concurrent updates and filter edge cases in core resolvers
status: completed
type: task
priority: high
created_at: 2026-03-14T15:06:19Z
updated_at: 2026-12-13T00:36:48Z
parent: beans-5txp
---

Existing tests in `internal/graph/schema.resolvers_test.go` cover CRUD, relationships, cycles, filters and stale ETags. Focus additional coverage on the shared resolvers in `pkg/beangraph` (beans-rvfe).

- [x] Round-trip a conditional update for a file whose original formatting differs from the rendered bean. The GraphQL `etag` can differ from `Core.StoredETag` even without a concurrent edit.
- [x] Race two conditional updates using the same stored ETag. Exactly one should persist; the rejected edit must not change live state.
- [x] Exercise combinations of relationship filters, inherited status and blocker state, including terminal ancestors.

Subscription lifecycle and session coverage belong to beans-7u0s.

## Summary of Changes

GraphQL and JSON now report the original file version before normalization. Tests round-trip conditional edits, race two writers and exercise inherited status and blocker filters.

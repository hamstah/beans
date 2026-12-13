---
# beans-541b
title: Consolidate duplicate ETag error types
status: completed
type: task
priority: normal
created_at: 2026-03-13T17:49:02Z
updated_at: 2026-12-13T00:36:48Z
parent: beans-oyic
---

ETag checks now run in `pkg/beancore/core.go` under the update lock. Remove the unused `validateETag` helper and duplicate `ETagMismatchError` and `ETagRequiredError` types from `pkg/beangraph/resolver.go`. Keep the core types canonical and verify that callers can still distinguish a missing ETag from a stale one.

## Summary of Changes

Removed the duplicate resolver error types and unused ETag checker. Tests distinguish required and stale versions using the core errors.

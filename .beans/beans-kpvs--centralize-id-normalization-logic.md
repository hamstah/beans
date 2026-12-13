---
# beans-kpvs
title: Centralize ID normalization logic
status: completed
type: task
priority: normal
created_at: 2026-03-14T15:06:45Z
updated_at: 2026-12-13T00:36:48Z
parent: beans-5txp
---

Relationship mutations and helpers in `pkg/beangraph/mutations.go` and `pkg/beangraph/resolver.go` often discard the success flag from `Core.NormalizeID` and then call `Core.Get`, which already resolves short IDs.

Use a single lookup when the target must exist and store the canonical ID. Preserve the ability to remove a dangling link when its target no longer exists. Test full IDs, short IDs and missing targets.

## Summary of Changes

Relationship writes resolve short and full IDs with the core lookup, retain canonical IDs and permit dangling link removal. Deletion by short ID cleans up incoming links.

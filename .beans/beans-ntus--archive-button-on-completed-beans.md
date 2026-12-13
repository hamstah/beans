---
# beans-ntus
title: Archive button on completed beans
status: completed
type: feature
priority: normal
created_at: 2026-03-09T17:10:53Z
updated_at: 2026-12-13T00:25:47Z
order: zV
---

Add an archive button to completed beans in the web UI. Clicking it should call the beans archive command (or equivalent GraphQL mutation) to move the bean's markdown file into the .beans/archive/ directory, removing it from active views.

## Summary of Changes

Completed and scrapped beans can be archived individually from `BeanCard.svelte` and `BeanDetail.svelte` via `ArchiveBeanDocument`. The board’s bulk action is separate (beans-0bb3).

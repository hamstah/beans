---
# beans-p2pw
title: Fix navigator.platform access at module scope in FilterInput
status: scrapped
type: bug
priority: normal
created_at: 2026-03-13T17:49:18Z
updated_at: 2026-12-13T00:25:47Z
parent: beans-oyic
---

FilterInput.svelte accesses navigator.platform at module scope, which will break during SSR/build. Needs a browser guard from $app/environment.

## Reasons for Scrapping

`FilterInput.svelte` reads `navigator.platform` during component initialization, not in a module script. The application disables SSR in `frontend/src/routes/+layout.ts`, so the reported server-rendering failure does not apply.

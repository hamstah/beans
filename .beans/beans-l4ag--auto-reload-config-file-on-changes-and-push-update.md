---
# beans-l4ag
title: Auto-reload config file on changes and push updates to frontend
status: todo
type: feature
priority: low
created_at: 2026-03-11T18:12:28Z
updated_at: 2026-12-13T10:13:48Z
order: zzzV
---

Watch `.beans.yml` in `beans-serve` and publish supported config changes to the UI. Candidate settings include agent visibility, worktree base ref, run command and integration mode. Configurable agent actions were scrapped in beans-bbjk and are not a prerequisite.

Keep the server and `frontend/src/lib/config.svelte.ts` consistent. Preserve the last valid settings if parsing fails and distinguish settings that still require a restart.

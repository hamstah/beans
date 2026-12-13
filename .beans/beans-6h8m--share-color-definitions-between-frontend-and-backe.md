---
# beans-6h8m
title: Consider consistent status and type colors across interfaces
status: draft
type: task
priority: deferred
tags:
    - idea
created_at: 2026-03-14T15:07:02Z
updated_at: 2026-12-13T10:13:48Z
parent: beans-5txp
---

Decide whether the web UI and terminal should share status and type color semantics. They currently use different palettes: for example, in-progress is yellow in `pkg/config/config.go` and blue in `frontend/src/routes/layout.css`.

There is no shared color contract today. If consistent meanings would help users switching views, map semantic roles to terminal and light/dark web palettes without sacrificing contrast. Otherwise keep the palettes independent.

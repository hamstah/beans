---
# beans-j4rc
title: Taller chat input composer for longer messages
status: completed
type: feature
priority: normal
created_at: 2026-03-09T17:12:07Z
updated_at: 2026-12-13T00:25:47Z
order: zw
---

The agent chat composer input field is too short for writing longer messages. Make it taller (multi-line textarea) so users can comfortably compose longer prompts. Consider auto-expanding up to a max height as the user types.

## Summary of Changes

The TipTap composer introduced in beans-l910 supports multiline prompts. It expands with the content up to 12rem, then scrolls.

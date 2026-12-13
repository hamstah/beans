---
# beans-ppba
title: Include scrapped beans in Ctrl+A bulk archive
status: completed
type: task
priority: normal
created_at: 2026-12-13T15:00:42Z
updated_at: 2026-12-13T15:01:31Z
---

Use the same archive eligibility for Ctrl+A as manual archive. Keep filtering and confirmation, and update the TUI help and README.

## Summary of Changes

Ctrl+A now includes matching completed and scrapped rows, using the same eligibility check as manual archiving and confirmation. Updated help and README. Focused archive, help and undo tests passed. Confirmed in a PTY that both final states moved to the archive and todo stayed put.

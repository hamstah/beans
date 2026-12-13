---
# beans-mezh
title: Add agent.enable setting to gate agent chat visibility
status: scrapped
type: feature
priority: normal
created_at: 2026-03-11T17:38:56Z
updated_at: 2026-12-13T00:25:47Z
order: zzz
---

Add an 'agent.enable' configuration setting. Agent chat UI should only be shown when this setting is true. This keeps the UI clean for users who don't use the agent functionality.

## Reasons for Scrapping

Superseded by beans-2j8h. The shipped key is `agent.enabled`, which defaults to true. Setting it to false hides the agent UI. A second `agent.enable` key would duplicate this setting.

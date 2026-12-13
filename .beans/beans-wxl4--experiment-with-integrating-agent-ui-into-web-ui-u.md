---
# beans-wxl4
title: Evaluate Agent Client Protocol for existing web chat
status: draft
type: feature
priority: low
tags:
    - idea
created_at: 2025-12-15T18:38:32Z
updated_at: 2026-12-13T10:13:48Z
order: u
---

Beans already has web chat through GraphQL and `internal/agent`. Evaluate whether the [Agent Client Protocol](https://agentclientprotocol.com/) can support another agent backend without replacing the UI. This is distinct from the former Agent Communication Protocol in beans-qc6g.

- [ ] Compare the [Claude adapter](https://github.com/agentclientprotocol/claude-agent-acp) with the existing CLI integration for streaming, session resume, images, plan/act behavior and pending interactions.
- [ ] Prototype a single workspace turn, cancellation and resume behind the existing chat API.
- [ ] Document compatibility gaps and whether the experiment warrants a supported backend.

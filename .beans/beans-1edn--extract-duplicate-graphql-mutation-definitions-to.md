---
# beans-1edn
title: Extract duplicate GraphQL mutation definitions to shared modules
status: completed
type: task
priority: low
created_at: 2026-03-13T17:49:15Z
updated_at: 2026-12-13T00:25:47Z
parent: beans-oyic
---

ARCHIVE_BEAN is defined in both BeanDetail.svelte and BeanCard.svelte. SEND_AGENT_MESSAGE is defined in both BeanDetail.svelte and agentChat.svelte.ts. Extract to shared modules or the relevant store.

## Summary of Changes

GraphQL code generation (beans-eov1) centralized `ArchiveBean` and `SendAgentMessage` in `frontend/src/lib/graphql/operations.graphql`. Components and the chat store now reuse the generated documents.

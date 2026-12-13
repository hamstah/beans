# Beans MCP server

[Beans](../../README.md#coding-agents) · [OMP](omp.md) · [Codex](codex.md) · [Claude Code](claude-code.md) · [OpenCode](opencode.md) · [Warp](warp.md)

Use `beans mcp` to give an agent [MCP](https://modelcontextprotocol.io/) tools for reading and updating issues. Use `beans prime` to explain how to use them. **`beans prime --mcp` prints instructions; it doesn’t connect a server.**

## Connect a client

[Install the CLI](../../README.md#installation) and run [the init command for your client](../../README.md#coding-agents), or configure it manually to launch `beans` with the argument `mcp` over stdio in the project root. The client manages the process. You don’t need `beans-serve`, a port or a network connection to Beans.

`init --agent` only adds missing entries. It keeps existing `beans` servers (including custom launch commands and read-only flags), `beans prime` session hooks and installed extensions. If a configuration file can’t be parsed, correct the reported file and rerun the command. No global settings are changed.

- To start with queries only, use `beans mcp --read-only`. This omits write tools; it doesn’t restrict the agent’s separate shell or file permissions.
- If the client starts elsewhere, use `beans --config /absolute/path/to/.beans.yml mcp` to select the project. `--beans-path /absolute/path/to/.beans` overrides only the data directory.
- To check the connection, ask the agent to read a known ID with `beans_show` and compare it with `beans show <id>` in the intended checkout.

## Give the agent instructions

```sh
beans prime                   # Prefer MCP when available, with CLI alternatives
beans prime --mcp             # MCP tools only
beans prime omp --mcp         # Client-specific instructions
beans prime codex --full      # Include examples, relationships and field values
beans prime claude --mcp --full
```

The supported names are `omp`, `codex`, `claude` and `opencode`. Use the generic form for other clients. Outside a project with `.beans.yml`, `prime` stays silent unless `--config`, `--beans-path` or `BEANS_PATH` is set. No mode includes a GraphQL schema.

## Read and claim work

| Tool | When to use it |
| --- | --- |
| `beans_next` | Preview the highest-priority ready issue. Returns a summary under `bean`, or `null` there if none are ready. |
| `beans_search` | Find summaries by full-text `query` or arrays of `status`, `type` or `tags`. Page with `offset` and `limit` (default 10, maximum 50). |
| `beans_show` | Read a full bean, including its body, links and `etag`, by short or full `id`. |
| `beans_claim` | Pass `{}` to atomically take the next ready issue, or `id` and `ifMatch` for a specific one. Returns the updated summary under `bean`, or `null` for an empty queue. |
| `beans_start` | Set a specific issue to `in-progress` without checking readiness. Don’t use it to bypass a failed claim. |
| `beans_update` | Edit fields, Markdown, tags or relationships. |
| `beans_complete` | Mark work complete and optionally append a `summary` in the same edit. |

All writes to a specific bean require `id` and its latest `etag` as `ifMatch`, even if the CLI allows unconditional edits. Use the returned ETag for the next edit. On conflict, re-read and reconcile rather than retrying blindly.

Claims coordinate processes sharing one `.beans/` directory, not separate worktrees. A crash releases the write lock but doesn’t undo a saved claim. Once you’ve confirmed work is abandoned, use `beans_show` followed by `beans_update` with the current `ifMatch` and `status` set to `todo`.

## Optional GraphQL tool

Add `--graphql` to `beans mcp` only for custom selections. `beans_graphql` takes `query`, optional `variables` and `operationName`. It supports `bean`, `beans` and, unless read-only, `updateBean` with `input.ifMatch`. Inspect one type on demand, for example `{ __type(name: "Bean") { fields { name } } }`. Full schema dumps and web-only operations aren’t exposed.

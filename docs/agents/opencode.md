# Beans in OpenCode

[Beans](../../README.md#coding-agents) · [MCP tools and permissions](mcp.md)

In your [project root](../../README.md#quick-start), run `beans init --agent opencode` to add the local MCP server and `.opencode/plugin/beans-prime.ts`. Beans uses `opencode.jsonc` if present, otherwise `opencode.json`. Restart OpenCode and check `opencode mcp list`.

For manual setup instead, add this instruction to `AGENTS.md`:

> Run `beans prime opencode` before implementing tracked work.

This works with the CLI alone. For MCP-only guidance, use `beans prime opencode --mcp` after connecting the server.

## Connect MCP

From the project root, add a [local MCP server](https://opencode.ai/docs/mcp-servers/#local) and check its connection:

```sh
opencode mcp add beans -- beans mcp
opencode mcp list
```

Ask OpenCode to preview the next ready issue with `beans_next` without claiming it.

## Load instructions automatically

Instead of the `AGENTS.md` instruction, copy [beans-prime.ts](../../.opencode/plugin/beans-prime.ts) to `.opencode/plugin/` in your project. The plugin adds `beans prime opencode` output to the system prompt and compaction context when `beans` is on `PATH` and the project root contains `.beans.yml`. It doesn’t start an MCP server.

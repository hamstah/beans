# Beans in Claude Code

[Beans](../../README.md#coding-agents) · [MCP tools and permissions](mcp.md)

In your [project root](../../README.md#quick-start), run `beans init --agent claude` to add the MCP server and session hook shown below. Review `.mcp.json` and `.claude/settings.json`, then restart Claude Code. If you already use the Beans plugin, configure just the server manually to avoid loading the workflow twice.

For manual setup instead, add this instruction to `CLAUDE.md`:

> Run `beans prime claude` before implementing tracked work.

This works with the CLI alone. For MCP-only guidance, use `beans prime claude --mcp` after connecting the server.

## Connect MCP

Merge this into `.mcp.json` at the project root:

```json
{
  "mcpServers": {
    "beans": { "command": "beans", "args": ["mcp"] }
  }
}
```

Start Claude Code in the project, review the server when prompted and ask it to call `beans_next` without claiming anything.

## Load instructions automatically

Instead of the `CLAUDE.md` instruction, use the [Beans plugin](../../extras/claude/plugins/beans-prime/README.md) or merge this [SessionStart hook](https://code.claude.com/docs/en/hooks#sessionstart) into `.claude/settings.json`. Don’t install both: each loads the same workflow at session start and after compaction.

```json
{
  "hooks": {
    "SessionStart": [
      { "hooks": [{ "type": "command", "command": "beans prime claude" }] }
    ]
  }
}
```

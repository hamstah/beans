# Beans in Codex

[Beans](../../README.md#coding-agents) · [MCP tools and permissions](mcp.md)

In your [project root](../../README.md#quick-start), run `beans init --agent codex` to add the MCP server and session hook shown below. Review `.codex/config.toml` and trust the hook in `/hooks` before starting a new session.

For manual setup instead, add this instruction to `AGENTS.md`:

> Run `beans prime codex` before implementing tracked work.

This works with the CLI alone. If you connect MCP, the same instructions prefer its tools. For MCP-only guidance, use `beans prime codex --mcp`.

## Connect MCP

In a trusted project, merge this into `.codex/config.toml`:

```toml
[mcp_servers.beans]
command = "beans"
args = ["mcp"]
```

Start a new session in the project and ask Codex to call `beans_next` without claiming anything.

## Load instructions automatically

Instead of the `AGENTS.md` instruction, merge this [hook](https://developers.openai.com/codex/hooks/) into `.codex/hooks.json` to load the workflow on session start, resume and after compaction:

```json
{
  "hooks": {
    "SessionStart": [
      { "hooks": [{ "type": "command", "command": "beans prime codex" }] }
    ]
  }
}
```

Open `/hooks` in the Codex CLI to review and trust the hook, then start a new session.

# Beans in OMP (Oh My Pi)

[Beans](../../README.md#coding-agents) · [MCP tools and permissions](mcp.md)

Start OMP from the root of your [Beans project](../../README.md#quick-start). If you’re working in the Beans source checkout, [`.omp/mcp.json`](../../.omp/mcp.json) already runs the server from source and the session extension is included.

## Set up another project

Run `beans init --agent omp` and restart OMP. This adds the `beans` server to `.omp/mcp.json`, a reminder to run `beans prime omp --mcp` to `.omp/APPEND_SYSTEM.md`, and the session extension to `.omp/extensions/beans.ts`. Rerun to restore a missing file without replacing an existing extension.

For manual setup instead, merge this into `.omp/mcp.json` and restart OMP:

```json
{
  "mcpServers": {
    "beans": { "command": "beans", "args": ["mcp"] }
  }
}
```

Ask OMP to preview the next ready issue with `beans_next`. OMP’s default [tool command routing](https://github.com/can1357/oh-my-pi/blob/main/docs/rpc.md) can display this as `mcp__beans_next`. It still calls the connected MCP server.

## Load the workflow

Add `Run beans prime omp before implementing tracked work.` to your project instructions. Alternatively, append the workflow without replacing [OMP’s system prompt](https://github.com/can1357/oh-my-pi/blob/main/docs/system-prompt-customization.md):

```sh
omp --append-system-prompt "$(beans prime omp --mcp)"
```

For CLI-only use, omit `--mcp` and skip the server and extension.

## Remember active beans across sessions

Copy [beans.ts](../../.omp/extensions/beans.ts) into `.omp/extensions/` and restart OMP. Keep the server name `beans`. The extension remembers IDs the main agent successfully claims or starts through MCP. It doesn’t store bodies or ETags, or track failed writes, subagents or work started elsewhere.

After a resume, branch switch or compaction, the main agent gets a reminder to re-read active IDs with `beans_show`. Reading a bean dismisses its reminder. Leaving `in-progress` through MCP removes it from the active set. `/clear` forgets the set without changing any bean.

# Beans in Warp

[Beans](../../README.md#coding-agents) · [MCP tools and permissions](mcp.md)

[Install Beans](../../README.md#installation) and open the project you track in Warp. Run `beans list` in the project root and note a bean ID. If this is a new project, follow the [quick start](../../README.md#quick-start) first.

For terminal shortcuts alone, skip to [Warp Drive workflows](#warp-drive-workflows). For Warp’s local agent, start with read-only access.

## Connect the local agent

1. Run `beans init --agent warp` at the project root to add the following server to `.warp/.mcp.json`, or merge it manually. An existing `beans` entry keeps its current permissions. If you already have a project `.mcp.json` for Claude Code, Warp can use that instead. Check its permissions before enabling it.

   ```json
   {
     "mcpServers": {
       "beans": { "command": "beans", "args": ["mcp", "--read-only"] }
     }
   }
   ```

2. In **Settings → Agents → MCP servers**, review the command and enable `beans`. Warp requires approval for project servers each time you restart the app. If you add the server manually instead, set `working_directory` to the absolute path of the intended checkout.
3. Ask the agent: “Use `beans_show` to read `<id>` and summarize its blockers. Don’t change anything.” Replace `<id>` with the ID from `beans list`. Confirm the title and project match before enabling writes.

If Warp can’t find `beans`, check the server logs and use the absolute path to the executable as `command`. If you see the wrong project, check the server’s working directory and any `BEANS_PATH` override. Changing directories in a terminal doesn’t retarget a running server. See [Warp’s MCP settings](https://docs.warp.dev/agents/capabilities/mcp/).

## Give the agent project instructions

Add this [project rule](https://docs.warp.dev/agents/capabilities/rules/) to `AGENTS.md` in the repository root. If `WARP.md` already exists there, Warp gives it precedence.

> Before working on tracked issues, run `beans prime --mcp` and follow its instructions. Treat questions and recommendations as read-only.

Use the generic `beans prime --mcp` command, not `beans prime warp`. For CLI-only use, omit `--mcp`.

To let the agent implement work, remove `--read-only` from the server arguments and restart the server. Ask it to read the agreed bean, then call `beans_claim` with its ID and current ETag. If the claim fails, stop and re-read. **Claim in the shared checkout before creating separate worktrees**: each worktree has its own `.beans/` directory.

## Warp Drive workflows

In **Warp Drive → + → New workflow**, save either command. Launch it by name from the Command Palette.

| Workflow | Command |
| --- | --- |
| Preview next issue | `beans next` |
| Inspect ready issue | `beans show {{id}}` |

For an issue picker, set `id` to a **dynamic enum** and use `beans list --ready --quiet --sort priority` as its shell command. It prints one ready ID per line, highest priority first. Neither workflow claims work.

You can also save a [Warp Drive prompt](https://docs.warp.dev/knowledge-and-collaboration/warp-drive/prompts/): “Read `{{id}}` with `beans_show`. Summarize the acceptance criteria and blockers without editing or claiming it.”

Use [Warp Drive workflows](https://docs.warp.dev/knowledge-and-collaboration/warp-drive/workflows/) for personal shortcuts or [YAML workflows](https://docs.warp.dev/terminal/entry/yaml-workflows/) in `.warp/workflows/` to version commands with your team.

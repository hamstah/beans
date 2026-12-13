# Beans

[![License](https://img.shields.io/github/license/hamstah/beans)](LICENSE)
[![Go version](https://img.shields.io/github/go-mod/go-version/hamstah/beans)](go.mod)
[![Tests](https://github.com/hamstah/beans/actions/workflows/test.yml/badge.svg?branch=master)](https://github.com/hamstah/beans/actions/workflows/test.yml)

**Beans is an issue tracker that lives in your repository.** Each issue (a *bean*) is a Markdown file with YAML front matter in `.beans/`. Plan work in the terminal or browser, update it from the CLI, and review changes alongside the code in Git. No hosted service or coding agent is required.

This is [hamstah/beans](https://github.com/hamstah/beans), a fork of Hendrik Mans’s [original Beans](https://github.com/hmans/beans). For background on the original project and its direction, read [An Update on Beans](https://hmans.dev/blog/beans-update).

[![Watch the Beans demo: creating a task under the Atlas weekend ride epic in the terminal](docs/beans-demo.png)](#atlas-demo)

[Install](#installation) · [Quick start](#quick-start) · [Terminal shortcuts](#terminal-ui) · [Web UI](#web-ui) · [Agent setup](#coding-agents) · [Build from source](#building-from-source)

## Atlas demo

Follow a bean from the CLI to the terminal and web UI in 36 seconds.

https://github.com/user-attachments/assets/30053edb-80e6-4990-b806-fdfa612d5302

## Installation

Beans ships as three executables: `beans` (CLI), `beans-tui` (terminal UI) and `beans-serve` (web UI). The web UI is bundled with its server. No Go or Node.js runtime is needed to use them.

This fork doesn’t have a [binary release](https://github.com/hamstah/beans/releases) yet. On Linux or macOS, install Git and [mise](https://mise.jdx.dev/getting-started.html), then run:

```sh
git clone https://github.com/hamstah/beans.git
cd beans
mise trust
mise run install
```

You can use `make install` or `just install` in place of `mise run install`. All three run setup automatically and install Beans in `~/.local/bin`. **Use `mise run install`, not `mise install`**: the latter installs only the build tools.

Make sure `~/.local/bin` is on your `PATH`, then run `beans version`. To install elsewhere, set `BINDIR`, for example `BINDIR="$HOME/bin" make install`.

Want to build without installing? See [Building from source](#building-from-source).

## Quick start

Switch to the **project you want to track**, not the Beans source checkout. In its root:

```sh
beans init
beans create "Save a route" --type feature --tag maps
beans list --tag maps
beans-tui
```

Commit `.beans.yml` and `.beans/` with your project. The configuration sets the ID prefix, default issue type and status, and web server port. Rerunning `beans init` creates missing files and adds the conversation log ignore rule without resetting your configuration or issues. To [set up a coding agent](#coding-agents) at the same time, use `beans init --agent omp` or choose another client below.

| Task | Command |
| --- | --- |
| Find unblocked work you can start | `beans list --ready` |
| Read an issue | `beans show <id>` |
| Show the highest-priority ready issue | `beans next` |
| Claim the next ready issue or a specific one | `beans claim` or `beans claim <id> --if-match <etag>` |
| Start work and show the issue | `beans start <id>` |
| Add a child task | `beans create "Name the route" --parent <id>` |
| Finish work with an optional note | `beans complete <id> --summary "Added route names"` |
| Scrap work and explain why | `beans scrap <id> --reason "Superseded by the new route planner"` |
| Count beans by status | `beans progress` or `beans progress --parent <id>` |
| Show milestone progress by priority | `beans milestones` or `beans milestones --all` |
| Script a report | `beans list --json` |
| Explore commands and flags | `beans help` or `beans list --help` |

Replace `<id>` with an ID from `beans list`. Use `beans roadmap` to generate a Markdown roadmap from milestones and epics, or `beans graphql --help` for custom queries.

### Claim work in parallel

`beans next --json` previews one bean or `null`. `beans claim --json` selects the highest-priority ready todo and marks it `in-progress` in one operation. Read the result from `bean`; an empty queue returns success with no `bean`. To claim a specific recommendation, use `beans claim <id> --if-match <etag>`. A stale, blocked, archived or already-started bean returns a conflict without selecting a different issue.

Claim **before splitting into separate worktrees**. Only processes sharing the same `.beans/` directory coordinate claims. `beans start` sets the status manually without checking readiness.

A crash releases the write lock, but a saved claim stays `in-progress`. Once you’ve confirmed the work is abandoned, get the current `etag` with `beans show <id> --json` and run `beans update <id> --status todo --if-match <etag>`.

### CLI details

- **Status changes:** `start`, `complete` and `scrap` support `--if-match` and `--json`. Use `--summary -` or `--reason -` to read from standard input. `scrap` requires a nonblank reason and appends it under `## Reasons for Scrapping` in the same edit.
- **Progress:** `beans progress` counts all unarchived beans. `--parent <id>` counts only direct children, so an epic under a milestone counts once, not once per task. `beans milestones` uses the same calculation and hides completed and scrapped milestones unless you pass `--all`. Both reports support `--json`.
- **Input limits:** CLI and GraphQL mutations accept nonblank titles of up to 1,000 characters and Markdown bodies of up to 1 MiB, including appended notes. Tags start with a lowercase letter and use lowercase letters, digits and single hyphens. Custom ID prefixes accept letters and digits separated by single hyphens, with an optional trailing hyphen (for example `beans-`).

### Open another project

Beans searches upward from the current directory for `.beans.yml`. Use `--config` to load another project’s settings, or `--beans-path` to override **only** the data directory:

```sh
beans-tui --config ../atlas/.beans.yml
beans-tui --beans-path ../atlas/.beans
BEANS_PATH=../atlas/.beans beans list
```

The flag takes precedence over `BEANS_PATH`, which takes precedence over the configured path.

## Terminal UI

Run `beans-tui`. Press `?` for the shortcuts available in the current view or `q` to quit.

![Atlas tree showing all five bean types, child progress, blockers and a Markdown checklist in the preview](docs/beans-tree.png)

**Plan a weekend ride** has one of two direct children complete (`1/2`) and blocks one other bean (`→ 1`). **Share a ride** and its children show `← blocked` because blockers apply to descendants too.

If the icons appear as squares, select a [Nerd Font](https://www.nerdfonts.com/) such as JetBrainsMono Nerd Font in your terminal. Milestones use a flag, epics a lightning bolt, features a star, bugs a beetle and tasks a checklist. Narrow rows show just the icon. Widen the pane or hide the preview with `v` to make room for type names.

### Create and edit

To add a task under **Plan a weekend ride**, highlight the epic and press `C`. Type a title, press `Enter` for an optional description, then press `Ctrl+T` to create it in **Todo**. You can skip the other fields.

| Action | Keys |
| --- | --- |
| Start a bean | `c` to create or resume a draft, `C` to create a child, `D` to start from a copy |
| Choose a parent | `Alt+P` toggles the highlighted bean as parent during creation. `Ctrl+P` searches for a parent. |
| Edit | `E` opens the form, `e` opens your external editor |
| Fill in the form | `Tab` / `Shift+Tab` move between fields, `←` / `→` change options, `Tab` completes a tag, `Ctrl+E` opens the description in your editor |
| Save | `Ctrl+S` saves with the selected status. When creating, `Ctrl+T` forces Todo and `Ctrl+N` saves and starts another with the same metadata. |
| Leave a new bean unfinished | `Esc` keeps the draft in memory, `Ctrl+D` discards it |

<a href="docs/beans-edit.png"><img src="docs/beans-edit.png" width="49%" alt="Edit Bean form with the weekend ride checklist in Markdown"></a>
<a href="docs/beans-blocking.png"><img src="docs/beans-blocking.png" width="49%" alt="Blocking picker showing that Plan a weekend ride blocks Share a ride"></a>

### Navigate and filter

| Action | Keys |
| --- | --- |
| Switch to tree, backlog or board | `1`, `2`, `3` |
| Navigate or reorder | `j` / `k` or `↓` / `↑` to move, `gg` / `G` for first / last, `J` / `K` to reorder |
| Navigate the tree | `h` / `←` to collapse or go to the parent, `l` / `→` to expand or enter a branch |
| Fold branches in tree or backlog | `z` toggles a branch, `zM` collapses all, `zR` expands all |
| Find and focus | `Ctrl+P` jumps to a bean, `:` searches commands, `-` jumps to the parent, `f` toggles subtree focus |
| Switch columns in backlog or board | `h` / `l` to navigate, `H` / `L` to move a bean (root beans only in backlog) |
| Filter by title, ID, type, status or tag | `/` to search, `g` then `t` to pick a tag, `Esc` to clear |
| Reuse filters | `F` opens **Ready to work**, **Blocked** and **Recently updated (7 days)**, or saves your current search, tag and preset together |
| Control the preview | `v` to toggle, `[` / `]` to resize, `Tab` to focus for scrolling |
| Follow relationships and Markdown references | `Enter` to open details, `Tab` to switch to links, `Enter` to follow |

Search opens matching branches temporarily. Clear the filter to restore your folds or reorder beans. The TUI saves the view, selections, filters and preview layout per checkout under `$XDG_STATE_HOME/beans/tui` (default `~/.local/state/beans/tui`).

### Plan and update work

Press `Space` to mark several beans before changing their properties together. For example, mark the map tasks, press `T` and enter `+maps, -old` to add one tag and remove another without replacing the rest.

| Action | Keys |
| --- | --- |
| Update properties | `s` for status, `t` for type, `P` for priority, `p` for parent, `T` for tags |
| Copy the ID | `y` |
| Undo the last change | `u` |
| Manage dependencies | `b` to choose which beans the current bean blocks, `Space` to toggle, `Enter` to apply |
| Inspect work | `d` opens the dependency tree, `x` toggles a Markdown checklist item |
| Archive completed or scrapped beans | `Space` to mark, `a` to review and confirm, `A` to toggle archived beans |
| Archive all matching completed or scrapped beans in the current view | `Ctrl+A`, then confirm |

## Web UI

Run `beans-serve` in your project and open [localhost:8080](http://localhost:8080/). Changes to bean files appear without a page reload.

Use **Backlog** to plan Todo and Draft work with child beans grouped under their parents. Switch to **Board** to track work by status.

<a href="docs/beans-web-backlog.png"><img src="docs/beans-web-backlog.png" width="49%" alt="Atlas backlog with Export a GPX file and Copy a short link nested under Share a ride"></a>
<a href="docs/beans-web-board.png"><img src="docs/beans-web-board.png" width="49%" alt="Atlas board with Todo, In Progress and Completed columns"></a>

Select a card to open its details alongside the board. Here, **Plan a weekend ride** has three children, blocks **Share a ride** and has one checklist item left.

![Plan a weekend ride open beside the board, showing its children, blocking relationship and ride checklist](docs/beans-web-detail.png)

Use `beans-serve --port 8081` to override `server.port` in `.beans.yml`. The server listens on all network interfaces and provides access to local workspaces and terminals. Keep it on a trusted network; don’t expose it to the public internet.

See the [frontend guide](frontend/README.md) to work on the SvelteKit UI.

## Coding agents

Agent setup is optional and project-local. Run it in a new or existing project. Repeat `--agent` to configure multiple clients, for example `beans init --agent omp --agent codex`.

| Setup guide | Command | What it adds |
| --- | --- | --- |
| [OMP (Oh My Pi)](docs/agents/omp.md) | `beans init --agent omp` | MCP, a workflow instruction and active bean reminders |
| [Codex](docs/agents/codex.md) | `beans init --agent codex` | MCP and a session hook |
| [Claude Code](docs/agents/claude-code.md) | `beans init --agent claude` | MCP and a session hook |
| [OpenCode](docs/agents/opencode.md) | `beans init --agent opencode` | MCP and the prompt plugin |
| [Warp](docs/agents/warp.md) | `beans init --agent warp` | Read-only MCP; enable it in Warp |

Rerun the same command to repair missing setup. Existing `beans` servers, custom extensions and unrelated settings are preserved. Review the files and approve any project hooks or servers in your client. `--beans-path` initializes a data directory only; run `--agent` from the project root without path overrides.

For CLI-only use, run `beans prime` for short workflow instructions. `beans prime --mcp` prints instructions for the [local MCP server](docs/agents/mcp.md); it doesn’t start the server.

Try asking: “Which unblocked bug should we tackle next? Show me the issue and its dependencies without claiming it.”

## Upgrading

Commit your project’s beans before upgrading. Review [changes on master](https://github.com/hamstah/beans/commits/master/), then run `git pull --ff-only` and `mise run install` in the Beans checkout. Use the same `BINDIR` as before if you changed it.

## Building from source

In the Beans checkout, review [mise.toml](mise.toml) and run `mise trust` once. Choose **one column** below. Make and just are optional shortcuts for the same mise tasks.

You can go straight to **Build**. It runs setup automatically: mise provisions Go, Node.js and pnpm, installs dependencies and generates GraphQL code. The build embeds the web UI and writes `./beans`, `./beans-tui` and `./beans-serve` to the checkout without installing them.

| Task | mise | [Make](Makefile) | [just](justfile) |
| --- | --- | --- | --- |
| Set up dependencies and generated code only | `mise run setup` | `make setup` | `just setup` |
| Build | `mise run build` | `make` or `make build` | `just` or `just build` |
| Build and install | `mise run install` | `make install` | `just install` |
| Regenerate GraphQL code | `mise run codegen` | `make codegen` | `just codegen` |
| Run the development servers | `mise run dev` | `make dev` | `just dev` |
| Run browser and Go tests | `mise run test` | `make test` | `just test` |

Only the Go live-reload server needs `watchexec`. Setup, building and installation don’t require it. See the [frontend guide](frontend/README.md) for development and browser test prerequisites.

## License

[Apache License 2.0](LICENSE).

# Mestrion

English | [Português](README.pt-BR.md)

[![Go Version](https://img.shields.io/badge/Go-1.27+-00ADD8?style=flat-square&logo=go)](https://golang.org)
[![Protocol: ACP](https://img.shields.io/badge/protocol-ACP-blue?style=flat-square)](https://agentclientprotocol.com)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg?style=flat-square)](LICENSE)

Terminal UI to drive multiple coding agents over the Agent Client Protocol (ACP) — OpenCode, Gemini (Antigravity CLI), and GitHub Copilot — with one-command backup and restore of every agent's configuration, skills, MCP setup, and full session history for migrating between machines.

## Features

- **One TUI, three native ACP agents**: runs `opencode acp`, `agy acp` (Gemini), and `copilot --acp` over stdio JSON-RPC, with no PTY scraping or adapter layer. Automatically picks the best-ranked installed agent and normalizes models, modes, and reasoning levels across agents.
- **Portable backup & migration**: `mestrion backup` packs all agents' configs, skills, MCP setup, and complete session histories into a single `.tar.gz`; `mestrion restore` brings everything back on another machine. Auth tokens are excluded by default, OpenCode's SQLite database is snapshotted and scrubbed of credentials, and restore validates paths and symlinks.
- **Session continuity**: continue the most recent session of the current directory (`-c`), pick any session interactively (`--resume` or `Ctrl+R`), resume by ID (`-r`), or start a fresh session (`Ctrl+N`); new sessions can also start with a model, mode, and skill preset.
- **Skills & presets**: fuzzy skill selector (`Ctrl+S`) with multi-select, inline `/skill-name` attachment with `Tab` completion, and full `SKILL.md` content injected once per session as a prompt resource block. Save and apply reusable skill presets from the picker.
- **Models, modes & reasoning**: model picker (`Ctrl+L`) that understands Gemini's model-family + reasoning-level layout, OpenCode's flat model list, and Copilot's duplicates; cycle modes with `Shift+Tab` or set `--model` / `--mode` at launch.
- **Permission handling**: per-request permission overlay with option keys, allow-once/reject shortcuts, and a queue counter for pending requests; `--dangerously-skip-permissions` auto-approves prompts and applies each agent's native skip mode where available.
- **Terminal workflow**: Bubble Tea UI with Markdown rendering, collapsible thinking and tool-output visibility, mouse/keyboard scrolling, fuzzy command palette (`Ctrl+K`), slash commands, and live usage/status updates.
- **Safe by default**: backup archives use a versioned manifest, reject path traversal and symlinks escaping the home directory, refuse to overwrite on restore without `--force`, and support `--dry-run` previews.

Interface labels and CLI messages are currently in Brazilian Portuguese.

## Supported Agents

Ranked best to worst by the public cost leaderboard of the **LLM Benchmark v5** (AkitaOnRails, Nov 2026; all evaluated models passed the quality gate with zero nudges):

| Rank | `--agent` | Binary | Benchmark model | Notes |
|---|---|---|---|---|
| 1 | `opencode` | `opencode acp` | DeepSeek V4.1 Flash — #3, US$ 0.56 | Default when installed |
| 2 | `gemini` | `agy acp` | Gemini 4 Hydrogen #4 (US$ 1.89), Gemini 4 Neon #8 (US$ 3.10) | Aliases: `agy`, `antigravity` |
| 3 | `copilot` | `copilot --acp` | Not benchmarked | `auto` routes to Claude Sonnet 5.5 (#6) / GPT-6.2 Sol (#5); alias: `github-copilot` |

The default agent is the best-ranked one whose binary is found on `PATH`. Agents not installed are flagged in `--help` and rejected with a clear error. Use `--bin <path>` to point at a different executable.

## Quick Start

### Prerequisites

- Go 1.27+ (to build from source)
- At least one supported agent installed and authenticated:
  - **OpenCode** (`opencode`, login with `opencode auth login`)
  - **Gemini** (`agy`, login with `agy login`)
  - **GitHub Copilot** (`copilot`, login with `copilot login`)
- Optional: `sqlite3` CLI for consistent online snapshots of OpenCode's database during backup (without it, the database is copied raw with a warning)

### Build from Source

```bash
git clone https://github.com/winstonajr/mestrion.git && cd mestrion
make build
make install    # installs to ~/.local/bin/mestrion
```

Or install directly with Go:

```bash
go install github.com/winstonajr/mestrion/cmd/mestrion@latest
```

Run it:

```bash
mestrion                 # new session with the best-ranked installed agent
```

## Usage

```bash
mestrion                                    # default agent in the current directory
mestrion --agent gemini                     # choose the agent
mestrion --agent copilot -c                 # continue the latest session in this directory
mestrion --resume                           # pick a session interactively
mestrion -r <session-id>                    # resume a session by ID
mestrion --agent opencode \
  --model opencode/deepseek-v4.1-flash-free \
  --mode plan                               # model and mode are agent-specific
mestrion --preset backend                   # attach a saved skill preset to the first message
mestrion --dangerously-skip-permissions      # auto-approve permission requests
mestrion --list-skills                      # list discovered skills and exit
mestrion --version
```

### CLI Options

| Option | Description |
|---|---|
| `--agent <id>` | Agent profile: `opencode`, `gemini` (`agy`, `antigravity`), or `copilot` (`github-copilot`). Defaults to the best-ranked installed agent |
| `--bin <path>` | Override the agent binary path |
| `-c` | Continue the most recent session for the current directory |
| `--resume` | Choose a session to resume from an interactive picker |
| `-r <id>` | Resume a session by ID |
| `--model <id>` | Model ID for the session (agent-specific) |
| `--mode <id>` | Mode ID for the session (agent-specific) |
| `--preset <name>` | Attach a saved skill preset to the first message |
| `--dangerously-skip-permissions` | Auto-approve permission requests and enable native skip mode where supported |
| `--list-skills` | List discovered skills and exit |
| `--version` | Print the version and exit |
| `-h`, `--help` | Show usage and available agents |

## Backup and Restore

Mestrion's differentiator is moving all of your agents to a new PC without losing any session history:

```bash
mestrion backup                               # all agents -> mestrion-backup-YYYYMMDD-HHMMSS.tar.gz
mestrion backup -o old-pc.tar.gz              # choose the output file
mestrion backup -agents opencode,copilot      # subset of agents (or "all")
mestrion backup --include-auth                # include login tokens (excluded by default)
mestrion restore old-pc.tar.gz                # restore into the current home
mestrion restore --dest /mnt/pc2 --dry-run backup.tar.gz   # preview without writing
mestrion restore --dest /target --force backup.tar.gz      # overwrite existing files
```

Backup flags: `-o <file>` (output archive), `-agents <list>` (comma-separated, default all), `--include-auth`, `--force` (overwrite existing archive).

Restore flags: `--dest <dir>` (destination, default user home), `--force` (overwrite existing paths), `--dry-run` (report counts and sizes only).

What goes into the archive (paths relative to the home directory):

| Agent | Archived | Excluded / conditional |
|---|---|---|
| **OpenCode** | `~/.config/opencode`, `~/.local/share/opencode` (including `opencode.db` and `tool-output`) | Logs, `shell`, `snapshot`, `repos`; `auth.json` only with `--include-auth` |
| **Gemini** | `~/.gemini/config`, `~/.gemini/antigravity-cli` (except `bin`, `log`, `cache`), `~/.gemini/antigravity-acp`, `~/.gemini/settings.json`, `projects.json`, `history` | `oauth_creds.json`, `google_accounts.json`, `acp_token.json` only with `--include-auth` |
| **Copilot** | `~/.copilot` (config, MCP config, `session-state` histories, skills) | Logs and lock files |
| **Shared** | `~/.agents/skills` and relative symlinks inside archived trees (for example `~/.copilot/skills/*` → `~/.gemini/config/skills/*`) | Symlinks pointing outside the home directory are skipped with a warning |

Notes:

- Archives are gzip-compressed tar files with a `mestrion-backup/v1` manifest (`mestrion-backup.json`).
- OpenCode's `opencode.db` is copied with SQLite's online `.backup`; without auth, the `credential`, `account`, and `env_secret` tables are cleared and the database is vacuumed before archiving. If `sqlite3` is missing or fails, the raw file is copied with a warning.
- Without `--include-auth`, no tokens travel in the archive: log in again on the new machine, or use `--include-auth` (the archive is created with mode `0600`).
- Run `mestrion restore` on the destination before opening the agents. Gemini state includes `brain/` scratch artifacts and conversation databases, so full archives can be large (hundreds of MB compressed for heavy usage).
- Restore refuses conflicts unless `--force` is given and rejects malicious paths or symlinks that escape the destination home.

## Skills

Mestrion discovers skills from each agent's own locations, with the workspace taking precedence over global roots (the first root defining a name wins). SKILL.md files are read from `<root>/<skill-name>/SKILL.md`; symlinked skill directories are supported.

| Agent | Workspace roots (current directory up to the repo root) | Global roots |
|---|---|---|
| **OpenCode** | `.opencode/skills`, `.claude/skills`, `.agents/skills` | `~/.config/opencode/skills`, `~/.claude/skills`, `~/.agents/skills` |
| **Gemini** | `.agents/skills`, `.agent/skills`, `_agents/skills`, `_agent/skills` | `~/.gemini/config/skills`, `~/.gemini/antigravity-cli/skills`, `~/.gemini/antigravity-cli/builtin/skills` |
| **Copilot** | `.github/skills`, `.agents/skills`, `.claude/skills` | `~/.copilot/skills`, `~/.agents/skills` |

- `Ctrl+S` opens the skill picker: fuzzy search, `Space` toggles items, `Enter` confirms.
- `Ctrl+A` in the picker saves the current selection as a preset; `Tab` switches to the presets tab, where `Enter` applies and `Ctrl+X` deletes a preset.
- Typing `/skill-name` in the message attaches the skill inline; `Tab` completes.
- Each skill is embedded as a resource containing the full `SKILL.md`, once per session.
- Presets are stored in `~/.config/mestrion/presets.json`.

## Keyboard Shortcuts

- `Enter` / `Alt+Enter` : send message / insert newline.
- `Esc` : close an overlay, clear suggestions, or cancel the running turn.
- `Ctrl+R` : open the session picker (`Enter` resumes, arrows navigate).
- `Ctrl+N` : start a new session.
- `Ctrl+K` : open the command palette (local and agent slash commands).
- `Ctrl+L` (or `/modelo`) : open the model picker (`↑`/`↓` selects a model, `←`/`→` adjusts reasoning level, `Enter` applies).
- `Ctrl+S` : open the skill picker (`Space` toggles, `Enter` confirms, `Tab` switches tabs, `Ctrl+A` saves a preset, `Ctrl+X` deletes a preset).
- `Shift+Tab` : cycle through the agent's modes (e.g. Gemini `default`, `accept-edits`, `auto`, `plan`; Copilot `Agent`, `Plan`, `Autopilot`; OpenCode `build`, `plan`).
- `Ctrl+T` : show or hide thinking blocks.
- `Ctrl+O` : show or hide tool outputs.
- `PgUp` / `PgDn` or mouse wheel : scroll the transcript.
- `Ctrl+C` : clear the input, cancel the turn, or quit on the second press.
- `Ctrl+D` : quit.
- Permission prompt: `Y` or `Enter` allows once, `N` rejects, `1`–`9` picks an option, `Esc` cancels; queued requests show `+N`.

## Development and Testing

```bash
go test -v -race ./...
go vet ./...
```

Makefile targets:

```bash
make build         # compile bin/mestrion with version, commit, and date via ldflags
make install       # install to ~/.local/bin/mestrion
make test          # unit tests
make test-race     # tests with the race detector
make coverage      # coverage report (coverage.out + coverage.html)
make check         # gofmt check + go vet + unit tests
make lint          # check + golangci-lint if available
make fmt / tidy    # formatting and go.mod maintenance
```

## Contributing

This project follows **GitFlow** and [Conventional Commits](https://www.conventionalcommits.org/):

- Primary branches: `main` (releases) and `develop` (integration).
- Working branches: `feature/*`, `fix/*`, `docs/*`, `ci/*`, `chore/*`.
- Commit format: `<type>(scope): short imperative description` (e.g., `feat(backup): add gzip archive restore`, `fix(tui): handle flat model lists`).

## License

Distributed under the **MIT** License. See [LICENSE](LICENSE) for more information.

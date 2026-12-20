# Troubleshooting

Start with:

```bash
mestrion doctor
mestrion doctor --json
```

`doctor` is read-only. It checks supported agent binaries, versions, credential-file presence, backup size estimates, `sqlite3` availability, and MCP server configuration.

## Missing ACP adapter

Symptom: Mestrion reports `agent ... is not installed: binary "..." not found on PATH`, or `doctor` marks an agent as not installed.

1. Install the adapter for the agent you use. Each agent page lists the exact command under [docs/agents/](agents/).
2. Accept the interactive install offer with `mestrion setup` or `mestrion doctor --fix`. Use `--yes` only when you want to confirm every missing adapter install without prompts.
3. Use a binary outside `PATH` with `--bin /path/to/adapter`.
4. If an installer added a binary in the current shell, open a new terminal or refresh `PATH`, then run `mestrion doctor` again.

No installer runs without confirmation.

## Agent fails to launch or times out during ACP startup

1. Run the adapter binary with `--version` to confirm it starts.
2. Check authentication for that agent (for example `codex login`, `opencode auth login`, `copilot login`). See the agent page in [docs/agents/](agents/).
3. Check that the adapter supports ACP. Mestrion expects ACP JSON-RPC over stdio; it does not scrape terminal output.
4. Try selecting a different agent with `--agent <id>` to isolate adapter-specific failures.
5. Collect diagnostics with `mestrion doctor --json`; credentials contents are never printed.

## SQLite snapshot fallback

Symptom: `sqlite3` is reported as not found, or backup/doctor shows a warning about SQLite snapshots.

Install the `sqlite3` command-line tool so Mestrion can use SQLite's online backup for Codex and OpenCode databases. Without it, Mestrion copies raw database files and warns that a running agent could leave an inconsistent copy. Prefer closing the agent before backing up if `sqlite3` is unavailable.

## MCP configuration issues

`mestrion doctor` reads each agent's MCP configuration and reports invalid JSON/TOML, missing command binaries, duplicate server names, and references to unset environment variables. Each issue includes the configuration path and a fix hint. The same details are available in `mestrion doctor --json` under `agents[].mcp_configs`.

| Agent | Files checked |
| --- | --- |
| Claude Code | `~/.claude.json` (including per-project `mcpServers`) and `~/.mcp.json` |
| Codex | `~/.codex/config.toml` (`[mcp_servers.<name>]`) |
| Gemini | `~/.gemini/settings.json` |
| OpenCode | `~/.config/opencode/opencode.json` and `opencode.jsonc` |
| Copilot | `~/.copilot/mcp-config.json` |

The check is read-only and does not print environment values, argument values, or literal secrets. Disabled servers (`disabled: true` or `enabled: false`) and remote-only servers with a `url` are skipped. A command is reported as missing only when it cannot be resolved on the current `PATH`; environment references such as `$NAME`, `${NAME}`, `${env:NAME}`, and `env_vars` entries are reported when they are unset in the environment running `mestrion`. `${NAME:-fallback}` is treated as set.

Limits: Mestrion parses common JSON/JSONC layouts and Codex table-style TOML rather than each agent's full schema or every TOML feature. The check does not validate credentials, network reachability, server arguments, project-local configs in arbitrary working directories, or variables defined only in shell startup files. Doctor never edits MCP configuration; update the reported file or start `mestrion` with the required environment variables.

## Credential-file permission warnings

If `doctor` says a credential file is accessible by group or others, restrict it:

```bash
chmod 600 ~/.claude/.credentials.json
```

Use the path printed by `doctor`. Mestrion does not change permissions automatically.

Authentication files are excluded by default. If you migrate with `--include-auth`, encrypt the archive (`--encrypt` or `--recipient`) and delete the archive after restoring. Sign in again on the destination machine whenever possible.

## Restore conflicts and unsafe archives

- Run `mestrion restore --dry-run <archive>` first to inspect paths, conflicts, and totals.
- Default restore refuses to overwrite existing paths. Use `--force` only after reviewing what will be replaced.
- Restore rejects path traversal, duplicate entries, unsupported entry types, and symlinks escaping the destination home. A rejected archive is left untouched.
- Encrypted archives prompt for the passphrase, or use `--identity <file>` for an age identity.
- Restore into the new machine before starting the agents.

## Update failures

- Automatic updates are disabled with `MESTRION_NO_UPDATE=1`.
- Run `mestrion update` to retry immediately. Updates verify the release archive checksum before replacing the binary, run the updated binary with `--version`, and automatically restore the previous binary if that smoke check fails.
- Use `mestrion update --check` to report whether an update is available without installing it. The default channel is `stable`; pass `--channel beta` or set `MESTRION_UPDATE_CHANNEL=beta` to include prereleases.
- If automatic or manual updates fail, verify network access to GitHub Releases and that the install location is writable. Package-manager (Homebrew, Scoop, winget, AUR/system), source-build, and `go install` installations are detected and are not overwritten; update them with `brew upgrade mestrion`, `scoop update mestrion`, `winget upgrade mestrion`, your system package manager, `make build && make install`, or `go install github.com/winstonajr/mestrion/cmd/mestrion@latest`.

## `msn` alias conflicts

The installer creates `msn` only when no `msn` command already exists. If Mestrion skipped the alias, call `mestrion` directly or choose a different alias in your shell configuration.

## Check agent ACP initialization

`mestrion doctor` reports installed agent binaries, versions, detected credential files, and estimated backup sizes. To also check whether installed agents can start their ACP protocol, run:

```sh
mestrion doctor --acp
```

Add `--json` to get an `acp_initialization.status` result for each agent. Possible statuses are `initialized`, `failed`, `timeout`, and `not_installed`. The default timeout is five seconds per agent; set `--acp-timeout 10s` to change it (maximum 30 seconds).

This check is opt-in. It starts the agent in ACP mode and sends only the protocol `initialize` request; it does not create an ACP session or write Mestrion configuration. A `failed` result can mean the agent process exited or rejected the initialization request. A `timeout` means it did not complete initialization within the configured limit.

If initialization fails, confirm that the agent's ACP adapter is installed and up to date, then run its normal login command if needed. The doctor check does not validate account access or send a prompt.

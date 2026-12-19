# Backup and restore

Mestrion archives state for Claude Code, Codex, Gemini/Antigravity, OpenCode, and GitHub Copilot. Archives are gzip-compressed tar files with a `mestrion-backup/v1` manifest.

```bash
msn bk
mestrion backup -o old-machine.tar.gz
mestrion backup -agents claude,codex
mestrion backup --include-auth
msn rs old-machine.tar.gz
mestrion restore --dest /mnt/new-home --dry-run old-machine.tar.gz
mestrion restore --dest /mnt/new-home --force old-machine.tar.gz
```

`bk` and `rs` are aliases for `backup` and `restore`.

Backup options: `-o <file>` chooses the archive, `-agents <list>` selects comma-separated agents (default `all`), `--include-auth` includes supported authentication files, and `--force` replaces an existing output archive.

Restore options: `--dest <dir>` selects the destination home, `--force` permits replacing existing paths, and `--dry-run` reports what would be restored without writing.

## Archived state

Paths below are relative to the user's home directory.

| Agent | Included | Excluded or conditional |
|---|---|---|
| Claude Code | `~/.claude` settings, skills, agents/commands, plugins, projects, transcripts and history; `~/.claude.json` global config, MCP servers and project state | Debug logs, caches, downloads, backups, shell snapshots and session environment; `.credentials.json` only with `--include-auth`; macOS Keychain credentials are not archived |
| Codex | `~/.codex` config, skills, sessions/index, memories, rules, SQLite state/history and plugins | Cache, logs, temporary files, locks/sockets and `vendor_imports`; `auth.json` only with `--include-auth` |
| Gemini | `~/.gemini/config`, `antigravity-cli` (except `bin`, `log`, `cache`), `antigravity-acp`, settings, project list and history | `oauth_creds.json`, `google_accounts.json` and `acp_token.json` only with `--include-auth` |
| OpenCode | `~/.config/opencode` and `~/.local/share/opencode`, including `opencode.db` and tool output | Logs, shell, snapshots and repos; `auth.json` only with `--include-auth` |
| Copilot | `~/.copilot` configuration, MCP settings, session histories and skills | Logs and lock files |
| Shared | `~/.agents/skills` and relative symlinks inside archived trees | Symlinks pointing outside the home directory are skipped with a warning |

## SQLite, credentials, and permissions

When `sqlite3` is installed, OpenCode and Codex databases are copied with SQLite's online `.backup`. For OpenCode backups without authentication, the `credential`, `account`, and `env_secret` tables are cleared and the snapshot is vacuumed. If `sqlite3` is unavailable or snapshotting fails, Mestrion copies the raw database and reports a warning.

Authentication files are excluded unless `--include-auth` is set. Archives are created with mode `0600`. If auth is included, use encrypted storage or a trusted transfer channel and remove the archive when migration is complete.

## Restore safety

Restore rejects unexpected archive paths, path traversal, duplicate file entries, unsupported entry types, and symlinks resolving outside the destination home. Existing destinations are reported as conflicts unless `--force` is provided. `--dry-run` scans and validates the archive without writing.

Restore into the target home before starting the agents. Large histories and databases can make archives sizable.

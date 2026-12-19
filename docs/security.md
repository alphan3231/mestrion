# Security and privacy

## What is archived

Backups include the supported agent configuration, MCP setup, skills, and session history described in [backup.md](backup.md). Authentication files and tokens are excluded by default. Some SQLite databases are snapshotted online; OpenCode credential tables are scrubbed when authentication is excluded.

With `--include-auth`, supported login files are added to the archive. They can grant access to accounts: use this only when necessary, protect the archive, transfer it through a trusted channel, and delete it securely after migration. Archives are created with filesystem mode `0600`.

## Local processing

Backup and restore operate on local files. Mestrion does not upload archives, configuration, or session history. The TUI sends user prompts to whichever agent CLI the user selected; that agent may communicate with its provider according to its own behavior and configuration.

## Restore validation

The archive manifest is versioned. Restore rejects unexpected paths, traversal, duplicate file entries, unsupported entry types, and symlinks whose targets escape the destination home. Existing paths are left untouched unless `--force` is explicitly supplied. Review archives from untrusted sources and use `--dry-run` before restoring them.

## Context transfer

Mestrion does not currently transfer conversation context when changing agents. If an optional context-transfer feature is added, it must show the exact summary to the user before sending it and warn that the summary may contain sensitive information and will be sent to the selected agent provider.

## Reporting a vulnerability

Please report security issues privately through [GitHub Security Advisories](https://github.com/winstonajr/mestrion/security/advisories/new), rather than opening a public issue. See [SECURITY.md](../SECURITY.md) for reporting details.

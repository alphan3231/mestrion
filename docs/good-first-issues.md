# Good first issues

These are draft issue ideas for maintainers to create and label `good first issue`.

1. **Add a focused test for a backup exclusion rule** — create a temporary home, add one excluded cache/log path and one retained file, then assert only the retained file is archived.
2. **Test restore dry-run accounting** — verify file count, symlink count, and byte totals without creating destination files.
3. **Improve the missing-agent help hint** — include the adapter package or official installation URL for the selected agent; keep both locales consistent.
4. **Document one agent's archive format** — add a concise example of what is included and excluded to `docs/backup.md`.
5. **Add a new ACP agent profile** — follow the steps in `CONTRIBUTING.md`, including model normalization and backup tests.
6. **Translate a small set of CLI messages to a new locale** — add locale selection coverage and document the supported language name.
7. **Add a test for symlink validation edge cases** — cover a relative link within the home and one whose normalized target escapes it.
8. **Improve shell completion for restore flags** — add context-aware archive and destination completion for one shell and verify generated output.
9. **Add examples for skill presets** — document creating and applying a preset without exposing private project data.
10. **Add a regression test for `--force` conflicts** — prove a non-force restore preserves existing file contents and force restore replaces them.

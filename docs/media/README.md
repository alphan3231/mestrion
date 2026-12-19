# Regenerating demos

The tapes in `docs/media/tapes/` use the repository's fake ACP agent and the
sanitized fixture in `testdata/demo-home/`. No provider accounts or credentials
are required.

Install [VHS](https://github.com/charmbracelet/vhs), then run:

```sh
make demos
```

The target builds the CLI and fake agent, creates temporary command aliases for
the five supported profiles, copies the fixture to isolated temporary homes,
and asks VHS to regenerate `demo-backup.gif`, `demo-tui.gif`, and
`demo-tui-compact.gif`. Automatic update checks are disabled in these isolated
runs. Temporary files are removed when the command exits. VHS is intentionally
not added as a Go dependency.

The backup tape demonstrates `msn bk` and a `msn rs --dry-run`; the TUI tape
uses a medium terminal size to show `Ctrl+G` switching from Claude Code to
Codex, then opens the model and skills pickers, cycles the mode, and changes
the theme. The compact tape repeats the interaction in a small terminal to
show the responsive layout. GIFs are generated artifacts and should be reviewed
before publishing. Static review screenshots are kept outside the repository.

# Skills and presets

Mestrion discovers skills from each agent's native roots. Workspace roots are searched before global roots; the first root that defines a skill name wins. A skill is a directory containing `SKILL.md`. Symlinked skill directories are supported.

| Agent | Workspace roots (current directory through repository root) | Global roots |
|---|---|---|
| Claude Code | `.claude/skills` | `~/.claude/skills` |
| Codex | `.agents/skills` | `~/.agents/skills`, `~/.codex/skills` |
| Gemini | `.agents/skills`, `.agent/skills`, `_agents/skills`, `_agent/skills` | `~/.gemini/config/skills`, `~/.gemini/antigravity-cli/skills`, `~/.gemini/antigravity-cli/builtin/skills` |
| OpenCode | `.opencode/skills`, `.claude/skills`, `.agents/skills` | `~/.config/opencode/skills`, `~/.claude/skills`, `~/.agents/skills` |
| Copilot | `.github/skills`, `.agents/skills`, `.claude/skills` | `~/.copilot/skills`, `~/.agents/skills` |

`Ctrl+S` opens the fuzzy skill picker. Press `Space` to toggle selections and `Enter` to apply them. Typing `/skill-name` attaches a skill inline; `Tab` completes the name. The full `SKILL.md` content is sent as a prompt resource once per session.

In the picker, `Ctrl+A` saves the current selection as a preset. `Tab` switches to the presets tab, where `Enter` applies a preset and `Ctrl+X` deletes one. Presets are stored in `~/.config/mestrion/presets.json`; `--preset <name>` attaches one to the first message of a new session.

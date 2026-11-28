# Design

## Context

Facts about agy 1.5.19. Each was tested on macOS, unless the source says otherwise.

| Fact | Source |
|---|---|
| The command is `agy`. | `which agy`, `agy --version` |
| `agy plugin install <dir>` copies a plugin directory to `~/.gemini/config/plugins/<name>/`. A second install prints `(replaced existing installation)` and has the new content. | probe plugin |
| A plugin is `plugin.json`, `hooks.json`, and `skills/<name>/SKILL.md`. | probe plugin, `agy plugin validate` |
| `hooks.json` maps a hook name to events. `PostToolUse` takes `matcher` (regex) and `hooks` (`type`, `command`). | probe plugin |
| Hooks get the tool names `write_file` and `edit_file`. The docs list `write_to_file`, `replace_file_content`, and `multi_replace_file_content`, and a hook with those names did not fire. | probe hook that logged `toolCall.name` |
| The agent has only two file-edit tools: `edit_file` and `write_file`. It refused `sed_file` and `notebook_edit`. | `agy -p` |
| `agy plugin validate` accepts any matcher name, even `bogus_tool`. | `agy plugin validate --json` |
| One invalid hook entry makes agy skip every hook in the plugin. agy only logs a warning. | `--log-file` |
| `agy -p` does not attach `@file` or `@file:2-2`. | `agy -p` in plan mode |
| The TUI enables bracketed paste (`ESC[?2004h`). | `script` capture |

## Goals / Non-Goals

**Goals:**
- `docent install agy` gives agy the skill and the reload hook, like `claude`.

**Non-Goals:**
- `@file` refs for agy. Not verified in the TUI, so agy gets plain refs.
- Gemini CLI. It is replaced by agy.

## Decisions

- **Plugin, not plain files.** agy copies the plugin and replaces an earlier install, so docent does not edit `~/.gemini/config/hooks.json`, and `agy plugin uninstall docent` removes all of it. The alternative (write the skill to `~/.agents/skills/` and merge a `docent` key into the user's `hooks.json`) needs a JSON merge into a file that the user owns.
- **Temporary directory.** agy copies the plugin, so docent does not keep a copy, unlike the Claude Code marketplace directory.
- **Skill from `assets.Skill`.** The plugin asset holds only `plugin.json` and `hooks.json`. docent writes the shared skill into the temporary directory, so there is one skill source.
- **No `version` in `plugin.json`.** `agy plugin validate --strict` warns, but a version matters only for marketplace listing.

## Risks / Trade-offs

- agy tool names can change, and `validate` will not catch it. → `assets` tests pin the matcher. Re-run the probe after agy upgrades if the reload stops.

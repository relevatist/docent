# Proposal

## Why

Antigravity CLI (`agy`) is Google's coding agent CLI and the successor to Gemini CLI. docent supports Claude Code, oh-my-pi, and codex, but not agy. agy users get no skill and no editor reload after agent edits.

## What Changes

- `docent install agy` installs a `docent` agy plugin through `agy plugin install`. The plugin holds the shared skill and a `PostToolUse` hook that runs `docent reload --quiet` after `write_file` and `edit_file`.
- The install checklist and usage list `agy`.
- The `docent new` harness list adds `agy` after `codex`.
- `docent send ref` uses plain refs (`file:10-20`) for agy, the existing default for other harnesses. No code change.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `harness-integration`: new `agy` install target, plugin, and reload hook.
- `harness-input`: agy enables bracketed paste.
- `workstream-picker`: `agy` in the default harness list.

## Impact

- New `assets/antigravity-plugin/` (`plugin.json`, `hooks.json`), embedded as `assets.AntigravityPlugin`.
- `cmd/docent/install.go`, `cmd/docent/main.go`, `internal/tui/picker.go`, and their tests.
- Docs: `docs/harnesses.md`, `docs/install.md`, `docs/commands.md`, `README.md`.

# Tasks

## 1. Plugin

- [x] 1.1 Add `assets/antigravity-plugin/plugin.json` and `hooks.json` (matcher `write_file|edit_file`, command `docent reload --quiet`), embedded as `assets.AntigravityPlugin`; verify `TestAntigravityHooks` and `TestAntigravityPluginFiles`.
- [x] 1.2 Verify that `agy plugin validate` accepts the plugin and that a probe hook with the same matcher fires on a write and an edit with `agy -p`.

## 2. Install

- [x] 2.1 Add the `agy` target to `cmd/docent/install.go` (temporary directory, `agy plugin install`, cleanup), the usage, and `main.go`; verify `TestInstallAgy` with a fake `agy`, and the checklist test.
- [x] 2.2 Run `docent install agy` twice on a real agy 1.5.19; verify `agy plugin list` shows the skill and the hook, and the second run replaces the first.

## 3. Picker and docs

- [x] 3.1 Add `agy` to the default harness list in `internal/tui/picker.go`; verify the picker test.
- [x] 3.2 Update `docs/harnesses.md`, `docs/install.md`, `docs/commands.md`, and `README.md`; verify `make check`.

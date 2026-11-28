# Spec Delta

## ADDED Requirements

### Requirement: Antigravity CLI plugin
For `agy`, docent SHALL write its embedded Antigravity CLI plugin (`plugin.json`, `hooks.json`, and the skill at `skills/docent/SKILL.md`) to a new temporary directory, run `agy plugin install <dir>`, and then remove the directory. agy copies the plugin to `~/.gemini/config/plugins/docent/` and replaces an earlier install. docent SHALL NOT edit agy settings or hook files.

#### Scenario: First install
- **WHEN** the user runs `docent install agy`
- **THEN** docent prints and runs `agy plugin install <dir>`, and `agy plugin list` shows the `docent` plugin with the `docent` skill and the `docent-reload` hook

#### Scenario: Reinstall
- **WHEN** the user installs for `agy` again after upgrading docent
- **THEN** agy replaces the installed plugin with the new binary's skill and hook

#### Scenario: Temporary directory removed
- **WHEN** `docent install agy` completes
- **THEN** the temporary plugin directory no longer exists

## MODIFIED Requirements

### Requirement: Generic agent skill
docent SHALL ship one agent skill in the standard `SKILL.md` format. The skill SHALL tell the harness when and how to run `docent open`, `docent reload`, and `docent tour`, and SHALL define the tour file format with an example. The skill SHALL NOT depend on any one harness.

#### Scenario: Harness reads the skill
- **WHEN** Claude Code, oh-my-pi, codex, or Antigravity CLI loads the skill
- **THEN** the skill gives the commands and the tour format with no harness-specific steps

### Requirement: Install for chosen harnesses
`docent install [agy|claude|codex|omp|zellij]... [--force]` SHALL install docent for each named item. With no names on a terminal, it SHALL show a checklist of the four harnesses and `zellij`, each checked when its command is on `PATH`, and SHALL install the checked ones when the user confirms. With no names and no terminal, it SHALL print usage and exit 2. It SHALL print each path it writes and each command it runs.

#### Scenario: Names given
- **WHEN** the user runs `docent install codex omp`
- **THEN** docent installs for codex and omp and shows no checklist

#### Scenario: Checklist
- **WHEN** the user runs `docent install` on a terminal with `claude`, `omp`, and `zellij` on `PATH`
- **THEN** a checklist shows Claude Code, oh-my-pi, and Zellij checked and Antigravity CLI and codex unchecked

#### Scenario: Zellij item in the checklist
- **WHEN** the checklist shows the `zellij` item
- **THEN** its detail names the `Alt w` key and the Zellij config path that docent would change

#### Scenario: Checklist cancelled
- **WHEN** the user cancels the checklist
- **THEN** docent writes nothing and exits non-zero

#### Scenario: No terminal
- **WHEN** the user runs `docent install` with no names and no terminal
- **THEN** docent prints usage and exits 2

#### Scenario: Unknown harness
- **WHEN** the user runs `docent install vim`
- **THEN** docent names the unknown harness and exits 2

### Requirement: Reload after harness edits
For harnesses with an after-edit hook, docent SHALL ship an adapter that runs `docent reload` after the harness edits or writes a file, and `docent install` SHALL install it. docent SHALL ship a `PostToolUse` hook in the Claude Code plugin, a `PostToolUse` hook in the Antigravity CLI plugin that matches `write_file` and `edit_file` (the tool names that agy 1.5.19 gives to hooks), and an oh-my-pi extension. Harnesses without an adapter SHALL rely on the skill telling them to run `docent reload`.

#### Scenario: Claude Code edits a file
- **WHEN** the Claude Code adapter is installed and Claude Code edits `a.go`
- **THEN** the editor in the same tab reloads `a.go`

#### Scenario: oh-my-pi edits a file
- **WHEN** the oh-my-pi adapter is installed and oh-my-pi edits `a.go`
- **THEN** the editor in the same tab reloads `a.go`

#### Scenario: Antigravity CLI edits a file
- **WHEN** the Antigravity CLI adapter is installed and agy writes or edits `a.go`
- **THEN** the editor in the same tab reloads `a.go`

#### Scenario: Hook outside docent
- **WHEN** an adapter fires while the harness runs outside a docent workstream
- **THEN** the adapter does nothing and does not fail the harness's edit

# Spec Delta

## MODIFIED Requirements

### Requirement: Choose the harness
`enter` in the directory list SHALL open the tab with the default harness: the harness of the current tab, or the config `harness` when docent cannot find one. `alt-enter` SHALL first show a harness list: the default harness, then the config aliases in name order, then `claude`, `omp`, `codex`, `agy`, with each value once. In the harness list, `enter` SHALL choose the typed text (a command with args, or an alias name) when it has a space or nothing matches, else the selected harness.

#### Scenario: Default from current tab
- **WHEN** `docent new` runs in a workstream tab whose harness is `omp`, and the user presses `enter` on a directory
- **THEN** the new tab runs `omp`

#### Scenario: Pick an alias
- **WHEN** the config has `[harnesses.omp-sandbox]`, and the user presses `alt-enter` on a directory, types `sand`, and presses `enter`
- **THEN** the new tab runs the `omp-sandbox` alias

#### Scenario: Typed command with args
- **WHEN** the user types `claude --model opus` in the harness list, nothing matches, and the user presses `enter`
- **THEN** the harness pane of the new tab runs `claude --model opus`

#### Scenario: Typed command that matches a harness
- **WHEN** the user types `omp -s` in the harness list, `omp-sandbox` is selected, and the user presses `enter`
- **THEN** the harness pane of the new tab runs `omp -s`

#### Scenario: Typed command in the home directory
- **WHEN** the user types `~/bin/box omp` in the harness list and confirms
- **THEN** the harness pane of the new tab runs `box` from the `bin` directory in the home directory, with the arg `omp`

#### Scenario: Empty harness
- **WHEN** nothing matches in the harness list, the typed text is empty or spaces, and the user presses `enter`
- **THEN** docent prints that the harness is empty and opens nothing

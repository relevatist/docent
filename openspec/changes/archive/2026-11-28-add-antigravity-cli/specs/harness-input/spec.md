# Spec Delta

## MODIFIED Requirements

### Requirement: Never submit
`docent send` SHALL NOT submit the harness input. The user SHALL submit it. This guarantee requires a harness that enables bracketed paste (Claude Code, omp, codex, and agy do).

#### Scenario: After sending
- **WHEN** `docent send ref a.go:1` completes
- **THEN** the text is in the harness input and the harness has not received an Enter key

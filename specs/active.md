# Active spec

This file points to the spec that governs the current task. Workers read this file first.

- Active: `specs/06-ci.md` (CI and PR checks: GitHub Actions test + Docker build workflows, branch protection on `main`).
- Queue, in order (next first):
  1. `specs/07-agent-pr-workflow.md` — build `.coderabbit.yaml` and the `hold` label.
  2. `specs/05-ui-ux.md` — amendment: the Add, Remove, Enshrine team, Look up, and Delete memorial buttons become icon-only, with an accessible name and a tooltip (owner decision 2026-12-22; login, welcome, and guide link-buttons and the theme menu keep their text).
- Interview record: Final `project.md` in the session workspace governs all four specs; on conflict, the active spec wins for its own scope.
- To switch tasks: when every acceptance box in the active spec is checked, the agent replaces the Active line with the first spec in the queue and removes it from the queue, in its own PR, without asking (owner decision 2026-12-22). The owner can reorder or add to the queue at any time. No other file governs until pointed here.

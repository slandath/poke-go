# Active spec

This file points to the spec that governs the current task. Workers read this file first.

- Active: `specs/05-ui-ux.md`, decision 11 only: the Add, Remove, Enshrine team, Look up, and Delete memorial buttons become icon-only, with an accessible name and a tooltip (owner decision 2026-12-22; the login buttons, guide link-buttons, and theme menu keep their text). The rest of spec 05 is done; its open acceptance box is decision 11's.
- Queue, in order (next first): empty. Spec 06 is implemented (2026-12-24). Spec 07's config and labels are built; its remaining acceptance boxes are ticked as real PRs prove them, not as a task.
- If the queue is empty when the active spec's boxes are all checked, the agent sets the Active line to `none` instead, in its own PR as the switch rule below says, then stops: no spec governs, and no new work starts until the owner points this file at a spec.
- Interview record: Final `project.md` in the session workspace governs all four specs; on conflict, the active spec wins for its own scope.
- To switch tasks: when every acceptance box in the active spec is checked, the agent replaces the Active line with the first spec in the queue and removes it from the queue, in its own PR, without asking (owner decision 2026-12-22). The owner can reorder or add to the queue at any time. No other file governs until pointed here.

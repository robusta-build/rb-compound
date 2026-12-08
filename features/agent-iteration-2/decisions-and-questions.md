# Decisions and questions — agent-iteration-2

Log written by boss. Line format: §Decision register of `agents/boss.md` of the installed plugin.

## 2026-12-08 — boss atw agent-iteration-2, on epic/agent-iteration

- D1 — atw — agent-iteration-2.epic.md — decided: the run stays on `epic/agent-iteration`, named by the request, nothing pushed (no `deliver`); the stories run in the To do order lean-epic, lean-reading, boundaries-likec4, code one after the other. Why: the request's `on epic/agent-iteration`, and the epic's structuring decision (lean-reading waits for lean-epic, both edit `agents/boss.md`) while the stories carry no `dependsOn`. Cost-if-wrong: reversible-in-epic. Confidence: high.
- D2 — atw — agent-iteration-2.epic.md — decided: `harness check doc` fails on the three stories (`missing section Acceptance Criteria`, header written `## Critères d'acceptation` at 22c5f9a); storyman is relaunched once per story to rename the header to `## Acceptance Criteria`, identical in both series per `headers.md`, instead of a motive 7 stop. Why: a retry remains, the defect is the header string only, no AC text changes. Cost-if-wrong: reversible-in-epic. Confidence: high.

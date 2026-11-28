# Decisions and questions — frontmatter

Log written by boss. Each entry: decision, alternative set aside, confidence. In atw, a ruling also carries its cost if wrong, one of three levels: reversible in the story, reversible in the epic, touches the outside (the last one is a stop, never a ruling).

## 2026-11-28 — boss atw frontmatter, on epic/harness

- D1 — Branch: stayed on `epic/harness`, named by the request, instead of boss's default `epic/frontmatter`. Only `features/frontmatter/` and the files of this run are staged; `features/bulker/` and `features/harness*/` stay untracked and untouched. Cost if wrong: reversible in the epic. Confidence: high (explicit instruction).
- D2 — Stops in force for this run: the seven motives of `features/harness/harness.epic.md` (Décisions structurantes, 2026-11-28): 1 irreversible operation, 2 security-sensitive action, 3 side effect outside the worktree not delegated, 4 broken plan, 5 unplanned epic boundary that breaks, 6 unlifted dependency on another epic, 7 escalation budget exhausted. They replace the §Pipeline Overview stops asked to the human (Gap-STOPLIST-1, Resolution by Nicolas). `until` and the lock between batches are end-of-run conditions. Cost if wrong: reversible in the epic. Confidence: high.
- D3 — Escalation budget per story, red tests or BLOCKED (plan Action 6, budgets not fixed by the harness epic): round 1 the same implementer relaunched with the failing output; round 2 a fresh implementer with the task cut down and the failing output; round 3 the fixman loop simulated by a fresh codeman on the isolated bug (boss cannot launch fixman). Never the same launch twice without new context. Three rounds exhausted: stop, motive 7, `wip` commit. Set aside: Superpowers' five rounds (too long for a single-session run), Osmani's two rounds (stricter than boss's own two retries plus fixman). Cost if wrong: reversible in the epic. Confidence: medium.
- D4 — A bug outside the epic's declared perimeter: logged here as a fixman ticket to file (`rb-compound:fixman <bug>`, the user's command, boss does not launch fixman); the run goes on, stop motive 5 only if a story of the epic depends on its fix. Source: OQ-HARNESS-7. Cost if wrong: reversible in the epic. Confidence: high.
- D5 — Fetching Go modules (the YAML library) into the machine's module cache is the normal build of a Go program, reversible and not a publication: not motive 3. Cost if wrong: reversible in the epic. Confidence: medium.

## 2026-11-28 — boss atw frontmatter, on epic/frontmatter

- D6 — Branch: `epic/frontmatter`, created from `develop` (2792eea) as the request names it. D1 to D5 belong to the earlier run on `epic/harness`; this run applies the stops of boss §Pipeline Overview. Confidence: high.
- D7 — atw Gap-FRONTSCHEMA-3 — frontmatter-schema.brainstorm.md — retained: the Proposition (`**Date :**` gives `lastUpdate`, `Participants` and `Source` stay in the body, `feature` only when already written). Set aside: a key per brainstorm marker. Confidence: medium.
- D8 — atw OQ-FRONTSCHEMA-4 — frontmatter-schema.brainstorm.md — retained: the Proposition (date to `statusDate`, free text kept as a body note, reported by the migration). Set aside: dropping the free text. Confidence: medium.
- D9 — atw OQ-FRONTSCHEMA-5 — frontmatter-schema.brainstorm.md — retained: the Proposition (`LANDED` and `READY` kept as found, read as legacy). Set aside: rewriting them to `SUBMITTED` and `ACTIVE`. Confidence: high.

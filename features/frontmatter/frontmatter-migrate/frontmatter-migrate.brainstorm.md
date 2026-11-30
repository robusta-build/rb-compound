---
lastUpdate: '2026-11-28'
feature: frontmatter-migrate
infix: FRONTMIGRATE
---
# Brainstorm : frontmatter-migrate

**Participants :** bsman (autonomous)
**Source :** [frontmatter-migrate.story.md](frontmatter-migrate.story.md)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Decision (autonomous):** for review.

---

## Acceptance Criteria challenge

Verdict per AC of the story.

- AC-FRONTMIGRATE-1: testable on a fixture project, in business language. Sufficient except for one hole: a document that lacks a required key (an epic without `version`, a story without `Infix`) cannot get a "valid frontmatter for its type". See Gap-FRONTMIGRATE-3.
- AC-FRONTMIGRATE-2: two behaviors in one AC (idempotence, conflict). The conflict half contradicts the Rules and CLI blocks: "leaves the file intact" reads as other files being written, while exit 3 is defined as "nothing written (pre-check)". See Gap-FRONTMIGRATE-4.
- AC-FRONTMIGRATE-3: testable by a byte comparison of the body. One case is missing: a file with mixed endings (proposal below).
- AC-FRONTMIGRATE-4: `--dry-run` is stated for "`migrate` or `check`" but the CLI block gives `--dry-run` to `migrate` only. Proposal to storyman: reword as "`--dry-run` on `migrate`, `--json` on both". Missing: the exit code of a dry run that finds a conflict (3, like the real run).
- AC-FRONTMIGRATE-5: testable. "Unknown key" and "comma in link" are warnings in `frontmatter.md`; the AC lists only the unknown key. A repaired line of the tolerant read (comment, repeated key) has no verdict.
- AC-FRONTMIGRATE-6: a skill is text; testable as "SKILL.md names the three OS commands and the `check`, `migrate --dry-run`, `migrate`, `check` order". Acceptable, a read by a human.
- AC-FRONTMIGRATE-7: seven situations in one AC, one Given/When/Then. Not independently testable and one failure hides the others. Proposal to storyman: split into one AC per exit code (2, 3, 4, 1) and one AC for the status rules (reopened, no date, legacy).

Business edge cases proposed to storyman:

- Given a story whose status line is `ACTIVE (reopened: scope changed)`, When `migrate` runs, Then `status` is `ACTIVE`, no `statusDate`, `commit` or `branch` is written, and the reason survives as a `Status note:` line.
- Given a story `DONE (2026-11-20, commit abc on main)` with a commit too short for the grammar, When `migrate` runs, Then `status` is `DONE`, the rest becomes a `Status note:` line, and `check` reports no error on the migrated file.
- Given a file with mixed CRLF and LF lines, When `migrate` runs, Then the frontmatter takes the ending of the first line and the body is untouched.
- Given a file with a bold marker repeated in the header zone, When `migrate` runs, Then the first occurrence wins and the later line stays in the body, as `frontmatter.md` states.
- Given a bold `**Status :**` line placed after the first `## ` heading (a quoted example), When `migrate` runs, Then that line is body text and stays.
- Given a legacy story at `LANDED`, When `migrate` runs, Then `status: LANDED` is written verbatim and `check` accepts it.
- Given a file whose frontmatter was repaired by the tolerant read (comment line, repeated key) and which has no bold marker, When `migrate` runs, Then it writes nothing; When `check` runs, Then it reports each repaired line as a warning.
- Given a document in `__done/` of an archived epic, When `check` runs, Then it is checked like any other.
- Given a file locked by an IDE on Windows, When the write fails, Then the files already replaced are named, and a second `migrate` finishes the job (idempotence is the recovery).
- Given an empty `.story.md`, When `migrate` runs, Then the file is reported as a conflict-free "no header to migrate" and, with a missing required key, `check` reports `no-frontmatter`.

---

## 1. Product Role

Problem: the bold markers cost every reader a double-series grep. The story needs a one-shot transition tool that stays useful as a gate.

Decision (autonomous): the feature is two deterministic commands, `migrate` (writes) and `check` (reads), plus a skill that only launches the executable. It is not an editor of the frontmatter after migration (agents use Edit, OQ-FRONTMATTER-10), not a repair tool for invalid values, not a fixer of the body.

Rationale: a narrow tool, tested on fixtures, replaces an agent pass that costs more and drifts.

---

## 2. Target Audience

Problem: who runs it, on which machines.

Decision (autonomous): Nicolas, on the Windows work PC and on macOS, on projects other than rb-compound; indirectly `frontmatter-agents` and `frontmatter-dogfood`, which depend on the result. Constraint: no Node, no Python, no shell, no elevation.

Rationale: the story names one persona and one constraint set; nothing else is worth designing for.

---

## 3. Core Problem

Problem: migrating by hand or by agent is long, non-reproducible, and unverified; a half-migrated project has no gate.

Decision (autonomous): the core problem is trust. `migrate` must be safe to rerun and to preview, `check` must say whether a project is clean.

Rationale: the writing itself is easy; the value is the guarantee that nothing else than the header moved.

---

## 4. Unique Value Proposition

Options considered:
- Option A: an agent skill that rewrites headers — flexible, costly, non-deterministic.
- Option B: a deterministic Go command with pre-check, dry run and atomic writes — one source, same result on every OS.

Decision (autonomous): option B.

Rationale: the same Go executable already carries `bulker` and the hook; no new technology.

---

## 5. Functional Scope

In: `migrate` and `check` on a directory, the five kinds, `__done/` and `__future/`, French and English series, composite status, CRLF/LF/BOM preservation, `--dry-run`, `--json`, the skill, README and doc updates.

Out: `.bulk.md`, `.prd.md`; a single-file target (OQ-FRONTMIGRATE-2); repairing invalid values; normalising legacy statuses; rewriting body headers; removing the bold fallback in readers (a later epic); an undo command (git is the undo).

Decision (autonomous): scope as the story states it, plus the explicit exclusions above.

Rationale: every addition beyond this widens the writes to files the human has not asked to touch.

---

## 6. Core Features

### Feature: Project walk and kind detection

Capability: walks the target, picks documents by file suffix, skips the folders of OQ-FRONTMIGRATE-1, never touches `.bulk.md` and `.prd.md`.

Acceptance Criteria: AC-FRONTMIGRATE-1, AC-FRONTMIGRATE-7 (target outside the project: exit 2). Verdict: covered; archived folders are in AC-1 and AC-4.
- Proposed to storyman: Given a `.story.md` under `node_modules/`, When `migrate` runs, Then it is not touched.

Test Approach: Go tests on a fixture tree, including `__done/`, `__future/`, ignored folders.

---

### Feature: `migrate`

Capability: reads the header zone, maps bold markers to keys, decomposes a composite status, writes the frontmatter, removes the migrated lines, keeps endings and BOM.

Acceptance Criteria: AC-FRONTMIGRATE-1, 2, 3, 4, 7. Verdicts above; Gap-FRONTMIGRATE-3 and Gap-FRONTMIGRATE-4 weigh on it.
- Proposed to storyman: Given a project where one file conflicts and others are migratable, When `migrate` runs, Then the outcome is the one the human arbitrated in Gap-FRONTMIGRATE-4.

Test Approach: golden-file tests (input, expected output, byte compare), run under CRLF/LF/BOM variants, a second run asserting zero writes, a failure injection for exit 4.

---

### Feature: `check`

Capability: reports absent frontmatter, missing key, out-of-grammar value, status out of set, structured value (errors), unknown key and comma in link (warnings), one line each with file and line, exit 3 on at least one error.

Acceptance Criteria: AC-FRONTMIGRATE-5. Verdict: sufficient with the warning list completed.
- Proposed to storyman: Given a file that has both a frontmatter and a leftover bold marker, When `check` runs, Then it reports the marker as a warning (migrate would conflict or clean it).

Test Approach: golden stdout per fixture, `--json` compared to the text report, exit code assertions.

---

### Feature: Skill `rb-compound:frontmatter`

Capability: a `SKILL.md` giving the launch command per OS and the usage order.

Acceptance Criteria: AC-FRONTMIGRATE-6.

Test Approach: a content check on the file (three commands, four steps), and one manual run per OS by Nicolas. Only macOS is tested here; the Windows command is read, not run.

---

## 7. Critical Edge Cases

Problem: the dangerous cases are the ones that corrupt a document silently.

Decision (autonomous): the proposals listed in the AC challenge section stand as the edge-case list; the three that matter most are the all-or-nothing pre-check, the mixed endings, and the marker outside the header zone.

Rationale: each one changes bytes the human did not expect to see in the diff.

---

## 8. Non-Functional Constraints

- Safety: pre-check of the whole run before the first write; atomic write per file (neighbor temporary file, rename); no network.
- Windows: rename over an existing file and open handles behave differently; exit 4 names the failing file and those already replaced.
- Performance: a project is hundreds of small files; no constraint beyond "seconds".
- Output: `--json` is a single object on stdout, human text otherwise; errors go to stderr.
- Compliance: none.

Decision (autonomous): as listed.

Rationale: the story already fixes them; only the Windows rename is worth a test.

---

## 9. External Dependencies

- The YAML library behind `frontmatter-parser` (`go.yaml.in/yaml/v3`), delivered.
- Go toolchain and the build command of `frontmatter-go`; binaries in `go/bin/` are rebuilt and committed when sources change (Dep 2).
- `frontmatter.md` as the written contract of keys, presence and markers.

Decision (autonomous): no new dependency.

Rationale: standard library walk and file functions are enough.

---

## 10. Major Risks

- Product: a migration that moves a byte outside the header; mitigated by golden tests and the git diff.
- Product: Nicolas runs `migrate` on a dirty tree and cannot read the diff; see OQ-FRONTMIGRATE-6.
- Technical: Windows rename failures leave a half-migrated project; mitigated by idempotence.
- Technical: the schema contracts (`Schema`, `DocKind`) are declared in the schema story but absent from the Go package; they are written here, so the written contract and the code can diverge. Mitigation: `check` and `migrate` read the same `Schema`.
- Adoption: other projects hold header shapes the grammar has never seen; the `Status note:` line and the unknown-marker rule absorb them.

Decision (autonomous): accept, with the mitigations above.

Rationale: none of these justifies a heavier tool.

---

## 11. Boundaries

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: the packages of the Go module. Nothing points into an app.

  skill `rb-compound:frontmatter` [new]
      │ CLI
      ↓
  command `frontmatter` in package `cli` [modified]
      │ library
      ↓
  package `frontmatter` [modified]
```

The executable (`go/cmd/rb-compound`) registers the `frontmatter` command in `Dispatch`; `cli.Command` (`Name`, `Run`) exists. `frontmatter-bulker` and `frontmatter-hook` will later depend on package `frontmatter`, never the other way.

### library API of package `frontmatter` in module `go` — modified

Client code: command `frontmatter`, later `bulker` and the hook.

Existing: `Parse`, `Stringify`, `Document`, `Meta` (`Get`, `Set`, `Delete`), `Entry`, `Repair`, `Reason`, `LineError`, `Keys`.

```go
type DocKind, Presence, Finding, Schema   // new

interface Schema {
  Presence(kind, key, status)   // required, optional or unknown
  Validate(kind, key, value)    // reason when out of grammar
}
ReadMarker(line)                // bold marker line to a key, a value, or a note
Check(kind, file, text)         // findings with line and severity
```

### CLI API of package `frontmatter` in module `go` — modified

- `frontmatter migrate <target> [--dry-run] [--json]`
- `frontmatter check <target> [--json]`
- Exit codes 0, 1, 2, 3, 4 as in the story; stdout is the report, one object under `--json`.

### skill API `rb-compound:frontmatter` — new

`skills/frontmatter/SKILL.md`: the launch line per OS and the usage order. No code.

Decision (autonomous): the three blocks above are drawable cleanly; the names of the story's sketch are kept, designman fixes the rest.

Rationale: the verified code names (`Dispatch`, `Command`, `Parse`, `Stringify`) show no cycle and no dependency into the command.

---

## Next Steps

- Run `storyman update frontmatter-migrate with brainstorm`: split AC-FRONTMIGRATE-7, fix the `--dry-run` scope of AC-FRONTMIGRATE-4, add the proposed edge cases, fold the three signed entries.
- Arbitrate Gap-FRONTMIGRATE-3 and Gap-FRONTMIGRATE-4 before design.
- Run `designman` once the story is updated: fix names of `Schema`, `Finding`, `ReadMarker`, `Check`.

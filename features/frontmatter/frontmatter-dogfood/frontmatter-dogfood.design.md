---
lastUpdate: '2026-11-28'
feature: frontmatter-dogfood
infix: FRONTDOGFOOD
status: IMPLEMENTED
statusDate: '2026-11-28'
commit: '0993667'
sources: '[story](./frontmatter-dogfood.story.md), [brainstorm](./frontmatter-dogfood.brainstorm.md), [epic](../frontmatter.epic.md)'
---

# Design: the `features/` of rb-compound move to the frontmatter

Status note: validated by boss atw

## Goal

Five runs of the delivered `frontmatter migrate`, one per folder, write the frontmatter of the 121 committed documents of `features/__done`, `features/frontmatter`, `features/fixman`, `features/open-questions` and `features/storyman`. A snapshot before and after the runs proves that only those headers changed, that the other epic's files did not move, and that the readers see the same metadata. No program, schema or skill changes: an anomaly of the program is reported and goes to a fix. Why: [story](./frontmatter-dogfood.story.md).

## Boundaries

No API is created or modified. The run is client code of three CLI APIs delivered by `frontmatter-migrate`, `frontmatter-hook` and `frontmatter-bulker`, cited here with the exact calls it makes. The boundary it must hold is a write set, stated as rules at the end.

```
  Arrow = uses, from client code to the API. Zoom: the packages of module `go`.
  Nothing changes in the boxes.

  the run (main agent, shell, worktree root)
      │ CLI                │ CLI (read only)        │ CLI (read only)
      ↓                    ↓                        ↓
  package `frontmatter`  package `bulker`        package `hook`
  [unchanged]            [unchanged]             [unchanged]
      │ writes
      ↓
  features/{storyman,open-questions,fixman,frontmatter,__done}
```

### CLI API of package `frontmatter` — unchanged

Client code: the run, from the worktree root, `<folder>` one of `storyman`, `open-questions`, `fixman`, `frontmatter`, `__done`.

```
go/bin/rb-compound frontmatter migrate features/<folder> --dry-run --json
go/bin/rb-compound frontmatter migrate features/<folder> --json
go/bin/rb-compound frontmatter check features/<folder> --json

migrate stdout: {"version":1,"dryRun":bool,"written":[path],"conflicts":[],"repeated":[],
                 "repaired":[],"unreadable":[],"failed":null}
check stdout:   {"version":1,"findings":[{"file","line","severity","reason","key"}]}
paths: relative to the Claude project root, here `~` (`.herdr/worktrees/rb-compound/develop/features/…`)
exit: 0 done; 1 usage; 2 outside the Claude project; 3 migrate: conflict or unreadable,
      check: at least one error finding; 4 write failure (a second migrate finishes the job)
```

The unchanged count is printed by the prose report only (`N would write, N conflict, N unchanged`), not by `--json`.

### CLI API of package `bulker` — unchanged

Client code: the run, before and after, on every folder `bulker` accepts among the targets: `features/frontmatter`, `features/fixman`, `features/open-questions`, `features/storyman` and each child of `features/__done` (9 today).

```
go/bin/rb-compound bulker <folder> --dry-run --json
stdout: {"version":2,"phase","target","exitCode","bulk":{"path","action"},"applied","pending",
         "skipped","refused","unparsable","warnings","followUps"}
```

`--dry-run` writes nothing. `bulker` skips `__done/` below its target: the nested archives are covered by the metadata table of R-FRONTDOGFOOD-45.

### CLI API of package `hook` — unchanged

```
go/bin/rb-compound hook </dev/null
stdout: {"systemMessage"?, "hookSpecificOutput":{"hookEventName","additionalContext"}}
```

The hook reads `skills/compound-routine/SKILL.md` and no document of `features/`; `systemMessage` is a random draw (one in 40). Only `additionalContext` is compared.

### Write set of the run

- Written: the union of the five `written` lists of the real runs, nothing else.
- Never written: `features/bulker/`, `features/harness/`, `features/harness-mechanics/`, `features/harness-delivery/`, `features/harness-tuning/`, any `.bulk.md` or `.prd.md`, any file outside the five folders.
- Never a `migrate features`: `migrate` has no exclusion option, and `features` holds the other epic.
- No hand edit of a migrated document, whatever `check` reports.
- No commit, no `git add features/`: staging by path, on Nicolas's request only.

## Technical Constraints

- Binary: `go/bin/rb-compound` of this worktree (macOS entry script, delivered by `frontmatter-migrate`, commit 27767bf). The installed plugin at `~/code/robusta/rb-compound` has no `go/bin/`: the skill `rb-compound:frontmatter` launched through `${CLAUDE_PLUGIN_ROOT}` would not find the binary there.
- Claude project root: no `CLAUDE.md` nor `.claude` between the worktree and `~`, so the root is `~`. Paths of the reports carry the prefix `.herdr/worktrees/rb-compound/develop/`; it is stripped before any `git` command.
- The other epic works in this worktree: its folders held 31 files (26 documents) on 2026-11-28. The snapshot takes every file present at run time, and the snapshots before and after bracket the five runs with nothing in between, the `## Progress` block of this design included.
- `migrate` does not read git: the clean state of R-FRONTDOGFOOD-03 is checked by the run, with `git status --porcelain -- <paths>`.

## Requirements

Preflight:

- R-FRONTDOGFOOD-01: Every command runs from the worktree root with `go/bin/rb-compound`.
- R-FRONTDOGFOOD-02: Before the first run, the snapshot "before" is taken: SHA-256 of every file under `features/bulker/`, `features/harness*/` and `features/frontmatter/frontmatter-dogfood/`, `git status --short` on these paths, the `bulker --dry-run --json` report of each folder listed in §Boundaries, the `additionalContext` of the hook, and the metadata table of R-FRONTDOGFOOD-45.
- R-FRONTDOGFOOD-03: Each real run is preceded by its `--dry-run`; the run proceeds only when the dry-run exits 0, `conflicts` and `unreadable` are empty, `written` has the expected count (storyman 1, open-questions 1, fixman 2, frontmatter 22, `__done` 95), and every file of `written` is clean in git. A dirty file of the target folder that is not on `written` does not stop the run: the `## Progress` block of this design, written during the implementation, sits in `features/frontmatter` and `migrate` leaves it unchanged. Otherwise the run stops and the report names the cause.

Runs:

- R-FRONTDOGFOOD-21: The five runs go in the order `storyman`, `open-questions`, `fixman`, `frontmatter`, `__done`: the smallest first, so the diff of one file is read before 95 are written.
- R-FRONTDOGFOOD-22: Each real run exits 0 and its `written` list equals the one of its dry-run; the five `written` add up to 121.
- R-FRONTDOGFOOD-23: An exit 3, a non-empty `conflicts`, `repeated` or `unreadable`, or a `written` that differs from the dry-run stops the sequence; an exit 4 allows one second `migrate` of the same folder, then stops. Each stop is reported as an anomaly of the program, never fixed by hand.

Verification:

- R-FRONTDOGFOOD-41: For each written file, `git diff -U0` touches only the lines before the first `## ` heading: the added block at line 1, the removed bold marker lines, and a `Status note:` line where a status line carried a rest.
- R-FRONTDOGFOOD-42: A second `migrate --dry-run --json` then a real `migrate --json` on each of the five folders gives an empty `written` and exit 0.
- R-FRONTDOGFOOD-43: The snapshot "after" of the files of R-FRONTDOGFOOD-02 equals the snapshot "before", SHA-256 and `git status --short` alike.
- R-FRONTDOGFOOD-44: `check --json` on the five folders returns exactly 6 errors `missing-key` (`infix` and `status` of `features/storyman/storyman.story.md`, `lastUpdate` of the brainstorms `bootstrap-skill`, `session-hook`, `relevant-oq`, `version` of `features/__done/design-pipeline-epic/design-pipeline.epic.md`) and 7 warnings `unknown-key` (`epic` of the five documents carrying `**Epic :**`, `sources` of the brainstorms `boss-agent` and `role-skills-build`, which carry `**Sources :**`), and exits 3 because of the errors. None is fixed by hand.
- R-FRONTDOGFOOD-45: The readers see the same values before and after: the `bulker --dry-run --json` reports and the hook `additionalContext` are identical byte for byte (`systemMessage` excluded), and a table of the status word, infix and epic of each of the 121 documents, read by the rule of `skills/compound-routine/SKILL.md` §Frontmatter (key first, bold marker as fallback), is identical. The table is built by a one-off read in the session scratchpad, never committed. `nxt` is not compared: it reads the modified files and last commits, which the migration changes. It runs once after the five runs and its output goes to Nicolas.

Report:

- R-FRONTDOGFOOD-61: The report to Nicolas gives the per-folder written and unchanged counts and their sum, the `check` findings, the files that received a `Status note:` line, the result of each comparison, the output of the `nxt` run after the migration, and each anomaly with the `rb-compound:fixman` or `rb-compound:storyman` call that would take it.

## Acceptance Criteria

- AC-FRONTDOGFOOD-1 : Given les 121 documents commités des cinq dossiers, When la migration tourne, Then chacun porte le frontmatter de son type, ses lignes grasses de métadonnée sont retirées, et son diff git se limite à l'en-tête (lignes `Status note:` comprises)
- AC-FRONTDOGFOOD-2 : Given les fichiers non commités de l'autre épique (31 à ce jour, l'instantané prend tous ceux présents au moment du run) et les fichiers non commités de `features/frontmatter/frontmatter-dogfood/`, When la migration est finie, Then leurs sommes de contrôle sont celles d'avant et `git status --short` les liste comme avant
- AC-FRONTDOGFOOD-3 : Given le projet migré, When `check` tourne sur les cinq dossiers, Then il rapporte 6 erreurs, les clés que les documents n'ont jamais eues (`infix` et `status` de `features/storyman/storyman.story.md`, `lastUpdate` des brainstorms `bootstrap-skill`, `session-hook`, `relevant-oq`, `version` de `features/__done/design-pipeline-epic/design-pipeline.epic.md`), et 7 avertissements `unknown-key` (`epic` des cinq documents, `sources` des brainstorms `boss-agent` et `role-skills-build`), toutes rapportées à Nicolas sans correction à la main
- AC-FRONTDOGFOOD-4 : Given les cinq runs finis, When on additionne leurs `written`, Then la somme vaut 121 ; And When `migrate` est relancé sur les cinq dossiers, Then il n'écrit aucun fichier et sort en 0
- AC-FRONTDOGFOOD-5 : Given un document migré, When nxt, le hook `SessionStart` et bulker le lisent, Then les rapports `bulker --dry-run --json` et l'`additionalContext` du hook sont identiques octet pour octet avant et après la migration, et un tableau du mot de statut, de l'infix et de l'epic des 121 documents, relevé avant et après, est identique ; And When `nxt` tourne une fois après la migration, Then Nicolas relit sa sortie
- AC-FRONTDOGFOOD-6 : Given les cas limites, When ils sont rejoués, Then une story `LANDED` ou `READY` est écrite telle quelle et `nxt` la range comme avant ; les archives de `__done/` sont migrées ; un document déjà au frontmatter reste inchangé ; un état git non propre dans un dossier cible arrête Nicolas avant le run

Edge cases to test:

- A `LANDED` story (5, among them `features/fixman/fix-entry-shape/fix-entry-shape.story.md`) gets `status: LANDED` with its `statusDate` and `commit`. No `READY` story exists in the repository: that case stays with the program's tests.
- A status line with a rest beyond the composite grammar (`— validated by the human…`, two commits in two repositories) leaves a `Status note:` line holding that rest whole.
- The story, brainstorm and design of this feature already carry a frontmatter: the `frontmatter` run reports them unchanged.
- A story or brainstorm with `**Epic :**` keeps an `epic` key, which `check` reports as an `unknown-key` warning.
- A document missing a required marker (`features/storyman/storyman.story.md`, no infix nor status line) gets no invented key; `check` reports it.
- A file of a dry-run `written` list modified in git stops the run before any write; a dirty file of the folder that `migrate` leaves unchanged does not.

## Dependencies

- Depends on: `frontmatter-migrate` (commit 27767bf), `frontmatter-agents` (commit de472b3), `frontmatter-hook` (commit d98f339), `frontmatter-bulker` (commit 2dcec6d).
- Blocks: the epic that removes the bold marker fallback.

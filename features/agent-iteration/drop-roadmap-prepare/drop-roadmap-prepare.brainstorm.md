---
lastUpdate: '2026-11-29'
feature: drop-roadmap-prepare
infix: DROPROADMAP
---
# Brainstorm : Supprimer boss prepare, boss roadmap et les fichiers de configuration, exiger un arbre propre

Participants: bsman (autonomous)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Décision (autonome):** for review.

Source: `features/agent-iteration/drop-roadmap-prepare/drop-roadmap-prepare.story.md`, epic `features/agent-iteration/agent-iteration.epic.md` (batch B2), report `features/agent-iteration/audit-boss/audit-boss.report.md`. Facts read in the tree: the gate (`go/internal/harness/boundaries.go`) maps every touched file to a module through `ownerOf` on `roadmap.yaml`, and ignores a file owned by no module; `moduleZoom()` (`boundaries_epic.go`) exempts blocks of kind `module` and `app` from `Path :`; the epic template says "`Path :` unless its kind is module or app"; `harness check tree` compares two commits (`checkTree`); the state file, `.harness-verdict.json` and `.harness-reports/` are excluded through `info/exclude`; the frontmatter schema already reports an `unknown-key`; the only epic of the repository with `Path :` lines is `agent-iteration`.

---

## Acceptance Criteria challenge

- AC-DROPROADMAP-1: testable (a test repository with no `roadmap.yaml`, no other file read). Verdict: insufficient. It does not say what the gate does with a touched file that sits under no `Path :` (README, `features/`): until now such a file was ignored because it had no module owner. See Gap-DROPROADMAP-1. It also names no producer: epicman, the epic template and the boundaries skill still say "`Path :` unless its kind is module or app", so every new epic would fail `NoPath`.
- AC-DROPROADMAP-2: testable (the reason `NoPath` exists, the subject is the block title). Verdict: sufficient. It now also hits module and app blocks, which were exempt: intended.
- AC-DROPROADMAP-3: a grep, but "documents d'historique" has no list and "rien ne renvoie à un remplaçant" is not greppable. The story itself, the epic, the audit report and this brainstorm carry the five names. Verdict: insufficient, the scanned paths must be listed.
- AC-DROPROADMAP-4: the word `module` stays in the vocabulary (module, app, package), so a grep on `module` fails by construction. Verdict: insufficient, the AC must target the frontmatter key `module:`, `moduleOmitted`, and the sentences that derive a module from `roadmap.yaml` (the vocabulary entry of the boundaries skill is rewritten without it).
- AC-DROPROADMAP-5: testable with `git status`. Verdict: sufficient with one precision: "rien n'est écrit" includes the state file, so the check runs before `harness write`, and before the branch switch of Phase 1.
- AC-DROPROADMAP-6: testable. Verdict: sufficient. Files excluded through `info/exclude` (state file, verdict) are untracked and pass the same way, which lets a stopped run resume.
- AC-DROPROADMAP-7: seven assertions under a Given that is not a situation. Verdict: testable clause by clause, but one failure hides the six others. Split it.

Business edge cases proposed to storyman:

- Proposed to storyman: Given a touched file under no `Path :` (a document of `features/`, the root README), When the gate runs, Then the verdict follows Gap-DROPROADMAP-1 and the AC states it.
- Proposed to storyman: Given a run that stopped in the middle of a step and left a modified tracked file, When the same request is relaunched, Then the Boss refuses and lists the paths; the user commits or discards, nothing is resumed on a dirty tree.
- Proposed to storyman: Given the user filled the `Resolution:` of an entry in a tracked document, or edited a tracked bulk, When the Boss starts, Then it refuses and lists those paths: answers are committed before a run.
- Proposed to storyman: Given a block of kind module whose `Path :` is nested in the `Path :` of another block with another mode, When a file of the inner folder is touched, Then the longest path decides.
- Proposed to storyman: Given an epic written before this story, with a module or app block and no `Path :`, When the gate runs, Then it fails on that block, named, with the reason `NoPath`.
- Proposed to storyman: Given a document of another project that still carries `module:` in its frontmatter, When `frontmatter check` runs, Then the key is reported as an unknown key, like any other, and no document is rewritten.
- Proposed to storyman: Given a new folder with its own build manifest added by the batch, When the gate runs, Then it reports nothing about it (`NewModule` is gone); only a `Path :` line declares a folder.
- Proposed to storyman: Given a directory that is not a git repository, When `harness check clean` runs, Then it is an invalid call (exit 5), nothing written.
- Proposed to storyman: Given the story drops `boss prepare`, When the epicman and storyman prose mention the human step "answer, then relaunch", Then it names the commit of the answers and no replacement command.
- Proposed to storyman: add `skills/epicman-method/assets/epic.template.md` (the sentence on `Path :` for module and app), `skills/epicman-method/SKILL.md` and `skills/boundaries/SKILL.md` to the Documentation updates for the `Path :` rule, and `agents/boss.md` (its description names both commands). Run `rb-compound:storyman update drop-roadmap-prepare avec brainstorm`.

---

## 1. Product Role

**Problème:** The plugin carries two commands and three file names for a feature nobody uses, and a gate that cannot pass.

**Décision (autonome):** a deletion and a hardening, no new feature. The new check replaces by a rule what `boss prepare` did by hand (commit the arbitrated documents before the run). It is not a replacement command: nothing in the prose points to one.

**Rationale:** The epic fixes this scope; less text to move in the next batch.

---

## 2. Target Audience

**Décision (autonome):** Nicolas, then the Boss and its agents as clients of the gate and of the new check. Other projects using the plugin only meet the change through the gate and the refusal.

**Rationale:** The story names Nicolas; no other persona acts on these commands.

---

## 3. Core Problem

**Problème:** `harness check boundaries` fails on `roadmap.yaml missing` on every repository, and the correction loop reads that exit as stop motive 5. The Boss tolerates a dirty tree because `boss prepare` used to commit before the run.

**Décision (autonome):** Fix both in Go: the gate reads only `Path :` lines, a new check refuses a dirty tracked tree.

**Rationale:** A determinist check is cheaper and surer than prose the Boss may skip.

---

## 4. Unique Value Proposition

**Décision (autonome):** After this story the gate is passable on any repository, and the Boss cannot start on an unversioned state it would otherwise stage by accident.

**Rationale:** Both are measurable by an exit code.

---

## 5. Functional Scope

In: gate on `Path :` only; `harness check clean`; deletion of `boss prepare`, `boss roadmap`, their references, the names `roadmap.yaml`, `compound.yaml`, `rooftop.yaml`, the key `module`; the call of the new check before Phase 1.

Out: renaming the executable (`rbc-prefix`), moving the methods into agents, reducing the Boss, any new reason in the gate, any option on the new check.

**Décision (autonome):** As the story states.

**Rationale:** Each out item belongs to another batch of the epic.

---

## 6. Core Features

### Feature: Gate on `Path :` only

**Capability:** `harness check boundaries` decides from the diff and the `Path :` lines of the epic, nothing else.

**Acceptance Criteria:** AC-DROPROADMAP-1, AC-DROPROADMAP-2 (from the story), plus the edge cases above on nested paths, `NoPath` on legacy epics, files under no path.
- Proposed to storyman: Given two blocks, `go` read-only and `go/internal/harness` modifiable, When a file of `go/internal/harness` is touched, Then the gate passes.

**Test Approach:** Go tests first (tddman): one temporary repository per case, no `roadmap.yaml` anywhere; the tests of the removed reasons are deleted, those of `NoPath`, `ReadOnlyTouched`, conflicting modes and invalid path are kept and rewritten on `Path :`.

---

### Feature: Clean tree check

**Capability:** `harness check clean` lists the tracked files modified or staged, one per line; untracked and excluded files are ignored; it writes nothing.

**Acceptance Criteria:** AC-DROPROADMAP-5, AC-DROPROADMAP-6, AC-DROPROADMAP-7 (name distinct from `check tree`).
- Proposed to storyman: Given a file staged and modified again, When the check runs, Then the path is listed once.
- Proposed to storyman: Given a conflicted merge in progress, When the check runs, Then the unmerged paths are listed.

**Test Approach:** Go tests first: a temporary repository for each of clean, modified, staged, deleted, untracked only, excluded file, not a repository.

---

### Feature: Boss refuses before Phase 1

**Capability:** the Boss calls the check first thing, before `harness write` and before any branch switch; a non-zero exit stops the run with a refusal listing the paths.

**Acceptance Criteria:** AC-DROPROADMAP-5, AC-DROPROADMAP-7.

**Test Approach:** a prose check by grep (the sentence "A dirty working tree is fine" gone, the call present before Phase 1); the behaviour is covered by the Go tests of the check. A replay of an atw run on a modified tree is not needed for this story.

---

### Feature: Deletion of prepare, roadmap and the names

**Capability:** `prepare.md`, `roadmap.md` and every reference are removed, with `module` from the frontmatter schema, epicman, the epic template, the glossary, `headers.md` and the boundaries skill.

**Acceptance Criteria:** AC-DROPROADMAP-3, AC-DROPROADMAP-4, AC-DROPROADMAP-7 (all insufficient as written, see above).

**Test Approach:** a grep over the listed living paths; Go tests of the frontmatter schema updated (no `module` in the key list and the epic optional keys, `dependsOn` kept).

---

## 7. Critical Edge Cases

Listed above under the Acceptance Criteria challenge, with their Given/When/Then. The three that change the user's habits: a stopped run leaves a dirty tree and cannot resume as is; answers typed in a tracked document are committed before the Boss; an epic with no `Path :` on a module block now fails.

**Décision (autonome):** The refusal has no exception (no flag to ignore the tree, no allowed paths).

**Rationale:** The lightest rule; the epic decided that a dirty tree is a refusal.

---

## 8. Non-Functional Constraints

- Speed: the check is one git status, it runs once per Boss launch.
- No write, no network, no stash.
- The repository is public: no home path or other project name in the new tests and fixtures.

**Décision (autonome):** Read git through the same `runGit` helper as the gate.

**Rationale:** One way to call git in the package.

---

## 9. External Dependencies

Git only, already required. No YAML reader remains in the harness for the roadmap.

**Décision (autonome):** None added.

**Rationale:** The story removes a dependency, it adds none.

---

## 10. Major Risks

- A repository with a long-lived modified tracked file (a local config) cannot start the Boss. Accepted: `info/exclude` or a commit solves it. Alternative considered: an ignore list; rejected as more rules.
- Dropping the undeclared-file check loses a protection (see Gap-DROPROADMAP-1).
- Prose left behind that still names `boss prepare`: the grep of AC-DROPROADMAP-3 catches it once its scope is listed.

**Décision (autonome):** Accept the first risk.

**Rationale:** The refusal is the epic's decision.

---

## 11. Boundaries

Names checked in the code: `harnessCommand.check`, `checkBoundaries`, `checkTree`, `CheckBoundaries`, `ReadEpicBoundaries`, `EpicBoundary`, `BoundaryFailure`, `BoundaryReason`, `keys` and the optional keys of the epic in `go/internal/frontmatter`.

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: the packages of the plugin. No loop.

  package `agents` / skill `boss`  ──CLI──→  package `go`  [modified]
  package `agents` / skill `epicman`  ──read──→  package `skills`  [modified]
```

### CLI API of package `go` — modified

Mode : modifiable-by-this-epic
Path : go

Client code: the Boss, before Phase 1; the correction loop for the gate.

```
rb-compound harness check boundaries --epic <path> --base <ref>
  // reads the epic and git; no configuration file; exit 0 | 1 one line per fact | 5 invalid call
  // reasons kept: no boundary, no mode, unknown mode, conflicting modes, no path, invalid path, read-only touched
  // reasons removed: roadmap missing, roadmap unreadable, unknown module, new module, undeclared touched (see Gap-DROPROADMAP-1)

rb-compound harness check clean            // new
  // stdout: one tracked path per line, modified or staged; exit 0 clean | 1 dirty | 5 invalid call; writes nothing
```

### library API of package `frontmatter` in app `go` — modified

Mode : modifiable-by-this-epic
Path : go/internal/frontmatter

```ts
type Key = string
// the key list and the optional keys of an epic lose `module`; `dependsOn` stays
```

Direction: the Boss and the correction loop depend on the CLI of `go`; `go` depends on git and on no plugin file other than the epic and the documents it reads; no arrow points into an app, no loop.

**Décision (autonome):** The check lives in package `internal/harness` next to the other `check` commands, and `cmd/rb-compound` only dispatches it.

**Rationale:** The same split as `check tree` and `check permissions`; no new package.

---

## Open Questions & Gaps

---

## Next Steps

- `rb-compound:storyman update drop-roadmap-prepare avec brainstorm`: fold the verdicts and the edge cases above, split AC-DROPROADMAP-7, list the scanned paths of AC-DROPROADMAP-3, retarget AC-DROPROADMAP-4 on the key, add the missing documents to the Documentation updates.
- Arbitrate Gap-DROPROADMAP-1 before the design: it fixes the reasons of the gate.
- Then `rb-compound:designman`, tests first for the Go part (tddman), codeman for the prose.

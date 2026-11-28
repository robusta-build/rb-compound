---
lastUpdate: '2026-10-31'
infix: CHOREIGNORE
---
# Brainstorm : chore-ignore

**Participants :** bsman (autonomous)
**Source :** [chore-ignore.story.md](chore-ignore.story.md)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Décision (autonome):** for review.

The same implementation pass also applies FIX-LONGWORKTREE-1 ([worktree.fix.md](../../worktree.fix.md)): the same skip lists gain `__future/` where it is missing (bulker, boss, `roadmap sync`, `nxt`). The story stays scoped to `__chore`; the fix is tracked in the fix doc.

## Acceptance Criteria challenge

Verdict per story AC:

- AC-CHOREIGNORE-1 (`nxt`, `start`): testable, business language. `start` has no skip list of its own (`commands/start.md` only runs `nxt`), so AC-1 rests entirely on the §nxt behavior paragraph of the global `CLAUDE.md`. No agent edits that file: AC-1 turns green only once Nicolas applies the hand-off (see Next Steps).
- AC-CHOREIGNORE-2 (bulker): testable, but it does not discriminate. bulker only collects `*.epic.md`, `*.story.md`, `*.brainstorm.md`, `*.design.md` and `*.prd.md`; a `__chore/` holding only `setup.sh` already yields an identical bulk today. The AC needs a `__chore/` that holds a Compound-named document to prove the skip.
- AC-CHOREIGNORE-3 (doneman): testable and discriminating: the doneman scan walks directories, so `__chore/` can show up today as a refused candidate.
- AC-CHOREIGNORE-5 (edge cases): sufficient in content, but it bundles three scenarios under « Given les cas limites ». Split into three Given/When/Then, one per case, so each can fail on its own.
- AC numbering skips 4: accepted, numbers are never reused.

Missing business edge cases, proposed to storyman:

- Given an epic whose `__chore/` holds a file named like a Compound document (`notes.story.md`), When I run `bulkman <epic>`, Then that file yields no bulk entry. (Replaces the non-discriminating form of AC-2.)
- Given `features/__chore/` present and a `ROADMAP.md`, When I run `roadmap sync`, Then no item is proposed or updated for `__chore` and no `story:` path points into it.
- Given a nested `features/<epic>/__chore/`, When I run `doneman` without argument, Then `__chore` is neither archived with the epic's stories nor reported as refused. (First case of AC-5, made explicit for doneman.)

No Business Rule: the story changes tooling conventions, not the company's business policy.

---

## 1. Product Role

**Décision (autonome):** a consistency chore on the skip lists of the Compound tools that walk `features/`. It is not a new convention (the worktree story owns `features/__chore/`) and not a generic "ignore" mechanism.

**Rationale:** the convention exists; only its readers are behind.

---

## 2. Target Audience

**Décision (autonome):** Nicolas, as the single Compound user, through `nxt`, `start`, `bulkman` and `doneman`; indirectly every project that adopts `wk` and its init script.

**Rationale:** the noise appears only in projects carrying `features/__chore/`, i.e. those using `wk`.

---

## 3. Core Problem

**Problème:** each tool carries its own list of skipped folders; none knows `__chore`. A folder holding no Compound document gets read as a feature: doneman can report it, `nxt` or `roadmap sync` can list it.

**Décision (autonome):** fix the lists, nothing else.

**Rationale:** the defect is a missing entry, not a missing mechanism.

---

## 4. Unique Value Proposition

**Décision (autonome):** `wk` can be adopted in any project without polluting `nxt`, bulks or archival.

**Rationale:** without this story, the worktree convention leaks into every other tool.

---

## 5. Functional Scope

**Options considérées:**
- Option A: add `__chore` (and, through the fix, `__future`) to each existing list — explicit, matches the code, no convention change.
- Option B: one rule, "any folder starting with `__` is skipped" — fewer edits later, but it changes the meaning of a `features/` layout other programs read and has to cover the legacy `_done/` apart.

**Décision (autonome):** Option A, as the story already states.

In scope:

- bulker `SKIP_DIRS` and its test.
- doneman scan, epicman done, docman project scope, boss name resolution, `roadmap sync`: one sentence each.
- `nxt`: hand-off to Nicolas (global `CLAUDE.md`).
- Documentation: UL entry next to « done is a location », bulker README list of skipped folders.
- Same pass, tracked in the fix doc: `__future/` where missing.

Out of scope:

- vocal-sessions worker in `~/code/ubuntu-system` (keeps only `*.epic.md`).
- archiman (looks for design files only; `__chore/` has none).
- Any signature change.

For epicman done, docman and boss, the change is defensive: they key on story files, and `__chore/` holds none, so no behaviour changes today. They are aligned anyway so one rule holds across tools.

**Rationale:** the lightest change that keeps every tool on the same list.

---

## 6. Core Features

### Feature: bulker skips `__chore/`

**Capability:** `scanSources` never walks a `__chore/` directory, at any depth.

**Acceptance Criteria:** AC-CHOREIGNORE-2, AC-CHOREIGNORE-5 (from the story)
- Proposed to storyman: Given an epic whose `__chore/` holds `notes.story.md`, When I run `bulkman <epic>`, Then that file yields no bulk entry.

**Test Approach:** unit test on `scanSources` with the fake filesystem of `scan.spec.ts`: a root and a nested `__chore/` each holding a Compound-named file, plus a `chore-ignore/` folder that must stay visible. The `__future/` case of the fix goes in the same test.

---

### Feature: agent and skill scans skip `__chore/`

**Capability:** doneman, epicman done, docman, boss and `roadmap sync` state `__chore/` among their skipped folders.

**Acceptance Criteria:** AC-CHOREIGNORE-3, AC-CHOREIGNORE-5 (from the story)
- Proposed to storyman: Given `features/__chore/` present and a `ROADMAP.md`, When I run `roadmap sync`, Then no item is proposed or updated for `__chore`.
- Proposed to storyman: Given a nested `features/<epic>/__chore/`, When I run `doneman` without argument, Then `__chore` is neither archived nor reported as refused.

**Test Approach:** grep check that each prompt names `__chore/` in its skip list, then a manual replay of `doneman` (dry scan) and `roadmap sync` on this repo after creating a throwaway `features/__chore/setup.sh`.

---

### Feature: `nxt` skips `__chore/`

**Capability:** `nxt` and `start` never cite `__chore`.

**Acceptance Criteria:** AC-CHOREIGNORE-1 (from the story)

**Test Approach:** manual run of `nxt` on a repo with `features/__chore/setup.sh`, after Nicolas applies the hand-off.

---

## 7. Critical Edge Cases

Covered by the proposals above: a Compound-named file inside `__chore/`, `roadmap sync`, a nested `__chore/` under an epic. AC-5 already covers the repo without `__chore/` and a feature named `chore-*`.

**Décision (autonome):** no edge case for an archived epic (`features/__done/<epic>/__chore/`): `__done/` is skipped first.

**Rationale:** the outer skip already holds.

---

## 8. Non-Functional Constraints

**Décision (autonome):** bulker output stays deterministic (sorted scan); no performance or security impact.

**Rationale:** removing a branch from a walk cannot reorder what remains.

---

## 9. External Dependencies

**Décision (autonome):** none outside `<claude-config>`. Internal dependency: the `features/__chore/` convention from the worktree story (lifted, commit abb1b12). The `nxt` part depends on Nicolas editing the global `CLAUDE.md`.

**Rationale:** decided upstream (epic decision 2026-10-31, OQ-CHOREIGNORE-1).

---

## 10. Major Risks

- Drift: a future tool gets its own skip list and forgets `__chore` again. Accepted: Option A keeps lists per tool; the UL entry is the single place that names the skipped folders.
- AC-1 stays red until the hand-off is applied: the story cannot be verified end to end by an agent. Accepted: the operator already set the hand-off.

**Décision (autonome):** no mitigation beyond the UL entry.

**Rationale:** a shared skip-list module across prompts and TypeScript would cost more than the drift it prevents.

---

## 11. Boundaries

```
  Arrow = depends on, from client code to the API it uses.
  Nothing points into an app, no loop.

  module `bulker` [modified]     agents doneman, epicman,
      │                          docman, boss [modified]
      │ layout                       │ layout
      ↓                              ↓
  convention `features/__chore/`  ←─layout── skill `roadmap`
  [unchanged, from worktree]                 [modified]
      ↑
      │ layout
  `nxt` in global CLAUDE.md [modified, hand-off]
```

### library API of module `bulker` — modified

Behaviour only: `__chore` (and `__future` from the fix) join `SKIP_DIRS`. No signature change.

```ts
interface ScanFs {
  readDirEntries(path)   // unchanged
}
scanSources(dir, fs, path)   // skips __done, _done, __chore, __future
```

### CLI API of agents `doneman`, `epicman done`, `docman`, `boss` and skill `roadmap sync` — modified

Invocations unchanged; each prompt's skip list gains `__chore/` (and `__future/` where missing). Exit and report formats unchanged.

---

## Next Steps

- `storyman update chore-ignore avec brainstorm`: split AC-5 into three scenarios, make AC-2 discriminating (Compound-named file inside `__chore/`), add the `roadmap sync` scenario, drop `commands/start.md` from the tools to edit (it only runs `nxt`), record the `nxt` hand-off.
- Hand-off to Nicolas, global `CLAUDE.md` §nxt behavior: « always excluding `__done/` » becomes « always excluding `__done/`, `__future/` and `__chore/` ».
- `designman` (optional for a chore this size) or straight to `codeman`, applying FIX-LONGWORKTREE-1 in the same pass and stamping `Fixed:` in the fix doc.
- Documentation at land: UL entry beside « done is a location », bulker README skipped-folders line.

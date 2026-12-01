---
lastUpdate: '2026-12-01'
feature: submit-with-fix
infix: SUBMITFIX
status: IMPLEMENTED
statusDate: '2026-12-01'
commit: 'b0a987d'
sources: '[story](submit-with-fix.story.md), [brainstorm](submit-with-fix.brainstorm.md), [epic](../agent-iteration.epic.md)'
---

# Design: submit a blocked story with an open fix instead of stopping the run

Status note: validated by boss atw

## Goal

In atw, the nicolas rung of a story bug no longer stops the run when the story has an implementation commit and checkbot is green: boss commits, submits the story with the fix key, and moves on. The key is written in the story's Decisions, the epic's Done bullet and the run report; `rbc:storyman done`, `rbc:epicman done` and `rbc:donebot` refuse the story while that entry's `- Fixed:` is empty, and the merge gate gains a `fix: open` line that holds the auto-merge. Why: [story](submit-with-fix.story.md).

## Boundaries

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: the packages of the plugin. No loop.

  package `agents` [modified: boss, storyman, epicman, donebot, fixman]
      │ read
      ├──────────────→ package `references` [modified: boss/delivery.md]
      │ read
      ├──────────────→ package `skills` [modified: fix-loop.md, ubiquitous-language.md, SKILL.md]
      │ CLI
      └──────────────→ package `rbc` in module `go` [modified]
                            │ library
                            └──────→ package `harness` in module `go` [modified]
```

### library API of package `agents` — modified

An agent's API is its prompt and its final message. Types and roles below are reading rules in prose, not code.

```ts
type FixKey = string // `FIX-<INFIX>-<n>`, head of an entry of the owner's fix document
type StoryOutcome = "submitted" | "submitted-with-fix" | "stopped"
type OpenFix = { key: FixKey; fixPath: string; story: string } // `- Fixed:` empty, or no entry

/** boss, read in fix-loop.md §Submit with fix */
interface NicolasRung {
  /** submitted-with-fix only for a story bug, story with an implementation commit, checkbot green on the tree;
   *  stopped (motive 7) otherwise */
  settle(story: string, bug: FixKey): StoryOutcome;
}

/** storyman done (the definition), epicman done (applies it), donebot (repeats it) */
interface DoneCheck {
  /** keys of the story's `submitted with fix <key>` Decisions lines whose entry is open; empty passes.
   *  Applies to SUBMITTED and LANDED only: a DONE story is never refused for a fix. */
  openFixes(storyPath: string): OpenFix[];
}
```

Owner's fix document: `<epic stem>.fix.md` next to the epic when the story belongs to one, else `<feature>.fix.md` next to the story (fixman §Resolve the owner). Other open entries naming the feature are named in the output and block nothing, as today.

Prompt and line contracts:

```
# fix loop entry, boss → fixman, for a story bug (fix-loop.md §Rules, Entry)
Mode: atw
rbc:fixman <epic path> : <bug>
Story: <story slug>                       → written as is in the entry's `### Context`

# Phase 7, boss → storyman, after a submit with fix
rbc:storyman submit <story path>
User validation: granted by the boss request "<request>". Implementation commit <sha>, checkbot green.
                                          → <sha>: the `fix(<story>): <key> left open` commit
Open fix: <key>

# storyman submit, step 3, line appended to `## Decisions` / `## Décisions`
- YYYY-MM-DD — submitted with fix <key>. Why: <head line of the entry>.

# storyman submit, step 4
rbc:epicman update <epic> : <feature> submitted with fix <key>, commit <sha>
                                          → the dated Done bullet keeps `submitted with fix <key>`

# boss Phase 8, story lines
    - billing: SUBMITTED, commit 3b9e1a4, submitted with fix FIX-AGENTITERATION-4
    - invoices: SUBMITTED, commit 8d02f7c, inherits FIX-AGENTITERATION-4 from billing
Pull request #12 waits for Nicolas's merge: fix: open FIX-AGENTITERATION-4
```

The marker `submitted with fix <key>` is written in English whatever the project language: it is read by the done agents and by `harness check fixes`.

Errors and guarantees:

- A Decisions key with no entry in the owner's fix document reads open (fail closed), named `<key> (no entry)`.
- A forced DONE at Nicolas's request stays possible; storyman's output names the open keys.
- `fixman reopen` on the entry of a DONE story changes nothing for the story; donebot archives a DONE story and names its open keys.

### library API of package `skills` — modified

- `compound-routine/references/fix-loop.md`: §Rules, Entry adds the `Story:` line; the nicolas rung splits into motive 7 and a new §Submit with fix (sequence: checkbot, commit, Phase 7 with `Open fix:`, no `harness stop`, next story). The procedure lives here, not in `agents/boss.md`, for the word budget.
- `compound-routine/references/ubiquitous-language.md`: entry `submitted with fix`.
- `compound-routine/SKILL.md`: step 8 Done, refused while a `submitted with fix` key of the story is open.

### library API of package `references` — modified

`references/boss/delivery.md` §Merge gate, exit 1: rules 1 to 3 unchanged and read first, `fix` lines are never stop lines; a new rule 4:

```
4. `fix: open <keys>`, alone or with `ci: pending` / `ci: no run for`: `forge auto-merge --cancel`,
   no `forge auto-merge`, no stop, `harness finish`; Phase 8 names the pull request as waiting for Nicolas's merge.
```

### CLI API of package `rbc` in module `go` — modified

```
rbc harness check gate [--epic <path>] [--wait <seconds>]
  new line, after `registry`:  fix: open <key>[; <key>…]
      every entry of <epic stem>.fix.md, next to the epic, whose `- Fixed:` is empty; no document passes
  a `fix` line makes the result fail: exit 1, never 0 nor 2
  --wait keeps waiting while the lines other than `fix` are only `ci: pending` or `ci: no run for`

rbc harness check fixes <path>          // new; <path>: a *.epic.md, an epic directory or a *.story.md
  stdout: `<story slug>: submitted with fix <key>[ (no entry)]`, one line per open key, story then key order
  stories read: SUBMITTED or LANDED, outside __done/, __future/ and __chore/
  exit 0: none, stdout empty;  1: at least one line;  5: invalid use, one line on stderr
      (no path, neither an epic nor a story, unreadable document)
  writes nothing, never reads .harness-state.json

rbc harness stop --motive <n>           // unchanged; not called on a submit with fix
```

### library API of package `harness` in module `go` — modified

```ts
type GateCheck = "ci" | "registry" | "fix" // GateFix new, evaluated last
type FixEntry = { key: string; open: boolean; line: number }
type SubmittedWithFix = { story: string; key: string; noEntry: boolean }

interface FixReading {
  /** entries in document order; open when the `- Fixed:` line is empty after trim */
  readFixDocument(text: string): FixEntry[];
  /** recomputed at each call from the stories and the owner's fix document */
  checkFixes(path: string): SubmittedWithFix[]; // error: invalid use → exit 5
}
```

Client code, `cmd/rbc/harness.go`:

```ts
const found = harness.checkFixes(path);
for (const f of found) out.println(`${f.story}: submitted with fix ${f.key}${f.noEntry ? " (no entry)" : ""}`);
return found.length === 0 ? 0 : 1;
```

## Technical Constraints

- Go 1.23. The story status is read with `frontmatter.Parse`, else `frontmatter.ReadMarker` (both formats), as `CheckReintegration` does; the Decisions header in both languages of `skills/compound-routine/references/headers.md`.
- Fix entry grammar (fixman): head `## FIX-<INFIX>-<n> — …`, terminator `- Fixed:`; legacy entries end on the same terminator.
- `check gate` keeps writing nothing and keeping nothing between calls.
- Budgets: `fixRounds` is per bug; minutes without progress run from attempts newer than HEAD's committer date, so the submit-with-fix commit gives the next story a fresh minutes budget; `hookRelaunches` stays global. `State.Spent()` counts `hookRelaunches` only: a resume after a spent `fixRounds` is not refused.
- `agents/boss.md` plus `references/boss/*.md` stay under 7 574 words (7 367 before this story).
- drop-batches will remove the word "batch" from `agents/`: new text avoids it ("the lock of the epic" is enough).

## Requirements

Fix loop and boss:

- R-SUBMITFIX-01: In atw, at the nicolas rung of a story bug whose story has an implementation commit, boss launches `rbc:checkbot after <paths>` on the tree; green, submit with fix; red, a bug of no story (gate `ci: failed`) or no implementation commit, `harness stop --motive 7` as today.
- R-SUBMITFIX-02: Submit with fix: one `fix(<story>): <key> left open` commit of the tree, the code of the failed attempts and the fix document, whose sha the submit cites; then Phase 7 with the `Open fix: <key>` line; no `harness stop`; the next story starts. The attempts are never discarded back to the implementation commit: the green checkbot rules out a regression, and a worktree restore is close to motive 1.
- R-SUBMITFIX-03: The fixman capture of the loop's Entry carries `Story: <slug>` for a story bug; fixman writes it in `### Context`, its other rules unchanged.
- R-SUBMITFIX-04: No test is skipped, deleted or marked as an expected failure to reach the green checkbot of R-SUBMITFIX-01; the next stories' checkbot runs as today.
- R-SUBMITFIX-05: A story that depends on a story submitted with fix (its `## Dependencies` names it, or the epic marks it blocked by it) is not skipped; it starts under the lock of the epic, a SUBMITTED story counting as submitted (Phase 2).
- R-SUBMITFIX-06: Unchanged: motives 1 to 6, a red checkbot at the nicolas rung, an agent BLOCKED before any implementation commit, the design check still failing, a `ci: failed` bug at the nicolas rung, a submit that stops (motive 7), an unruled review RLOQ (`wip`, no motive). rloq and pmf are unchanged.
- R-SUBMITFIX-07: Phase 8 story lines `submitted with fix <key>` and `inherits <key> from <story>` come from `harness check fixes` run at Phase 8, never from the conversation; §Stop list §Rules names the nicolas rung as motive 7 only when no submit with fix applies.

Done:

- R-SUBMITFIX-21: storyman submit, on an `Open fix: <key>` line: step 3 appends the Decisions line, step 4 sends the `submitted with fix <key>` event.
- R-SUBMITFIX-22: epicman update keeps `submitted with fix <key>` in the dated Done bullet.
- R-SUBMITFIX-23: storyman done: an `openFixes` result fails the check, keys named; the story stays SUBMITTED or LANDED, donebot is not launched. "An open fix does not block" is replaced; the forced DONE sentence names the open keys.
- R-SUBMITFIX-24: epicman done applies R-SUBMITFIX-23 through storyman's list, unchanged mechanism; its output names the keys of each refused story.
- R-SUBMITFIX-25: donebot adds the same check for a SUBMITTED or LANDED story, refusal `open fix <key>`; "An open fix never refuses" is replaced; rule 4 on fix documents is unchanged.
- R-SUBMITFIX-26: fixman §The fix cycle: an open entry blocks `rbc:storyman done` and the archiving only through a `submitted with fix` line of a SUBMITTED or LANDED story.

Delivery:

- R-SUBMITFIX-41: `check gate` evaluates `fix` after `registry`, as in §Boundaries; `GateFail` when a `fix` line exists.
- R-SUBMITFIX-42: `delivery.md` rule 4: no `forge auto-merge` and no stop on `fix: open`; Phase 8 names the pull request as waiting for Nicolas's merge, with the keys.
- R-SUBMITFIX-43: A hand merge with an open fix leaves the stories SUBMITTED; `done` refuses afterwards (R-SUBMITFIX-23).

Harness:

- R-SUBMITFIX-61: `rbc harness check fixes <path>` as in §Boundaries; recomputed at each call from the stories' Decisions lines and the fix document, nothing added to `.harness-state.json`: the documents are the state of the run, and a stored count would never be read at resume (AC-SUBMITFIX-7).
- R-SUBMITFIX-62: `go/internal/harness/README.md` (Commands, Exit codes, Merge gate) and `harness.archi.md` describe `fix` and `check fixes`.

Glossary and routine:

- R-SUBMITFIX-81: `ubiquitous-language.md` gains `submitted with fix`: a SUBMITTED story whose Decisions name an open entry of its owner's fix document; DONE waits for that entry's `- Fixed:`.
- R-SUBMITFIX-82: `SKILL.md` step 8 Done says an open `submitted with fix` key refuses DONE.

## Acceptance Criteria

- AC-SUBMITFIX-1 : Given un run atw et une story qui a un commit d'implémentation, When le boss atteint l'échelon `nicolas` d'un bug dont les tests sont verts (point de revue, écart que la boucle n'a pas su fermer) et qu'il reste une entrée de fix ouverte, Then la story est soumise SUBMITTED avec cette entrée, le run passe à la story suivante, sans `harness stop`.
- AC-SUBMITFIX-2 : Given un blocage des motifs 1 à 6 (irréversible, sécurité, effet hors du worktree, plan cassé, frontière d'une autre épique, épique non livrée), un échelon `nicolas` atteint avec checkbot rouge, un agent BLOCKED avant tout commit d'implémentation, un design check en échec, ou un bug qui n'appartient à aucune story (porte de merge en `ci: failed`), When il survient, Then le run s'arrête sur son motif comme aujourd'hui, et aucun fix n'est ouvert à sa place. Une revue RLOQ non tranchée garde son comportement : la story reste sur un commit `wip`, sans motif.
- AC-SUBMITFIX-3 : Given une story soumise avec fix, When on lit la story, l'épique et le rapport du run, Then chacun nomme la clé du fix : une ligne dans les `## Décisions` de la story, la puce de `## Fait` de l'épique, et une ligne `submitted with fix <clé>` dans le rapport du boss. L'entrée de fix nomme la story par son slug dans son bloc `### Context` ; le test de fix ouvert lit la ligne Décisions de la story et la ligne `- Fixed:` de cette clé.
- AC-SUBMITFIX-4 : Given une story SUBMITTED dont la clé de fix a `- Fixed:` vide, When `rbc:storyman done`, `rbc:epicman done` ou `rbc:donebot` passent sur elle, Then la story reste SUBMITTED, rien n'est archivé, et la sortie nomme la clé du fix ouvert ; une fois `- Fixed:` daté et les autres critères tenus, `rbc:storyman done` relancé écrit DONE et donebot archive la story. Le fichier de fix d'épique reste en place jusqu'au déplacement de l'épique ; celui d'une feature part avec elle.
- AC-SUBMITFIX-5 : Given une story soumise avec fix, When les stories suivantes tournent, Then checkbot reste vert pour elles, aucun test n'étant marqué en échec attendu, et une story qui en dépend part sous le verrou de lot de l'épique (drop-batches n'est pas livrée, elle le remplacera) ; le rapport du run la nomme à côté de la clé du fix dont elle hérite.
- AC-SUBMITFIX-6 : Given une épique qui porte une entrée de fix ouverte, When la porte de merge s'évalue, Then elle écrit `fix: open <clé>`, le boss ne lance pas `forge auto-merge`, aucun motif d'arrêt n'est posé, et la Phase 8 nomme la pull request comme attendant le merge à la main de Nicolas.
- AC-SUBMITFIX-7 : Given les cas limites, When ils sont rejoués, Then un `rbc:storyman submit` qui s'arrête lui-même reste le motif 7, jamais un fix ; un DONE forcé à la demande de Nicolas reste possible et nomme le fix ouvert ; `fixman reopen` sur une entrée fermée d'une story déjà DONE laisse la story DONE ; un fix fermé par tddman pendant un autre run ne rend pas la story DONE, il faut `rbc:storyman done` ; un merge à la main avec fix ouvert laisse les stories SUBMITTED, et `done` refuse ensuite ; à la reprise d'un run, le décompte des stories soumises avec fix est recalculé, jamais cru.

Edge cases to test:

- A fix entry closed by tddman in a later story's run: the first story stays SUBMITTED until `rbc:storyman done`.
- `fixman reopen` on the closed entry of a DONE story: the story stays DONE, donebot archives it and names the key.
- A Decisions key with no entry in the fix document: read open, `(no entry)`.
- Two stories submitted with fix in one run: two report lines, one gate line with both keys.
- An open entry of the epic's fix document tied to no story (no reproduction, captured only): the gate writes `fix: open`, no story is refused by done.
- `ci: failed` and `fix: open` together: the fix loop of rule 2 first; its budget exhausted is motive 7.
- A resumed run: `check fixes` lines match the documents whatever the conversation or the state file held.
- `rbc:storyman submit` stops on a story submitted with fix: motive 7.

## Dependencies

- Depends on: tdd-review-loop (SUBMITTED): per-story review, the unruled review RLOQ keeps its `wip` stop.
- Blocks: drop-batches (ACTIVE, implemented last): AC-DROPBATCHES-7 reads the SUBMITTED story with an open fix as submitted. Nothing in this design reads the batch syntax; the dependent of R-SUBMITFIX-05 moves from the lock of the epic to `dependsOn` with drop-batches, with no change here.

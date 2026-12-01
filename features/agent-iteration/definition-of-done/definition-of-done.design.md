---
lastUpdate: '2026-12-01'
feature: definition-of-done
infix: DEFINITIONDONE
status: IMPLEMENTED
statusDate: '2026-12-01'
commit: '77039ff'
sources: '[story](definition-of-done.story.md), [brainstorm](definition-of-done.brainstorm.md), [epic](../agent-iteration.epic.md)'
---

# Design: one Definition of Done, held by donebot, distinct from the Acceptance Criteria

Status note: validated by boss atw

## Goal

`agents/donebot.md` §1 Finished and tested becomes the only list of criteria that moves a story to DONE: it absorbs storyman's merge criterion and its integration-branch rule, names each criterion, and states the verdict rules. `rbc:storyman done` and `rbc:epicman done` read it with Read and keep only their sequence. The commit skill proposes submit on the Acceptance Criteria; storyman turns a received Definition of done section into AC; the glossary separates the two terms. Why: [story](definition-of-done.story.md).

## Boundaries

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: the packages of the plugin. No loop.

  package `agents` [modified: storyman, epicman]
      │ read (Read, never copied)
      ├──────────────→ package `agents` [modified: donebot §1]
      │ read
      └──────────────→ package `skills` [modified: commit, compound-routine]
```

An agent's API is its prompt and its final message. The types below are reading rules in prose, not code.

### library API of package `agents` (donebot §1 Finished and tested) — modified

Client code: `rbc:storyman done`, `rbc:epicman done`, the scan and the single-feature call of `rbc:donebot`. The dependency goes from storyman and epicman to donebot's text; donebot calls no agent.

Types:

```ts
/** one bullet of donebot §1 each, in evaluation order; the name opens the bullet and every failure line */
type Criterion =
  | "status"         // SUBMITTED, LANDED (reads SUBMITTED) or DONE
  | "merge"          // commit of the SUBMITTED/LANDED status on the integration branch
  | "design"         // every design doc of the feature IMPLEMENTED
  | "documentation"  // every `## Documentation updates` bullet in the past tense; no section passes
  | "open entries"   // no empty `Resolution:` in the story or the design doc
  | "epic"           // the `.epic.md` lists the feature in Done; standalone feature passes
  | "open fix"       // SUBMITTED or LANDED: no open `submitted with fix <key>`
  | "tests"          // `Checkbot: green <sha>` in the prompt, <sha> = `git rev-parse HEAD`

type Failure = { criterion: Criterion; detail: string } // rendered `<criterion> <detail>`

type DoneVerdict = {
  feature: string
  outcome: "passed" | "refused" | "pending" | "archived-despite"
  failed: Failure[]   // every failing criterion, never only the first
  launch?: string     // `rbc:checkbot after <paths>`, outcome pending only
}
```

Interfaces:

```ts
interface DefinitionOfDone {
  /** the list of donebot §1, applied whole by each reader */
  check(feature: string, checkbotLine?: string): DoneVerdict;
}
```

Verdict rules, stated once in donebot §1:

- Story SUBMITTED or LANDED: criteria `status` to `open fix` evaluated, every failure named. One or more fail: `refused`, `tests` not evaluated, no `Launch:`: a checkbot run on a refused story is wasted. All pass and the Checkbot line is absent or its sha is not HEAD: `pending`, the final message ends with `Launch: rbc:checkbot after <paths>`, nothing written, the verdict comes at the relaunch. All pass with a fresh line: `passed`.
- Story DONE (forced, or DONE outside `__done/`): donebot archives it, `archived-despite` when a criterion fails, each one named; an absent Checkbot line is the failure `tests no Checkbot line`, never a `Launch:`. Only a story not yet DONE is refused (AC-DEFINITIONDONE-7).
- `<paths>`: `git log -- features/<feature>/` gives the feature commits, `git show --name-only` the code paths. Several pending stories in one run (epicman done, donebot scan) give one `Launch:` line, the union of their paths: HEAD is shared, one checkbot run serves all.

Criterion details:

- `merge`: `git merge-base --is-ancestor <sha> <branch>`, `<sha>` the `commit` key of the status (marker in fallback); branch named in the project's CLAUDE.md, else the first that exists of `develop`, `main`, `master`. Failure `merge <sha> not on <branch>`; no sha, `merge no commit`.
- `open fix`: for SUBMITTED or LANDED, `rbc harness check fixes <story path>`, each line a failure `open fix <key>[ (no entry)]`. For DONE, `check fixes` skips the story: donebot reads the `submitted with fix <key>` Decisions lines and the `- Fixed:` of each key in the owner's fix document, and names the open keys in the report. The Go command stays unchanged: boss Phase 8 reads its lines.
- Other open entries naming the feature in a `*.fix.md` are named and block nothing.

Errors and guarantees:

- The three readers give the same verdict for the same story and the same prompt line: storyman and epicman add no criterion and drop none.
- No text announces a duplication: "duplication accepted" and "a deliberate duplication" disappear from `agents/`.
- `agents/donebot.md`'s `description` names the Definition of Done instead of listing its criteria.

### library API of package `agents` (storyman §done, epicman mode 3) — modified

Both read `${CLAUDE_PLUGIN_ROOT}/agents/donebot.md` §1 with Read; the agent is not launched for the list.

```
rbc:storyman done <feature>
  precondition   SUBMITTED or LANDED; DONE outside __done/ → donebot only; else "story ACTIVE, not SUBMITTED"
  1. apply donebot §1, `status` to `open fix`        refused → stays SUBMITTED, output names each failure
  2. tests: `Checkbot: green <sha>` in the prompt and fresh → passes;
            else launch `rbc:checkbot after <paths>` by Agent; red → failure `tests red`;
            without the Agent tool → final line `Launch: rbc:checkbot after <paths>`, nothing written
  3. passed → status keys DONE (`status`, `statusDate`, `commit`, `branch`), then by Agent:
        rbc:donebot <feature>
        Checkbot: green <HEAD sha>
  forced  at the user's request: DONE written whatever fails, output names each failure; donebot archives it

rbc:epicman done <epic>
  stories  SUBMITTED or LANDED of the epic; __done/, __future/, __chore/ ignored
  verdict  donebot §1 per story, the `Checkbot: green <sha>` line read from the prompt
  passed   status keys DONE, nothing else in the story; archiving stays with `rbc:storyman done`
  pending  nothing written for those stories; final line `Launch: rbc:checkbot after <union of paths>`
  report   one line per story: passed, or refused with each failure (`open fix <key>` included)
```

storyman's integration-branch sentence, its four criteria bullets and "the only definition of the criteria" leave storyman; the sequence, the status writes, the forcing and the refusal output stay. "A refusal from donebot leaves DONE written" goes: donebot never refuses a DONE story.

epicman §mode 3 drops "a story that depends on a non-SUBMITTED story of the epic stays where it is": the list alone decides, `merge` and `tests` catch what a missing dependency would break (decided 2026-12-01, D37 in [decisions-and-questions](../decisions-and-questions.md)).

### library API of package `agents` (storyman, writing rules) — modified

`agents/storyman.md` §Acceptance Criteria gains one rule, prose only, no Go check in `rbc frontmatter check`:

- A Definition of done section, in a raw text or an existing story: each bullet becomes an AC in Given/When/Then, or joins Context & goal or Boundaries when it is not an expectation; the section is never rewritten.

bsman, `skills/brainstorm` and designman already name the `rbc:storyman update` on a story without AC: unchanged.

### library API of package `skills` — modified

- `commit/SKILL.md` §Precommit Checklist: "tell the user when its Acceptance Criteria look met, and suggest `rbc:storyman submit {feature}`".
- `compound-routine/references/ubiquitous-language.md` §States and locations: new entry, after Status:

```
- Definition of Done — the single list of criteria that moves a story to DONE, common to every story:
  `agents/donebot.md` §1 Finished and tested, read by storyman done and epicman done, applied by donebot.
  Distinct from the Acceptance Criteria, which are the story's own and gate submit. A story carries no
  Definition of done section.
```

- `compound-routine/SKILL.md` step 8: "refused while a criterion of the Definition of Done fails" replaces the open-fix clause, the list cited, not copied.

## Technical Constraints

- Prose only: no Go change. `rbc harness check fixes` keeps reading SUBMITTED and LANDED stories only; boss Phase 8 reads it.
- epicman has no Agent tool: it never launches checkbot, it returns the `Launch:` line (`compound-routine` SKILL.md, `*bot` rule).
- drop-batches (ACTIVE) edits `agents/epicman.md` and `agents/storyman.md` in other sections (batches, `update <epic> [Bn]`): new text avoids the word batch.

## Requirements

The list:

- R-DEFINITIONDONE-01: donebot §1 carries the eight criteria of §Boundaries, one bullet each, opened by its name, in that order, with the merge rule and the integration-branch rule absorbed from storyman.
- R-DEFINITIONDONE-02: donebot §1 states the verdict rules of §Boundaries: every failure named (no more "the first one that fails"), `tests` pending only when the others pass, DONE stories archived with their failures named.
- R-DEFINITIONDONE-03: "a deliberate duplication" and "repeat the `rbc:storyman done` list" leave donebot §1; its `description` cites the Definition of Done instead of listing criteria.
- R-DEFINITIONDONE-04: donebot names the open fix keys of a DONE story by reading its Decisions lines and the owner's fix document.

The readers:

- R-DEFINITIONDONE-21: storyman §done reads donebot §1 and keeps the sequence of §Boundaries; its criteria bullets, its branch rule, "the only definition of the criteria" and "duplication accepted" go.
- R-DEFINITIONDONE-22: storyman done reads a `Checkbot: green <sha>` line from its prompt when present, and returns `Launch: rbc:checkbot after <paths>` without the Agent tool.
- R-DEFINITIONDONE-23: epicman mode 3 reads donebot §1 instead of storyman §done, reads the Checkbot line from its prompt, returns one `Launch:` line for the pending stories, and drops its own dependency rule.

Submit and writing rules:

- R-DEFINITIONDONE-41: the commit skill proposes `rbc:storyman submit` on the Acceptance Criteria.
- R-DEFINITIONDONE-42: storyman §Acceptance Criteria turns a received Definition of done section into AC, never rewrites the section.
- R-DEFINITIONDONE-43: the glossary gains the Definition of Done entry; `compound-routine/SKILL.md` step 8 cites the list.
- R-DEFINITIONDONE-44: no story under `features/` outside `__done/` carries `## Definition of done` (true today); `__done/` and `go/internal/bulker/testdata` are untouched.

## Acceptance Criteria

- AC-DEFINITIONDONE-1 : Given le plugin, When on cherche les critères qui font passer une story DONE, Then ils n'existent qu'à un seul endroit, `agents/donebot.md` §1 Finished and tested, merge sur la branche d'intégration compris ; `rbc:storyman done` et `rbc:epicman done` les lisent sans les recopier, et plus aucun texte n'annonce une duplication (« duplication accepted », « deliberate duplication »).
- AC-DEFINITIONDONE-2 : Given une même story SUBMITTED, When `rbc:storyman done`, `rbc:epicman done` ou le scan de `rbc:donebot` la vérifient, Then les trois appliquent la même liste et rendent le même verdict, la sortie nommant chaque critère en échec ; sans ligne `Checkbot: green <sha>` (ou avec un sha qui n'est plus HEAD), le critère tests n'est pas un échec : rien n'est archivé et la sortie rend `Launch: rbc:checkbot after <paths>`, le verdict final venant à la relance.
- AC-DEFINITIONDONE-3 : Given une feature dont les AC semblent tenus après un commit, When le skill `commit` conclut, Then il propose `rbc:storyman submit <feature>` au nom des Acceptance Criteria, jamais de la Definition of Done.
- AC-DEFINITIONDONE-4 : Given un texte brut ou une story existante qui porte une section Definition of done, When storyman l'écrit ou la met à jour, Then ses puces deviennent des AC en Given/When/Then (ou rejoignent le contexte ou les Boundaries quand ce ne sont pas des attentes), et la section n'est pas réécrite ; une story restée sans AC ne bloque ni bsman ni designman, qui nomment le `rbc:storyman update` à lancer. Ce refus est une règle de prose de storyman, sans contrôle Go dans `rbc frontmatter check`.
- AC-DEFINITIONDONE-5 : Given `features/` hors `__done/`, When on cherche une section `## Definition of done` dans les stories, Then aucune n'en porte (`features/storyman/storyman.story.md` archivée telle quelle sous `features/__done/storyman/`), et les fichiers sous `__done/` et les fixtures de test sont inchangés.
- AC-DEFINITIONDONE-6 : Given les cas limites de la liste, When ils sont rejoués, Then une story LANDED se vérifie comme SUBMITTED ; une story dont le commit n'existe que sur une branche non mergée échoue le critère merge, et le scan n'archive pas ; une story sans `## Documentation updates` passe le critère documentation à vide ; une story SUBMITTED au fix ouvert est refusée avec `open fix <key>`, une story DONE au fix ouvert est archivée et ses clés nommées dans le rapport.
- AC-DEFINITIONDONE-7 : Given une story dont Nicolas a forcé le DONE, ou déjà DONE hors `__done/`, When donebot est lancé, Then il l'archive comme toute story DONE hors `__done/`, la sortie nommant chaque critère en échec ; il ne refuse que la story pas encore DONE qui échoue la liste (Réf : OQ-DEFINITIONDONE-2).

Edge cases to test:

- A SUBMITTED story failing `merge` and `open fix` at once: both named, no `Launch:` line.
- A `Checkbot: green <sha>` line whose sha is no longer HEAD: pending, same as absent.
- epicman done on two pending stories: one `Launch:` line with the union of their paths; nothing written until the relaunch.
- A DONE story without a Checkbot line: archived, `tests no Checkbot line` named, no `Launch:`.
- A standalone feature (no epic): `epic` passes.

## Dependencies

- Depends on: agent-levels and submit-with-fix (SUBMITTED): donebot, checkbot, `rbc harness check fixes`.
- Shares `agents/epicman.md` and `agents/storyman.md` with drop-batches (ACTIVE), other sections.

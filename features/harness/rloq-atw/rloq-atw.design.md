---
lastUpdate: '2026-11-28'
feature: rloq-atw
infix: RLOQATW
status: IMPLEMENTED
statusDate: '2026-11-28'
commit: 'dc6277d'
sources: '[story](./rloq-atw.story.md), [brainstorm](./rloq-atw.brainstorm.md), [epic](../harness.epic.md)'
---
# Design: in ATW, boss answers every RLOQ

Status note: validated by boss atw

## Goal

The answer protocol of boss to an RLOQ in atw (and pmf) moves into `skills/boss-method/references/atw.md` §Decision protocol, its only place: scope, option, register line, cost, stop on a motive, epic entries. `SKILL.md` §Sorting Open Questions keeps the rloq path and the common rules and points to it. The sentences that reserve an RLOQ to the human become mode-neutral in `open-question`, `relevant-oq`, the sub-agent methods, the `brainstorm` skill and the Compound glossary; the README's pmf bullet states the pmf scope. Text only, no Go file. Why: [story](./rloq-atw.story.md).

## Boundaries

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: the skills of the plugin. No loop.

  skills `storyman-method`, `bsman-method`,
  `designman-method`, `epicman-method`, `brainstorm`
  [modified: one RLOQ sentence each]
      │
      │ library (the entry format they write)
      ↓
  skill `open-question` [modified: §Rules, Resolution]
  skill `relevant-oq`   [modified: who arbitrates an RLOQ]
      ↑
      │ library (sorts the entries it reads)
      │
  skill `boss-method`
  [modified: references/atw.md §Decision protocol, SKILL.md
   §Sorting Open Questions, Phase 8, §pmf, references/stop-list.md]

  skill `compound-routine`
  [modified: glossary entries Open Question, RLOQ, Resolution;
   RLOQ acronym]
```

`references/stop-list.md` and `references/decision-register.md` are internal files of `boss-method`, cited by path from `atw.md`. `README.md` is project documentation, outside the figure: its pmf bullet changes (§README below).

### library API of skill `boss-method` — modified

Client code: boss in an atw or pmf run; Nicolas reads the register and the report.

Types, the first three unchanged:

```ts
type Key    // `Gap-<INFIX>-<n>` | `OQ-<INFIX>-<n>`, grammar of `open-question`
type Cost   // decision-register: reversible-in-story | reversible-in-epic | touches-outside
type Motive // stop-list: 1 to 7

// What boss leaves on one pending RLOQ (`Rloq: true`, Resolution empty), in atw or pmf
type RloqOutcome =
  | { resolution: "lgtm (boss atw)" | `lgtm (boss atw) : ${string}`; // option, one line
      registerLine: string }   // `- D<n> — atw <key> — <file> — decided: … Cost-if-wrong: … Confidence: ….`
  | { resolution: ""; stop: Motive }  // no register line, the run stops
```

```ts
interface DecisionProtocol {
  /** the pending RLOQs boss answers in this run, see Scope below */
  scope(run: Run): Key[];
  /** one entry; register line written before the Resolution */
  answer(entry: Key): RloqOutcome;
}
```

`atw.md` §Decision protocol replaces its three current bullets. Content, in this order:

- Scope. Every pending RLOQ, Gap or OQ, of the story, brainstorm and design of each story the run advances. An epic RLOQ only when a story of the launched batch, not submitted, cites its key, or when its Proposition bears on a file or a boundary of those stories (their Boundaries, their Documentation updates). In pmf the run has no story: every pending RLOQ of the epic is in scope, the batch filter is atw only. An RLOQ of a document the run does not touch (a story outside the target, a submitted story) gets no answer.
- When. Story documents: after each agent that writes them, before the story advances (the sorting of `SKILL.md` §Sorting Open Questions). Epic entries: once per batch, before the first agent of its stories.
- A filled Resolution is never rewritten (common rule, `SKILL.md`). A register line `atw <key> — <file>` already present means decided: boss fills an empty Resolution from it, writes no second line (`decision-register.md` §Rules).
- Option. Boss retains the option it judges best, the Proposition or another, read from the entry, its Rationale, its sources and the defaults of `rb-compound:relevant-oq`. An option that contradicts an AC of the story is never retained: another option, or a stop on motive 4 when every option contradicts one.
- Cost. Rated per `decision-register.md`. `touches-outside`: boss looks for a motive of `stop-list.md`; none applies, the cost was over-rated, boss re-rates it and writes the line.
- Write. The `D<n>` line first, then in the empty Resolution `lgtm (boss atw)` for the Proposition, `lgtm (boss atw) : <option, one line>` for another. The short form `atw` holds for `all the way` and for pmf.
- Stop. A motive applies: Resolution empty, no line, the run stops at once. Entries already signed keep their signature and their line; the others stay empty. Report: the `Stopped:` line names the entry's key; the `Not reached` block lists the other pending RLOQs of the documents the run touched, each with `motive <n>`. The signatures and register lines already written go into the docs commit of the stage reached, staged by explicit path (§Commits); in pmf, a `docs(<epic>)` commit of the epic and `decisions-and-questions.md`.
- Epic entries left outside the scope stay empty, go to the report's `RLOQs` block, and are not a stop. A signed epic entry goes to the stories through the route of `rb-compound:storyman-method` §update <epic> (integration only, `epic entries: <keys>`, each launch with `Mode: atw`), then `rb-compound:epicman update <epic> : fold the resolved entries`, before the first agent of the batch's stories.
- Fold. A story-document signature goes to its owner before the next agent of the story (§Mandatory updates); until folded, the prompts of the next agents name each retained option by key. A fold that changes a contract sends the design back to DRAFT, and Phase 5 approves it again. Entries born in a fold are sorted and decided the same way, with one more owner update: two rounds per document and per phase; entries still signed after that fold on the owner's next pass and do not hold the approval.
- pmf. The same protocol, on every pending RLOQ of the epic (§pmf step 1). A stop ends the pmf run before any tddman launch.

`atw.md` §Scope and precedence: in pmf, §Decision protocol, §Launching a sub-agent and §Sub-agent contract apply. §Stop list unchanged.

`SKILL.md`, these places only:

- Mode list, `atw` bullet: `(§Sorting Open Questions)` becomes `(references/atw.md §Decision protocol)`.
- §Sorting Open Questions: the clause `in atw, every pending RLOQ … before the story advances` of the opening paragraph leaves. The `RLOQ`, atw bullet becomes one line: `RLOQ, atw or pmf: references/atw.md §Decision protocol.` The atw paragraphs (signature to its owner and fold rounds; one register line per entry; the code block of the line; `touches-outside`) leave: §Decision protocol and `decision-register.md` hold them. The design-doc and epic paragraph: boss writes in an epic two exceptions, `boss prepare` (unchanged) and, in atw, the RLOQs of `atw.md` §Decision protocol.
- Phase 8: the `RLOQs` block exists in both modes. In rloq, unchanged. In atw, it lists the epic RLOQs outside the scope, suffixed `epic, outside the batch`. A new block `Not reached`, atw only, after `RLOQs`: key, file, `motive <n>`, no Proposition, not a question. The sentence "In rloq … the `RLOQs` block takes the place of the decided one" becomes "In rloq the header carries no mode and no Decided block".
- §pmf: step 1 cites `references/atw.md` §Decision protocol instead of §Sorting Open Questions; step 3 "nothing else of `atw.md` applies in pmf" becomes "§Decision protocol applies in step 1"; the pmf report carries `Stopped: motive <n> — <epic> — <key>: <what happened>` right after its header when step 1 stops.
- Untouched: §Pipeline Overview, Phases 4 and 5 (reintegration-steps), the common rules of §Sorting Open Questions (`decide` and `nothing`, filled Resolution, `lgtm (<agent>)` against an AC, no entry and no `- Rloq:` written, rloq line, rloq prompts), §References.

`references/stop-list.md`: the first sentence "Governs ATW only" becomes "Governs ATW, and the RLOQ stops of pmf (`references/atw.md` §Decision protocol)". §Not a stop: "as `SKILL.md` §Sorting Open Questions says" becomes "as `references/atw.md` §Decision protocol says". No numbered line added.

Errors and guarantees:

- The atw answer rule exists once, in `atw.md` §Decision protocol; `SKILL.md` carries a pointer, never the rule.
- Without the mode word and outside pmf, nothing changes: rloq line, Phase 5 rloq stop, Phase 8 rloq blocks keep their text.
- `- Rloq:` is never written nor rewritten by boss, in any mode.

### library API of skills `open-question` and `relevant-oq` — modified

Client code: storyman, bsman, designman, epicman, boss.

The signature grammar is unchanged: `lgtm (<agent>)`, `lgtm (<agent> <mode>)[ : <option, one line>]`, read by `bulk.md` and the UL glossary. What changes is who fills an RLOQ, written at the same level as the human:

- `open-question` §Rules, first bullet: `Resolution:` is born EMPTY. Three writers fill it: the human, on any entry (§Lifecycle); boss in atw or pmf, on an RLOQ, `lgtm (boss atw)` for the Proposition, `lgtm (boss atw) : <option, one line>` for another; the entry's writer, on a `decide` choice, `lgtm (<agent>)`. The rest of the bullet (`lgtm` meaning, empty means pending) stays.
- `open-question`: description "needs a human arbitration" → "needs an arbitration"; §Gap vs Open Question "a real choice the human must arbitrate" → "a real choice to arbitrate".
- `relevant-oq`: description "`RLOQ` (an entry the human arbitrates, Resolution empty)" → "(an entry the human or, in atw, boss arbitrates; Resolution born empty)"; opening sentence "The human is asked only what commits the rest of the work" → "Only what commits the rest of the work becomes an RLOQ, answered by the human or, in atw, by boss"; heading "`RLOQ`: the human arbitrates" → "`RLOQ`: the human or, in atw, boss arbitrates"; "To arbitrate stays the human's act: …" → "An RLOQ is arbitrated by the human or, in atw and pmf, by boss, signed per `open-question` §Rules; another agent decides, never arbitrates." The « trancher » sentence stays; §Writing an entry "the question the human decides" → "the question to arbitrate", "no decision for the human" → "no decision to arbitrate".
- Unchanged: the four criteria, "what only the human knows" (a criterion, not a writer), §Lifecycle's channels of the human.

### library API of skills `storyman-method`, `bsman-method`, `designman-method`, `epicman-method`, `brainstorm` — modified

Client code: the agent itself, reading its method (the main session for `brainstorm`); boss, which reads what they write.

One sentence, mode-neutral, no mode received for it (OQ-RLOQATW-6, folded): "the `Resolution:` of an RLOQ is born empty, with `- Rloq: true`; the answer comes from the human or, in atw, from boss". It replaces:

- `storyman-method/SKILL.md` §Open Questions: "is born empty and only the human fills it".
- `designman-method/SKILL.md` §Skills to load before writing, `open-question` bullet: same phrase.
- `epicman-method/SKILL.md` Golden rule 5: same phrase.
- `epicman-method/assets/epic.template.md`, Open Questions & Gaps placeholder: "filled by the human alone".
- `bsman-method/SKILL.md` Golden Rule 5: "the signal that the human has not arbitrated yet" → "the signal that it is not answered yet"; §Open Questions & Gaps: "an empty `Resolution:` the human fills".
- `brainstorm/SKILL.md` §Open Questions: "an RLOQ keeps an empty `Resolution:` the human fills" → "an RLOQ keeps an empty `Resolution:`, answered by the human or, in atw, by boss".

Untouched: the `## ATW mode` sections (atw-instructions), storyman §update and `with brainstorm`, epicman Mode 2 (reintegration-steps), `designman-method/references/bulk.md` (the bulk is the human's pass; boss never runs `bulkman`), `tddman-method` (no RLOQ sentence), the session dialogue of `brainstorm` (questions asked in session stay outside the sort).

### library API of skill `compound-routine` — modified

Client code: every Compound agent reading the glossary or the acronyms. Same writers as `open-question` §Rules, in the glossary's words:

- `references/ubiquitous-language.md` §Doubt and arbitration:
  - Open Question: "a real choice the human must arbitrate" → "a real choice to arbitrate".
  - RLOQ: "an entry `relevant-oq` sorts for the human to arbitrate" → "an entry `relevant-oq` sorts for an arbitration"; "an empty Resolution, filled by the human, or by an agent under a mode the human named (`lgtm (boss atw)`)" → "a Resolution born empty, answered by the human or, in atw and pmf, by boss (`lgtm (boss atw)[ : <option>]`)".
  - Proposition, Rationale, Rloq, Route, Resolution: "Resolution is born empty and only the human fills it, except for two agent signatures: …" → "Resolution is born empty; three writers fill it (`open-question` §Rules): the human; boss in atw or pmf, on an RLOQ, `lgtm (boss atw)[ : <option>]`; the entry's writer, on a `decide` choice, `lgtm (<agent>)`." The `lgtm` sentence stays.
- `SKILL.md` acronyms: "RLOQ (relevant Open Question, the human arbitrates)" → "RLOQ (relevant Open Question, answered by the human or, in atw, by boss)".

### README

`README.md`, pmf bullet "decides the epic's RLOQs as atw does" → "answers every pending RLOQ of the epic as atw does, signed `lgtm (boss atw)`; the batch filter of atw does not apply in pmf". The other bullets stay.

## Technical Constraints

- `go/internal/harness/stopmotive_test.go` reads `SKILL.md` and `stop-list.md`: `SKILL.md` keeps the path `references/stop-list.md` (§References) and carries no motive label; `stop-list.md` gets no line starting with a number. `atw.md` carries no label either.
- Register lines follow `decision-register.md` whole: `harness.ReadRegister` parses them with one regex. `<file>` of an epic entry is the epic's base name.
- No Go file changes. No frontmatter key added.
- Edit order: on the text left by atw-instructions (commit 1111c42). reintegration-steps edits the same `SKILL.md` and `epicman-method/SKILL.md`, other sections.
- Size: `atw.md` §Decision protocol about 25 lines; `SKILL.md` §Sorting Open Questions shrinks.

## Requirements

### `references/atw.md`

- R-RLOQATW-01: §Decision protocol holds the protocol of §Boundaries, in its order: scope, when, filled Resolution and resume, option, cost, write, stop, epic entries, fold, pmf.
- R-RLOQATW-02: an RLOQ is answered with a `D<n>` line written before `lgtm (boss atw)[ : <option>]`, cost among the three levels.
- R-RLOQATW-03: an RLOQ under a motive stays empty, writes no line, stops the run; the stop names the motive number and the entry's key; the signatures and lines already written are committed in the docs commit of the stage reached.
- R-RLOQATW-04: a `touches-outside` cost without a motive is re-rated and written, never a stop.
- R-RLOQATW-05: in atw, an epic RLOQ is answered only under the scope rule; otherwise it stays empty, goes to the report, is not a stop. In pmf, every pending epic RLOQ is answered.
- R-RLOQATW-06: §Scope and precedence makes §Decision protocol apply in pmf.

### `SKILL.md`, `stop-list.md` and the README

- R-RLOQATW-21: §Sorting Open Questions keeps the common rules and the rloq path, and points to `atw.md` §Decision protocol for `RLOQ, atw or pmf`; no atw answer rule remains in it.
- R-RLOQATW-22: the `atw` bullet of the mode list points to `atw.md` §Decision protocol.
- R-RLOQATW-23: the epic exception of §Sorting Open Questions allows the atw epic signatures, nothing else.
- R-RLOQATW-24: Phase 8 carries, in atw, the `RLOQs` block of the epic entries outside the scope and the `Not reached` block; rloq blocks unchanged.
- R-RLOQATW-25: §pmf step 1 applies `atw.md` §Decision protocol; the pmf report carries the `Stopped:` line on a step 1 stop.
- R-RLOQATW-26: `stop-list.md` covers the RLOQ stops of pmf in its first sentence, and §Not a stop points to `atw.md` §Decision protocol.
- R-RLOQATW-27: the README's pmf bullet says boss answers every pending RLOQ of the epic, the batch filter being atw only.

### Entry format skills

- R-RLOQATW-41: `open-question` §Rules names the human, boss in atw or pmf, and the entry's writer as the three writers of a Resolution, at the same level.
- R-RLOQATW-42: `open-question` and `relevant-oq` carry none of the phrases of §Boundaries in their old form; the signature grammar is unchanged.
- R-RLOQATW-43: the glossary entries Open Question, RLOQ and Resolution, and the RLOQ acronym of `compound-routine/SKILL.md`, name the same writers as `open-question` §Rules; "for the human to arbitrate" no longer appears.

### Entry writers

- R-RLOQATW-61: storyman, bsman, designman and epicman methods, the epic template and the `brainstorm` skill carry the mode-neutral sentence in place of the phrases of §Boundaries.
- R-RLOQATW-62: no sub-agent receives the mode for this sentence; the `## ATW mode` sections are unchanged.

### Phrase check

- R-RLOQATW-81: in the files of the plan, `designman-method/references/bulk.md` excluded, none of these remain: "only the human fills", "filled by the human alone", "the human has not arbitrated", "the human fills", "a human arbitration", "the human must arbitrate", "the human arbitrates", "the human's act", "the question the human decides", "decision for the human".

## Acceptance Criteria

- AC-RLOQATW-1 : Given une RLOQ pendante en ATW ou en PMF (story, brainstorm, design, ou épique selon AC-RLOQATW-8, Gap ou OQ) qu'aucun motif de la liste ne concerne, When le Boss la traite, Then sa Resolution porte `lgtm (boss atw)` (ou `lgtm (boss atw) : <option>`) et le registre de décisions contient une ligne avec la décision, le pourquoi et le coût parmi les trois niveaux imposés.
- AC-RLOQATW-2 : Given une RLOQ en ATW, When un motif de la liste s'applique (par exemple une opération irréversible), Then la Resolution reste vide, l'arrêt est consigné avec le numéro du motif et Nicolas reçoit cette seule question ; When aucun motif ne s'applique, y compris pour un coût évalué « touche l'extérieur », Then le Boss réévalue le coût et écrit la ligne au lieu de s'arrêter.
- AC-RLOQATW-4 : Given les fichiers nommés dans Documentation updates, `references/bulk.md` de designman exclu, When on cherche les phrases « only the human fills », « filled by the human alone », « the human has not arbitrated », « the human fills », « a human arbitration », « the human must arbitrate », « the human arbitrates », « the human's act », « the question the human decides », « decision for the human » (R-RLOQATW-81 du design), Then aucune ne reste, et les phrases réécrites se lisent pareil en rloq et en ATW.
- AC-RLOQATW-5 : Given le mode rloq (défaut), When le Boss traite une RLOQ, Then rien ne change : Resolution vide, Proposition supposée, entrée au rapport.
- AC-RLOQATW-6 : Given une épique ATW terminée, When on relit les stories, brainstorms, designs du batch et son registre, Then aucune RLOQ du batch ne reste en attente hors motif d'arrêt, et chaque réponse du Boss a sa ligne au registre.
- AC-RLOQATW-7 : Given les cas limites, When ils sont rejoués, Then une Resolution déjà remplie (humain ou autre agent) n'est jamais réécrite ; la ligne `- Rloq:` de l'auteur n'est jamais modifiée par la réponse ; un `lgtm (<agent>)` qui contredit un AC reste signalé en tête du rapport au lieu d'être écrasé ; une entrée née pendant le repli d'une réponse est décidée au tour suivant ; une Proposition qui contredit un AC de la story n'est pas retenue (autre option, ou arrêt sur le motif 4), jamais une signature qui défait l'AC ; un arrêt sur une entrée laisse les entrées déjà signées avec leur signature et leur ligne de registre, et les entrées non décidées vides, listées au rapport avec le numéro du motif ; un Boss repris entre l'écriture de la ligne `D<n>` et celle de la Resolution remplit la Resolution d'après la ligne existante sans écrire de seconde ligne ; une RLOQ d'un document que le run n'a pas touché reçoit aucune réponse.
- AC-RLOQATW-8 : Given une RLOQ de l'épique en ATW, When une story du batch lancé la cite par sa clé ou que sa Proposition porte sur un fichier ou une boundary de ces stories, Then le Boss y répond comme à toute RLOQ ; sinon elle reste vide, va au rapport et ne compte pas comme un arrêt. En PMF, le filtre ne s'applique pas : le Boss répond à toute RLOQ pendante de l'épique ; Réf : Gap-RLOQATW-8.

Edge cases to test:

- A Gap with `- Rloq: true` follows the same path as an OQ: signature and register line.
- A request `boss all the way <target>`: the signature is still `lgtm (boss atw)`.
- An epic RLOQ cited only by a submitted story of the batch: outside the scope, it stays empty and goes to the `RLOQs` block.
- pmf, an epic RLOQ rated `touches-outside` with no motive: re-rated, line written, tddman launched.
- pmf, an epic RLOQ that no story cites: answered, signed `lgtm (boss atw)`, line written.
- pmf, an epic RLOQ under motive 1: Resolution empty, no tddman launch, `Stopped: motive 1` in the pmf report; the entries signed before it are in a `docs(<epic>)` commit.

## Dependencies

- Depends on: stop-list and decision-register (B2, delivered), atw-instructions (B3, delivered, commit 1111c42).
- Parallel: reintegration-steps (B4), same files, disjoint sections.
- Blocks: goal-trial (B5).

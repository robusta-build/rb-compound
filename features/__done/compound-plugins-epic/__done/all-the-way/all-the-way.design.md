---
lastUpdate: '2026-11-03'
feature: all-the-way
infix: ALLTHEWAY
status: IMPLEMENTED
statusDate: '2026-11-03'
commit: '82f9646'
sources: '[all-the-way.story.md](all-the-way.story.md), [all-the-way.brainstorm.md](all-the-way.brainstorm.md), [compound-plugins.epic.md](../../compound-plugins.epic.md)'
---
# Design: boss runs to submit by default, atw decides the ask entries


## Goal

`agents/boss.md` gets two modes on its existing pipeline: rloq by default, where a pending `ask` entry stops its story at design DRAFT, and atw (`boss atw <target>`, `boss all the way <target>`), where boss decides every `ask` entry itself, signs it, logs it, and goes to submit. `boss epic <epic>` is removed in favour of `boss <epic> [batch <Bn>]`, « jusqu'à / jusqu'au <step> » reads as `until <step>`, and `boss prepare` stays a separate command.

The deliverable is a prompt change, no program code: `agents/boss.md` is specified here; the other files follow the story's Documentation updates. Why: [story](all-the-way.story.md).

## Boundaries

### CLI API of agent `boss` — modified

Client code: Nicolas, or the main agent, from the project checkout.

Invocations:

```
boss [atw | all the way] <target> [<stop>]
boss prepare <feature> | <epic> [batch <Bn>]  [<stop>]

<target> ::= <feature>[, <feature>…] | <story path>
           | <epic> [batch <Bn>]               # a directory holding a *.epic.md, or its path
           | new story <name>
<stop>   ::= until <step> | jusqu'au <step> | jusqu'à la <step>
<step>   ::= story | brainstorm | design | code | submit     # land reads as submit
```

- The mode is read only right after `boss`. `all the way` elsewhere in the request is free text, not a mode. `rloq` is accepted anywhere and changes nothing, in both modes.
- No stop is read from free text: only `<stop>`, the `prepare` command, and the common stops below.
- `prepare` keeps its contract: existing target, story, brainstorm, design approved by boss unless an `ask` entry is pending, no code; combined with `<stop>`, the earlier stop wins. It is not a `<step>`.

Modes:

- rloq (default): a pending `ask` entry in the story, the brainstorm or the design stops its story at design DRAFT; the next agents assume its Proposition.
- atw: no `ask` entry stops a story; boss decides each one, see Writes.
- Common stops, in both modes, closed list: `<stop>`; tests red after two retries (`wip` commit); an agent BLOCKED; the Phase 5 check (every AC cited verbatim, `## Boundaries` not empty) still failing after one `designman update`; the lock between batches. A `storyman submit` that stops leaves its story where it stopped; the other stories of the batch go on, and the lock holds the next batch.
- Epic target: starts at the current batch; once every story of `Bn` is submitted, `Bn+1` runs like `Bn`; the run ends when the lock holds the next batch, when À faire has no batch left, or after `Bn` with `batch <Bn>`.

Refusals, read before Phase 1: nothing written, no branch switched, the reply gives the accepted form.

- `boss epic <epic> [batch <Bn>]` → `boss refused: "boss epic" is removed, run boss <epic> [batch <Bn>].`
- a request carrying both `prepare` and `atw` or `all the way` → `boss refused: atw does not apply to prepare, run boss prepare <x> or boss atw <x>.`
- a name that resolves both to a story and to a directory holding a `*.epic.md` → `boss refused: <name> is <story path> and <epic directory>, pass a path.`
- an unknown `<step>` → `boss refused: unknown step <step>, use story, brainstorm, design, code or submit.` (OQ-ALLTHEWAY-9)
- existing refusals unchanged: no name, an unknown name without `new`, two epics, `prepare` on an unknown target or with `new story`, an epic without batch, a wrong branch.

Writes, new in atw:

- In the empty Resolution of an `ask` entry of the story, the brainstorm or the design of a run's story:

  ```
  - Resolution: lgtm (boss atw)                     # the Proposition retained
  - Resolution: lgtm (boss atw) : <option, one line> # another option retained
  ```

  Generic grammar, stated in `open-question` without naming boss nor atw: `lgtm (<agent> <mode>)[ : <option>]`, written only by an agent whose mode the human named in the request. The short form `atw` is written even when the request says `all the way`.
- One line per decided entry in `decisions-and-questions.md`:

  ```
  - D<n> — atw <key> — <file> — retained: <option>. Set aside: <the Proposition, or the options not retained>. Confidence: high | medium | low.
  ```

- The design approval line in atw: `**Status:** APPROVED (<YYYY-MM-DD> — validated by boss atw)`.

Readers of the signature, unchanged:

- `bulker` (`isFilled` in `code/bulker/src/plan-refresh.ts` and `plan-resolve.ts`): any non-empty Resolution is filled, the entry stays out of the bulk.
- the integrators (storyman, designman): a filled Resolution is folded; the text after ` : ` is the answer.
- boss itself, in every later run: an atw signature is an answer, never a pending entry.

Output, the last message of the run:

```
boss atw compound-plugins-epic — batch B2 — epic/compound-plugins-epic
    - seo: SUBMITTED, commit 4f2a9c1
    - landing-page: wip 7c1d0e2, tests red after two retries
    - deploy: stopped at design DRAFT, design check: AC-DEPLOY-3

Hand-offs
    - seo — global CLAUDE.md: <text proposed by docman>.

Decided by boss atw, most impactful first
    - OQ-LANDING-3 — landing-page.design.md — Rust, Proposition set aside (TypeScript)
    - Gap-SEO-2 — seo.story.md — the Proposition
```

- The header names the mode when atw.
- A story stopped by a common stop names it: `stopped at design DRAFT, design check: <AC keys | Boundaries>`, `wip <sha>, tests red after two retries`, `BLOCKED: <agent>`, `submit stopped: <step lines>`.
- The `Decided by boss atw` block comes after Hand-offs; the `Ask entries` block of rloq keeps its format and lists only pending entries. Each block is omitted when empty.

Calls, APIs unchanged: storyman (`update <story> [avec brainstorm]`, `update <story> : <event>`, `submit`), bsman, designman (`<story>`, `update <story> : <event>`), tddman, codeman. Never bulkman nor `bulker`.

Guarantees:

- Without the mode word right after `boss`, boss never fills an `ask` Resolution.
- A filled Resolution is never rewritten, whoever filled it.
- `<epic>.epic.md` and its entries are never written by boss, atw included.
- In a design doc boss writes only its Status line, its `## Progress` block, `lgtm (boss)` and, in atw, the atw signature, each in an empty Resolution.
- Never push, never a worktree, stage by explicit path: unchanged.

## Technical Constraints

- boss is a subagent: it sees its prompt and the files only. boss reads `agents/boss.md` at launch: a boss run implementing this story keeps the old behaviour until it ends.
- No test harness reads a prompt: implement with codeman; the check is a reading of `agents/boss.md` against the R- below.
- The global `CLAUDE.md` (this repo's `CLAUDE.md`) is a hand-off of Nicolas: docman proposes its text at submit, boss reports it in Hand-offs. routine-split moves the slang and the Code Routine out of it: never coded at the same time.
- `open-question` and `relevant-oq` ship in the free plugin: their new rule names neither boss nor atw. The existing mentions of `boss` in them are free-agents-decoupling's scope.

## Requirements

Invocations and target:

- R-ALLTHEWAY-01: §Input and the frontmatter `description` follow the grammar of §Boundaries: `boss <feature>`, `boss <epic> [batch <Bn>]` and `boss new story <name>`, each with the `atw` / `all the way` prefix and the `<stop>` suffix; `boss prepare` is presented as a separate command run before boss, not as the nominal path. `boss epic` appears only in its refusal.
- R-ALLTHEWAY-02: §Phase 2 Target resolves a name to `features/**/<name>/<name>.story.md`, or to an epic: a directory `features/**/<name>/` holding a `*.epic.md`, as `storyman update <epic>` reads it; `__done/`, `__future/` and `__chore/` excluded; a path is read as is.
- R-ALLTHEWAY-03: the four new refusals of §Boundaries join the refusal list of §Phase 2 and the REJECT lines of §Input, with their reply.
- R-ALLTHEWAY-04: the mode is read only right after `boss`; `rloq` is ignored wherever it stands. The wording « takes the story all the way » of §Input is rewritten (« to submit »), so that no example of the prompt reads as atw.
- R-ALLTHEWAY-05: the "where to stop" list of §Input holds story, brainstorm, design, code and submit; `prepare` leaves it and stays a command whose stop combines with `<stop>`, the earlier wins. `jusqu'au <step>` and `jusqu'à la <step>` read as `until <step>`. The ACCEPT examples that deduce a stop from free text (« donne moi les OQs pertinentes du brainstorm ») are rewritten with an explicit `<stop>`.

Modes and stops:

- R-ALLTHEWAY-21: the CRITICAL rloq paragraph states both modes: rloq by default, a pending `ask` entry stops its story at design DRAFT; atw stops on no `ask` entry. « No word reverts it » is removed.
- R-ALLTHEWAY-22: the common stops of §Boundaries are listed once, in §Pipeline Overview, as a closed list valid in both modes; the CRITICAL paragraph on running to submit points to it.
- R-ALLTHEWAY-23: the stop rule of §Phase 2 and step 4 of §Phase 5 apply the pending-`ask` stop in rloq only; the failed Phase 5 check stops in both modes; in atw, step 5 approves with `validated by boss atw`.
- R-ALLTHEWAY-24: §Phase 7: a `storyman submit` that stops leaves its story there; the batch goes on with its other stories, and the lock holds the next batch.
- R-ALLTHEWAY-25: §Phase 2 Batches, `boss <epic>` replaces `boss epic <epic>`: once every story of `Bn` is submitted, `Bn+1` runs like `Bn`; the run ends on the lock, on an empty À faire, or after `Bn` with `batch <Bn>`.

atw decisions and trace:

- R-ALLTHEWAY-41: §Sorting Open Questions, in atw: each entry sorted `ask` with an empty Resolution gets the option boss judges best, the Proposition or another, read from the entry, its Rationale, its sources and the defaults of `relevant-oq`; signed `lgtm (boss atw)` or `lgtm (boss atw) : <option>`. `decide` and `nothing` keep `lgtm (boss)`.
- R-ALLTHEWAY-42: on a story created or resumed in atw, every pending `ask` entry of its story, brainstorm and design is decided before the story advances, not only the new ones.
- R-ALLTHEWAY-43: an atw signature goes to its owner before the next agent of the story starts: story and brainstorm through `storyman update <story> avec brainstorm`, design through `designman update <story> : fold the resolved entries`. Until folded, the prompts of the next agents name each retained option by key. A fold that changes a contract sends the design back to DRAFT, and Phase 5 approves it again.
- R-ALLTHEWAY-44: the routing rule of §Phase 2 (« a filled Resolution other than an agent signature ») counts an atw signature as an answer, in every run, atw or not: a later `boss <feature>` routes an unfolded atw signature to its owner and never stops on it.
- R-ALLTHEWAY-45: the entries born in a fold update are sorted and decided the same way, with one more owner update: two rounds per document and per phase, then the entries left signed fold on the owner's next pass and do not hold the approval (OQ-ALLTHEWAY-10).
- R-ALLTHEWAY-46: each decided entry gets its line in `decisions-and-questions.md`, in the format of §Boundaries, confidence on the high / medium / low scale the log already uses.
- R-ALLTHEWAY-47: the guarantee of §Sorting Open Questions on design-doc writes adds the atw signature; boss never writes a filled Resolution nor `<epic>.epic.md`.

Resume and report:

- R-ALLTHEWAY-61: §Phase 2 "Where each story stands" gets a row before the brainstorm rows: story ACTIVE with its design IMPLEMENTED (a story reopened by `storyman update`) → `designman update <story> : story reopened: <reason of its « réouverte » Décisions line>`, then Phase 5. boss reads the statuses only and compares no date.
- R-ALLTHEWAY-62: §Phase 8 adds the `Decided by boss atw` block of §Boundaries after Hand-offs, most impactful first, one line per entry: key, file, retained option, the Proposition when set aside; the header names the mode.
- R-ALLTHEWAY-63: §Phase 8 story lines name the common stop that ended a story, in the forms of §Boundaries.

## Acceptance Criteria

- AC-ALLTHEWAY-1 : Given une story existante sans entrée `ask` en attente, When Nicolas lance `boss <feature>` sans autre mot, Then boss enchaîne brainstorm, design approuvé, code, documentation et submit, sans s'arrêter avant le code.
- AC-ALLTHEWAY-2 : Given une story qui porte une entrée `ask` en attente, When Nicolas lance `boss <feature>`, Then la story va jusqu'à son design DRAFT en supposant la Proposition, ne passe pas au code, et le rapport liste l'entrée (clé, fichier, Proposition).
- AC-ALLTHEWAY-3 : Given un epic découpé en batches, When Nicolas lance `boss <epic>`, Then boss part du batch courant et enchaîne les batches, une story codée après l'autre, sous le verrou actuel entre batches ; `boss <epic> batch <Bn>` s'arrête après Bn ; `boss epic <epic>` n'existe plus, même en alias : boss n'écrit rien, ne change pas de branche et répond par la forme `boss <epic>`.
- AC-ALLTHEWAY-4 : Given des entrées `ask` en attente dans la cible, When Nicolas lance `boss all the way <cible>` ou `boss atw <cible>`, Then boss retient pour chacune l'option qu'il juge la meilleure, la Proposition ou une autre, signe `lgtm (boss atw)` quand il retient la Proposition et `lgtm (boss atw) : <option retenue>` sinon, les agents suivants partent de l'option retenue, puis boss approuve le design, code et soumet sans s'arrêter, et pour un epic enchaîne les batches.
- AC-ALLTHEWAY-5 : Given un run atw terminé, When Nicolas relit, Then chaque entrée tranchée par boss a sa ligne dans `decisions-and-questions.md` (clé, fichier, option retenue, confiance), le rapport les liste à part, les plus impactantes d'abord ; un `storyman update <feature> : <événement>` qui conteste un choix rouvre la story en ACTIVE, même SUBMITTED, et le prochain `boss <feature>` reprend de là.
- AC-ALLTHEWAY-6 : Given une demande avec `until <step>` ou « jusqu'à / jusqu'au <step> », avec ou sans atw, When boss l'exécute, Then il s'arrête à cette étape et à aucune autre ; sans ces formes, aucun arrêt n'est déduit du texte de la demande.
- AC-ALLTHEWAY-7 : Given les cas limites, When on les rejoue, Then sans le mot `atw` ou `all the way` dans la demande, boss ne tranche jamais une entrée `ask`, et une entrée signée `lgtm (boss atw)` par un run précédent compte comme répondue ; une Resolution déjà remplie par Nicolas n'est jamais réécrite ; `rloq` à côté de `atw` ne change rien ; atw ne contourne que les entrées `ask` : des tests rouges après deux reprises, un agent BLOCKED ou un design qui ne cite pas tous les AC ou n'a pas de Boundaries après une reprise arrêtent encore la story avant le code ou sur un commit `wip`, un `storyman submit` arrêté laisse sa story où il l'a laissée sans arrêter les autres stories du batch, et le verrou entre batches tient ; `boss prepare <x>` s'arrête toujours au design approuvé, sans code.

Edge cases to test:

- `boss epic <epic> batch B2` typed: refused, no branch switched, nothing written, the reply gives `boss <epic> batch B2`.
- A name that is both a story and an epic directory: refused, both paths named.
- `boss atw prepare <x>`: refused, nothing written.
- atw retains another option on a story entry: storyman folds it before bsman runs, and the bsman and designman prompts name the option.
- An entry signed `lgtm (boss atw) : <option>` by an earlier run, then `boss <feature>` without atw: routed to its owner, no stop, absent from the Ask entries block.
- A Resolution filled by Nicolas, met by an atw run: untouched, folded as a human answer.
- `boss atw x until design`: entries decided and folded, design left DRAFT, no approval, no code.
- A free-text request saying "all the way" or « donne-moi les OQ du brainstorm » without prefix nor `<stop>`: rloq, run to submit.
- An atw batch where one story ends on a `wip` commit and another on a stopped submit: the remaining stories are coded, the next batch is prepared, not coded.
- A SUBMITTED story whose atw choice is contested by `storyman update`: the next `boss <feature>` runs `designman update`, then Phase 5.

## Dependencies

- routine-split (B1) moves the Code Routine and the slang out of `CLAUDE.md`: never coded at the same time.
- boss-prepare, SUBMITTED on `epic/compound-plugins-epic`, not merged: this story amends its contract on the same branch, without blocking.

## Open Questions & Gaps

- OQ-ALLTHEWAY-9: An `until` with an unknown step (a typo, `until prepare`): refuse with the step list, or ignore it and run to submit?
- Proposition: refuse, nothing written; the reply lists the steps, and `until prepare` points to `boss prepare <x>`.
- Rationale: a mistyped stop ignored would code a feature Nicolas wanted stopped.
- Resolution: lgtm (designman)

- OQ-ALLTHEWAY-10: How many fold rounds before atw approves a design: two, leftovers folding later, or until no entry is born, with no bound?
- Proposition: two rounds per document and per phase; the entries signed after the second fold are folded on the owner's next pass and do not hold the approval.
- Rationale: bounds a fold that keeps raising entries, without adding the stop the story excludes.
- Resolution: lgtm (designman)

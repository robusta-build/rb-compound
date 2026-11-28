---
lastUpdate: '2026-11-03'
feature: boss-prepare
infix: BOSSPREPARE
status: IMPLEMENTED
statusDate: '2026-11-03'
commit: 'c414efe'
sources: '[boss-prepare.story.md](boss-prepare.story.md), [boss-prepare.brainstorm.md](boss-prepare.brainstorm.md), [compound-plugins.epic.md](../../compound-plugins.epic.md)'
---
# Design: boss prepare, rloq by default, batches run one after the other


## Goal

`boss prepare <feature|epic>` is the existing pipeline of `agents/boss.md` with its stop set after the design approval, before Phase 6. rloq becomes the default of every run, and the epic form works batch by batch: the batches epicman defined in `<epic>.epic.md`, coded one story after the other, the next batch starting once the previous one is SUBMITTED. boss leaves the bulk to Nicolas: it runs neither `bulkman` nor `bulker`.

The deliverable is a prompt change, no program code: `agents/boss.md` is specified here. The global `CLAUDE.md` Code Routine and the boss section of `README.md` follow the story's Documentation updates. Why: [story](boss-prepare.story.md).

## Boundaries

### CLI API of agent `boss` — modified

Client code: Nicolas, or the main agent, from the project checkout.

Invocations, new:

- `boss prepare <feature>` — the existing story resumed, then brainstorm and design; design APPROVED by boss unless an `ask` entry is pending; no code. One commit per stage.
- `boss prepare <epic> [batch <Bn>]` — the same for every story of the current batch, or of `Bn`, documents in parallel; no code. A "story à écrire" line of the batch is written by storyman first, the epic line being its source.
- `boss epic <epic> batch <Bn>` — `Bn` prepared, then coded and submitted if the lock allows it; the run stops after `Bn`, `boss epic <epic>` being the chaining form.

Invocations, existing, changed behaviour:

- `boss <feature>`, `boss epic <epic>`, `until <step>`, `boss new story <name>` (full run, outside prepare): rloq applies by default and no word reverts it; the word `rloq` stays accepted and changes nothing.
- `boss epic <epic>` — starts at the current batch and chains the next ones while the lock and the `ask` entries allow it.
- `prepare` combines with `until`: the earlier stop wins.

Refusals, nothing written, no branch switched:

- existing: no feature name, an unknown name without `new`, two epics, a wrong branch.
- `boss prepare` on an unknown story, epic or batch, or with `new story <name>`: prepare needs an existing target.
- an epic whose À faire carries no `Batch Bn`: `boss refused: no batch in <epic>.epic.md, run epicman <epic>.`
- a target whose stories are all SUBMITTED: `nothing to prepare`, no commit.

Output, the last message of the run:

```
boss prepare compound-plugins-epic — batch B1 — epic/compound-plugins-epic
    - compound-inventory: design APPROVED, commit 1a2b3c4
    - routine-split: stopped at design DRAFT, 1 ask
    - free-agents-decoupling: design APPROVED, commit 1a2b3c4

Hand-offs
    - routine-split — global CLAUDE.md: import the routine source files.

Ask entries, most impactful first
    - Gap-ROUTINESPLIT-2 — routine-split.design.md — <head line>
      Proposition: <one line>
```

- One line per story: step reached, last commit. A story blocked by the lock reads `prepared, not coded: <unfinished stories>`.
- Hand-offs come before the `ask` entries; the block is omitted when empty.
- The `ask` entries are those of the run; no bulk line.
- To continue, Nicolas answers in the `Resolution:` line of the document, or by key in the request, and runs the same request again; an answer written in the bulk counts once his own `bulkman resolve <epic>` has copied it.

Calls, APIs unchanged: storyman (`<slug> : <line>`, `update`, `update avec brainstorm`, `submit`), bsman, designman (`<story>`, `update <story> : <event>`), tddman, codeman.

Guarantees:

- reads `<epic>.epic.md`, never writes it; never chooses nor changes the content of a batch.
- never runs `bulkman` nor `bulker`, in any run; never writes the bulk; never pushes, never creates a worktree.
- writes in a design doc only its Status line, its `## Progress` block and `lgtm (boss)` in an empty Resolution; never a new entry, never a human answer.

## Technical Constraints

- boss is a subagent: it sees its prompt and the files, nothing of the session. An answer given in the session reaches it only if the launcher puts it in the prompt or in a `Resolution:` line.
- boss reads `agents/boss.md` at launch: a boss run implementing this story keeps the old behaviour until it ends.
- No test harness reads a prompt: implement with codeman; the check is a reading of `agents/boss.md` against the R- below.
- `bulkman` and `bulker` are unchanged and stay human actions: boss reads no bulk, so an answer left in the bulk is invisible to it until `bulkman resolve` copies it into the document.
- The global `CLAUDE.md` is a hand-off of Nicolas, and routine-split moves its Code Routine: the two stories are never coded at the same time.

## Requirements

Invocations and target:

- R-BOSSPREPARE-01: §Input and the frontmatter `description` list `boss prepare <feature>`, `boss prepare <epic> [batch <Bn>]` and `boss epic <epic> batch <Bn>`; `prepare` needs an existing target (a story, an epic, an epic's batch) and accepts no `new story <name>`; an unknown name is refused, nothing written.
- R-BOSSPREPARE-02: `prepare` is a stop point between Phase 5 and Phase 6 in the "where to stop" list of §Input and in §Pipeline Overview; boss.md carries no second pipeline.
- R-BOSSPREPARE-03: rloq is the default: the CRITICAL `rloq` paragraph, the stop rule of §Phase 2 and step 3 of §Phase 5 no longer depend on the word, and no word reverts it; an `ask` entry blocks coding until its Resolution is filled, `lgtm` taking the Proposition.
- R-BOSSPREPARE-04: the target and the batches are read before the branch switch of Phase 1: a refusal or a `nothing to prepare` switches no branch and writes no file.

Pipeline:

- R-BOSSPREPARE-21: on a story created or resumed, boss sorts every pending entry of the story before Phase 4, not only the new ones; the prompts to bsman and designman name the `ask` keys to assume.
- R-BOSSPREPARE-22: signing is unchanged: `lgtm (boss)` only in an empty Resolution of an entry sorted `decide` or `nothing`; an entry signed by its writer is left as is.
- R-BOSSPREPARE-23: Phase 5 approves only when no `ask` entry is pending in the story, the brainstorm or the design, every AC of the story appears in the design with its ID and its story text unchanged, and the design has a non-empty `## Boundaries`.
- R-BOSSPREPARE-24: a design failing the AC or Boundaries check gets one `designman update <story> : <AC keys> missing or rewritten, cite them verbatim or raise an ask Gap`; still failing, it stays DRAFT and the report names it.
- R-BOSSPREPARE-25: boss runs neither `bulkman` nor `bulker`, in any run; it reads the answers in the documents' `Resolution:` lines and those named by key in its prompt, and sends them to the owner's update as its event; an answer written in the bulk reaches boss only once Nicolas has run `bulkman resolve <epic>`; boss writes no Resolution for them.
- R-BOSSPREPARE-26: Phase 6 codes, one after the other in À faire order and on `epic/<epic>`, only the stories of the batch with no pending `ask` entry; the others stay at design DRAFT.

Batches:

- R-BOSSPREPARE-41: boss reads the batches as `storyman update <epic> [Bn]` does: the bullets under `Batch Bn` of À faire, a link giving the story path, a "story à écrire" line giving the slug at its head; `Hors batch` bullets are never prepared.
- R-BOSSPREPARE-42: the current batch is the first `Batch Bn` of À faire holding a story not SUBMITTED; SUBMITTED, LANDED and DONE count as submitted, as does a story already moved to Fait.
- R-BOSSPREPARE-43: a "story à écrire" line becomes `storyman <slug> : <line text>`, written in the epic directory, then prepared as any story.
- R-BOSSPREPARE-44: `Bn` is coded only when every story of the batches above it is SUBMITTED; otherwise it is prepared, not coded, even when named by `batch <Bn>`. A pending hand-off never blocks.
- R-BOSSPREPARE-45: `boss epic <epic>` with all of `Bn` SUBMITTED prepares `Bn+1`, codes it when no `ask` entry is pending, otherwise stops; a story of `Bn` left on a `wip` commit stops the chaining.
- R-BOSSPREPARE-46: retired on 2026-11-03, boss runs no bulkman (number not reused).

Report:

- R-BOSSPREPARE-61: §Phase 8 replaces its two formats with the one of §Boundaries: story lines, hand-offs, then the run's `ask` entries (key, file, Proposition) most impactful first.
- R-BOSSPREPARE-62: a hand-off is an action left to Nicolas, on a file outside the agents' reach (global `CLAUDE.md`, `settings.json`), read from the reports of the agents called in the run (storyman submit, tddman, codeman); older stories and the epic are not scanned.
- R-BOSSPREPARE-63: the French TODO line of §Phase 2 on `epic <epic>` is replaced by R-BOSSPREPARE-41 to 45.

## Acceptance Criteria

- AC-BOSSPREPARE-1 : Given une feature dont la story existe, When Nicolas lance `boss prepare <feature>`, Then son brainstorm et son design existent, aucun code n'est écrit, un doute trié `nothing` n'a laissé aucune entrée, chaque entrée `decide` est signée par l'agent qui l'a écrite et boss ne signe que celles que leur auteur a laissées vides, et le design est APPROVED par boss quand aucune entrée `ask` n'est en attente.
- AC-BOSSPREPARE-2 : Given une story créée ou reprise par prepare, When elle porte une entrée `ask`, Then cette entrée est triée avant le brainstorm, le brainstorm et le design partent de sa Proposition, et la story s'arrête au design DRAFT.
- AC-BOSSPREPARE-3 : Given la fin d'un `boss prepare`, When Nicolas lit le rapport, Then il y trouve les entrées `ask` du run (clé, fichier, Proposition), les plus impactantes d'abord ; boss n'a ni rassemblé ni résolu le bulk, `bulkman` et `bulkman resolve` restant des actions de Nicolas ; aucune autre étape ne reste à faire avant de trancher.
- AC-BOSSPREPARE-4 : Given des Resolutions remplies par Nicolas dans les documents, directement ou recopiées depuis le bulk par son propre `bulkman resolve`, When il relance boss sur la même cible, Then chaque réponse est intégrée par le propriétaire du document, un design dont le contrat change repasse par le design, et aucune question déjà tranchée n'est reposée, y compris une réponse donnée dans la session ou dans le prompt de boss ; si seule une partie des entrées `ask` de Bn est tranchée, les stories sans entrée `ask` en attente sont codées l'une après l'autre, les autres restent au design DRAFT, et Bn+1 ne part pas.
- AC-BOSSPREPARE-5 : Given un epic dont epicman a défini les batches, When boss a lancé le batch Bn, ses stories codées l'une après l'autre, et que toutes sont SUBMITTED, Then boss prépare Bn+1 et le lance sans Nicolas s'il n'a aucune entrée `ask` en attente, sinon il s'arrête sur un seul passage d'arbitrage ; un hand-off laissé à Nicolas par une story de Bn (`CLAUDE.md` global, `settings.json`) ne bloque pas Bn+1 et le rapport le nomme en premier ; une story de Bn non SUBMITTED (tests rouges, commit wip) empêche Bn+1 d'être codé, même nommé par `boss epic <epic> batch Bn+1` qui le prépare quand même, et le rapport nomme les stories inachevées.
- AC-BOSSPREPARE-6 : Given un design écrit pendant prepare, When boss s'apprête à l'approuver, Then il ne l'approuve que s'il cite chaque AC de la story sans le réécrire et trace ses Boundaries ; un AC abandonné ou réécrit devient une entrée `ask` et le design reste DRAFT.
- AC-BOSSPREPARE-7 : Given les cas limites de lecture des batches, When Nicolas lance `boss prepare <epic>`, Then un epic sans aucun « Batch Bn » dans À faire ne donne aucune écriture et un renvoi à `epicman <epic>` ; une cible dont toutes les stories sont SUBMITTED donne « rien à préparer » ; une story « Hors batch » n'est jamais préparée ; une ligne « story à écrire » sans fichier fait créer la story par storyman dans le dossier de l'epic, puis préparer comme en AC-BOSSPREPARE-1.

Edge cases to test:

- A batch partly arbitrated: the stories without a pending `ask` are coded, `Bn+1` does not start.
- A batch line whose story is already in Fait counts as SUBMITTED for the lock.
- An answer given only in boss's prompt, by key, is folded and never reappears in the report.
- A design that rewrites one AC stays DRAFT after one `designman update`, and the report names it.
- No run touches the bulk: no `bulkman`, no `bulker`, the bulk file unchanged.
- An answer written only in the bulk, not yet resolved by Nicolas, keeps its entry pending in the report.
- `boss prepare new story <name>` and `boss prepare <unknown name>` are refused, no branch switched, nothing written.

## Dependencies

- Depends on: routine-split (B1) must not be coded at the same time, both edit the Code Routine of the global `CLAUDE.md`.
- audit-coverage refines the success measure, no code dependency.


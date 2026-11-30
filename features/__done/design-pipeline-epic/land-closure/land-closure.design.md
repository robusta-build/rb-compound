---
lastUpdate: '2026-08-11'
feature: land-closure
infix: LANDCLOSURE
status: APPROVED
statusDate: '2026-08-12'
sources: '[land-closure.story.md](land-closure.story.md), [design-pipeline.epic.md](../design-pipeline.epic.md), [design-lifecycle.design.md](../design-lifecycle/design-lifecycle.design.md) and [design-progress.design.md](../design-progress/design-progress.design.md) — the two delivered bricks step 3 couples. No brainstorm, no bulk for this epic.'
---
# Design: `land` as the closing sequence of a feature

Status note: validated by Nicolas

## Progress — APPROVED 100%

```
      Requirements         ████████████████████  31/31  ✅
      Acceptance Criteria  ████████████████████  9/9    ✅
```

## Goal

`land` names an arrival state, LANDED, not one edit among five. The command is therefore the whole set of writes that bring a feature to that state, including the ones it delegates: documentation to `docman`, the epic and the registry to `epicman`, the story and two named exceptions to `storyman` itself.

This feature ships no code. What it creates are prompt contracts — a frontmatter line, an agent section, two sub-agent invocations, a report shape — and this document specifies those, not the prose that will carry them. The why lives in the story.

## Ubiquitous Language

Terms are those of `ubiquitous-language.md`, next to the repo README.

- land — the entry reads today "the step that condenses a validated story into its durable record" (`ubiquitous-language.md:49`). That is the model this feature replaces: land is the arrival state and the set of writes reaching it, condensation being one of them. The story's Documentation updates already schedules the rewrite, so no Gap is needed here.
- step — used unchanged, and it is the term that makes delegation legal: a step has an owner, an edit has a target. The documentation step stays `docman`'s, the epic step stays `epicman`'s. Land calls them; no step changes owner, and no two documents claim the same step.
- write, edit — land's own writes are `<feature>.story.md`, plus two named exceptions: the `ROADMAP.md` item removal (2026-07-31) and the one status line of the design doc. Everything else is written inside the callee's own scope.
- main agent — used as `design-lifecycle` defines it, the non-delegated agent running the session. Its glossary addition is already pending as `Gap-DESIGNSTATE-1` in that feature's design doc; this document does not restate it.
- Status, DRAFT, APPROVED, IMPLEMENTED, LANDED — used exactly as `design-lifecycle` and `storyman` define them. This feature changes who writes IMPLEMENTED and when, never the ladder or the line grammar.

## Interfaces

The contracts here are lines of a markdown prompt file and the invocation strings that cross a sub-agent boundary. Two properties make them contracts rather than prose: the callee reads nothing but its invocation string, and the caller learns nothing back but prose and the files on disk.

### `agents/storyman.md` — frontmatter

- `tools:` becomes `Read, Write, Glob, Grep, Bash, Task`. One token added to the existing allowlist; no other frontmatter field changes.
- `description` stays a three-mode description — this feature adds no fourth mode — but its land clause no longer holds. It currently reads "land (condenser une story implémentée et validée en dossier durable : Livré R-/AC-, Décisions, purge des OQ résolues, vérification que la doc listée en Documentation updates est livrée, Status LANDED)": every item there survives, yet the clause names only the condensation and the check, which is exactly the model being replaced. It names the sequence and its two delegations instead.
- The trailing "N'écrit qu'un seul fichier : `<feature>.story.md`" is already imprecise today — the `ROADMAP.md` easing of 2026-07-31 is not in it. It states the file and its named exceptions.
- The third `<example>` block of the description carries the same stale summary in its assistant line ("Je lance storyman en mode land : Livré (R-/AC- du design doc), Décisions, purge des OQ résolues, Status LANDED"). The description is the routing surface a harness reads to decide when to launch the agent, so an example that describes the old model teaches the wrong trigger; it is rewritten with the clause.

### `agents/storyman.md` — §Règles d'or

- Rule 2 ("NE JAMAIS appeler d'autres agents. Tu travailles seul (pas d'outil Task)") is the line that would contradict the frontmatter. It becomes a bounded permission: in mode land, storyman calls `docman` and `epicman`, and no other agent; modes refine and fix stay solitary.
- Rule 4 gains the second named exception, the design doc's status line, on the pattern rule 4 already uses for `ROADMAP.md`.

### `agents/storyman.md` — §land as a contract

What the section must say, in this order:

1. The arrival state, and the entry condition: the implementation has landed, read as a commit on the feature directory. Not landed, or not validated by the user → the existing refusal stands verbatim ("en attente de validation utilisateur — rien landé"), nothing written.
2. The six steps in order, each naming its owner and whether storyman writes or delegates.
3. Per delegated step: the invocation, and what counts as its outcome — the input and output contracts below.
4. The stop rule and the report.
5. The single-file rule reaffirmed with its two named exceptions.

What it must not say: how `docman` writes documentation, what a plan bullet means, the `docs(<feature>)` message format, epicman's Fait / À faire structure, the roadmap skill's `done` mode format. Those live in `agents/docman.md`, `agents/epicman.md` and `skills/roadmap/SKILL.md`. A callee's spec copied into the caller diverges at the first update of the callee, and the caller is the copy that nobody thinks to update. `agents/boss.md` is the precedent for the right density: three to six lines per delegated phase, the invocation shown, the rest pointed at.

Two lines of §land as it exists today are absorbed rather than kept. Point 4 ends on a question to the human ("documentation non livrée : <lieux> — lancer docman ?") and point 5 on a note to the human ("design doc resté APPROVED : <chemin> — statut non avancé"). Both become the doing: the call, and the flip. The checks themselves survive intact — they are how each step recognises its own completion.

### storyman → docman: the call as an interface

Input contract. The prompt is the only channel: `docman` runs in its own context window, sees nothing of storyman's conversation, and returns prose.

- Invocation: `docman <path>/<feature>.story.md`. Docman's input contract accepts a feature name, a story path or a folder; the story path is the most precise of the three and is the first file it reads.
- Nothing else travels. Docman reads the `## Documentation updates` plan, the design doc and the epic on its own. Land does not restate the plan's bullets in the prompt — a restated plan is a second copy of the story that diverges from it, and land has just read the story anyway.
- What land never passes: instructions on how to document, a request to commit (docman never commits), the `check` mode, or a doc location absent from the story's plan. A location land believes is missing goes in the report as a `storyman refine` suggestion, exactly as docman's own report does.

Output contract — what counts as success, refusal, and silent failure.

- Success is read on the artefacts, not on the report: the plan bullets now read in the past tense (`changed`, `created`), and `git log` on the doc paths confirms when a bullet is ambiguous. This is the check §land point 4 already performs. Report says one thing and the files another → the files win.
- A plan item skipped and stated as skipped, or a plan flagged as self-derived, is not a failure and does not stop the sequence; both go in the report. A plan bullet still imperative after the call is a failure: the sequence stops there, before the status flip, because the bar for IMPLEMENTED includes the documentation.
- Silent failure — prose returned, no file changed — is the failure mode a prompt-borne call cannot prevent. The artefact check above is what catches it, and it is the reason the check is not optional.

### storyman → epicman: the call as an interface

- Precondition: an `*.epic.md` in a parent folder under `features/`. None → the step is not applicable. A non-applicable step is not a refusal: the sequence continues.
- Invocation: `epicman update <epic> : <événement>`. The event line is the whole argument, and epicman refuses an implementation not validated by the user, so it states the validation, then the feature landed, the commit sha, and the structuring decisions taken during implementation — which land reads from the Décisions it has just written into the story. This matches epicman's own §Contrat avec les agents de code, which expects exactly those three items from its callers.
- What land never passes and never writes: `.epic.md` and `business-rules.md` are epicman's. A Business Rule validated during the story travels as the text of its filled `Resolution:` inside the event.
- Output contract: success is a dated bullet naming the feature in the epic's Fait. Refusal is epicman's own sentence, "en attente de validation utilisateur — rien journalisé" — a refusal to report, never an error to retry with a reworded event.

### The design doc status line

- One edit on one line: `**Status:** IMPLEMENTED (YYYY-MM-DD, commit abc1234)`, state token first and alone, everything else inside the parenthesis. The grammar stays owned by `agents/designman.md` §Propriété du statut and is not restated in §land.
- The `## Progress` block is deleted in the same edit, every row being closed by then — the coupling delivered by `design-progress`, which is precisely what gets forgotten when it lives nowhere but in a routine step.
- Preconditions, read on the file itself: the first `**Status:**` reads APPROVED, and the documentation step has delivered. Already IMPLEMENTED → the step has run, nothing is written. DRAFT → stop: a DRAFT means contracts changed and the cycle restarted, and landing over it would attest a document nobody approved.
- `agents/designman.md` §Propriété du statut names land as the writer of the IMPLEMENTED rung. Designman's own line, "Tu n'écris jamais APPROVED, jamais IMPLEMENTED", stays true verbatim under any resolution of `Gap-LANDCLOSURE-1` — designman is not the writer either way.
- Narrow-easing pattern, third occurrence: `storyman` → `ROADMAP.md` (2026-07-31), `epicman` → `business-rules.md` (2026-07-18), and now `storyman` → one line of one design doc. A single named file, a single named reason, written into the agent's own rules.

### The writes that bring the story to LANDED

Named as writes, since the step cannot name itself:

- the delivered `R-` and `AC-` of the design doc condensed into Livré, verbatim, one line each;
- Décisions, dated, with every entry whose `Resolution:` is filled folded in and the entry deleted;
- delivered doc bullets rewritten in the past tense, which is also the artefact the previous step is verified on;
- Contexte & objectif condensed, `**Status :** LANDED (YYYY-MM-DD, commit abc1234)`;
- the delivered item removed from `ROADMAP.md` through the roadmap skill in `done` mode, land staying its single owner.

The landed template of §Sortie is unchanged.

### The report as an output contract

One line per step, in sequence order, each naming the step, what was written or which agent was called, and exactly one outcome among `done`, `already done`, `not applicable`, `stopped`. Steps after a stop read `not done` and are named, not summarised as "the rest". No table (§Large tables of the global `CLAUDE.md`). The last line is the proposed closing commit message, never executed.

```
land <feature> — stopped at step 2 of 6
1. implementation landed   done (commit 916ab7d)
2. docman                  stopped: README.md plan bullet still imperative
3. design doc IMPLEMENTED  not done
4. story LANDED            not done
5. epicman update          not done
6. commit proposal         not done
```

The fixed outcome vocabulary is the point: a human and an LLM reading the same run must agree on whether step 5 ran. "Nothing to do for the epic" and "no epic here" are the same sentence in free prose and two different states in this list.

### Idempotence: what each step needs to be safe to relaunch

There is no memory between runs. Every step recognises its own completion from a durable artefact, and skips rather than repeats:

1. implementation landed — `git log -1 -- features/<feature>/`. Read-only, always safe.
2. docman — the plan bullets' tense. Every bullet in the past → the step has run, docman is not launched at all. At least one imperative → call.
3. status flip — the first `**Status:**` token of the design doc: IMPLEMENTED means done, APPROVED means flip, DRAFT means stop.
4. story LANDED — the story's own `**Status :**`. Already LANDED → the condensation has run and must not run twice over a story whose Definition of done is already gone; land still re-checks the doc bullets and the roadmap item, both idempotent, and reports "already done".
5. epicman update — a dated bullet naming the feature in the epic's Fait. This recognition happens in land, before the call: `epicman update` is surgical but not idempotent by itself, and a second call appends a second Fait bullet.
6. commit proposal — output only, no write.

Nothing in the sequence is destructive and nothing is undone on a stop, so relaunching after fixing the blocker is the normal way to finish a run.

## Technical Constraints

- These are markdown prompt files read by an LLM. No hook, no schema, no CI makes a step run. A six-step sequence carried by a prompt will skip a step sometimes, and that is an accepted failure mode, not a defect to design away. What the design does about it: the report names every step and its outcome, so a skipped step is visible in the turn where it was skipped; nothing is destructive, so a relaunch fixes it; and `nxt` group 1 keeps reading the same artefacts it reads today — doc still due, design doc APPROVED with commits in the directory, IMPLEMENTED with an ACTIVE story — so an unclosed state resurfaces on the next `nxt` whatever the report claimed. The sequence empties those states; it is not the detector of its own failures.
- Sub-agent isolation: the invocation string is the only channel. The callee has its own context window, no access to the caller's conversation, and returns prose that no schema validates. Everything the callee needs travels in that string; everything land learns back is that prose or the files on disk — hence artefact checks rather than trust.
- Nesting: land is a sub-agent that launches sub-agents, two levels where only `boss` goes deeper today. Depth costs nothing structurally; what it costs is land's own context, which is the second reason §land points at the callees' files instead of restating their specs.
- `tools:` is an allowlist, and `Task` grants the ability to launch any agent. Nothing in the harness restricts which agent storyman may call — the restriction is prose in §Règles d'or, and it holds exactly as far as the prompt is followed. Naming the two allowed callees explicitly is the only enforcement available.
- `agents/storyman.md` carries no `Skill` tool and loads skills by reading their `SKILL.md` (as §Intégration depuis un bulk already does). This feature adds `Task` only and does not change that.
- No commit is executed in any branch of the sequence. The global `CLAUDE.md` forbids implicit commits, and both callees already stop at proposing one.
- Language split: `agents/storyman.md` is French and stays French, `CLAUDE.md` is English. The tokens APPROVED, IMPLEMENTED, LANDED stay uppercase English in both.

## Requirements

No BR is cited: `business-rules.md` is bootstrapped empty and holds no validated rule to date. Each requirement names the file that carries it.

- R-LANDCLOSURE-01: `tools:` of `agents/storyman.md` reads `Read, Write, Glob, Grep, Bash, Task` — one token added, no other frontmatter field touched — `agents/storyman.md`.
- R-LANDCLOSURE-02: the `description` still announces three modes and no fourth, its land clause names the sequence and its two delegations instead of the condensation alone, and its single-file claim names its exceptions — `agents/storyman.md`.
- R-LANDCLOSURE-03: the land `<example>` block of the description is rewritten with the clause, the description being the routing surface and not commentary — `agents/storyman.md`.
- R-LANDCLOSURE-04: rule 2 of §Règles d'or becomes a bounded permission — `docman` and `epicman`, in mode land only, no other agent; refine and fix stay solitary — `agents/storyman.md`.
- R-LANDCLOSURE-05: rule 4 carries the second named exception, the design doc's status line, on the pattern already used for `ROADMAP.md` — `agents/storyman.md`.
- R-LANDCLOSURE-06: §land states the arrival state, the six ordered steps with their owner, the delegated contracts, the stop rule, the report, and the reaffirmed single-file rule, in that order — `agents/storyman.md`.
- R-LANDCLOSURE-07: §land never restates a callee's procedure — docman's spec stays in `agents/docman.md`, epicman's in `agents/epicman.md`, the roadmap format in `skills/roadmap/SKILL.md` — `agents/storyman.md`.
- R-LANDCLOSURE-08: the entry condition is unchanged — a commit on the feature directory, and the existing refusal verbatim when the implementation is not landed or not validated, nothing written — `agents/storyman.md`.
- R-LANDCLOSURE-09: the two lines of §land that today hand the work back to the human, the docman question of point 4 and the status note of point 5, become the call and the flip; their checks survive as completion signals — `agents/storyman.md`.
- R-LANDCLOSURE-21: `docman` is invoked with the story path and nothing more — no restated plan, no writing instructions, no commit request, no `check` mode — `agents/storyman.md`.
- R-LANDCLOSURE-22: the documentation step's outcome is read on the artefacts — bullet tense, `git log` on the doc paths — never on the returned prose alone — `agents/storyman.md`.
- R-LANDCLOSURE-23: a skipped plan item or a self-derived plan is reported and does not stop the run; a plan bullet still imperative stops it before the status flip — `agents/storyman.md`.
- R-LANDCLOSURE-24: `epicman update <epic> : <événement>` carries the user validation, the feature, the commit and the structuring decisions read from the story's Décisions; land writes neither `.epic.md` nor `business-rules.md`, and a validated BR travels inside the event — `agents/storyman.md`.
- R-LANDCLOSURE-25: no epic in a parent folder → the step is not applicable, which is neither a refusal nor an error, and the sequence continues — `agents/storyman.md`.
- R-LANDCLOSURE-26: the status flip is one edit on one line, `IMPLEMENTED (date, commit)` with the token first and alone, deleting the `## Progress` block in the same edit; the line grammar stays owned by `agents/designman.md` and is not copied — `agents/storyman.md`.
- R-LANDCLOSURE-27: the flip runs only after the documentation step has delivered and only on a first `**Status:**` reading APPROVED; IMPLEMENTED means the step has run, DRAFT stops the sequence — `agents/storyman.md`.
- R-LANDCLOSURE-28: §Propriété du statut names land as the writer of the IMPLEMENTED rung, on the narrow-easing pattern it already cites, and designman's own "never APPROVED, never IMPLEMENTED" line stays untouched — `agents/designman.md`, and see `Gap-LANDCLOSURE-1` for the fate of the main agent's own mention.
- R-LANDCLOSURE-29: the LANDED step is named as writes — Livré verbatim, dated Décisions with resolved entries folded and purged, delivered doc bullets in the past tense, `Status : LANDED (date, commit)`, and the roadmap item removed through the roadmap skill in `done` mode — `agents/storyman.md`.
- R-LANDCLOSURE-30: the sequence ends on a proposed closing commit message and executes no commit, in any branch of the run — `agents/storyman.md`.
- R-LANDCLOSURE-41: the report carries one line per step in sequence order, each with the step, what was written or which agent was called, and one outcome among `done`, `already done`, `not applicable`, `stopped`; steps left after a stop are named individually — `agents/storyman.md`.
- R-LANDCLOSURE-42: the run stops at the first step that refuses, undoes nothing already written, and names the step reached — `agents/storyman.md`.
- R-LANDCLOSURE-43: every step recognises its own completion from a durable artefact — commit log, bullet tense, design doc status token, story status, dated Fait bullet — and never from the memory of a previous run — `agents/storyman.md`.
- R-LANDCLOSURE-44: recognition happens before the call, not inside it: `docman` is launched only when a plan bullet is still imperative, `epicman` only when the epic's Fait carries no dated bullet for the feature, a second `epicman update` appending a second bullet — `agents/storyman.md`.
- R-LANDCLOSURE-61: §Code Routine stops presenting the closure as five independent actions to chain from memory: it is one invocation, pointing at `agents/storyman.md` §land for the sequence — `CLAUDE.md`.
- R-LANDCLOSURE-62: the documentation step precedes the status flip, reversing the current order of steps 7 and 8, the bar for IMPLEMENTED including the documentation — `CLAUDE.md`.
- R-LANDCLOSURE-63: step 6b is unchanged and stays the main agent's — the Progress block is refreshed while the implementation runs, before land exists as an option — `CLAUDE.md`.
- R-LANDCLOSURE-64: §nxt behavior group 1 is unchanged, signals and wording alike — the sequence empties those states, it does not redefine them — `CLAUDE.md`.
- R-LANDCLOSURE-81: no edit — `agents/docman.md` and `agents/epicman.md` keep their scope and gain no mode: they are called, not absorbed.
- R-LANDCLOSURE-82: no edit — `agents/boss.md` keeps its Phase 6 and 7 as they are; wiring boss on the sequence is out of this story, and its Phase 4 nesting stays the precedent this design cites.
- R-LANDCLOSURE-83: no edit — `commands/archive.md`: landed and archived are two different moments, and `/archive` stays outside the sequence as the idempotent net it is.
- R-LANDCLOSURE-84: `ubiquitous-language.md` and `README.md` are changed by `docman` from the story's Documentation updates plan, never by the implementer of this feature.

## Acceptance Criteria

Cast, unchanged from `design-lifecycle` and `design-progress`: Arabica implements, Moka designs, Ristretto runs `nxt`, Lungo lands, Kopi keeps the roadmap.

- AC-LANDCLOSURE-01: Given Lungo lands a feature whose documentation is still due, when the sequence runs, then `docman` is called before the design doc's status line is touched, and the flip happens only once the plan bullets read in the past tense.
- AC-LANDCLOSURE-02: Given a feature directory carrying no commit, when Lungo starts the sequence, then it refuses before writing anything and the report names the refusal rather than the steps.
- AC-LANDCLOSURE-03: Given `docman` returns a report claiming two documents updated while a plan bullet is still imperative, when land checks, then it stops at that step, leaves the design doc APPROVED, and names steps 3 to 6 as not done.
- AC-LANDCLOSURE-04: Given a run stopped at step 2 and relaunched an hour later, when it runs again, then no story section is condensed twice, no second Fait bullet appears in the epic, and each completed step reports "already done".
- AC-LANDCLOSURE-05: Given a feature belonging to no epic, when the sequence reaches the epic step, then it reports "not applicable" and continues to the commit proposal instead of stopping.
- AC-LANDCLOSURE-06: Given a run that silently skipped the status flip, when Ristretto runs `nxt` afterwards, then group 1 still surfaces the feature — an APPROVED design doc whose directory carries commits — the report not being the only safety net.
- AC-LANDCLOSURE-07: Given Moka reads §land after the change, when she looks for how `docman` writes a README section, then she finds only the invocation and the expected outcome, and a pointer to `agents/docman.md`.
- AC-LANDCLOSURE-08: Given a complete run, when it ends, then no commit was executed, one closing commit message is proposed, and the design doc carries `IMPLEMENTED (date, commit)` with no `## Progress` block left.
- AC-LANDCLOSURE-09: Given Kopi greps the delivered item in `ROADMAP.md` after a complete run, when the sweep runs, then the item has left the file and land was its single remover.

## Dependencies

- Depends on: `design-lifecycle` (the IMPLEMENTED rung and the status line grammar) and `design-progress` (the block deleted in the same edit) — both delivered, so the dependency is lifted; this sequence is what makes their coupling actually run.
- Blocks: wiring `boss` on the sequence, deliberately left to its own story.

## Open Questions & Gaps

- Gap-LANDCLOSURE-1: two different bars would attest the same token. The main agent writes IMPLEMENTED at step 7 of the Code Routine as soon as the code is committed, while land writes it only once the documentation is delivered — same word, two meanings depending on who wrote it, and nothing in the file says which one a reader is holding.
- Proposition: one writer. The main agent stops writing IMPLEMENTED and runs land instead, so the token attests a single bar — code committed and documentation delivered.
- Rationale: a state token whose meaning depends on its author is not greppable, and `nxt` group 1 reads it precisely to decide whether a feature still needs a human; against it, the main agent loses the ability to mark a commit as implemented without closing anything else. Files touched by each path — single writer: `CLAUDE.md` §Code Routine step 7 loses its flip and hands the closure to land (already required by R-LANDCLOSURE-61 and R-LANDCLOSURE-62), `agents/designman.md` §Propriété du statut names land alone, `agents/storyman.md` §land carries the bar, and `agents/boss.md` Phase 7 stays the one remaining second writer since wiring boss is out of this story — a residue to state where the ladder is described rather than to leave implicit. Two bars: `agents/designman.md` §Propriété du statut names both writers and which bar each attests, `CLAUDE.md` step 7 keeps its flip and labels it the weaker one, `agents/storyman.md` §land states that it may overwrite a token written under that weaker bar; three files carry more lines, and the token stays ambiguous by design.
- Resolution: "The main agent writes IMPLEMENTED at step 7 of the Code Routine as soon as the code is committed" -> this is an error for the main agent. It should not commit before it's implemented.

---
lastUpdate: '2026-11-28'
feature: atw-instructions
infix: ATWINSTRUCTIONS
status: IMPLEMENTED
statusDate: '2026-11-28'
commit: '1111c42'
sources: '[story](./atw-instructions.story.md), [brainstorm](./atw-instructions.brainstorm.md), [epic](../harness.epic.md)'
---
# Design: separate ATW instruction and the mode passed to the sub-agents

Status note: validated by boss atw

## Goal

In ATW the Boss reads `skills/boss-method/references/atw.md` before Phase 1 and follows it over `SKILL.md`. Every launch of storyman, bsman, designman and tddman starts with the line `Mode: atw`, and each of them then ends with `Status: <status>` as line 1 of its final message, never with a question. Text only: no code, no hook. Why: [story](./atw-instructions.story.md).

## Boundaries

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: the skills of the plugin. The dotted arrow is future (B7, B8).

  skill `boss-method`
  [modified: SKILL.md, references/atw.md (new)]
      │
      │ library (prompt line 1 `Mode: atw`,
      │ reads line 1 `Status:` of the final message)
      ↓
  skills `storyman-method`, `bsman-method`,
  `designman-method`, `tddman-method`
  [modified: section `## ATW mode`]
      ·
      · reads line 1 of the final message
      ·
  package `internal/harness` in module `go`  [future: atw-stop-hook]
```

No arrow from the four methods to `boss-method`: they repeat the four status words and read no file of `boss-method`, so no loop between the Boss's skill and the methods it launches; the drift test of B7 reads the five files. `references/stop-list.md` and `references/decision-register.md` are internal files of `boss-method`, cited by `atw.md` by path.

### library API of skill `boss-method` — modified

Client code: the Boss in an ATW or pmf run; later the `SubagentStop` hook (line 1 only).

Types, the first one unchanged from the epic:

```ts
type Status = "DONE" | "DONE_WITH_CONCERNS" | "NEEDS_CONTEXT" | "BLOCKED"
type Key // `Gap-<INFIX>-<n>` | `OQ-<INFIX>-<n>`, grammar of `open-question`

// Prompt sent to storyman, bsman, designman or tddman in ATW
type AtwPrompt = {
  line1: "Mode: atw";
  rest: string; // the launch as SKILL.md writes it today, from line 2
};

// Final message of one of the four, launched with `Mode: atw`
type AtwFinalMessage = {
  line1: `Status: ${Status}`;
  line2?: `Concerns: ${Key}, ${Key}`; // DONE_WITH_CONCERNS with at least one key only
  body: string; // what is missing, the cause, or the reservation
};
```

`references/atw.md` (new), English, one page, seven `##` sections in this order. Their names are fixed: rloq-atw rewrites §Decision protocol, atw-state-file (B6) replaces §Launching a sub-agent.

- Scope and precedence — read with Read on `boss atw` or `boss all the way`, right after the mode word is read, before Phase 1; it wins over `SKILL.md` where both differ; mode word rules unchanged (`SKILL.md`, `all-the-way` stays a target); never read on `boss prepare`, `boss roadmap` or an rloq run; in pmf, §Launching a sub-agent and §Sub-agent contract only.
- Stop list — the path `references/stop-list.md`, read before the first stop decision. No label of the seven motives is copied. A stop the Boss cannot number 1 to 7 is not a stop: it decides and logs.
- Decision protocol — by citation: `SKILL.md` §Sorting Open Questions for the `RLOQ, atw` line, `references/decision-register.md` for the `D<n>` line written before the Resolution and its three costs; a `touches-outside` cost goes to §Stop list.
- Mandatory updates — run without asking, before the next agent of the story: `rb-compound:storyman update <story> with brainstorm` (or without brainstorm), `rb-compound:designman update <story> : fold the resolved entries`, the Phase 5 fold before approval, one `D<n>` line per decision. The reintegration step is named, defined by reintegration-steps.
- Forbidden questions — each named with the action that replaces it: "Should I continue?" (« est-ce que je continue ? ») → continue; a progress summary → none, continue; "Should I update the story?" (« est-ce que je mets à jour la story ? ») → run the update. Any other question to the human outside a motive: decide, log, go on.
- Launching a sub-agent — `Mode: atw` is line 1 of every prompt to storyman, bsman, designman, tddman: create, update, submit, relaunch alike. Never to codeman, epicman, docman, archiman.
- Sub-agent contract — the four statuses, the two lines of `AtwFinalMessage`, the Boss's reading below, the relaunch bound.

The Boss's reading of a final message, written in §Sub-agent contract:

- Line 1 is read first. A value outside the four, or a missing `Status:` line from an agent launched with `Mode: atw`, reads BLOCKED.
- DONE — the Boss still sorts the documents the agent wrote (`SKILL.md` §Sorting Open Questions) and decides any pending `Rloq: true` entry: the status alone is never trusted.
- DONE_WITH_CONCERNS — each key of `Concerns:` is decided by §Decision protocol. Without a `Concerns:` line, the reservation becomes a keyless `atw` line of the register; no stop.
- NEEDS_CONTEXT — the Boss answers from the story, the epic, the code or the register and relaunches with the answer in the prompt, or ties it to a motive 1 to 7 and stops.
- BLOCKED — the Boss removes the cause (for tddman facing a signature that cannot hold: `rb-compound:designman update <story> : <cause>`, then the relaunch), or ties it to a motive and stops.
- Bound: at most two relaunches per agent, per Phase and per story, counting relaunches after NEEDS_CONTEXT, BLOCKED or a status outside the four; a third need stops the run on motive 7. In pmf, that stop is pmf's own: a `wip` commit, the run stops. pmf implies ATW: tddman has one contract, the same bound in both modes. `stop-list.md` is unchanged.
- A result with no `Status:` line from an agent whose prompt lacked `Mode: atw`: a launch defect, read as a normal-mode result (documents sorted, RLOQs decided), not counted as a relaunch, not a stop; the next launches carry the line.
- A question returned by codeman, epicman or docman reads NEEDS_CONTEXT, same handling; never relayed to the human.

`SKILL.md`, three places, nothing else (§Sorting Open Questions and Phases 4-5 belong to rloq-atw and reintegration-steps):

- The `atw` bullet of the mode list: the run reads `references/atw.md` first, which wins over this file where both differ.
- §References: `references/atw.md` read with Read in an ATW run, right after the mode word, before Phase 1. The sentence citing `references/stop-list.md` stays.
- §pmf step 3: the tddman launch gets `Mode: atw` as line 1, the current template from line 2; its result is read as `references/atw.md` §Sub-agent contract says, nothing else of `atw.md` applies in pmf.

Errors and guarantees:

- The four status words are written once in `boss-method`, in §Sub-agent contract of `atw.md`; `SKILL.md` carries none of them.
- Without `Mode: atw` nothing changes: the rloq path of `SKILL.md`, the Phase 6 template and the reports keep their text.
- `atw.md` carries no label of `stop-list.md`, the same rule `TestStopListFileMatchesConstants` checks on `SKILL.md`.

### library API of skills `storyman-method`, `bsman-method`, `designman-method`, `tddman-method` — modified

Client code: the Boss, which launches them; the agent itself, which reads its own method.

Each method gets `## ATW mode`, placed before its first `##` section, after the opening paragraphs. Same core text in the four:

- It applies only when line 1 of the prompt is exactly `Mode: atw`; otherwise the method runs unchanged.
- The final message starts with `Status: <one of DONE, DONE_WITH_CONCERNS, NEEDS_CONTEXT, BLOCKED>` on line 1: no blank line, no emphasis, nothing after the word.
- DONE: the work is done; entries sorted `decide` (`Rloq: false`, signed by the agent) do not change it.
- DONE_WITH_CONCERNS: the work is done and the run wrote at least one `Rloq: true` entry, as usual with its Proposition; line 2 is `Concerns: <key>, <key>`. A reservation that is not an entry: no `Concerns:` line, the reservation in one line of the body. `Concerns:` lists keys only, never empty.
- NEEDS_CONTEXT: the body names what is missing. BLOCKED: the body names the cause.
- No question to the human, no "Ready to…?", no wait for an answer. The section wins over the sentences of the method that return a question.

Then one line per agent naming those sentences and the status they become:

- storyman: a submit that stops (§Stop, report) → BLOCKED, the step lines as cause; the refusal "awaiting user validation" → NEEDS_CONTEXT.
- bsman: Golden Rule 2, nothing to brainstorm → NEEDS_CONTEXT.
- designman: a story without Infix → NEEDS_CONTEXT naming the `rb-compound:storyman update` to run; a story without AC → DONE, the update named in the body.
- tddman: §Asking Questions and §When Testing First Is Problematic → NEEDS_CONTEXT with the missing information; a signature that cannot hold (§Boundaries) → BLOCKED, the Gap in the body in the `open-question` format; tests still red, or the "stop and discuss" of §Error Handling → BLOCKED; §Completion Workflow ends at the report, without "Ready to review?" nor wait → DONE.

Guarantees: the methods keep their entry writing unchanged (`open-question`, `relevant-oq`); the sentences « pour l'humain » stay, rewritten by rloq-atw.

## Technical Constraints

- The prompt is the only channel of the mode until atw-state-file (B6): no environment variable, no file.
- Exact strings, for the hooks of B7 and B8: line 1 of the prompt `^Mode: atw$`; line 1 of the final message `^Status: (DONE|DONE_WITH_CONCERNS|NEEDS_CONTEXT|BLOCKED)$`; line 2 `^Concerns: <key>(, <key>)*$`, `<key>` per `open-question`. ASCII, case-sensitive.
- The relaunch counter lives in the Boss's run, not in a file: a resumed run starts from zero. fixman-budgets moves it to the state file.
- `go/internal/harness/stopmotive_test.go` reads `SKILL.md`: the edits keep the path `references/stop-list.md` and add no motive label. No Go file changes in this story; the `Status` constants and their drift test come with atw-stop-hook (B7).
- Size: `atw.md` about 80 lines; each `## ATW mode` section about 15 lines, read at the top of a short context.

## Requirements

### `references/atw.md`

- R-ATWINSTRUCTIONS-01: `skills/boss-method/references/atw.md` exists with the seven `##` sections of §Boundaries, in that order.
- R-ATWINSTRUCTIONS-02: §Stop list cites `references/stop-list.md` by path, copies none of the seven labels, and states that a stop outside 1 to 7 is not a stop.
- R-ATWINSTRUCTIONS-03: §Decision protocol applies `references/decision-register.md` and `SKILL.md` §Sorting Open Questions by citation, without restating the line format.
- R-ATWINSTRUCTIONS-04: §Mandatory updates names the owner updates the Boss runs without asking, and names the reintegration step without defining it.
- R-ATWINSTRUCTIONS-05: §Forbidden questions names the three questions of AC-ATWINSTRUCTIONS-7, each with its replacing action, and the general rule.

### `SKILL.md`

- R-ATWINSTRUCTIONS-21: the `atw` bullet of the mode list sends to `references/atw.md` and declares it wins.
- R-ATWINSTRUCTIONS-22: §References reads `atw.md` in an ATW run before Phase 1; the stop-list sentence stays.
- R-ATWINSTRUCTIONS-23: §pmf step 3 puts `Mode: atw` on line 1 of the tddman launch and reads its result per `atw.md` §Sub-agent contract.
- R-ATWINSTRUCTIONS-24: no other line of `SKILL.md` changes.

### Mode line

- R-ATWINSTRUCTIONS-41: in ATW, every launch and relaunch of storyman, bsman, designman, tddman carries `Mode: atw` on line 1; in pmf, every launch of tddman; never another agent, never an rloq run.

### Sub-agent methods

- R-ATWINSTRUCTIONS-61: each of the four methods carries `## ATW mode` before its first `##` section, with the core text and its own line of §Boundaries.
- R-ATWINSTRUCTIONS-62: under `Mode: atw`, the final message has line 1 `Status: <status>` and, in DONE_WITH_CONCERNS with keys, line 2 `Concerns: <keys>`.
- R-ATWINSTRUCTIONS-63: without `Mode: atw` on line 1, the section does not apply.

### The Boss's reading

- R-ATWINSTRUCTIONS-81: §Sub-agent contract holds the reading per status, the keyless reservation, the launch defect and the codeman, epicman, docman case as §Boundaries lists them.
- R-ATWINSTRUCTIONS-82: §Sub-agent contract holds the bound of two relaunches per agent, Phase and story, then motive 7, in pmf the `wip` stop.

## Acceptance Criteria

- AC-ATWINSTRUCTIONS-1 : Given `boss atw <cible>` est lancé, When le Boss démarre, Then il lit `atw.md` et la suit, et celle-ci contient la liste d'arrêts (citée par son chemin, sans la recopier), le protocole de décision, les mises à jour obligatoires et les questions interdites nommées.
- AC-ATWINSTRUCTIONS-2 : Given une run ATW, When le Boss lance storyman, bsman, designman ou tddman, Then le prompt porte le mode ATW, à chaque lancement et à chaque relance, par une ligne `Mode: atw` en tête du prompt (B6 la remplacera par la lecture du fichier d'état). `boss pmf` implique ATW : même ligne.
- AC-ATWINSTRUCTIONS-3 : Given un sous-agent lancé en ATW, When il termine, Then il rend exactement un des quatre statuts DONE, DONE_WITH_CONCERNS, NEEDS_CONTEXT, BLOCKED, écrit en première ligne du message final (`Status: <statut>`), jamais une question en attente d'un humain.
- AC-ATWINSTRUCTIONS-4 : Given un sous-agent ATW qui trouve un doute RLOQ, When il termine, Then l'entrée est écrite comme d'habitude avec sa Proposition, le statut est DONE_WITH_CONCERNS, et la ligne `Status:` est suivie d'une ligne `Concerns: <clé>, <clé>` que seul le Boss lit (le hook ne lit que la première ligne) ; le Boss décide. Un sous-agent qui n'a écrit que des entrées `decide` (`Rloq: false`, signées par lui) rend DONE.
- AC-ATWINSTRUCTIONS-5 : Given un sous-agent ATW sans le contexte ou sans la possibilité d'avancer, When il termine, Then NEEDS_CONTEXT dit ce qui manque, BLOCKED dit la cause, et le Boss répond ou la rattache à un motif de la liste. Le Boss relance au plus deux fois par agent et par étape, puis le run s'arrête sur le motif 7 ; cette borne est écrite dans `atw.md`, la liste d'arrêts reste inchangée.
- AC-ATWINSTRUCTIONS-6 : Given une run sans ATW, When le Boss et les sous-agents travaillent, Then rien ne change : pas de ligne de mode, pas de statut imposé, RLOQ pour l'humain.
- AC-ATWINSTRUCTIONS-7 : Given les cas limites, When ils sont rejoués, Then le Boss ne pose aucune des questions interdites (« est-ce que je continue ? », résumé d'avancement, « est-ce que je mets à jour la story ? ») ; un statut hors des quatre vaut BLOCKED ; un sous-agent lancé sans ligne de mode se comporte comme en mode normal, et le Boss y lit un défaut du lancement, pas un arrêt ; un motif d'arrêt hors des numéros 1 à 7 n'arrête pas le Boss ; la cible `all-the-way` reste une cible ; un DONE dont le document garde une entrée `Rloq: true` sans Resolution est quand même décidé par le Boss, qui ne se fie pas au statut seul ; un DONE_WITH_CONCERNS sans clé (une réserve qui n'est pas une entrée) est consigné comme décision de la run, sans arrêt ; une question rendue par codeman, epicman ou docman est traitée comme un NEEDS_CONTEXT, sans relais à l'humain ; tddman devant une signature intenable rend BLOCKED avec la cause, pas une question.

Edge cases to test:

- `boss pmf` on an epic: the tddman prompt starts with `Mode: atw`; a tddman BLOCKED twice then a third time ends in a `wip` commit.
- storyman launched for submit in ATW, the sequence stops at step 2: BLOCKED with the step lines, the run stops on motive 7 after the bound.
- designman on a story without Infix: NEEDS_CONTEXT, the Boss runs the named storyman update and relaunches; this counts as one relaunch.
- `Status: done` (lowercase) or a blank line before `Status:`: read BLOCKED.
- A DONE_WITH_CONCERNS whose `Concerns:` names a key absent from the document: the Boss sorts the document itself, as for DONE.

## Dependencies

- Depends on: stop-list (B2, delivered), decision-register (B2, delivered).
- Blocks: rloq-atw (rewrites §Decision protocol of `atw.md` and §Sorting Open Questions), reintegration-steps (defines the step named in §Mandatory updates), atw-state-file (replaces §Launching a sub-agent), atw-stop-hook (the `Status` constants and their drift test), run-report (extends the contract to codeman, epicman, docman).

---
lastUpdate: '2026-12-01'
feature: tdd-review-loop
infix: TDDREVIEW
status: IMPLEMENTED
statusDate: '2026-12-01'
commit: 'da41eb6'
sources: '[story](tdd-review-loop.story.md), [brainstorm](tdd-review-loop.brainstorm.md), [epic](../agent-iteration.epic.md)'
---

# Design: tddman discusses reviewbot's objections, the epic review disappears

Status note: validated by boss atw

## Goal

tddman turns reviewbot's Review into an exchange: it corrects what it judges founded, answers the rest, relaunches checkbot then reviewbot, and writes an objection still held after its second response as an RLOQ of the story's design. boss rules that RLOQ in atw, or stops the story on a `wip` commit while the independent stories go on. The epic review chain is deleted: Phase 7 bis, reviewbot's epic mode, `harness check verdict`, `harness verdict write`, `harness check report`, the gate's `reviewer` condition and `settings.review`. Why: [story](tdd-review-loop.story.md).

## Boundaries

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: the packages of the plugin. No loop.

  package `agents` [modified: tddman, reviewbot, boss, designman]
      │ launch, fresh context: tddman → checkbot, tddman → reviewbot
      │ read
      ├──────────────→ package `references` [modified: boss/delivery.md]
      │ read
      ├──────────────→ package `skills` [modified: fix-loop.md, open-question]
      │ CLI
      └──────────────→ package `harness` in module `go` [modified]
```

### library API of package `agents` — modified

An agent's API is its prompt and its final message. checkbot is unchanged; reviewbot keeps only its story mode and gains the reply; tddman gains the loop; boss gains the handling of a review RLOQ.

Types:

```ts
type ObjectionId = string;               // `O<n>`, numbered by reviewbot, unique within the story's loop
type Objection = {
  id: ObjectionId;
  judgement: 'conformity' | 'quality';
  what: string;
  evidence: string;                      // `<path>:<line>` of the story's diff; absent: ignored by tddman
  ac?: string;                           // the AC key when it concerns one
};
type Review = {
  conformity: 'pass' | 'fail';           // fail: at least one standing objection of this judgement
  quality: 'pass' | 'fail';
  objections: Objection[];               // standing: raised or kept by this call
  withdrawn: ObjectionId[];              // reply only
};
type Answer = { objection: Objection; argument: string };   // one paragraph, or `corrected: <path>:<line>`
type TddReport = {
  checkbot: 'green' | 'red';
  review?: Review;                       // the last one; required on a story task
  ignored: Objection[];                  // without evidence
  reviewRloq: string[];                  // keys appended to the design, `OQ-<INFIX>-n`
  // … files, tests, decisions, Progress counts
};
```

Interfaces:

```ts
interface ReviewBot {
  /** exists, story mode: fresh context; reads the story, its design, `git diff <base>` plus untracked files; ids from O1 */
  review(story: string, base?: string): Review;
  /** new: same three reads plus the answers, nothing else; keeps or withdraws each answered objection,
      may raise new ones on the current diff, numbered after the highest id given */
  reply(story: string, answers: Answer[], base?: string): Review;
}

interface TddMan {
  /** story task: tests green → checkbot → reviewbot → the loop; rulings: keys of ruled review RLOQs to apply */
  implement(design: string, request: string, rulings?: string[]): TddReport;
}
```

reviewbot prompt, reply call (any other line is an author's account, ignored):

```
Mode: atw                                       (atw only)
<story path>
Base: <ref>                                     (optional, HEAD by default)
Objection O2 quality: <what> — <path>:<line>[ — <AC key>]
Reply O2: <tddman's argument, one paragraph on one line>
```

reviewbot final message, both calls. Readable: both judgement lines, every objection line in this grammar, every id of the prompt once as `kept` or `withdrawn`, `fail` exactly when a standing objection carries that judgement.

```
Status: DONE                                    (atw only, line 1)
conformity: pass | fail
quality: pass | fail
- O3 quality new: <what> — <path>:<line>[ — <AC key>]
- O2 quality kept: <what> — <path>:<line>[ — <AC key>]
- O1 withdrawn
```

Review RLOQ, appended by tddman at the end of the design's `## Open Questions & Gaps` (section created last when absent), `n` the highest number of the file's keys plus one:

```
- OQ-<INFIX>-n: reviewbot holds an objection on <path> (<what, short>): keep the code as written or change it as asked?
- Proposition: keep the code: <tddman's position, one line>
- Rationale: reviewbot: <its reason and evidence>; tddman: <its argument>.
- Rloq: true
- Resolution:
```

tddman final message, on a story task, adds `Review RLOQ: <key>, <key>` when it wrote one; in atw its status is then `DONE_WITH_CONCERNS` with the same keys on `Concerns:`.

Errors and guarantees:

- A bot answer that is not readable (checkbot without a result, reviewbot out of the grammar above): relaunched once, then tddman is BLOCKED, the bot named.
- A checkbot red never launches reviewbot; it sends tddman back to the fix.
- tddman writes in the design only the appended review RLOQ entries, never its body, status, `## Progress`, nor another entry.
- No story task is reported done without a green checkbot and a Review.

Client code, in `agents/tddman.md` §Implementation Process, once checkbot is green:

```ts
let review = launch('rbc:reviewbot', storyLines(story, base));            // fresh context
while (answerable(review).length > 0) {                                   // with evidence, fewer than 2 responses
  const answers = answerable(review).map(o => founded(o) ? correct(o) : argue(o));
  if (changedCode(answers) && !launch('rbc:checkbot', `after ${paths}`).green) continue; // fix, no reviewbot
  review = launch('rbc:reviewbot', replyLines(story, base, answers));    // fresh context
  heldAfterSecond(review).forEach(o => appendReviewRloq(design, o));     // leaves the loop
}
report({ checkbot: 'green', review, ignored: noEvidence(review), reviewRloq });
```

Client code, in `agents/boss.md` Phase 6:

```ts
const out = launch('rbc:tddman', `${design} LFG fast`);
if (out.checkbot !== 'green' || !out.review) return relaunchCounted(out);           // read as BLOCKED
if (out.reviewRloq.length && atw && ruled(out.reviewRloq))                          // §Decision protocol, D line
  return launch('rbc:tddman', `${design} LFG fast\nRulings: ${out.reviewRloq}`);   // not counted
if (out.reviewRloq.length) { commit(`wip(${story}): review RLOQ`); skipDependents(story); return; }
commit(`feat(${story}): …`);
```

### library API of package `references` — modified

- `references/boss/delivery.md`: the `settings.review` bullet and `## Phase 7 bis: Review` removed; the delivery order reads `tidy run`, `tidy push`, `check forge`, `forge open-pr`, the gate, `forge auto-merge`; a correction after a CI rejection goes back to `tidy run`, no review; gate rule 2 reads `ci: failed` alone, rule 3 (`reviewer: missing` or `stale`) removed; the merge gate runs after `forge open-pr`.

### library API of package `skills` — modified

- `skills/compound-routine/references/fix-loop.md` §Rules, Entry: the `check report` line and the `fail` verdict of `check verdict` are no longer bugs of the loop.
- `skills/open-question/SKILL.md`: its `description` names tddman among the writers, for the review RLOQ only.

### CLI API of package `harness` in module `go` — modified

Client code: `agents/boss.md`, `references/boss/delivery.md`.

- removed: `rbc harness verdict write` → exit 1, stderr `rbc harness: unknown command "verdict"`; `rbc harness check verdict` and `rbc harness check report [--epic <path>]` → exit 5, stderr `rbc harness: unknown check "<name>"`. The usage lines drop them.
- `rbc harness check gate [--epic <path>] [--wait <seconds>]`: evaluates `ci` then `registry`, one `<check>: <reason>[ <detail>]` line per failed condition; exit codes unchanged (0 pass, 1 a condition failed, 2 only the CI pending, 5 invalid use). It never reads `.harness-verdict.json`.
- `rbc harness write`, `read`: `settings` holds `rloqAnswer`, `stopRight`, `workBranch`, `pullRequest`; the pmf preset no longer sets a review.

### library API of package `harness` in module `go` — modified

Client code: `cmd/rbc`.

```ts
type GateCheck = 'ci' | 'registry';                 // GateCI, GateRegistry; GateReviewer removed
type Settings = { rloqAnswer: string; stopRight: string; workBranch: string; pullRequest: boolean };  // review removed

interface Harness {
  /** evaluates ci then registry on HEAD; writes nothing */
  CheckGate(in: GateInput): Gate;
}
// removed: CheckReport, ReviewInput, ReviewFailure, ReviewReason, WriteVerdict, CheckVerdict,
//          Verdict, VerdictCheck, VerdictState, VerdictResult, VerdictGap, Judgement, VerdictFile
```

Guarantee: a `.harness-state.json` carrying `settings.review`, whatever its value, decodes without error; the next write omits the key. A `.harness-verdict.json` left in a worktree is ignored, nothing deletes it.

## Technical Constraints

- Agents are prose: the loop is checked by its call order and its outputs (final message, appended entry), not by unit tests; the Go part by `go test ./...` from `go/`.
- reviewbot runs on `opus`, effort `high`, in a fresh context per call: it keeps nothing between calls, ids and answers travel in the prompt. One call covers every open objection of a round; an objection costs at most three calls (review, two replies). No total cap per story: the count is per objection (AC-TDDREVIEW-7).
- tddman does not commit: the story's diff is the working tree against HEAD plus untracked files. When the story already has `wip(<story>)` commits, tddman passes `Base: <parent of the first one>`.
- `decodeState` decodes with `DisallowUnknownFields`: removing `Settings.Review` alone would reject an old file. The key is dropped from the raw JSON before the strict decode, as `dropVersionOneFixRounds` does; `schemaVersion` stays 2.
- `headOfWorktree` lives in `verdict.go` and is used by `gate.go`: it moves before `verdict.go` is deleted. `resolveEpic` (`epic.go`), `ReportsDir`, `stamp` and `writeAtomic` (`report.go`) stay.
- `go/bin/` is committed: `go run ./cmd/build build` after the Go change, then `go run ./cmd/build check` exits 0.
- `register_test.go` and `hook/atw_test.go` read section titles of `agents/boss.md` (`## ATW instructions`, `## Decision register`, the Stop list): they stay.
- boss-reduction budget: `wc -w agents/boss.md references/boss/*.md` stays under 7 574 (7 325 at the design); Phase 7 bis removed pays for the boss lines added.
- The installed plugin is a copy: the running boss keeps Phase 7 bis until reinstall; this run has no `deliver`.

## Requirements

### tddman loop

- R-TDDREVIEW-01: On a story task, once checkbot is green, tddman launches `rbc:reviewbot` with the story path (plus `Mode: atw` first in atw, `Base:` per §Technical Constraints) and reads its Review; step 9's "discussing its objections is not yours" is removed.
- R-TDDREVIEW-02: For each standing objection with evidence, tddman corrects it when it judges it founded, else writes one argument paragraph; a correction is answered `corrected: <path>:<line>`. After a correction, checkbot runs before reviewbot; red sends back to the fix, without a reviewbot call.
- R-TDDREVIEW-03: The next reviewbot call is the reply of §Boundaries: the story, `Base:`, each answered objection with its answer, nothing else.
- R-TDDREVIEW-04: Responses are counted per objection: a correction or an argument is one response. An objection still kept after tddman's second response becomes a review RLOQ; a new objection starts at zero.
- R-TDDREVIEW-05: An objection without evidence (no `<path>:<line>` of an existing file) is never answered nor counted, and the final report names it.
- R-TDDREVIEW-06: The loop ends when no objection is answerable. A Review without objection, first call or later, writes nothing in the design.
- R-TDDREVIEW-07: A review RLOQ is appended to the design per §Boundaries, after loading `rbc:open-question`; it is tddman's only write in the design. The design's status is unchanged.
- R-TDDREVIEW-08: A bot answer that is not readable is relaunched once; unreadable again, tddman is BLOCKED and names the bot.
- R-TDDREVIEW-09: The final report carries checkbot's result, the last Review, the ignored objections and `Review RLOQ: <keys>`; in atw a review RLOQ makes the status `DONE_WITH_CONCERNS`, `Concerns:` listing the same keys.
- R-TDDREVIEW-10: Launched with `Rulings: <keys>`, or finding a review RLOQ of its design with a filled Resolution, tddman applies each ruling (`lgtm`: the Proposition; otherwise the option written), runs checkbot when the code changed, and launches no reviewbot: the ruling closed the exchange.
- R-TDDREVIEW-11: Unchanged and kept: a fix task (`FIX-<INFIX>-n`) runs checkbot only; a pmf bullet has no story and runs checkbot only; a story that touches only documentation goes through both bots.

### reviewbot

- R-TDDREVIEW-21: reviewbot keeps only its story mode: §Inputs (epic mode), §Writing the verdict, §ATW mode (epic mode), the epic sentences of the opening and of the `description` and its epic example are removed. A path line that is not a `.story.md`: BLOCKED in atw, the cause in the body; the cause alone otherwise.
- R-TDDREVIEW-22: reviewbot reads the reply prompt of §Boundaries: the `Objection` and `Reply` lines are its only accepted account; it keeps or withdraws each id given and may raise new objections on the current diff, numbered after the highest id given.
- R-TDDREVIEW-23: Its final message follows the grammar of §Boundaries, ids from `O1` on the first call; no evidence, no objection.

### boss

- R-TDDREVIEW-41: `rbc:reviewbot` leaves boss's `tools` and the sentence on what boss launches in an ATW run only; the `Mode: atw` line of §Launching a sub-agent no longer names reviewbot.
- R-TDDREVIEW-42: Phase 6 commits a tddman story only when its report holds a green checkbot and a Review; otherwise the result reads BLOCKED, relaunch counted.
- R-TDDREVIEW-43: A review RLOQ in atw follows §Decision protocol (one `D<n>` line, `lgtm (boss atw)[ : <option>]`); boss then relaunches tddman with `Rulings: <keys>`, without a `designman update` before it: tddman reads the signed Resolution, designman folds the entry at its next pass. That relaunch is outside the bound of two; a relaunch after an unreadable answer, BLOCKED or an invalid status counts.
- R-TDDREVIEW-44: A review RLOQ not ruled in the run (rloq; atw when a stop motive applies to it): a `wip(<story>): review RLOQ <key>` commit, no `harness stop`, the story stops. A story whose `## Dependencies` names it, or that the epic marks blocked by it, is skipped, and so are the stories depending on a skipped one; the others are implemented and submitted.
- R-TDDREVIEW-45: §Stop list §Rules: "a motive that touches one story stops the whole run" excepts the review RLOQ of R-TDDREVIEW-44.
- R-TDDREVIEW-46: Phase 8: the stopped story reads `wip <sha>, review RLOQ <key>`, each skipped one `skipped: depends on <story>`; an rloq run lists the key in its RLOQs block, an atw run in `Not reached` with its motive.
- R-TDDREVIEW-47: The words of `agents/boss.md` and `references/boss/*.md` stay under 7 574.

### delivery, fix loop, ownership

- R-TDDREVIEW-61: `references/boss/delivery.md` per §Boundaries; boss's §Delivery and review no longer names a review.
- R-TDDREVIEW-62: `fix-loop.md` per §Boundaries.
- R-TDDREVIEW-63: `agents/designman.md` §Status ownership and `agents/tddman.md` §Final Report state the single exception: tddman appends review RLOQ entries to the design, designman folds them at its next pass; `skills/open-question/SKILL.md` per §Boundaries.

### harness

- R-TDDREVIEW-81: `harness verdict write`, `harness check verdict` and `harness check report` are removed from `cmd/rbc/harness.go`, their usage lines included; each answers as an unknown command or check.
- R-TDDREVIEW-82: `CheckGate` evaluates `ci` then `registry`; `GateReviewer` and `reviewerLines` are removed.
- R-TDDREVIEW-83: `Settings.Review` is removed from the type, the defaults, the pmf preset and the closed values; a state file carrying `settings.review`, any value, decodes without error.
- R-TDDREVIEW-84: `review.go`, `verdict.go` and their tests are deleted, `headOfWorktree` kept; the package comment of `stopmotive.go` no longer names the independent review of an epic.
- R-TDDREVIEW-85: `go test ./...` from `go/` is green; `go/bin/` is rebuilt and `go run ./cmd/build check` exits 0.

### Sweep

- R-TDDREVIEW-91: After submit (README, harness README, routine and glossary by docman), `git grep -nE 'verdict write|check verdict|check report|settings\.review|7 bis|harness-verdict|reviewer:' -- ':!features' ':!*.archi.md'` prints nothing.

## Acceptance Criteria

- AC-TDDREVIEW-1 : Given une story que tddman implémente, avec ou sans `deliver`, en rloq comme en atw, When ses tests sont verts ou qu'il vient de corriger une objection, Then checkbot tourne dans un contexte neuf, puis reviewbot dans un contexte neuf si checkbot est vert, avant le commit ; aucune story passée par tddman n'est commitée sans un checkbot vert et une réponse de reviewbot ; un checkbot rouge après une correction renvoie à la correction sans nouvel appel à reviewbot.
- AC-TDDREVIEW-2 : Given reviewbot lancé, When il relit, Then il ne lit que la story, son design et le diff courant de la story, jamais le compte rendu de tddman, et rend deux jugements, conformité aux AC et qualité (style compris), chaque objection avec sa preuve (fichier et ligne). Déjà livré pour le premier appel (agent-levels).
- AC-TDDREVIEW-3 : Given une objection, When tddman la lit, Then il corrige ce qu'il juge fondé et répond au reste en un paragraphe ; le second appel de reviewbot lit la story, son design, le diff courant (corrections comprises) et chaque objection avec la réponse de tddman, rien d'autre, et maintient ou retire chaque objection ; une objection encore maintenue après la seconde réponse de tddman devient une RLOQ au format `open-question`, que tddman ajoute à la section Open Questions du design de la story (clé `OQ-<INFIX>-n` à la suite du fichier, designman la reprend à son prochain passage).
- AC-TDDREVIEW-4 : Given une RLOQ de revue dans un run atw, When elle est levée, Then le boss la tranche et la signe `lgtm (boss atw)` comme les autres RLOQ du run, jamais le bot qui l'a soulevée, une ligne au registre de décisions ; tddman relancé applique le ruling sans nouvel appel à reviewbot sur cette objection et continue jusqu'au submit ; cette relance ne compte pas dans la borne de deux relances du boss, une relance causée par un échec (réponse illisible, BLOCKED, statut invalide) y compte.
- AC-TDDREVIEW-5 : Given une RLOQ de revue que personne ne tranche dans le run, When le run continue, Then la story s'arrête avec un commit `wip`, les stories qui n'en dépendent pas sont implémentées et soumises, celles qui en dépendent (`Dependencies` de la story, « bloqué par » de l'épique) sont sautées, en rloq comme en atw, et le rapport nomme la story, la clé et les stories sautées.
- AC-TDDREVIEW-6 : Given un run avec `deliver`, When il atteint la livraison, Then aucune revue d'épique n'est lancée, reviewbot ne garde que le mode story, la porte de merge ne lit aucun verdict de revue, les commandes supprimées sont inconnues du harness, et un `.harness-state.json` qui porte encore `settings.review` est lu sans erreur.
- AC-TDDREVIEW-7 : Given les cas limites, When ils sont rejoués, Then un bot qui ne rend aucune réponse lisible est relancé une fois, puis la story est BLOCKED ; un checkbot rouge après des tests verts renvoie à la correction sans lancer reviewbot, jamais compté comme un vert ; une objection sans preuve est ignorée et nommée dans le rapport ; une correction qui corrige une objection et en casse une autre fait lever une nouvelle objection au relancement, le compte de réponses repart par objection, non par story ; deux `pass` sans objection n'écrivent rien dans le design ; une story qui ne touche que de la documentation passe par les deux bots ; un fix d'une story déjà SUBMITTED lance checkbot seul, pas reviewbot.

Edge cases to test:

- A founded objection corrected, checkbot red after the correction: back to the fix, reviewbot not called; green: the reply call carries `corrected: <path>:<line>`.
- An objection kept after tddman's second response: one entry appended with the next key of the design, `Rloq: true`, Resolution empty, the design's status and body untouched.
- A correction that withdraws O1 and breaks something else: reviewbot raises O3, which gets its own two responses.
- An objection without `<path>:<line>`: never answered, named in the report, no entry.
- reviewbot out of grammar twice: tddman BLOCKED naming reviewbot; once: the relaunch succeeds and the loop goes on.
- atw, review RLOQ ruled `lgtm (boss atw) : change the code as asked`: one `D<n>` line, tddman relaunched with `Rulings:`, corrects, checkbot green, no reviewbot call, commit; that relaunch not counted, a later BLOCKED relaunch counted.
- Review RLOQ not ruled, stories A (stopped), B depending on A, C independent: A `wip`, B skipped, C submitted; the report names A, the key and B.
- A `deliver` run: no reviewbot at delivery, the gate prints only `ci:` and `registry:` lines, an existing `.harness-verdict.json` changes nothing.
- A state file with `settings.review` `full`, `light` or another value: `harness read` succeeds and prints no `review`.
- `harness verdict write`, `harness check verdict`, `harness check report`: unknown, usage exit codes.
- A story touching only `*.md` files: checkbot then reviewbot; a fix of a SUBMITTED story: checkbot only.

## Dependencies

- Depends on: agent-levels (SUBMITTED, 187096b), boss-reduction (SUBMITTED, 2589ea8), remove-boundaries-gate (delivered).
- Blocks: batch B10 of the epic.

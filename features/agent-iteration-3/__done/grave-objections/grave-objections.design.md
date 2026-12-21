---
feature: grave-objections
infix: GRAVEOBJECTION
status: IMPLEMENTED
statusDate: '2026-12-12'
commit: '47c341d'
sources: '[story](grave-objections.story.md), [brainstorm](grave-objections.brainstorm.md), [epic](../../agent-iteration-3.epic.md)'
---

# Design: reviewbot marks grave objections, boss relays them in atw

Status note: validated by boss atw

## Goal

reviewbot writes the mark `grave` on an objection that shows an AC not met, a data loss or corruption, or a security flaw. tddman carries the mark through its review loop into the review RLOQ and its report; boss, in atw, rules that RLOQ as usual and lists it in the run's final message with its decision and signature, without stopping anything. Why: [story](grave-objections.story.md).

## Boundaries

No figure: the three agents sit in package `agents`, and no arrow from another package reaches a changed element. No Go code reads the Review, tddman's report or boss's final message; `harness.ReadRegister` reads the register line, whose head fields do not change.

- library API of package `agents` — modified

An agent's API is its prompt and its final message, as in [tdd-review-loop](../../../__done/agent-iteration/tdd-review-loop/tdd-review-loop.design.md): the Review grammar, tddman's report lines and boss's final-message block below are that contract. reviewbot gains the mark, tddman carries it, boss relays it.

Types:

```ts
type ObjectionId, Review;                // already known, `O<n>`; Review holds the judgement lines and the objections
type Objection = {
  id: ObjectionId;
  judgement: string;                     // `conformity`, `quality`, plus the judgements review-security adds
  grave: boolean;                        // new: the word `grave` after the judgement; absent reads false
  evidence: string;                      // `<path>:<line>`; absent: ignored by tddman, never grave
  // … what, ac
};
type GraveObjection = {                  // new: one line of tddman's report
  objection: ObjectionId;
  judgement: string;
  evidence: string;
  reviewRloq: string;                    // `OQ-<INFIX>-n` appended to the design
};
type TddReport = {
  checkbot: 'green' | 'red';
  review?: Review;
  reviewRloq: string[];
  grave: GraveObjection[];               // new: the grave objections still kept at the end of the loop
  // … ignored, files, tests, decisions, Progress counts
};
type GraveRuling = {                     // new: one line of boss's final message, atw
  key: string;                           // the review RLOQ
  file: string;                          // design base name
  objection: string;                     // `<judgement> <path>:<line>`
  decision: string;                      // `keep the code`, the option retained, or the human's answer, one line
  signature: 'lgtm (boss atw)' | 'user';
};
```

Interfaces:

```ts
interface ReviewBot {
  /** marks `grave` on its own judgement, three closed criteria, no threshold per AC */
  review(story: string, base?: string): Review;
  /** re-judges the gravity of each kept objection on the current diff; the mark of this call wins */
  reply(story: string, answers: Answer[], base?: string): Review;
}

interface TddMan {
  /** the gravity of an objection is the mark of the last Review that holds it */
  implement(design: string, request: string, rulings?: string[]): TddReport;
}

interface Boss {
  /** atw: every grave review RLOQ ruled or found answered in the run reaches the human by the run's final message */
  run(request: string): string;          // the final message, Phase 8 in the current method
}
```

reviewbot final message, both calls. `grave` sits after the judgement, before `new` or `kept`; a `withdrawn` line never carries it.

```
- O3 quality grave new: <what> — <path>:<line>[ — <AC key>]
- O2 conformity kept: <what> — <path>:<line>[ — <AC key>]
- O1 withdrawn
```

reviewbot prompt, reply call: the `Objection` line carries the mark of the last Review, copied by tddman.

```
Objection O3 quality grave: <what> — <path>:<line>[ — <AC key>]
Reply O3: <tddman's argument, one paragraph on one line>
```

Review RLOQ of a grave objection, appended by tddman; a non-grave one keeps today's head line.

```
- OQ-<INFIX>-n: reviewbot holds a grave <judgement> objection on <path> (<what, short>): keep the code as written or change it as asked?
- Proposition: keep the code: <tddman's position, one line>
- Rationale: reviewbot: <path>:<line>, <its reason>; tddman: <its argument>.
- Rloq: true
- Answer:
```

tddman final message, one line per grave objection kept after its second response, next to `Review RLOQ:`:

```
Grave objection: O3 quality — src/invoice.ts:42 — OQ-BILLING-5
```

boss final message, atw, a block after `Against the story`; the entry does not appear again under `Decided by boss atw`:

```
Grave objections
    - OQ-BILLING-5 — billing.design.md — quality src/invoice.ts:42 — keep the code — lgtm (boss atw)
    - OQ-BILLING-6 — billing.design.md — conformity src/totals.ts:12 — change the code: round per line — user
```

Register line of a ruled grave objection: the template is unchanged, the mark opens the `Why:` text.

```
- D57 — atw OQ-BILLING-5 — billing.design.md — decided: keep the code. Why: grave quality objection at src/invoice.ts:42; <reason>. Cost-if-wrong: reversible-in-story. Confidence: medium.
```

Errors and guarantees:

- An objection without evidence is never grave: tddman lists it among the ignored objections without the mark.
- A withdrawn objection, grave before or not, appears in no report.
- The gravity is never a stop motive nor a relaunch: boss rules the review RLOQ per §Decision protocol; a motive that applies for another reason still applies.
- A review RLOQ whose Answer a human filled is not ruled again: boss writes neither an Answer nor a `D<n>` line, and lists it with the answer as decision, signature `user`.
- boss reads the grave entries of a design before any `rbc:designman resolve` or `update` of it, since the resolve deletes answered entries.
- A line written in a run's final message or in the register is never rewritten: a later run that lifts the objection leaves it.
- Outside atw, boss is unchanged: the review RLOQ waits for the human in the design, and the `RLOQs` block already copies its head line.

Client code, in `agents/tddman.md` §Implementation Process step 9:

```ts
let review = launch('rbc:reviewbot', storyLines(story, base));
while (answerable(review).length > 0) {                                    // evidence, fewer than 2 responses
  const answers = answerable(review).map(o => founded(o) ? correct(o) : argue(o));
  review = launch('rbc:reviewbot', replyLines(story, base, answers));      // Objection lines keep `grave`
  heldAfterSecond(review).forEach(o => keys.push(appendReviewRloq(design, o))); // head line per o.grave
}
const grave = heldAfterSecond(review).filter(o => o.grave);               // last mark wins
report({ checkbot: 'green', review, reviewRloq: keys, grave });
```

Client code, in `agents/boss.md` Phase 6 step 6, atw:

```ts
const out = launch('rbc:tddman', `${design} LFG fast`);
for (const key of out.reviewRloq) {
  const entry = readEntry(design, key);
  const ruling = entry.answer ?? decide(entry);                           // a human answer is never ruled again
  if (isGrave(entry)) finalMessage.grave.push(graveRuling(entry, ruling)); // head line `a grave <judgement> objection`
}
relaunch('rbc:tddman', `${design} LFG fast`, { rulings: out.reviewRloq });
```

## Technical Constraints

- The register line must still match `decisionLine` in `go/internal/harness/register.go`: the mark lives in the `Why:` free text, which never contains `. Why: ` nor `. Cost-if-wrong: `.
- boss never reads `decisions-and-questions.md` in routine (§Decision register §Reading): the `Grave objections` block is built from the design entries and the run's own rulings, never from the register.
- tddman relaunches a reviewbot answer out of its grammar once, then is BLOCKED: reviewbot's and tddman's prose change in the same commit, so the optional `grave` is always read.

## Requirements

### reviewbot

- R-GRAVEOBJECTION-01: An objection line of the Review carries `grave` after its judgement when reviewbot judges it grave; an unmarked line is not grave; a `withdrawn` line never carries the mark.
- R-GRAVEOBJECTION-02: Grave means an AC not met, a data loss or corruption, or a security flaw; style and duplication never are; reviewbot alone judges, with no threshold per AC.
- R-GRAVEOBJECTION-03: In the reply call, reviewbot reads the mark of each `Objection` line, re-judges the gravity of each kept objection on the current diff, and writes the mark of this call.

### tddman

- R-GRAVEOBJECTION-21: The `Objection` line of the reply prompt carries the mark of the last Review.
- R-GRAVEOBJECTION-22: The gravity of an objection is the mark of the last Review that holds it.
- R-GRAVEOBJECTION-23: The review RLOQ of a grave objection reads `reviewbot holds a grave <judgement> objection on <path>` in its head line, and its Rationale opens on `<path>:<line>`.
- R-GRAVEOBJECTION-24: The report holds one `Grave objection: O<n> <judgement> — <path>:<line> — <review RLOQ key>` line per grave objection kept after the second response; an objection without evidence stays among the ignored, without the mark.

### boss

- R-GRAVEOBJECTION-41: In atw, every grave review RLOQ of a story the run advances, ruled by boss or found answered by a human, reaches the human by the run's final message, whatever that channel is named.
- R-GRAVEOBJECTION-42: The final message carries a `Grave objections` block after `Against the story`, one line per entry: key, file, `<judgement> <path>:<line>`, decision, signature; the entry is not repeated under `Decided by boss atw`.
- R-GRAVEOBJECTION-43: A grave review RLOQ is ruled like any review RLOQ (Phase 6 step 6); its gravity is no stop motive, listed under §Stop list §Not a stop.
- R-GRAVEOBJECTION-44: A grave review RLOQ already answered by a human gets no Answer and no `D<n>` line from boss; boss reads it, with its answer, before the `rbc:designman resolve` or `update` that would delete it.
- R-GRAVEOBJECTION-45: The `D<n>` line of a ruled grave objection opens its `Why:` with `grave <judgement> objection at <path>:<line>`.
- R-GRAVEOBJECTION-46: Outside atw, boss's handling of a review RLOQ does not change.

## Acceptance Criteria

- AC-GRAVEOBJECTION-1 : Given une revue, When le reviewer juge qu'une objection est grave, Then il la marque du mot `grave` après le jugement (`O2 quality grave kept: …`) dans son message final ; une objection sans marque n'est pas grave. Est grave une objection qui montre un AC non tenu, une perte ou corruption de données, ou une faille de sécurité ; le style et les doublons ne le sont jamais. Le reviewer seul juge, sans seuil supplémentaire par AC.
- AC-GRAVEOBJECTION-2 : Given une objection grave encore tenue à la fin de la boucle de tddman, When tddman rend son rapport, Then le rapport la nomme avec sa gravité, son `<path>:<line>` et la clé de la RLOQ de revue ; si la gravité diffère entre les deux appels du reviewer, la marque du dernier appel fait foi.
- AC-GRAVEOBJECTION-3 : Given un run `boss atw` où boss tranche la RLOQ de revue d'une objection grave, When le run se termine, Then le rapport final de boss liste l'objection, la décision prise et sa signature.
- AC-GRAVEOBJECTION-4 : Given le rapport final de boss remplacé un jour par un autre canal, When une objection grave existe, Then elle remonte par ce canal : la règle vise le rapport tant qu'il existe, jamais son nom.
- AC-GRAVEOBJECTION-5 : Given une objection grave tenue en atw, When boss la tranche, Then le run continue : rien n'est arrêté ni bloqué à cause de la gravité.
- AC-GRAVEOBJECTION-6 : Given les cas limites, When ils sont rejoués, Then une objection retirée ne remonte pas, même grave ; une grave corrigée puis retirée non plus ; une objection sans preuve reste nommée comme aujourd'hui, jamais grave ; hors atw rien ne change, la RLOQ attend Nicolas dans le design ; deux graves tenues sur une story figurent chacune au rapport final avec sa décision et sa signature ; une grave dont la RLOQ de revue est déjà répondue par Nicolas n'est pas retranchée par boss et remonte avec sa réponse comme décision ; une ligne déjà remontée au rapport d'un run reste après qu'un run ultérieur a levé l'objection.

Edge cases to test:

- Grave at the first call, unmarked at the second, still kept: the review RLOQ and the report treat it as not grave.
- Unmarked at the first call, grave at the second: grave.
- A grave objection withdrawn, or corrected then withdrawn: no `Grave objection:` line, no block line.
- A marked objection without evidence: among the ignored, without the mark.
- Two grave objections kept on one story: two block lines, each with its decision and signature.
- A grave review RLOQ answered by a human before the atw run: no `D<n>` line, block line signed `user`, its answer as decision.
- A grave objection on a story the run then stops for another motive: the stop is that motive's, never the gravity.
- An rloq run with a grave review RLOQ: `wip` stop and `RLOQs` block as today, no `Grave objections` block.

## Dependencies

- Shares `agents/reviewbot.md` §Final message with review-security, which adds the judgements `security` and `performance`: the mark follows any judgement, whichever story lands first.

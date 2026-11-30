---
lastUpdate: '2026-12-01'
feature: tdd-review-loop
infix: TDDREVIEW
---

# Brainstorm : tdd-review-loop

Participants: bsman (autonomous)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Décision (autonome):** for review.

Ground read in the code before the axes. Delivered since the story was written:

- remove-boundaries-gate: `harness check gate` evaluates `ci`, `reviewer`, `registry` (`go/internal/harness/gate.go`); the `boundaries:` line is gone.
- agent-levels (D23): `agents/tddman.md` carries `Agent(rbc:checkbot, rbc:reviewbot)`; its steps 8 and 9 launch checkbot after the tests, then reviewbot with the story path only, and put reviewbot's Review in the final report; `agents/reviewbot.md` has a story mode (story, design, diff; no test; no verdict; Review in the final message).
- drop-archiman: archiman is gone, so the `*.archi.md` files named in the documentation plan have no agent any more.

Still to do, read in the code: tddman step 9 says "discussing its objections is not yours"; `harness check verdict`, `harness verdict write`, `harness check report`, `settings.review` (`state.go`), `reviewer` of the gate (`gate.go`), `review.go`, `verdict.go`; Phase 7 bis and `settings.review` in `references/boss/delivery.md`; reviewbot's epic mode and its `verdict write` section; `reviewer` in `fix-loop.md` and `ubiquitous-language.md`.

---

## Acceptance Criteria challenge

Verdict per AC, against the delivered ground.

- AC-TDDREVIEW-1: testable, business language. Mostly delivered by agent-levels: the launch order and "checkbot red, no reviewbot" exist in tddman. Missing: the relaunch of the pair "after each correction that follows an objection", and the rule "no commit without a green checkbot and an answer". Sufficient once those two are the remaining scope. Verdict: keep, narrow the Context to what is left.
- AC-TDDREVIEW-2: delivered by agent-levels (story mode inputs, two judgements, evidence). Nothing remains except that tddman must not pass its account; its step 9 already sends the story path only. Verdict: redundant, to cite as delivered, not as work.
- AC-TDDREVIEW-3: the core of what remains. Testable but the loop is ambiguous: "reviewbot maintains or withdraws each objection" needs a second reviewbot call that carries tddman's arguments, while AC-2 says reviewbot never reads tddman's account. Reply arguments are an account. Verdict: insufficient, see OQ-TDDREVIEW-1.
- AC-TDDREVIEW-4: testable. The relaunch of tddman after boss rules is not covered, and the boss bound of two relaunches is declared intact: see OQ-TDDREVIEW-2.
- AC-TDDREVIEW-5: testable, business language. Overlaps with the existing rloq rule of agents/boss.md; the new part is the `wip` commit for a review RLOQ. Keep.
- AC-TDDREVIEW-6: testable. Wider than it reads: it means deleting Phase 7 bis, the `reviewer` condition, and `settings.review` in delivery.md. Verdict: keep.
- AC-TDDREVIEW-7: testable. "Unreadable answer relaunched once, then BLOCKED" is a count of relaunches that must be stated against the boss bound (OQ-TDDREVIEW-2). "Checkbot red never counted green" is delivered. Keep.

Stale text in the story, to fix by `rbc:storyman update` (agent action, no entry): the Boundaries line "`harness check gate` keeps `ci`, `boundaries`, `registry`" is false, it is `ci`, `registry`; Dep 1 and Dep 3 are delivered (agent-levels D23, remove-boundaries-gate); "ex-skill checker" and "ex-reviewman" in the figure are `checkbot` and `reviewbot`, already existing, so `package agents` is no longer "creating" them; the Documentation updates name `reviewman` and `go/internal/harness/README.md`'s Review section, to be re-read against agents already renamed, and none must name archiman or `*.archi.md` files.

Missing business edge cases, proposed to storyman:

- Given reviewbot raises an objection tddman judges well founded, When tddman corrects, Then checkbot runs again before reviewbot, and a checkbot red after the correction goes back to the fix without a new reviewbot call.
- Given a correction resolves one objection and breaks an AC, When reviewbot relaunches in a fresh context, Then it may raise a new objection, and the exchange counter restarts per objection, not per story.
- Given a run on a project whose `.harness-state.json` still holds `settings.review`, When the harness reads it, Then the key is ignored without error.
- Given an atw run where boss rules a review RLOQ, When tddman resumes, Then it applies the ruling and continues to the commit without a new reviewbot call on the same objection.
- Given a story where reviewbot says `pass` twice with no objection, When tddman commits, Then nothing is written in the design.
- Given a story that is SUBMITTED later with a fix entry, When the fix is done by tddman, Then checkbot only runs (already in tddman step 9), reviewbot is not relaunched.

---

## 1. Product Role

Problem: say what the feature is.

**Décision (autonome):** A conversation protocol inside tddman between the author and an adversarial reader, per story. It is not a gate, not a CI job, not a delivery step.

**Rationale:** The story and D23 already settle the place; remaining work is the exchange and the removals.

---

## 2. Target Audience

**Décision (autonome):** Nicolas as the run owner (rloq and atw); boss as the arbiter of review RLOQs in atw; tddman and reviewbot as the two agents.

**Rationale:** Same personas as the epic; no end user.

---

## 3. Core Problem

Problem: a story committed by tddman is read only by its author when there is no `deliver`; the independent review exists once, at the epic level, and its verdict machinery (files, commands, settings) is heavy.

**Décision (autonome):** Keep the problem as the story states it; what remains after D23 is the discussion and the removal of the epic-level review chain.

**Rationale:** D23 delivered the launch; the objection loop and the deletions are the leftover.

---

## 4. Unique Value Proposition

**Décision (autonome):** One review per story, in a fresh context, with reasons exchanged instead of orders obeyed; a disagreement becomes an RLOQ rather than a silent override or a silent submission.

**Rationale:** An obeyed reviewer rewrites correct code; an ignored one is useless; the RLOQ puts a human or boss between.

---

## 5. Functional Scope

In:
- the objection loop in tddman (read, correct or answer, relaunch reviewbot, max two replies);
- review RLOQs in the story's design, with the atw ruling and the wip stop;
- removal of `harness check verdict`, `harness verdict write`, `harness check report`, the `reviewer` condition, `settings.review`, `.harness-verdict.json`, Phase 7 bis, reviewbot's epic mode.

Out:
- the launch of checkbot and reviewbot by tddman (delivered, D23);
- reviewbot story mode inputs and output (delivered);
- any review in CI or at delivery.

**Décision (autonome):** Scope as above.

**Rationale:** Avoids redoing D23.

---

## 6. Core Features

### Feature: Objection loop in tddman

**Capability:** tddman reads reviewbot's Review, corrects the founded objections (then checkbot, then reviewbot again), answers the others with an argument, and lets reviewbot keep or withdraw each.

**Acceptance Criteria:** AC-TDDREVIEW-1, AC-TDDREVIEW-3, AC-TDDREVIEW-7 (from the story)
- Proposed to storyman: Given an objection without evidence, When tddman reads it, Then it ignores it and the report names it.
- Proposed to storyman: Given a correction that turns checkbot red, When tddman relaunches, Then reviewbot is not called before checkbot is green.

**Test Approach:** a scripted tddman run with a stub reviewbot that returns canned Reviews (founded, unfounded, no-evidence, unreadable); check the call order and the final report. Agents are prose, so the test is a replayed transcript checked by its tool-call sequence.

---

### Feature: Review RLOQ and its ruling

**Capability:** an objection still held after the second reply becomes an RLOQ entry in the story's design; in atw boss rules it, in rloq or unruled it stops the story with a `wip` commit.

**Acceptance Criteria:** AC-TDDREVIEW-4, AC-TDDREVIEW-5
- Proposed to storyman: Given a ruled RLOQ, When tddman resumes, Then it applies the ruling without calling reviewbot again on that objection.
- Proposed to storyman: Given two stories where B depends on A and A stops on a review RLOQ, When the run continues, Then B is skipped and C (independent) is submitted.

**Test Approach:** replayed atw run with a held objection: check the entry in the design (format of `open-question`), `lgtm (boss atw)`, one register line, and the final commit; a second run without ruling: `wip` commit, skipped dependents in the report.

---

### Feature: Removal of the review verdict chain

**Capability:** no epic review at delivery; the gate reads `ci` and `registry` only; no verdict file.

**Acceptance Criteria:** AC-TDDREVIEW-6
- Proposed to storyman: Given an existing `.harness-state.json` with `settings.review`, When the harness reads it, Then it still starts.

**Test Approach:** Go unit tests of `CheckGate` (two conditions), unknown commands (`check verdict`, `verdict write`, `check report`) exit with a usage error, `settings.review` not accepted by `set`; a grep test that `delivery.md` has no Phase 7 bis.

---

## 7. Critical Edge Cases

Listed in the AC challenge above, as proposals to storyman. Doubts are in Open Questions & Gaps.

**Décision (autonome):** None added here.

**Rationale:** One place for the proposals.

---

## 8. Non-Functional Constraints

- Cost: each objection round is two fresh-context calls (checkbot, reviewbot) at most; the cap of two replies per objection bounds it.
- Determinism: the exchange is prose; the only checkable parts are the call order and the RLOQ entry format.
- No secret or external service.

**Décision (autonome):** Cap of two replies per objection, as the story says; no per-story total cap.

**Rationale:** The story's bound is enough, a total cap would be a number to tune with no evidence.

---

## 9. External Dependencies

The Agent tool of Claude Code (fresh contexts); `claude -p --agent` as the fallback the story names. No other.

**Décision (autonome):** Keep the fallback as written.

**Rationale:** It is in the story; nothing in the code needs it more than the tool.

---

## 10. Major Risks

- tddman argues with an adversary it also is: a weak tddman concedes everything or defends everything. Mitigation: evidence required, RLOQ at the third round.
- Deleting reviewbot's epic mode and the verdict chain leaves stale mentions (fix-loop.md, ubiquitous-language.md, README, boss.md `Agent(... rbc:reviewbot)`).
- A review RLOQ numbered in the design while designman owns the file.

**Décision (autonome):** Accept; the removals are checked by a grep in the tests of the story.

**Rationale:** The risks are bounded and testable.

---

## 11. Boundaries

Zoom: packages of the plugin. Agents are prose; their API is their prompt and final message.

```
  Arrow = depends on, from client code to the API it uses.

  package `agents`   [modified: tddman, reviewbot, boss]
    boss   ──launch──→ tddman
    tddman ──launch, fresh context──→ checkbot     (exists)
    tddman ──launch, fresh context──→ reviewbot    (exists, story mode)

  package `harness`  [modified]
    boss (deliver) ──CLI──→ harness check gate     (ci, registry)
```

### library API of package `agents` — modified

Only the exchange is new; checkbot and reviewbot (story mode) exist.

```ts
type Objection = { what: string; evidence: string; ac?: string }
type Review = { conformity: "pass" | "fail"; quality: "pass" | "fail"; objections: Objection[] }

interface ReviewBot {
  /** exists: story mode, fresh context, story, design, diff */
  review(story: string): Review;
  /** new: keeps or withdraws each objection after tddman's argument */
  reply(story: string, answers: { objection: Objection; argument: string }[]): Review;
}
```

The shape of `reply` is open: OQ-TDDREVIEW-1.

### CLI API of package `harness` — modified

- removed: `harness check verdict`, `harness verdict write`, `harness check report`, `.harness-verdict.json`, `settings.review`.
- `harness check gate` evaluates `ci`, `registry`.

Dependencies go one way, from agents to harness through the CLI; no cycle.

**Décision (autonome):** As drawn.

**Rationale:** Matches the code as read.

---

## Open Questions & Gaps

### Gaps

### Open Questions

---

## Next Steps

- `rbc:storyman update tdd-review-loop avec brainstorm`: narrow the Context to what D23 left, drop Dep 1 and Dep 3 as delivered, fix the gate line (`ci`, `registry`), add the proposed edge cases, state the rule on the boss bound.
- `rbc:designman` : design the exchange loop in tddman.md, the removals (Go packages, delivery.md, fix-loop.md, ubiquitous-language.md, README, boss.md tools and prompts), the reviewbot epic mode deletion.

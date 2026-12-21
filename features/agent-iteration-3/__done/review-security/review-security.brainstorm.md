---
feature: review-security
infix: REVIEWSECURITY
---
# Brainstorm : La review vérifie toujours la sécurité et la performance

Participants: bsman (autonomous)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Decision (autonomous):** for review.

Source: `features/agent-iteration-3/__done/review-security/review-security.story.md`.

---

## Acceptance Criteria challenge

Verdict per AC:

- AC-REVIEWSECURITY-1: testable (read the Review grammar in `agents/reviewbot.md`), business language, sufficient. Keep.
- AC-REVIEWSECURITY-2: testable. Sufficient, since "comme toute objection" reuses the evidence rule (`<path>:<line>` of the diff). Keep.
- AC-REVIEWSECURITY-3: testable but dense: four behaviours in one sentence (fix security, fix performance only if big, relaunch, RLOQ after the second response). Sufficient because it points to the existing loop. Storyman could split it; not required.
- AC-REVIEWSECURITY-4: testable, covers the documentation-only diff. Keep.
- AC-REVIEWSECURITY-5: restates AC-1, AC-2 and AC-4 (a judgement without objection is `pass`, no judgement disappears) and adds two new points: reviewbot runs no test even to measure performance, and the reply call reads the new objections. Sufficient, but the two new points are the only ones worth keeping if storyman tightens it.

Business edge cases proposed to storyman:

- Proposed to storyman: Given a flaw that is an absence (no access check on a new entry point, no input limit), When reviewbot raises it, Then the objection cites the line of the diff where the missing control belongs, and an absence with no such line is not an objection.
- Proposed to storyman: Given a flaw that existed before the diff and that the diff neither touches nor makes reachable, When the review runs, Then reviewbot does not raise it; a diff that makes an old weakness reachable is a flaw of the diff.
- Proposed to storyman: Given a performance objection tddman answers with an argument (no correction), When reviewbot reads the reply and keeps it, Then `performance` stays `fail` and the second kept answer becomes a review RLOQ, as for `quality`.
- Proposed to storyman: Given a security objection withdrawn by reviewbot after the reply call, When no other security objection stands, Then `security` turns to `pass` in the same Review.
- Proposed to storyman: Given a fix task or a pmf bullet without story, When tddman finishes, Then no reviewbot runs and no security or performance judgement exists, as today.

---

## 1. Product Role

Problem: the Review covers conformity and quality only; a flaw or a cost regression passes.

Decision (autonomous): reviewbot stays one independent reader and gains two judgements. It is not a separate agent, not a design flag, not an on-demand mode (already ruled by the story).

Rationale: one fresh-context reader, one prompt, one Review: the simplest sound shape.

---

## 2. Target Audience

Decision (autonomous): Nicolas as author of stories, tddman as reader of the Review, boss in atw through tddman's report.

Rationale: no other consumer of the Review exists in the agents.

---

## 3. Core Problem

Problem: security and performance are judged by nobody before delivery.

Decision (autonomous): two judgements, `security` and `performance`, always rendered, each `pass` or `fail`.

Rationale: same grammar as `quality`, so tddman's loop and reply call need no new mechanism.

---

## 4. Unique Value Proposition

Decision (autonomous): adversarial stranger reading of the diff for flaws and cost, without running anything.

Rationale: reviewbot already reads cold; adding lenses is cheaper than adding an agent.

---

## 5. Functional Scope

In: reviewbot's Judgements and Final message, tddman's reading of the Review (step 9), the UL line about the Review, `docs/agents.md` line 108 (it still says "conformity to the AC and quality").

Out: the merge-gate verdict. The epic-level reviewer writes `.harness-verdict.json` with two judgements through the Go harness (`Verdict` in `go/internal/harness`); it stays at conformity and quality.

Decision (autonomous): the epic-level verdict is untouched; see OQ-REVIEWSECURITY-1.

Rationale: the story names no Go change and `verdict write` refuses any extra field.

---

## 6. Core Features

### Feature: security and performance judgements

Capability: the Review carries `security` and `performance` beside `conformity` and `quality`.

Acceptance Criteria: AC-REVIEWSECURITY-1, AC-REVIEWSECURITY-4, AC-REVIEWSECURITY-5 (see the challenge above).

Test Approach: read-through of the new prose, then one dry run of reviewbot on a small diff with a planted secret and one on a documentation-only diff; check the final message grammar.

---

### Feature: objections with evidence

Capability: a security or performance objection carries `<path>:<line>` and keeps the `fail` while it stands.

Acceptance Criteria: AC-REVIEWSECURITY-2, plus the absence and pre-existing-flaw edge cases proposed above.

Test Approach: dry run on a diff with an injected flaw, then on a diff with a clean change; the first gives `fail` with a cited line, the second `pass`.

---

### Feature: tddman loop

Capability: tddman answers security and performance objections in the existing loop; security is corrected, performance only for a big problem without heavier code; the second kept answer becomes a review RLOQ.

Acceptance Criteria: AC-REVIEWSECURITY-3, AC-REVIEWSECURITY-5 (reply call).

Test Approach: replay a loop with one security and one performance objection; check the `Objection O<n> <judgement>` and `Reply` lines carry the new judgement names and the RLOQ appears after the second response.

---

## 7. Critical Edge Cases

The five edge cases proposed to storyman in the AC challenge are the ones that matter: absence-type flaw, flaw outside the diff, performance kept after a reply, withdrawal turning a judgement to `pass`, and tasks with no review.

Decision (autonomous): they go to storyman as proposals; no extra edge case here.

Rationale: the story owns its AC.

---

## 8. Non-Functional Constraints

- Cost: reviewbot reads more lenses in the same call; an order of magnitude of one extra pass over the diff, accepted.
- Safety: reviewbot still runs no test and writes nothing, even to measure performance.
- No threshold for a "gros problème": ruled by the story, reviewbot does its best and the rule is revisited later.

Decision (autonomous): no new constraint beyond the story's.

Rationale: the story fixes the behaviour and the revisit.

---

## 9. External Dependencies

None. Prose of agents only.

Decision (autonomous): no dependency.

Rationale: no API, no tool added.

---

## 10. Major Risks

- Noise: a strict performance lens yields objections tddman declines, filling the design with review RLOQ. Mitigation: the story's "big problem only" rule and the two-response cap.
- False reassurance: `security: pass` read as an audit. It is a diff reading by a model, not a scan.
- Drift: the three prose places (reviewbot, tddman, UL) and `docs/agents.md` diverge.

Decision (autonomous): accept the risks; storyman's documentation plan covers the drift, and `docs/agents.md` line 108 joins it.

Rationale: no mitigation lighter than the story's own rules.

---

## 11. Boundaries

No API changes: agent prose, no Go code. One format moves: the Review, the final message of reviewbot, read by tddman.

- CLI-like text contract of agent `reviewbot` — modified

```
Status: DONE                      (atw only)
conformity: pass | fail
quality: pass | fail
security: pass | fail             (new)
performance: pass | fail          (new)
- O<n> <judgement> new|kept: <what> — <path>:<line>[ — <AC key>]
- O<n> withdrawn
```

Client code: agent `tddman`, step 9, reads the Review and writes `Objection O<n> <judgement>: …` and `Reply O<n>: …` lines; `<judgement>` takes two new values. Dependency direction: tddman depends on reviewbot's message, never the reverse.

Out of this boundary, unchanged: `Verdict` of package `harness` in `go/internal/harness` (two judgements).

---

## Open Questions & Gaps

---

## Next Steps

- `rbc:storyman update review-security with brainstorm`: take up the five edge cases, optionally tighten AC-REVIEWSECURITY-5, add `docs/agents.md` (line 108) to the documentation updates, and resolve the three entries above.
- Then `rbc:designman` on the story.

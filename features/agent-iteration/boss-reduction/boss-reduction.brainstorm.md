---
lastUpdate: '2026-11-30'
feature: boss-reduction
infix: BOSSREDUCTION
---
# Brainstorm : Réduire le Boss sous 7 574 mots, sans perdre une règle que le Go n'applique pas

Participants: bsman (autonomous)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Decision (autonomous):** for review.

Source: `features/agent-iteration/boss-reduction/boss-reduction.story.md`, epic `features/agent-iteration/agent-iteration.epic.md` (batch B5), input `features/agent-iteration/audit-boss/audit-boss.report.md`. Facts checked in the tree at 24bf058: `agents/boss.md` 9 933 words (`wc -w`), no `references/boss/` yet, `references/` holds `designman`, `epicman`, `storyman`.

Arithmetic of the margin, checked: the audit offers 2 410 words of cuts (Go 461, en partie 1 847, doublons of prose seule 102). 9 933 minus 2 410 gives 7 523, 51 under the target. The audit counted 12 737 minus the 2 894 words of the removed commands, 9 843; `drop-roadmap-prepare` took 93 more words out of prose seule, so about 183 words of the current file were written after the audit (clean-tree rule, headers, renames) and carry no audit line.

---

## Acceptance Criteria challenge

- AC-BOSSREDUCTION-1: testable (`wc -w` of the agent plus the side files it reads). Verdict: sufficient. The "avant" figure is 9 933 at 24bf058; the frontmatter `description` counts, it is the longest single paragraph of the file.
- AC-BOSSREDUCTION-2: verdict insufficient, two holes.
  - "Se réduit à l'appel de la commande" is wrong for a rule whose output the Boss writes: the register line, the `lgtm (boss atw)` signature. The Go validates them after the fact, and the only caller of `harness check gate` is the delivery (`deliver`). Without the format in one line, an atw run without `deliver` writes lines nobody checks. The audit already keeps it (R02 reduced to 15 words, the three value lists at 6 words each): the AC must say it.
  - About 183 words are post-audit and have no audit line; "chaque coupe se rattache à une ligne" cannot hold for them.
  - Proposed to storyman: Given a rule the Boss writes and the Go validates later (register line, cost levels, confidence, origin), When the Boss is reduced, Then one line of format and the value names stay.
  - Proposed to storyman: Given a text added after the audit, When it is cut or shortened, Then the run report names it "hors audit" with its words before and after.
- AC-BOSSREDUCTION-3: verdict insufficient, see Gap-BOSSREDUCTION-1. The story reads Review, Delivery, Pull request and Merge gate only with `deliver`, but an atw run without `deliver` still runs Phase 7 bis (`settings.review` `full`, default of the preset) and `tidy run` (Input examples of the agent).
  - Proposed to storyman: Given `boss atw <epic> until design deliver`, When the run stops at design, Then the delivery file is never read (it is read when its phase is entered, not at launch).
  - Proposed to storyman: Given `boss <epic> deliver` in rloq (no state file, `harness write` is not called), When the run advances, Then nothing of the delivery is read.
  - Proposed to storyman: Given a run whose `harness read` shows no `delivery.branch`, When it reaches the end of the stories, Then the Boss goes to Phase 8 without opening the delivery file.
- AC-BOSSREDUCTION-4: testable by grep. Verdict: sufficient, with one scope hole. The hook refuses a handback without `Status:` only when a state file is active (`State.Enforced`); an rloq run has no state file and no enforcement.
  - Proposed to storyman: Given an rloq run (no state file), When a sub-agent returns without `Status:`, Then the Boss reads the result as before and does not read it BLOCKED.
  - Documentation: `skills/compound-routine/SKILL.md` carries no sentence reserving `Status:` to `Mode: atw` (its only match is the status change of a document); that update may be empty.
- AC-BOSSREDUCTION-5: testable by Nicolas only, and noisy (`Y09`: one model run is noisy). Verdict: insufficient, three holes, see OQ-BOSSREDUCTION-2.
  - Proposed to storyman: Given a first `replay compare` that exits 1 on a single rise, When Nicolas replays the "après" run once more, Then the story is judged on the second comparison.
  - Proposed to storyman: Given the "après" ref, When the run prints the commands, Then that ref is the commit of the reduction, which exists only once the run has committed.
- AC-BOSSREDUCTION-6: testable, sufficient. The tests that bind the file: `go/internal/harness/register_test.go` (sections `Decision register`: example blocks, cost levels, confidence values) and `stopmotive_test.go` (section `Stop list`); the hook cites the titles `## ATW instructions`, `## Decision register` and the Stop list (`go/internal/hook/atw_test.go`).
  - Proposed to storyman: Given the register examples reduced to the template line, When the checker runs, Then the example and level tests read what remains (adapted in the same commit, not deleted).
- AC-BOSSREDUCTION-7: testable by greps (`boss prepare`, `boss roadmap`, `rb-compound:`, an absolute home path) and by replays; verdict: sufficient for the greps, thin for "aucune règle prose seule n'a perdu son effet", which has no mechanical check.
  - Proposed to storyman: Given the 6 616 words of prose seule, When the run reports, Then each kept line of the audit (S, T, L, R, Y ids) shows its new word count and the anchor phrase that carries its effect.

---

## 1. Product Role

**Problème:** The Boss grew 53 % since the harness epics while the Go took over its mechanics.

**Decision (autonomous):** The story is a pure text reduction of `agents/boss.md`. It is not a redesign of the pipeline, not a new command, not a change of the Go.

**Rationale:** Every rule kept or cut is already named by the audit; adding scope would eat the 51 words of margin.

---

## 2. Target Audience

**Decision (autonomous):** Two readers: the model that runs the Boss (context size, rule precision) and Nicolas (reads and edits the file). No other persona.

**Rationale:** The story names both goals: shorter to read, shorter in the context of a run.

---

## 3. Core Problem

**Problème:** A rule enforced by the Go is still described in prose, sometimes twice, sometimes against the Go (the `Status:` line).

**Options considérées:**
- Cut by section: simple, loses rules the Go does not apply.
- Cut by audit line: follows the class of each rule, keeps the prose seule ones.

**Decision (autonomous):** Cut by audit line, in the audit's order of classes: Go to the command call, en partie to the command plus the surviving part, doublons deleted, prose seule rewritten shorter.

**Rationale:** The audit is the only document that proves what the Go applies.

---

## 4. Unique Value Proposition

**Decision (autonomous):** The proof is the ledger in the run report: one line per cut, `<audit id>: <words before> -> <words after>`, with the `wc -w` of the agent after each section edited. A reader checks any cut against the audit without opening the diff.

**Rationale:** AC-2 demands that every cut attaches to an audit line; a ledger written while cutting costs nothing in the Boss itself.

---

## 5. Functional Scope

**In:**
- `agents/boss.md` reduced, side files under `references/boss/` if used.
- The Status contradiction settled: the Go wins.
- The tests of `go/` that read sections of the file, adapted.
- The two documentation updates of the story, `README.md` and, if needed, `skills/compound-routine/SKILL.md`.
- The two replay command lines, printed.

**Out:**
- Any change of the Go beyond a test adaptation.
- Any rule added, any new guarantee, any command.
- Other agents (the `Status:` paragraph of storyman, bsman and the others is not touched).
- The replays themselves (Nicolas).

**Decision (autonomous):** As listed.

**Rationale:** The story's Boundaries block says one block touched.

---

## 6. Core Features

### Feature: Measured reduction

**Capability:** `agents/boss.md` plus the side files it reads weigh less than 7 574 words, before and after both reported.

**Acceptance Criteria:** AC-BOSSREDUCTION-1, AC-BOSSREDUCTION-2 (from the story); verdicts above.

**Test Approach:** `wc -w` of the files, run by codeman and repeated by the checker step in the report. A guard test in Go is not added, see OQ-BOSSREDUCTION-3.

---

### Feature: Go rules cut to the command

**Capability:** The 546 words of class Go go to 85, the en partie rules to command plus remainder (2 681 to 834), the nine doublons of audit §4 disappear (188 words, 102 of them prose seule).

**Acceptance Criteria:** AC-BOSSREDUCTION-2. Proposed to storyman: the format-in-one-line rule and the "hors audit" line (see the challenge).

**Test Approach:** Reading the ledger against the audit; a grep that none of the doublon sentences (S19, S37, S88, S132, S170, S171, T10, T12, LN3) remains.

---

### Feature: Delivery read on demand

**Capability:** The delivery side file (Delivery, Pull request and auto-merge, Merge gate) is read only when the delivery runs; the order `tidy`, `forge`, review, gate, `auto-merge` is unchanged.

**Acceptance Criteria:** AC-BOSSREDUCTION-3, challenged above, Gap-BOSSREDUCTION-1. Saves no word (everything is counted), saves context in the runs that never deliver.

**Test Approach:** Two headless runs on a small epic, with and without `deliver`; the transcript shows or not the Read of the side file. Run by Nicolas with the replays (cost).

---

### Feature: One Status rule

**Capability:** One sentence: every sub-agent of a run with a state file ends with `Status:`, a missing or invalid block reads BLOCKED. The "launch defect" line is deleted; `Mode: atw` is described as the decision protocol only, for storyman, bsman, designman, tddman, fixman, reviewman.

**Acceptance Criteria:** AC-BOSSREDUCTION-4; see OQ-BOSSREDUCTION-4.

**Test Approach:** Grep on the file (one `Status:` rule, no sentence tying it to `Mode: atw`, no "launch defect"); `go test ./internal/hook` stays green.

---

### Feature: Replay evidence

**Capability:** The run prints `rbc harness replay run --epic <path> --ref <ref>` for the ref before and the ref after, nothing launched.

**Acceptance Criteria:** AC-BOSSREDUCTION-5; see OQ-BOSSREDUCTION-2.

**Test Approach:** Nicolas launches, reads `rbc harness replay compare`; exit 0 and no rise of `outOfList / questions`.

---

### Feature: Behaviours kept

**Capability:** pmf, rloq, atw flows, the seven stop motives, motive 7 without a `Mode :` line, no forbidden word.

**Acceptance Criteria:** AC-BOSSREDUCTION-6, AC-BOSSREDUCTION-7.

**Test Approach:** `go test ./...` and the checker for AC-6; greps for the forbidden words; the replays for the flows; the anchor-phrase list proposed above for prose seule.

---

## 7. Critical Edge Cases

**Decision (autonomous):** The edge cases are the Given/When/Then proposals of the challenge section, addressed to storyman: `deliver` with an early `until`, `deliver` in rloq, no `delivery.branch`, rloq without state file and `Status:`, noisy first replay, "après" ref that exists only after the commit, the register examples test, the hors audit text, the prose seule anchors.

**Rationale:** They are business situations of the Boss run, not input errors.

---

## 8. Non-Functional Constraints

**Decision (autonomous):**
- Size: the count includes every side file, read in one case or not (story rule).
- Hook contract: titles `## ATW instructions`, `## Decision register` and the Stop list section stay verbatim; `go/internal/hook/atw.go` cites them in its refusals.
- Public repository: no home path, no other project name, no `rb-compound:`; the grep of AC-7 holds.
- Cost: the replays spend tokens; they are Nicolas's, with `--budget`.

**Rationale:** Each is a constraint already stated by the story, the epic or the code.

---

## 9. External Dependencies

**Decision (autonomous):** The Go executable `rbc` (read, tests adapted), the hook, the audit report, `harness replay`. No external service.

**Rationale:** Nothing else is crossed.

---

## 10. Major Risks

- Margin of 51 words. Mitigation: nothing is added; the "hors audit" 183 words are shortened first (headers, the `description` of the frontmatter, the six `Design:` citation lines of Review and Delivery), then the examples of OQ-BOSSREDUCTION-1 of the story (REJECT/ACCEPT, two OQ examples, report format detail).
- A prose seule rule lost while shortening: it has no test. Mitigation: the anchor list in the report; replays catch a flow regression, not a lost sentence.
- Delivery read on demand against the atw runs without `deliver`: Gap-BOSSREDUCTION-1.
- Replay noise: a single rise is not a verdict (edge case proposed).
- Words saved are not measured on the model's behaviour until Nicolas replays: the story stays unvalidated on AC-5 until then (story rule).

**Decision (autonomous):** Cut order by risk: doublons, Go, en partie, hors audit text, examples, then reformulations of prose seule, stopping at the first count under 7 574 with a margin of 30 words, so the rest of the prose seule is left as written.

**Rationale:** The least risky cuts come first; the target is a ceiling, not a goal to beat.

---

## 11. Boundaries

Zoom: packages of the plugin. Only `agents` changes; `go` is read, its tests adapt.

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: the packages of the plugin. No loop in production code.

  package `agents`  [modified: boss-reduction]
      │ read  (${CLAUDE_PLUGIN_ROOT}/references/boss/...)
      ├──────────────→ package `references`  [modified: boss-reduction]
      │ CLI
      └──────────────→ package `go`  [read-only]
```

Note: the tests of `go` read sections of `agents/boss.md` as a fixture (test code only, not an arrow of the plugin at run time).

### library API of package `agents` — modified

Mode : modifiable-by-this-epic
Path : agents

```ts
type Agent = { name: "boss"; body: string }   // body + side files < 7574 words
interface BossSections {
  // titles other programs read, kept verbatim
  atwInstructions(): Section   // "## ATW instructions", cited by the hook
  decisionRegister(): Section  // "## Decision register", cited by the hook, read by go tests
  stopList(): Section          // "## Stop list", read by go tests, cited by the hook
}
```

### library API of package `references` — modified

Mode : modifiable-by-this-epic
Path : references

```ts
type SideFile = { agent: "boss"; path: string }   // references/boss/<name>.md, new
// delivery file: Delivery, Pull request and auto-merge, Merge gate; read at the entry of the phase, when delivery.branch is set
```

### CLI API of package `go` — read-only

Mode : read-only
Path : go

```
rbc harness check gate | forge | tidy | report | verdict | boundaries | reintegration | clean
rbc harness write | read | stop | attempt | finish | replay run | replay compare
```

The Boss reduces to the call of these commands; names exist today under `go/cmd/rbc`. Direction: `agents` to `go`, never the reverse.

---

## Open Questions & Gaps

---

## Next Steps

- storyman update with brainstorm: fold the AC proposals (format kept in one line, "hors audit", `deliver` edge cases, rloq `Status:`, noisy replay, ref "après", register tests, prose seule anchors) and Gap-BOSSREDUCTION-1.
- designman: the cut ledger as the shape of the run report; the side file name and read condition once Gap-BOSSREDUCTION-1 is arbitrated.
- Then tddman or codeman on `agents/boss.md`, in the order of the risk list; the two Go tests adapted in the same commit.

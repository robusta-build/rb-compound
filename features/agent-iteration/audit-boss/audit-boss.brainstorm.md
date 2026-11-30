---
lastUpdate: '2026-11-29'
feature: audit-boss
infix: AUDITBOSS
---
# Brainstorm : Audit du Boss, ce que le Go garantit et que la prose décrit encore

Participants: bsman (autonomous)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Decision (autonomous):** for review.

Source: `features/agent-iteration/audit-boss/audit-boss.story.md`, epic `features/agent-iteration/agent-iteration.epic.md` (batch B1). Facts checked in the tree at b2a65d2: 14 `agents/*.md`, 14 `skills/*-method`, Go commands under `go/cmd/rb-compound` and `go/internal`; `harness bump`, `harness check tree`, `harness check permissions` and `harness replay report` appear in no `skills/` or `agents/` file.

---

## Acceptance Criteria challenge

Verdict per AC of the story.

- AC-AUDITBOSS-1: testable only if "règle" has a unit. Without one, two auditors count 150 or 400 rules. Weight in words is mechanical, but the weights must add up to the Boss total, or the report cannot be checked. Verdict: insufficient, a unit and a sum check are missing.
- AC-AUDITBOSS-2: testable (the command, the hook and the test file are greppable). Verdict: sufficient. One hole: the Go function may exist and be tested while nothing calls it (the four commands the prose never calls); see the edge cases.
- AC-AUDITBOSS-3: testable by grep on the five named guarantees. The list of what "nomme une commande" is not closed (a rule that cites the `Status:` line only in passing). Verdict: sufficient if the five named guarantees are the whole filter, which the AC says.
- AC-AUDITBOSS-4: testable by comparing the report with the command dispatch of `go/cmd/rb-compound`. Verdict: sufficient. "Appelant en prose" should span the fourteen methods and the Boss references, not the Boss alone.
- AC-AUDITBOSS-5: the totals per class are testable. Verdict: insufficient. The Boss total quoted in the story (12 795) is not the sum of the files read (12 737 for `SKILL.md` and its six references; 12 972 with `agents/boss.md`): the baseline must be named, see Gap-AUDITBOSS-1. And the sections `drop-roadmap-prepare` removes carry weight (`prepare.md` 1 781, `roadmap.md` 641, about 18 mentions in `SKILL.md`) that the report must show apart, or the 7 574 target cannot be read from it.
- AC-AUDITBOSS-6: testable, the four cases are concrete. Verdict: sufficient.
- AC-AUDITBOSS-7: testable with `git status` on the four trees. Verdict: sufficient. Running `go test` to check a test file covers a rule may leave artifacts in `go/`.

Business edge cases proposed to storyman:

- Proposed to storyman: Given a rule that names a Go command whose code exists and is tested but that no prose, hook or other command calls (`harness bump`), When the audit classifies it, Then it is "en partie", never "Go", and the line says that no caller triggers it.
- Proposed to storyman: Given a rule whose prose only tells the Boss to call a command (`harness stop`), When it is classed Go, Then the line gives the words that remain once reduced to the call, so `boss-reduction` reads the real gain and not the whole weight.
- Proposed to storyman: Given the Go changes after the audit (batch B2 removes the roadmap checks), When `boss-reduction` reads the report, Then the report names the commit it read, and the contradiction on `roadmap.yaml missing` is dated to it.
- Proposed to storyman: Given `SKILL.md` and `atw.md` word the same rule differently, When the audit counts it once under `atw.md`, Then the `SKILL.md` wording is listed as a duplicate to delete, with its words, not silently dropped.
- Proposed to storyman: Given the weights of every class plus the sections of `boss prepare` and `boss roadmap`, When they are added, Then the sum equals the Boss total stated in the report.
- Proposed to storyman: Given a rule held by a hook (`hooks/`) and not by a `harness` command, When it is classed Go, Then the line names the hook and its test like any command.

---

## 1. Product Role

**Problème:** The Boss prose grew by 53 % beside the Go that was meant to absorb it. No document says which rule is already guaranteed.

**Decision (autonomous):** The audit is a one-shot report, read by `boss-reduction` and by Nicolas. It is not a tool, not a living inventory, not a lint, and it fixes nothing.

**Rationale:** The epic asks for an input to a later reduction; a permanent checker would add Go and prose to maintain, the opposite of the epic.

---

## 2. Target Audience

**Problème:** Who reads the report, and with what expectation.

**Decision (autonomous):** Two readers. `boss-reduction` (an agent, B5) reads it as a worklist: per class, per rule, with weights. Nicolas reads the totals and the contradictions. The report is table-free (bullet lists, per his writing rule) and fits an agent's reading in one pass.

**Rationale:** Both readers are named by the story; layout follows the agent, the human reads the summary on top.

---

## 3. Core Problem

**Problème:** The Boss weighs more than the agent it replaced (12 795 words against 7 574, per the epic), while the harness epics moved mechanics to the Go. Nobody can tell which sentences are redundant with code, which are half covered, which are the only carrier of a rule.

**Decision (autonomous):** Solve it by classification only: three classes (Go, en partie, prose seule) plus two lists apart (contradictions, sections that leave with `drop-roadmap-prepare`).

**Rationale:** Three classes map to three reductions (replace by a call, trim and keep, keep); a finer scale would not change any decision of `boss-reduction`.

---

## 4. Unique Value Proposition

**Problème:** Alternatives: read the prose again at reduction time, or rely on the harness epics' own documents.

**Options considérées:**
- Reread at B5: no cost now, but the reader repeats the Go research for every rule and the reduction is guessed.
- Epic documents: they say what each story delivered, not what the prose still says.

**Decision (autonomous):** Do the audit once, up front, with evidence per line (command, hook, test file).

**Rationale:** The evidence column is what makes the later cut safe; it costs one reading now and none at B5.

---

## 5. Functional Scope

In:
- The Boss (`skills/boss-method/SKILL.md` and its references `atw.md`, `stop-list.md`, `decision-register.md`, `replay.md`), plus `fix-loop.md`.
- The thirteen other methods, only for rules that name `Status:`, the run report, the verdict, `bulker`, `frontmatter`.
- Reverse list of every Go command and subcommand, hooks included.
- Contradictions between prose and the state of Go; sections of `boss prepare` and `boss roadmap` listed unclassed (with weight).

Out:
- Any edit of `skills/`, `agents/`, `go/`, `hooks/`.
- Rules of the thirteen methods that name no Go guarantee.
- A recommendation of what to cut: the report classes, `boss-reduction` decides.
- `agents/boss.md` (the thin agent): its 235 words are replaced by the method body in `methods-into-agents`.

**Decision (autonomous):** Scope as the story states it, with `fix-loop.md` read for classification but weighed apart from the Boss, since `methods-into-agents` moves it to `compound-routine`.

**Rationale:** The 7 574 target counts what stays in the Boss; `fix-loop.md` does not.

---

## 6. Core Features

### Feature: Rule inventory of the Boss

**Capability:** One line per rule: statement, place (file and section), class, weight in words.

**Acceptance Criteria:** AC-AUDITBOSS-1, AC-AUDITBOSS-6 (from the story)
- Proposed to storyman: Given a rule written in `SKILL.md` and `atw.md`, When counted, Then once, under `atw.md`, the other wording listed as duplicate.
- Proposed to storyman: Given every class and the apart lists, When added, Then the sum is the stated Boss total.

**Test Approach:** Recount with `wc -w` per file and compare to the sum of weights; spot-check ten rules chosen at random against the prose.

---

### Feature: Evidence for Go and partial rules

**Capability:** Each Go or partial line names the command or hook and the test file, and says what part stays in prose.

**Acceptance Criteria:** AC-AUDITBOSS-2 (from the story)
- Proposed to storyman: Given a command with code and test but no caller, When classed, Then "en partie", the missing caller named.

**Test Approach:** Grep each named command and each named test file; reject the report if one does not exist. Read the test body of a sample of five to check it covers the rule and not a neighbour.

---

### Feature: Rules of the other thirteen methods

**Capability:** Same lines for rules that name a Go guarantee; nothing else listed.

**Acceptance Criteria:** AC-AUDITBOSS-3 (from the story)

**Test Approach:** Grep the five guarantees across `skills/*-method/SKILL.md` and compare the hits with the lines of the report; a hit absent from the report, or a line with no hit, fails.

---

### Feature: Reverse list of Go commands

**Capability:** Every command and subcommand with its prose caller, or "jamais appelée" and its other user (hook, human, command).

**Acceptance Criteria:** AC-AUDITBOSS-4 (from the story)

**Test Approach:** Derive the command list from the dispatch code, independently of the report, and diff. Expected never-called hits include the four of the story.

---

### Feature: Totals and contradictions

**Capability:** Words per class, words of the sections that leave, the contradictions apart (first known: `roadmap.yaml missing` against motive 5 in `fix-loop.md`).

**Acceptance Criteria:** AC-AUDITBOSS-5, AC-AUDITBOSS-6 (from the story)
- Proposed to storyman: Given the Go changes in B2, When the report is read, Then it names the commit it read.

**Test Approach:** Sum check; each contradiction cites the prose line and the Go file; replay `harness check boundaries` on a repository with no `roadmap.yaml` to confirm the known one.

---

### Feature: Read-only guarantee

**Capability:** The report is the only file the audit creates.

**Acceptance Criteria:** AC-AUDITBOSS-7 (from the story)

**Test Approach:** `git status --short` before and after, restricted to `skills/ agents/ go/ hooks/`; empty difference.

---

## 7. Critical Edge Cases

Listed in the AC challenge above as proposals to storyman; the one not repeated there:

- Given an uncommitted change on `skills/boss-method/SKILL.md` in another checkout (the epic names it as a prerequisite of `methods-into-agents`), When the audit reads this worktree, Then it reads the committed version and says so in its header.

**Decision (autonomous):** No edge case beyond those proposals.

**Rationale:** The domain of an audit is small; the risks are in counting and classifying, covered above.

---

## 8. Non-Functional Constraints

- Read-only on four trees; the repository is public: no other project's name and no absolute home path in the report (`~/` for home).
- Cost: one reading pass of about 13 000 words plus a grep of the Go, no tooling written.
- No time constraint; it gates B2 only by the epic's order.

**Decision (autonomous):** Hand reading assisted by grep and `wc`, no script added to the repository.

**Rationale:** A script would be Go or shell to maintain for a one-shot; any script stays in the scratchpad and is not delivered.

---

## 9. External Dependencies

None outside the repository: git, grep, `wc`, and optionally `go test` on the existing tests.

**Decision (autonomous):** `go test` is not required: a test file covers a rule when its test name and body say so. If run, the tree is checked clean afterwards.

**Rationale:** The audit classifies by reading; running the tests would only prove they pass, which is not the question.

---

## 10. Major Risks

- Classifying by the name of the command and not by what the Go checks: a rule marked Go whose code covers a corner of it. Mitigation: AC-AUDITBOSS-6 already forces "en partie"; the evidence line names the tested case.
- Subjective rule unit: see OQ-AUDITBOSS-2.
- Staleness: B2 changes the Go before B5 reads the report. Mitigation: the report names its commit.
- The report becomes a maintained document. Mitigation: it is historical like a brainstorm; `boss-reduction` consumes it and no one updates it.

**Decision (autonomous):** Accept the residual subjectivity; the evidence per line lets Nicolas contest a class.

**Rationale:** A fully mechanical classification does not exist for prose.

---

## 11. Boundaries

No API is touched: the story states it, and the check agrees. The audit crosses four packages of the plugin in read-only mode and creates no code.

- `skills` (Boss and thirteen methods), `agents` (read for the thin agent): read.
- `go` (`cmd/rb-compound`, `internal/harness`, `hook`, `bulker`, `frontmattercmd`, `frontmatter`) and `hooks`: read, with their tests.
- Written: the report file only, in `features/agent-iteration/audit-boss/`.

Dependencies go one way, from the report to what it reads; nothing reads the report in code. No block, no figure.

**Decision (autonomous):** No Boundaries block.

**Rationale:** There is no API to name; a block would invent one.

---

## Next Steps

- `rb-compound:storyman update audit-boss with brainstorm`: add AC for the rule unit (OQ-AUDITBOSS-2), the sum check, the named commit, the "no caller" class, the weight of the apart sections, and the duplicate listing; fold OQ-AUDITBOSS-3 and OQ-AUDITBOSS-4.
- Nicolas arbitrates Gap-AUDITBOSS-1 (counting reference for the Boss total).
- Then codeman writes the report, read-only (no `designman`: no API, no design).

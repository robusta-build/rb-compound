---
lastUpdate: '2026-11-03'
infix: PREPARESCOPE
---
# Brainstorm: prepare-scope

**Participants:** bsman (autonomous)
**Source:** [prepare-scope.story.md](prepare-scope.story.md), `agents/boss.md` (§Input, §Pipeline Overview, §Phase 2, end of §Phase 5), `agents/fixman.md`, [compound-plugins.fix.md](../compound-plugins.fix.md), archived `../__done/boss-prepare/` and `../__done/all-the-way/`

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Décision (autonome):** for review.

Keys start at 4: OQ-PREPARESCOPE-1 to 3 were the story's own, already decided and folded.

## Acceptance Criteria challenge

Verdict per AC:

- AC-PREPARESCOPE-1 — testable, business language. Silent on the empty entries that need no human (`decide`, `nothing`): left empty, they would hold the approval of AC-PREPARESCOPE-3 with nothing for Nicolas to answer (OQ-PREPARESCOPE-5).
- AC-PREPARESCOPE-2 — testable. Does not cover a story that has a brainstorm but no design, the case where the brainstorm fold is the pending intermediate step (OQ-PREPARESCOPE-6).
- AC-PREPARESCOPE-3 — testable. "toutes les entrées … sont tranchées" uses the human's verb for agent-signed entries too: read it "sans entrée `ask` en attente", the condition of boss Phase 5. No retry `designman update` on a failed check: the design stays DRAFT and the next `boss <feature>` runs the retry of Phase 5 step 3. A story reopened over an IMPLEMENTED design is not covered (OQ-PREPARESCOPE-7).
- AC-PREPARESCOPE-4 — not testable as written: the fix format has no field saying an entry is arbitrated (Gap-PREPARESCOPE-4), and "qui nomme la cible" has no greppable anchor in an entry (OQ-PREPARESCOPE-9). "selon le cycle de fix" brings docman and archiman, absent from the agents listed in the story's Boundaries.
- AC-PREPARESCOPE-5 — testable. Commits follow boss §Commits and the fix cycle: one `docs(<scope>)` commit for folds and approvals, one commit per fix (code, fix document, docs together).
- AC-PREPARESCOPE-6 — testable, three cases in one AC: split into three Given/When/Then. The bulk case does not say whether the rest of the target is still prepared (OQ-PREPARESCOPE-10). `until <step>` and `atw` with prepare are not covered (OQ-PREPARESCOPE-8).

Missing business edge cases, proposed to storyman:

- Given an APPROVED design whose filled Resolution changes a contract, When prepare folds it, Then the design returns to DRAFT and is approved again under the conditions of AC-PREPARESCOPE-3.
- Given an arbitrated fix whose tests are still red after two retries, When prepare runs it, Then a `wip` commit is made, `Fixed:` stays empty, and the report names the fix as blocking instead of the next boss command.
- Given an epic target whose À faire holds several batches, When prepare runs, Then only the current batch and the epic itself are prepared (epic decision of 2026-11-03).
- Given `boss atw prepare <x>`, When it is read, Then it is refused with the accepted forms, nothing written.
- Given `boss prepare <x> until <step>`, When it is read, Then it is refused, nothing written (OQ-PREPARESCOPE-8).
- Given a story with a brainstorm and no design, When prepare passes, Then `storyman update <story> avec brainstorm` runs and the report names the missing design and `boss <feature>` (OQ-PREPARESCOPE-6).

Correction proposed to storyman: add docman and archiman to the agents of the story's Boundaries, as the fix cycle of AC-PREPARESCOPE-4 calls them.

---

## 1. Product Role

prepare is the housekeeping pass before a boss run: fold, approve, apply an arbitrated fix, commit. It is not a pipeline stop, not a document writer, not an arbiter.

**Décision (autonome):** prepare leaves the phases and lives in its own section of `agents/boss.md`.

**Rationale:** a command that writes no document has nothing to do with phases 3 to 5, so `<stop>` and "stop here on prepare" disappear.

---

## 2. Target Audience

Nicolas, from the project checkout, before launching `boss <feature>` or `boss <epic> batch <Bn>`; the main agent when Nicolas asks it.

**Décision (autonome):** one persona, no change.

**Rationale:** prepare is a manual chore made automatic for its single user.

---

## 3. Core Problem

The delivered contract writes story, brainstorm and design, from a paraphrase of the brief. Nicolas wants the opposite: only the small steps he does by hand between the arbitration and the run.

**Décision (autonome):** follow Nicolas's words of 2026-11-03 verbatim; the previous contract is not reintroduced in any form.

**Rationale:** the epic's structuring decision already said "updates, folds, passages de statut"; only the delivery drifted.

---

## 4. Unique Value Proposition

After answering the `ask` entries, one command leaves the target ready: answers folded, designs approved, fixes applied, commits done. Nicolas then launches the batch.

**Décision (autonome):** value measured as "only the boss command left to type".

**Rationale:** it is the story's "afin qu'il".

---

## 5. Functional Scope

In:

- fold every filled Resolution through its owner: storyman, `storyman update avec brainstorm`, designman, epicman, `storyman update <epic> [Bn]`;
- sign `lgtm (boss)` on empty entries sorted `decide` or `nothing` (OQ-PREPARESCOPE-5);
- approve a design DRAFT under the Phase 5 check, never retry it;
- implement the arbitrated open fixes of the target, one after the other, through the fix cycle;
- commit on the target's branch, never push; log in `decisions-and-questions.md` as every boss run does.

Out:

- creating a story, brainstorm or design; any bsman or creating designman call;
- answering an `ask` entry (no atw);
- running `bulkman` or `bulker`;
- correcting a defect prepare finds itself: named in the report, for fixman;
- `storyman done`, `storyman submit`, any code outside an arbitrated fix.

Order inside one run: folds, then approvals, then fixes.

**Décision (autonome):** the list above, closed.

**Rationale:** each item is a step Nicolas named or an existing boss rule needed to reach it.

---

## 6. Core Features

### Feature: Fold the answers

**Capability:** route every filled Resolution of the target's epic, stories, brainstorms and designs to its owner; sign the empty non-`ask` entries; leave the empty `ask` entries untouched.

**Acceptance Criteria:** AC-PREPARESCOPE-1 (testable, gap on non-`ask` entries)
- Proposed to storyman: Given an empty entry sorted `decide`, When prepare passes, Then it is signed `lgtm (boss)` and folded by its owner in the same run (OQ-PREPARESCOPE-5).

**Test Approach:** dry run of `boss prepare` on a fixture story with one human Resolution, one empty `decide` and one empty `ask`; diff of the documents after the run.

---

### Feature: Report the missing documents

**Capability:** name each absent story, brainstorm or design and the boss run that will write it; write none.

**Acceptance Criteria:** AC-PREPARESCOPE-2 (testable)
- Proposed to storyman: the brainstorm-without-design case (OQ-PREPARESCOPE-6).

**Test Approach:** run on a batch holding a "story à écrire" line and a bare story; check that `git status` shows no new file.

---

### Feature: Approve the designs

**Capability:** flip DRAFT to APPROVED (`validated by boss`) when every story AC is cited verbatim, `## Boundaries` is not empty and no `ask` is pending; otherwise report why.

**Acceptance Criteria:** AC-PREPARESCOPE-3 (testable, wording "tranchées" to align)
- Proposed to storyman: the contract-changing fold and the reopened story (OQ-PREPARESCOPE-7).

**Test Approach:** two fixture designs, one passing the check, one missing an AC; read the Status lines and the report.

---

### Feature: Apply the arbitrated fixes

**Capability:** for each open fix entry of the target that Nicolas arbitrated, tddman or codeman implements and stamps `Fixed:`, then docman and archiman on the stale lines, then one commit.

**Acceptance Criteria:** AC-PREPARESCOPE-4 (not testable until Gap-PREPARESCOPE-4 is settled)
- Proposed to storyman: the red-tests case above.

**Test Approach:** fixture fix document with one arbitrated and one non-arbitrated open entry; only the first is stamped and committed.

---

### Feature: Commit and report

**Capability:** commit the writes on the target's branch, then report folded, approved, fixed, `ask` pending, next command; or "rien à préparer" with no commit; or a refusal.

**Acceptance Criteria:** AC-PREPARESCOPE-5, AC-PREPARESCOPE-6 (testable; AC-6 to split)

**Test Approach:** `git log` and report read after each fixture run, plus the three AC-6 cases and the two refusals proposed above.

---

## 7. Critical Edge Cases

Listed in the Acceptance Criteria challenge: contract-changing fold, red fix, several batches, `atw` and `until` refusals, brainstorm without design. The bulk-only answer is settled by OQ-PREPARESCOPE-10, the reopened story by OQ-PREPARESCOPE-7.

**Décision (autonome):** no further case; input errors stay with the §Input refusals.

**Rationale:** the rest is covered by the existing boss rules prepare reuses.

---

## 8. Non-Functional Constraints

- Never push; stage by explicit path; no AI attribution line.
- Read-only Phase 2 first: a refusal or "rien à préparer" switches no branch and writes nothing.
- Code only through the fix cycle, one fix after the other.

**Décision (autonome):** reuse boss §Commits and Phase 1 unchanged.

**Rationale:** prepare already holds boss's commit authorization (story Contexte).

---

## 9. External Dependencies

Agents storyman, designman, epicman, tddman, codeman, docman, archiman, all with unchanged APIs. Files read: `*.fix.md`, `<epic>.bulk.md` (read only, to detect an answer not yet resolved).

**Décision (autonome):** no new dependency.

**Rationale:** every call is an existing update mode.

---

## 10. Major Risks

- Drift back: a later edit reads "prepare" as "prepare the documents" again. The frontmatter description, §Input examples, CLAUDE.md step 5, README and the epic decision all carry the old wording (story Documentation updates); missing one keeps the paraphrase alive.
- A fix applied without Nicolas's arbitration, since nothing in the fix format marks it (Gap-PREPARESCOPE-4).

**Décision (autonome):** grep `prepare` across `agents/`, `README.md`, `CLAUDE.md` and the epic at submit, as part of the documentation plan.

**Rationale:** the story already lists the five places; the grep checks none was forgotten.

---

## 11. Boundaries

### CLI API of agent `boss` — modified

Client code: Nicolas, or the main agent, from the project checkout.

```
boss prepare <feature> | <epic> [batch <Bn>]        # new section, outside phases 3-5

refused, nothing written:
  boss atw|all the way prepare <x>                  # unchanged
  boss prepare <x> until <step>                     # new (OQ-PREPARESCOPE-8)
  boss prepare new story <name>, unknown target     # unchanged

calls (unchanged APIs):
  storyman update <feature> [avec brainstorm] | storyman update <epic> [Bn]
  designman update <story>, epicman update <epic>
  tddman | codeman, then docman, archiman           # fix cycle only
never calls: storyman create, bsman, designman create, bulkman, bulker

reads:  *.fix.md, <epic>.bulk.md
writes: Resolution lgtm (boss), design Status line, commits

reply: report — folded, approved, fixed, ask pending, next command
       | "rien à préparer" | "lance bulkman resolve <epic> d'abord" | refusal
```

Dependencies go one way: boss calls the agents, none calls boss. `boss <feature>` and `boss <epic> [batch <Bn>]` are unchanged.

---

## Open Questions & Gaps

---

## Next Steps

- `storyman update prepare-scope avec brainstorm`: AC-3 wording, AC-6 split, the six edge cases, docman and archiman in the Boundaries, the signed entries.
- Nicolas arbitrates Gap-PREPARESCOPE-4 before the design; designman assumes its Proposition meanwhile.
- `designman prepare-scope`, then the rewrite of `agents/boss.md` and the four documentation places of the story.

---
lastUpdate: '2026-11-23'
infix: COMPOUNDDOGFOOD
---
# Brainstorm : Compound développé dans son propre dépôt

**Participants :** bsman (autonomous)
**Source :** [compound-dogfood.story.md](compound-dogfood.story.md)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Décision (autonome):** for review.

User decisions already in the story and not reopened: simple copy with fresh history in rb-compound, `rooftop/` and the `.docx` stay out, sweeps reading the `~/.claude` history are dropped or SKIP, no client or third-party name enters rb-compound, features are removed from `~/.claude` only once the copy is committed and its sweeps pass. Client names are referred to generically in this document.

---

## Acceptance Criteria challenge

Verdict per AC of the story.

- AC-COMPOUNDDOGFOOD-1: testable (list a directory), business language. Insufficient on one point: "hors des mentions historiques de documents personnels" is not checkable without a list. Proposed to storyman: name the files that may keep a mention.
- AC-COMPOUNDDOGFOOD-2: testable by a session, but "le plugin chargé est le code du checkout" has no observable. Proposed: the check is the marketplace entry `robusta-build` resolving to the checkout path.
- AC-COMPOUNDDOGFOOD-3: testable by grep. The list of allowed leftovers (forbidden strings under sweep control, « Fait », `decisions-and-questions.md`) is closed, which is good. Sufficient.
- AC-COMPOUNDDOGFOOD-4: testable by a link walker. Sufficient; it must also cover links from copied features to features that stay (see AC-7).
- AC-COMPOUNDDOGFOOD-5: testable. Weak point: "classé SKIP" has no stated reason format; a silent SKIP hides a lost guarantee. Proposed: each SKIP prints which pass was dropped and why.
- AC-COMPOUNDDOGFOOD-6: testable only as a grep for a listed set of names. "Aucun secret" has no tool or pattern. The name list is the story's own (client names); forbidden-string fixtures inside sweeps are a hole (see Axis 7).
- AC-COMPOUNDDOGFOOD-7: bundles four cases in one criterion; a failure cannot be located. Proposed: split per case. Testable each.

Business edge cases missing, proposed to storyman:

- Given a sweep that holds a client name as a forbidden-string fixture, When the copy is scanned for client names, Then the fixture is rewritten with a neutral placeholder and the sweep still detects the forbidden shape.
- Given a feature in the copy whose design cites a commit hash of `~/.claude`, When rb-compound is public, Then the hash is kept as text but no pass resolves it.
- Given a copy committed in rb-compound, When a sweep fails after the copy, Then the features are not removed from `~/.claude` and the copy is amended, not the removal started.
- Given the same feature edited in `~/.claude` between the copy and the removal, When the removal runs, Then the difference is detected and blocks the removal.
- Given `compound-plugins-epic` links the stories that stay in `~/.claude` (`trwg`, `toolman-epic`), When the links are followed from rb-compound, Then each is reported, never rewritten (AC-7), and the report lists them.
- Given a document that quotes a personal path inside an example (not a reference), When paths are rewritten to repo-relative, Then the example is rewritten too, unless a sweep controls that exact string.

---

## 1. Product Role

Problem: Compound features are private files outside the code they describe.

Décision (autonome): the feature is a one-time relocation plus a path-rule change. It is not a new tool, not a sync mechanism, not a history migration.

Rationale: the story asks for a copy; anything ongoing would be a second product.

---

## 2. Target Audience

Persona: Nicolas, sole maintainer; secondary: any reader of the public repo.

Décision (autonome): design for the maintainer's workflow first; the public reader only matters for AC-6 (nothing private leaks) and for documents that read without `~/.claude`.

Rationale: public readership is a constraint, not a use case.

---

## 3. Core Problem

Problem: one feature is delivered in two PRs, two repos; sessions in `~/.claude` do not load the plugin in progress by default; the public repo cannot show its own method.

Décision (autonome): solve the location only. The marketplace folder entry already loads the checkout, so no plugin change.

Rationale: the story states the marketplace already points to the checkout.

---

## 4. Unique Value Proposition

Décision (autonome): the value is dogfooding: Compound's method runs on Compound's repo, features and sweeps next to the code they check. No alternative (git submodule, symlink) kept.

Options considered:
- Submodule or symlink from `~/.claude`: keeps two repos, same two-PR flow.
- Copy with fresh history: one repo, one PR; loses blame on moved documents, accepted by the user.

Rationale: only the copy removes the two-PR flow.

---

## 5. Functional Scope

In: copy of the listed features, `__done/` entries and the 19 sweeps; path rewrite; sweep adaptation (SKIP or drop of history passes, neutral fixtures); sensitive-name scan; link check; removal from `~/.claude` after green; doc updates of the story.

Out: `rooftop/`, the `.docx`, features that stay, rebuilding history-based passes, any branch creation.

Décision (autonome): keep the story's cut. Count correction: the story says twenty sweeps; the tree holds 19 `*.test.sh` under `compound-plugins-epic/*/tests`.

Rationale: scope is already arbitrated; only the numbers diverge (see the Gap).

---

## 6. Core Features

### Feature: Copy with a collision guard

Capability: copy the listed directories into `rb-compound/features/`; stop if a feature name already exists on either side.

Acceptance Criteria: AC-COMPOUNDDOGFOOD-1, AC-COMPOUNDDOGFOOD-7 (same-name case).
- Proposed to storyman: Given `rb-compound/features/` already holds a directory of the same name, When the copy starts, Then nothing is copied and the name is reported.

Test Approach: scripted dry run on a temporary copy of both trees; one collision fixture.

---

### Feature: Path rewrite

Capability: replace `~/.claude`, `$HOME/.claude`, `/Users/nicolaszozol` by repo-relative paths (OQ-COMPOUNDDOGFOOD-5 in the story, decided: relative paths, `<checkout>` in sweeps), except strings a sweep controls.

Acceptance Criteria: AC-COMPOUNDDOGFOOD-3, AC-COMPOUNDDOGFOOD-7.
- Proposed to storyman: Given a forbidden form controlled by a sweep (`~/`, `$HOME` in agents), When the rewrite runs, Then the sweep file keeps it and the sweep still passes.

Test Approach: grep for the three strings after the rewrite; the remaining hits are compared with the closed list of AC-3.

---

### Feature: Sweep adaptation

Capability: each sweep passes from rb-compound with `<checkout>`, or prints SKIP with a reason; passes that read `~/.claude` history are dropped or SKIP.

Acceptance Criteria: AC-COMPOUNDDOGFOOD-5, AC-COMPOUNDDOGFOOD-7 (`skeleton-sweep` keeps its B3 failure, not counted as regression).
- Proposed to storyman: Given a sweep with no pass left after dropping, When it runs, Then it prints one SKIP line and exits zero.

Test Approach: run the 19 sweeps from the checkout; compare with the baseline results captured in `~/.claude` before the copy.

---

### Feature: Sensitive-name scan

Capability: grep the copied tree for the story's client and third-party names and for secret patterns before the first push.

Acceptance Criteria: AC-COMPOUNDDOGFOOD-6.
- Proposed to storyman: the edge case on forbidden-string fixtures above.

Test Approach: scripted grep with the name list held outside the repo (a list in the public repo would itself leak the names).

---

### Feature: Link check

Capability: walk relative links from `features/`; report links to features that stayed.

Acceptance Criteria: AC-COMPOUNDDOGFOOD-4, AC-COMPOUNDDOGFOOD-7.

Test Approach: link walker over `*.md`, including `__done/`.

---

### Feature: Removal after green

Capability: delete the moved features from `~/.claude` only when the copy is committed in rb-compound and the sweeps pass.

Acceptance Criteria: AC-COMPOUNDDOGFOOD-1.

Test Approach: a final listing of `~/.claude/features/` against the "Reste" list of the story.

---

## 7. Critical Edge Cases

Décision (autonome): the proposals of the Acceptance Criteria challenge are the list. The most dangerous: client names embedded as forbidden-string fixtures in sweeps (the boss-agent sweep carries one), because AC-6 rereads documents and may miss shell fixtures. The sweeps also cite a personal first name and a personal project as forbidden strings.

Rationale: they are in the files to copy and are exactly what AC-6 forbids.

---

## 8. Non-Functional Constraints

- Security: no secret, no client name, no absolute personal path in the public repo; scan before push.
- Cost: one scripted pass, no recurring cost.
- Reversibility: the copy is committed on the current branch of rb-compound; the removal in `~/.claude` comes after, so a failed copy loses nothing.
- Compliance: documents previously private become public; the user already accepted this.

Décision (autonome): the scan list lives outside the repo.

Rationale: a list of names inside the public repo defeats the scan.

---

## 9. External Dependencies

- git, bash, grep on both checkouts.
- The marketplace `robusta-build`, already a folder marketplace on the checkout.
- No network, no third-party service.

Décision (autonome): none to add.

---

## 10. Major Risks

- A client name survives in a sweep fixture or a design example and is pushed (high impact, irreversible once public).
- A link to a staying feature is rewritten silently and points to nothing.
- Sweep counts (19 vs 20, 9 vs more) differ from the story, so the SKIP cut is applied to the wrong files.
- Features edited in `~/.claude` during the move diverge from the copy.

Décision (autonome): mitigate with the scan, the link report, a baseline run of the sweeps before the copy, and a diff check before removal.

Rationale: each risk has a cheap mechanical check.

---

## 11. Boundaries

The story says no API is touched. The only contract that changes location is the sweep CLI; its form stays.

Dependencies: sweeps (client code) read the checkout `rb-compound`; nothing in `rb-compound` runtime depends on `features/`.

### CLI API of sweeps in `rb-compound/features/compound-plugins-epic/*/tests` — modified

Client code: Nicolas, or `boss` running `nxt` from the checkout.

```
bash <sweep>.test.sh <checkout>
  rulesplugin   : bash rulesplugin-sweep.test.sh <checkout> <rb-business-rules>
  pluginrollout : bash pluginrollout-sweep.test.sh <checkout> <second-repo>
exit 0 : every pass green or SKIP
exit 1 : at least one pass failed
stdout : one line per pass, PASS | FAIL | SKIP <reason>
```

Names read from the tree: `skeleton-sweep.test.sh`, `pluginrollout-sweep.test.sh`, `rulesplugin-sweep.test.sh`, `bossagent-sweep.test.sh`. New: the SKIP reason on stdout (a sketch of the format, to confirm in the design). Exit codes and stdout format are guessed from the story and need reading in the design.

---

## Open Questions & Gaps

---

## Next Steps

- `rb-compound:storyman update compound-dogfood avec brainstorm`: split AC-7 per case, name the files allowed to keep a personal mention (AC-1), add the observable for AC-2, add the SKIP reason (AC-5), integrate the edge cases above.
- Recount the sweeps and their history dependence (Gap-COMPOUNDDOGFOOD-1), then `rb-compound:designman` for the scripts: copy, rewrite, scan, link walker, removal check.
- Capture a baseline run of the 19 sweeps in `~/.claude` before any copy.

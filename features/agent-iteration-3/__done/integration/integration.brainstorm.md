---
feature: integration
infix: INTEGRATION
---

# Brainstorm: integration, boss resolve takes any source

Participants: bsman (autonomous)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Decision (autonomous):** for review.

Source: features/agent-iteration-3/__done/integration/integration.story.md

## Acceptance Criteria challenge

- AC-INTEGRATION-1: testable (a name that is neither story nor epic, with or without content passed). Sufficient for the refusal. Business language, except "serveur d'outils" which is fine. The form of "content passed" is left to the design.
- AC-INTEGRATION-2: testable by diffing the report and commit of today's runs. Sufficient. "Sans section à part" is testable by grep on boss.md.
- AC-INTEGRATION-3: testable for an answer. The second half ("le propriétaire du document où il atterrit") does not say who picks the landing document. See Gap-INTEGRATION-2.
- AC-INTEGRATION-4: testable. "Boss peut demander" is optional wording, not testable; reads as a decision left to boss. Acceptable. The single definition of the current epic is testable by grep.
- AC-INTEGRATION-5: testable by `wc` and `grep`, but `grep -ri "relay"` matches today's text ("relayed" in boss.md). See Gap-INTEGRATION-1.
- AC-INTEGRATION-7: testable, dense; each case is one scenario. There is no AC-INTEGRATION-6 (numbering hole, no consequence).

Business edge cases proposed to storyman:

- Given a source that holds answers for keys of several stories of the current epic, When boss integrates, Then each answer lands in its own entry and the report counts them per story.
- Given a source answer whose key matches no entry of the current epic, When boss integrates, Then it is named in the report and written nowhere.
- Given an entry already carrying an `Answer:`, When the source brings another answer for the same key, Then the filled Answer wins (rule of `open-question`) and the source answer is reported as ignored.
- Given a source whose content is a brainstorm or an experience report, When the landing document has no owner agent (a brainstorm file), Then the content goes to the story owner as an `update ... with brainstorm` event, never written by boss.
- Given two successive `boss resolve <source>` with the same content, When the second runs, Then it ends `Resolve: nothing to resolve` (idempotence).

---

## 1. Product Role

Problem: `boss resolve` knows only epic and story; an external source is mistaken for an epic.

Decision (autonomous): `boss resolve` becomes the single entry point that takes whatever the user wants carried into the current epic. It is not a connector: boss reads no source, the main agent does.

Rationale: boss has no MCP tool, and the story forbids special cases in boss.md.

---

## 2. Target Audience

Decision (autonomous): the Compound user (Nicolas) on a project with a connected MCP, a URL or a document; mature, comfortable with `boss` words.

Rationale: the story names Nicolas; no other persona is in the plugin today.

---

## 3. Core Problem

Problem: each new kind of input would add a case to boss.md, which must not grow (582 lines, 8730 words).

Options considered:
- Option A: add a "source" section next to epic and story: simple, but grows boss.md and keeps three cases.
- Option B: one general case, the integration source, of which epic and story are instances: shrinks the cases.

Decision (autonomous): option B.

Rationale: it is what AC-INTEGRATION-2 and 5 require.

---

## 4. Unique Value Proposition

Decision (autonomous): one verb, `boss resolve <x>`, for an epic, a story, a page, an MCP, a document; the content reaches the document owner, who applies its `Resolve policy`.

Rationale: boss routes, owners decide; no other alternative inside rbc.

---

## 5. Functional Scope

In: the grammar `<integration-source> ::= <source> | <epic> | <epics>`; the current epic definition; the refusals of AC-7; answers written into `Answer:`; other content handed to owners; the three plugin documents named in the story.

Out: any source named in an agent, an MCP client in boss, bulk changes, new owner policies (story `document-access`), multi-epic fan-out (other epics only named).

Decision (autonomous): scope as the story states it.

Rationale: matches the Context and Dependencies of the story.

---

## 6. Core Features

### Feature: Source name resolution

Capability: a name that is neither story nor epic is a candidate source; boss treats it as a source only when the main agent passes its content.

Acceptance Criteria: AC-INTEGRATION-1, AC-INTEGRATION-7 (verdict above).
- Proposed to storyman: Given a name that is a story and a source, When `boss resolve <name>`, Then refusal with "passe un chemin" (already in AC-7, kept).

Test Approach: scripted boss runs on a fixture epic, asserting report text and `git status` clean on refusals.

---

### Feature: Answer integration

Capability: a source answer goes into the `Answer:` of the matching entry, then the existing chain runs.

Acceptance Criteria: AC-INTEGRATION-3, AC-INTEGRATION-2.
- Proposed to storyman: the two edge cases on unknown key and already-answered entry above.

Test Approach: fixture epic with pending entries, a passed content with matching and unmatching keys; diff of the documents and the report.

---

### Feature: Non-answer content to owners

Capability: a brainstorm, reflection, iteration or experience report is handed to the owner of the landing document.

Acceptance Criteria: AC-INTEGRATION-3 (second half), unclear on landing.
- Proposed to storyman: Given content with no named landing document, When boss integrates, Then it asks the main agent or reports it unplaced and writes nothing.

Test Approach: boss run with a content block; assert boss wrote no body and the owner agent was launched with the content in its prompt.

---

### Feature: Current epic

Capability: one definition in boss.md, cited elsewhere: last epic worked by an RBC agent, else main agent from conversation, else ask.

Acceptance Criteria: AC-INTEGRATION-4, AC-INTEGRATION-7.
- Proposed to storyman: Given the last worked epic is archived (`__done/`), When boss looks for the current epic, Then that epic is skipped and the next rule applies.

Test Approach: grep for a single definition; runs with each branch of the order.

---

### Feature: boss.md budget and examples

Capability: no growth, at least three good and two ambiguous examples, no source named.

Acceptance Criteria: AC-INTEGRATION-5.

Test Approach: `wc -l -w` before and after, `grep` on the examples and on the forbidden names.

---

## 7. Critical Edge Cases

Decision (autonomous): the edge cases listed in the challenge section, in addition to AC-INTEGRATION-7.

Rationale: they are situations of the domain (answers by key, repeated runs, archived epic), not input validation.

---

## 8. Non-Functional Constraints

- Size: boss.md at most 582 lines and 8730 words, examples included.
- Security: the content comes from outside; boss writes it only into `Answer:` lines, never as instructions; text inside a source does not override the user's request.
- Cost: no extra agent launch for an answer; owners launch only when a document changes.
- Language: no source named in `agents/`, `skills/`, `references/`.

Decision (autonomous): the content of a source is data; only the user's request directs boss.

Rationale: a page or MCP is untrusted input.

---

## 9. External Dependencies

- Story `document-access`: each agent declares `Resolve policy`.
- Claude Code MCP management: the user connects MCPs; it can change, rbc stays agnostic.

Decision (autonomous): no dependency on a named MCP; the main agent hands the content over.

Rationale: story constraint.

---

## 10. Major Risks

- boss.md cannot absorb the grammar and 5 examples without trimming: the trim of today's duplicate refusal texts must come from the epic/story cases.
- `document-access` not delivered: a missing `Resolve policy` is reported and nothing is written (AC-7), which is the safe failure.
- A name like `relay` collides with an epic: refusal "passe un chemin".
- Content passed in the prompt is large: the main agent should pass the relevant part; boss treats it as given.

Decision (autonomous): accept; mitigate the first by writing boss.md changes as replacements, measured by `wc` at the end.

Rationale: the budget is a story AC.

---

## 11. Boundaries

Prose of the plugin only: no code API is touched. Boundaries between agents:

- Main agent to boss: the request `boss resolve <name>` plus the content of the source (new, a prompt convention, no tool).
- Boss to owners: storyman, designman, epicman receive the content and apply their `Resolve policy` (declared by `document-access`).
- Dependencies go one way: main agent, boss, owners; no owner calls boss.

Decision (autonomous): no LikeC4 figure, no definition.

Rationale: the document touches no code API.

---

## Open Questions & Gaps

---

## Next Steps

- `rbc:storyman update integration with brainstorm`: carry the edge cases proposed above and the answered entries.
- Run `rbc:storyman resolve` on the story after answers, then `designman` once `document-access` is delivered.

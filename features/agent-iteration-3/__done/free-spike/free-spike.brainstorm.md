---
feature: free-spike
infix: FREESPIKE
---
# Brainstorm : free-spike

Participants: bsman (autonomous)

Source: features/agent-iteration-3/__done/free-spike/free-spike.story.md

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Décision (autonome):** for review.

Prior decisions taken as given: OQ-FREESPIKE-1 (a spike is not a story, no declaration) and OQ-FREESPIKE-2 (the story becomes the removal of the spike notion from the agents), both already resolved in the story.

## Acceptance Criteria challenge

Code read: `agents/boss.md` line 287 (launch rule), `agents/codebot.md` lines 3, 11, 19, 45, 80. No other file cites spike (`skills/`, `README.md`, `hooks/`, `go/`).

- AC-FREESPIKE-4: testable by grep (no `spike` key or marker in a story or in a gate). Sufficient. Business language: yes.
- AC-FREESPIKE-5: testable by reading codebot. Sufficient only if the whole file is read: codebot cites spike in five places, the story's Documentation updates list three.
- AC-FREESPIKE-6: testable by reading boss. Sufficient. Business language: yes.

Business edge cases proposed to storyman:

- Given une story sans design file dont l'API est claire, When boss choisit l'agent de code, Then il lance codebot quand même: l'absence de design suffit, la clarté de l'API n'entre pas dans le choix.
- Given une story qui a un design file, When l'API se révèle encore floue en cours de code, Then tddman continue; le retour vers codebot n'existe pas, il passe par un nouveau design.
- Given du code écrit à côté, hors pipeline, When Nicolas le committe tel quel, Then aucune gate ne l'arrête, parce que ce code n'est pas une story et qu'aucun agent n'est lancé.
- Proposed to storyman: ajouter aux Documentation updates les trois autres mentions de `agents/codebot.md` (ligne 11 « Often the work is a spike », ligne 45 « A spike follows the same rules »), pour que AC-FREESPIKE-5 soit couvert en entier.

---

## 1. Product Role

Problem: the harness must stay out of the spike subject.

**Décision (autonome):** the harness knows no spike. codebot is the code-first agent for a story without design. Not a spike agent, not a bypass of the gates.

**Rationale:** a spike is code made aside, outside the pipeline, so the pipeline has nothing to say about it.

---

## 2. Target Audience

**Décision (autonome):** Nicolas, as sole operator of the harness, and the agents boss, codebot, tddman that read these two files.

**Rationale:** nobody else reads these agent definitions.

---

## 3. Core Problem

Problem: the word spike in two agents suggests a gate-free path inside the pipeline, which contradicts the decision of 2026-12-11 (a spike passes no gate by definition).

**Décision (autonome):** remove the word and the branches that depend on it.

**Rationale:** one concept removed costs less than one concept declared and policed.

---

## 4. Unique Value Proposition

**Décision (autonome):** a shorter harness with one launch rule, based on a fact boss can read (a design file exists or not), not on a declaration.

**Rationale:** a readable fact needs no key and no marker.

---

## 5. Functional Scope

In: the five spike mentions of `agents/codebot.md`, the one of `agents/boss.md`, and the launch rule.

Out: stories, skills, README, Go code, hooks; any spike marker; any change of the codebot test policy beyond the throwaway rule.

**Décision (autonome):** scope is the two agent files.

**Rationale:** grep shows no other citation.

---

## 6. Core Features

### Feature: codebot without spike

**Capability:** codebot presents itself as the code-first agent of a story without design or with an unclear API; its report loses `Spike: yes/no`.

**Acceptance Criteria:** AC-FREESPIKE-5
- Proposed to storyman: cover lines 11 and 45 of the file (see challenge above).

**Test Approach:** grep `spike` on `agents/codebot.md` returns nothing; read the description and the report template.

---

### Feature: boss launch rule

**Capability:** boss launches tddman when a design file exists, codebot otherwise.

**Acceptance Criteria:** AC-FREESPIKE-6
- Proposed to storyman: Given une story sans design file et à API claire, When boss choisit, Then codebot.

**Test Approach:** grep `spike` on `agents/boss.md` returns nothing; read the launch rule at step 1.

---

### Feature: no spike key in the chain

**Capability:** no story key or marker lifts a gate.

**Acceptance Criteria:** AC-FREESPIKE-4

**Test Approach:** grep `spike` across `agents/`, `skills/`, `hooks/`, `go/` returns nothing.

---

## 7. Critical Edge Cases

See the challenge section: story without design and clear API, API unclear after a design, code committed aside.

**Décision (autonome):** the three cases are proposed to storyman, none needs a mechanism.

**Rationale:** each is settled by the one launch rule.

---

## 8. Non-Functional Constraints

**Décision (autonome):** none beyond the plugin convention: agent files in English.

**Rationale:** documentation edit, no runtime, no cost, no data.

---

## 9. External Dependencies

**Décision (autonome):** none.

**Rationale:** two markdown files of the plugin.

---

## 10. Major Risks

- A mention left behind keeps the notion alive: covered by the grep tests above.
- codebot loses its justification for skipping tests on throwaway code; the rule "tests only where they pay" remains.

**Décision (autonome):** accept both, closed by the grep checks.

**Rationale:** both are visible in a one-minute read.

---

## 11. Boundaries

No API touched: two agent prompt files change, `agents/codebot.md` and `agents/boss.md`. No figure, no definition.

**Décision (autonome):** the boundaries section of the story stays as written.

**Rationale:** nothing here is a boundary between apps, modules or packages.

---

## Next Steps

- `rbc:storyman update free-spike with brainstorm`: take the edge cases and the missing Documentation updates (codebot lines 11 and 45).
- Then design, or direct edit: two prompt files, no code.

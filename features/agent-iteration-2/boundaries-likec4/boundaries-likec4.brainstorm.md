---
lastUpdate: '2026-12-08'
feature: boundaries-likec4
infix: BOUNDARYMAP
---
# Brainstorm: Boundaries in LikeC4

Participants: bsman (autonomous)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Decision (autonomous):** for review.

Source: features/agent-iteration-2/boundaries-likec4/boundaries-likec4.story.md. Epic: features/agent-iteration-2/agent-iteration-2.epic.md.

## Acceptance Criteria challenge

- AC-BOUNDARYMAP-1 (LikeC4 fenced block in the document, then a definitions list of created, modified or deleted boundaries): testable by reading a produced document (fence language, no `.c4` file, no read-only entry in the list). Business language: yes. Insufficient on three points, proposed to storyman below: what a definition contains, where read-only boxes go, and the epic.
- AC-BOUNDARYMAP-2 (edge cases replayed): "les cas limites" names no case, so it is not testable as written. The three clauses are testable: read-only never in the list, undrawable boundary becomes a Gap, no test modified and the suite green. Proposal: list the cases in the AC.

Missing business edge cases, proposed to storyman:

- Given a story that touches no API, When its Boundaries section is read, Then it holds the one line saying so, with no schema and no list.
- Given a boundary that is deleted, When the schema is read, Then the box is still drawn, marked deleted, and the list names it with the reason.
- Given a boundary the story only reads (client code of an unchanged API), When the section is read, Then it may appear in the schema as an unchanged box to read the arrows, and never in the list.
- Given a boundary of kind CLI, HTTP or MCP, When it is written, Then the schema carries the arrow labelled with the kind and the list carries the signature (invocation, route, tool).
- Given a boundary the LikeC4 cannot draw, When the section is written, Then a Gap names it and the schema omits it.
- Given a document written before this story with an ASCII figure, When storyman or designman updates it for another reason, Then the figure is replaced only if the Boundaries section itself changes.
- Given an epic, When its Boundaries section is read, Then the format is stated (see Gap-BOUNDARYMAP-1).

---

## 1. Product Role

Problem: the Boundaries section is a large part of 40-45 KB designs reread every turn.

Decision (autonomous): the feature is a format change of one section, in the prose files of the plugin. It is not a LikeC4 toolchain: no renderer, no CLI, no `.c4` file, no validation script.

Rationale: AC-BOUNDARYMAP-1 forbids the `.c4` file and the story touches only skills and templates.

---

## 2. Target Audience

Decision (autonomous): the readers are Nicolas, boss, designman, tddman, codebot and checkbot, who reread the section. Authors are storyman, designman, bsman, epicman. Nicolas reads in IntelliJ with soft wrap.

Rationale: the story names Nicolas; the agents are the consumers of the skill.

---

## 3. Core Problem

Problem: ASCII boundaries are long to read and to maintain, and restate unchanged APIs.

Options considered:
- Shorten the ASCII: keeps the drift problem of hand-aligned boxes.
- LikeC4 block plus definitions list: the diagram is text, shorter, renders.

Decision (autonomous): LikeC4 block plus definitions list, as the story says.

Rationale: story decision; ASCII alignment is already a known failure mode in `skills/schematic/SKILL.md`.

---

## 4. Unique Value Proposition

Decision (autonomous): fewer tokens per reread (a LikeC4 element and relationship is a line each) and a diagram that renders where the reader's tool supports it.

Rationale: matches the epic goal of a shorter read. Whether the reader's tool renders a `likec4` fence is not verified here (Risks).

---

## 5. Functional Scope

In:
- the Boundaries section of the story and design templates;
- the notation in `skills/boundaries/SKILL.md`;
- the removal of pattern I from `skills/schematic/SKILL.md`, or its redirect to LikeC4.

Out:
- a `.c4` file, a LikeC4 render or lint step;
- migration of existing documents;
- epics (Gap-BOUNDARYMAP-1);
- tests (AC-BOUNDARYMAP-2: none modified).

Decision (autonomous): the scope above.

Rationale: the story's Documentation updates list exactly those files.

---

## 6. Core Features

### Feature: LikeC4 schema in the document

Capability: the section opens with one fenced `likec4` block: elements for the apps, modules and packages touched, relationships labelled with the API kind, direction from client code to API.

Acceptance Criteria: AC-BOUNDARYMAP-1.
- Proposed to storyman: Given a boundary deleted, When the schema is read, Then the box is drawn and marked deleted.
- Proposed to storyman: Given a story with no API touched, When the section is read, Then there is one line and no schema.

Test Approach: no automated test (AC-BOUNDARYMAP-2 forbids modifying tests). Review by reading a document produced from the new template: `grep` for the fence language and absence of `┌` box characters in the section.

---

### Feature: definitions list

Capability: one bullet per created, modified or deleted boundary, with the kind, the status, and the sketch or full content the old block carried (types, interfaces, signatures). Read-only boundaries never appear.

Acceptance Criteria: AC-BOUNDARYMAP-1, AC-BOUNDARYMAP-2.
- Proposed to storyman: Given a boundary the story only reads, When the list is read, Then it is absent, while it may be drawn in the schema.

Test Approach: replay the three cases of the AC challenge on a sample story and check the list against the schema's changed elements.

---

### Feature: undrawable boundary becomes a Gap

Capability: a boundary LikeC4 cannot express is not guessed; it is raised as a Gap in the `open-question` format, as the old skill did.

Acceptance Criteria: AC-BOUNDARYMAP-2.
- Proposed to storyman: Given a single function of one package with no relation to draw, When the section is written, Then it is a list entry and the schema omits it, not a Gap (a one-box schema is useless).

Test Approach: review of one such case by reading.

---

## 7. Critical Edge Cases

Decision (autonomous): the edge cases proposed in the AC challenge are the set; they go to storyman and none is added to the story here.

Rationale: the story owns its AC.

---

## 8. Non-Functional Constraints

- Size: the section must be shorter than the ASCII it replaces; the definitions list keeps only what changes.
- Language: LikeC4 identifiers are English and carry the real names of the code.
- No dependency added to the plugin.

Decision (autonomous): the constraints above.

Rationale: the story's goal is reading cost.

---

## 9. External Dependencies

LikeC4 (language, optional tooling) is an external syntax. Nothing in the plugin runs it.

Decision (autonomous): no tool dependency; the syntax is written from the LikeC4 documentation (specification, model, views). The writer of the skill checks it against the current docs before fixing the sample, since the syntax cannot be validated by the repo.

Rationale: a runtime dependency contradicts the no `.c4` file AC.

---

## 10. Major Risks

- Rendering: IntelliJ markdown may show a `likec4` fence as plain code, so the "schema qui se rend" goal fails in the main reader. Mitigation: LikeC4 text stays readable as a list of elements and arrows.
- Syntax drift: an unvalidated block can be invalid LikeC4. Mitigation: a short canonical sample in the skill, copied by agents.
- Loss of precision: signatures move from code blocks to a list; the list must keep them or tddman loses its source (OQ-BOUNDARYMAP-2).
- Skill cross-references: `agents/*.md` and `epic.template.md` cite the boundaries skill and the overview figure; stale wording is a risk (grep after editing).

Decision (autonomous): accept; no pre-validation step.

Rationale: simplest option consistent with the AC.

---

## 11. Boundaries

The feature crosses no code API. It changes a document format that agents read and write. Drawn in the notation it introduces:

```likec4
specification {
  element skill
  element template
  element agent
}
model {
  boundaries = skill 'skills/boundaries'
  schematic = skill 'skills/schematic'
  storyTpl = template 'story.template.md'
  designTpl = template 'design.template.md'
  epicTpl = template 'epic.template.md'
  writers = agent 'storyman, designman, bsman, epicman'
  readers = agent 'tddman, codebot, checkbot, boss'
  writers -> boundaries 'loads'
  writers -> storyTpl 'fills'
  writers -> designTpl 'fills'
  writers -> epicTpl 'fills'
  readers -> storyTpl 'reads'
  readers -> designTpl 'reads'
  boundaries -> schematic 'pattern I removed'
}
```

Definitions:

- `skills/boundaries/SKILL.md`: modified, now defines the LikeC4 schema and the definitions list.
- `skills/schematic/SKILL.md`: modified, pattern I (dependency map) no longer the overview figure.
- `references/storyman/story.template.md`, `references/designman/design.template.md`: modified, Boundaries section.
- `references/epicman/epic.template.md`: not in the story's plan, Gap-BOUNDARYMAP-1.

Dependencies go one way: agents depend on the skill and templates, nothing depends on an agent.

---

## Open Questions & Gaps

### Gaps


---

## Next Steps

- storyman: `rbc:storyman update boundaries-likec4 avec brainstorm`: name the cases of AC-BOUNDARYMAP-2, fold the edge cases above, settle Gap-BOUNDARYMAP-1 and OQ-BOUNDARYMAP-2.
- After the edit, grep `agents/` and `references/` for "overview figure" and "pattern I" to find stale wording.
- designman: write the canonical LikeC4 sample for the skill from the current LikeC4 docs.

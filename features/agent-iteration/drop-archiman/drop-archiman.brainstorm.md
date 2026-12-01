---
lastUpdate: '2026-11-30'
feature: drop-archiman
infix: DROPARCHIMAN
---
# Brainstorm : Retirer l'agent archiman

Participants: bsman (autonomous)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Décision (autonome):** for review.

Source: `features/agent-iteration/drop-archiman/drop-archiman.story.md`, epic `features/agent-iteration/agent-iteration.epic.md` (batch B8).

Facts read in the tree:
- `agents/` holds 15 files; without archiman: 8 *man (bsman, bulkman, designman, docman, epicman, fixman, storyman, tddman), 5 *bot (checkbot, codebot, donebot, reviewbot, wkbot), boss.
- Tracked files outside `features/` and outside `*.archi.md` that say `archiman`: `agents/archiman.md` (deleted), `agents/boss.md` (tools line, submit sentence, line 371), `agents/storyman.md` (lines 107-131, 176, 230), `agents/docman.md:48`, `agents/fixman.md:123`, `agents/tddman.md:145,171`, `agents/codebot.md:103`, `skills/boundaries`, `skills/deslop`, `skills/code-comments`, `skills/compound-routine/SKILL.md` and `references/ubiquitous-language.md`, `README.md` (lines 44, 57).
- `*.archi.md` as a reading input, without the word archiman: `agents/tddman.md:48-52,206-221`, `agents/codebot.md:35-39,160-175`, `commands/start.md:16`, `README.md:106`, glossary entry "archi file", `skills/commit/SKILL.md:53`.
- The Go code (`go/`) has no `.go` file that mentions `archiman` or reads a `*.archi.md`. The only other hits are `.harness-*` run artefacts, not tracked content.
- Nine `*.archi.md` exist (root, `go`, `hooks`, four `go/` packages, one under `features/harness/`).

---

## Acceptance Criteria challenge

- AC-DROPARCHIMAN-1: testable (`ls agents/`), business language. The counts are exact: 14 files, 8 *man, 5 *bot, boss. "Unknown agent, no alias" is checked by the absence of the file, no test run needed. Sufficient.
- AC-DROPARCHIMAN-2: testable by reading `agents/storyman.md` (`submit` sequence, report example at line 176). Sufficient. "A story already submitted is not rewritten" is a good edge case, kept.
- AC-DROPARCHIMAN-3: testable by one grep. The scope phrase "outside `features/` and outside the `*.archi.md`" is exact, but the list of files after it omits `boss`'s tools line is covered ("liste des agents du boss"), `README.md` covered. Insufficient on one point: the grep must run on tracked files only; `.harness-reports/` and `.harness-denied.jsonl` contain the word and are not content. Proposed to storyman: state "tracked files".
- AC-DROPARCHIMAN-4: testable by reading the glossary and the routine. The phrase "no agent holds them" must be written once, in the glossary entry that replaces "archi file". Sufficient once the entry is kept, not deleted: AC-1 of the story says the glossary "drops" the entry, AC-4 says it must say who holds the files. Contradiction between the Boundaries sketch ("glossary drops archi file") and AC-4 (the reader must still find the answer). Gap-DROPARCHIMAN-1.
- AC-DROPARCHIMAN-5: testable (`git diff --stat` on the listed paths, `go test ./...`). "A run of boss never launches archiman" is only verifiable by reading `agents/boss.md` tools and submit sentence, no execution test.

Missing business edge cases, proposed to storyman:

- Given a fix delivered by fixman, When the main agent runs the documentation pass, Then it runs docman alone (`agents/fixman.md:123`, `agents/tddman.md:171` cite archiman today).
- Given a change that touches no code (a doc-only or config-only commit), When it lands, Then no package header is refreshed by anyone: `skills/code-comments` calls archiman "the safety net for changes without code", and that sentence goes away with it.
- Given a design file, a story or an epic Boundaries block that cites a `*.archi.md`, When archiman is gone, Then the citation stays and the file stays (already in AC-5; confirmed).
- Given a project that uses the plugin and has its own `*.archi.md` and `root.archi.md`, When `/start` runs, Then it no longer reads `root.archi.md`; those files stay in the project, stale, unread by any agent.
- Given docman receives a documentation plan bullet naming a `*.archi.md`, When it runs, Then it still skips and reports it (the story keeps archi files out of docman's scope); the wording must not name archiman.
- Given the Documentation updates list of the story, When compared with AC-3, Then it lacks `agents/boss.md`, `agents/fixman.md`, `agents/docman.md`, `agents/tddman.md`, `agents/codebot.md`, the three skills, `skills/commit/SKILL.md`: proposed to storyman as an addition (agent action).

---

## 1. Product Role

**Problem:** the plugin ships an agent whose output (`*.archi.md`) drifts and that nobody reviews.

**Decision (autonomous):** remove the agent and its step; the plugin is a pipeline of agents that each own a document someone reads. It is not a documentation generator.

**Rationale:** Nicolas decided it on 2026-11-30 (OQ-AGENTLEVELS-1 and 2).

---

## 2. Target Audience

**Decision (autonomous):** Nicolas as sole maintainer, plus any developer who installs the plugin and reads its routine, glossary and README.

**Rationale:** the story names Nicolas; the AC speak of a developer reading the routine.

---

## 3. Core Problem

**Problem:** a plugin step and an agent cost tokens and a commit on every submit, and produce files that go stale unread.

**Options considered:**
- Keep archiman, make it lighter — the drift problem stays, nobody reviews.
- Remove it, leave the files — chosen by Nicolas.
- Remove it and delete the files — loses history of nine files for no gain, breaks citations.

**Decision (autonomous):** remove the agent, keep the files as they are.

**Rationale:** the story fixes it; deletion is not asked and breaks citations.

---

## 4. Unique Value Proposition

**Decision (autonomous):** a smaller submit (docman, then epicman) and a shorter roster: 14 agents, three levels with no leftover.

**Rationale:** agent-levels left archiman as the only *man without a fixed place; it closes the roster.

---

## 5. Functional Scope

In:
- delete `agents/archiman.md`; no alias.
- `storyman submit`: docman, then epicman; four steps instead of five.
- remove every mention in agents, skills, glossary, README, `commands/start.md`.
- tddman, codebot and `/start` stop reading `*.archi.md`.

Out:
- deleting or editing any `*.archi.md`, any `features/` document, any Go fixture.
- a replacement for the package headers beyond what tddman and codebot already do (skill `code-comments`).
- any `rbc` Go change.

**Decision (autonomous):** scope as in the story, plus the leftover mentions found above (`fixman`, `docman`, `commit` skill).

**Rationale:** AC-3 requires zero occurrences, which pulls those files in.

---

## 6. Core Features

### Feature: Roster without archiman

**Capability:** `agents/` lists 14 agents; boss `tools` loses `rbc:archiman`.

**Acceptance Criteria:** AC-DROPARCHIMAN-1, AC-DROPARCHIMAN-5 (from the story)
- Proposed to storyman: Given a typed `rbc:archiman`, When Claude Code resolves it, Then the agent is unknown, no alias (already AC-1).

**Test Approach:** `ls agents/`, count by level; grep `tools:` of boss.

---

### Feature: Submit with docman alone

**Capability:** `storyman submit` runs docman, the design and story status changes, epicman; the report has no archiman line; the `go run ./cmd/build check` rule of the routine is unchanged.

**Acceptance Criteria:** AC-DROPARCHIMAN-2
- Proposed to storyman: Given a fix delivered by fixman, When the documentation pass runs, Then docman alone runs.

**Test Approach:** read the `submit` sequence and the report example in `agents/storyman.md`, the submit sentence in `agents/boss.md` and the routine. No run.

---

### Feature: No occurrence left

**Capability:** zero hit of `archiman` in tracked plugin content outside `features/` and `*.archi.md`.

**Acceptance Criteria:** AC-DROPARCHIMAN-3
- Proposed to storyman: restrict the grep to tracked files.

**Test Approach:** `git grep -il archiman -- . ':!features' ':!*.archi.md'` returns nothing.

---

### Feature: No owner for `*.archi.md`

**Capability:** the glossary and the routine say that no agent holds the files; tddman, codebot and `/start` do not read them.

**Acceptance Criteria:** AC-DROPARCHIMAN-4
- Proposed to storyman: Given the glossary, When a developer looks up `archi file`, Then the entry exists and says no agent maintains these files (Gap-DROPARCHIMAN-1).

**Test Approach:** read the glossary entry, `agents/tddman.md`, `agents/codebot.md`, `commands/start.md`.

---

### Feature: Nothing else moves

**Capability:** existing `*.archi.md`, `features/` documents and Go fixtures unchanged.

**Acceptance Criteria:** AC-DROPARCHIMAN-5

**Test Approach:** `git diff --stat` shows only plugin content; `go test ./...` green.

---

## 7. Critical Edge Cases

Listed in the Acceptance Criteria challenge above and proposed to storyman:
- fixman documentation pass without archiman;
- a change without code, with no safety net for headers;
- stale `*.archi.md` of an installing project, no longer read by `/start`;
- docman still skipping an archi bullet, wording without archiman.

**Decision (autonomous):** none of them needs a new rule; each is a rewording.

**Rationale:** the story removes a step; it adds no behaviour.

---

## 8. Non-Functional Constraints

**Decision (autonomous):** none beyond the existing ones: no `rbc` binary change, `go test ./...` stays green, documentation follows the deslop rules (state what is in place, no history in the prose).

**Rationale:** the change is text in `.md` files.

---

## 9. External Dependencies

**Decision (autonomous):** none, except Nicolas's own `~/.claude` settings and `CLAUDE.md` still citing `rbc:archiman` (Dep 3 of the story, out of the repository).

**Rationale:** the story already carries it.

---

## 10. Major Risks

- Stale `*.archi.md` read by a human as current: accepted, the story keeps them as they are.
- A leftover mention of archiman the grep misses (case, plural): `grep -i` closes it.
- B9 (tdd-review-loop) edits the same agents: conflict if the two overlap; B9 starts after this story merges.
- An installed plugin cache still offering `rbc:archiman` until reinstall: Dep 3.

**Decision (autonomous):** accept all four, no mitigation beyond the AC and the dependency order.

**Rationale:** each is covered by an AC or a Dep of the story.

---

## 11. Boundaries

Zoom: the packages of the plugin. The story's figure omits package `commands` (`commands/start.md` changes) and the root `README.md`; Gap-free, proposed to storyman as an addition.

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: the packages of the plugin. No loop.

  package `agents`  [modified]
      │ read
      ├───────────────→ package `skills`  [modified]
      │ read
      ├───────────────→ package `references`  [modified]
      │ read
      └───────────────→ package `commands`  [modified]
```

### library API of package `agents` — modified

Client code: Claude Code, boss.

```ts
type Agent = { name: string; level: 'boss' | 'man' | 'bot' }

// removed: archiman
// boss: Agent(...) loses rbc:archiman
// storyman: submit = docman, then epicman
// tddman, codebot: read no *.archi.md
// docman: skips archi files, names no agent
// fixman: documentation pass = docman
```

### library API of package `skills` — modified

```ts
// compound-routine: no archiman in the agent lists
// boundaries, deslop, code-comments: no archiman among the loaders
// commit: no "archi" in the docs type
```

### library API of package `references` — modified

```ts
// ubiquitous-language.md: "archi file" says no agent holds it; *man lists 8 agents
```

### library API of package `commands` — modified

```ts
// /start: reads README.md and ubiquitous-language.md, no root.archi.md
```

No dependency is added; the dependencies keep their direction.

**Decision (autonomous):** no new boundary; the four blocks above are the whole change.

**Rationale:** nothing is created, only mentions and reads removed.

---

## Open Questions & Gaps

---

## Next Steps

- `rbc:storyman update drop-archiman avec brainstorm`: fold the proposals (grep on tracked files, fixman documentation pass, docman wording, `commit` skill, package `commands` in the figure, Documentation updates list completed with boss, fixman, docman, tddman, codebot, boundaries, deslop, code-comments), and Gap-DROPARCHIMAN-1 once arbitrated.
- Then `rbc:designman drop-archiman`.

---
lastUpdate: '2026-11-17'
infix: ROLEBUILD
sources: '[story](role-skills-build.story.md), [epic](../compound-plugins.epic.md), [inventory](../compound-inventory/compound-inventory.inventory.md), [role-skills-plan](../role-skills-plan/role-skills-plan.story.md), [bootstrap-skill](../bootstrap-skill/bootstrap-skill.story.md)'
---
# Brainstorm: role-skills-build

**Participants:** bsman (autonomous)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Décision (autonome):** for review.

## Acceptance Criteria challenge

Verdict per story AC:

- AC-ROLEBUILD-1: testable by reading the four agent files and listing the agents of `claude --plugin-dir <checkout>`. "Sans méthode dans son corps" is a judgement call; AC-ROLEPLAN-1 says it better: the body is only a pointer to its role skill. The `tools` part depends on Gap-ROLEBUILD-5.
- AC-ROLEBUILD-2: testable by comparing the shape of the two design docs (header, status, sections, entry format), not their text. Covers the write mode only; `designman update` is missing (edge case 1).
- AC-ROLEBUILD-3: checker and package headers are testable; "le code suit les Boundaries" is a review verdict, acceptable because both versions run on the same design. Missing: the completion report carries the Progress counts, one line per Requirements group plus Acceptance Criteria, and no `Next:` or `Roadmap:` line. That report is what the main agent consumes.
- AC-ROLEBUILD-4: testable; covers capture only. Missing: the stop on an unresolved owner (edge case 3) and the fix cycle with the implementing agents (edge case 2).
- AC-ROLEBUILD-5: testable by grep; sufficient.
- AC-ROLEBUILD-6: testable, but as written it compares all of `skills/`, while `skills/humanize/SKILL.md` is modified in the same tree by another task (git status at start of B4): a false failure. Proposed wording: Given `<claude-config>` at the commit where the story starts, When the four agents, `templates/design.template.md` and `skills/bulk/` are compared after the story, Then nothing changed.
- AC-ROLEBUILD-7: the `bulk` load is observable in the run transcript; coexistence by listing. The Progress clause depends on Gap-ROLEBUILD-3. Missing: the main session launching the agent rather than applying its method inline (edge case 4), the counterpart of AC-ROLEPLAN-7 for these four agents.

Business edge cases proposed to storyman:

1. Given an APPROVED design carrying a `## Progress` block and a filled Resolution, When `rb-compound:designman update <feature> : <event>` changes a contract, Then the status goes back to DRAFT, the Progress block is removed and the filled entry is folded into the body.
2. Given a FIX entry captured by `rb-compound:fixman`, When `rb-compound:tddman` implements it and the checker is green, Then the entry gets its `- Fixed:` date, the document goes CLOSED if it was the last open entry, and the report lists the doc lines the fix made false.
3. Given a bug whose target resolves to no story nor epic, or to an owner without Infix, When `rb-compound:fixman` captures it, Then nothing is written and the report names the path it would have used or the `storyman update` to run.
4. Given a session with the plugin, When Nicolas types `tddman <design>` or `designman <story>`, Then the agent is launched, and the main session does not apply `tddman-method` or `designman-method` inline.

---

## 1. Product Role

What it is: the four agents of the build side of Compound (design, test-first implementation, code-first implementation, bug capture) shipped in `rb-compound`, each a thin header over a role skill that carries its method, templates and private skills.

What it is not: a rewrite of the methods, a translation (agents-english, OQ-COMPOUNDPLUGIN-17), a removal of the `<claude-config>` copies (plugin-rollout), nor boss (B5).

**Décision (autonome):** copy, not move. The method text is ported verbatim minus the cuts listed by the story; a fix to one copy goes to both, plugin first (OQ-SKELETON-5).

**Rationale:** AC-ROLEBUILD-2 to 4 compare with the `<claude-config>` versions; any rewrite beyond the cuts would break that comparison.

---

## 2. Target Audience

- Nicolas, on macOS, Windows and Linux, during the coexistence period: both `designman` and `rb-compound:designman` are listed.
- boss of the plugin (B5), which launches designman, tddman and codeman.
- Later, any plugin user whose project has no `<claude-config>`: only the plugin root is readable.

**Décision (autonome):** design for the machine without `<claude-config>`; Nicolas's machine is the coexistence edge case.

**Rationale:** a plugin that works only next to `<claude-config>` fails its first external user.

---

## 3. Core Problem

**Problème:** the four agents read `<claude-config>/skills/`, `<claude-config>/templates/`, `<claude-config>/ubiquitous-language.md` and the Rooftop data contract, and tddman and codeman call `rooftop-roadmap`. None of that exists on a machine with the plugin only.

**Décision (autonome):** every outside read becomes a skill loaded by short name or a file read relative to a skill of the plugin; the Rooftop reads and the roadmap step are cut with nothing in their place (Gap-COMPOUNDPLUGIN-20, Proposition retained by boss atw).

**Rationale:** the plugin root is the only location that exists everywhere the plugin is installed.

---

## 4. Unique Value Proposition

Same documents and code as today, from an installable package, without a personal config. Against the alternative of symlinking `<claude-config>` onto other machines: the plugin is versioned, prefixed (`rb-compound:`) and cohabits with another pipeline.

**Décision (autonome):** value is measured as parity of output shape with the `<claude-config>` versions, nothing more.

**Rationale:** parity is what the epic promises for B4; improvements wait for the copies to be retired.

---

## 5. Functional Scope

In:

- `skills/designman-method/` with `assets/design.template.md` (Rooftop line removed) and the bulk contract (location: Gap-ROLEBUILD-4).
- `skills/tddman-method/`, `skills/codeman-method/`, `skills/fixman-method/`.
- four thin agents, `designman` `opus` / `high`, the three others `sonnet` / `medium`.
- README of the plugin.

Out:

- the `<claude-config>` files, humanize, boss, docman, archiman, doneman (role-skills-wrap), the `commit` skill (boss-agent, B5).

**Décision (autonome):** `color` is dropped from the thin header, which keeps the fields fixed by role-skills-plan. The French text of designman and the English text of the three others stay as they are.

**Rationale:** the convention is set upstream; translation belongs to agents-english.

---

## 6. Core Features

### Feature: Thin agents

**Capability:** four agent files with `name`, `description`, `skills:` (role skill only), `model`, `effort`, `tools` with `Skill`, and a body pointing to the role skill. fixman gains `Skill` for `schematic`. tddman and codeman: see Gap-ROLEBUILD-5.

**Acceptance Criteria:** AC-ROLEBUILD-1, AC-ROLEBUILD-7 (coexistence)
- Proposed to storyman: edge case 4.

**Test Approach:** read the files; list the agents with `claude --plugin-dir`; launch each one once by `claude -p` in the run (OQ-ROLEBUILD-1).

---

### Feature: designman-method

**Capability:** the design method, the design template under `assets/`, the bulk contract loaded only when the epic has a bulk, the status ladder and its ownership. §Code structure and §Boundaries terms come from the routine skill's glossary (OQ-ROLEBUILD-2). The Progress block section loses its Rooftop sentence; where its grammar lives is Gap-ROLEBUILD-3.

**Acceptance Criteria:** AC-ROLEBUILD-2, AC-ROLEBUILD-7
- Proposed to storyman: edge case 1.

**Test Approach:** `claude -p --plugin-dir` on a throwaway copy of a real story and brainstorm, then the same invocation on `<claude-config>` designman; compare header, status, section order and entry format. Transcript check that `bulk` is read only on an epic with a bulk.

---

### Feature: tddman-method and codeman-method

**Capability:** test-first and code-first implementation from the design's Boundaries, checker before and after, package headers per `code-comments`, `- Fixed:` stamp on a fix entry, Progress counts in the report. §Reading the roadmap, the roadmap step of the completion workflow and the `Next:` / `Roadmap:` lines are removed; nothing replaces them, `nxt` belongs to the main session.

**Acceptance Criteria:** AC-ROLEBUILD-3
- Proposed to storyman: the report carries the Progress counts and no `Next:` or `Roadmap:` line; edge case 2.

**Test Approach:** end-to-end on a throwaway worktree of a real design (OQ-ROLEBUILD-10), once per agent; checker green, headers reviewed, transcript free of `rooftop-roadmap`.

---

### Feature: fixman-method

**Capability:** capture and reopen of fix entries, inline format kept (OQ-ROLEBUILD-7), Compound terms read in the routine skill's glossary, domain terms in the project's glossary when present (OQ-ROLEBUILD-9).

**Acceptance Criteria:** AC-ROLEBUILD-4
- Proposed to storyman: edge cases 2 and 3.

**Test Approach:** `claude -p` capture on a real bug in a throwaway copy, compared by shape with `<claude-config>` fixman; one capture on an unresolved owner, nothing written.

---

### Feature: Portability sweep

**Capability:** no path outside the plugin root, no Rooftop mention, standard skill fields only, `<claude-config>` untouched.

**Acceptance Criteria:** AC-ROLEBUILD-5, AC-ROLEBUILD-6 (rewording proposed above)

**Test Approach:** case-insensitive grep over the added files; front-matter field check; `git diff` of the copied `<claude-config>` files against the start commit.

---

## 7. Critical Edge Cases

The four proposed in the AC challenge. Two more, already covered by the ported method and not worth an AC: a design without Infix (designman writes nothing and names the `storyman update`), and existing code contradicting the Boundaries (tddman and codeman stop with a Gap, signature not adapted).

**Décision (autonome):** propose edge cases 1 to 4 to storyman; keep the two others in the method only.

**Rationale:** the four cross a boundary of the plugin (status ladder, fix cycle between agents, owner rule, main session vs agent); the two others are internal to one method.

---

## 8. Non-Functional Constraints

- Context cost: an agent preloads its role skill only; shared skills on demand (OQ-ROLEPLAN-5). designman-method is the largest (method plus Progress grammar today).
- Cost: tddman, codeman and fixman move from `opus` to `sonnet` / `medium`, starting point to measure (epic decision of 2026-11-17).
- Portability: macOS in the run, Windows and Linux by hand (OQ-ROLEBUILD-1).
- Licence: PolyForm Noncommercial, unchanged.

**Décision (autonome):** no new measurement in this story; the model choice is the epic's.

**Rationale:** the epic already names it a starting point; measuring it here would double the acceptance cost.

---

## 9. External Dependencies

- Claude Code plugin agents: `skills:`, `model`, `effort`, `tools` in front matter; the `Skill` tool to load shared skills.
- `rb-compound` skills from plugin-skeleton: open-question, relevant-oq, boundaries, schematic, checker, code-comments.
- `compound-routine` and its glossary (bootstrap-skill, coded before).
- role-skills-plan conventions (coded first).
- The user's MCP servers, today inherited by tddman and codeman (Gap-ROLEBUILD-5).

**Décision (autonome):** no dependency outside the plugin root and Claude Code itself.

**Rationale:** that is AC-ROLEBUILD-5 stated as a dependency rule.

---

## 10. Major Risks

- Inline application: the four role skills are model-invocable; in the main session, a request to implement could load `tddman-method` and write code in the main context instead of launching the agent. Mitigated by edge case 4 and the skill descriptions.
- Drift: two copies of four agents until plugin-rollout; a fix forgotten on one side.
- Quality: `sonnet` for tddman may implement worse than `opus`; parity in AC-ROLEBUILD-3 is checked on one design only.
- Ordering: bootstrap-skill is coded before and may need a file added by this story (Gap-ROLEBUILD-3).
- Mentions without target: tddman and codeman tell the human to use `/commit`, absent from the plugin until boss-agent (B5). Accepted: a mention for the human, not a load.

**Décision (autonome):** accept the drift and the `/commit` mention for the coexistence period; address inline application through an AC.

**Rationale:** the first two end with plugin-rollout and B5; the third changes where code gets written.

---

## 11. Boundaries

Overview, packages of app `rb-compound`, Gap-ROLEBUILD-3 Proposition applied:

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: packages (skills, agents) of app `rb-compound`. No loop.

  Claude Code main session       agents designman, tddman,
        │                        codeman, fixman [new]
        │ library                        │ library (skills: preload)
        ↓                                ↓
  compound-routine     ←─library──  designman-, tddman-, codeman-,
  [modified: progress grammar]      fixman-method [new]
                                         │ library (short name)
                                         ↓
                                 open-question, relevant-oq,
                                 boundaries, schematic, checker,
                                 code-comments
```

The two paths for the Progress grammar (Gap-ROLEBUILD-3):

```
  Path A, story as written: grammar in designman-method

  compound-routine ──library: progress grammar──→ designman-method
         ↑                                              │
         └──────────────library: glossary───────────────┘
  loop: the two skills read each other

  Path B, proposed: grammar in compound-routine

  designman-, tddman-, codeman-method ──library──→ compound-routine
  glossary and progress grammar, one way
```

### CLI API of app `rb-compound` — modified

Client code: Nicolas's Claude Code; boss of the plugin (B5).

- Agents: `rb-compound:designman`, `rb-compound:tddman`, `rb-compound:codeman`, `rb-compound:fixman`, invocations of their `<claude-config>` version (`designman <story>`, `designman update <feature> : <event>`, `LFG`, `LFG fast`, `fixman [capture]`, `fixman reopen`).
- Outputs: design doc in DRAFT, code and tests, `<owner>.fix.md`; tddman and codeman reports with Progress counts, without `Next:` or `Roadmap:`.

### library API of package `designman-method` — new

Client code: agent designman.

- `SKILL.md`: method, status ladder, ownership of the Progress block (never written, removed on a return to DRAFT).
- `assets/design.template.md`: section list and order.
- bulk contract: `references/bulk.md`, read only when the epic has a bulk (Gap-ROLEBUILD-4).
- reads: `compound-routine` glossary (§Code structure, §Boundaries); shared skills by short name.

### library API of packages `tddman-method` and `codeman-method` — new

Client code: agents tddman and codeman.

- `SKILL.md`: gathering context, Boundaries first, checker, headers, fix stamp, completion report with Progress counts.
- reads: Progress grammar cited, never rendered; shared skills checker, code-comments, boundaries, open-question by short name.

### library API of package `fixman-method` — new

Client code: agent fixman.

- `SKILL.md`: owner resolution, fix document format, capture and reopen.
- reads: `compound-routine` glossary; `schematic` by short name.

### library API of package `compound-routine` — modified

Client code: the main session (writes the Progress block); the four role skills.

- `references/ubiquitous-language.md`: unchanged by this story, read by path.
- `references/progress.md` [new]: Progress block grammar and arithmetic, moved from designman (Gap-ROLEBUILD-3).

**Décision (autonome):** role skills depend on `compound-routine`, never the reverse; files of another skill are read by path relative to the reading skill (OQ-ROLEBUILD-8).

**Rationale:** one direction keeps the figure free of loops, and the routine skill is the one package every Compound session has.

---

## Open Questions & Gaps

### Gaps

### Open Questions

## Next Steps

- Arbitration of Gap-ROLEBUILD-3, 4 and 5 (boss atw in this run).
- `storyman update role-skills-build avec brainstorm`: fold the arbitrated entries, the AC-ROLEBUILD-1 and 6 rewordings, the report clause of AC-ROLEBUILD-3 and edge cases 1 to 4.
- If Gap-ROLEBUILD-3 is retained: the story's Boundaries and Dependencies name `compound-routine` as modified, and bootstrap-skill's design is checked for the pointer to the Progress grammar.
- `designman role-skills-build`, after role-skills-plan's design.

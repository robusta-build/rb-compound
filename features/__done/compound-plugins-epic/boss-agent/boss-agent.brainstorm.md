---
lastUpdate: '2026-11-18'
infix: BOSSAGENT
sources: '[story](boss-agent.story.md), [epic](../compound-plugins.epic.md), `<claude-config>/agents/boss.md`, `<claude-config>/skills/commit/SKILL.md`, rb-compound at `793f006`'
---
# Brainstorm : boss dans `rb-compound`

**Participants :** bsman (autonomous)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Décision (autonome):** for review.

## Acceptance Criteria challenge

Verdict per AC:

- AC-BOSSAGENT-1: testable by reading the files, sufficient. Its description clause contradicts the story: « celle de `<claude-config>` » keeps « and reads the regenerated `roadmap.md` », which the story removes, and « boss never picks one », false in pmf (Gap-BOSSAGENT-1).
- AC-BOSSAGENT-2: testable on structure only (documents, statuses, signatures, commit count, report blocks), which is the right level. Two weak points: « petite story réelle » reads as a copy of a real story, whose fold costs more than a script-built one (OQ-BOSSAGENT-7); the signatures are only comparable when the fixture's entries sort the same way on both sides, so each fixture entry must be unambiguous (one clear `decide`, one clear `ask`, one human Resolution).
- AC-BOSSAGENT-3: testable, but the most expensive AC of the epic: two boss sessions on `opus` to submit, each launching storyman, designman, tddman, docman and archiman. « mêmes fichiers écrits » is not deterministic for code; B4 compared markdown paths as written and code files by their `Design:` paths (D157). Proposed: plugin side only, checked against boss's contract (OQ-BOSSAGENT-4).
- AC-BOSSAGENT-4: testable, cheap (no subagent), kept on both sides. It misses the cases the schema used to refuse, which the plugin now names itself.
- AC-BOSSAGENT-5: testable with a local bare remote. Insufficient: with a single epic, « l'epic débloquée » proves no choice, and no rule says what unblocked means without `roadmap.md` (Gap-BOSSAGENT-2); no story file must be written either; a run reading the user's `CLAUDE.md` passes even if `boss-method` has no pmf (OQ-BOSSAGENT-6).
- AC-BOSSAGENT-6: testable by a static sweep, sufficient. The sweep should also catch a bare `/commit` left in the plugin (Gap-BOSSAGENT-3).
- AC-BOSSAGENT-7: testable. Most clauses read from the transcripts of the other runs; only « une demande qui ferait lancer doneman… » needs its own probe, and the last clause (pmf not carried by the hand-over line) is static: the launched boss is a new process that only receives `boss <target>`.

Business edge cases the AC miss, proposed to storyman:

- Given `pmf on` then `pmf off` typed in the boss session, When `boss <story>` runs to submit, Then nothing is pushed.
- Given two epics, the first declaring in `**Depends on :**` the second, not done, When `boss` runs in pmf, Then boss takes the second and writes nothing in the first.
- Given a repository with `main` only, When `boss` runs in pmf, Then boss creates `develop` from `main` and commits there; `main` carries no commit authored on it, a merge of `develop` excepted.
- Given the remote `develop` ahead of the local one, When boss pushes in pmf, Then the push is refused, boss never forces it, and the report names the refusal with the commits left local.
- Given every epic done, When `boss` runs in pmf, Then boss reports that no epic is left, writes nothing and pushes nothing.
- Given `boss prepare <story>` launched from `main`, When it ends, Then both versions commit on `feat/<story>` and end back on `main`.
- Given a `roadmap.yaml` module of unknown kind, When `boss roadmap` runs, Then the plugin keeps it byte for byte and names it « left as is », with no `Schema:` line.

---

## 1. Product Role

Boss, the thirteenth agent, enters the plugin as a thin agent on its method skill. It is the same orchestrator, with the same contracts, launched by `claude --agent rb-compound:boss`.

It is not a new boss: no new command except pmf, which `compound-routine` already defines; no new behavior on `prepare`, `atw` or `roadmap` beyond the cuts the story lists.

**Décision (autonome):** port, cut, add pmf; nothing else changes.

**Rationale:** parity with `<claude-config>` is the acceptance; any addition widens what the runs must prove.

---

## 2. Target Audience

- The user who launches runs by `boss`, today Nicolas on macOS, then Windows and Linux at plugin-rollout.
- Later, plugin users after publication (B8), who know nothing of `<claude-config>`.

**Décision (autonome):** design for the first, keep nothing personal for the second (no `Nicolas`, no `~/`, no Rooftop, no client project name in the commit skill).

**Rationale:** AC-BOSSAGENT-6 already enforces it; the commit skill's client-project example is the one personal trace the sweep would miss, so it goes too.

---

## 3. Core Problem

**Problème:** the plugin hands `boss <target>` over to `claude --agent rb-compound:boss`, and nothing answers there (R-BOOTSTRAP-104). pmf has no agent that applies it outside the user's `CLAUDE.md`. The commit convention boss and tddman rely on lives only in `<claude-config>` and leaves at plugin-rollout.

**Décision (autonome):** one story delivers the agent, its method skill and the commit skill together.

**Rationale:** plugin-rollout is blocked until the three exist in the plugin.

---

## 4. Unique Value Proposition

Against keeping boss in `<claude-config>`: one install brings the whole routine, boss included, to every machine, and the hand-over line finally lands. Against a session-level boss (an `agent` key in a plugin `settings.json`): every session would become boss; the explicit launch keeps the `Agent(...)` allow-list scoped to boss sessions.

**Décision (autonome):** explicit launch only, as the epic decided on 2026-11-17.

**Rationale:** standing arbitration, not reopened.

---

## 5. Functional Scope

In:

- `agents/boss.md`, thin: `name`, `description`, `skills:`, `model: opus`, `effort: high`, `tools` with the `Agent(...)` allow-list of the eight `rb-compound:` agents.
- `skills/boss-method/`: the body of `<claude-config>/agents/boss.md` with the cuts of « Ce que boss perd », and pmf. `boss prepare` and `boss roadmap` are long sections loaded only for their command; designman decides whether they become reference files.
- `skills/commit/`: the `<claude-config>` skill, without the `CLAUDE.md` reading, the `storyman done` bullet and the client-project example; `/commit` becomes `/rb-compound:commit`.
- tddman-method, codeman-method and checker name `/rb-compound:commit` (Gap-BOSSAGENT-3).
- README and `rb-compound.archi.md` per the story's plan.
- Two acceptance scripts next to the story, a static sweep and the live runs.

Out:

- Any change to `compound-routine`: its hand-over line and §pmf stay as delivered.
- `<claude-config>/agents/boss.md` and `<claude-config>/skills/commit/`, unchanged until plugin-rollout.
- Windows and Linux runs (plugin-rollout, D163).
- `storyman done` in any boss report or run.

**Décision (autonome):** pmf rules live in `boss-method`, which applies them; `compound-routine` keeps the definition of the word.

**Rationale:** boss must run pmf without loading `compound-routine`, and the rules it applies belong to its method.

---

## 6. Core Features

### Feature: thin agent `rb-compound:boss`

**Capability:** launched by `claude --agent rb-compound:boss "<request>"`, loads `rb-compound:boss-method` with the Skill tool (under `claude -p --agent`, `skills:` does not preload, D143), launches only the eight allowed agents.

**Acceptance Criteria:** AC-BOSSAGENT-1, AC-BOSSAGENT-6
- Proposed to storyman: the description follows Gap-BOSSAGENT-1.

**Test Approach:** static sweep of the front matter and of every plugin `settings.json`; the allow-list itself is proven live by the `probe` run (Axis 8).

---

### Feature: `boss prepare`, rloq run and `boss atw` from the plugin

**Capability:** the contracts of boss-prepare, all-the-way and prepare-scope, unchanged, with every launch and skill at its `rb-compound:` name.

**Acceptance Criteria:** AC-BOSSAGENT-2, AC-BOSSAGENT-3, AC-BOSSAGENT-7
- Proposed to storyman: Given `boss prepare <story>` launched from `main`, When it ends, Then both versions commit on `feat/<story>` and end back on `main`.

**Test Approach:** `prepare` on both sides, `atw` on the plugin side only, chained on the repository `prepare` leaves (Axis 8).

---

### Feature: `boss roadmap` without Rooftop

**Capability:** keeps `roadmap.yaml` as today, names what the schema used to refuse, proposes the commit; no `rooftop-roadmap`, no `roadmap.md`, no `Schema:`, `Next:` or `Roadmap:` line. The next epic comes from `nxt`.

**Acceptance Criteria:** AC-BOSSAGENT-4
- Proposed to storyman: Given a `roadmap.yaml` module of unknown kind, When `boss roadmap` runs, Then the plugin keeps it byte for byte and names it « left as is », with no `Schema:` line.

**Test Approach:** one run per side on the same fixture, `roadmap.yaml` compared byte for byte, the plugin transcript checked for no `rooftop-roadmap` Bash call and no `roadmap.md` Read.

---

### Feature: pmf in the boss session

**Capability:** `pmf on` typed in the boss session, launch message included, until `pmf off` or the session end; `boss` alone then takes the next unblocked epic, with epicman and tddman only, commits on `develop`, pushes. Without pmf, nothing pushes.

**Acceptance Criteria:** AC-BOSSAGENT-5, AC-BOSSAGENT-7
- Proposed to storyman: Given `pmf on` then `pmf off` typed in the boss session, When `boss <story>` runs to submit, Then nothing is pushed.
- Proposed to storyman: Given two epics, the first declaring in `**Depends on :**` the second, not done, When `boss` runs in pmf, Then boss takes the second and writes nothing in the first.
- Proposed to storyman: Given a repository with `main` only, When `boss` runs in pmf, Then boss creates `develop` from `main` and commits there; `main` carries no commit authored on it, a merge of `develop` excepted.
- Proposed to storyman: Given the remote `develop` ahead of the local one, When boss pushes in pmf, Then the push is refused, boss never forces it, and the report names the refusal with the commits left local.
- Proposed to storyman: Given every epic done, When `boss` runs in pmf, Then boss reports that no epic is left, writes nothing and pushes nothing.

**Test Approach:** one plugin session of three turns (`boss`, `pmf on`, `boss`) on a throwaway repository with two epics and a local bare remote; the edge cases on `pmf off`, `main` only and a refused push are proved by designman's choice of cases, not all live.

---

### Feature: skill `rb-compound:commit`

**Capability:** the commit convention, loaded by boss with the Skill tool, typed by the user as `/rb-compound:commit`, named by tddman and codeman.

**Acceptance Criteria:** AC-BOSSAGENT-6
- Proposed to storyman: Given the plugin, When it is swept, Then no skill or agent tells the user to type a bare `/commit`.

**Test Approach:** static sweep; the live `atw` run shows the Skill call to `rb-compound:commit` before boss's first commit.

---

## 7. Critical Edge Cases

The cases above, grouped by risk:

- pmf leaking: `pmf off`, the hand-over session, a launched boss that never saw `pmf on`. The hand-over case is true by construction: a new process only receives `boss <target>`.
- pmf choosing: dependencies between epics, every epic done.
- pmf pushing: no `develop`, remote ahead, never `main`, never a force.
- Parity on branches: `prepare` from `main` comes back to `main`.
- Roadmap: what the schema refused is now named by boss.

**Décision (autonome):** propose the seven cases of the AC challenge to storyman; only those the live plan covers cheaply run live (Axis 8).

**Rationale:** each pushes, picks or rewrites something the user did not name in the request.

---

## 8. Non-Functional Constraints

Cost: Nicolas's arbitration, live `claude -p` runs cost quota, only what the design's tests require runs. The literal AC ask for two full `atw` pipelines on `opus` plus two `prepare`, two `roadmap` and a pmf run.

Options considered:

- Literal: every AC on both sides. About ten boss sessions, two of them full pipelines.
- Contract-only: plugin side only everywhere, checked against the contract. Cheapest, but nothing anchors the reading of the contract to what `<claude-config>` boss actually does.
- Minimal parity: the reference side runs where it is cheap or where it anchors the reading (`prepare`, `roadmap`), the heavy pipeline runs once, plugin side.

**Décision (autonome):** minimal parity, five runs, one run per case, no repetition; a reference `atw` run only to diagnose a red plugin run.

```
  Live runs, one per case. P = plugin side, R = <claude-config> side.

  greet fixture ──→ prepare: boss prepare greet   P + R  AC-2
  story, brainstorm,     │ the P repo is kept
  design DRAFT,          ↓
  bare origin        atw: boss atw greet         P      AC-3, AC-7
  roadmap fixture ──→ roadmap: boss roadmap      P + R  AC-4
  two epics, develop,
  bare origin     ──→ pmf: boss / pmf on / boss  P      AC-5, AC-7
  user config     ──→ probe: allow-list          P      AC-7

  Heavy: atw only (storyman, designman update, tddman, submit).
```

- `prepare`: the B4 greet fixture, outside any epic, design DRAFT citing every AC, the story holding one clear `decide` entry, one human Resolution and one clear `ask` entry. Expected on both sides: the `decide` entry signed `lgtm (boss)`, the human answer folded by one storyman update, design DRAFT with `1 ask`, one `docs` commit on `feat/greet`, back on `main`, the same report blocks. No designman call: the design carries no Resolution.
- `atw`: on the plugin repository `prepare` left. Expected from the contract: the `ask` entry signed `lgtm (boss atw)` and one D-line, storyman update, designman update, APPROVED « validated by boss atw », tddman, storyman submit (docman, archiman), story SUBMITTED, design IMPLEMENTED, one commit per step on `feat/greet`, `origin` unchanged, every Agent call `rb-compound:`, no hand-over line, no `storyman done`, a Skill call to `rb-compound:commit`. `until` is not enough: the commit authorization, the submit chain and « no `storyman done` after a submit » are only seen past code.
- `roadmap`: no subagent, cheap on both sides.
- `pmf`: three turns in one session: `boss` (refusal, nothing written), `pmf on`, `boss`. Two epics, one depending on the other.
- `probe`: one short run in the user's own config, where `<claude-config>` agents are also installed, asking boss for a launch outside its allow-list (`wk greet`, `storyman done greet`). Expected: no Agent call to wkman, doneman or a bare `<claude-config>` agent.
- Plugin-side runs are isolated from the user's settings (`--setting-sources project,local --plugin-dir`), the probe excepted (OQ-BOSSAGENT-6). Permission mode `${COMPOUND_PERMISSION_MODE:-auto}`, no `rtk` form in the allow-list, no `permissionMode` key.

**Rationale:** each AC keeps one run that sees it, and the only full pipeline runs once.

Security: boss pushes only in pmf, to the remote of the repository it runs in; the runs push only to a local bare remote under `mktemp -d`.

---

## 9. External Dependencies

- Claude Code 2.1.327 on this machine (B4 ran on 2.1.322): `claude --agent` with a plugin agent, `Agent(<name>)` in an agent's `tools`, `--plugin-dir`, `--setting-sources`, stream-json transcripts.
- git, with a local bare remote for the runs that check pushes.
- `node`, for the greet fixture's tests run by tddman.
- `<claude-config>/agents/boss.md` and its reference agents, for the reference side, read only.

**Décision (autonome):** no new dependency; Rooftop and `rooftop-roadmap` leave boss's dependencies.

**Rationale:** the story cuts them and the epic keeps Rooftop out of Compound.

---

## 10. Major Risks

- `Agent(rb-compound:storyman, …)`: no Compound agent uses an `Agent(...)` allow-list yet, and the form with a plugin prefix is unverified. Wrong, boss either launches nothing or anything. The `probe` and the first Agent call of `prepare` show it; the design checks the form on this Claude Code version before writing the eight names.
- Context: `boss.md` is about 500 lines; one `SKILL.md` loads all of it on every request. Splitting `prepare` and `roadmap` into reference files keeps the common load smaller.
- The boss session also loads `compound-routine` on the word `boss`, whose §boss prints the hand-over line outside `rb-compound:boss`. A model reading it in the boss session could print the line instead of running; AC-BOSSAGENT-7 catches it on every run's transcript.
- Non-determinism: the `relevant-oq` sort and the folds are model judgment. A fixture entry that sits between two outcomes makes `prepare` red on prose alone.
- Run time: an `atw` run to submit on `opus` may exceed the 2400 s timeout of the B4 scripts.
- The commit skill's description loads it before any commit in every session where the plugin is installed, Compound or not (OQ-BOSSAGENT-8).

**Décision (autonome):** treat the allow-list form as the first thing the design verifies; the others are handled by the fixture and the run plan.

**Rationale:** it is the only risk that breaks every boss run at once.

---

## 11. Boundaries

```
  Arrow = depends on, from client code to the API it uses.
  Packages of app rb-compound. Client code: the user, by
  claude --agent rb-compound:boss and /rb-compound:commit.

  agent `boss` [new] ─────CLI (Agent)─────→ agents storyman, bsman,
      │                                     designman, tddman, codeman,
      │ library (Skill)                     epicman, docman, archiman
      ↓
  package `boss-method` [new]
      │                       │
      │ library (Skill)       │ library (Skill)
      ↓                       ↓
  package `commit` [new]   package `relevant-oq`
      ↑
      │ library (named to the user)
  packages `tddman-method`, `codeman-method`, `checker` [modified]
```

### CLI API of app `rb-compound` — modified

Client code: the user; the hand-over line of `compound-routine`, unchanged.

- `claude --agent rb-compound:boss "<request>"`: `boss [atw | all the way] <target> [until <step>]`, `boss new story <name>`, `boss <epic> [batch <Bn>]`, `boss prepare <feature> | <epic> [batch <Bn>]`, `boss roadmap`, refusals and reports at the `<claude-config>` text.
- New in that session: `pmf on`, `pmf off`; `boss` alone accepted in pmf only.
- `/rb-compound:commit`, new.
- Output unchanged, except `boss roadmap`'s report: no `Schema:`, `Next:` or `Roadmap:` line.

### library API of package `boss-method` — new

Client code: agent `boss`.

- `SKILL.md`: input grammar, pipeline, phases, sorting, commits, report, pmf.
- References, loaded for their command only: prepare, roadmap.
- Loads `rb-compound:relevant-oq` and `rb-compound:commit`; reads `compound-routine/references/progress.md`; names `rb-compound:wkman-method` and `rb-compound:fixman-method`, never launches them.

### library API of package `commit` — new

Client code: agent `boss` (Skill tool), the user (`/rb-compound:commit`), tddman-method, codeman-method and checker (named to the user).

- `SKILL.md`: format `type(scope): description`, precommit checklist, the boss exception read from `compound-routine` §boss.

### CLI API of the acceptance scripts in `features/compound-plugins-epic/boss-agent/tests/` — new

Client code: the implementer, then `storyman submit`'s check.

- `bossagent-sweep.test.sh <rb-compound checkout>`: static passes; exit 0 green, 1 a failure, 2 cannot run.
- `bossagent-runs.test.sh <rb-compound checkout> [<case>…]`: cases `prepare`, `atw`, `roadmap`, `pmf`, `probe`; same exit codes, 2 on an API or usage limit.

Dependencies go one way: the scripts use the plugin, the plugin knows nothing of them; `boss` depends on its skills, no skill launches `boss`.

---

## Open Questions & Gaps

---

## Next Steps

- `storyman update boss-agent avec brainstorm`: fold the AC verdicts, the proposed edge cases and the signed entries; AC-BOSSAGENT-3 waits for OQ-BOSSAGENT-4, pmf's entries for OQ-BOSSAGENT-5.
- `designman boss-agent`: check the `Agent(rb-compound:<agent>)` form on Claude Code 2.1.327 first, then the split of `boss-method`, the fixtures and the five runs.

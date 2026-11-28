# Decisions and questions — worktree-epic

Log written by boss. Each entry: decision, alternative set aside, confidence.

## 2026-10-13 — boss worktree, batch B1

- D1 — Branch: work on `feat/worktree` in the worktree `/Users/nicolaszozol/code/claude-worktree`, as the caller asked, instead of boss's default `epic/worktree-epic`. Confidence: high (explicit instruction).
- D2 — Gap-WORKTREE-1 (AC-WORKTREE-2 wording): follow designman. `storyman refine` rewrites the clause "via `worktree open` si un worktree portait déjà la branche et `worktree create` sinon". Resolution `lgtm (boss)`. Confidence: high (herdr 0.9.3 behaviour).
- D3 — Gap-WORKTREE-2 (README.md l.26 and l.139 describe the old `boss wk`): added to the story's Documentation updates. Resolution `lgtm (boss)`. Confidence: high.
- D4 — OQ-WORKTREE-3: no dotfiles detection; `wk` never switches any checkout, so the AC-WORKTREE-6 refusal holds for every repo. Resolution `lgtm (boss)`. Confidence: high.
- D5 — OQ-WORKTREE-4: `wk <story>` opens `feat/<story>` even inside an epic; the report points to the epic's worktree when one exists. Resolution `lgtm (boss)`. Confidence: medium (alternative: redirect to the epic worktree by default).
- D6 — OQ-WORKTREE-5: `wk close` refuses to run from inside the worktree it closes. Resolution `lgtm (boss)`. Confidence: high.
- D7 — OQ-WORKTREE-6: skill = `SKILL.md` only, no `wk.sh` / `wk.ps1`. Resolution `lgtm (boss)`. Confidence: medium (alternative: scripts, more deterministic slug).
- D8 — Untracked inputs of the epic (epic, the three stories, the design) are committed with the first docs commit.
- D9 — ROADMAP.md is not touched, per the caller; the land step that removes the roadmap item is skipped.
- D10 — Design approved by boss after the fold (DRAFT → APPROVED).
- D11 — Owner decision (Nicolas, relayed by the coordinator, 2026-10-13): no skill named `worktree` (the word collides with git, herdr and Claude Code). The job is an agent, `agents/wkman.md`; the slang `wk` calls wkman. Supersedes OQ-WORKTREE-6 (SKILL.md only): wkman is an agent definition, still no `wk.sh` / `wk.ps1`. Story, design and epic reworded; the design goes back to DRAFT for the contract change, then boss approves it again.
- D12 — Design re-approved by boss after the wkman rewording (model opus, tools Read, Glob, Grep, Bash chosen by designman, kept).
- D13 — Implementation by codeman: `agents/wkman.md` + the `wk` slang line in `CLAUDE.md`. Validated by hand on a throwaway repo, git path only. Not run: herdr path (AC-WORKTREE-2), `herdr: unreachable`, Windows `setup.ps1` (no pwsh here). Progress: Requirements 21/21, AC 4/6.
- D14 — Report field: wkman prints `note:` on every close (nothing removed, story status), slightly wider than the design (note on the caller-inside refusal only). Kept: R-WORKTREE-81 and R-WORKTREE-84 need it. Confidence: high.
- D15 — storyman land done: docs (CLAUDE.md Code Routine, boss.md, README.md), design IMPLEMENTED, story LANDED, epic B1 closed. ROADMAP step skipped per caller. Follow-ups outside scope: README still names coder/tdd; root.archi.md missing; herdr path and Windows unverified.

## 2026-10-31 — boss chore-ignore, batch B2, with FIX-LONGWORKTREE-1

- D16 — Branch: `epic/worktree-epic` created from `main` HEAD (c670995). `settings.json`, modified outside this run, never staged.
- D17 — Pipeline run in full despite the size (brainstorm, story update, design, tddman, submit). bsman, storyman and designman wrote no Open Question: every doubt was settled by the request or verifiable. No entry signed `lgtm (boss)`.
- D18 — FIX-LONGWORKTREE-1 (`__future/`) carried as a distinct Requirements group of the design (R-CHOREIGNORE-21 to 24), outside the story's AC. tddman stamped `Fixed:` and closed the fix doc. Confidence: high (arbitration by Nicolas).
- D19 — Design approved by boss (DRAFT → APPROVED). Explicit folder names in each list, no generic `__*` rule. Confidence: high.
- D20 — `CLAUDE.md` §nxt is Nicolas's file: R-CHOREIGNORE-05, R-CHOREIGNORE-23 and AC-CHOREIGNORE-1 left as a hand-off. Submit run anyway (IMPLEMENTED with Progress 13/16): the gap is a documented hand-off, not a blocker. Confidence: medium (alternative: stop before submit until the hand-off lands).
- D21 — Follow-ups outside scope, from submit: `ubiquitous-language.md` « done is a location » entry still due (docman does not own it); archiman check findings on bulker doc comments and module/app wording; no root.archi.md.

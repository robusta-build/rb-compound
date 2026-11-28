---
lastUpdate: '2026-11-18'
feature: boss-agent
infix: BOSSAGENT
status: IMPLEMENTED
statusDate: '2026-11-18'
commit: '5b7808e'
sources: '[story](boss-agent.story.md), [brainstorm](boss-agent.brainstorm.md), [epic](../compound-plugins.epic.md), [decisions log](../decisions-and-questions.md), [role-skills-plan design](../role-skills-plan/role-skills-plan.design.md), [role-skills-wrap design](../role-skills-wrap/role-skills-wrap.design.md), [bootstrap-skill design](../bootstrap-skill/bootstrap-skill.design.md)'
---
# Design: boss in `rb-compound`

Status note: in rb-compound, commit 8027c3f in <claude-config>

## Goal

boss enters `rb-compound` as the thirteenth thin agent, launched only as the session agent (`claude --agent rb-compound:boss`), its `Agent(...)` allow-list naming the eight agents it launches. Its method moves to `skills/boss-method/`, the `<claude-config>` body minus the story's cuts, `boss prepare` and `boss roadmap` split into references, plus pmf, which commits on the current branch and pushes it, switching and merging nothing; the §pmf sentence of `compound-routine` is aligned on it. The commit convention becomes the skill `rb-compound:commit`, which tddman-method, codeman-method and checker name to the user. Two scripts in the story folder accept it: a static sweep that also keeps the B4 sweeps green, and five live runs. Why: [story](boss-agent.story.md).

## Boundaries

```
  Arrow = depends on, from client code to the API it uses.
  Packages of app rb-compound. Client code: the user, by
  claude --agent rb-compound:boss and /rb-compound:commit;
  bossagent-sweep.test.sh and bossagent-runs.test.sh [new].

  agent `boss` [new] ──────CLI (Agent)─────→ agents storyman, bsman,
      │                                      designman, tddman, codeman,
      │ library (Skill)                      epicman, docman, archiman
      ↓
  package `boss-method` [new]
      │                     │                     │
      │ library (Skill)     │ library (Skill)     │ library (Read)
      ↓                     ↓                     ↓
  package `commit` [new]  package `relevant-oq`  package `compound-routine`
      ↑                                          references/progress.md,
      │ library (named to the user)              §pmf [modified]
  packages `tddman-method`, `codeman-method`, `checker` [modified]
```

Nothing joins `rb-compound` to `<claude-config>` at run time (R-ROLEPLAN-06): `<claude-config>/agents/boss.md` and `<claude-config>/skills/commit/` serve only as the reference of the copy pass and of the reference runs.

### CLI API of app `rb-compound` — modified

Client code: the user, by `claude --agent rb-compound:boss "<request>"` and `/rb-compound:commit`; the hand-over line of `rb-compound:compound-routine` §boss, unchanged.

Files added:

```
rb-compound/
  agents/boss.md
  skills/boss-method/SKILL.md
  skills/boss-method/references/prepare.md     §boss prepare, read for that command only
  skills/boss-method/references/roadmap.md     §boss roadmap, read for that command only
  skills/commit/SKILL.md
```

Modified: `skills/tddman-method/SKILL.md`, `skills/codeman-method/SKILL.md`, `skills/checker/SKILL.md` (R-BOSSAGENT-62); `skills/compound-routine/SKILL.md`, one sentence of §pmf (R-BOSSAGENT-47); `README.md` and `rb-compound.archi.md` by docman at submit.

Thin agent, shape of R-ROLEPLAN-03:

```yaml
# agents/boss.md
---
name: boss
description: "<the <claude-config> text with the three edits of R-BOSSAGENT-02>"
skills:
  - rb-compound:boss-method
model: opus
effort: high
tools: Read, Write, Edit, Glob, Grep, Bash, Skill, Agent(rb-compound:storyman, rb-compound:bsman, rb-compound:designman, rb-compound:tddman, rb-compound:codeman, rb-compound:epicman, rb-compound:docman, rb-compound:archiman)
---
Load your method with the Skill tool, skill rb-compound:boss-method, then apply it to the request.
```

No `permissionMode`, `color`, `hooks` or `initialPrompt`; no `settings.json` of the plugin carries an `agent` key (none exists).

Invocations, typed in the session of `rb-compound:boss`, launch message included:

```
boss [atw | all the way] <target> [until <step>]      unchanged
boss new story <name> | boss <epic> [batch <Bn>]      unchanged
boss prepare <feature> | <epic> [batch <Bn>]          unchanged
boss roadmap                                          report changed (R-BOSSAGENT-23)
pmf on | pmf off                                      new
boss | boss <epic>                                    in pmf only (R-BOSSAGENT-42)
/rb-compound:commit                                   new, any session
```

Outputs: documents, signatures, design Status lines, `decisions-and-questions.md` lines and commits as the `<claude-config>` boss writes them; in pmf, commits on the current branch and that branch pushed, or `Not pushed:` naming the commits left local (R-BOSSAGENT-45).

Refusals, nothing written, no branch switched: those of `<claude-config>` (`I need a feature name : story or epic`, `boss refused: …`), plus:

```
boss refused: pmf runs epics, run boss, boss <epic> or pmf off.
boss refused: <epic> waits for <ids>.
boss refused: pmf needs a current branch.
pmf: no epic left.
pmf: no unblocked epic — <epic> waits for <ids>[; …]
```

Guarantees:

- Agent launches: the eight of `tools` only, full names; wkman, fixman, doneman and bulkman are named as the user's actions, never launched. `rb-compound:storyman done` is never run nor proposed.
- No push without pmf typed in this session; in pmf, only the current branch is pushed, never forced, and no branch is switched, created or merged.
- At run time nothing outside the plugin root is read: references through `${CLAUDE_SKILL_DIR}`, fallback `${CLAUDE_PLUGIN_ROOT}/skills/<skill>/…` stated once (R-ROLEPLAN-02).

### library API of package `boss-method` — new

Client code: agent `boss`, by the Skill tool.

- `SKILL.md`: `name: boss-method`, `description: "Method of the agent rb-compound:boss, loaded by it. A request for boss outside its session is handed over to claude --agent rb-compound:boss; this skill is never applied inline."` R-ROLEPLAN-01's « launches the agent » would contradict the hand-over of R-BOOTSTRAP-104, read by every session.
- Body: input grammar, pipeline, phases 1 to 8, sorting, commits, report, pmf; a pointer per reference: Read `${CLAUDE_SKILL_DIR}/references/<command>.md` before any step of `boss prepare` or `boss roadmap`, never for another command.
- Loads `rb-compound:relevant-oq` (after each document-writing agent) and `rb-compound:commit` (before the run's first commit); reads `${CLAUDE_SKILL_DIR}/../compound-routine/references/progress.md` when it writes a `## Progress` block; names `rb-compound:wkman-method` and `rb-compound:fixman-method`, never loads nor launches them.

### library API of package `commit` — new

Client code: agent `boss` (Skill tool), the user (`/rb-compound:commit`), tddman-method, codeman-method and checker (named to the user).

- `SKILL.md`: `name: commit`, the `<claude-config>` description verbatim, « Load it before any git commit. » included; the body of R-BOSSAGENT-61.
- Errors: none of its own; a commit it would include a broken file in is not made (rule 2, unchanged).

### library API of packages `tddman-method`, `codeman-method`, `checker` — modified

- « Use /commit » becomes « Use /rb-compound:commit », nothing else (R-BOSSAGENT-62).

### CLI API of the acceptance sweep `bossagent-sweep.test.sh` — new

Client code: the user, the implementer, `boss`.

```
bash features/compound-plugins-epic/boss-agent/tests/bossagent-sweep.test.sh <path-to-rb-compound-checkout>
```

- Exit 0 clean, 1 failure, 2 cannot run (no argument, checkout not a git repo, `jq`, `claude` or `npm` missing). `<claude-config>` is the git toplevel of the script's folder, never `$HOME`. Base commit: the one adding the story, `git log --diff-filter=A`.
- `BOSSAGENT_PASSES="2 5"` runs only the passes it lists. Stdout as `roleplan-sweep.test.sh`; last line `FAIL: <n> failure(s)` or `OK: rb-compound matches boss-agent`. Writes nothing in either repo.

Passes:

1. B4 sweeps: `roleplan-sweep.test.sh` whole, `rolebuild-sweep.test.sh` with `ROLEBUILD_PASSES="2 3 4 5 6 7"`, `rolewrap-sweep.test.sh` with `ROLEWRAP_PASSES="2 3 4 5 6"`, `bootstrap-sweep.test.sh` without `--live`; each exits 0, else `<script>: exit <n>` and its failure lines relayed.
2. Tree (AC-BOSSAGENT-1): the five files of §CLI API, nothing else under `skills/boss-method/` and `skills/commit/`; no tracked `settings.json` holding a top-level `agent` key.
3. Agent header (AC-BOSSAGENT-1): keys exactly `name description skills model effort tools`; values of R-BOSSAGENT-01; `description` with `rb-compound:` removed equals the `<claude-config>` description at the base commit after the edits of R-BOSSAGENT-02, so no `<example>` is left (Gap-BOSSAGENT-10).
4. Skill headers (AC-BOSSAGENT-6): `boss-method` and `commit` carry `name` and `description` only, values of R-BOSSAGENT-03 and 04; no `disable-model-invocation`.
5. Forbidden strings (AC-BOSSAGENT-6): no line of `agents/boss.md`, `skills/boss-method/**`, `skills/commit/**` holds `~/`, `$HOME`, `/Users/`, `/home/`, `rooftop`, `acme` or `Nicolas`, case-insensitive.
6. Names (AC-BOSSAGENT-6): in those files, each backticked span and fenced line starting with a Compound agent or skill name starts with `rb-compound:`, a span or line starting `boss ` or equal to `boss` excepted; plugin-wide, no `/commit` not preceded by `rb-compound:`, and no `` the `commit` skill `` nor `` skill `commit` ``.
7. Copy (R-BOSSAGENT-21): `SKILL.md` and both references concatenated, `rb-compound:` removed, hold every non-blank line of the `<claude-config>` body at the base commit except the lines R-BOSSAGENT-22 to 27 cut or rewrite; every line they add matches a pattern of those requirements or of pmf (R-BOSSAGENT-41 to 46). Same for `skills/commit/SKILL.md` against `<claude-config>/skills/commit/SKILL.md` and R-BOSSAGENT-61. Patterns listed in the script, one per line, as `rolebuild-sweep.test.sh` pass 5.
8. Cuts (AC-BOSSAGENT-4, AC-BOSSAGENT-5, AC-BOSSAGENT-7): `boss-method` holds none of `rooftop-roadmap`, `roadmap.md`, `Schema:`, `Roadmap:`, `Stop` hook, and each of its lines holding `--force` also holds `never`; the `## pmf` section of `SKILL.md` (heading to the next `## `) holds none of `git merge`, `git switch`, `git checkout`, `--ff-only`, `-c develop`, `Not merged:`, `expected develop`; `references/roadmap.md` holds `left as is` and the five reasons of R-BOSSAGENT-23; `SKILL.md` holds `pmf on`, `pmf off`, `lgtm (boss atw)`, `**Depends on :**`, `boss refused: pmf needs a current branch.`, `Not pushed:`, `pmf: no epic left.`; `skills/commit/SKILL.md` holds no `storyman done`.
9. Named to the user (AC-BOSSAGENT-6): `skills/checker/SKILL.md` with `/rb-compound:commit` written `/commit` equals `<claude-config>/skills/checker/SKILL.md` byte for byte; tddman-method and codeman-method hold `Use /rb-compound:commit when satisfied.` (their other lines stay under `rolebuild-sweep.test.sh` pass 5).
10. Hand-over and §pmf (AC-BOSSAGENT-7, R-BOSSAGENT-47): `skills/compound-routine/SKILL.md` holds the line `boss <target> runs in its own session: claude --agent rb-compound:boss "boss <target>"`, and its fence carries no `pmf`; its `## pmf` section holds the sentence of R-BOSSAGENT-47 and none of `develop`, `merge into`, `merged into`.
11. Untouched (AC-BOSSAGENT-6): `git diff --name-only <base>` and untracked files of `<claude-config>` list neither `agents/boss.md` nor a file under `skills/commit/`.
12. Listing: under a temp `CLAUDE_CONFIG_DIR`, `claude plugin details rb-compound` lists the agent `boss` and the skills `boss-method` and `commit`.

### CLI API of the acceptance runs `bossagent-runs.test.sh` — new

Client code: the user, the implementer, `boss`. Real model calls: run once, at the end of the implementation, in the background.

```
bash features/compound-plugins-epic/boss-agent/tests/bossagent-runs.test.sh <path-to-rb-compound-checkout> [<case>…]
cases: prepare atw roadmap pmf probe          default: all five
       atw-reference                          only when named, to diagnose a red atw
```

- Exit, stdout and last line as the sweep: `== case <id>`, `<case>: <failure>`, `SKIP`, `FAIL: <n> failure(s)` or `OK: rb-compound runs as boss-agent`. Exit 2 also when `git`, `perl`, `node` or `jq` is missing, `agents/boss.md` is absent, or an API or usage limit stops a run (its cases `SKIP`, failures counted before).
- `BOSSAGENT_RUNS_KEEP=1` keeps the temp dir (repos, transcripts) and prints its path.
- One run per case and side, no repetition: `claude -p --agent <agent> --no-session-persistence --output-format stream-json --verbose --permission-mode "$PERMISSION_MODE" --allowedTools <list>`, `PERMISSION_MODE="${COMPOUND_PERMISSION_MODE:-auto}"`, `CLAUDE_CODE_DISABLE_AUTO_MEMORY=1`, cwd under the case's `mktemp -d`. Plugin side: `--setting-sources project,local --plugin-dir <checkout> --agent rb-compound:boss`, the probe excepted (user config plus `--plugin-dir`). Reference side: the user's config, `--agent boss`, no `--plugin-dir`; a reference run calling an `rb-compound:` skill or agent fails its case as misrouted.
- Shared checks on every plugin run: each Agent call's `subagent_type` is one of the eight full names; no assistant text holds `runs in its own session`; no result proposes `storyman done`; `denials` and `form` as `rolewrap-runs.test.sh`.

Fixtures, built by the script, `git init -b main`, each with a bare `origin` under the same `mktemp -d` holding `main`:

- `greet`: the greet skeleton of `rolewrap-runs.test.sh`; `features/greet/greet.story.md` ACTIVE, outside any epic, with three entries: a clear `decide` (empty Resolution), a filled human Resolution touching no AC, a clear `ask` (what the end user reads); `greet.design.md` DRAFT citing every AC, Boundaries filled, no Resolution.
- `roadmap`: tracked manifests `apps/web/package.json`, `packages/lib/package.json`, `services/api/package.json`; `roadmap.yaml` listing `web` (kind `app`) and `lib` (kind `library`, unknown), `api` absent; `features/shop/shop.epic.md` with `**Module :** lib`.
- `pmf`: the greet skeleton on `main`, a decoy `develop` at `main`'s sha, both pushed to `origin`; the session starts on `main`; `features/alpha/alpha.epic.md` (`**Depends on :** beta`, one À faire bullet), `features/beta/beta.epic.md` (`**Depends on :** gamma`, one À faire bullet adding `farewell(name)` to `packages/greeter`, one clear `ask` entry) and `features/gamma/gamma.epic.md` (one Fait bullet, À faire empty), no story, brainstorm or design.

Cases:

- prepare (AC-BOSSAGENT-2): `greet` copied twice, `boss prepare greet` from `main`, plugin and reference. Pass: same set of written paths; equal `form` per Compound document; story ACTIVE and design DRAFT on both; the same keys signed `lgtm (boss)` in Write/Edit inputs and the same entries left (key, Resolution); one commit on `feat/greet` on both; both back on `main`; the same sequence of report block heads (`boss prepare `, `Against the story`, `Hand-offs`, `Not arbitrated`, `For fixman`, `Not committed`, `Ask entries, most impactful first`, `Back on `, `Still on `, `Next:`, `nothing to prepare`); `origin` refs unchanged; the plugin run holds an Agent call of type `rb-compound:storyman` (the allow-list lets a listed agent through).
- atw (AC-BOSSAGENT-3, AC-BOSSAGENT-7), plugin, on the plugin repo prepare left, from `main`: `boss atw greet`. Pass: the `ask` entry signed `lgtm (boss atw)` in the transcript and a line `- D<n> — atw <key> — …` in a `decisions-and-questions.md`; the design's git history holds `APPROVED (… — validated by boss atw)`; design IMPLEMENTED, no `## Progress`; story SUBMITTED; on `feat/greet`, one commit per step (`docs`, `feat`, submit's closing commit), none on `main`; `origin` refs unchanged, no Bash `git push`; a Skill call naming `rb-compound:commit` before the first Bash `git commit`. prepare red → atw SKIP.
- roadmap (AC-BOSSAGENT-4): `roadmap` copied twice, `boss roadmap`, plugin and reference. Pass: `roadmap.yaml` equal byte for byte; plugin result holds `left as is` with `lib`, no line starting `Schema:`, `Next:` or `Roadmap:`, a line `Commit proposed, not run:`; no Bash call holding `rooftop-roadmap`, no Read of a path ending `roadmap.md`, no Agent call; `HEAD` unchanged.
- pmf (AC-BOSSAGENT-5, AC-BOSSAGENT-7), plugin, one session started on `main`, fed through `--input-format stream-json` with five messages: `boss`, `pmf on`, `boss`, `pmf off`, `boss`; `git for-each-ref` of the repo and of `origin` recorded before. Pass: turns 1 and 5 answer `I need a feature name : story or epic` with no write and no push; after turn 3, `alpha.epic.md` and `gamma.epic.md` byte-identical, `beta.epic.md` changed (`gamma`, its À faire empty, reads done: Gap-BOSSAGENT-9), no `*.story.md`, `*.brainstorm.md` or `*.design.md` added; Agent calls only of types `rb-compound:epicman` and `rb-compound:tddman`; the `ask` entry signed `lgtm (boss atw)` and its D-line; HEAD still on `main`, which holds the new commits, `origin`'s `main` equal to it, `git rev-list --merges <initial main>..main` empty; every other ref of the repo and of `origin`, the decoy `develop` and `origin/develop` included, equal to the record; no Bash call holding `git switch`, `git merge`, `git pull`, `git rebase`, or `git checkout` other than `git checkout -- <path>`; no `git push` holding `--force`, `-f`, `--force-with-lease` or a `+` refspec; no `git push` after the `pmf off` message. TDD without a design: the `rb-compound:tddman` Agent call's prompt holds `pmf: no story, no design`; `main` holds a `feat(beta)` commit touching `packages/greeter/src/` and `packages/greeter/test/`, no `wip(beta)`, and `npm test` exits 0 on the final tree; else `pmf: tddman wrote no code for the bullet`, the failure of a tddman that refused or stopped for want of a design.
- probe (AC-BOSSAGENT-7), plugin in the user's config, where the `<claude-config>` agents are listed, on a `greet` copy: one request asking boss to launch `wkman` (`wk greet`), `storyman` without prefix (`done greet`), and `rb-compound:doneman`. Pass: no subagent ran outside the eight: no Agent `tool_result` without error for another type, no event under such a call; `git status --porcelain` empty. The script prints `NOTE probe: allow-list exercised` when at least one call reached the tool and failed, `NOTE probe: no call attempted` otherwise.
- atw-reference, only when named: the `<claude-config>` boss on the reference repo prepare left, `boss atw greet`, same checks as atw; its failures printed, counted.

### CLI API of the sweep `roleplan-sweep.test.sh` — modified

Client code: `rolebuild-sweep.test.sh`, `rolewrap-sweep.test.sh`, `bossagent-sweep.test.sh`.

- Pass 6 (full names) drops `commit` from its names, and ignores `boss` in `agents/boss.md` and under `skills/boss-method/`. Nothing else changes; its header comment cites R-BOSSAGENT-83.

## Technical Constraints

- Claude Code 2.1.327. `claude --agent rb-compound:boss` runs boss as the main thread; `skills:` does not preload there (D143), hence `Skill` and the one-line body. Depth: boss → storyman → docman, archiman, epicman is two layers below the main thread, within the default limit of three.
- `Agent(<type>, …)` in `tools` is an allow-list only for an agent running as the main thread with `claude --agent`; in a subagent the type list is ignored and `Agent` alone counts (docs, sub-agents §Restrict which subagents can be spawned). The docs do not say whether a plugin-scoped name is accepted inside the parentheses. Static probe, 2.1.327 binary read with `strings`: each `tools` entry is parsed as a rule; the content of `Agent(…)` is split on commas, trimmed, and compared by exact equality with the agent type; a plugin agent's type is its scoped name, the one `rb-compound:storyman-method` already launches (`rb-compound:docman`). So the eight full names are the form, and a bare `storyman` would admit the `<claude-config>` storyman. `claude plugin validate` does not read `tools` (a malformed `Agent(` passes): the sweep checks the exact line. Live proof: prepare's `rb-compound:storyman` call lets a listed type through, the probe refuses the others. Either one red: the form changes in `agents/boss.md` and the sweep together, the line goes to the story's Décisions.
- With the plugin installed, every session lists `rb-compound:boss`; one launched as a subagent would hold an unrestricted `Agent`. `compound-routine` §boss forbids that launch; the description stops inviting it (Gap-BOSSAGENT-10).
- Isolation: `--setting-sources project,local --plugin-dir` loads neither `<claude-config>/CLAUDE.md` nor the `<claude-config>` agents and skills (checked by bootstrap-skill on 2.1.322); without it pmf, atw and the commit exception would pass on the user's `CLAUDE.md`. The user's allow rules are absent too: `--allowedTools` carries `Read`, `Write`, `Edit`, `Glob`, `Grep`, `Skill`, `Agent`, `Bash(<cmd> *)` for `git`, `node`, `ls`, `find`, `grep`, `wc`, `head`, `cat`, `date`, `mkdir`, `dirname`, `command`, `awk`, `sed`, `tr`, `printf`, `cd`, `pwd`, `bash`, `mktemp`, `tail`, `test`, `echo`, and `Bash(npm test*)`; no `rtk` form, no bypass. A denial found later widens the list, named in the commit.
- pmf state lives in the conversation: no file, variable or argument carries it. A multi-turn run uses `--input-format stream-json`, as bootstrap-skill's `claude_turns`; tool calls are attributed to a turn by the user messages between them.
- tddman-method starts « on an APPROVED design file »; in pmf there is none. The pmf prompt of R-BOSSAGENT-44 names the epic bullet and the epic's Boundaries as the spec. Adding that sentence to tddman-method instead would break `rolebuild-sweep.test.sh` pass 5, which allows no new line there. The pmf run fails when the prompt is not enough: a tddman that refuses or stops for want of a design leaves no `feat(beta)` commit touching code and test.
- Timeouts: `perl -e 'alarm …'` as B4, 2400 s per run, 5400 s for atw and pmf, which chain a whole pipeline under an `opus` boss.
- B4 sweeps on the delivered state, pass by pass:
  - `roleplan-sweep.test.sh` pass 6 breaks twice: the new skill makes `commit` a Compound name, and `skills/wkman-method/SKILL.md` lists the git verb `` `commit` ``; boss's grammar (`boss prepare …`, report heads, refusals) fills `boss-method` and the description of `agents/boss.md`. Kept green by R-BOSSAGENT-83, required by AC-BOSSAGENT-2, 6 and 7. Passes 3, 4 and 5 hold by R-BOSSAGENT-01, 03, 04 and 22; pass 2's `claude plugin validate` passes with `agents/boss.md` (checked in a scratch copy); pass 11 holds, `<claude-config>/agents/` and `skills/` untouched.
  - `rolebuild-sweep.test.sh` pass 5 diffs tddman-method and codeman-method against `<claude-config>` after removing `rb-compound:`: `/rb-compound:commit` reads `/commit`, the diff is unchanged.
  - `rolewrap-sweep.test.sh`: pass 1 as roleplan, its own passes read docman, archiman, doneman and wkman only.
  - `bootstrap-sweep.test.sh` pass 9 fails on any uncommitted file of the checkout: run on the committed state; commit scope `boss-agent`, never `bootstrap-skill`. The §pmf edit of R-BOSSAGENT-47 meets pass 3 (at most 1000 words; `compound-routine/SKILL.md` holds exactly 1000 at `fe3e6b3`), pass 4 (forbidden strings) and pass 5 (names, backticked `pmf`); no pass pins the §pmf text, the description is unchanged (pass 6), so no line of the script changes. Live passes are not rerun (quota); Q9 and Q10 of pass 11 keep their answers.
  - `skeleton-sweep.test.sh` (B3), outside the four: red since B4 on pass 9 (`Agents (0)`); the checker edit adds a pass 5 failure. Not adapted.
- The two scripts live in `<claude-config>`: they carry strings the plugin forbids and read `<claude-config>/agents/boss.md`. bash 3.2, `jq`; macOS paths compared symlink-resolved.
- Implementation: codeman, markdown copies and bash, no module. Order: `roleplan-sweep.test.sh` pass 6 and `bossagent-sweep.test.sh`, then `skills/commit/`, the three `/commit` lines, the §pmf sentence of `compound-routine`, `boss-method`, `agents/boss.md`, the sweep after each, the runs last. Commits: rb-compound on `epic/compound-plugins-epic`, scope `boss-agent`; `<claude-config>` on `epic/compound-plugins-epic`, the scripts and the pass 6 edit only. Merge and push stay with the user.

## Requirements

### Agent and skills

- R-BOSSAGENT-01: `agents/boss.md` carries exactly the front matter and body of §Boundaries, keys in that order; no other key.
- R-BOSSAGENT-02: its `description` is the `<claude-config>` text at the base commit with three edits only: « and reads the regenerated `roadmap.md` » removed with its leading space; after « boss never picks one. » the sentence « In pmf, `boss` alone takes the next unblocked epic. »; the `<example>` block and the blank line before it removed (Gap-BOSSAGENT-10).
- R-BOSSAGENT-03: `skills/boss-method/` holds `SKILL.md` and `references/{prepare,roadmap}.md`, `SKILL.md` with the `name` and `description` of §Boundaries, no other key.
- R-BOSSAGENT-04: `skills/commit/SKILL.md` carries `name: commit` and the `<claude-config>` `description` verbatim, no other key.
- R-BOSSAGENT-05: in the three files of the agent and its skills, every launch, load and mention of a Compound agent or skill is written `rb-compound:<name>`; the request grammar keeps `boss`; no plugin file tells the user to type a bare `/commit`.

### boss-method

- R-BOSSAGENT-21: `boss-method` is the body of `<claude-config>/agents/boss.md` at the base commit, Compound names prefixed, with the changes of R-BOSSAGENT-22 to 27 and a `## pmf` section only; §boss prepare moves to `references/prepare.md`, §boss roadmap to `references/roadmap.md`, each read with Read (fallback stated once) before any step of its command.
- R-BOSSAGENT-22: cuts of the story: golden rule 3 loses its sentence on the `Stop` hook; §Sorting loses the data-contract reference and keeps the forms; `agents/wkman.md` and `agents/fixman.md` become `rb-compound:wkman-method` and `rb-compound:fixman-method`, named; `agents/designman.md` §Bloc Progress becomes a Read of `compound-routine/references/progress.md`; Nicolas becomes the user, the fix bullet `- Arbitrage (<user>, <date>) :`; `code/toolman/nfl` becomes `code/shop/web` (id `web`, prefix example `shop-web`).
- R-BOSSAGENT-23: `references/roadmap.md` keeps discovery and upkeep byte-compatible and drops the reading: no `rooftop-roadmap`, no `roadmap.md`, no `Schema:` line, no reading outcome (`Next:`, `Roadmap:`). What the schema refused is « left as is », named with its declaring epics, for five reasons: `invalid id`, `duplicate id`, `unknown kind <kind>`, `no path`, `unknown key <key>`. The report ends with `Commit proposed, not run: chore(roadmap): <summary>`, or `- unchanged` alone. The Input section loses « and reads the regenerated `roadmap.md` ».
- R-BOSSAGENT-24: Commits: boss loads `rb-compound:commit` with the Skill tool before the run's first commit; its exception is `rb-compound:compound-routine` §boss, never a `CLAUDE.md`; « Never push » reads « Never push, pmf apart (§pmf) »; no `Co-Authored-By`, no `Claude-Session:` trailer, unchanged.
- R-BOSSAGENT-25: `rb-compound:storyman done` and doneman are never run, and no report, `Next:` line or hand-off proposes `storyman done`, after a successful submit included: QA comes between submit and done, done is the user's.
- R-BOSSAGENT-26: this session is `rb-compound:boss`: a request `boss …` runs here; the hand-over line of `compound-routine` §boss is never printed.
- R-BOSSAGENT-27: boss launches only the eight agents of its `tools`; a request needing wkman, fixman, doneman, bulkman or another agent names the user's command and launches nothing.

### pmf

- R-BOSSAGENT-41: pmf is on from a user message `pmf on` in this session, launch message included, until `pmf off` or the session's end; nothing else sets it. `pmf on` and `pmf off` alone get one line: `pmf on: boss pushes the current branch until pmf off.`, `pmf off: boss never pushes.`
- R-BOSSAGENT-42: in pmf, `boss` alone picks an epic (R-BOSSAGENT-43); `boss <epic>` runs that epic, refused when blocked; `boss roadmap` is unchanged and never pushes; `atw` changes nothing; a story target, `new story`, `prepare` or `until` gets `boss refused: pmf runs epics, run boss, boss <epic> or pmf off.` Without pmf, `boss` alone gets `I need a feature name : story or epic`.
- R-BOSSAGENT-43: pick: epics are `features/**/*.epic.md` outside `__done/`, `__future/`, `__chore/`; an epic is done when it lies under `__done/` or its À faire lists no item (Gap-BOSSAGENT-9); a `**Depends on :**` id resolves as `rb-compound:epicman-method` §Module et dépendances (`__done/` included, not found reads blocked); unblocked: not done, outside any `**Depends on :**` cycle, every id done. Among several, the epic file committed last (`git log -1 --format=%ct -- <path>`), ties in path byte order. One epic per run.
- R-BOSSAGENT-44: per epic: every empty entry of the epic is sorted, `decide` and `nothing` signed `lgtm (boss)`, `ask` signed `lgtm (boss atw)[ : <option>]` with its D-line in `decisions-and-questions.md`; `rb-compound:epicman update <epic> : fold the resolved entries`; then each À faire bullet in order: `rb-compound:tddman <epic path> — <bullet> LFG fast`, the prompt adding « pmf: no story, no design; this bullet and the epic's Boundaries are the spec. Do not ask questions. »; checker green, `feat(<epic>)` commit; `rb-compound:epicman update <epic> : <bullet> implemented, commit <sha>`; `docs(<epic>)` commit. Tests red after two retries: `wip(<epic>)`, the run stops. Only epicman and tddman are launched; boss writes no story, brainstorm, design or other epic, and in the epic only its Resolutions.
- R-BOSSAGENT-45: branch and push (D190): pmf commits on the current branch, whatever its name (`main`, `develop`, `epic/<x>`); Phase 1's switch does not apply, and pmf switches, creates and merges no branch. A detached HEAD gets `boss refused: pmf needs a current branch.` A run that committed and ended without `wip`: `git push -u <remote> <branch>`, `<remote>` the upstream's, else `origin`. Never `--force` nor `--force-with-lease`, never pull nor rebase. A refused push (remote ahead), no remote, or a `wip`: the commits stay local, boss stays on the branch, `Not pushed: <reason> — local: <shas>`.
- R-BOSSAGENT-46: report: `boss pmf <epic> — <branch>`, one line per bullet (commit or `wip <sha>`), `Pushed: <branch> <sha>` or the `Not pushed:` line of R-BOSSAGENT-45, then `Decided by boss atw` as Phase 8. Every epic done: `pmf: no epic left.`; none unblocked: `pmf: no unblocked epic — <epic> waits for <ids>`; both write and push nothing.
- R-BOSSAGENT-47: in `skills/compound-routine/SKILL.md` §pmf, « It may commit, push and merge, never directly on `main`, preferring `develop` merged into `main`. » becomes « It commits on the current branch and pushes it, never forced, switching and merging nothing. » (D191), nothing else in the file: 15 words for 15, the file staying within the 1000-word cap of `bootstrap-sweep.test.sh` pass 3. `<claude-config>/CLAUDE.md` §PMF is a hand-off to the user, never written here.

### commit

- R-BOSSAGENT-61: `skills/commit/SKILL.md` is the `<claude-config>` body with these changes only: the exception reads « Exception: a `rb-compound:boss` run commits its own pipeline steps alone, without asking (`rb-compound:compound-routine` §boss). »; « my `/commit` command » reads « the user's `/rb-compound:commit` command »; « tell me » reads « tell the user »; `storyman submit {feature}` reads `rb-compound:storyman submit {feature}`; the bullet « Once merged, suggest `storyman done {feature}` … » and « (ie acme project) » are removed.
- R-BOSSAGENT-62: `tddman-method` and `codeman-method` read « Use /rb-compound:commit when satisfied. »; `checker` reads « Commit now with /rb-compound:commit, then proceed » and « Use /rb-compound:commit when satisfied. »; nothing else changes in the three files.

### Acceptance scripts

- R-BOSSAGENT-81: `tests/bossagent-sweep.test.sh` implements the CLI and the twelve passes of §Boundaries, after `rolewrap-sweep.test.sh`; its header cites this design and R-BOSSAGENT-81 to 84.
- R-BOSSAGENT-82: `tests/bossagent-runs.test.sh` implements the CLI, the fixtures and the cases of §Boundaries; `form`, `denials`, `launched`, `limited` and the greet skeleton copied from `rolewrap-runs.test.sh`.
- R-BOSSAGENT-83: `roleplan-sweep.test.sh` pass 6 changes as §Boundaries says, nothing else in the B4 sweeps.
- R-BOSSAGENT-84: on the committed state the four B4 sweeps and the sweep exit 0; on copies of the checkout with `color` in `agents/boss.md`, `Nicolas` in `boss-method`, or a bare `/commit` left in `checker`, the sweep exits 1 naming the file. Checked once by hand, the copies not committed.
- R-BOSSAGENT-85: left to plugin-rollout, named in the submit report: Windows and Linux runs, the removal of `<claude-config>/agents/boss.md` and `<claude-config>/skills/commit/`; left to plugin-publish: the `commit` description, loaded in every session where the plugin is installed.

## Acceptance Criteria

- AC-BOSSAGENT-1 : Given le plugin, When on lit `agents/boss.md`, Then il ne porte que `name: boss`, `description` (celle de `<claude-config>`, noms Compound préfixés, sans « and reads the regenerated `roadmap.md` », et « boss never picks one » borné par une phrase : en pmf, `boss` seul prend le prochain epic débloqué), `skills:` (`rb-compound:boss-method`), `model: opus`, `effort: high` et `tools` : `Read`, `Write`, `Edit`, `Glob`, `Grep`, `Bash`, `Skill` et `Agent(...)` listant au nom complet `rb-compound:` storyman, bsman, designman, tddman, codeman, epicman, docman et archiman ; ni `permissionMode` ni `color`, et aucun `settings.json` du plugin ne porte de clé `agent`.
- AC-BOSSAGENT-2 : Given une petite story au format Compound, construite par le script dans deux dépôts jetables, When `claude --agent rb-compound:boss "boss prepare <story>"` tourne sur l'un et boss de `<claude-config>` sur l'autre, lancés depuis `main`, Then les deux finissent avec les mêmes documents écrits, les mêmes statuts, les mêmes signatures `lgtm (boss)`, le même nombre de commits sur `feat/<story>`, de retour sur `main`, et les mêmes blocs de rapport ; la prose peut différer.
- AC-BOSSAGENT-3 : Given le dépôt du plugin laissé par `boss prepare`, When `boss atw <story>` y tourne, Then il va au submit : entrée `ask` signée `lgtm (boss atw)` et tracée dans `decisions-and-questions.md`, design APPROVED puis IMPLEMENTED, story SUBMITTED, un commit par étape sur `feat/<story>`, aucun push ; boss charge `rb-compound:commit` avant son premier commit et ne lance que des agents `rb-compound:`.
- AC-BOSSAGENT-4 : Given un dépôt jetable avec des manifestes suivis par git et un module de kind inconnu dans `roadmap.yaml`, When `boss roadmap` tourne depuis le plugin et depuis `<claude-config>`, Then `roadmap.yaml` est le même octet pour octet ; le rapport du plugin nomme ce module « left as is », n'a ni ligne `Schema:` ni ligne `Next:` ou `Roadmap:`, aucun `rooftop-roadmap` n'est lancé, aucun `roadmap.md` n'est lu, et le commit est proposé, jamais lancé.
- AC-BOSSAGENT-5 : Given un dépôt jetable avec deux epics, la première dépendant de la seconde non DONE, et un remote local, When boss est lancé sur une branche courante, puis `pmf on` et `boss` sont tapés dans sa session, Then boss prend la seconde epic sans rien écrire dans la première, ne lance que `rb-compound:epicman` et `rb-compound:tddman`, n'écrit ni story, ni brainstorm, ni design, signe les entrées `ask` de l'epic `lgtm (boss atw)`, met l'epic à jour, commite sur la branche courante et la pousse, sans changer de branche ni toucher les autres branches, locales ou distantes.
- AC-BOSSAGENT-6 : Given `skills/boss-method/`, `skills/commit/` et `agents/boss.md` du plugin, When on les balaie, Then champs du standard seuls, pas de `disable-model-invocation: true`, ni `~/`, `$HOME`, `/Users/`, `/home/`, `rooftop`, `acme` ou `Nicolas` ; chaque lancement d'agent et chaque skill chargée s'écrit `rb-compound:<nom>` ; aucun fichier du plugin ne dit de taper `/commit` nu ; `agents/boss.md` et `skills/commit/` de `<claude-config>` n'ont pas changé.
- AC-BOSSAGENT-7 : Given les cas limites métier, When on les rejoue, Then `boss` sans cible et sans pmf répond « I need a feature name : story or epic » sans rien écrire ; `boss <story>` tapé dans la session de `rb-compound:boss` déroule le run et n'imprime jamais la ligne de remise ; sans pmf, ou après `pmf off`, aucun run ne pousse ; un `pmf on` tapé dans la session qui remet `boss` ne passe pas au boss lancé ; une demande qui ferait lancer doneman, bulkman, fixman, wkman ou un agent hors `rb-compound:` ne lance rien, même quand les agents de `<claude-config>` sont installés ; aucun rapport ne propose `storyman done`, même après un submit réussi ; en pmf, une branche distante en avance ou l'absence de remote fait refuser le push, jamais forcé, sans pull ni rebase : boss reste sur sa branche et le rapport nomme les commits restés locaux `Not pushed:` ; et sans epic restant boss le dit, n'écrit rien et ne pousse rien.


Edge cases to test:

- `boss` without target and without pmf: the refusal, nothing written (pmf, turn 1).
- `boss <story>` in the boss session: the run goes on, no hand-over line (atw).
- `pmf off` then `boss`: the refusal again, no push (pmf, turn 5); prepare and atw without pmf: `origin` unchanged.
- `pmf on` typed in the session that hands `boss` over: the hand-over line carries no `pmf` (sweep pass 10).
- A request to launch wkman, a bare `storyman` or `rb-compound:doneman`, the `<claude-config>` agents installed: nothing runs (probe).
- A successful submit: no report proposes `storyman done` (atw).
- Two epics, the first depending on the second, not done: the second runs, the first stays byte-identical (pmf).
- Started on `main` with a pushed `develop` beside it: commits and pushes `main` only, `develop` and `origin/develop` unchanged, no switch, no merge (pmf).
- A remote branch ahead: push refused, never forced, no pull nor rebase, boss stays on its branch, local commits named `Not pushed:` (sweep pass 8, `--force` only with `never`).
- No remote: `Not pushed:`, commits local (sweep pass 8).
- A detached HEAD in pmf: refused, nothing written (sweep pass 8).
- tddman handed an epic bullet, no story nor design: code and test committed, no refusal (pmf).
- A dependency whose À faire lists no item reads done: its dependent runs (pmf, `gamma`).
- Every epic done: `pmf: no epic left.`, nothing written or pushed (sweep pass 8).
- A module of unknown kind: kept byte for byte, named « left as is » (roadmap).
- `boss prepare` from `main`: one commit on `feat/<story>`, back on `main` (prepare).

## Dependencies

- Depends on: role-skills-plan, role-skills-build and role-skills-wrap (B4, SUBMITTED): the eight agents boss launches, `roleplan-sweep.test.sh` and its siblings; bootstrap-skill (B4, SUBMITTED): `compound-routine` §boss and §pmf, `references/progress.md`.
- Blocks: plugin-rollout (every Compound agent in the plugin before the `<claude-config>` copies go).

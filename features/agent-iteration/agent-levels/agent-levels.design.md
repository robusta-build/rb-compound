---
lastUpdate: '2026-11-30'
feature: agent-levels
infix: AGENTLEVELS
status: IMPLEMENTED
statusDate: '2026-11-30'
commit: '187096b'
sources: '[story](agent-levels.story.md), [brainstorm](agent-levels.brainstorm.md), [epic](../agent-iteration.epic.md)'
---

# Design: Three agent levels read from the name, boss, *man and *bot

Status note: validated by boss atw

## Goal

Rename codeman, doneman, reviewman and wkman to codebot, donebot, reviewbot and wkbot, turn the skill `checker` into the agent checkbot, and wire who launches the bots: tddman launches checkbot then reviewbot on its story, `storyman done` launches checkbot, codebot and donebot hand the call back to their caller. reviewbot gains a story mode next to its epic mode. The routine and the glossary list the agents by level. No alias, no Go change. Why: [story](agent-levels.story.md).

## Boundaries

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: the packages of the plugin. No loop.

  package `agents`  [modified]
      │ read
      ├───────────────→ package `skills`  [modified]
      │ read
      └───────────────→ package `references`  [modified]
```

### library API of package `agents` — modified

An agent's API is its name, its `tools` line, its prompt and its final message. Claude Code resolves `rbc:<name>` from the `name:` key of `agents/<name>.md`.

Types:

```ts
type Level = 'boss' | 'man' | 'bot';     // read from the name: `boss`, suffix `man`, suffix `bot`
type AgentFile = {
  name: string;                          // equals the file stem, e.g. checkbot
  tools: string[];                       // `Agent(rbc:a, rbc:b)` restricts what it launches
  // …
};
type Phase = 'before' | 'after';
type CheckResult = {
  phase: Phase;
  green: boolean;                        // compile, format, lint, tests; no judgement
  failures: string[];                    // the first failing step and its output
};
type BotCall = string;                   // last line of a final message: `Launch: rbc:checkbot after <paths>`
type ReviewGap = { what: string; evidence: string; ac?: string };   // evidence: file and line, or command output
type Judgement = { result: 'pass' | 'fail'; gaps: ReviewGap[] };    // pass has no gap, fail at least one
type Review = { conformity: Judgement; quality: Judgement };        // same keys as the epic verdict
```

Interfaces:

```ts
interface CheckBot {
  /** fresh context; phase absent: `before` on a clean `git status`, `after` otherwise.
      before on a dirty tree: stops, lists the changed files and the four options, runs none.
      never asks, never commits */
  check(phase?: Phase, scope?: string): CheckResult;
}

interface CodeBot {
  /** no Agent tool, no before check; never reports green itself: ends with the checkbot call */
  implement(designOrTask: string, request: string): { report: string; call: BotCall };
}

interface DoneBot {
  /** archives only when the prompt carries `Checkbot: green <sha>` with sha == HEAD;
      otherwise archives nothing and ends with the checkbot call */
  archive(feature?: string, checkbot?: string): { archived: string[]; refused: string[] } | BotCall;
}

interface ReviewBot {
  /** story mode, prompt line `<story path>` (`.story.md`), optional `Base: <ref>`, HEAD by default.
      fresh context; reads the story, its design and `git diff <base>` plus untracked files, nothing else;
      runs no test; writes nothing, no verdict; returns the Review in its final message */
  reviewStory(story: string, base?: string): Review;
  /** epic mode, prompt line `<epic path>` (`.epic.md`): unchanged, verdict through `rbc harness verdict write` */
  reviewEpic(epic: string): void;
}
```

Files and `tools` lines:

- renamed with `git mv`, body otherwise unchanged: `codeman.md` → `codebot.md`, `doneman.md` → `donebot.md`, `reviewman.md` → `reviewbot.md`, `wkman.md` → `wkbot.md` (renamed, not simplified).
- reviewbot: its body gains the story mode above; the mode is read from the suffix of the path line; any other prompt line except `Mode: atw` and `Base:` is an author's account, ignored. Epic mode, its inputs and Phase 7 bis stay as they are. In atw, story mode: `Status: DONE` once the Review is in the final message, a `fail` judgement included; BLOCKED when the story or its design is missing. Its description names both modes.
- new: `checkbot.md`, `tools: Read, Glob, Grep, Bash`, `model: sonnet`, `effort: medium`; body: the body of `skills/checker/SKILL.md`, `/checker` read `rbc:checkbot`, `$ARGUMENTS` read the phase on the prompt.
- boss: `Agent(rbc:storyman, rbc:bsman, rbc:designman, rbc:tddman, rbc:codebot, rbc:checkbot, rbc:epicman, rbc:docman, rbc:archiman, rbc:fixman, rbc:reviewbot)`; never `rbc:donebot`.
- tddman: `Read, Write, Edit, Glob, Grep, Bash, Skill, Agent(rbc:checkbot, rbc:reviewbot)`.
- codebot: `Read, Write, Edit, Glob, Grep, Bash, Skill`, no Agent.
- storyman: bare `Agent`, unchanged; it already covers checkbot and donebot.
- donebot, reviewbot, wkbot, the eight *man and archiman: `tools` unchanged.

Client code, in `agents/tddman.md` §Implementation Process, once its tests are green:

```ts
const check = launch('rbc:checkbot', `after ${touchedPaths}`);   // fresh context, replaces the skill load
if (!check.green) return fixAndRelaunch(check.failures);         // reviewbot not launched on red
const review = launch('rbc:reviewbot', storyPath);               // fresh context, no author's account
report({ check, review });   // review handed on as is; discussing objections belongs to tdd-review-loop
```

Client code, in `agents/storyman.md` §done:

```ts
const check = launch('rbc:checkbot', `after ${touchedPaths}`);   // fresh context, replaces the skill load
if (!check.green) return failedChecks(check.failures);            // story stays SUBMITTED, donebot not launched
writeDone(story);
launch('rbc:donebot', `${feature}\nCheckbot: green ${headSha}`);
```

Client code, in `agents/boss.md` Phase 6:

```ts
const out = launch('rbc:codebot', `${target} LFG fast`);
const check = launch('rbc:checkbot', out.call.replace('Launch: rbc:checkbot ', ''));
if (!check.green) retry(codebot, check.failures);   // same two retries as red tests, then wip or fix loop
commit();                                           // "checkbot green" in the Phase 7 validation line
```

### library API of package `skills` — modified

- `skills/checker/`: removed. No `rbc:checker` left anywhere.
- `skills/compound-routine/SKILL.md`: the `description` names the new agents; §Agents lists boss, the *man and the *bot with the *bot criterion, the launchers (tddman: checkbot then reviewbot), and the agents the developer calls: boss and the *man, checkbot and reviewbot when he wants; §Routine steps 4 and 8 and the fix cycle cite codebot, donebot and checkbot; the `wk` word goes through `rbc:wkbot`.
- `skills/compound-routine/references/ubiquitous-language.md` §Actors: boss, *man and *bot defined with their criterion; the rule "an agent whose `tools` lack Agent returns the bot call to its caller"; the workflow agent list renamed, checkbot added, reviewbot's two modes.
- `skills/boundaries`, `skills/code-comments`, `skills/compound-routine/references/progress.md`: codeman read codebot.

### library API of package `references` — modified

- `references/boss/delivery.md`: `rbc:reviewman` read `rbc:reviewbot`; Phase 7 bis otherwise unchanged, its removal belongs to tdd-review-loop.

## Technical Constraints

- Claude Code has no agent alias: a renamed file makes the old `rbc:<name>` an unknown agent type, in this repository and in every installed copy after reinstall.
- A sub-agent launches agents only when `Agent` is in its `tools`; `Agent(rbc:x, …)` restricts the types, a bare `Agent` allows all, a missing `tools` line inherits every tool, Agent included. An explicit line drops web and MCP tools, as for the other agents.
- tddman is not committing: the story's diff is the working tree against HEAD, untracked files included (`git diff` alone omits them). By hand after a commit, the developer passes `Base:`.
- reviewbot runs on `model: opus`, `effort: high`: one launch per tddman story.
- The installed plugin is a copy: the running ATW boss keeps the old names until Nicolas reinstalls (story Dep 3). The renamed files and the tddman launches are not exercised in this run.
- No Go file changes: no Go test reads the old names (searched in `go/`: only `go/internal/bulker/testdata` fixtures, excluded); `harness` tests read `agents/boss.md` section titles, which stay; reviewbot's epic mode keeps `harness verdict write`. `go run ./cmd/build check` is not triggered at submit.

## Requirements

Files:

- R-AGENTLEVELS-01: `agents/codeman.md`, `doneman.md`, `reviewman.md`, `wkman.md` are moved with `git mv` to `codebot.md`, `donebot.md`, `reviewbot.md`, `wkbot.md`; the `name:` key, the description and its examples, and the agent's self-references follow.
- R-AGENTLEVELS-02: `agents/` holds 15 files: boss, nine *man (bsman, bulkman, designman, docman, epicman, fixman, storyman, tddman, archiman), five *bot (codebot, donebot, reviewbot, checkbot, wkbot).
- R-AGENTLEVELS-03: No alias: no file, `name:` key, routine word or redirect maps an old name to a new one.

checkbot:

- R-AGENTLEVELS-21: `agents/checkbot.md` carries the body of `skills/checker/SKILL.md`, its frontmatter as in §Boundaries; `/checker` reads `rbc:checkbot`, the phase is read from the prompt.
- R-AGENTLEVELS-22: checkbot never asks a question nor commits: a dirty tree in `before` stops, lists the changed files and the four options for its caller, and runs none; its final message gives the phase, green or red per step, and the first failure.
- R-AGENTLEVELS-23: `skills/checker/` is deleted.

Launchers:

- R-AGENTLEVELS-41: tddman launches `rbc:checkbot before` at its first step and `rbc:checkbot after` at its verification step, as agents; its closing checklist reads checkbot's result; no Skill call to `rbc:checker` remains.
- R-AGENTLEVELS-42: codebot runs no before check: it reads `git status` and reports a dirty tree; its final message never states green and ends with `Launch: rbc:checkbot after <paths>`.
- R-AGENTLEVELS-43: boss launches the checkbot call codebot returns; red is handled like red tests (two retries, then `wip` or the fix loop); "checker green" reads "checkbot green" in Phase 6, Phase 7 and pmf; its opening paragraph names `rbc:wkbot` and `rbc:donebot` as user commands and never launches donebot.
- R-AGENTLEVELS-44: `storyman done` launches `rbc:checkbot after` on the code the feature touched instead of loading the skill; on green it writes DONE and launches `rbc:donebot <feature>` with the line `Checkbot: green <HEAD sha>`.
- R-AGENTLEVELS-45: donebot replaces "the checker passes" with that line, its sha equal to HEAD; absent or stale, it archives nothing and ends with `Launch: rbc:checkbot after <paths>`.
- R-AGENTLEVELS-46: fixman, archiman, designman and epicman cite codebot, donebot and checkbot where they cited codeman, doneman and the checker.
- R-AGENTLEVELS-47: on a story task, once `rbc:checkbot after` is green, tddman launches `rbc:reviewbot` with the story path only (plus `Mode: atw` in atw), and its final report carries reviewbot's Review as returned; a red checkbot sends tddman back to the fix, without reviewbot. On a fix task, tddman launches checkbot only (OQ-AGENTLEVELS-4).
- R-AGENTLEVELS-48: reviewbot in story mode reads only the story, its design and the story's diff, runs no test, writes no `.harness-verdict.json` and calls no `harness verdict write`; its final message holds the two judgements, conformity to the story's AC and quality, each gap with its evidence. Launched by hand with the same prompt, it returns the same Review.

Routine and glossary:

- R-AGENTLEVELS-61: `skills/compound-routine/SKILL.md` lists the three levels, the *bot criterion, the launchers and the agents the developer calls himself, per §Boundaries.
- R-AGENTLEVELS-62: `ubiquitous-language.md` §Actors defines boss, *man and *bot, the criterion of a *bot, the returned-call rule and reviewbot's two modes.
- R-AGENTLEVELS-63: `skills/boundaries`, `skills/code-comments`, `progress.md` and `references/boss/delivery.md` cite the new names.

Sweep:

- R-AGENTLEVELS-81: After submit (README.md by docman, `rb-compound.archi.md` by archiman), `git grep -nE 'codeman|doneman|reviewman|wkman|checker' -- ':!features' ':!go/internal/bulker/testdata'` prints nothing.
- R-AGENTLEVELS-82: `features/` and `go/internal/bulker/testdata/` are unchanged; `go test ./...` from `go/` stays green without a Go edit.

## Acceptance Criteria

- AC-AGENTLEVELS-1 : Given le dossier `agents/`, When on le liste, Then chaque nom porte son niveau : `boss`, les huit *man ci-dessus plus `archiman` (neuf *man jusqu'à `drop-archiman`), `codebot`, `donebot`, `reviewbot`, `checkbot`, `wkbot` ; aucun fichier `codeman`, `doneman`, `reviewman` ni `wkman`.
- AC-AGENTLEVELS-2 : Given un *bot, When le boss ou un *man en a besoin, Then il le lance comme agent, dans un contexte neuf ; l'agent qui a écrit le code n'est jamais celui qui le vérifie.
- AC-AGENTLEVELS-3 : Given un développeur qui lit le glossaire ou la routine, When il cherche quel agent appeler, Then il y trouve les trois niveaux, leur critère, et la liste des agents qu'il appelle lui-même : le boss et les *man, plus checkbot et reviewbot quand il veut.
- AC-AGENTLEVELS-4 : Given le plugin vivant hors `features/`, When on cherche `codeman`, `doneman`, `reviewman` ou `wkman`, Then il ne reste aucune occurrence, la ligne `wk` de la routine comprise : agents, liste des agents que le boss peut lancer, skills, références, README, fichiers `*.archi.md`, glossaire ; les fixtures Go de `bulker` sont exclues, comme `features/`.
- AC-AGENTLEVELS-5 : Given une story que tddman implémente, When il la vérifie, Then il lance checkbot, qui rend build, lint, formatage et tests sans jugement, et reviewbot, qui rend la revue qualitative, chacun dans un contexte neuf ; le développeur lance l'un ou l'autre à la main avec le même résultat, checkbot avant le code (état propre) ou après (build, lint, formatage, tests).
- AC-AGENTLEVELS-6 : Given les cas limites, When ils sont rejoués, Then `rbc:codeman` tapé par habitude est un agent inconnu, sans alias ; les documents de `features/` et les fixtures Go de `bulker` sont inchangés ; un *bot demandé par un agent dont les `tools` ne comprennent pas Agent est rendu à l'appelant comme appel à lancer, jamais exécuté dans le contexte de l'agent qui a écrit.
- AC-AGENTLEVELS-7 : Given codebot ou donebot sans l'outil Agent qui veulent une vérification, When ils terminent, Then ils rendent l'appel `rbc:checkbot` à leur appelant : le boss pour codebot, `storyman done` pour donebot, qui lance checkbot comme agent au lieu de charger le skill `checker` ; le boss ne lance jamais donebot.

Edge cases to test:

- `rbc:codeman`, `rbc:doneman`, `rbc:reviewman`, `rbc:wkman` or the skill `rbc:checker` typed by habit: unknown, nothing redirects.
- codebot finishes: its last line is the checkbot call, never a green claim; boss launches it; a red result relaunches codebot with the failures.
- donebot launched by hand without a `Checkbot:` line, or with a sha other than HEAD: nothing archived, the call returned.
- checkbot `before` on a dirty tree: stops on the list of changed files and the options, stashes, commits and discards nothing.
- checkbot launched by hand, phase absent: `before` on a clean tree, `after` otherwise.
- tddman's tests green, checkbot red: reviewbot not launched, tddman back to the fix.
- reviewbot launched on a story, by tddman or by hand: no `.harness-verdict.json` written, the Review in its final message; a line of tddman's account added to its prompt is ignored.
- reviewbot launched on an epic path: the epic review and its verdict, as before this story.
- A boss run that submits a story: no donebot, no `storyman done`, none proposed.

## Dependencies

- Depends on: remove-boundaries-gate (SUBMITTED, 96d29e2), which leaves `references/boss/delivery.md` as this story finds it.
- Blocks: drop-archiman (B8), then tdd-review-loop (B9), which adds the discussion of reviewbot's objections and the review RLOQs, and removes the verdict commands and the delivery review.

## Open Questions & Gaps

- OQ-AGENTLEVELS-4: On a fix task, does tddman launch reviewbot too, or checkbot only, reviewbot staying on story tasks?
- Proposition: checkbot only; reviewbot runs when tddman implements a story's design.
- Rationale: AC-AGENTLEVELS-5 names a story, and a fix entry has no AC of its own to check conformity against; tdd-review-loop can widen it.
- Rloq: false
- Resolution: lgtm (designman)

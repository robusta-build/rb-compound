# boss

boss runs the pipeline in your place on a story or an epic: story, brainstorm, design, code, docs and submit. Back to the [README](../README.md); each agent it launches is detailed in [agents.md](agents.md).

![boss: one pipeline, three ways to run it](../assets/boss.png)

## Launch

Type `boss <target>` or `boss atw <target>` in a Claude Code session, with or without the `rbc:` prefix: the session launches the agent `rbc:boss` in the background and reports its result. boss can also be the main agent of its own session:

```
claude --agent rbc:boss "boss <target>"
```

No `settings.json` of the plugin carries an `agent` key: boss is never the default agent of a session.

boss launches only storyman, bsman, designman, tddman, codebot, checkbot, epicman, docman and fixman. It never launches donebot nor `storyman done`: done is yours, after your QA and the merge.

## Commands

```
boss [atw | all the way] <target> [on <branch>] [deliver] [until <step>]
boss [atw | all the way] resolve <target> [on <branch>]
boss prepare [<target>] [with <path>, <path>]

<target> ::= <feature>[, <feature>…] | <story path> | <epic> | new story <name>
<step>   ::= story | brainstorm | design | code | submit
```

- `boss landing-page`: runs the story to submit.
- `boss landing-page until design`: stops once the design is written, in DRAFT.
- `boss seo, landing-page, deploy until brainstorm`: three brainstorms.
- `boss benchmark`: an epic; takes its stories in the order of its To do, each once its `dependsOn` are submitted, until none can start.
- `boss new story site-modifications`: creates the story first.
- `boss atw landing-page on feat/landing-page`: on that branch, created if missing.
- `boss atw benchmark deliver`: delivers the epic once every story is submitted, see [Delivery](#delivery).

`until` defaults to `submit`, and a run never goes past SUBMITTED. The files are the only state: the same request run twice resumes where the first run stopped.

## Modes

### rloq, the default

boss answers `lgtm (boss)` on each entry that the Proposition settles, and leaves you the RLOQs. A pending RLOQ never blocks the documents: the next agents assume its Proposition. Its story goes on to its design DRAFT and stops before the code, until you fill its Answer. Then run the same request again.

The other stops of a story: the `until` of the request, tests still red after two retries (a `wip` commit), an agent BLOCKED, a design that still misses an AC or its Boundaries after one `designman update`. The stories that do not depend on a stopped one go on.

### atw, all the way

`boss atw <target>` or `boss all the way <target>`, the mode word right after `boss`. No RLOQ stops a story: boss decides each one, the Proposition or another option, never one that contradicts an AC. It signs the Answer `lgtm (boss atw)`, or `lgtm (boss atw) : <option>`, and logs the decision in the [Decision register](#decision-register). Red tests enter a fix loop instead of stopping the story. boss asks no question, and stops only on one of seven motives:

1. Irreversible or destructive operation: deleting data, a migration with no way back.
2. Security-sensitive action: a secret, a permission, authentication.
3. Side effect outside the worktree: publishing a package or a release.
4. Plan so broken that any next step is a guess: a story that contradicts its epic.
5. Unplanned epic boundary that breaks: a fix that requires changing another epic's code.
6. Unmet dependency on another epic: the expected epic is not delivered yet.
7. Escalation budget exhausted: the retries are used up and the story is still red.

Motive 7, and a motive 4 that concerns one story, stop that story; the others go on. The other motives stop the run. The report names the stop: `Stopped: motive <n> — <story> — <what happened>`.

### pmf

`pmf on` makes boss push, see [pmf](#pmf).

## Pipeline

1. Pre-flight: a clean tree and the expected branch.
2. Target: the story, or the stories of the epic picked on `dependsOn`; where each story stands, read from its files.
3. Story: storyman creates it, or completes a story without AC.
4. Brainstorm: bsman, then `storyman update <story> with brainstorm`.
5. Design: designman writes it in DRAFT, then `designman resolve`. boss approves it when every AC is cited verbatim, the Boundaries are written and, in rloq, no RLOQ is pending. It writes `status: APPROVED`, `statusDate` and `Status note: validated by boss`.
6. Implement: tddman, or codebot for a spike or a story without design. A story is committed only with a green checkbot and a review.
7. Submit: `storyman submit`, then boss runs the closing commit it proposes.
8. Report.

Steps 3 to 5 run in parallel across the stories; the code is linear, one story after the other. After each agent that writes a document, boss sorts its new open questions with the skill `relevant-oq`.

Before picking the stories, every run resolves the answers already written: from the bulk when the epic has one, else from the documents.

## Branch and commits

- The expected branch is the one of `on <branch>`, else `epic/<epic>` for a story of an epic, `feat/<story>` otherwise. From `main`, `master` or `develop`, boss switches to it when it exists, and creates it only when the request names it. On any other branch, it refuses.
- A dirty tree is refused, its paths listed: commit or discard them, or run `boss prepare`.
- A request `boss <target>` authorizes the commits of that run: one per step, the documents of several stories together, the code and the submit per story. Explicit paths only. Format `type(scope): description`, no AI attribution.
- boss never pushes, except in pmf and in a delivery.

## Report

boss's last message. The header names the target, the branch and, in atw, the mode. Then one line per story: the step reached and its last commit, or its stop.

```
boss atw benchmark — epic/benchmark
Stopped: motive 7 — delete-speed — tests red after two retries
    - insert-speed: SUBMITTED, commit 4f2a9c1
    - delete-speed: wip 7c1d0e2, tests red after two retries
    - search-speed: skipped: depends on delete-speed

Decided by boss atw, most impactful first
    - OQ-BENCH-3 — insert-speed.design.md — skip list, Proposition set aside (balanced tree)
```

Then these blocks, each omitted when empty:

- Against the story: an agent's answer that contradicts an AC. You settle it.
- Hand-offs: an action left to you on a file outside the agents' reach, such as a global `CLAUDE.md`.
- Decided by boss atw: each RLOQ decided in the run, most impactful first.
- RLOQs (rloq): the pending RLOQs, most impactful first, each with its Proposition.
- Not reached (atw): the RLOQs a stop left empty.

To continue, answer on the `Answer:` line, or by key in the request, and run the same request again. To contest an atw decision, `storyman update <feature> : <event>` reopens the story, and the next `boss <feature>` resumes from there.

## Decision register

In atw and pmf, each decision is one line of `decisions-and-questions.md`, in the epic folder:

```
- D<n> — <origin> — <file> — decided: <text>. Why: <text>. Cost-if-wrong: <cost>. Confidence: <confidence>.
```

- Origin: `atw <key>`, `atw`, `user <key>` or `user`.
- Cost-if-wrong, what must be redone to undo the decision: `reversible-in-story`, `reversible-in-epic` or `touches-outside`. boss takes no decision that touches outside: it stops on a motive.
- Confidence: `high`, `medium` or `low`.

A line is never edited nor deleted. To override a decision, add a `user` line.

## resolve

`boss resolve <target>` carries the answers into their documents and commits them, nothing else: `docs(<epic>): resolve answers`. The answers come from the bulk when there is one, else from the documents. The chain: `storyman resolve`, `designman resolve` per design that carries an answer, `epicman resolve`, then the bulk resynced.

`boss atw resolve <target>` first answers the empty entries: an RLOQ gets `lgtm (boss atw)`, any other entry `lgtm (boss)`. Without `atw`, the RLOQs stay empty and the report lists them.

## prepare

`boss prepare [<target>] [with <path>, <path>]` makes the repository ready for a run, on the current branch, whatever it is. It commits the modified documents, one commit per epic (`docs(<epic>): prepare`) or per story outside an epic, then the code paths you confirm with `with`. It never switches, stashes, resets or pushes. With a target, it then runs the resolve.

Modified code or configuration not named by `with` stops the run after the document commits, and the report gives the relaunch line. The report then lists each epic: `ready`, `blocked by <items>`, or `pending RLOQ <keys>`.

```
boss prepare benchmark — epic/benchmark
Commits:
    - 4f2a9c1 docs(benchmark): prepare
Stopped: code or config modified, nothing committed for:
    - src/bench.ts
Relaunch to commit them: boss prepare benchmark with src/bench.ts
```

## Delivery

`deliver`, in an atw run on an epic, once every story is submitted and committed: boss tidies the commits, pushes the branch, opens the pull request, waits on the merge gate and requests the auto-merge. boss never merges: the forge does, once the gate passes. A CI failure enters the fix loop, each correction a fixup commit. An open fix leaves the pull request waiting for your merge.

Without `deliver`, nothing is delivered.

### Forge settings

boss only checks these settings; the owner sets them by hand on the forge of the repository. `rbc harness check forge [github|gitlab]` exits 0 when all are in place, else prints one line per missing or unreadable setting.

GitHub:

- auto-merge enabled on the repository (`auto-merge`);
- classic branch protection on `develop`, not rulesets alone: a pull request required (`protected-branch`), a non-empty list of required status checks (`required-checks`), rules applied to administrators (`admins`).

GitLab 17.7 or later:

- `develop` protected, with push access set to No one, administrators included (`protected-branch`, `admins`);
- "Pipelines must succeed" set in the merge request settings (`pipelines-must-succeed`).

## pmf

Type `pmf on` in a Claude Code session, then `boss`:

```
pmf on
boss
```

pmf lasts until `pmf off` or the end of the session. When boss is the main agent of its own session, `pmf on` goes in its launch message: `claude --agent rbc:boss "pmf on"`.

- `boss` alone takes the next unblocked epic: not done, on no `dependsOn` cycle, every `dependsOn` item satisfied (an epic done, a story SUBMITTED, DONE or archived). Among several, the epic whose file was committed last. `boss <epic>` runs that epic; a story target is refused.
- boss commits the modified documents of the epic first, as `boss prepare` does.
- It launches only epicman and tddman. Each To do line of the epic, with its sub-bullets and the epic's Boundaries, is the spec of one tddman run. It writes no story, brainstorm or design.
- It answers every pending RLOQ of the epic as atw does, signed `lgtm (boss atw)`.
- It commits on the current branch and pushes it, never forced. It switches, creates and merges no branch, and never pulls or rebases. A refused push, no remote or a `wip` commit leaves the commits local, listed on a `Not pushed:` line of the report.
- The local tag `pmf/<epic>/avant`, on HEAD at the start, is the rollback of the epic: `git reset --hard pmf/<epic>/avant`. Pushed commits need a forced push, which boss never does.

```
boss pmf billing — main
    - invoice totals in packages/billing: commit 4f2a9c1
    - invoice export: wip 7c1d0e2, tests red after two retries
Not pushed: wip — local: 4f2a9c1, 9b3e1f0, 7c1d0e2
Rollback: git reset --hard pmf/billing/avant — local branch only
```

## Run state

An atw or pmf run keeps its state in `.harness-state.json` at the root of the worktree, through `rbc harness`; the file wins over the conversation. An rloq run writes no state file.

- Budgets, set by hand under `budgets` in that file: 5 correction rounds per bug, 3 hook relaunches, 15 minutes without progress. An exhausted budget stops the run on motive 7.
- Each sub-agent ends on one of four statuses: DONE, DONE_WITH_CONCERNS, NEEDS_CONTEXT, BLOCKED. boss relaunches an agent at most twice per phase and per story; a third need stops the story on motive 7.

The format of the state file is in `go/internal/harness/README.md`.

### Run report

A sub-agent writes `.harness-reports/<agent_id>.json` at the root of the worktree before it hands back: its agent, story, status, files, commands, tests and rulings. The harness adds `measured`: the start at `SubagentStart`, the end at the accepted hand-back or at `SubagentStop`, and the seconds between them. Times are measured, never declared: a run whose start was not seen has no seconds. Refusals are counted per run against `budgets.hookRelaunches`; once spent, the harness writes a stub marked `missing` and lets the sub-agent end. The folder is excluded from git.

## Hooks

`hooks/hooks.json` runs `go/bin/rbc hook` on these events:

- `SessionStart` at startup, `/clear` and compaction: prints the body of `compound-routine` into the context. Claude knows the routine and its words from the first request. A session started with `claude --agent rbc:<agent>` gets it, a subagent does not, and a resumed or forked session keeps the injection of its origin. At `startup` only, in an interactive session without a valid license number, the hook also shows the free-version reminder through `systemMessage`.
- `SubagentStart`: a sub-agent other than boss gets the path of its run report in its context, and the harness records the start of the run.
- `Stop` (main session) and `SubagentStop` (boss and the sub-agents): in an enforced atw run, send the session back to work until a stop of the seven motives is written, or until no story is left running (submitted, stopped or skipped). A sub-agent that ends without a status block is sent back once. A sub-agent that ends without a valid run report is refused, and the harness writes its measured part.
- `PreToolUse` on `AskUserQuestion`: refused in an enforced atw run until a valid stop is written. On `SubagentHandback`: a report without a status block, or a run report missing or malformed, is refused.
- `PreToolUse` on `Bash` and `PowerShell`: in an enforced run without the `pmf` preset, refuses a push to develop, main or master, and any push whose target cannot be read as a literal branch name. The reason names the branch. Sub-agents are bound too.
- `PermissionDenied`: appends each refusal of the auto mode classifier to the refusal journal `.harness-denied.jsonl`; the decision is unchanged.

Without a state file, or with a state that is not enforced, these events let everything through silently; a state file that cannot be read applies the push guard. The hook writes the state file, the run reports and the refusal journal, and no other file; it exports no variable and makes no network call.

The hook needs neither Node nor a shell: it is the Go executable itself, run in exec form. With hooks disabled, the session starts without the routine, and `compound-routine` loads by its description on a call to RB Compound. The permission rules to copy into your settings are in `hooks/README.md`.

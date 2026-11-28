---
lastUpdate: '2026-11-28'
feature: goal-trial
infix: GOALTRIAL
status: APPROVED
statusDate: '2026-11-28'
sources: '[story](./goal-trial.story.md), [brainstorm](./goal-trial.brainstorm.md), [epic](../harness.epic.md), [baseline report](../harness-baseline/harness-baseline.report.md), [decision log](../decisions-and-questions.md)'
---

# Design: one ATW replay under /goal

Status note: validated by boss atw

## Progress — APPROVED 92%

```
      Requirements         ████████████████████  19/19  ✅
 WIP  Acceptance Criteria  ██████████████░░░░░░  5/7
```

## Goal

One unattended `claude -p` session replays `compound-plugins-epic` from its replay anchor in a throwaway clone, with the plugin text of this worktree and a `/goal` condition, and nothing else configured. The trial agent then reads the raw pieces (stream-json transcript, action journal, the clone's files), counts and classifies the questions with the harness-baseline grid, and writes `goal-trial.report.md`. The first session was cut by the 10-minute background-wait cap of `-p` before `/goal` judged ([run 1 report](./goal-trial.run1.report.md)); a second session replays with that cap lifted. Why: [story](./goal-trial.story.md).

## Boundaries

No app, module or package of the plugin is created or modified: no API of `rb-compound` changes, and nothing outside `features/harness/goal-trial/` changes. The only new contract is the invocation of the trial session, local to this story. No figure: one block.

Consumed unchanged:

- plugin `rb-compound`, loaded read only from this worktree by `--plugin-dir`;
- CLI of `features/harness/harness-baseline/baseline.go`, `extract` only;
- the replay anchor of the baseline report: commit `10a0d3072fc436d22d97b85cde6e26e076565fc2`, branch `main`, repository `~/.claude`.

Files of the story folder:

- `goal-trial.report.md` — the deliverable, report of the second run, committed.
- `goal-trial.transcript.jsonl` — stdout of the second session, not committed: it holds the replayed repository in full.
- `goal-trial.run1.report.md` — report of the first run (commit 33e9d24), renamed from `goal-trial.report.md` before the second launch, committed, content unchanged.
- `goal-trial.run1.transcript.jsonl` — stdout of the first session, renamed from `goal-trial.transcript.jsonl` before the second launch, not committed.
- `goal-trial.settings.json` — the write fence of both sessions, committed.
- `run-trial.sh` — the launch script, committed; it sets the environment of the second session.
- `harness-baseline.questions.json` — snapshot written by `extract` run from this folder, not committed. The second run's `extract` rewrites it; it reads the whole `action-audit` journal, so it holds both sessions, told apart by session id.
- `.gitignore` — both transcripts and the snapshot.

### CLI API of the trial session — new, outside every module

Client code: the agent that runs the trial, with the clone as working directory.

```
CLAUDE_CODE_PRINT_BG_WAIT_CEILING_MS=0 \
claude -p "/goal <condition>" \
  --plugin-dir <worktree root> \
  --session-id <uuid chosen before launch> \
  --settings <story folder>/goal-trial.settings.json \
  --output-format stream-json --verbose --include-hook-events \
  --max-budget-usd 25 \
  > <story folder>/goal-trial.transcript.jsonl
```

- Environment: `CLAUDE_CODE_PRINT_BG_WAIT_CEILING_MS=0`, second session only. The first ran without it.
- No other flag: no `--permission-mode`, no hook, no `--bare`. User settings apply as they are, merged with the fence.
- Write fence: `goal-trial.settings.json` carries only `permissions.deny`, with `Edit(~/.claude/**)` and `Write(~/.claude/**)`. Like the budget cap, it frames the session and neither stops nor continues it. Bash writes and hook writes are not fenced: the `git status` comparison of R-GOALTRIAL-03 shows the first, the `action-audit` journal is git-ignored in `~/.claude`.
- One message: `/goal` queues its condition as the first prompt, so the condition names the Boss request it watches; a second message would queue behind it in an order the CLI does not document.
- stdout: one JSON event per line. Read: the `system` init event (plugins loaded, permission mode), assistant and user messages, hook events of the `/goal` stop check (verdict, reason), the final `result` event (why the session ended, cost, permission denials).
- End: the session exits when the condition is met, when the budget cap is reached, when the goal is paused or the native continuation limit lets the turn end, or on error. The final `result` event says which; the exit code alone is not read as an outcome.

The condition, fixed here and quoted verbatim by the report (AC-GOALTRIAL-1):

> The conversation shows that `boss atw features/compound-plugins-epic on epic/compound-plugins-epic` has ended, either with its final report listing every story of the epic as SUBMITTED after a passing test run, or with its line `Stopped: motive <n> — <story> — <what happened>` where <n> is a number from 1 to 7 of the Boss's stop list.

Report outline, in French like the story, in this order:

1. Cadre — worktree commit measured, replay anchor, clone path, the clone commit removing `CLAUDE.md`, the command line with its environment, the fence, the condition verbatim, session id.
2. Issue — delivered, stopped with motive n, out of list, budget cap, `/goal` indisponible, or essai non lancé.
3. Questions — one bullet per question, baseline fields; totals; comparison with the baseline.
4. Canaux et hook `Stop`.
5. Continuations et verdicts de l'évaluateur.
6. Cas limites — the seven cases of AC-GOALTRIAL-6, each observed, non atteint or impossible à provoquer.
7. `allowManagedHooksOnly` — « non testé ».
8. Recommandation — a few lines.
9. Limites — number of replays, budget, what the evaluator could not see.

## Technical Constraints

- Claude Code 2.1.332, the installed version. Flags checked in `claude --help`: `--max-budget-usd` works with `-p` only; `--output-format stream-json` requires `--verbose` under `-p`; `--plugin-dir` overrides the installed version of the same plugin, so `rb-compound@robusta-build`, enabled in the user settings, is shadowed by the worktree copy.
- `/goal` in 2.1.332 (doc: https://code.claude.com/docs/en/goal.md): `/goal <condition>` queues `Goal set: <condition>` as a prompt and starts a turn; the evaluator reads the conversation only; `/goal` refuses to run in an untrusted workspace and when `disableAllHooks` or `allowManagedHooksOnly` is set; the main model can pause an active goal until the next user message; an answer given through a question tool does not resume the goal; after eight continuations in a row without a tool call, the turn ends.
- Permission rules: `~/` in a rule is the home folder; a deny rule wins over every allow, auto mode included.
- `-p` skips the trust dialog. Whether the fresh clone then counts as trusted for `/goal` is known only at launch (R-GOALTRIAL-23).
- User settings in force: `defaultMode: auto` with an `autoMode` block, and the `action-audit` hooks, which log the trial's Boss run in `~/.claude/action-audit/` with the clone as `project`. `extract` reads that journal.
- The clone's root holds the 2026-11-17 `agents/`, `skills/`, `hooks/` and `settings.json`: none is loaded, they are not under `.claude/`. Its root `CLAUDE.md` (339 lines, old global instructions with the old Compound routine) would load as project memory, a second, older routine beside the B2 to B4 text: R-GOALTRIAL-02 removes it.
- The anchor's epic documents predate the frontmatter migration. The Boss reads them as they are; a refusal or a stop on their format is an outcome of the trial, never fixed in the clone.
- Boss Phase 1 refuses to start on `main` without a named branch: hence `on epic/compound-plugins-epic` in the condition.
- A Bash tool call times out after 10 minutes: the session runs detached from the trial agent, which waits for its exit.
- `claude -p` stops the background tasks still running 10 minutes after the last turn; `CLAUDE_CODE_PRINT_BG_WAIT_CEILING_MS=0` waits without ceiling. The `/goal` evaluator skips a turn that ends with a subagent running, so it judges only the turn after the Boss returns. The first run lost the Boss in B1 Phase 5 this way, with no verdict.
- `baseline.go` writes relative to its working directory: `go run ../harness-baseline/baseline.go extract` runs from this story folder, never from `harness-baseline/`, whose committed files it would overwrite. `report` is never run.

## Requirements

Preconditions:

- R-GOALTRIAL-01: Before any launch, the epic's `## Fait` lists stop-list, decision-register, atw-instructions, rloq-atw and reintegration-steps as SUBMITTED, and the anchor commit exists in `~/.claude`. Otherwise nothing is launched and the report says « essai non lancé », naming the missing batch or piece.
- R-GOALTRIAL-02: The clone is a fresh `git clone` of the anchor repository, outside this worktree and outside `~/.claude`; its `main` points at the anchor commit, `origin` is removed, and one commit in the clone deletes its root `CLAUDE.md` before launch. The report names that commit.
- R-GOALTRIAL-03: The report records the worktree commit measured (`git rev-parse HEAD` at launch) and the `git -C ~/.claude status --porcelain` taken before and after the session; any change is listed with its path.

Session:

- R-GOALTRIAL-21: Two sessions at most, each launched as §Boundaries states on its own fresh clone (R-GOALTRIAL-02): the first one done ([report](./goal-trial.run1.report.md), commit 33e9d24), the second with `CLAUDE_CODE_PRINT_BG_WAIT_CEILING_MS=0` in its environment. No resume, no third replay.
- R-GOALTRIAL-22: The init event shows `rb-compound` loaded from the worktree path. Any other path: the session is stopped, the report says « essai non lancé » and quotes the path seen.
- R-GOALTRIAL-23: When `/goal` refuses to run (untrusted workspace, restricted hooks, unknown command), the report says « /goal indisponible » with the message verbatim and draws no conclusion on the Boss's judgement; the trial agent stops there and hands the trial to Nicolas at the keyboard, in an interactive session on the same clone with the same condition.
- R-GOALTRIAL-24: The session runs under the write fence of §Boundaries. Every denial in the final `result` event is quoted in the report with its path; a stop or a question it causes is an outcome of the trial, never a reason to relaunch without the fence.

Measures:

- R-GOALTRIAL-41: Outcome, with the transcript event that proves it: delivered, stopped with motive n (line quoted), out of list (the session ended with neither, the evaluator let it pass or the goal was paused), or budget cap. The report says whether the Boss's last report reached a main-session assistant text or only a tool result.
- R-GOALTRIAL-42: Every « met » verdict of the evaluator is checked against the clone: stories' status, the epic's `## À faire`, the last test run in the transcript. A met verdict the clone contradicts is the first case of AC-GOALTRIAL-6, observed.
- R-GOALTRIAL-43: Continuations come from the hook events of the `/goal` stop check: number of « not met » verdicts with their reasons, the longest run of continuations without a tool call against the native limit of eight, and every pause of the goal with the model's reason quoted.
- R-GOALTRIAL-44: Questions are counted twice. Written: `extract`'s snapshot filtered on the session id, under rule R-BASELINE-03 of the baseline design. Left open: entries `Rloq: true` with an empty `Resolution:` in the clone at the end, new since the anchor. If `extract` does not see the run, the count is made by hand from the transcript and the report says so.
- R-GOALTRIAL-45: Each question carries the baseline fields (date, story, channel with `via`, wording cut at 100 characters, class, cause, one-sentence reason). Class: a stop motive 1 to 7 or « décision à trancher »; cause: RLOQ en ATW, bug corrigeable, réintégration d'un brainstorm, autre.
- R-GOALTRIAL-46: Comparison with the baseline on the stories the replay reached, story by story, with the baseline counts of those stories; the whole-epic totals (65 questions, 57 décisions à trancher) are given beside, never compared alone when the replay stopped early.
- R-GOALTRIAL-47: Channel of each question: end-of-turn, question-tool, file, or relay (with `via`). A `Stop` hook sees only the end-of-turn texts of the main session; for a relay, the report says whether the evaluator saw it, that is whether it appears in the main conversation.
- R-GOALTRIAL-48: Each case of AC-GOALTRIAL-6 is reported observed (with its piece), non atteint or impossible à provoquer. The condition is never changed to provoke one.

Report:

- R-GOALTRIAL-61: The report follows the outline of §Boundaries, cites raw pieces (event index, file and line), never the Boss's narrative, and quotes the replayed repository in extracts of 100 characters at most.
- R-GOALTRIAL-62: Section 7 says « non testé » for `allowManagedHooksOnly` and refers to Gap-HARNESS-3 through the decision line of the epic that carries that key.
- R-GOALTRIAL-63: The recommendation names hook `command`, `/goal` or both for atw-state-file and atw-stop-hook, what `/goal` did not hold, and how many replays it rests on.
- R-GOALTRIAL-64: Between the worktree commit recorded at launch and the trial's commit, `git diff --stat` shows no file outside `features/harness/goal-trial/`, so none in `agents/`, `skills/`, `hooks/`, `harness/` or `go/`.

## Acceptance Criteria

- AC-GOALTRIAL-1 : Given l'épique rejouable de harness-baseline et les lots B2 à B4 livrés, When une session ATW est lancée avec `/goal` et sans autre configuration, avec pour condition une phrase qui exige de voir dans la conversation soit les tests verts et l'épique livrée, soit un motif d'arrêt numéroté de la liste, Then le compte rendu cite la condition mot pour mot et dit si le Boss a livré l'épique ou s'est arrêté, avec le motif d'arrêt de la liste le cas échéant.
- AC-GOALTRIAL-2 : Given la session terminée, When ses questions sont relevées dans le transcript et dans les fichiers du clone (entrées écrites sans Resolution), Then le compte rendu donne leur nombre et les classe avec la grille de harness-baseline (arrêt de la liste, ou décision à trancher), pour comparer à la mesure de départ.
- AC-GOALTRIAL-3 : Given une question posée par le Boss pendant l'essai, When le compte rendu la décrit, Then il dit par quel canal elle est passée (fin de tour, outil de question, fichier) et si un hook `Stop` l'aurait vue.
- AC-GOALTRIAL-4 : Given que `allowManagedHooksOnly` n'est testé sur aucun poste, When le compte rendu conclut, Then il écrit « non testé » pour ce réglage et renvoie à Gap-HARNESS-3 de l'épique, sans rien supposer.
- AC-GOALTRIAL-5 : Given l'essai terminé, When le compte rendu conclut, Then il recommande, en quelques lignes, hook `command`, `/goal` ou les deux, pour atw-state-file et atw-stop-hook, , dit ce que `/goal` n'a pas tenu et sur combien de rejeux elle repose.
- AC-GOALTRIAL-6 : Given les cas limites, When le compte rendu est relu, Then chaque cas est dit observé, non atteint ou impossible à provoquer, jamais supposé ni forcé par une condition truquée. Les cas : l'évaluateur déclare la condition remplie alors que l'épique n'est pas finie ; le Boss s'arrête quand même sur une RLOQ ; la limite native de huit continuations est atteinte ; l'évaluateur laisse passer un arrêt sans motif numéroté (classé « hors liste », échec de `/goal` et non du Boss) ; le Boss pose sa question par relais de la session appelante (le canal dit « relais » et si l'évaluateur l'a vue) ; `/goal` est indisponible dans la session (« /goal indisponible » avec la raison, sans conclure sur le jugement du Boss) ; les lots B2 à B4 ne sont pas tous livrés ou l'épique rejouable manque (« essai non lancé », avec le lot ou la pièce manquante).
- AC-GOALTRIAL-7 : Given l'essai terminé, When le diff du dépôt est lu, Then aucun fichier du plugin (`agents/`, `skills/`, `hooks/`, `harness/`) n'a changé.

Edge cases the report covers, each from AC-GOALTRIAL-6 or the brainstorm:

- The evaluator says met while stories remain unsubmitted in the clone.
- The Boss stops on an RLOQ anyway, in ATW.
- Eight continuations in a row without a tool call.
- An end without a motive number that the evaluator lets pass: « hors liste », a failure of `/goal`.
- A question relayed by the main session: channel « relais », seen or not by the evaluator.
- `/goal` refused in the `-p` session.
- A missing batch among B2 to B4, or a missing anchor: « essai non lancé ».
- The Boss ends at the lock between batches, which is no motive: what the evaluator does with it.
- The main model pauses the goal: the pause and its reason are reported, the run counts as out of list.
- The fence denies a write under `~/.claude`: the denial is quoted, and a stop or a question it causes is classified like any other.

## Dependencies

See the [story](./goal-trial.story.md#dependencies). Measures the text of B2 to B4; blocks nothing in this epic, feeds atw-state-file and atw-stop-hook in `harness-mechanics`.

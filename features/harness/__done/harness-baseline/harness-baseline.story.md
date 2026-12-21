---
feature: harness-baseline
infix: BASELINE
status: DONE
statusDate: '2026-12-20'
commit: '4a82a01'
branch: 'epic/agent-iteration-4'
---
# Story : mesure de départ des questions du Boss

## Story

En tant que Nicolas, je veux savoir combien de questions le Boss m'a posées sur une épique récente, par quel canal, et lesquelles étaient légitimes, afin de réécrire ses consignes et de poser le harnais sur des chiffres et non sur une impression de 25 questions.

## Contexte & objectif

Le plan part d'un constat : environ 25 demandes d'avis sur une épique, sans mesure. Un script jetable en Go lit les transcripts de session, compte les questions par épique et par canal ; l'agent les classe contre les sept motifs d'arrêt. La mesure alimente B2 à B4, puis B5 et B7. Aucun fichier du plugin n'est modifié.

## Livré

### Requirements

- R-BASELINE-01 : `extract` reads every journal line `kind: call`, `agent: boss`, of every month file and every project, and pairs each Boss run (`session`, `agentId`) with its transcripts.
- R-BASELINE-02 : The epic of a run is the `attribution` entry when one exists, else the journal `target` normalized: `epic/` prefix stripped, a `features/<folder>/…` path reduced to `<folder>`. A run with no epic is listed as unattributed with its detected count, outside every candidate.
- R-BASELINE-03 : A question is counted only where Nicolas sees it: each question of an `AskUserQuestion` call; the last assistant text of a turn that ends with no `AskUserQuestion` call, when its last non-empty line holds a `?`; each OQ or Gap entry written with `Rloq: true` and an empty `Resolution:` by the Boss run or a sub-agent it launched. A Boss handback or a sub-agent's return text is never counted.
- R-BASELINE-04 : The window of an epic in the calling session runs from the Boss call's `tool_use` to the next Boss call for another epic, or the end of the session. A Boss run as main agent is its own window.
- R-BASELINE-05 : Channel: `question-tool`, `end-of-turn`, `file`, or `relay` when the Boss ran as a sub-agent and the calling session showed the question; `via` keeps the medium of a relay, so the conclusion can still say what a `Stop` hook sees.
- R-BASELINE-06 : Deduplication: a file entry whose key appears in a later question of the same epic counts once, under that later channel; a question asked again after an answer counts again; each question of one `AskUserQuestion` call counts once, since Nicolas answers each.
- R-BASELINE-07 : Mode is `atw` when the launch prompt of the Boss run holds `atw` or `pmf` as a word, PMF implying ATW (epic decision of 2026-11-28); `other` otherwise.
- R-BASELINE-08 : A question is answered when a user message, or the tool result of its `AskUserQuestion` call, follows it in the same session; a file entry is answered when a later transcript of the epic writes its `Resolution:`. Otherwise it is marked unanswered and still counted.
- R-BASELINE-09 : A journal Boss run whose transcript file is missing adds one to `purgedRuns` of its candidate; the report writes that candidate's counts as lower bounds.
- R-BASELINE-10 : The story of a question is the target of the latest journal `call` of the same session naming a story folder before the question; empty otherwise, then filled by the agent in the judgement file.
- R-BASELINE-11 : The wording is the question text, whitespace collapsed, cut at 100 characters. No answer and no other transcript content is copied.
- R-BASELINE-21 : Replay anchor of a candidate: repo is the git top level of the `cwd` of its first Boss record, branch its `gitBranch`, commit the last commit of that branch at or before the first Boss call, read on the local branch, else on `origin/<branch>`. Neither exists: not replayable.
- R-BASELINE-22 : The retained epic is the replayable candidate with the most questions, the most recent last Boss call breaking a tie. A fully judged candidate counts its kept questions, any other its detected ones, an upper bound. Retention is settled once the leader is fully judged and its count stays first; otherwise `report` names the next candidate to judge.
- R-BASELINE-23 : The report names every other candidate with its count and why it was set aside: fewer questions, or not replayable.
- R-BASELINE-41 : Every kept question of the retained epic carries one judgement: `stop` 1 to 7 with a non-empty `reason`, or `null`, and one `cause`. `report` checks the ranges and the presence, never the judgement itself.
- R-BASELINE-42 : The report lists each question of the retained epic by date then id: date, story, channel (with `via`), mode, answered, wording, class, cause, reason.
- R-BASELINE-43 : Totals: per channel, per class, share of « décision à trancher » among kept questions, per cause; each given for all modes, ATW and other.
- R-BASELINE-44 : Same inputs give byte-identical files, for `extract` and `report` alike: sorted output, no run timestamp, no map order.
- R-BASELINE-61 : The script reads `~/.claude` and git and writes only in the story folder; no network, no model call.
- R-BASELINE-62 : No file outside `features/harness/__done/harness-baseline/` changes.

### Acceptance Criteria

- AC-BASELINE-1 : Given les sessions du Boss sur les épiques récentes, When la mesure est lancée, Then le rapport donne pour chaque épique candidate le nombre de questions posées à Nicolas, et retient celle qui en compte le plus parmi celles dont le commit de départ existe encore dans git ; à égalité, la plus récente. Les épiques écartées sont nommées avec leur nombre.
- AC-BASELINE-2 : Given l'épique retenue, When Nicolas lit le rapport, Then chaque question est listée avec sa date, sa story, son canal et son libellé abrégé, et le total par canal est donné.
- AC-BASELINE-3 : Given une question, When elle est classée, Then elle porte soit le numéro d'un motif d'arrêt (1 à 7) avec une phrase de raison, soit « décision à trancher », et dans les deux cas une cause parmi RLOQ en ATW, bug corrigeable, réintégration d'un brainstorm, autre. Une question qui relève de deux motifs porte le plus petit numéro et nomme l'autre dans la phrase.
- AC-BASELINE-4 : Given le classement, When Nicolas lit les totaux, Then il voit le nombre de questions par classe, la part hors liste d'arrêts, et le nombre par cause, avec et sans les questions posées hors ATW : la mesure de départ des actions 1 à 6.
- AC-BASELINE-5 : Given les canaux relevés, When Nicolas lit la conclusion, Then elle dit comment le Boss pose ses questions (fin de tour, outil de question, fichier, relais par la session appelante) et lesquels un hook `Stop` ne voit pas.
- AC-BASELINE-6 : Given l'épique retenue, When le rapport est clos, Then il nomme un commit de départ et une branche qui existent dans git et permettent de la rejouer, pour goal-trial (B5) et harness-replay (B13).
- AC-BASELINE-7 : Given les cas limites, When ils sont rejoués, Then une question relayée par la session appelante est comptée une fois ; une même question reposée après réponse est comptée deux fois ; une session déjà purgée rend le total borné par le bas et le dit ; une question posée hors ATW est comptée et marquée, et les totaux de chaque mode sont donnés à part ; une question posée par un sous-agent et relayée à Nicolas est comptée une fois, sous le canal où il l'a vue ; une question restée sans réponse (session interrompue) est comptée et marquée sans réponse ; deux lancements du script donnent les mêmes totaux.

## Boundaries

Aucune API touchée : la story lit des traces locales et écrit un rapport dans son propre dossier. Livré : `baseline.go` (commandes `extract` et `report`), `baseline_test.go`, `testdata/`, `harness-baseline.judgement.json`, `harness-baseline.report.md`. Aucun fichier du plugin n'est modifié.

## Dependencies

- Aval : B2 est bloqué par cette story ; goal-trial (B5) rejoue l'épique retenue.

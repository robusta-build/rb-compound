---
feature: run-trace
epic: agent-iteration-3
infix: RUNTRACE
status: SUBMITTED
statusDate: '2026-12-12'
commit: '44e6987'
dependsOn: audit-journal
resolved: '2026-12-12'
---

# Story : la trace d'un run de `boss`, lisible sans relire les transcripts

## Story

En tant que Nicolas, je veux que le journal d'audit trace chaque sous-agent d'un run, les décisions des hooks et les sous-agents encore en cours, sous un identifiant de run commun, afin de débugger un run de `boss atw` sans relire 178 transcripts.

## Contexte & objectif

Le run `boss atw peluche` a lancé 178 sous-agents et bloqué deux stories sur des refus de hooks, lisibles seulement dans les transcripts. Le journal de `audit-journal` reçoit cinq `kind` de plus (agent, decision, running, shell, test), et `rbc run start` donne à chaque run de `boss` un identifiant repris par le journal et les rapports `.harness-reports/`. La trace ne garde jamais prompt, texte de commande ni description de tâche; AC-AUDITJOURNAL-5 reste telle quelle: l'empreinte SHA-256 n'est pas le texte de la commande.

## Livré

### Requirements

- R-RUNTRACE-01: With the audit on, each `SubagentStart` appends one `agent` line, verb `start`, with agent type, `agentId`, `parent`, `origin`, `toolUseId` and `launcher`, the type of the launcher; a resumed agent adds one more start line with the same `agentId`.
- R-RUNTRACE-02: `parent` is the launcher's `agentId` recorded at its `PreToolUse` on `Agent`, `""` for the main session, absent when no pending launch matches.
- R-RUNTRACE-03: Each `SubagentStop` that no guard blocks appends one `agent` line, verb `end`, with `status` and `seconds`; a blocked one appends its `decision` line only.
- R-RUNTRACE-04: No line states that an agent is running; a start without a later end is read as unknown end, and only the session's own live file feeds `active`.
- R-RUNTRACE-21: Each verdict that blocks or denies, each stub written for a missing report and each run stop on the relaunch budget appends one `decision` line with `event`, `guard`, `reason`, `blocked`, `agentId` and agent type.
- R-RUNTRACE-22: A report refused at the hand-back has reason `report-refused`, one refused at `SubagentStop` has `report-late`, and both carry the `agentId` of the reporting agent, even after its end.
- R-RUNTRACE-23: `Stop`, `SubagentStop` and `PreToolUse` on `SubagentHandback` each append one `running` line with `active` from the live file and `tasks` from `background_tasks`: `id`, `type`, `status`, `agentType`, nothing else; `[]` when the payload has none.
- R-RUNTRACE-41: `PreToolUse` on `Bash` or `PowerShell` records the start of the call by `toolUseId`, no line; `PostToolUse` and `PostToolUseFailure` append one line, verb `done` or `background`, with `category`, `sha256`, `seconds`, `exit` and, for a background call, `taskId`.
- R-RUNTRACE-42: The category comes from a fixed table over the simple commands of the shell reader of `internal/hook`: `tests` if one is a test command (`go test`, `npm test`, `npx vitest|jest`, `pytest`, `mvn test|verify`, `gradle test`, `cargo test`), else `build`, else `git` (`git`, `gh`, `glab`), else `other`.
- R-RUNTRACE-43: A background shell still listed running in `background_tasks` after its owner's end appends one `shell` line, verb `left`, once per task; without `background_tasks` nothing is inferred.
- R-RUNTRACE-44: A call of category `tests` writes kind `test` instead of `shell`, with `active`, the count of active agents of the session.
- R-RUNTRACE-45: Every line of the five kinds carries `load`, absent on Windows or when the read fails; the line is written either way.
- R-RUNTRACE-61: `rbc run start <target>` prints `resumed <id>` when the run key of the worktree has the same target, writes a new key and prints `created <id>` when there is none, and exits 5 without writing when the key has another target, unless `--reset`, which writes a new key. Without a state file it writes a run-only file.
- R-RUNTRACE-62: `harness write` never writes the run key: it keeps it as found in every outcome. A run-only file reads as no state for `harness write`, `harness read` and the guards. `harness finish` removes the run key and deletes a run-only file.
- R-RUNTRACE-63: Every line `rbc hook` and `rbc hook --audit` append, audit-journal kinds included, carries `run`, the id of the run key of the worktree of `cwd`, else `null`; this replaces the `run` rule of R-AUDITJOURNAL-48, which set `run` to the `agent_id` of `rbc:boss`.
- R-RUNTRACE-64: `ReportStore.Begin` records the run with the start of a report run; `Complete` and `Missing` write it as `measured.run`, `""` without run key.
- R-RUNTRACE-65: `agents/boss.md` runs `rbc run start <target>` once per run in every mode, after the branch and before `harness write`, with `--reset` when the user wrote it; exit 5 stops the run, another failure is one report line and never stops it; in rloq, `harness finish` ends every run.
- R-RUNTRACE-81: No line and no live file holds a prompt, a commit message, a command text, a task description, a tool input or response, an error text or an agent message.
- R-RUNTRACE-82: A trace failure or panic changes neither the exit code nor the stdout of `rbc hook`, and writes nothing on stderr.
- R-RUNTRACE-83: With the audit off, no line, no live file, no load read and no state read beyond the guards'.
- R-RUNTRACE-84: `hooks/hooks.json` adds `Agent|SendMessage` to the synchronous `PreToolUse` matcher of `rbc hook`, and registers `rbc hook --audit` async, timeout 10, on `PostToolUseFailure` with matcher `Bash|PowerShell`; the `PostToolUse` entry of audit-journal already covers `Bash|PowerShell`.

### Acceptance Criteria

- AC-RUNTRACE-1 : Given l'audit activé et un run de sous-agents, When un sous-agent démarre puis se termine, Then le journal porte pour lui un début et une fin avec statut, durée, `agentId`, agent parent et appel d'origine.
- AC-RUNTRACE-2 : Given l'audit activé, When un hook bloque ou refuse (fin de tour, rapport, statut), Then une ligne donne l'événement, le nom du garde, la raison et l'`agentId` concerné, et un rapport refusé ou tardif s'y distingue par son code de raison.
- AC-RUNTRACE-3 : Given l'audit activé, When un rapport est exigé ou qu'un tour se termine, Then la ligne liste les sous-agents encore en cours, avec id, type et statut, et pour les tâches de fond leur type d'agent, sans commande ni description.
- AC-RUNTRACE-4 : Given l'audit activé, When une commande shell expire (143), passe en arrière-plan ou laisse un processus après la fin de son agent, Then une ligne le note (un processus laissé est un shell d'arrière-plan non terminé à la fin de son agent), avec sa catégorie, le SHA-256 de la commande, sa durée et son code de sortie, sans jamais le texte de la commande.
- AC-RUNTRACE-5 : Given l'audit activé, When une suite de tests tourne, Then le journal donne sa catégorie `tests`, sa durée, le nombre d'agents actifs et, sur Mac et Linux, la charge machine; sur Windows, la charge est absente.
- AC-RUNTRACE-6 : Given un run de `boss`, When le harness, dont `rbc run start` crée l'identifiant de run au démarrage de `boss`, écrit `.harness-state.json`, les rapports de ses agents et le journal, Then tous portent le même identifiant de run, et une ligne du journal se rapproche de son rapport par cet identifiant et l'`agentId`.
- AC-RUNTRACE-7 : Given les cas limites, When ils sont rejoués, Then audit inactif: aucune ligne ni fichier de plus ; agent repris: une ligne de début par reprise, même `agentId`; agent sans parent (lancé par la session principale): parent vide; charge de hook sans `background_tasks`: liste vide, aucun échec; échec d'écriture: la décision du hook et la session restent intactes; aucune ligne ne contient prompt, message de commit, texte de commande ni description de tâche; hors `boss`: identifiant de run vide ; session tuée: un début sans fin se lit "fin inconnue", jamais "en cours" ; deux `boss` simultanés dans un projet: chacun garde son identifiant, aucun n'écrase l'autre ; `boss` repris le lendemain: il garde l'identifiant du run repris, un nouveau `boss` en reçoit un nouveau ; sous-agent lancé par un sous-agent: son parent est le sous-agent lanceur ; rapport tardif refusé après la fin de son agent: la ligne porte l'`agentId` de cet agent ; test lancé par un agent repris: la durée couvre le test seul ; commande identique lancée deux fois: même SHA-256 ; charge illisible: champ absent, ligne écrite ; champ inconnu dans `background_tasks`: seuls les quatre champs gardés apparaissent.

## Boundaries

```likec4
specification {
  element module
  element external
  tag modified
}
model {
  claudeCode = external 'Claude Code (hooks)'
  boss = external 'rbc:boss'
  go = module 'go (rbc)' {
    #modified
    description 'run-trace'
  }
  claudeCode -> go 'CLI'
  boss -> go 'CLI'
}
```

- CLI API of module `go` (`rbc`) — modified

Client code: Claude Code, qui appelle `rbc hook`, et `rbc:boss`, qui appelle `rbc run start` à son démarrage.

```
rbc hook   +kinds in rbc-audit/<AAAA-MM>.jsonl: agent (start|end), decision, running, shell, test
           run and agentId filled; same activation key and journal as audit-journal
rbc run start <target> [--reset]   new: creates or resumes the run id, writes it into .harness-state.json,
           prints `created <id>` or `resumed <id>`; exit 5 when the run of another target is open
```

Package `internal/trace` (new) construit les lignes; `.harness-state.json` reçoit la clé `run` et les rapports `measured.run`.

## Decisions

- 2026-12-12 — la règle `run` de R-RUNTRACE-63 remplace celle de R-AUDITJOURNAL-48 (`run` = `agent_id` de `rbc:boss`); les documents de `audit-journal` ne sont pas modifiés. Why: l'identifiant de run est créé par `rbc run start`, commun à tout le run.
- 2026-12-12 — les clés de charge de `taskIDOf`, `tasksOf` et `exitOf` sont devinées; code gardé, sonde en session réelle due (design, "Probe first"). Why: OQ-RUNTRACE-1, lgtm (boss atw), D45; une clé fausse retire son champ et ne fait jamais échouer un hook; AC-RUNTRACE-4 en dépend.
- 2026-12-12 — design aligné sur le code (D46). Why: le code a précisé les noms de champs et de codes.

## Documentation updates

- changed les nouveaux `kind`, `run` et `agentId` dans la section de l'audit de `README.md`
- changed la liste des événements et ce qu'ils journalisent in `hooks/README.md`
- changed l'identifiant de run in `go/internal/harness/README.md` (`.harness-state.json`, rapports, `rbc run start`)
- changed la section Hooks de `docs/boss.md` (liste des événements d'audit)
- created le terme `run-trace` in `skills/compound-routine/references/ubiquitous-language.md`
- change la liste des sous-commandes (`rbc run start`) in `go/go.archi.md` — why: nouvelle sous-commande du CLI
- change `go/cmd/rbc/rbc.archi.md` (`rbc run`) et `go/internal/hook/hook.archi.md` (`hook.Deps.Trace`) — why: dépendances nouvelles
- create `go/internal/trace/trace.archi.md` — why: nouveau package `internal/trace`

## Dependencies

- Dep 1: `audit-journal` — fournit le journal, sa clé d'activation, la règle de vie privée et les champs `run` et `agentId` — lifted

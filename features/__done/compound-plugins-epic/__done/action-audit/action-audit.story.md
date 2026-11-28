---
lastUpdate: '2026-11-01'
feature: action-audit
infix: ACTIONAUDIT
status: DONE
statusDate: '2026-11-01'
commit: '115fdf5'
branch: 'main'
---
# Story : journal d'audit des actions du workflow


## Story

**En tant que** Nicolas, qui pilote Compound au quotidien, **je veux** qu'une ligne soit journalisée à chaque action du workflow, au moment où elle a lieu, **afin de** voir après quelques jours d'usage ce qui n'est que de la paperasse, et simplifier le pipeline jusqu'à : je crée une story, je réponds à ses open questions, epicman prépare le batch, boss le travaille.

## Contexte & objectif

Entre deux réponses de Nicolas, l'agent principal enchaîne des appels d'agents et des écritures directes dont personne ne connaît le poids. Un hook Claude Code journalise chaque action en JSONL au moment où elle a lieu, et un résumé compte les lignes d'une période ; c'est Nicolas qui juge la paperasse en lisant. Aucun agent n'est modifié.

## Livré

### Requirements

- R-ACTIONAUDIT-01: The hook reads one event on stdin, appends at most one line, writes nothing on stdout or stderr, and exits 0 whatever happens: malformed input, missing meta, unwritable journal or state.
- R-ACTIONAUDIT-02: Handled: UserPromptSubmit; PostToolUse of Agent, SendMessage, AskUserQuestion, Edit, Write, MultiEdit, Bash. Any other event or tool gives no line and no state change.
- R-ACTIONAUDIT-03: No prompt, message, command, answer or file text reaches the journal or the session state: every value is a closed-set word, an id, a timestamp, the project, or a target.
- R-ACTIONAUDIT-04: `project` is the nearest ancestor of the event's `cwd`, itself included, holding a `.git` file or directory, else the `cwd`: a worktree, whose `.git` is a file, is its own project (OQ-ACTIONAUDIT-14).
- R-ACTIONAUDIT-05: `at` is the local time of the event (OQ-ACTIONAUDIT-12).
- R-ACTIONAUDIT-21: A PostToolUse of Agent is a `call` line when `subagent_type` is a workflow agent and `tool_response` names an `agentId`; `agent` is that type, `agentId` that id. A utility type, or no `agentId`, gives no line.
- R-ACTIONAUDIT-22: The verb is the first of the first four words of the prompt's first line, lowercased, punctuation stripped, found in the agent's table; else `create`, the UL verb of `<agent> <target>`.
- R-ACTIONAUDIT-23: The target is the first of the first six words of the prompt's first line that is a path or a lowercase slug for which `isFeature` holds; else `null`.
- R-ACTIONAUDIT-24: Each `call` line records its `Launch` under its `agentId` in the session state.
- R-ACTIONAUDIT-25: A PostToolUse of SendMessage is a `message` line when `to` resolves to a workflow agent, through `launchOf`, else through `meta`. Unresolved or utility: no line.
- R-ACTIONAUDIT-41: A main-agent event (no `agent_id`) has launcher `user` when `takeNamed` returns a pair of the line's agent, else `main agent`; a taken pair is never reused.
- R-ACTIONAUDIT-42: Each human UserPromptSubmit, and each AskUserQuestion answer of the main agent, replaces the pairs (`setNamed`) with every whole-word occurrence of a workflow agent name in its text, in order.
- R-ACTIONAUDIT-43: A UserPromptSubmit carrying the re-entry markers of a background completion is not a human turn: no line, pairs kept.
- R-ACTIONAUDIT-44: A subagent event walks the chain of its ancestors, at most 8 steps; the launcher is the nearest workflow agent of the chain, `boss` when it is boss, `main agent` when there is none; `run` is the agentId of the nearest boss of the chain.
- R-ACTIONAUDIT-45: A `call` line launching boss carries its own `agentId` as `run`; a main-agent line otherwise carries `run: null`.
- R-ACTIONAUDIT-61: A direct write is a main-agent event only. Compound documents: a basename ending with `.epic.md`, `.story.md`, `.brainstorm.md`, `.design.md` or `.bulk.md`, or equal to `ROADMAP.md`. `ubiquitous-language.md` is not one.
- R-ACTIONAUDIT-62: Edit and MultiEdit, verb `edit`, kind by the first match in order: `resolution`, `status-line`, `progress-block`, `roadmap-item`. No match: no line. Write, verb `edit`: `roadmap-item` on `ROADMAP.md`, `unknown` elsewhere.
- R-ACTIONAUDIT-63: Bash, verb `shell`: a write when a Compound document path is written by `>`, `>>`, `tee`, `cp`, `mv`, `sed -i` or `perl -i`; a `git` command is never a write. Kind from the command text, same order, else `unknown`.
- R-ACTIONAUDIT-64: One line per event: the first written Compound path is the target; the launcher is `main agent`.
- R-ACTIONAUDIT-81: A human UserPromptSubmit that is one word of `RELAUNCH_WORDS` gives a `relaunch` line, launcher `user`. Set: `lgtm`, `lfg`, `commit`, `push`, `psh`, `nxt`, `continue`, `go`, `ok`, `oui`, `yes` (OQ-ACTIONAUDIT-13).
- R-ACTIONAUDIT-101: The journal is `<claude dir>/action-audit/<YYYY-MM>.jsonl`, the month of `at`; it holds every session of every project. The root `.gitignore` already excludes it.
- R-ACTIONAUDIT-102: A line is one JSON object, `v: 1`, fields in the order of §CLI API, `\n`-terminated, written by one `write` in append mode.
- R-ACTIONAUDIT-121: `summary` parses its arguments and maps outcomes to the exit codes of §CLI API; `read` opens only the month files the period covers.
- R-ACTIONAUDIT-122: A line belongs to the period when its day (first 10 characters of `at`) is between `<from>` and `<to>`; `--project` keeps the lines whose `project` equals the resolved path.
- R-ACTIONAUDIT-123: The header counts actions by launcher, the share of `user` and `main agent`, and the actions with a `run`. Sections: agent and verb, write kind, relaunch word.
- R-ACTIONAUDIT-124: The summary carries counts only: no paperwork label, verdict or ratio of its own.
- R-ACTIONAUDIT-125: A period with no kept line exits 2 with its stderr message; it never prints a summary with zero actions.
- R-ACTIONAUDIT-141: The app lives in `code/action-audit/` with its own `package.json` (`@robusta/action-audit`, bin `action-audit`), packages `src/journal/`, `src/hook/`, `src/summary/`, `src/cli.ts` and `src/bin.ts`.
- R-ACTIONAUDIT-142: `hooks/action-audit.sh` is the only entry Claude Code calls.
- R-ACTIONAUDIT-143: The registration snippet is handed to Nicolas, who merges it into `<claude-config>/settings.json`; no agent writes that file. No CLAUDE.md change.

### Acceptance Criteria

- AC-ACTIONAUDIT-1 : Given un appel d'agent du workflow ou un message de suite à un agent déjà lancé, dans n'importe quel projet, When il a lieu, Then une ligne est ajoutée au journal à ce moment-là, avec horodatage, projet, session, agent, verbe, cible et lanceur, sans texte de prompt.
- AC-ACTIONAUDIT-2 : Given une action, When on lit sa ligne, Then elle porte un seul lanceur parmi utilisateur, agent principal, boss ou agent du workflow, et dans ce dernier cas l'agent qui l'a enchaînée est nommé ; dans un run de boss (boss → `storyman submit` → docman), docman a storyman pour lanceur et se rattache au run de boss.
- AC-ACTIONAUDIT-8 : Given une Resolution, une ligne Status, un bloc Progress ou un item de ROADMAP écrit par l'agent principal, par l'outil d'édition ou par commande shell, When l'écriture a lieu, Then une ligne la journalise avec son type d'écriture et le fichier visé.
- AC-ACTIONAUDIT-9 : Given un tour de Nicolas fait d'un seul mot qui relance une étape (lgtm, lfg, commit…), When il est envoyé, Then une ligne le journalise avec ce mot, lanceur utilisateur.
- AC-ACTIONAUDIT-10 : Given le journal d'un jour ou d'une période, optionnellement d'un projet, When Nicolas lance le résumé, Then il voit le nombre d'actions par agent et verbe, par type d'écriture et par mot de relance, et la part lancée par l'utilisateur ou l'agent principal, sans aucun verdict de paperasse.
- AC-ACTIONAUDIT-11 : Given les cas limites métier, When on les rejoue, Then un agent utilitaire n'est jamais une action, même appelé par un agent du workflow ; un appel refusé ou interrompu avant de tourner n'est pas une action ; un prompt qui nomme deux actions donne deux lignes lancées par l'utilisateur ; `refine` se lit `update` et `land` se lit `submit` ; une édition du glossaire qui contient le mot Resolution n'est pas une écriture de Resolution ; une période sans aucune ligne est annoncée comme telle, jamais comme zéro action.

## Boundaries

Aucun agent ni aucune API Compound n'est modifié. Rien ne dépend d'`action-audit` : ni epicman ni boss ne le lancent.

### CLI API of app `action-audit` — new

Client code : Claude Code, par `hooks/action-audit.sh` ; Nicolas, depuis un shell ou une session.

```
action-audit hook
action-audit summary [<from> [<to>]] [--project <path>]
action-audit --help | --version
```

- `hook` : lit un événement sur stdin, ajoute au plus une ligne, n'écrit rien sur stdout ni stderr, sort toujours en 0. Enregistré `async` : il ne bloque ni ne modifie jamais l'appel.
- Journal : `<claude-config>/action-audit/<YYYY-MM>.jsonl`, une ligne `{v, at, project, session, kind, agent, verb, target, launcher, run, agentId}` par action, `kind` parmi `call`, `message`, `write`, `relaunch`.
- `summary` : jours locaux `YYYY-MM-DD` inclus, aujourd'hui par défaut. Codes de sortie : 0 succès ; 1 arguments invalides ; 2 aucune ligne pour la période.
- Enregistrement : le snippet de `code/action-audit/README.md` est à fusionner par Nicolas dans `<claude-config>/settings.json`, qu'aucun agent ne touche.

## Décisions

- 2026-10-31 — Rangé avec Compound, pas au menu de toolman, qui ne fait pas partie de Compound (OQ-ACTIONAUDIT-1, Nicolas).
- 2026-11-01 — Recadrage : un journal continu écrit au moment de l'action remplace le script qui relisait les transcripts et classait la paperasse par règles fixes. Pourquoi : Nicolas juge la paperasse en lisant le journal après quelques jours, pas un programme.
- 2026-11-01 — Ce que la préparation de batch absorbera est hors périmètre, renvoyé à batch-preparation (OQ-ACTIONAUDIT-4 du brainstorm, Nicolas).
- 2026-11-01 — Ni epicman ni boss ne lancent l'audit : il sert à Nicolas (OQ-ACTIONAUDIT-6 du brainstorm, Nicolas).
- 2026-11-01 — Mots de relance : une liste fermée, jamais un mot libre écrit au journal ; un worktree est son propre projet (OQ-ACTIONAUDIT-13, OQ-ACTIONAUDIT-14 du design).

## Documentation updates

- created `README.md` d'`action-audit`, dans `code/action-audit/` : hook, journal, résumé, enregistrement à la main dans `settings.json`.
- changed `README.md` à la racine de `<claude-config>` : entrée `action-audit` à côté de `bulker`.
- changed the hook list of `hooks/README.md` : `action-audit.sh`, enregistré à la main.
- created `code/action-audit/action-audit.archi.md` and `hooks/hooks.archi.md` (archiman).
- changed `ubiquitous-language.md` : termes `action` et `launcher`, `lanceur` sous Writing in French (docman, Gap D18).

## Dependencies

- Hand-off : le journal ne se remplit qu'une fois le hook enregistré par Nicolas dans `<claude-config>/settings.json`.
- Aval : batch-preparation part de ce que Nicolas aura appris en lisant le journal.
- Aval, hors périmètre : le plugin `rb-compound` livrera plus tard le hook.

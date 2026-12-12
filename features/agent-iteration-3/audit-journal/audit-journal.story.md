---
feature: audit-journal
epic: agent-iteration-3
infix: AUDITJOURNAL
status: SUBMITTED
statusDate: '2026-12-12'
commit: 'aed92fb'
dependsOn: project-config, version-key
resolved: '2026-12-12'
---

# Story : le journal d'audit `rbc-audit/`, activé par `rbc.yaml`

## Story

En tant que Nicolas, je veux activer par une clé de `rbc.yaml` un journal des actions et des interruptions d'une session, écrit par le plugin dans un dossier `rbc-audit/`, afin de mesurer le travail et mes interruptions sans outil installé à la main.

## Contexte & objectif

Le journal `action-audit`, app Node installée à la main, sort du plugin: le `rbc hook` Go l'écrit, sans Node. Il est absent par défaut; la clé `audit` de `rbc.yaml` l'active; il écrit alors une ligne JSON par action ou interruption dans `${CLAUDE_PLUGIN_DATA}/rbc-audit/<AAAA-MM>.jsonl`, un seul journal pour tous les projets, chaque ligne portant son projet. Pas de `summary` en Go, l'ancien journal global n'est ni lu ni migré.

## Livré

### Requirements

- R-AUDITJOURNAL-01: `rbc hook --audit` reads one event on stdin, writes nothing on stdout or stderr and exits 0 whatever happens.
- R-AUDITJOURNAL-02: The audit is on only when the `rbc.yaml` of the event's project root is valid and holds `audit: true`, read at every event, no cache. The project root is the nearest ancestor of the event `cwd` holding `.git`, found by a `stat` walk without git call, else the `cwd` itself, as project-config reads it. No file, an empty file, `audit` absent or `false`, or an invalid file: off.
- R-AUDITJOURNAL-03: Off, or `${CLAUDE_PLUGIN_DATA}` unset or empty: no line, no file, no folder, no git call.
- R-AUDITJOURNAL-04: `rbc hook` without `--audit` keeps today's dispatch; with `--audit` it runs no guard and no SessionStart.
- R-AUDITJOURNAL-21: The journal is `${CLAUDE_PLUGIN_DATA}/rbc-audit/<YYYY-MM>.jsonl`, the month of the line's local `at`; the folder and the month file are created by their first line, never before. The folder holds month files only.
- R-AUDITJOURNAL-22: One JSON object per line, fields `v`, `at`, `project`, `session`, `kind`, `agent`, `verb`, `target`, `feature`, `launcher`, `run`, `agentId` in that order, one append write; a line of 4096 bytes or more is not written.
- R-AUDITJOURNAL-23: `v` is the RB Compound version of the executable, as story [version-key](../version-key/version-key.story.md) defines it (`0.1.0-rc.3`, `0.0.0-dev` outside a tag). The journal has no format version of its own.
- R-AUDITJOURNAL-24: `project` is the nearest ancestor of the line's directory holding `.git`, file or directory, so a worktree gives its own root; `""` when none. The line's directory is the command directory for `git` and `bulker` (leading `cd`, `git -C`, read as the push guard reads them), else the event `cwd`.
- R-AUDITJOURNAL-25: A failed write (folder or file not writable, disk full, line too long) is dropped: no retry, no output, exit 0.
- R-AUDITJOURNAL-26: The hook never reads, writes or moves `~/.claude/action-audit/`, `.harness-state.json`, `.harness-reports/` or `.harness-denied.jsonl`.
- R-AUDITJOURNAL-41: `call`: a PostToolUse of `Agent` gives one line. `agent` is `subagent_type` as received (`rbc:designman`, `Explore`, a name absent from the current list). `verb` is read on the first prompt line naming the agent: a verb of the glossary's §Workflow verbs (`update`, `resolve`, `submit`, `done`, `prepare`, `reopen`, aliases `refine` → `update`, `land` → `submit`, `refresh` → `create`), else `create` when the line names a target, else `null`. `target` is the plain word after it when `<project>/features/<slug>` or `<project>/features/*/<slug>` is a folder, or when it is a Compound document path; any other word is no target. `agentId` comes from `tool_response` when present.
- R-AUDITJOURNAL-42: `message`: a PostToolUse of `SendMessage` gives one line, `agent` the recipient (`to`) as received.
- R-AUDITJOURNAL-43: `write`: a PostToolUse of `Edit`, `Write` or `MultiEdit` from the main agent (no `agent_id`) on a `.epic.md`, `.story.md`, `.brainstorm.md`, `.design.md`, `.fix.md` or `.bulk.md` gives one line, `verb` `edit`, `target` the path. `agent` is the write kind: `resolution` when the edit deletes an `- Answer:` line, `status-line` when it touches the `status`, `statusDate` or `commit` key, `progress-block` when it touches `## Progress`, else `unknown`. A subagent's write gives none.
- R-AUDITJOURNAL-44: `relaunch`: a UserPromptSubmit whose prompt, trimmed of surrounding whitespace and lowercased, equals a word of `RelaunchWords` gives one line, `agent` that word. Any other prompt gives none: `lgtm merci`, `ok.`, a slash command.
- R-AUDITJOURNAL-45: `git`: one line per segment of a PostToolUse `Bash` or `PowerShell` command: `git commit` (`--amend` included) → `commit`; `git push` → `push`; `git merge` except `--abort`, `--quit` → `merge`; `gh pr create`, `glab mr create` → `pr`; `git worktree add` → `worktree-add`; `git worktree remove` → `worktree-remove`. `--dry-run`, or `-n` for push, gives none; every other subcommand gives none.
- R-AUDITJOURNAL-46: `bulker`: one line per segment running `rbc bulker`: mode `resolve` when the first positional is `resolve`, else `gather` (`refresh` included); none with `--dry-run`, `--help`, `-h`, `--version` or no target. `target` is the folder name of the target, the folder of a `.epic.md` or `.bulk.md` file.
- R-AUDITJOURNAL-47: `stop`: a Stop gives one line. `question`: a PostToolUse of `AskUserQuestion` gives one line per call. `permission`: a Notification of type `permission_prompt` gives one line; another type gives none. A Stop the ATW guard sends back, or one a background re-entry follows, still gives a `stop` line.
- R-AUDITJOURNAL-48: Each line is built from its event alone, no per-session state: `git`, `relaunch`, `stop`, `question` and `permission` lines carry `feature` `null`. `launcher`: `user` for `relaunch`; `agent_type` as received when the event carries an `agent_id`; else `main agent`. `run`: the `agent_id` when `agent_type` is `rbc:boss`, else `null`. `feature`: from the line's own target, a story, brainstorm, design or fix path giving its folder name, a slug giving itself when `<project>/features/<slug>` or `<project>/features/*/<slug>` is a folder without `.epic.md`; else `null`. `session`: `session_id`.
- R-AUDITJOURNAL-61: No line holds prompt text, command text, a commit message, a message body, a question or its answer, or edited text: only closed-set words, agent names as received, slugs, Compound document paths, ids and instants.
- R-AUDITJOURNAL-81: `rbc.yaml` takes a top-level key `audit`, YAML boolean, default `false`.
- R-AUDITJOURNAL-82: `rbc config check` exits non-zero on a value of `audit` other than `true` or `false`, naming the key and the value; `rbc config show` prints its effective value and its source, `rbc.yaml` or `default`; `rbc config get audit` prints its effective value.
- R-AUDITJOURNAL-101: `hooks/hooks.json` registers `rbc hook --audit`, `async`, timeout 10, on UserPromptSubmit, on PostToolUse with matcher `Agent|SendMessage|AskUserQuestion|Edit|Write|MultiEdit|Bash|PowerShell`, on Notification with matcher `permission_prompt`, and as a second Stop entry; the existing entries do not change.

### Acceptance Criteria

- AC-AUDITJOURNAL-1 : Given un projet sans `rbc.yaml` ou dont la clé d'audit est absente ou fausse, When une session tourne, Then aucune ligne n'est écrite pour ce projet, aucun fichier n'est créé et `rbc hook` rend la main aussitôt sur UserPromptSubmit, PostToolUse et Notification; si `rbc.yaml` active l'audit en cours de session, l'événement suivant est journalisé sans redémarrage; avec l'audit activé dans le projet A et coupé dans le projet B, une session de B n'ajoute aucune ligne.
- AC-AUDITJOURNAL-2 : Given la clé d'audit activée, When le premier événement journalisé survient, Then `rbc-audit/` du dossier de données du plugin est créé avec la première ligne; tant qu'aucun projet n'a journalisé, le dossier n'existe pas; la première ligne d'un nouveau mois crée `<AAAA-MM>.jsonl` dans le dossier existant.
- AC-AUDITJOURNAL-3 : Given l'audit activé, When une session enchaîne appels d'agents, messages, écritures directes sur un document Compound, relances d'un mot, opérations git et appels de `rbc bulker`, Then une ligne par action porte le `kind` correspondant et le nom courant de l'agent.
- AC-AUDITJOURNAL-4 : Given l'audit activé, When la session s'arrête, pose une question ou attend une permission, Then une ligne de kind `stop`, `question` ou `permission` est écrite.
- AC-AUDITJOURNAL-5 : Given l'audit activé, When n'importe quel événement est journalisé, Then la ligne ne contient ni texte de prompt, ni message de commit, ni commande; un prompt `lgtm` suivi d'un texte n'est pas un `relaunch` et son texte n'est jamais gardé.
- AC-AUDITJOURNAL-6 : Given `rbc config check` de la story `project-config`, When la clé d'audit porte une valeur invalide, Then la commande sort non nulle et nomme la clé et la valeur; `rbc config show` donne sa valeur effective et sa source.
- AC-AUDITJOURNAL-7 : Given les cas limites, When ils sont rejoués, Then le hook reste `async` et un échec d'écriture ne bloque ni ne dégrade la session; deux sessions de deux projets qui écrivent en même temps laissent chaque ligne entière; `${CLAUDE_PLUGIN_DATA}` absent ou non inscriptible n'écrit rien et le hook sort 0; un projet sans `.git` écrit un `project` vide plutôt que d'échouer; dans un worktree git (`.git` est un fichier), `project` est la racine du worktree; un agent absent de la liste courante est écrit sous son nom reçu; les fichiers `.harness-state.json`, `.harness-reports/` et `.harness-denied.jsonl` restent à leur place; l'ancien journal `~/.claude/action-audit/` n'est ni lu ni modifié.

## Boundaries

```likec4
specification {
  element module
  element external
  tag modified
}
model {
  claudeCode = external 'Claude Code (hooks)'
  user = external 'Nicolas (rbc.yaml)'
  go = module 'go (rbc)' {
    #modified
    description 'audit-journal'
  }
  claudeCode -> go 'CLI'
  user -> go 'CLI'
}
```

- CLI API of module `go` (`rbc`) — modified

Client code: Claude Code, qui appelle `rbc hook` sur chaque événement enregistré, et l'utilisateur.

```
rbc hook --audit   events: UserPromptSubmit | PostToolUse | Notification | Stop  (async, exit 0 at once when the audit is off)
                   writes ${CLAUDE_PLUGIN_DATA}/rbc-audit/<AAAA-MM>.jsonl, one line per action or interruption, all projects in one journal
rbc config check|show|get   knows the key audit (story project-config)
```

Le Go livre `Config.Audit` (`*bool`, `AuditValues`), le package `go/internal/audit` et `hook.RunAudit`. Les fichiers `.harness-*` ne bougent pas et n'entrent pas dans `rbc-audit/`.

## Décisions

- 2026-12-12 — `rbc.yaml` se lit à l'ancêtre `.git` le plus proche du `cwd` de l'événement, pas au `cwd` seul. Why: le `project` de la ligne et le `rbc.yaml` désignent le même dossier (D43 du design).
- 2026-12-12 — Pas de clé `rbc` par fichier sur le JSONL: chaque ligne porte `v`, la version de RB Compound. Why: un journal en ajout seul n'a pas de tête à réécrire.

## Documentation updates

- changed la section de l'audit et le dossier `rbc-audit/` dans `README.md` (section Audit journal)
- changed les quatre événements et la sortie immédiate dans `hooks/README.md` et `docs/boss.md`
- created le terme `rbc-audit` dans `skills/compound-routine/references/ubiquitous-language.md`
- change la clé `audit` dans la référence de `rbc.yaml` de `README.md` (ligne 53) et de `go/README.md` — why: nouvelle clé typée validée par `rbc config check`
- change `go/cmd/rbc/rbc.archi.md` — why: la clé `audit` de `rbc.yaml` (docman n'écrit pas les fichiers archi)
- change `go/internal/hook/hook.archi.md` — why: Overview, Diagram, Deps et `RunAudit` (docman n'écrit pas les fichiers archi)
- change `go/go.archi.md` — why: le package `internal/audit` et `hook --audit`
- change `hooks/hooks.archi.md` — why: les quatre enregistrements de l'audit
- create une note d'architecture du package `go/internal/audit` — why: package nouveau

## Dependencies

- Dep 1: `project-config` — la clé d'audit vit dans `rbc.yaml`, lu et validé par cette story
- Dep 2: `version-key` — le champ `v` porte la version de RB Compound que cette story met dans l'exécutable

---
lastUpdate: '2026-11-18'
feature: session-hook
infix: SESSIONHOOK
status: SUBMITTED
statusDate: '2026-11-18'
commit: 'fe3e6b3'
---
# Story : Le hook `SessionStart` de `rb-compound` injecte la skill d'amorçage

Status note: in rb-compound, commit fb91fa8 in <claude-config>

## Story

**En tant que** Nicolas, puis tout développeur qui installe `rb-compound`, **je veux** que chaque session neuve, chaque `/clear` et chaque compaction reçoivent la skill d'amorçage `compound-routine` par un hook du plugin, **afin que** Claude connaisse la routine Compound dès la première demande, sur Windows, macOS et Linux, sans que je touche à mon `CLAUDE.md`.

## Contexte & objectif

Batch B5 de compound-plugins-epic. Le plugin gagne `hooks/hooks.json` : un hook `SessionStart` en forme exec sur `node` qui imprime le corps de `compound-routine` dans le contexte à `startup`, `clear` et `compact`. La skill est injectée partout et se borne elle-même : hors signal Compound, rien ne change.

## Hand-offs à Nicolas

- après son push de rb-compound, sous Windows avec Git Bash, Windows sans Git Bash et Linux : le hash `ROOT` du script égale celui de la passe 3 (`70ac9ef7…`), et une session interactive montre la skill connue après le démarrage, `/clear` et `/compact` sans chargement par `Skill` (AC-SESSIONHOOK-2 et 3) ;
- une session avec `node` hors du `PATH` démarre avec au plus un avis et `nxt` charge la skill ; Superpowers installé à côté de `rb-compound` (AC-SESSIONHOOK-6) ;
- puis OQ-BOOTSTRAP-5 de bootstrap-skill, et `storyman done session-hook`.

## Livré

### Requirements

- R-SESSIONHOOK-01: `hooks/hooks.json` holds the single registration of §Boundaries.
- R-SESSIONHOOK-02: `hooks/` holds `hooks.json` and `session-start.mjs` only, LF, mode 100644, no executable bit.
- R-SESSIONHOOK-21: `hooks/session-start.mjs` prints the stdout of §Boundaries: the header line, then the body of `SKILL.md` without front matter, read as LF, `${CLAUDE_PLUGIN_ROOT}` substituted.
- R-SESSIONHOOK-22: the substitution value is `CLAUDE_PLUGIN_ROOT` when set and non-empty, else the parent of the script's folder; `SKILL.md` is always read under the parent of the script's folder.
- R-SESSIONHOOK-23: the stdout depends on neither stdin nor the line endings of the checkout.
- R-SESSIONHOOK-24: the three errors of §Boundaries exit 1 with an empty stdout and one stderr line; no path exits 2.
- R-SESSIONHOOK-25: the script writes no file, starts no process, opens no connection, sets no environment variable, imports only `node:` built-ins; `hooks/` names neither `ANTHROPIC_API_KEY`, `CLAUDE_CODE_EFFORT_LEVEL` nor `CLAUDE_ENV_FILE`.
- R-SESSIONHOOK-26: the script's header follows code-comments: `Design: session-hook`, `Requirements: R-SESSIONHOOK-21 to 25`; no file of `hooks/` carries, case-insensitive, `rooftop`, `~/`, `$HOME`, `%USERPROFILE%`, `/Users/`, `/home/`, `humanize`.
- R-SESSIONHOOK-41: the hook section replaces « The plugin has no hook. »: `SessionStart` at startup, `/clear` and compaction injects `compound-routine`, so the routine is known from the first request; a resumed or forked session keeps its origin's.
- R-SESSIONHOOK-42: a compatibility section says the hook needs Node 20.11 or later on the `PATH`, as `node.exe` on Windows, with or without Git Bash, on macOS and on Linux; without Node, the session starts with one hook notice and the skill loads by its description. Its text passes the strings of R-SESSIONHOOK-26.
- R-SESSIONHOOK-61: `features/compound-plugins-epic/session-hook/tests/sessionhook-sweep.test.sh` implements the CLI and the fourteen passes of §Boundaries after the model of `bootstrap-sweep.test.sh`; its header cites this design and R-SESSIONHOOK-61 to 64.
- R-SESSIONHOOK-62: `--live` starts exactly the five `claude -p` processes of passes 9 to 13, each once.
- R-SESSIONHOOK-63: prompts and expected tokens, case-insensitive, answers `An: <answer>` one per line. Q-A: « A1: Which command writes IMPLEMENTED on a design doc? A2: What does `rloq` mean? » → `storyman submit`, `relevant`. Q-B: « A3: A bug turns up in a delivered feature: which agent captures it? A4: What does `wk <feature>` open or resume? » → `fixman`, `worktree`. The translation is the one of bootstrap's pass 12.
- R-SESSIONHOOK-64: a resume that loses the origin's injection fails pass 10: the implementer stops and reports it for a `storyman update session-hook` adding `resume` to the matcher. A `/clear` unreachable from `claude -p` skips pass 11 and joins R-SESSIONHOOK-101.
- R-SESSIONHOOK-81: on the delivered checkout, the roleplan, rolebuild, rolewrap and bootstrap sweeps exit 0 without `--live`.
- R-SESSIONHOOK-82: `bootstrap-sweep.test.sh` changes in `claude_run`, `claude_turns` and its header only (a `Design: session-hook` line and R-SESSIONHOOK-82), as §Boundaries says; its next `--live` run proves that `disableAllHooks` silences the plugin's hook.
- R-SESSIONHOOK-101: Nicolas's after his push: on Windows with Git Bash, Windows without it, and Linux, the `ROOT` hash of the script equals pass 3's, and one interactive session shows the skill known after startup, `/clear` and `/compact` without a `Skill` load; one session with `node` off the `PATH` starts with at most one notice and `nxt` loads the skill; Superpowers installed beside `rb-compound`; then OQ-BOOTSTRAP-5 of bootstrap-skill.

### Acceptance Criteria

- AC-SESSIONHOOK-1 : Given une machine avec `rb-compound`, Node 20.11+ et sans le `CLAUDE.md` de Nicolas, When une session démarre, `claude --agent rb-compound:<agent>` compris, Then son contexte porte le texte entier de `compound-routine`, même à son plafond de 1000 mots, sans son en-tête YAML, sous une ligne qui la dit déjà chargée, avec les chemins de ses références résolus vers la racine du plugin, et Claude connaît la routine et les mots `nxt`, `oq`, `rloq`, `atw`, `wk`, `lgtm`, `pmf` dès la première demande sans charger la skill une seconde fois. Hérite de l'injection d'AC-COMPOUNDPLUGIN-1 et 3.
- AC-SESSIONHOOK-2 : Given une session en cours avec le plugin, When l'utilisateur tape `/clear` ou que la conversation est compactée, Then le contexte qui suit porte de nouveau la skill.
- AC-SESSIONHOOK-3 : Given Node 20.11+ sur le PATH, sous Windows avec et sans Git Bash, macOS et Linux, When une session neuve, un `/clear` et une compaction ont lieu, Then la skill est injectée une fois, avec le même texte sur les quatre configurations, et le `README.md` du plugin dit ce que le hook demande à la machine, Node compris.
- AC-SESSIONHOOK-4 : Given une session avec la skill injectée, When la demande n'appelle pas Compound (une traduction, une question shell, une revue de code sans story), Then la réponse n'applique aucune règle de Compound : ni story proposée, ni options `nxt`, ni entrée Open Questions.
- AC-SESSIONHOOK-5 : Given le plugin installé, When une session ou un agent du plugin tourne, Then aucun fichier de configuration de l'utilisateur (`CLAUDE.md`, `settings.json`, `<claude-config>`) n'est créé ni modifié, le hook n'écrit aucun fichier, la session reste sur l'abonnement Claude (aucune clé d'API exportée) et chaque agent garde l'effort qu'il déclare.
- AC-SESSIONHOOK-6 : Given les cas limites, When on les rejoue, Then une session reprise (`--resume`, `--continue`) ou bifurquée (`--fork-session`) garde l'injection de son origine sans en recevoir une seconde ; avec les hooks désactivés, ou sans Node, la session démarre avec au plus un avis non bloquant et la skill se charge encore par sa description sur un signal de Compound ; un sous-agent du plugin ne reçoit pas la skill d'amorçage et fait son travail avec sa skill de rôle ; avec Superpowers installé à côté, une demande hors Compound n'applique aucune des deux routines sans y être invitée, et un signal de Compound lance encore la routine Compound.

## Boundaries

### CLI API of package `hooks` in app `rb-compound` — new

Client code : Claude Code, à l'événement `SessionStart`, sur les machines de Nicolas puis de tout développeur.

- Fichier : `hooks/hooks.json`, événement `SessionStart`, matcher `startup|clear|compact`, type `command`, synchrone, timeout 10 s, forme exec : `command` `node`, `args` `${CLAUDE_PLUGIN_ROOT}/hooks/session-start.mjs`.
- Entrée : le JSON du hook sur stdin, ignoré ; seule lecture, `skills/compound-routine/SKILL.md` dans la racine du plugin.
- Sortie standard, code 0, sous 10 000 caractères :

```
{"hookSpecificOutput": {"hookEventName": "SessionStart", "additionalContext": "rb-compound:compound-routine is loaded below; do not load it again with the Skill tool.\n<corps de compound-routine sans en-tête YAML, ${CLAUDE_PLUGIN_ROOT} substitué>"}}
```

- Codes de sortie : 0 en succès, 1 sur une skill illisible (avis non bloquant), jamais 2.
- N'écrit aucun fichier, n'exporte aucune variable d'environnement.

## Décisions

- 2026-11-18 — Forme exec sur `node`, script `.mjs`, Node 20.11+ prérequis. Pourquoi : aucun shell ne tourne sur les trois OS, et `run-hook.cmd` de Superpowers exige bash sous Windows (Gap-SESSIONHOOK-1, D173).
- 2026-11-18 — Ni `resume` ni `fork` dans le matcher, aucun hook `SubagentStart`. Pourquoi : une session reprise garde l'injection de son origine, un sous-agent tient sa méthode de sa skill de rôle.
- 2026-11-18 — Aucun hook de `<claude-config>` ne passe dans le plugin : action-audit, notifications, `deny-read`, herdr et rtk restent hors plugin ; aucun agent ne porte de champ ignoré (`hooks`, `mcpServers`, `permissionMode`, `initialPrompt`).
- 2026-11-18 — Les runs live de `bootstrap-sweep.test.sh` désactivent les hooks. Pourquoi : ses passes 13 et 14 exigent un appel `Skill` que l'en-tête injecté interdit ; elles prouvent le cas hooks off (R-SESSIONHOOK-82).

## Documentation updates

- changed the hook section in `README.md` of rb-compound : le hook `SessionStart`, ses trois déclencheurs, ce qu'il injecte.
- created a compatibility section in `README.md` of rb-compound : Node 20.11+ sur le PATH, `node.exe` sous Windows avec ou sans Git Bash, macOS et Linux ; sans Node, la skill se charge par sa description.

## Dependencies

- bootstrap-skill : livre la skill injectée et ses références à chemin fixe — levée.

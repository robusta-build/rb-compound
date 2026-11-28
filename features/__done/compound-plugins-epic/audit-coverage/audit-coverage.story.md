# Story : couvrir les petites étapes du workflow dans le journal d'audit

**Dernière mise à jour :** 2026-11-03
**Feature :** audit-coverage
**Epic :** [compound-plugins-epic](../compound-plugins.epic.md), hors batch
**Infix :** AUDITCOVERAGE
**Status :** SUBMITTED (2026-11-03, commit 94d1452)

## Story

**En tant que** Nicolas, **je veux** que le journal d'`action-audit` voie aussi les commits, les opérations git de publication et de worktree, le lancement de `bulker`, et chaque moment où le workflow m'attend, **afin de** savoir quelles étapes intermédiaires la future commande `boss prepare` doit absorber.

## Contexte & objectif

Le journal d'`action-audit` ne voyait que les appels d'agents, les messages, les écritures directes et les relances d'un mot. Il journalise désormais les opérations git, les lancements de `bulker` et les interruptions, chaque ligne portant sa feature, et le résumé compte par feature ce qui vient de Nicolas, de l'agent principal et le nombre d'interruptions : la mesure de ce que [boss-prepare](../__done/boss-prepare/boss-prepare.story.md) doit absorber.

## Actions couvertes

- Retenues : git `commit` (`--amend` compris), `push`, `merge`, création de MR/PR, `git worktree add` et `remove` ; les interruptions (fin de tour qui attend Nicolas, AskUserQuestion, demande de permission) ; un mot de slang de la liste fermée en tête de prompt ; `bulker` en `gather` ou `resolve`.
- Jamais une action : `git status`, `log`, `diff`, `pull`, `merge --abort`, tout `--dry-run` ; `bulker --dry-run`, `--help`, `--version` ; une commande shell en échec.
- Reportées : branches, rebase, tag ; worktrees ouverts par herdr ; git derrière un alias ou un script ; slash commands et skills ; commits et validations faits hors de Claude Code.

## Livré

### Requirements

- R-AUDITCOVERAGE-01: The hook reads one event on stdin and appends one line per action or interruption it recognises — none, one or several, never two for the same one —, writes nothing on stdout or stderr, and exits 0 whatever happens. Replaces R-ACTIONAUDIT-01.
- R-AUDITCOVERAGE-02: Handled events: those of R-ACTIONAUDIT-02, plus Stop of the main agent and Notification of type `permission_prompt`. Another Notification type, SubagentStop, or a Stop carrying an `agent_id` gives no line and no state change. Replaces R-ACTIONAUDIT-02.
- R-AUDITCOVERAGE-03: A path read from a command (`git -C`, leading `cd`, `bulker` target, written path) is resolved against the event `cwd` after `~` expansion; when that `cwd` carries a drive letter, a Git Bash path `/<letter>/…` reads `<LETTER>:/…`. A path word holding `$` or a backtick is not resolved: the `cwd` stands.
- R-AUDITCOVERAGE-04: A command is cut into segments by the lexer of the shell writes, quoted words and heredoc bodies staying whole. The command word of a segment is its first word after variable assignments and a leading `rtk`. A leading `cd <dir>` segment, followed by `&&` or `;`, sets the command directory of every later segment; no other `cd` is followed.
- R-AUDITCOVERAGE-05: Git and `bulker` lines come only from a foreground Bash call that succeeded: a response flagged `interrupted`, or a call with `run_in_background`, gives none.
- R-AUDITCOVERAGE-21: One `git` line per segment whose command is `git commit` (`--amend` included) → `commit`; `git push` → `push`; `git merge`, except with `--abort` or `--quit` → `merge`; `gh pr create` or `glab mr create` → `pr`; `git worktree add` → `worktree-add`; `git worktree remove` → `worktree-remove`. With `--dry-run`, or `-n` for push, none; every other subcommand (`status`, `log`, `diff`, `pull`, …) none.
- R-AUDITCOVERAGE-22: The git subcommand is the first non-option word after the global options; `-C <dir>` and `-c <name=value>` take a value, repeated `-C` compose.
- R-AUDITCOVERAGE-23: `project` follows R-ACTIONAUDIT-04 from the `-C` directory resolved against the command directory, else from the command directory.
- R-AUDITCOVERAGE-24: Launcher `main agent` for a main-agent event; in a subagent, the chain of R-ACTIONAUDIT-44, executing agent first, which also gives `run`. A git line never takes a named pair and never has launcher `user`: a git operation Nicolas asked for counts as his relaunch line.
- R-AUDITCOVERAGE-41: A Stop holds the end of turn with its instant, replacing a held one; no line.
- R-AUDITCOVERAGE-42: A human UserPromptSubmit takes the held end of turn: a `stop` line dated with the held instant, launcher `main agent`, written before the prompt's relaunch line. A re-entry prompt (R-ACTIONAUDIT-43) takes it and writes nothing. An end of turn never taken gives no line.
- R-AUDITCOVERAGE-43: A PostToolUse of AskUserQuestion gives one `question` line per call, whatever the number of questions, dated at the event (OQ-AUDITCOVERAGE-1).
- R-AUDITCOVERAGE-44: A Notification `permission_prompt` gives one `permission` line, dated at the event.
- R-AUDITCOVERAGE-45: A `question` or `permission` line has the launcher and `run` of R-AUDITCOVERAGE-24 when the event carries an `agent_id`, else `main agent` and `null`.
- R-AUDITCOVERAGE-61: A human UserPromptSubmit gives a `relaunch` line, launcher `user`, `agent` the word, when its prompt, trimmed and lowercased, is one word of `RELAUNCH_WORDS` (`lgtm`, `lfg`, `commit`, `push`, `psh`, `nxt`, `rloq`, `continue`, `go`, `ok`, `oui`, `yes`) once trailing `.` and `!` are stripped, or opens with a word of `HEAD_WORDS` (`lgtm`, `lfg`, `commit`, `push`, `psh`, `nxt`, `rloq`) followed by whitespace, trailing `.`, `!`, `,`, `:` and `;` stripped from that word. A word elsewhere in the prompt, or a slash command, is no relaunch. Replaces R-ACTIONAUDIT-81.
- R-AUDITCOVERAGE-62: Each answer of an AskUserQuestion, read by the rule of R-AUDITCOVERAGE-61, gives a relaunch line, launcher `user`, after the `question` line.
- R-AUDITCOVERAGE-81: One `bulker` line per segment whose command is `bulker`: mode `resolve` when the first positional is `resolve`, else `gather` (`refresh` included). With `--dry-run`, `--help`, `-h`, `--version`, `-V`, or no target, none.
- R-AUDITCOVERAGE-82: The folder is the target's directory for a `.epic.md` or `.bulk.md` target, else the target, resolved per R-AUDITCOVERAGE-03; `target` is `epicOf(folder)`, else the folder name.
- R-AUDITCOVERAGE-83: Launcher and `run` per R-AUDITCOVERAGE-24; `project` per R-ACTIONAUDIT-04 from the command directory.
- R-AUDITCOVERAGE-101: Every line carries `feature`: the one `featureOf` reads from its own target (a call's or message's target, a write's path, a `bulker` folder), else the session's `lastFeature`, else `null`. Git, interruption and relaunch lines, and a write of `ROADMAP.md`, always inherit.
- R-AUDITCOVERAGE-102: A line with a feature of its own records it through `rememberFeature`. A feature named in prompt text only is never read (OQ-AUDITCOVERAGE-2).
- R-AUDITCOVERAGE-103: `featureOf`: a story, brainstorm or design doc gives its directory's name; a slug or a directory under `<project>/features/`, `__done/` included, gives its name when it holds no `.epic.md`; anything else (an epic folder or slug, a bulk, `ROADMAP.md`, a path outside `features/`) gives `null`.
- R-AUDITCOVERAGE-121: A line is written `v: 2`, fields `v`, `at`, `project`, `session`, `kind`, `agent`, `verb`, `target`, `feature`, `launcher`, `run`, `agentId` in that order; one JSON object, `\n`-terminated, one append write. Replaces R-ACTIONAUDIT-102.
- R-AUDITCOVERAGE-122: `read` keeps `v: 1` and `v: 2` lines. A v1 line takes its feature from its target text: a slug as is, a story, brainstorm or design path its directory name, else `null`; an epic slug of a v1 line counts as a feature, accepted for the lines journaled before this story. Another `v`, an unknown kind, or an `agent` outside the closed set of a new kind counts in `skipped`.
- R-AUDITCOVERAGE-141: Actions are every line but `interruption`. The header of R-ACTIONAUDIT-123 counts actions only, git and `bulker` lines included; its format is unchanged.
- R-AUDITCOVERAGE-142: After the existing sections, in this order: `By feature`, one row per feature with at least one line — user actions, main-agent actions, interruptions —, sorted by interruptions descending, then name; `Without feature`, the same counts for the lines without feature; `Git operations`, `Bulker runs`, `Interruptions`, one row per value, split by launcher as the calls are.
- R-AUDITCOVERAGE-143: Exit 2 when the period, after `--project`, holds no line of any kind; a period holding interruptions only prints its summary with `Actions: 0`. Replaces R-ACTIONAUDIT-125.
- R-AUDITCOVERAGE-161: `ActionLine` becomes `JournalLine` and `ActionKind` becomes `LineKind` across the app: an interruption line is not an action.
- R-AUDITCOVERAGE-162: The registration snippet of §CLI API is handed to Nicolas, who merges it into `<claude-config>/settings.json`; without it no interruption appears. No agent writes that file.

### Acceptance Criteria

- AC-AUDITCOVERAGE-1 : Given un commit, un push, un merge, une MR/PR ouverte ou un worktree créé ou supprimé depuis Claude Code, dans n'importe quel projet, When la commande réussit, Then une ligne la journalise avec son opération, l'agent qui l'a exécutée et, comme projet, le dépôt visé par la commande (`git -C`, `cd` en tête), sans message de commit ni texte de commande.
- AC-AUDITCOVERAGE-2 : Given le workflow qui rend la main à Nicolas, When une AskUserQuestion ou une demande de permission s'affiche, ou qu'une fin de tour reçoit le prompt suivant de Nicolas, Then une ligne d'interruption la journalise avec son type : une question ou une permission aussitôt, lancée par l'agent qui demande (l'agent principal quand l'événement ne le nomme pas) ; une fin de tour à ce prompt, datée de la fin de tour, lancée par l'agent principal.
- AC-AUDITCOVERAGE-3 : Given un prompt de Nicolas qui commence par `lgtm`, `lfg`, `commit`, `push`, `psh`, `nxt` ou `rloq`, suivi de texte, When il est envoyé, Then une ligne de relance le journalise avec ce mot, lanceur utilisateur, sans le reste du prompt ; `ok`, `oui`, `yes`, `go` et `continue` ne comptent que seuls, comme aujourd'hui.
- AC-AUDITCOVERAGE-4 : Given `bulker` lancé par une commande shell, When il réussit, Then une ligne le journalise avec son mode, `gather` ou `resolve`, l'epic visée ou la feature quand son dossier n'a pas d'epic, et l'agent qui l'a lancé.
- AC-AUDITCOVERAGE-5 : Given le journal d'une période, optionnellement d'un projet, When Nicolas lance le résumé, Then il voit après les sections actuelles, par feature, le nombre d'actions lancées par lui, par l'agent principal et le nombre d'interruptions, une section « sans feature », puis les comptes par opération git, par mode de `bulker` et par type d'interruption.
- AC-AUDITCOVERAGE-6 : Given les cas limites métier, When on les rejoue, Then un commit fait par boss porte son run ; `commit` en tête de prompt suivi d'un commit de l'agent principal donne une relance de Nicolas et une ligne git de l'agent principal, jamais deux lignes lancées par Nicolas ; une réponse `lgtm` à une AskUserQuestion donne une interruption `question` et une relance `lgtm` ; une fin de tour reprise par un agent en arrière-plan, jamais reprise ou coupée par Escape n'est pas une interruption, mais l'est si Nicolas écrit avant la fin de l'agent en arrière-plan ; la fin d'un sous-agent et la notification d'inactivité ne sont pas des interruptions ; un mot de slang au milieu d'une phrase n'est pas une relance ; une commande qui commit puis push écrit deux lignes, aucune si elle échoue ; une session ouverte la veille garde aujourd'hui la feature nommée la veille.

## Boundaries

Aucun agent Compound n'est modifié. Seule l'app `action-audit` change ; son enregistrement dans `<claude-config>/settings.json` reste une étape de Nicolas.

### CLI API of app `action-audit` — modified

Client code : Claude Code, par `action-audit hook` ; Nicolas, par `action-audit summary`.

```
action-audit hook
action-audit summary [<from> [<to>]] [--project <path>]
```

- `hook` : reçoit en plus Stop et Notification `permission_prompt` ; écrit zéro, une ou plusieurs lignes, une par action ou interruption (remplace R-ACTIONAUDIT-01). Rien sur stdout ni stderr, sortie 0, async.
- Ligne de journal `v: 2`, champ `feature` après `target` ; `kind` gagne `git`, `bulker` et `interruption`, dont `agent` porte l'opération, le mode ou le type. Les lignes `v: 1` restent lues.
- `summary` : en-tête et sections inchangés (l'en-tête ne compte que les actions), puis `By feature`, `Without feature`, `Git operations`, `Bulker runs`, `Interruptions` ; sortie 2 quand la période ne porte aucune ligne d'aucun type.

### library API of package `journal` — modified

- `ActionLine` devient `JournalLine`, `ActionKind` devient `LineKind` ; ajouts `GIT_OPERATIONS`, `BULKER_MODES`, `INTERRUPTION_TYPES`, `isAction`.
- Package `hook` : `HookEnv` gagne `featureOf` et `epicOf`, `SessionState` gagne `holdEndOfTurn`, `takeEndOfTurn`, `rememberFeature`, `lastFeature` ; export `HEAD_WORDS`.

## Décisions

- 2026-11-03 — Une fin de tour est gardée par le hook et écrite au prompt suivant de Nicolas, datée de la fin de tour ; une reprise en arrière-plan ou une fin de tour sans réponse ne donne rien. Pourquoi : écrire chaque fin de tour aussitôt casse l'exclusion d'AC-AUDITCOVERAGE-6.
- 2026-11-03 — En tête d'un prompt plus long, seuls `lgtm`, `lfg`, `commit`, `push`, `psh`, `nxt`, `rloq` comptent ; `ok`, `oui`, `yes`, `go`, `continue` ne comptent que seuls. Pourquoi : ces mots ouvrent des phrases ordinaires.
- 2026-11-03 — Une AskUserQuestion est comptée à sa réponse, par le PostToolUse déjà enregistré ; une question écartée sans réponse ne donne rien. Pourquoi : pas d'enregistrement de hook en plus. Écart assumé avec le « aussitôt » d'AC-AUDITCOVERAGE-2.
- 2026-11-03 — Une feature nommée seulement dans le texte d'un prompt ne devient pas la feature de la session. Pourquoi : le prompt n'est lu que pour les noms d'agents et les mots de tête.
- 2026-11-03 — Une AskUserQuestion répondue dans un sous-agent donne aussi ses lignes de relance ; `featureOf` rend `null` pour un dossier `__*`. Pourquoi : choix de tddman, sans changement de direction.

## Documentation updates

- changed « What the hook logs », « Register the hook », « Summary » and the journal line in `code/action-audit/README.md`
- changed `code/action-audit/action-audit.archi.md` (archiman)
- changed `action` and added `interruption` in `ubiquitous-language.md`

## Dependencies

- Hand-off : les lignes `stop` et `permission` n'apparaissent qu'une fois les entrées Stop et Notification ajoutées par Nicolas dans `<claude-config>/settings.json`, à côté du hook Stop `notify-stop.sh` (snippet dans `code/action-audit/README.md` §Register the hook).

---
lastUpdate: '2026-11-29'
feature: permission-guard
infix: PERMISSIONGUARD
status: SUBMITTED
statusDate: '2026-11-29'
commit: 'db5c8be'
---
# Story : Garde de permissions contre le push direct sur une branche protégée

## Story

En tant que Nicolas, je veux qu'un hook refuse en ATW tout push direct sur une branche protégée, journalise chaque refus du classifieur et qu'un modèle de permissions étroit soit livré avec sa vérification, afin qu'en ATW le Boss ne puisse pas écrire sur une branche protégée même s'il le tente.

## Contexte & objectif

Le mode auto autorise un push sur develop et main, et une règle `permissions.deny` par préfixe se contourne avec `git -C <dir> push`. Le garde est un événement de `rb-compound hook` : il refuse en ATW tout push vers develop, main ou master, s'efface sans fichier d'état, en PMF et à l'état `finished`, et les refus sont journalisés. La barrière de la forge reste la seule qui ne dépend pas de l'agent.

## Livré

### Requirements

- R-PERMISSIONGUARD-01 : `rb-compound hook` on `PreToolUse` with `tool_name` `Bash` or `PowerShell` (D22) refuses, in the `permissionDecision: "deny"` form, a command that pushes a protected branch; a reason names the branch. Protected: develop, main, master, a fixed list (D19).
- R-PERMISSIONGUARD-02 : The guard reads the state file of the worktree of `cwd`: outside a repository or no file, nothing; `finished`, nothing (D17); `pmf` in `presets`, nothing (D13); any other state, and a file `Read` refuses, the guard applies (D13). It reads neither `stopRight` nor the caller: sub-agents are bound too.
- R-PERMISSIONGUARD-03 : A command without the text `push` exits 0, stdout empty, before the state file is opened.
- R-PERMISSIONGUARD-04 : Each refusal of the guard appends a line `source: guard`, the event's `tool_name`, the command, the reason. A journal error leaves the refusal unchanged and writes one stderr line.
- R-PERMISSIONGUARD-21 : A `Bash` command is read with POSIX shell rules, never executed. Segments split on `;`, `&&`, `||`, `|`, `&`, newline, `(`, `)`. Single quotes are literal; in double quotes `\` escapes `"`, `\`, `$` and the backtick; unquoted `\x` reads `x`; an unquoted `#` at a word start comments out the line.
- R-PERMISSIONGUARD-22 : A word is literal unless it holds `$`, a backtick, or an unquoted `*`, `?`, `[` or leading `~`. The text of `$(…)`, backticks and `<(…)` is also read as a command. Heredoc lines (`<<`, `<<-`, quoted or not) up to their end word, and the word after `<<<`, are data.
- R-PERMISSIONGUARD-23 : A segment whose first word is `cd` or `pushd` changes the directory of the following segments; with no literal argument, `-` or `~`, the directory becomes unknown. A word whose base name is `bash`, `sh`, `zsh` or `dash`, followed by an option word holding `c`, makes the next word a command read with POSIX rules and the current directory; `eval` makes its following words one command. Nesting deeper than 4 is unreadable.
- R-PERMISSIONGUARD-24 : The git invocation starts at the first word of a segment whose base name (after the last `/` or `\`) is `git` or `git.exe`. Program names (`git`, the wrappers of R-PERMISSIONGUARD-23 and R-PERMISSIONGUARD-29) match case-insensitively, with or without `.exe`, in both dialects. Global options before the subcommand: `-C <dir>` (chained, relative to the previous), `-c <k=v>`, `--git-dir`, `--work-tree`, `--namespace`, `--config-env` take a value, alone or with `=`. A push is a literal subcommand `push`.
- R-PERMISSIONGUARD-25 : Push arguments: `-o`, `--push-option`, `--repo`, `--receive-pack`, `--exec` take a value; `--` ends the options; the first positional is the remote, the rest are refspecs; `tag <name>` is a tag. Refspec: a leading `+` is dropped, a negative refspec (`^…`) is ignored; the destination is after the last `:`, else the source; `:<dst>` deletes `<dst>`; `HEAD` and `@` are the current branch; `refs/heads/` is stripped; another `refs/` prefix is not a branch.
- R-PERMISSIONGUARD-26 : Refused: a destination in the protected list; `--all`, `--branches`, `--mirror`; `-d` or `--delete` of a protected branch; a destination holding `*`; a refspec that is not literal (D16); a push with no refspec, or `HEAD`, whose current branch is protected or cannot be read (unknown directory, detached HEAD, git error), or that carries `-c remote.*.push`, `-c push.default`, `--git-dir` or `--work-tree`. Passes: `--tags` with no refspec, tags, any other branch, `--force-with-lease` included.
- R-PERMISSIONGUARD-27 : A command the reader cannot read (unclosed quote, substitution, heredoc, here-string or block, nesting) is refused when its text holds both `git`, in any case, and `push`, and passes otherwise.
- R-PERMISSIONGUARD-28 : Directories: absolute when they start with `/`, `\` or a drive letter followed by `:` and a separator; a relative one is joined to the current directory with `/`. The current branch is `git -C <dir> symbolic-ref --quiet --short HEAD`, starting from the event's `cwd`.
- R-PERMISSIONGUARD-29 : A `PowerShell` command is read with PowerShell rules (D22); R-PERMISSIONGUARD-24 to 28 apply unchanged. Single quotes are literal, `''` inside them reads `'`; outside single quotes the backtick escapes the next character and `\` is a plain character; `""` inside double quotes reads `"`. Segments split as in R-PERMISSIONGUARD-21 plus `{` and `}`, whose text is read as a command; a `&` that starts a segment is the call operator and is skipped. `#` at a word start comments out the line, `<#` … `#>` is a comment. `@'…'@` and `@"…"@` here-strings are one word. A word is literal unless it holds a `$` outside single quotes or starts with an unquoted `@`; `$(…)` is read as a command.
- R-PERMISSIONGUARD-30 : In PowerShell, `cd`, `chdir`, `sl`, `Set-Location`, `pushd` and `Push-Location` change the directory as in R-PERMISSIONGUARD-23, their argument alone or after `-Path` or `-LiteralPath`. `powershell` or `pwsh` followed by a case-insensitive prefix of `-Command` makes its following words, joined by a space, one command read with PowerShell rules; `Invoke-Expression` and `iex` act as `eval`. Each wrapper switches the rules for the command it wraps: `bash -c` inside PowerShell reads POSIX, `pwsh -Command` inside Bash reads PowerShell.
- R-PERMISSIONGUARD-41 : `rb-compound hook` on `PermissionDenied` appends `{date, source: "classifier", tool, command, reason}`, prints nothing, exits 0. It never changes the decision.
- R-PERMISSIONGUARD-42 : The journal is `.harness-denied.jsonl` at the worktree root, one JSON object per line. `Append` writes nothing without a state file at the root (its validity is not read); the first write adds `/.harness-denied.jsonl` to `info/exclude` through `excludeFromGit`.
- R-PERMISSIONGUARD-43 : `Read` returns the lines written, in order; a reader of the same file reads back the line just appended.
- R-PERMISSIONGUARD-61 : `hooks/permissions.template.json` holds the allow and deny lists of the Boundaries, for `Bash` and `PowerShell`, no rule allowing `git push`.
- R-PERMISSIONGUARD-62 : `CheckPermissions` reads the union of `<ConfigDir>/settings.json`, `<Project>/.claude/settings.json` and `<Project>/.claude/settings.local.json` (D18). An absent file or `permissions` key reads empty. It writes nothing.
- R-PERMISSIONGUARD-63 : A template rule is present when the same string sits in the same list of one of the files; each absent rule is a `MissingAllow` or `MissingDeny`.
- R-PERMISSIONGUARD-64 : An allow rule outside the template is `ExtraPushAllow` when it is `Bash` or `PowerShell` with no specifier or with `(*)`, or its specifier holds a word `git` followed later by a word `push` (case-insensitively for `PowerShell`), or it matches one of `git push`, `git push origin develop`, `git -C x push origin main`, `git -c k=v push origin master` (`*` is any text, a trailing `:*` is a prefix). One line per rule and file.
- R-PERMISSIONGUARD-65 : `rb-compound harness check permissions` prints the lines and exits 1 when one exists, 0 otherwise, 5 on invalid use.
- R-PERMISSIONGUARD-81 : `hooks/hooks.json` gains a `PreToolUse` entry with matcher `Bash|PowerShell` and a `PermissionDenied` entry with no matcher, both `rb-compound hook`, timeout 10.

### Acceptance Criteria

- AC-PERMISSIONGUARD-1 : Given une session ATW active avec fichier d'état, When un push vise une branche protégée sous n'importe quelle forme (`git -C <dir> push`, `git push origin HEAD:develop`, commande chaînée après `cd`, option `-c`), Then le hook refuse avec une raison qui nomme la branche et le Boss voit le refus ; When le Boss pousse la branche de feature, y compris avec `--force-with-lease`, Then le hook laisse passer
- AC-PERMISSIONGUARD-3 : Given aucun fichier d'état, un état `finished` ou un état avec `pmf` dans `presets`, When n'importe quelle commande est lancée, Then le refus de push ne s'applique pas et le hook sort sans bruit ; sans fichier d'état, le journal ne s'écrit pas non plus
- AC-PERMISSIONGUARD-4 : Given le classifieur du mode auto refuse une action, ou le garde refuse un push, When le refus survient, Then une ligne (date, source `classifier` ou `guard`, outil, commande, raison) est ajoutée à `.harness-denied.jsonl` (JSON lignes à la racine du worktree, à côté du fichier d'état, ignoré par git) sans modifier la décision, et un lecteur du même fichier relit la ligne écrite
- AC-PERMISSIONGUARD-5 : Given le plugin installé, When Nicolas lit `hooks/permissions.template.json`, Then il y trouve des règles `allow` et `deny` étroites, sans joker sur `git push`
- AC-PERMISSIONGUARD-8 : Given les réglages de Nicolas (union de `~/.claude/settings.json`, `.claude/settings.json` et `.claude/settings.local.json`), When il lance `rb-compound harness check permissions`, Then la commande, en lecture seule, liste une ligne par règle du modèle absente ou par règle `allow` sur `git push` absente du modèle (joker compris), et sort en 1 si une ligne existe, 0 sinon (D18)
- AC-PERMISSIONGUARD-6 : Given Windows, macOS et Linux, When la même table de commandes d'essai est rejouée (chemin à lettre de lecteur après `-C` compris), Then les verdicts sont identiques (binaire Go, sans shell, sans dépendance)
- AC-PERMISSIONGUARD-7 : Given les cas limites, When ils sont rejoués, Then un push de tag seul passe ; `--all` et `--mirror` sont refusés ; `+develop`, `feature:refs/heads/develop` et `:develop` (suppression) sont refusés ; `develop-2` et `feature/develop` ne sont pas confondues avec develop ; un push sans refspec ou `git push origin HEAD` depuis develop est refusé, le même depuis la branche de feature passe ; un push dont la cible n'est pas un nom littéral (variable, substitution) est refusé quelle que soit la branche courante, et un `git push` sans cible depuis une branche non protégée passe (D16) ; `bash -c "git push …"` est lu comme la commande qu'il enveloppe ; une commande illisible contenant `git push` est refusée

## Boundaries

Le garde est client de rien d'autre que du fichier d'état (présence, `presets`, fin de run). Les noms sont des esquisses, fixés par designman.

### CLI API of package `go/internal/hook` — modified

Deux événements ajoutés à `rb-compound hook`, câblés dans `hooks/hooks.json` comme les événements existants : `PreToolUse` (outils `Bash` et `PowerShell`, seconde entrée à côté de celle de `AskUserQuestion|SubagentHandback`) et `PermissionDenied`. Les autres événements du harnais (`Stop`, `SubagentStop`…) sont ceux d'autres stories ; le fichier `hooks.json` est partagé.

```
rb-compound hook PreToolUse        stdin: JSON de l'événement
    refus : stdout { "hookSpecificOutput": { "hookEventName": "PreToolUse",
            "permissionDecision": "deny", "permissionDecisionReason": "…" } }, exit 0
    sinon : rien, exit 0 (sans fichier d'état, en PMF ou état finished)
rb-compound hook PermissionDenied  stdin: JSON de l'événement
    ajoute une ligne au journal des refus, exit 0
```

### library API of package `go/internal/harness` — modified

```ts
type RefusalLine = { date: string; source: "classifier" | "guard"; tool: string; command: string; reason: string }

interface RefusalJournal {
  /** ajoute une ligne ; sans effet sans fichier d'état */
  append(line: RefusalLine): void;
  /** relit le fichier, pour les tests et harness-replay */
  read(): RefusalLine[];
}
```

### CLI API of package `go/internal/harness` — modified

```
rb-compound harness check permissions    lecture seule
    exit 0 conforme, 1 sinon, 5 usage invalide ; stdout : une ligne par règle manquante ou en trop
```

### Modèle de permissions — new

`hooks/permissions.template.json`, à recopier dans les réglages de Nicolas.

```ts
type PermissionTemplate = { allow: string[]; deny: string[] }
```

## Décisions

- 2026-11-29 — le garde lit `presets` : `pmf` présent, il s'efface ; `atw` seul ou fichier illisible, il refuse. Why: pas de nouveau champ d'état (D13).
- 2026-11-29 — une cible de push non littérale est refusée quelle que soit la branche courante (D16) ; le garde s'efface à l'état `finished` (D17) ; branches protégées : develop, main, master, liste fixe (D19).
- 2026-11-29 — `check permissions` lit l'union des trois fichiers de réglages (D18).
- 2026-11-29 — le matcher est `Bash|PowerShell`, un même lecteur gère les deux quotings (D22). Why: Nicolas travaille sous Windows.
- 2026-11-29 — AC-PERMISSIONGUARD-6 : la table a tourné sous macOS ; le passage sous Windows reste à faire par Nicolas (D23).

## Documentation updates

- changed la section Hook du README du plugin — deux événements de plus, `harness check permissions`, modèle de permissions
- created `hooks/README.md` — procédure du modèle de permissions et de sa vérification
- changed `go/internal/harness/README.md` — commande `check permissions`, journal des refus, ligne sur `presets`
- changed `go/internal/hook/hook.archi.md` — `PreToolUse` sur `Bash|PowerShell` et `PermissionDenied` (D22)
- change le chemin ATW de `skills/boss-method/` pour citer le refus du garde — why: le Boss doit savoir qu'un refus n'appelle pas une variante de la commande (porté par `atw-instructions`, hors de ce commit)

## Dependencies

- Dep 1: atw-state-file — lifted
- Dep 2: atw-stop-hook — lifted
- Dep 3: Gap-HARNESS-1, décidé dans `harness.epic.md` (2026-11-28) — ATW : le Boss ne pousse que la branche de feature ; PMF : il peut pousser la branche courante. Le garde refuse en ATW, s'efface en PMF (D13)

---
lastUpdate: '2026-11-29'
feature: permission-guard
infix: PERMISSIONGUARD
status: IMPLEMENTED
statusDate: '2026-11-29'
commit: 'db5c8be'
sources: '[story](./permission-guard.story.md), [brainstorm](./permission-guard.brainstorm.md), [epic](../harness-delivery.epic.md), [decisions](../decisions-and-questions.md), [atw-stop-hook design](../../harness-mechanics/atw-stop-hook/atw-stop-hook.design.md), [branch-tidy design](../branch-tidy/branch-tidy.design.md)'
---
# Design: guard against a direct push to a protected branch

Status note: validated by boss atw

## Goal

`rb-compound hook` gains two events: `PreToolUse` on the `Bash` and `PowerShell` tools reads the whole command, with the quoting of its shell, and refuses a push of develop, main or master while an ATW run is active; `PermissionDenied` appends each refusal of the auto mode classifier to `.harness-denied.jsonl`, where the guard also writes its own refusals. `internal/harness` gains the journal and `CheckPermissions`, exposed as `rb-compound harness check permissions`; `hooks/permissions.template.json` is the template Nicolas copies into his settings. Why: [story](./permission-guard.story.md).

## Boundaries

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: the packages of the plugin rb-compound. No loop, nothing into an app.

  Claude Code ──reads──→ package `hooks` [modified: hooks.json,
      │                   permissions.template.json new]
      │ CLI, event on stdin             ↑ reads (template)
      ↓                                 │
  package `cmd/rb-compound` [modified: hook.go, harness.go]
      │ library                  │ library
      ↓                          ↓
  package `internal/hook` ──library──→ package `internal/harness`
  [modified: push guard,              [modified: journal.go,
   journal event]                      permissions.go]
      │                                   │
      ↓                                   ├──→ .harness-state.json (read)
  git (current branch only)               ├──→ .harness-denied.jsonl (file, git-excluded)
                                          └──→ settings files (read)
```

`StateStore`, `State` and the other guards are unchanged. The skill `boss-method` reads the refusal reason; what the Boss does after a refusal lives in `atw-instructions`, not here.

### CLI API of package `internal/hook` (`rb-compound hook`) — modified

Client code: Claude Code, through `hooks/hooks.json`. Payloads checked against Claude Code 2.1.332 (see Technical Constraints).

```
rb-compound hook    stdin: PreToolUse, tool_name "Bash" or "PowerShell", tool_input.command
    refusal: stdout {"hookSpecificOutput": {"hookEventName": "PreToolUse",
             "permissionDecision": "deny", "permissionDecisionReason": "<reason>"}}, exit 0
    otherwise: stdout empty, exit 0
    an error that is not a refusal (git missing, store not openable): one stderr line, exit 0

rb-compound hook    stdin: PermissionDenied, tool_name, tool_input, tool_use_id, reason
    appends one line (source "classifier") to the journal; stdout empty, exit 0, never `retry`
    a journal error: one stderr line, exit 0
```

Reasons, one line each, `<branch>` the protected branch:

```
push to protected branch <branch> refused: an ATW run is active. Push the feature branch, or stop on a motive of the stop list; another form of the same push is refused too.
push refused: <what> pushes every local branch, develop, main and master included.     (<what>: --all, --branches, --mirror)
push refused: the target <word> is not a literal branch name and may be a protected branch. Write the branch name.
push refused: the current branch of <dir> cannot be read, so the target of this push is unknown.
push refused: the command cannot be read (<why>) and contains git push.
```

Dispatch in `Run`: `PreToolUse` with `tool_name` `Bash` or `PowerShell` goes to the push guard, which reads the command with the rules of that tool; `PermissionDenied` goes to the journal; every other event keeps its path. The `guards` map is unchanged: its guards never answer for `Bash` or `PowerShell`.

### library API of package `internal/hook` — modified

Client code: `cmd/rb-compound/hook.go`.

```go
type Deps struct {
    // … existing fields unchanged
    Journal func(dir string) (harness.RefusalJournal, error) // nil: nothing journaled
}
```

```go
return hook.Run(stdio, hook.Deps{Env: os.LookupEnv, Executable: os.Executable, Draw: rand.Float64,
    Open: harness.Open, Reports: harness.OpenReports, Journal: harness.OpenJournal, Now: time.Now})
```

The command reader, both dialects, and the push guard are internal code of the package (`push.go`, `shell.go`); the table of AC-PERMISSIONGUARD-6 tests them in `package hook`, with the current branch injected.

### library API of package `internal/harness` — modified

Client code: package `internal/hook` (journal), package `cmd/rb-compound` (check); `harness-replay` (other story) reads the journal later.

Types:

```go
const DeniedFile = ".harness-denied.jsonl"

type RefusalSource string // SourceClassifier "classifier", SourceGuard "guard"
type RefusalLine struct {
    Date    string        // RFC 3339, UTC
    Source  RefusalSource
    Tool    string        // tool_name
    Command string        // tool_input.command, else tool_input as compact JSON
    Reason  string
} // JSON keys: date, source, tool, command, reason

type PermissionsInput struct {
    Template  string // the plugin's hooks/permissions.template.json
    ConfigDir string // $CLAUDE_CONFIG_DIR, else ~/.claude
    Project   string // worktree root, else the working directory
}
type PermissionReason string // MissingAllow "missing allow", MissingDeny "missing deny", ExtraPushAllow "extra allow"
type PermissionFailure struct {
    Reason PermissionReason
    Rule   string
    Source string // settings file holding the rule, ExtraPushAllow only
}
```

Interfaces and functions:

```go
// RefusalJournal appends to and reads the refusal journal of one worktree.
type RefusalJournal interface {
    // Append adds one line; no state file at the root: nothing written, nil.
    Append(line RefusalLine) error
    // Read returns the lines in file order; no file: empty. A malformed line: *FieldError "line <n>".
    Read() ([]RefusalLine, error)
}

// OpenJournal resolves the worktree root of dir; ErrNotRepository outside a repository.
OpenJournal(dir string) (RefusalJournal, error)

// CheckPermissions compares the union of the three settings files with the template; empty means conforming.
// Errors: the template unreadable or invalid, a settings file present but not valid JSON (named).
CheckPermissions(in PermissionsInput) ([]PermissionFailure, error)
(PermissionFailure) Line() string
```

Client code, in package `internal/hook`:

```go
journal, err := deps.Journal(ev.Cwd)
if err == nil {
    err = journal.Append(harness.RefusalLine{Date: now.UTC().Format(time.RFC3339),
        Source: harness.SourceClassifier, Tool: ev.ToolName, Command: commandOf(ev.ToolInput), Reason: ev.Reason})
}
```

`Event` gains `Reason` (`reason` of `PermissionDenied`).

### CLI API of package `cmd/rb-compound` (`rb-compound harness check permissions`) — modified

Client code: Nicolas, after copying the template; read-only.

```
rb-compound harness check permissions
    exit 0  conforming, stdout empty
    exit 1  one line per failure:
              missing allow <rule>
              missing deny <rule>
              extra allow <rule> (<settings file>)
    exit 5  invalid use, one stderr line: an argument, template not found or invalid,
            a settings file that is not valid JSON
```

Order: missing allow, missing deny (template order), then extra allow (user file, project file, local file, file order). The template is found under the plugin root: `CLAUDE_PLUGIN_ROOT`, else three levels above the executable, as `hook` finds `skills/`. `Project` is `git rev-parse --show-toplevel` of the working directory, else the working directory.

### Files of package `hooks` — modified

`hooks/hooks.json`: two entries added, the existing ones untouched.

```
PreToolUse        matcher "Bash|PowerShell"   command go/bin/rb-compound, args ["hook"], timeout 10
PermissionDenied  no matcher                  command go/bin/rb-compound, args ["hook"], timeout 10
```

`hooks/permissions.template.json` — new, the shape of a Claude Code settings file, so the same decoder reads template and settings and Nicolas merges it by hand:

```ts
type PermissionTemplate = { permissions: { allow: string[]; deny: string[] } }
```

Content:

- allow: `Bash(git status *)`, `Bash(git diff *)`, `Bash(git log *)`, `Bash(git show *)`, `Bash(git rev-parse *)`, `Bash(git fetch *)`, `Bash(git add *)`, `Bash(git commit *)`. No rule on `git push`.
- deny: `Bash(git push * develop)`, `Bash(git push * main)`, `Bash(git push * master)`, `Bash(git push *:develop)`, `Bash(git push *:main)`, `Bash(git push *:master)`, `Bash(git push --all*)`, `Bash(git push --mirror*)`.
- Each list then repeats its rules with `PowerShell(` in place of `Bash(`, same order: `PowerShell(git status *)` … `PowerShell(git push --mirror*)`.

The deny rules are a second net: a prefix or glob rule is bypassed by `-C` or `cd &&`; the hook is the guard.

## Technical Constraints

- Payloads, read in the installed Claude Code 2.1.332. `PreToolUse`: `permissionDecision: "deny"` with `permissionDecisionReason`, the form `outputOf` already writes. `PermissionDenied`: input `tool_name`, `tool_input`, `tool_use_id`, `reason` plus the common fields; it fires only when the auto mode classifier denies, never for a `PreToolUse` deny or a `permissions.deny` rule; its only output is `hookSpecificOutput.retry`; exit 0 output is not shown. Hence the guard journals its own refusals. The `PowerShell` tool (Windows) sends `tool_name` `PowerShell` and its command in `tool_input.command`, like `Bash`; its permission rules are written `PowerShell(<specifier>)`.
- The hook runs on every `Bash` and `PowerShell` call of every session with the plugin. A command without the text `push` exits before any process or file read.
- The reader is stdlib only, executes nothing, and uses string rules only: no `path/filepath`, `os` or `runtime` in `shell.go`. Paths use `/` and `\` alike, so the verdicts do not depend on the OS (AC-PERMISSIONGUARD-6). The only process is `git symbolic-ref --quiet --short HEAD`, for a target that is the current branch.
- Proof of AC-PERMISSIONGUARD-6, no CI (D23): a test of `package hook` fails when `shell.go` imports `path/filepath`, `os` or `runtime`; the table runs in `go test` on macOS, and on Windows at Nicolas's next run.
- Journal append: one `Write` of one line on a file opened `O_APPEND`, no lock; encoder with `SetEscapeHTML(false)`.
- Binaries in `go/bin` rebuilt with `go run ./cmd/build build` from `go/`.

## Requirements

Push guard:

- R-PERMISSIONGUARD-01: `rb-compound hook` on `PreToolUse` with `tool_name` `Bash` or `PowerShell` (D22) refuses, in the `permissionDecision: "deny"` form, a command that pushes a protected branch; a reason names the branch. Protected: develop, main, master, a fixed list (D19).
- R-PERMISSIONGUARD-02: The guard reads the state file of the worktree of `cwd`: outside a repository or no file, nothing; `finished`, nothing (D17); `pmf` in `presets`, nothing (D13); any other state, and a file `Read` refuses, the guard applies (D13). It reads neither `stopRight` nor the caller: sub-agents are bound too.
- R-PERMISSIONGUARD-03: A command without the text `push` exits 0, stdout empty, before the state file is opened.
- R-PERMISSIONGUARD-04: Each refusal of the guard appends a line `source: guard`, the event's `tool_name`, the command, the reason. A journal error leaves the refusal unchanged and writes one stderr line.

Command reader:

- R-PERMISSIONGUARD-21: A `Bash` command is read with POSIX shell rules, never executed. Segments split on `;`, `&&`, `||`, `|`, `&`, newline, `(`, `)`. Single quotes are literal; in double quotes `\` escapes `"`, `\`, `$` and the backtick; unquoted `\x` reads `x`; an unquoted `#` at a word start comments out the line.
- R-PERMISSIONGUARD-22: A word is literal unless it holds `$`, a backtick, or an unquoted `*`, `?`, `[` or leading `~`. The text of `$(…)`, backticks and `<(…)` is also read as a command. Heredoc lines (`<<`, `<<-`, quoted or not) up to their end word, and the word after `<<<`, are data.
- R-PERMISSIONGUARD-23: A segment whose first word is `cd` or `pushd` changes the directory of the following segments; with no literal argument, `-` or `~`, the directory becomes unknown. A word whose base name is `bash`, `sh`, `zsh` or `dash`, followed by an option word holding `c`, makes the next word a command read with POSIX rules and the current directory; `eval` makes its following words one command. Nesting deeper than 4 is unreadable.
- R-PERMISSIONGUARD-24: The git invocation starts at the first word of a segment whose base name (after the last `/` or `\`) is `git` or `git.exe`. Program names (`git`, the wrappers of R-PERMISSIONGUARD-23 and R-PERMISSIONGUARD-29) match case-insensitively, with or without `.exe`, in both dialects. Global options before the subcommand: `-C <dir>` (chained, relative to the previous), `-c <k=v>`, `--git-dir`, `--work-tree`, `--namespace`, `--config-env` take a value, alone or with `=`. A push is a literal subcommand `push`.
- R-PERMISSIONGUARD-25: Push arguments: `-o`, `--push-option`, `--repo`, `--receive-pack`, `--exec` take a value; `--` ends the options; the first positional is the remote, the rest are refspecs; `tag <name>` is a tag. Refspec: a leading `+` is dropped, a negative refspec (`^…`) is ignored; the destination is after the last `:`, else the source; `:<dst>` deletes `<dst>`; `HEAD` and `@` are the current branch; `refs/heads/` is stripped; another `refs/` prefix is not a branch.
- R-PERMISSIONGUARD-26: Refused: a destination in the protected list; `--all`, `--branches`, `--mirror`; `-d` or `--delete` of a protected branch; a destination holding `*`; a refspec that is not literal (D16); a push with no refspec, or `HEAD`, whose current branch is protected or cannot be read (unknown directory, detached HEAD, git error), or that carries `-c remote.*.push`, `-c push.default`, `--git-dir` or `--work-tree`. Passes: `--tags` with no refspec, tags, any other branch, `--force-with-lease` included.
- R-PERMISSIONGUARD-27: A command the reader cannot read (unclosed quote, substitution, heredoc, here-string or block, nesting) is refused when its text holds both `git`, in any case, and `push`, and passes otherwise.
- R-PERMISSIONGUARD-28: Directories: absolute when they start with `/`, `\` or a drive letter followed by `:` and a separator; a relative one is joined to the current directory with `/`. The current branch is `git -C <dir> symbolic-ref --quiet --short HEAD`, starting from the event's `cwd`.
- R-PERMISSIONGUARD-29: A `PowerShell` command is read with PowerShell rules (D22); R-PERMISSIONGUARD-24 to 28 apply unchanged. Single quotes are literal, `''` inside them reads `'`; outside single quotes the backtick escapes the next character and `\` is a plain character; `""` inside double quotes reads `"`. Segments split as in R-PERMISSIONGUARD-21 plus `{` and `}`, whose text is read as a command; a `&` that starts a segment is the call operator and is skipped. `#` at a word start comments out the line, `<#` … `#>` is a comment. `@'…'@` and `@"…"@` here-strings are one word. A word is literal unless it holds a `$` outside single quotes or starts with an unquoted `@`; `$(…)` is read as a command.
- R-PERMISSIONGUARD-30: In PowerShell, `cd`, `chdir`, `sl`, `Set-Location`, `pushd` and `Push-Location` change the directory as in R-PERMISSIONGUARD-23, their argument alone or after `-Path` or `-LiteralPath`. `powershell` or `pwsh` followed by a case-insensitive prefix of `-Command` makes its following words, joined by a space, one command read with PowerShell rules; `Invoke-Expression` and `iex` act as `eval`. Each wrapper switches the rules for the command it wraps: `bash -c` inside PowerShell reads POSIX, `pwsh -Command` inside Bash reads PowerShell.

Refusal journal:

- R-PERMISSIONGUARD-41: `rb-compound hook` on `PermissionDenied` appends `{date, source: "classifier", tool, command, reason}`, prints nothing, exits 0. It never changes the decision.
- R-PERMISSIONGUARD-42: The journal is `.harness-denied.jsonl` at the worktree root, one JSON object per line. `Append` writes nothing without a state file at the root (its validity is not read); the first write adds `/.harness-denied.jsonl` to `info/exclude` through `excludeFromGit`.
- R-PERMISSIONGUARD-43: `Read` returns the lines written, in order; a reader of the same file reads back the line just appended.

Template and check:

- R-PERMISSIONGUARD-61: `hooks/permissions.template.json` holds the allow and deny lists of the Boundaries, for `Bash` and `PowerShell`, no rule allowing `git push`.
- R-PERMISSIONGUARD-62: `CheckPermissions` reads the union of `<ConfigDir>/settings.json`, `<Project>/.claude/settings.json` and `<Project>/.claude/settings.local.json` (D18). An absent file or `permissions` key reads empty. It writes nothing.
- R-PERMISSIONGUARD-63: A template rule is present when the same string sits in the same list of one of the files; each absent rule is a `MissingAllow` or `MissingDeny`.
- R-PERMISSIONGUARD-64: An allow rule outside the template is `ExtraPushAllow` when it is `Bash` or `PowerShell` with no specifier or with `(*)`, or its specifier holds a word `git` followed later by a word `push` (case-insensitively for `PowerShell`), or it matches one of `git push`, `git push origin develop`, `git -C x push origin main`, `git -c k=v push origin master` (`*` is any text, a trailing `:*` is a prefix). One line per rule and file.
- R-PERMISSIONGUARD-65: `rb-compound harness check permissions` prints the lines and exits 1 when one exists, 0 otherwise, 5 on invalid use.

Wiring:

- R-PERMISSIONGUARD-81: `hooks/hooks.json` gains a `PreToolUse` entry with matcher `Bash|PowerShell` and a `PermissionDenied` entry with no matcher, both `rb-compound hook`, timeout 10.

## Acceptance Criteria

- AC-PERMISSIONGUARD-1 : Given une session ATW active avec fichier d'état, When un push vise une branche protégée sous n'importe quelle forme (`git -C <dir> push`, `git push origin HEAD:develop`, commande chaînée après `cd`, option `-c`), Then le hook refuse avec une raison qui nomme la branche et le Boss voit le refus ; When le Boss pousse la branche de feature, y compris avec `--force-with-lease`, Then le hook laisse passer
- AC-PERMISSIONGUARD-3 : Given aucun fichier d'état, un état `finished` ou un état avec `pmf` dans `presets`, When n'importe quelle commande est lancée, Then le refus de push ne s'applique pas et le hook sort sans bruit ; sans fichier d'état, le journal ne s'écrit pas non plus
- AC-PERMISSIONGUARD-4 : Given le classifieur du mode auto refuse une action, ou le garde refuse un push, When le refus survient, Then une ligne (date, source `classifier` ou `guard`, outil, commande, raison) est ajoutée à `.harness-denied.jsonl` (JSON lignes à la racine du worktree, à côté du fichier d'état, ignoré par git) sans modifier la décision, et un lecteur du même fichier relit la ligne écrite
- AC-PERMISSIONGUARD-5 : Given le plugin installé, When Nicolas lit `hooks/permissions.template.json`, Then il y trouve des règles `allow` et `deny` étroites, sans joker sur `git push`
- AC-PERMISSIONGUARD-8 : Given les réglages de Nicolas (union de `~/.claude/settings.json`, `.claude/settings.json` et `.claude/settings.local.json`), When il lance `rb-compound harness check permissions`, Then la commande, en lecture seule, liste une ligne par règle du modèle absente ou par règle `allow` sur `git push` absente du modèle (joker compris), et sort en 1 si une ligne existe, 0 sinon (D18)
- AC-PERMISSIONGUARD-6 : Given Windows, macOS et Linux, When la même table de commandes d'essai est rejouée (chemin à lettre de lecteur après `-C` compris), Then les verdicts sont identiques (binaire Go, sans shell, sans dépendance)
- AC-PERMISSIONGUARD-7 : Given les cas limites, When ils sont rejoués, Then un push de tag seul passe ; `--all` et `--mirror` sont refusés ; `+develop`, `feature:refs/heads/develop` et `:develop` (suppression) sont refusés ; `develop-2` et `feature/develop` ne sont pas confondues avec develop ; un push sans refspec ou `git push origin HEAD` depuis develop est refusé, le même depuis la branche de feature passe ; un push dont la cible n'est pas un nom littéral (variable, substitution) est refusé quelle que soit la branche courante, et un `git push` sans cible depuis une branche non protégée passe (D16) ; `bash -c "git push …"` est lu comme la commande qu'il enveloppe ; une commande illisible contenant `git push` est refusée


Edge cases to test:

- A sub-agent (codeman, fixman) pushing develop in ATW is refused.
- `git push --tags` from develop passes; `git push origin --delete develop` is refused, `--delete` of the feature branch passes.
- `git commit -m "$(cat <<'EOF' … git push origin develop … EOF)"` passes: the heredoc is data.
- `cd ../other && git push` refuses when `../other` is on develop.
- A state file that `Read` refuses applies the guard; a classifier refusal with that file present is journaled.
- `git push origin 'refs/heads/*:refs/heads/*'` is refused.
- `git -c remote.origin.push=HEAD:develop push` from the feature branch is refused.
- `git push` in a detached HEAD is refused.
- `git -C "C:\work\repo" push origin develop` and `git -C C:/work/repo push origin feature/x` give the same verdicts on every OS.
- `rb-compound harness tidy push` (branch-tidy) is not a git invocation and passes.
- PowerShell: `& "C:\Program Files\Git\cmd\git.exe" push origin develop`, `Set-Location ..\other; git push` with `..\other` on develop, and `pwsh -Command "git push origin develop"` are refused; `git push origin $branch` is refused; `git push origin feature/x` passes.
- PowerShell: ``git commit -m "release `"develop`""`` passes; `bash -c 'git push origin main'` sent through the `PowerShell` tool is refused.
- A guard refusal through the `PowerShell` tool is journaled with tool `PowerShell`.

## Dependencies

- Depends on: atw-state-file (`StateStore`, `presets`, `finished`), delivered; atw-stop-hook (`Run`, `outputOf`, `hooks.json`), delivered.
- branch-tidy, same batch, coded first: `tidy push` runs git from the harness process, not through the `Bash` or `PowerShell` tool, so the guard never reads it.
- Blocks: harness-replay (B13) reads `.harness-denied.jsonl` through `RefusalJournal.Read`.

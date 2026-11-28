---
lastUpdate: '2026-11-28'
feature: frontmatter-hook
infix: FRONTHOOK
status: IMPLEMENTED
statusDate: '2026-11-28'
commit: 'd98f339'
sources: '[story](./frontmatter-hook.story.md), [brainstorm](./frontmatter-hook.brainstorm.md), [epic](../frontmatter.epic.md), [frontmatter-go design](../frontmatter-go/frontmatter-go.design.md)'
---
# Design: the SessionStart hook in Go


## Goal

Subcommand `hook` of the executable `rb-compound` replaces `hooks/session-start.mjs` and `hooks/license.mjs`: same context, same reminder, same exit codes, standard library only. `hooks/hooks.json` names `go/bin/rb-compound hook` in exec form, then the two scripts and their Node tests leave the repository. Why: [story](./frontmatter-hook.story.md).

## Boundaries

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: the packages of module `go`, with their client code `hooks/hooks.json`.

  hooks/hooks.json [modified]
        │ CLI (exec form, `rb-compound hook`)
        ↓
  cmd/rb-compound [modified] ──library──→ internal/cli
        │ library                              ↑
        ↓                                      │ library
  internal/hook [new] ─────────────────────────┘
```

Dependencies go one way. `internal/hook` imports `internal/cli` for `cli.Stdio` only, never `internal/frontmatter`. Nothing imports `internal/hook` but `cmd/rb-compound`.

### CLI API of module `go`, subcommand `hook` — new

Client code: `hooks/hooks.json`, its single `SessionStart` handler, matcher `startup|clear|compact`:

```json
{ "type": "command",
  "command": "${CLAUDE_PLUGIN_ROOT}/go/bin/rb-compound",
  "args": ["hook"],
  "timeout": 10 }
```

On Windows the spawn resolves `rb-compound.exe` (frontmatter-go design, decision D31 of [decisions-and-questions.md](../decisions-and-questions.md)). One handler for every OS: no hook field or matcher selects by OS, and a second handler would fail on the other OSes at each session start. If the check on a Windows PC fails, the story reopens through `storyman update` (decided 2026-11-28).

- Invocation: `rb-compound hook`. Arguments after `hook` are ignored, as `session-start.mjs` ignores its own.
- Stdin: the `SessionStart` JSON. Read only once the context is built, never read when it is a terminal.
- Stdout, exit 0: one JSON line ended by LF, UTF-8 without BOM. `{"hookSpecificOutput":{"hookEventName":"SessionStart","additionalContext":"<header>\n<body>"}}`, or `{"systemMessage":"<text>","hookSpecificOutput":{…}}` when a reminder is drawn; `hookSpecificOutput` is the same in both. `<`, `>`, `&` are written as is.
- Header, unchanged, since `/rb-compound:start` looks for it: `rb-compound:compound-routine is loaded below; do not load it again with the Skill tool.`
- Reminder texts, byte for byte from `license.mjs`:
  - absent: `rb-compound is the free version, for noncommercial use. Commercial license: https://robusta.build`
  - refused: `rb-compound: the configured license number is refused (<reason words>). This is the free version, for noncommercial use. Commercial license: https://robusta.build`
  - reason words: prefix `it does not start with RBC`, length `wrong number of characters`, character `a character outside 0-9 and A-Z`, check `wrong check character`.
- Exit 1: one line on stderr, `rb-compound hook: <reason>`, nothing on stdout. Reasons:
  - `cannot read skills/compound-routine/SKILL.md: <error>`
  - `the front matter of skills/compound-routine/SKILL.md is never closed`
  - `context of <n> characters exceeds 10000; compound-routine loads by its description`
  - `cannot locate the plugin folder: <error>`, when `CLAUDE_PLUGIN_ROOT` is unset or empty and the executable's path is unknown.
- Writes no file, starts no process, makes no network call. The license number never reaches stdout or stderr.
- Exit codes 126 and 127 stay the entries' (frontmatter-go design).

### library API of package `internal/hook` in module `go` — new

Client code: `cmd/rb-compound`.

Types:

```go
// Env looks up one environment variable; ok is false when it is unset. os.LookupEnv satisfies it.
type Env func(key string) (value string, ok bool)

// Draw returns a number in [0, 1). rand.Float64 of math/rand/v2 satisfies it.
type Draw func() float64
```

Functions:

```go
// Run is the SessionStart hook: the JSON on stdio.Out and 0, or one line on stdio.Err,
// nothing on stdio.Out, and 1. executable locates the plugin folder when
// CLAUDE_PLUGIN_ROOT is unset or empty; os.Executable satisfies it.
func Run(stdio cli.Stdio, env Env, executable func() (string, error), draw Draw) int
```

Rules of `Run`:

- Plugin root: `CLAUDE_PLUGIN_ROOT` when set and non-empty; otherwise the executable's path, symlinks resolved, three levels up (`<root>/go/bin/<file>`). This root is both the folder read and the value written in place of `${CLAUDE_PLUGIN_ROOT}`. `session-start.mjs` reads next to itself; the two agree when Claude Code launches the hook, and differ only when the variable points elsewhere (decided 2026-11-28, story rule kept).
- Context: `<root>/skills/compound-routine/SKILL.md`, CRLF read as LF. Its header is removed only when the first line is exactly `---`, up to the next line exactly `---`; then the leading lines made of spaces and tabs only are removed. A BOM or a `--- ` first line keeps the header. Every `${CLAUDE_PLUGIN_ROOT}` of the body is replaced by the root; the context is the header line, LF, the body. Over 10000 runes, it is refused.
- Source: the `source` field of a JSON object on stdin. The reminder needs the string `startup`; anything else, an unreadable stdin or a terminal gives no reminder.
- Interactive: false when `CLAUDE_CODE_ENTRYPOINT` starts with `sdk-`, or `CI` is set, empty included, to anything but `0` or `false`, case ignored.
- License: `CLAUDE_PLUGIN_OPTION_LICENSE_NUMBER`, normalised (the characters JavaScript `\s` matches and the Unicode dashes `Pd` removed, then upper case). Unset or empty after normalisation: absent. Otherwise checked in this order, the first failure giving the reason: prefix `RBC`, length 19 runes, characters `0-9A-Z` after the prefix, check character (Luhn mod 36 over `0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ`, as `checkCharacter` in `license.mjs`). Else valid.
- Reminder: only for source `startup`, interactive, license absent or refused, and `draw() < 1/40`. `draw` is called only when every other condition holds.
- The reminder never fails: an error or a panic on its path gives no `systemMessage`, and leaves the exit code, stderr and `hookSpecificOutput` unchanged.
- No package state: two calls with the same inputs give the same output.

Client code, in `cmd/rb-compound/hook.go`:

```go
import (
	"math/rand/v2"
	"os"

	"github.com/robusta-build/rb-compound/go/internal/cli"
	"github.com/robusta-build/rb-compound/go/internal/hook"
)

func (hookCommand) Run(_ []string, stdio cli.Stdio) int {
	return hook.Run(stdio, os.LookupEnv, os.Executable, rand.Float64)
}
```

`cmd/rb-compound` registers `hookCommand{}` (`Name()` `"hook"`) in `commands()`, after the existing commands.

## Technical Constraints

- Go 1.23, standard library only (`encoding/json`, `unicode`, `unicode/utf8`, `math/rand/v2`, `os`, `io`, `path/filepath`, `strings`). `math/rand/v2` is seeded by the runtime.
- Whitespace: Go `unicode.IsSpace` is not JavaScript `\s`. It adds U+0085 and lacks U+FEFF. The normalisation uses the `\s` set explicitly: U+0009 to U+000D, U+0020, U+00A0, U+1680, U+2000 to U+200A, U+2028, U+2029, U+202F, U+205F, U+3000, U+FEFF. `Pd` is `unicode.Pd`.
- Upper case and length: Go `strings.ToUpper` maps one rune to one rune; JavaScript maps `ß` to `SS`. Lengths count runes, JavaScript counts UTF-16 units. A number made of ASCII letters, digits, spaces and dashes reads exactly as in Node; one holding `ß` or a ligature may not, accepted (no `golang.org/x/text`). The context cap counts runes (story).
- JSON: `json.Encoder` with `SetEscapeHTML(false)`; Go still escapes U+2028 and U+2029. A file with invalid UTF-8 gives U+FFFD in Go as in Node's `utf8` read. The parsed JSON equals Node's; the bytes may differ on those two characters only.
- Terminal: a stdin whose `Stat` reports `os.ModeCharDevice` is not read. The macOS and Linux console, `/dev/null`, the Windows console and `NUL` all report it; Node reads `/dev/null` as empty, same outcome.
- Launch: the `sh` entry `exec`s the target, so `os.Executable` is the target in `go/bin/`. The Windows launcher passes its `*os.File` stdin handle to the target, which keeps the terminal test valid behind it. Node resolves the symlinks of its main script; `filepath.EvalSymlinks` does the same.
- `SKILL.md` is read as bytes, BOM kept, as Node's `utf8` read keeps U+FEFF.
- Parallel batch: `frontmatter-bulker` also edits `commands()` in `cmd/rb-compound/main.go` and its registration test, and each B4 story rebuilds `go/bin/` and `fingerprint.txt`. The hook command lives in its own file; the registration test checks that `hook` is registered, not the whole list. The last story to land rebuilds `go/bin/` on the merged sources.

## Requirements

Launch:

- R-FRONTHOOK-01: `hooks/hooks.json` holds one `SessionStart` handler, matcher `startup|clear|compact`, in exec form: `command` `${CLAUDE_PLUGIN_ROOT}/go/bin/rb-compound`, `args` `["hook"]`, `timeout` 10; no `node`, no shell.
- R-FRONTHOOK-02: `cmd/rb-compound` registers `hook`, a `cli.Command` that calls `hook.Run` with `os.LookupEnv`, `os.Executable` and `rand.Float64`.
- R-FRONTHOOK-03: `go/bin/` is rebuilt and committed with the hook; `go run ./cmd/build check` exits 0 at submit.

Context:

- R-FRONTHOOK-21: The plugin root is `CLAUDE_PLUGIN_ROOT` when set and non-empty, else three levels above the executable, symlinks resolved.
- R-FRONTHOOK-22: The context is the header line, then the body of `<root>/skills/compound-routine/SKILL.md` read as LF, header removed by the rules of §Boundaries, leading blank lines removed, every `${CLAUDE_PLUGIN_ROOT}` replaced by the root.
- R-FRONTHOOK-23: A context over 10000 runes is refused.
- R-FRONTHOOK-24: Stdout carries one JSON line ended by LF, UTF-8 without BOM, `systemMessage` only when a reminder is drawn, HTML characters unescaped.

Reminder:

- R-FRONTHOOK-41: Stdin is read after the context is built, never when it is a terminal; an unreadable stdin reads as empty.
- R-FRONTHOOK-42: The reminder shows only for source `startup`, an interactive session, an absent or refused license, and a draw below 1/40.
- R-FRONTHOOK-43: A session is non-interactive when `CLAUDE_CODE_ENTRYPOINT` starts with `sdk-` or `CI` is set to anything but `0` or `false`, case ignored.
- R-FRONTHOOK-44: The license number is normalised with the JavaScript `\s` set and `Pd`, upper-cased, then refused for the first failing reason among prefix, length, character, check; unset or empty is absent.
- R-FRONTHOOK-45: The reminder texts are those of `license.mjs`, byte for byte; the license number is never printed.
- R-FRONTHOOK-46: An error or a panic on the reminder path gives no `systemMessage` and changes neither the exit code, nor stderr, nor `hookSpecificOutput`.

Failure:

- R-FRONTHOOK-61: An unreadable `SKILL.md`, an unclosed header, a context over the cap or an unknown plugin folder writes one line `rb-compound hook: <reason>` on stderr, nothing on stdout, exit 1; the reasons of §Boundaries name the file or the count.

Removal:

- R-FRONTHOOK-81: `hooks/session-start.mjs`, `hooks/license.mjs` and the three tests that run them are deleted: `license-key/tests/licensekey.test.mjs`, `license-key/tests/licensekey-sweep.test.sh`, `session-hook/tests/sessionhook-sweep.test.sh`, under `features/__done/compound-plugins-epic/`. The `plugin-publish` and `plugin-rollout` sweeps, which only read a path, stay.
- R-FRONTHOOK-82: README, `rb-compound.archi.md`, `go/README.md`, `go/go.archi.md` and the designs `session-hook` and `license-key` no longer cite the two scripts; other delivered documents stay as they are.

## Acceptance Criteria

- AC-FRONTHOOK-1 : Given une session qui démarre (`startup`, `clear` ou `compact`) sur un PC sans Node ni shell dans le chemin, When `hooks.json` lance le hook, Then c'est `go/bin/rb-compound hook` en forme exec et le contexte de session est celui de la version Node, comparé sur le JSON parsé et non sur les octets
- AC-FRONTHOOK-2 : Given `compound-routine` dont l'en-tête YAML est suivi d'un corps, When le hook construit le contexte, Then l'en-tête est retiré, `${CLAUDE_PLUGIN_ROOT}` est remplacé, et un contexte de plus de 10000 caractères est refusé avec un message qui le dit
- AC-FRONTHOOK-3 : Given une licence valide, absente ou refusée, une source de démarrage et un contexte interactif ou non, When le rappel est décidé, Then il n'apparaît que pour `startup`, en interactif, sans licence valide, au tirage ; le texte distingue absente et refusée en nommant la raison parmi quatre (préfixe, longueur, caractère, contrôle) ; un démarrage `startup` par le SDK ou avec `CI` autre que `0` ou `false` ne rappelle jamais
- AC-FRONTHOOK-4 : Given les cas limites métier, When ils sont rejoués, Then un `SKILL.md` introuvable ou dont l'en-tête n'est jamais fermé échoue avec un message qui nomme le fichier, code 1 ; un `SKILL.md` qui commence par un BOM, ou dont la première ligne est `--- ` avec une espace finale, garde son en-tête comme la version Node ; un stdin vide, non JSON ou sans `source`, ou un terminal sans stdin redirigé, ne provoque aucun rappel et n'attend pas ; un numéro de licence en minuscules, avec espaces ou tiret Unicode (demi-cadratin, espace insécable, BOM) est normalisé comme en Node ; `CLAUDE_PLUGIN_ROOT` défini et différent de l'exécutable fait lire le fichier sous cette racine, sinon la racine est déduite de l'exécutable ; des fins de ligne CRLF et un chemin de plugin avec espaces ou accents donnent le même contexte ; une erreur du rappel de licence n'empêche jamais le contexte
- AC-FRONTHOOK-5 : Given le hook migré, When le dépôt est cherché, Then `hooks/session-start.mjs`, `hooks/license.mjs` et leurs tests Node n'existent plus et aucun document vivant (README, archi, designs `session-hook` et `license-key`) ne les cite ; les stories livrées, brainstorms et décisions datées restent tels quels
- AC-FRONTHOOK-6 : Given des binaires commités plus anciens que les sources Go, When la story est soumise, Then `go run ./cmd/build check` échoue (code 3) et la story n'est pas soumise

Parity proof for AC-FRONTHOOK-1: before the scripts are deleted, the Node outputs of the fixture plugin folders below are captured into `go/internal/hook/testdata/` and compared as parsed JSON. The Node test cases of `licensekey.test.mjs` are carried over first.

Edge cases to test:

- `clear` and `compact` starts: context, never a reminder.
- `SKILL.md` starting with a BOM, or with `--- ` as first line: header kept.
- `SKILL.md` absent, or header never closed: exit 1, stderr names `skills/compound-routine/SKILL.md`, stdout empty.
- Context of exactly 10000 runes with accented letters: accepted; 10001: refused, the count in the message.
- The real `skills/compound-routine/SKILL.md`: under the cap.
- CRLF `SKILL.md`, and a plugin path with a space and an accent: same context as LF.
- `CLAUDE_PLUGIN_ROOT` pointing to another plugin folder: that `SKILL.md` is read and that path is written; unset or empty: the folder three levels above the executable.
- A body holding `<`, `>`, `&`: parsed JSON equal to Node's.
- Stdin empty, not JSON, a JSON array, an object without `source`, `source` not a string: no reminder.
- Stdin a terminal: the hook ends without waiting.
- License in lower case, with spaces, an en dash, a non-breaking space or a BOM: normalised, valid, no reminder.
- One refused number per reason (prefix, length, character, check): the text names that reason.
- Absent license: the absent text, not the refused one.
- `CLAUDE_CODE_ENTRYPOINT` starting with `sdk-`, `CI=true`, `CI` set empty: no reminder; `CI=0`, `CI=FALSE`: interactive.
- Draw equal to 1/40: no reminder; just below: reminder.
- A panic on the reminder path: exit 0, stderr empty, `hookSpecificOutput` unchanged.

## Dependencies

- Depends on: `frontmatter-go` (landed): executable, entries, `cmd/build`.
- Parallel with `frontmatter-bulker` and `frontmatter-migrate` (B4): shared files listed in §Technical Constraints, no shared package.
- README §Compatibility keeps Node 20.11+ for `bulker` until `frontmatter-bulker` lands.

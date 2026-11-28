# Design: the Go foundation of the plugin

**Last update:** 2026-11-28
**Feature:** frontmatter-go
**Infix:** GOFOUNDATION
**Status:** APPROVED (2026-11-28 — validated by boss atw)
**Sources:** [story](./frontmatter-go.story.md), [brainstorm](./frontmatter-go.brainstorm.md), [epic](../frontmatter.epic.md)

## Goal

One Go module `go/` builds, from macOS, five executables plus a Windows launcher into `go/bin/`, all committed. A hook or a skill names one entry file; the entry picks the executable of the declared OS and architecture. A `check` command compares the committed fingerprint with the sources. The only subcommand of this story is `version`. Why: [story](./frontmatter-go.story.md).

## Boundaries

Launch facts, read in the Claude Code hooks reference (exec form, path placeholders) and the plugins reference (environment variables, `bin/`), 2026-11-28:

- A command hook runs in exec form when `args` is set: `command` is spawned directly, no shell, each `args` element one argument.
- `command` and `args` substitute only `${CLAUDE_PLUGIN_ROOT}`, `${CLAUDE_PLUGIN_DATA}`, `${CLAUDE_PROJECT_DIR}` and `${user_config.*}`. No field or matcher selects a handler by OS or architecture, and no placeholder carries them.
- A top-level `bin/` is put on the Bash tool `PATH`, and claude.ai and Cowork refuse to install a plugin that has one. The outputs therefore live in `go/bin/`, not `bin/`.

The per-OS launcher of the story applies: one exec-form handler names `go/bin/rb-compound` on every OS. On macOS and Linux that file is a POSIX `sh` script started by the kernel through its shebang, not Claude Code's shell form; on Windows the spawn resolves `rb-compound.exe`, a Go launcher. Decided 2026-11-28, since a Mach-O file and an ELF file cannot share one path.

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: the plugin.

  package `hooks`                    skills `*-method`
  [later: frontmatter-hook]          [later stories]
        │ CLI (exec form)                  │ CLI (Bash or PowerShell tool)
        ↓                                  ↓
  module `go` [new], entry files `go/bin/rb-compound` and `go/bin/rb-compound.exe`
```

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: the packages of module `go`.

  cmd/rb-compound [new]    cmd/launch [new]    cmd/build [new]
        │ library                │ library          │ library
        ↓                        ↓                  │
  internal/cli [new]       internal/platform [new] ←┘
```

Module `go`: `go/go.mod`, module path `github.com/robusta-build/rb-compound/go`, `go 1.23`, `toolchain go1.23.2`, standard library only. Later packages `internal/frontmatter`, `internal/hook` and `internal/bulker` live in this module ([epic](../frontmatter.epic.md), decision 2026-11-28).

### CLI API of module `go`, entry files — new

Client code: `hooks/hooks.json` (from `frontmatter-hook` on), the `*-method` skills (later stories). This story leaves `hooks/hooks.json` unchanged: `frontmatter-hook` writes the first live handler.

Hook handler, exec form, no `shell`, no `onFailure`:

```json
{ "type": "command",
  "command": "${CLAUDE_PLUGIN_ROOT}/go/bin/rb-compound",
  "args": ["<subcommand>", "<arg>…"],
  "timeout": 10 }
```

Skill text: `${CLAUDE_PLUGIN_ROOT}/go/bin/rb-compound <subcommand>` on macOS and Linux, `${CLAUDE_PLUGIN_ROOT}/go/bin/rb-compound.exe <subcommand>` on Windows.

- `go/bin/rb-compound`: POSIX `sh` script, `#!/bin/sh`, LF, mode 100755, started by the kernel. Reads `uname -s` and `uname -m`, `exec`s the target with `"$@"`.
- `go/bin/rb-compound.exe`: Go launcher built `windows/amd64` (native on x64, emulated on ARM64). On Windows the spawn resolves `rb-compound` to `rb-compound.exe`, since libuv tries `.com` then `.exe` for a name without a dot. Reads `PROCESSOR_ARCHITECTURE`. It starts the target with the same args, stdin, stdout, stderr, environment and working directory, and exits with the target's code.
- Selection: declared OS and architecture to target, normalised by `platform.Select`: `Darwin`/`darwin` + `x86_64` or `arm64`; `Linux`/`linux` + `x86_64`; Windows + `AMD64` or `ARM64`. Anything else has no target.
- Targets are located from the entry's own path, never from the working directory or `PATH`.
- Exit codes of the entries: the target's code when it runs; 127 no target for the platform, stderr `rb-compound: no executable for <os>/<arch>`; 126 target present without execute permission, stderr `rb-compound: <file>: execute permission missing`. An entry never exits 2.

### CLI API of module `go`, executable `rb-compound-<os>-<arch>` — new

Client code: the entry files only.

- Invocation: `rb-compound-<os>-<arch>[.exe] <subcommand> [args]`, working directory unchanged.
- `version`: stdout one line `rb-compound <os>/<arch> <12 first hex of the sources fingerprint>`, exit 0. Reads no stdin, writes no file.
- No subcommand or unknown subcommand: stderr usage listing the subcommands, exit 1.
- Exit codes, on the model of `bulker`: 0 success; 1 usage; 2 safety refusal, 3 preflight or conflict, 4 I/O failure, all three reserved for later subcommands with the meaning `bulker` gives them; 126 and 127 belong to the entries.

### library API of package `internal/cli` in module `go` — new

Client code: `cmd/rb-compound`; later the packages of `hook`, `bulker`, `frontmatter`.

```go
type Stdio struct {
	In       io.Reader
	Out, Err io.Writer
}

type Command interface {
	Name() string
	// Run returns the process exit code; it never calls os.Exit.
	Run(args []string, stdio Stdio) int
}

// Dispatch runs the command named by args[0]; usage on stderr and 1 when absent or unknown.
func Dispatch(commands []Command, args []string, stdio Stdio) int
```

Client code, in `cmd/rb-compound`:

```go
import "github.com/robusta-build/rb-compound/go/internal/cli"

stdio := cli.Stdio{In: os.Stdin, Out: os.Stdout, Err: os.Stderr}
os.Exit(cli.Dispatch([]cli.Command{versionCommand{}}, os.Args[1:], stdio))
```

### library API of package `internal/platform` in module `go` — new

Client code: `cmd/launch`, `cmd/build`.

```go
type Platform struct {
	OS   string // GOOS value
	Arch string // GOARCH value
}

// Targets returns the five platforms, in build order.
func Targets() []Platform
// Select normalises a declared OS and architecture (uname or PROCESSOR_ARCHITECTURE spelling);
// the error names both as declared when no target matches.
func Select(os, arch string) (Platform, error)
// FileName is "rb-compound-<os>-<arch>", with ".exe" on windows.
func (p Platform) FileName() string
```

Client code, in `cmd/launch`:

```go
import "github.com/robusta-build/rb-compound/go/internal/platform"

p, err := platform.Select("windows", os.Getenv("PROCESSOR_ARCHITECTURE"))
if err != nil {
	fmt.Fprintln(os.Stderr, "rb-compound:", err)
	os.Exit(127)
}
target := filepath.Join(filepath.Dir(self), p.FileName())
```

### CLI API of the build tooling `cmd/build` in module `go` — new

Client code: Nicolas, from `go/`; nothing at run time.

- `go run ./cmd/build build`: computes the sources fingerprint, builds the five targets and `rb-compound.exe` with `CGO_ENABLED=0`, `-trimpath`, `-buildvcs=false`, `-ldflags "-s -w -buildid= -X main.sources=<fingerprint>"`. It copies `cmd/launch/rb-compound.sh` to `bin/rb-compound` and writes `bin/fingerprint.txt` last. Stdout one line per file written. Exit 0; 1 usage; 4 compile or write failure, stderr naming the target. A failure never writes `bin/fingerprint.txt`.
- `go run ./cmd/build check`: reads `go/bin/fingerprint.txt` and the files of `go/bin/` from `HEAD` through `git show`, recomputes the sources fingerprint from the working tree. Exit 0 in sync; 3 out of sync, stdout one line per difference (`sources: committed <hex>, working tree <hex>`, `<file>: committed <hex>, recorded <hex>`, `fingerprint.txt: absent in HEAD`); 1 usage or not inside the repository; 4 git or read failure.
- `fingerprint.txt`: one line per entry, `<sha256 hex>  <name>`. Names: `sources`, then the seven files of `go/bin/` other than itself.
- Sources fingerprint: SHA-256 over the sorted list of `<path relative to go/> <sha256 of content>` for every tracked or untracked non-ignored file under `go/`, except `bin/`, `*_test.go`, `testdata/` and `*.md`.

Rules: dependencies go one way, hooks and skills to the entries, the entries to the targets. Nothing at run time calls `cmd/build`. No package of module `go` imports another module.

## Technical Constraints

- Go 1.23, pinned by `toolchain go1.23.2` in `go.mod`, the host's version. The pinned toolchain plus the flags above give byte-identical outputs: measured on the host for the five targets, two builds, same SHA-256.
- Static linking: Linux is fully static. Go on macOS always links `libSystem` (measured with `otool -L`), on Windows the system DLLs, even with `CGO_ENABLED=0`. Both are present on every machine, which AC-GOFOUNDATION-1 allows.
- `darwin/arm64`: the Go linker signs ad hoc, which Apple Silicon requires; no other signing (story).
- Windows has no `exec`: the launcher stays alive while the target runs, and both `.exe` files are locked meanwhile. A marketplace update installs each plugin version in its own directory and removes the old one 14 days later, so it never replaces a running file. A plugin run from a git checkout can hit the lock: documented, not solved (story).
- Windows ARM64: the `amd64` launcher runs emulated and selects from the `PROCESSOR_ARCHITECTURE` it sees. When it declares `AMD64`, the `amd64` target runs (AC-GOFOUNDATION-6).
- The `.exe` resolution of an extensionless exec-form `command` is libuv behaviour (`src/win/process.c`, `path_search_walk_ext`), undocumented by Claude Code. Its first real test is the migration on the work PC (story).
- `SessionStart`: exit 2 does not block and every other non-zero code is a non-blocking error, so a failing entry never blocks a session. Its plain stdout becomes context for Claude.
- A launcher without execute permission is reported by Claude Code's spawn error, not by our code. The entries check the permission of the target only.
- Repository weight: about 1.5 MB per stripped file for a minimal program, so a rebuild commit adds about 9 MB. It happens only when the fingerprint changes.
- `.gitattributes`: `go/** text eol=lf`, then `go/bin/** binary`, then `go/bin/rb-compound text eol=lf`. A CRLF checkout must change neither the fingerprint nor the shebang.

## Requirements

Build:

- R-GOFOUNDATION-01: Module `go` holds every Go source of the plugin, standard library only, toolchain pinned.
- R-GOFOUNDATION-02: `build` produces, in `go/bin/`, `rb-compound-darwin-amd64`, `rb-compound-darwin-arm64`, `rb-compound-linux-amd64`, `rb-compound-windows-amd64.exe`, `rb-compound-windows-arm64.exe`, `rb-compound.exe` and `rb-compound`, mode 0755, with the flags of §Boundaries written only in `cmd/build`.
- R-GOFOUNDATION-03: Two builds of the same sources with the pinned toolchain give the same bytes; a build over unchanged sources leaves `git status` clean.
- R-GOFOUNDATION-04: `bin/fingerprint.txt` is written last, only after every file of `go/bin/` was written.

Launch:

- R-GOFOUNDATION-21: A hook names `${CLAUDE_PLUGIN_ROOT}/go/bin/rb-compound` in exec form; a skill names the same path, with `.exe` on Windows.
- R-GOFOUNDATION-22: The entry selects the target from the declared OS and architecture through the table of §Boundaries, and locates it next to itself.
- R-GOFOUNDATION-23: No target for the platform: exit 127, stderr naming the OS and the architecture as declared.
- R-GOFOUNDATION-24: Target without execute permission: exit 126, stderr naming the file and the missing execute permission.
- R-GOFOUNDATION-25: An entry never exits 2, never needs elevation, never reads `PATH` to find its target.
- R-GOFOUNDATION-26: The Windows launcher passes args, stdio, environment and working directory to the target and returns its exit code.

Executable:

- R-GOFOUNDATION-41: Subcommands are `cli.Command` values dispatched by `cli.Dispatch`; this story registers `version` only.
- R-GOFOUNDATION-42: `version` prints one line with OS, architecture and fingerprint prefix, exit 0.
- R-GOFOUNDATION-43: A missing or unknown subcommand prints the usage on stderr, exit 1.

Check:

- R-GOFOUNDATION-61: `check` compares the sources fingerprint of the working tree with the one recorded in `HEAD`, and each file of `go/bin/` in `HEAD` with its recorded hash.
- R-GOFOUNDATION-62: `check` exits 3 and lists each difference when sources changed without a rebuild, when a rebuild is not committed, or when `fingerprint.txt` is absent from `HEAD`.
- R-GOFOUNDATION-63: `check` runs by hand at the submit step of a story whose commits touch `go/`; no git hook, no CI.

## Acceptance Criteria

- AC-GOFOUNDATION-1 : Given les sources du module Go, When on lance la construction sur macOS, Then un exécutable sans cgo et sans bibliothèque au-delà de celles de l'OS lui-même est produit pour chacune des cinq plateformes, au bon format pour son OS et son architecture, sans dépendance à l'installation de Go sur la machine qui l'exécute
- AC-GOFOUNDATION-2 : Given les exécutables construits et commités, When un clone neuf est lancé sur le même Mac, sans `go`, `node` ni `python` dans le `PATH`, Then le programme est lançable ; ce clone sans outils remplace l'autre poste, qui n'est pas exécuté ici
- AC-GOFOUNDATION-3 : Given une plateforme parmi les cinq, définie par son OS et son architecture, When `hooks.json` ou un skill choisit le programme, Then c'est l'exécutable de cette plateforme qui est désigné, sans shell (ni forme shell, ni Git Bash, ni PowerShell), sans élévation de droits, depuis le dossier du plugin ; ce choix est vérifié pour les cinq plateformes sans exécuter les fichiers
- AC-GOFOUNDATION-4 : Given la plateforme de la machine (macOS Intel), When le programme minimal est lancé par le même chemin que celui d'un hook, Then il répond avec succès par une ligne et un code de sortie 0 ; c'est la seule plateforme exécutée
- AC-GOFOUNDATION-5 : Given des sources modifiées sans reconstruction, ou des binaires reconstruits mais non commités, When le contrôle est lancé à la main par l'étape submit de la routine, Then l'écart entre les sources et les binaires commités est signalé ; ni hook git ni CI, et l'empreinte est lue dans les fichiers commités, pas dans l'arbre de travail
- AC-GOFOUNDATION-6 : Given les cas limites métier, When ils sont rejoués, Then une plateforme sans exécutable correspondant échoue avec un message qui nomme l'OS et l'architecture ; un exécutable sans droit d'exécution échoue avec un message qui nomme le fichier et la permission manquante ; un chemin de plugin contenant des espaces ou des accents se lance ; Windows sans Git Bash se lance ; Windows ARM qui émule x64 et déclare `amd64` lance le programme de l'architecture déclarée ; deux reconstructions des mêmes sources donnent les mêmes octets, ou le contrôle ne dépend pas de ces octets ; un hook en échec ne bloque jamais le démarrage d'une session

AC-GOFOUNDATION-3 and the Windows cases of AC-GOFOUNDATION-6 are proved by the selection, never by running a foreign file: `platform.Select` and the `sh` entry, each replayed for the five platforms against `platform.Targets()`, with stub targets and a stubbed `uname`. AC-GOFOUNDATION-4 replays the hook handler outside Claude Code: the entry spawned directly with `["version"]`, no shell, from a clone whose path holds a space and an accent.

Edge cases to test:

- Linux on `aarch64`: exit 127, the message names `linux` and `aarch64`.
- `PROCESSOR_ARCHITECTURE=AMD64` on a Windows ARM machine: the `windows-amd64` target is selected.
- Target present without execute permission: exit 126, the message names the file.
- Plugin path with a space and an accent: `version` answers, exit 0.
- Sources modified, `build` not run: `check` exits 3.
- `build` run and its outputs not committed: `check` exits 3 even though the working tree is in sync.
- Two `build` runs on the same sources: same bytes for all seven files.

## Dependencies

- Depends on: `frontmatter-schema` (delivered).
- Blocks: `frontmatter-parser`, `frontmatter-hook`, `frontmatter-bulker`, `frontmatter-migrate`.

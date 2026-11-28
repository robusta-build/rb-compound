# Architecture: go

**Last updated:** 2026-11-28
**Kind:** module

## Parent

- [rb-compound](../rb-compound.archi.md)

## Overview

The Go sources of the plugin executable `rb-compound` (module `github.com/robusta-build/rb-compound/go`, Go 1.23, no cgo), its build tooling and its committed binaries for five platforms. It registers the subcommands `version` and `frontmatter`; `frontmatter` has no command yet. No hook, skill or agent calls it yet. It is not a library: nothing imports it.

## Apps, modules, packages

- package `cmd/rb-compound` — the executable; registers `version`, which prints `rb-compound <os>/<arch> <sources prefix>`, and `frontmatter`, which prints its usage
- package `cmd/launch` — the Windows entry `rb-compound.exe`; starts the executable of the declared architecture next to itself
- package `cmd/build` — maintainer tooling, `build` and `check`; nothing calls it at run time
- package `internal/cli` — subcommand dispatch
- package `internal/frontmatter` — reads and writes the YAML frontmatter of a text, never a file
- package `internal/platform` — the five platforms and the choice of one from a declared OS and architecture
- `cmd/launch/rb-compound.sh` — the macOS and Linux entry, a `/bin/sh` script, copied to `bin/rb-compound`
- `bin/` — the five executables, the two entries and `fingerprint.txt`, committed

## Diagram

```
  cmd/build ───────────→ internal/platform ←──────────── cmd/launch
  (writes bin/)                 ↑
                                │
  cmd/rb-compound ──→ internal/cli
  (imports no codec yet)   internal/frontmatter ──→ go.yaml.in/yaml/v3
```

## Boundaries

### CLI API of module `go`

Client code: a Claude Code user, later hooks and skills of the plugin.

```
go/bin/rb-compound <subcommand>         macOS, Linux
go/bin/rb-compound.exe <subcommand>     Windows
rb-compound version
rb-compound frontmatter
cd go && go run ./cmd/build build | check
```

- `version` prints one line and exits 0. `frontmatter`, with or without arguments, prints its usage on stderr and exits 1. A missing or unknown subcommand prints the usage on stderr, exit 1.
- An entry exits 127 when no executable exists for the platform, 126 when the target lacks the execute permission; it never exits 2.
- `build` compiles the five executables, then writes `bin/fingerprint.txt` last. `check` compares the sources fingerprint of the working tree with the one at HEAD, exit 0 when equal, 3 with the differences listed otherwise.

### library API of package `internal/cli`

Client code: `cmd/rb-compound`.

```go
type Stdio struct { In io.Reader; Out, Err io.Writer }
type Command interface { Name() string; Run(args []string, stdio Stdio) int }
Dispatch(commands []Command, args []string, stdio Stdio) int
```

### library API of package `internal/platform`

Client code: `cmd/launch`, `cmd/build`.

```go
type Platform struct { OS, Arch string }
Targets() []Platform
Select(os, arch string) (Platform, error)
(Platform) FileName() string
```

### library API of package `internal/frontmatter`

Client code: none yet; `cmd/rb-compound` will call it.

```go
type Entry struct { Key, Value, Raw string }
type Meta []Entry
type Document struct { Meta Meta; Body string }
type Repair struct { Line int; Text string; Kind RepairKind }
type LineError struct { Line int; Text string; Reason Reason }
Parse(text string) (Document, []Repair, error)
Stringify(doc Document) (string, error)
Keys() []string
(Meta) Get(key string) (string, bool)
(Meta) Set(key, value string) Meta
(Meta) Delete(drop ...string) Meta
```

## Dependencies

- Depends on: the Go standard library and `go.yaml.in/yaml/v3` v3.0.6, imported by `internal/frontmatter` only; Go 1.23.2 toolchain to build.
- Used by: package `hooks` and the skills of app `rb-compound`, not yet.

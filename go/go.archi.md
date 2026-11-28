# Architecture: go

**Last updated:** 2026-11-28
**Kind:** module

## Parent

- [rb-compound](../rb-compound.archi.md)

## Overview

The Go sources of the plugin executable `rb-compound` (module `github.com/robusta-build/rb-compound/go`, Go 1.23, no cgo), its build tooling and its committed binaries for five platforms. It registers the subcommand `version` only. No hook, skill or agent calls it yet. It is not a library: nothing imports it.

## Apps, modules, packages

- package `cmd/rb-compound` — the executable; registers `version`, which prints `rb-compound <os>/<arch> <sources prefix>`
- package `cmd/launch` — the Windows entry `rb-compound.exe`; starts the executable of the declared architecture next to itself
- package `cmd/build` — maintainer tooling, `build` and `check`; nothing calls it at run time
- package `internal/cli` — subcommand dispatch
- package `internal/platform` — the five platforms and the choice of one from a declared OS and architecture
- `cmd/launch/rb-compound.sh` — the macOS and Linux entry, a `/bin/sh` script, copied to `bin/rb-compound`
- `bin/` — the five executables, the two entries and `fingerprint.txt`, committed

## Diagram

```
  cmd/build ───────────→ internal/platform ←──────────── cmd/launch
  (writes bin/)                 ↑
                                │
  cmd/rb-compound ──→ internal/cli
```

## Boundaries

### CLI API of module `go`

Client code: a Claude Code user, later hooks and skills of the plugin.

```
go/bin/rb-compound <subcommand>         macOS, Linux
go/bin/rb-compound.exe <subcommand>     Windows
rb-compound version
cd go && go run ./cmd/build build | check
```

- `version` prints one line and exits 0. A missing or unknown subcommand prints the usage on stderr, exit 1.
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

## Dependencies

- Depends on: the Go standard library only; Go 1.23.2 toolchain to build.
- Used by: package `hooks` and the skills of app `rb-compound`, not yet.

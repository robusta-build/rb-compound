# Go sources

The plugin executable `rb-compound`, written in Go. Module `github.com/robusta-build/rb-compound/go`, Go 1.23, no cgo, one dependency: `go.yaml.in/yaml/v3`.

## Sources

- `cmd/rb-compound/`: the executable. Subcommand `version` prints `rb-compound <os>/<arch> <sources prefix>` and exits 0. Subcommand `frontmatter`: `migrate` and `check`, see `skills/compound-routine/references/frontmatter.md`. Subcommand `bulker`: gathers and resolves the Open Questions & Gaps of an epic, see `internal/bulker/README.md`. Subcommand `harness`: reads and writes the state file of an ATW run, see `internal/harness/README.md`.
- `cmd/launch/`: the Windows entry, `rb-compound.exe`. It starts the executable of the declared architecture next to itself.
- `cmd/launch/rb-compound.sh`: the macOS and Linux entry, a `/bin/sh` script. It starts the executable of `uname` architecture.
- `cmd/build/`: build tooling, `build` and `check`. Maintainer only, nothing calls it at run time.
- `internal/bulker/`: the subcommand `bulker`, the bulk round trip, see its README.
- `internal/cli/`: subcommand dispatch.
- `internal/hook/`: the subcommand `hook`, the SessionStart hook of `hooks/hooks.json`: the routine context, the license reminder, the JSON output.
- `internal/frontmatter/`: the YAML frontmatter of a text, never a file: the read, the schema per kind, the migration of one text and the check of one text. A read is strict YAML first, then a line-by-line `key: value` repair; a structured value is an error naming its line.
- `internal/frontmattercmd/`: the subcommand `frontmatter`, the walk of a project and the writes to disk.
- `internal/harness/`: the stop motives, the decision register of an epic read by `ReadRegister` from `decisions-and-questions.md` (a new-format line must match whole and is reported with its line number; a legacy line is kept as is), and the state file `.harness-state.json`, see its README.
- `internal/platform/`: the five platforms, and the choice of one from an OS and an architecture.

## Binaries

`go/bin/`, committed:

- `rb-compound-darwin-amd64`, `rb-compound-darwin-arm64`, `rb-compound-linux-amd64`, `rb-compound-windows-amd64.exe`, `rb-compound-windows-arm64.exe`: the five executables.
- `rb-compound`: the macOS and Linux entry, a copy of `cmd/launch/rb-compound.sh`. It needs the execute permission.
- `rb-compound.exe`: the Windows entry.
- `fingerprint.txt`: the fingerprint of the sources and the hash of each file of `bin/`.

## Build

Needs Go. From `go/`:

```
go run ./cmd/build build
go run ./cmd/build check
```

- `build` compiles the five executables with `CGO_ENABLED=0`, `-trimpath` and stripped symbols, then writes `fingerprint.txt` last.
- `check` recomputes the fingerprint of the working-tree sources and compares it with the one in `fingerprint.txt` at HEAD. It exits 0 when they match.

Rebuild and commit `bin/` only when the sources change.

## Launch

From the plugin folder, without a shell:

- macOS and Linux: `go/bin/rb-compound <subcommand>`.
- Windows: `go/bin/rb-compound.exe <subcommand>`.

The executable is not signed. A Windows policy that blocks unsigned `.exe` files blocks these launchers too.

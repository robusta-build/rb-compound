# Architecture: frontmatter

**Last updated:** 2026-11-29
**Kind:** package

## Parent

- [go](../../go.archi.md)

## Overview

Reads and writes the YAML frontmatter of a document text, never a file. It holds the 12 known keys, the schema of the five document kinds (`epic`, `story`, `design`, `brainstorm`, `fix`), the migration of the bold header markers into the frontmatter and the check of a text. The key `resolved` (a story's date of the last resolve) is read under its legacy name `reintegration` too; `lastUpdate` is no key: it is an unknown key like any third-party key, read without error, reported by the check as a warning (exit 0) and kept byte for byte. The header markers `Dernière mise à jour`, `Last update` and the brainstorm `Date` map to no key: `migrate` removes their line. It imports no package of the module and opens no file: the walk, the file reads and the writes belong to `internal/frontmattercmd`.

## Apps, modules, packages

- file `frontmatter.go` — `Entry`, `Meta`, `Document`, `Repair`, `Reason`, `LineError`, `Keys`, `Parse`
- file `read.go` — the tolerant block reader, on `go.yaml.in/yaml/v3`
- file `write.go` — `Stringify`, keys in schema order, quoting, unknown keys kept as written
- file `schema.go` — `DocKind`, `KindOf`, `KeyPresence`, `Statuses`, `Validate`
- file `marker.go` — `ReadMarker`, a bold marker line read as keys
- file `migrate.go` — `Migrate`, `Check`, `Finding`, `Conflict`, `MarkerLine`, `Migration`

## Diagram

```
  internal/frontmattercmd ──┐
                            ├──→ internal/frontmatter ──→ go.yaml.in/yaml/v3
  internal/bulker ──────────┘
```

## Boundaries

### library API of package `internal/frontmatter`

Client code: `internal/frontmattercmd`, `internal/bulker`.

```go
type Entry struct { Key, Value, Raw string }
type Meta []Entry
type Document struct { Meta Meta; Body string }
type Repair struct { Line int; Text string; Kind RepairKind }
type LineError struct { Line int; Text string; Reason Reason }
Parse(text string) (Document, []Repair, error)
Stringify(doc Document) (string, error)
Keys() []string
Aliases(key string) []string
(Meta) Get(key string) (string, bool)
(Meta) Lookup(key string) (string, bool)
(Meta) Set(key, value string) Meta
(Meta) Delete(drop ...string) Meta
type DocKind string
type Finding struct { File string; Line int; Severity Severity; Reason Reason; Key string }
type Conflict struct { Line int; Key, Frontmatter, Marker string }
type Migration struct { Text string; Changed bool; Conflicts []Conflict; Repeated []MarkerLine; Repairs []Repair }
KindOf(name string) (DocKind, bool)
ReadMarker(kind DocKind, line string) (Meta, string, bool)
Migrate(kind DocKind, text string) (Migration, error)
Check(kind DocKind, file, text string) []Finding
Validate(kind DocKind, key, value string) (Reason, bool)
KeyPresence(kind DocKind, key, status string) Presence
Statuses(kind DocKind) (written, legacy []string)   // epic: cancelled only; brainstorm: none
```

## Dependencies

- Depends on: the Go standard library, `go.yaml.in/yaml/v3`.
- Used by: `internal/frontmattercmd`, `internal/bulker`.

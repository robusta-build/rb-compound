---
lastUpdate: '2026-11-28'
infix: FRONTBULKER
---
# Brainstorm : frontmatter-bulker

**Participants :** bsman (autonomous)
**Source :** features/frontmatter/frontmatter-bulker/frontmatter-bulker.story.md

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Decision (autonomous):** for review.

---

## Acceptance Criteria challenge

Verdict per AC of the story.

- AC-FRONTBULKER-1 (parity): testable, business language. Insufficient as written: "same bulk byte for byte" holds only for the same date and the same documents, and the sentence names documents with a frontmatter only. The corpus in `bulker/test/fixtures/corpus/` holds documents with bold markers only. Parity must be proved on both kinds.
- AC-FRONTBULKER-2 (bold markers, mixed epics, both present): testable. Missing the case where frontmatter `infix` and the keys of the entries disagree.
- AC-FRONTBULKER-3 (resolve): testable, good (idempotence is observable). Silent on a bulk written by the TypeScript version and resolved by the Go one.
- AC-FRONTBULKER-4 (options and exit codes): testable. "Comme avant" is vague for `--version`: the output string is not stated.
- AC-FRONTBULKER-5 (launch, no TypeScript left): testable by a repository search plus one real round trip through the skill. Mixes a behaviour (the agent calls the Go entry) and a repository state (no `.mjs`, no `package.json`); acceptable, both are checkable.
- AC-FRONTBULKER-6 (edge cases): five cases in one AC; testable one by one. "Un frontmatter illisible ne fait pas échouer le document" matches OQ-FRONTBULKER-1 (signed lgtm by storyman), so the AC and the entry agree; the warning in the report is not in the AC.

Business edge cases proposed to storyman:

- Proposed to storyman: Given an epic bulk written by the TypeScript version, When the Go `bulker resolve` runs, Then the Resolutions are copied exactly as the TypeScript version would have copied them (the bulk format is the contract between the two versions).
- Proposed to storyman: Given a document whose frontmatter `infix` differs from the infix of its entry keys, When `bulker` gathers, Then the frontmatter wins (AC-FRONTBULKER-2) and the bulk shows the entries under that infix, with no failure.
- Proposed to storyman: Given a document whose frontmatter is refused by `Parse`, When `bulker` gathers, Then the report carries a warning naming the document (OQ-FRONTBULKER-1) and the exit code stays 0.
- Proposed to storyman: Given an epic whose documents have all migrated to the frontmatter (no bold marker left), When `bulker` gathers, Then the bulk equals the one built before the migration.
- Proposed to storyman: Given a target written with backslashes on Windows, or a symlink leaving the project, When `bulker` runs, Then the target is resolved the same way as before and refused with code 2 when outside the project.
- Proposed to storyman: Given a `resolve` with a preflight failure on one source, When it stops, Then no source and no bulk is written (code 3), same as today.

---

## 1. Product Role

**Problème:** `bulker` runs on Node 20.11, absent from the developers' machines; the frontmatter read must also land somewhere.

**Decision (autonomous):** `bulker` stays a deterministic command that gathers and resolves Open Questions & Gaps, now a subcommand of the Go executable. It is a port plus one read change. It is not a frontmatter tool (no write, no check, no migration) and not a new feature set.

**Rationale:** the story states "le comportement ne change pas"; any addition breaks the parity proof.

---

## 2. Target Audience

**Problème:** who runs it.

**Decision (autonomous):** two users: the agent `rb-compound:bulkman` (every run) and Nicolas by hand. Both on Windows and macOS, without Node. The exit codes and the `--json` report are the machine contract of the agent.

**Rationale:** the contract of the agent is the output, so it cannot move.

---

## 3. Core Problem

**Problème:** a Node dependency (and `@masala/parser`) for a command that must run on every developer machine; and an infix read from a bold marker that the frontmatter replaces.

**Decision (autonomous):** remove Node from the launch path, read the infix from the frontmatter first.

**Rationale:** the two changes are small and independent; the port is the risk, the read is trivial.

---

## 4. Unique Value Proposition

**Options considérées:**
- Keep TypeScript, bundle a Node runtime: heavy, two toolchains.
- Rewrite in Go: one executable already exists (`frontmatter-go`), one toolchain.

**Decision (autonomous):** Go, in the existing executable.

**Rationale:** the foundation and the `frontmatter` package are delivered; this is the cheapest end state.

---

## 5. Functional Scope

**Decision (autonomous):**
- In: `bulker <target>`, `bulker resolve <target>`, `--json`, `--dry-run`, `--help`, `--version`, exit codes 0 to 4, infix from frontmatter with bold-marker fallback, the skill and the docs pointing to the new command, removal of `bulker/` and `skills/bulkman-method/scripts/`.
- Out: any change of the bulk format or of the report (`version: 2`), writing frontmatter, a `frontmatter check` inside `bulker`, new options, the hidden alias `refresh` is kept only if the TypeScript parser accepts it today (it does; it stays a hidden alias).

**Rationale:** parity first; every addition is a later story.

---

## 6. Core Features

### Feature: Gather

**Capability:** `bulker <target>` reads the epic documents, collects the Open Questions & Gaps, writes `<epic>.bulk.md`.

**Acceptance Criteria:** AC-FRONTBULKER-1, AC-FRONTBULKER-2, AC-FRONTBULKER-6
- Proposed to storyman: see the edge cases of the challenge section (infix disagreement, fully migrated epic).

**Test Approach:** golden files. The corpus documents are copied to a temporary project, `Gather` runs, the bulk is compared byte for byte with the bulk the TypeScript version produced (frozen before deletion). Same run on a variant of the corpus with frontmatter added.

---

### Feature: Resolve

**Capability:** `bulker resolve <target>` copies the filled Resolutions into their sources, atomically, then rebuilds the bulk.

**Acceptance Criteria:** AC-FRONTBULKER-3, AC-FRONTBULKER-6
- Proposed to storyman: Given a bulk written by the TypeScript version, When the Go `resolve` runs, Then the sources change exactly as before.

**Test Approach:** replay the README guarantees as Go tests: preflight without write, atomic replacement, CRLF and BOM kept, second run writes nothing, I/O failure listing the replaced files (code 4).

---

### Feature: Command line

**Capability:** options, report, exit codes, project-boundary refusal.

**Acceptance Criteria:** AC-FRONTBULKER-4
- Proposed to storyman: Given `--version`, When it runs, Then it prints the version string the story names (see OQ-FRONTBULKER-3).

**Test Approach:** table of invocations against expected stdout, stderr and exit code, run through the real executable on one platform, in-process on the others.

---

### Feature: Launch from the skill

**Capability:** `bulkman-method` calls `go/bin/rb-compound bulker`.

**Acceptance Criteria:** AC-FRONTBULKER-5

**Test Approach:** a search proves no `.mjs`, no `package.json` of `bulker`, no `@masala` reference; one real round trip through the platform entry on this machine.

---

## 7. Critical Edge Cases

**Problème:** business cases the AC miss; listed in the challenge section.

**Decision (autonomous):** keep them as proposals to storyman; none is blocking.

**Rationale:** each is a rule of the existing behaviour the parity must preserve.

---

## 8. Non-Functional Constraints

**Decision (autonomous):**
- Safety: a target outside the project is refused before any read (code 2); writes are atomic.
- Byte fidelity: CRLF, BOM and every byte outside the copied `Resolution` line are kept.
- Determinism: entry order and sorting identical to the TypeScript output, whatever the locale of the machine.
- Cost and speed: no requirement; the run is already instantaneous.
- Windows: both path separators accepted, `.exe` through the platform entry.

**Rationale:** these are the existing guarantees; the port inherits them.

---

## 9. External Dependencies

**Decision (autonomous):** `frontmatter-go` (executable, `cli.Dispatch`, `go/bin/` build), `frontmatter-parser` (`frontmatter.Parse`, `Meta.Get`). Nothing else; `@masala/parser` and Node go away. The Go standard library is enough.

**Rationale:** both dependencies are delivered; `frontmatter-hook` edits the same files (`go/internal/cli`, `cmd/rb-compound`), a merge concern and no design one.

---

## 10. Major Risks

- Parity drift: the grammar of `@masala` is replaced by hand-written reading; a corner case behaves differently. Mitigation: frozen golden bulks of the TypeScript version on the whole corpus, before deletion.
- Sorting and text details differing between JavaScript and Go (string comparison, line splitting, Unicode). Mitigation: golden files include accents and CRLF documents.
- Two stories rebuild `go/bin/`: conflicts on binaries (Dep 2). Mitigation: rebuild at submit of the second, as the story says.
- The skill points to the Go entry while the binary is not built on a fresh clone. Mitigation: the existing launcher behaviour of `frontmatter-go`; not changed here.

**Decision (autonomous):** the golden bulks are the safety net; generate them with the TypeScript version before any deletion.

**Rationale:** after deletion there is nothing left to compare with.

---

## 11. Boundaries

```
 rb-compound:bulkman (skill bulkman-method) [modified]
        |
        | CLI
        v
 cmd/rb-compound [modified] ---> internal/cli
        |                         (Dispatch)
        | library
        v
 internal/bulker [new] ---library---> internal/frontmatter
```

### CLI API of subcommand `bulker` — modified

Client code: skill `bulkman-method`, Nicolas by hand.

```
go/bin/rb-compound bulker <target> [--json] [--dry-run]
go/bin/rb-compound bulker resolve <target> [--json] [--dry-run]
go/bin/rb-compound bulker --help | --version
```

Exit codes 0 to 4, report `version: 2`, unchanged.

### library API of package `bulker` in the Go executable — new

Client code: `cmd/rb-compound`. Names to be confirmed by designman; the existing code has `cli.Command` (`Name`, `Run`), which the subcommand implements.

```go
type Command  // satisfies cli.Command: Name() "bulker", Run(args, stdio)
type Options, Report

func Gather(target, opts) (Report, error)   // gather into <epic>.bulk.md
func Resolve(target, opts) (Report, error)  // copy Resolutions, rebuild the bulk
```

### library API of package `frontmatter` — used, unchanged

`Parse` and `Meta.Get("infix")`, read only. Dependencies go one way: `bulker` to `frontmatter`, nothing back, no cycle.

---

## Open Questions & Gaps

---

## Next Steps

- `rb-compound:storyman update frontmatter-bulker avec brainstorm`: fold the edge cases of the challenge section into the AC, fold OQ-FRONTBULKER-3 and OQ-FRONTBULKER-4 once signed.
- Before any deletion, generate the golden bulks with the TypeScript version (agent action for designman and tddman).
- `rb-compound:designman frontmatter-bulker`: fix the names of the package, `Report` and `Options`; check the merge with `frontmatter-hook` on `go/internal/cli`.

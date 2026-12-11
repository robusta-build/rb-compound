---
feature: better-bulkman
infix: BULKER
status: LANDED
statusDate: '2026-08-09'
commit: 'cb228d5'
---
# Story : bulker — the bulk round trip as a deterministic CLI


## Story

As the maintainer of the Compound repo, I want the two bulk phases to run as a deterministic command instead of an opus subagent, so that arbitrating an epic costs a second of CPU instead of a context budget — and so the questions come back verbatim by construction rather than by discipline.

## Contexte & objectif

`bulkman` did parsing work — collect the `## Open Questions & Gaps` entries of an epic into `<epic>.bulk.md`, then push the filled Resolutions back into their source document — and paid for it in context and latency on every run, with an executor structurally tempted to paraphrase what it was supposed to copy byte for byte.

What blocked a deterministic implementation was entry identity: an entry now carries its own key, `Gap-<INFIX>-n` or `OQ-<INFIX>-n`, so the round trip is a lookup instead of a prose match. The mechanical part moved to the `bulker` command; the agent survives as a thin wrapper that picks the epic and reads the report back.

## Livré

`code/bulker` — 34 modules, 152 tests across 14 spec files, TypeScript ESM on Vite + Vitest, `@masala/parser` 2.0.0 as sole runtime dependency, published as `@robusta/bulker` with `bin: bulker`. Commits `64b29ab` (key rollout), `c03710a` (CLI), `609e9d1` (bulkman shrunk to a wrapper), `cb228d5` (documentation).

### Requirements

- R-BULKER-01 : `refresh` and `resolve`, each on one required target, never inferred.
- R-BULKER-02 : relative or absolute target, either separator — epic folder, `.epic.md` or `.bulk.md`.
- R-BULKER-03 : a target outside the current Claude project is refused before any read, exit 2.
- R-BULKER-04 : exit codes as the machine contract — 0 success, 1 usage, 2 refusal, 3 preflight, 4 write.
- R-BULKER-05 : `--json` emits the report on stdout, prose otherwise, diagnostics on stderr.
- R-BULKER-06 : `--dry-run` computes the full plan and the real exit code, writing nothing.
- R-BULKER-21 : identity is the head-line key, uniqueness checked, never interpreted nor renumbered.
- R-BULKER-22 : `Label:` and `Label :` both accepted, whichever form the source used is reproduced.
- R-BULKER-23 : only `## Open Questions & Gaps` is a section; a legacy heading yields one warning.
- R-BULKER-24 : a parse failure fails the whole document, never half of it.
- R-BULKER-25 : bytes outside the section untouched — line endings, BOM, final newline, trailing whitespace.
- R-BULKER-41 : `refresh` writes only `<epic>.bulk.md`, deletion included.
- R-BULKER-42 : questions, propositions and rationales copied byte for byte, filled Resolutions preserved, both sides changed yields CONFLICT.
- R-BULKER-43 : `refresh` is idempotent — a second run is byte-identical and does not rewrite the file.
- R-BULKER-44 : an unparsable document is reported and skipped, `refresh` continues with the others.
- R-BULKER-45 : a keyless entry reaches the bulk on the legacy identity and is reported once.
- R-BULKER-61 : `resolve` opens on a preflight that aborts with exit 3 and zero writes, naming the offenders.
- R-BULKER-62 : two gestures per entry — the block leaves its section, one dated decision line is appended.
- R-BULKER-63 : decision is the Resolution verbatim, or the Proposition when the Resolution is `lgtm`; the line ends with the key.
- R-BULKER-64 : a `.brainstorm.md` receives the deletion only.
- R-BULKER-65 : empty Resolution, CONFLICT or drift is skipped and reported, not a preflight failure.
- R-BULKER-66 : no partial write — edit set computed before the first byte, each file replaced atomically.
- R-BULKER-67 : no registry, no roadmap, no document outside the integrated sources and the bulk.
- R-BULKER-81 : TypeScript ESM on Vite + Vitest, `@masala/parser` 2.0.0 — structural, asserted by the build succeeding rather than by a test.
- R-BULKER-82 : published as `@robusta/bulker`, binary `bulker` on macOS and Windows 11 — partial, see Gap-BULKER-1.
- R-BULKER-83 : the Vitest suite replays both phases on copies of real Compound documents.
- R-BULKER-84 : `agents/bulkman.md` keeps only path resolution, the call and the report read-back.

### Acceptance Criteria

- AC-BULKER-01 : a second `refresh` on unchanged sources reports the bulk unchanged and leaves its bytes and mtime alone.
- AC-BULKER-02 : a target outside the project exits 2 before reading any file, the refusal named in the report.
- AC-BULKER-03 : one unparsable document is reported, the others aggregate normally, no source modified.
- AC-BULKER-04 : an epic written with the French spacing lands in the bulk byte for byte, spacing included.
- AC-BULKER-05 : one Resolution filled out of three — that entry leaves its source with a dated decision, the two pending ones stay.
- AC-BULKER-06 : a `Route: registrar` entry writes nothing, exits 3, and names the key to clean by hand.
- AC-BULKER-07 : one document failing the `resolve` preflight leaves every file untouched, the clean ones included.
- AC-BULKER-08 : the last entry resolved removes the now-empty section heading and deletes the bulk.
- AC-BULKER-09 : a CRLF story on a backslash relative path keeps CRLF and a minimal diff — partial, see Gap-BULKER-1.
- AC-BULKER-10 : a keyless entry with a filled Resolution aborts the preflight naming it, rather than guessing its source.
- AC-BULKER-11 : the same keyless entry reaches the bulk on `refresh` and is named once so it can be keyed by hand.

## Décisions

- 2026-08-08 — no `**Status:**` flip on a design doc that receives a decision; `resolve` names a `designman update <feature>` follow-up in its report instead. Pourquoi : the design doc asked for the flip, but its trigger — a design doc whose contracts are touched — is not mechanically decidable by a deterministic command.
- 2026-08-08 — phase two is fully deterministic and opens on a preflight that aborts the whole run with zero writes, rather than skipping the offending entry. Pourquoi : a wrong match is the one failure that destroys real work, so the sources stay untouched until a human has cleaned the entry.
- 2026-08-08 — keyless entries are logged, tolerated by `refresh` on the legacy identity, refused by `resolve` at preflight. Pourquoi : the asymmetry follows the write surface, not the parser.
- 2026-08-08 — `bulkman` stays an agent rather than becoming a skill. Pourquoi : a skill loads into any caller's context and fires from anywhere, an agent has to be called on purpose.
- 2026-08-08 — the rendered bulk is compared using the existing `Last update` stamp. Pourquoi : a rerun on unchanged sources stays byte-identical instead of being restamped daily.
- 2026-08-08 — recording a Business Rule is not the command's job: a `Route: registrar` entry makes `resolve` refuse, epicman is the sole registrar. Pourquoi : this abrogates the delegated registrar role that `agents/epicman.md`, `skills/business-rule/SKILL.md` and `skills/bulk/SKILL.md` assigned to `bulkman resolve` — all three corrected in `609e9d1`.

## Open Questions & Gaps

- Gap-BULKER-1 : no line of `bulker` has ever run on Windows 11 — R-BULKER-82 and AC-BULKER-09 are unit-tested from macOS through `path.win32` injection, with no `process.platform` read buried in the logic, which validates neither the npm shims nor real paths.
- Proposition : install globally and run one `resolve` on a CRLF story from a Windows 11 machine, then close the entry.
- Rationale : this is the story's Dep 2, still open; nothing but a run on the platform can lift it.
- Resolution: Validé, le test sur Windows 11 a été lancé et est en cours.

## Documentation updates

- created `code/bulker/README.md` — install and invocation without opening the sources (cb228d5)
- changed `README.md` — the tour now carries the bulk round trip and the agent-to-CLI move (cb228d5)
- changed `skills/open-question/SKILL.md` — the entry key format, single source for every authoring agent (64b29ab)
- changed `skills/bulk/SKILL.md` — identity moved to the key, the bulk is produced by a command (64b29ab, 609e9d1)
- changed `agents/bulkman.md` — reduced to path resolution, the call and the report read-back (609e9d1)
- create the `entry key` and `preflight` entries in the `<claude-config>` UL glossary — why: no glossary exists in this repo yet, epicman bootstraps it under item 6 of `features/design-pipeline-epic/design-pipeline.epic.md`

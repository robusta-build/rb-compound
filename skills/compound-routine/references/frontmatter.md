# Frontmatter of the Compound documents

**Last updated:** 2026-12-12

Each `.epic`, `.story`, `.design`, `.brainstorm` and `.fix` document opens with a frontmatter. Its keys are English camelCase whatever the project language. The bold markers of the header zone map to these keys, see the table at the end; the French and English series of body headers stay in `headers.md`.

## Block

- Line 1 is `---`, then one `key: value` line per key, then a closing `---`, then the body unchanged.
- No nesting, no list, no multi-line value.
- An empty value reads as an absent key.

## Keys and value grammar

- `statusDate`, `resolved`: `YYYY-MM-DD`.
- `commit`: 7 to 40 lowercase hex characters.
- `status`: one word of the kind's set (see Status sets).
- `version`: `POC`, `MVP`, `V1`, `V2`.
- `feature`, `epic`, `infix`, `branch`, `owner`: one-line text.
- `dependsOn`: on an `.epic`, epic ids or story slugs; on a `.story`, feature slugs; items without space or comma, joined by `, `.
- `ticket`: one run of characters without whitespace or comma, copied verbatim (`SBLF-73`, `salf-89`); a value starting with a YAML indicator (`#`, `&`, `*`, `!`, `%`, `@`, `` ` ``) is single-quoted. An empty `ticket:` reads as absent.
- `sources`: relative markdown links joined by `, `; free text may follow them.

## Status sets

- `.story`: `ACTIVE`, `SUBMITTED`, `DONE`, `cancelled` (lowercase). Legacy, read only: `LANDED` reads as `SUBMITTED`, `READY` as `ACTIVE`.
- `.design`: `DRAFT`, `APPROVED`, `IMPLEMENTED`.
- `.fix`: `OPEN`, `CLOSED`.
- `.epic`: optional `status`, sole value `cancelled`; any other value is a `status-out-of-set` error.
- `.brainstorm`: no status; a `status` key there is an unknown key.

## Presence per kind

- `.epic`: required `epic`, `infix`, `version`; optional `dependsOn`, `ticket`, `status` (`cancelled` only; no `statusDate`, no `commit`).
- `.story`: required `feature`, `infix`, `status`; optional `dependsOn` and `ticket` with any status; optional `statusDate` and `commit` with `SUBMITTED`, `LANDED` or `DONE`; optional `statusDate` only with `cancelled`; optional `branch` with `DONE`; optional `resolved` with any status, the date of the last resolve (legacy name `reintegration`, read as `resolved`; both present, `resolved` wins). A status without its date is valid.
- `.design`: required `feature`, `infix`, `status`; optional `statusDate` with `APPROVED` or `IMPLEMENTED`, `commit` with `IMPLEMENTED`, `sources` with any status.
- `.brainstorm`: required `infix`; optional `feature`.
- `.fix`: required `owner`, `infix`, `status`.
- A key absent from its kind's row, or carried by another status, is an unknown key. Example: `epic` in a story, `commit` in a cancelled story, `resolved` outside a story.
- `lastUpdate` is no key of the schema: it is an unknown key like any third-party key. `check` reports it as a warning (`unknown-key`, exit 0); `Stringify` and `migrate` keep its line byte for byte, after the known keys; no agent writes it.

## Writing

- The writer knows the 14 keys whatever the kind of the document.
- Key order: `rbc`, `feature`, `epic`, `infix`, `ticket`, `status`, `statusDate`, `commit`, `branch`, `resolved`, `version`, `dependsOn`, `owner`, `sources`, then the unknown keys in read order.
- `rbc` is the version key: the version of RB Compound that wrote the block, in semver without the `v` (`0.1.0-rc.3`), or `0.0.0-dev` outside a git tag. The Go writes it on every block it writes or rewrites; an agent never writes it. A hand-written `rbc` moves to first position on rewrite. No tool checks it, and documents written before the key carry none.
- Quoting: single quotes, an inner `'` doubled. Always on `statusDate`, `commit`, `branch`, `resolved` and `sources`. On another value when its plain form starts with a YAML indicator, contains `: ` or ` #`, ends with `:`, or starts or ends with a space.
- A status change removes `statusDate`, `commit` and `branch`, then writes those the new status carries; `resolved` stays.
- An unknown key read without repair is kept byte for byte.
- The block takes the line ending of the file's first line (CRLF or LF). A BOM is kept.

## Reading

- A known key reads as the text of its scalar, quoted or plain. `1e10234`, `2026`, `no` and `null` stay text.
- The grammar is line-based and reads the same under CRLF and LF.
- The strict YAML read runs first. When the library rejects the block, each line is read as `key: value`.
- A line the read repairs or drops is reported with its number and text: a missing space after `:`, an unquoted value holding `: `, a comment line, a trailing ` #` comment (dropped from the value), a blank line, an empty value, a repeated key (the first value wins).
- A line that is not `key: value`, a structured value (list, object, multi-line, `|` or `>`), an alias or a tag fails the read, naming the line.

## Composite status

Form in the body: `**Status :** <WORD> (<date>, commit <sha>[ on|sur <branch>])`.

- `status` takes the word, `statusDate` the date, `commit` the sha, `branch` the name after `on` or `sur`.
- A rest beyond this grammar is kept whole as a note line where the status line stood:

```
Status note: validated by the human, four arbitrations resolved
```

## Markers to keys

Only the header zone counts: the lines before the first `## ` heading. A marker outside it is body text. A marker matches with zero or one space before the colon, a no-break space included. The first occurrence of a key wins; a later one stays in the body. A bold marker absent from this list is body text.

- `**Dernière mise à jour :**`, `**Last update :**`, `**Date :**` (brainstorm): no key; `migrate` removes the line, `check` reports one left beside a block as `bold-marker`.
- `**Feature :**`, `**Epic :**`, `**Infix :**`, `**Version :**`, `**Owner :**`: the key of the same name.
- `**Depends on :**`: `dependsOn`.
- `**Sources:**`: `sources`.
- `**Status :** <WORD>`: `status`.
- `**Status :** SUBMITTED (…)`, or `DONE (…)`: `status`, `statusDate`, `commit`, and `branch` for DONE.
- `**Participants :**`, `**Source :**`, `# Story :`, `# Epic :`, `# Fix :` and section titles: no key, body text.

## Migrate

`frontmatter migrate <target> [--dry-run] [--json]` writes the frontmatter of each document under `<target>` from its header markers.

- A frontmatter already present wins. A marker of the same value is removed from the header; a marker of another value is a conflict: that file stays intact, the other files are migrated.
- A required key with no source stays absent; `check` reports it.
- A legacy status (`LANDED`, `READY`) is written as is.
- Only the header markers move. The body does not change.
- Every file is checked before any write. Each write goes to a temporary file next to the target, then renames it over the target.
- Documents: `.epic`, `.story`, `.design`, `.brainstorm`, `.fix`. `.bulk.md` and `.prd.md` are never read.
- The walk includes `__done/`, `__cancelled/` and `__future/`; it skips `_done/`, `__chore/`, `node_modules/`, `dist/`, entries starting with a dot, and symlinks.
- The program does not read git.
- `--dry-run` writes nothing and lists the files a real run would write, archives included.
- `--json` prints one object on stdout.
- Exit codes: 0 done (a run without effect included), 1 usage, 2 target outside the Claude project, 3 an unreadable document or a structured value (nothing written) or at least one conflict (the other files are written), 4 a write failure: the report names the failed file and those already replaced; a second `migrate` finishes the job.

## Check

`frontmatter check <target> [--json]` writes nothing. Each finding prints as `<file>:<line>: <severity>: <reason> <key>`.

- Error: `no-frontmatter`, `missing-key`, `bad-value`, `status-out-of-set`, `structured-value`, and the parser reasons `unclosed-block`, `not-key-value`, `unsupported-yaml`.
- Warning: `unknown-key`, `comma-in-link`, `repaired-line`, `bold-marker` (a bold marker left beside a frontmatter).
- Exit codes: 0 no error finding (warnings included), 1 usage, 2 target outside the Claude project, 3 at least one error finding or an unreadable file.

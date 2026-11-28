# Design: The Compound frontmatter schema

**Last update:** 2026-11-28
**Feature:** frontmatter-schema
**Infix:** FRONTSCHEMA
**Status:** APPROVED (2026-11-28 — validated by boss atw)
**Sources:** [story](frontmatter-schema.story.md), [brainstorm](frontmatter-schema.brainstorm.md), [epic](../frontmatter.epic.md), [decisions log](../decisions-and-questions.md)

## Goal

Fix the frontmatter format of `.epic`, `.story`, `.design`, `.brainstorm` and `.fix` documents: the 14 keys, their value grammar, the presence matrix per document kind, the reading of every bold marker, and the findings of `check`. The why is in the [story](frontmatter-schema.story.md).

This story lands no code: it comes before the Go module (`frontmatter-go`, batch B2). Its deliverable is the reference `skills/compound-routine/references/frontmatter.md`, written by the documentation step from this design. The library contracts below are implemented by `frontmatter-parser` (`Key`, `Meta`, `DocKind`, `Frontmatter`, `Schema`) and `frontmatter-migrate` (`Markers`, `Checker`, `check`), whose designs cite this one.

## Boundaries

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: the packages of the plugin.

  package `bulker`      hook `SessionStart`     skills and agents
        │                     │                       │
        │ library             │ library               │ CLI (check)
        └──────────┬──────────┘                       │
                   ↓                                  ↓
  package `frontmatter` [new: Key, Meta, Schema, Markers, Checker, check]
                   │
                   │ writes and reads
                   ↓
  format: frontmatter of the Compound documents [new]
```

### Format: frontmatter of the Compound documents — new

Client code: every reader and writer of the five document kinds, programs and agents editing with Edit (OQ-FRONTMATTER-10 of the epic).

Block: a `---` line as line 1, one `key: value` line per key, a closing `---` line, then the body unchanged. No nesting, no list, no multi-line value.

Keys and their value grammar (key list and meaning: story §Les clés):

- `lastUpdate`, `statusDate`: `YYYY-MM-DD`.
- `commit`: 7 to 40 lowercase hex characters.
- `status`: one word of its kind's set (below).
- `version`: `POC`, `MVP`, `V1`, `V2`.
- `grain`: `BATCH`, `SINGLE` (glossary §States, `rb-compound:fixman-method` §Grain).
- `feature`, `epic`, `infix`, `branch`, `module`, `owner`: one-line text.
- `dependsOn`: epic ids joined by `, `.
- `sources`: relative markdown links joined by `, `, free text allowed after them as today.

Status sets:

- `.story`: written `ACTIVE`, `SUBMITTED`, `DONE`; legacy, read only, `LANDED` (reads `SUBMITTED`), `READY` (reads `ACTIVE`).
- `.design`: `DRAFT`, `APPROVED`, `IMPLEMENTED`.
- `.fix`: `OPEN`, `CLOSED`.
- `.epic`, `.brainstorm`: no status; a `status` key there is an unknown key.

Presence matrix: story §Les clés, "Clés par type de document", with the status-carried keys stated per status:

- `.story`: `statusDate` and `commit` with `SUBMITTED`, `LANDED`, `DONE`; `branch` with `DONE`. All optional: a status without its date is valid (AC-FRONTSCHEMA-7).
- `.design`: `statusDate` with `APPROVED` and `IMPLEMENTED`; `commit` with `IMPLEMENTED`, added to the story's design row: 30 archived designs carry their sha there; `sources` with any status.
- `.fix`: no status-carried key.
- A key absent from its kind's row, or carried by another status than the current one, counts as an unknown key.

Writing:

- Order: `lastUpdate`, `feature`, `epic`, `infix`, `status`, `statusDate`, `commit`, `branch`, `version`, `module`, `dependsOn`, `owner`, `grain`, `sources`, then the unknown keys in read order.
- Quoting: single quotes, an inner `'` doubled; no other escape, so a Windows path in `sources` stays as written. Always on `lastUpdate`, `statusDate`, `commit`, `branch`, and on `sources`, which starts with `[`; on another value when its plain form starts with a YAML indicator or holds `: ` or ` #`.
- A status change drops `statusDate`, `commit` and `branch`, then writes those the new status carries.
- An unknown key is written back byte for byte, never dropped.

Reading:

- Every known key reads as the text of its scalar as written, quoted or plain, never as the value YAML resolves (`1e10234`, `2026`, `no`, `null` stay text).
- An empty value reads as an absent key.

Markers to keys (table: story §Table marqueur vers clé). Added here:

- Header zone: the lines before the first `## ` heading. A marker outside it is body text, whatever it says.
- A marker matches with zero or one space before the colon, a no-break space counting as a space.
- First occurrence wins: a later marker giving a key already read stays in the body, and the migration reports it.
- A bold marker not in the table (`**Story :**` of an old brainstorm, `**Note:**`) is body text.

Composite status, both series:

```
**Status :** <WORD> [ "(" <date> <rest> ")" ]
  canonical rest:  ", commit " <sha> [ (" on " | " sur ") <branch> ]
```

- `status` takes `<WORD>`, `statusDate` the date, `commit` the first `commit <sha>`, `branch` the `on|sur <branch>` right after it.
- A rest beyond the canonical grammar (`— validated by the human`, a second commit in another repository) is kept whole, as a `Status note:` line where the status line stood, English label in every project:

```
Status note: validated by the human, four arbitrations folded
```

### library API of package `frontmatter` — new

Client code: the `Codec` of `frontmatter-parser`, the commands `migrate` and `check`, package `bulker`, hook `SessionStart`. Pseudo-code in TypeScript; Go export case applies.

Types:

```ts
type Key = 'lastUpdate' | 'feature' | 'epic' | 'infix' | 'status' | 'statusDate'
  | 'commit' | 'branch' | 'version' | 'module' | 'dependsOn' | 'owner' | 'grain' | 'sources'

type Meta = Partial<Record<Key, string>>   // known keys, text only; the scalar union stays room for later

// bulker's DocKind plus 'fix'; a legacy .prd.md has no kind here and no frontmatter
type DocKind = 'epic' | 'story' | 'design' | 'brainstorm' | 'fix'

type Presence = 'required' | 'optional' | 'unknown'

type Frontmatter = {
  meta: Meta;
  extra: RawEntry[];   // unknown keys, read order
}

type RawEntry = { key: string; line: number; text: string }   // text: the source line, verbatim

type MarkerRead = {
  meta: Meta;          // one key, or the status keys of a composite
  note?: string;       // the rest beyond the canonical status grammar
}

type Finding = {
  file: string;
  line: number;        // 1-based; the opening `---` for a missing key, 1 without frontmatter
  severity: 'warning' | 'error';
  reason: Reason;
  key?: string;
}

type Reason = 'unknown-key' | 'status-out-of-set' | 'structured-value' | 'no-frontmatter'
  | 'missing-key' | 'bad-value' | 'comma-in-link'
```

Interfaces:

```ts
interface Schema {
  /** 'unknown' for a key absent from the kind's row or not carried by the given status */
  presence(kind: DocKind, key: Key, status?: string): Presence;
  /** written words first, then the legacy words; empty for epic and brainstorm */
  statuses(kind: DocKind): { written: string[]; legacy: string[] };
  /** the 14 keys in writing order */
  order(): Key[];
  /** null when the value fits the key's grammar, otherwise the reason */
  validate(kind: DocKind, key: Key, value: string): Reason | null;
}

interface Markers {
  /** a header-zone line; null when the line stays body text */
  read(line: string): MarkerRead | null;
}

interface Checker {
  /** findings in line order; text is the whole file */
  check(kind: DocKind, file: string, text: string): Finding[];
}
```

Errors and guarantees:

- `Markers.read` never throws: an unreadable status line yields `status` alone, its whole parenthesis as `note`.
- `Checker.check` never throws on content; an unreadable file is the CLI's exit 3.
- Severities (AC-FRONTSCHEMA-6): error for `status-out-of-set`, `structured-value`, `no-frontmatter`, `missing-key`, `bad-value`; warning for `unknown-key`, `comma-in-link`.

Client code, in the command `migrate`:

```ts
import { markers, checker } from 'frontmatter'

const read = markers.read('**Status :** DONE (2026-11-20, commit abc1234 sur epic/frontmatter)')
// read.meta: { status: 'DONE', statusDate: '2026-11-20', commit: 'abc1234', branch: 'epic/frontmatter' }
const findings = checker.check('story', path, migratedText)
```

### CLI API of package `frontmatter` — new

Implemented by `frontmatter-migrate`.

- `frontmatter check <target> [--json]`: checks every `.epic`, `.story`, `.design`, `.brainstorm`, `.fix` under the target, `__done/` and `__future/` included. Writes nothing.
- stdout, prose: one line per finding, `<file>:<line>: <severity>: <reason> <key>`, files sorted by path.
- stdout, `--json`: `{ "version": 1, "findings": Finding[] }`.
- Exit codes (epic §CLI API): 0 no error finding, warnings included; 1 usage; 2 target outside the Claude project; 3 at least one error finding, or a file unreadable.

## Technical Constraints

- The package lives in the Go module of `frontmatter-go`; no Go is written before it exists.
- Reading goes through the YAML library's node tree and takes the scalar's text; never a decode into a typed value. A YAML 1.1 resolver reads `2026-11-28` as a timestamp and `no` as false; a 1.2 resolver reads `1e10234` as an overflowing float. The library choice belongs to `frontmatter-parser` (epic decision of 2026-11-28).
- The grammar is line-based and reads the same under CRLF and LF; line endings and BOM follow OQ-FRONTMATTER-9 of the epic.
- Markers are matched on UTF-8 bytes: `Dernière` carries a two-byte `è`.

## Requirements

Keys and values:

- R-FRONTSCHEMA-01: the frontmatter carries only the 14 keys of `Key`, in English camelCase whatever the project's language, each value one scalar read as text.
- R-FRONTSCHEMA-02: each document kind has its row of required, optional and unknown keys, the status-carried keys depending on the current status.
- R-FRONTSCHEMA-03: `status`, `version`, `grain`, the two dates and `commit` accept only the values of their grammar; `LANDED` and `READY` are valid on a story as legacy.

Markers:

- R-FRONTSCHEMA-21: every marker of the header zone, French or English series, with or without a space before the colon, gives one fixed set of keys or stays body text.
- R-FRONTSCHEMA-22: a composite status gives `status`, then `statusDate`, `commit` and `branch` when present; a rest beyond the canonical grammar becomes a `Status note:` line.

Writing and reading:

- R-FRONTSCHEMA-41: writers emit the keys in schema order, quote the values the format names, and keep unknown keys byte for byte.
- R-FRONTSCHEMA-42: readers return every known key as its written text, whatever YAML resolves.
- R-FRONTSCHEMA-43: a status change removes `statusDate`, `commit` and `branch` before writing those the new status carries.

Check:

- R-FRONTSCHEMA-61: `check` reports each finding with its file, line, severity and reason; warnings leave the exit code at 0, an error sets it to 3.

Reference:

- R-FRONTSCHEMA-81: `skills/compound-routine/references/frontmatter.md` carries the format block of this design, and `headers.md` sends its metadata markers there.

## Acceptance Criteria

- AC-FRONTSCHEMA-1 : Given un document de chaque type (`.epic`, `.story`, `.design`, `.brainstorm`, `.fix`), When on lit le schéma, Then la matrice type de document par clé donne pour chaque clé son caractère requis, optionnel ou absent, et son type de valeur
- AC-FRONTSCHEMA-2 : Given un marqueur gras de la série française ou anglaise, avec ou sans espace avant les deux-points, brainstorm compris, When on cherche son sort dans la table, Then un seul jeu de clés répond, le même pour les deux séries, ou la table le déclare texte du corps
- AC-FRONTSCHEMA-3 : Given un statut composite (`SUBMITTED (date, commit abc1234)`, `DONE (…, commit abc1234 sur <branche>)`, forme partielle ou avec texte libre), When on le décompose, Then `status` porte le mot seul, et la date, le commit et la branche présents vont dans `statusDate`, `commit`, `branch`
- AC-FRONTSCHEMA-4 : Given un fichier `.fix.md`, When on lit le schéma, Then ses clés (`owner`, `infix`, `status`, `grain`, `lastUpdate`) y figurent avec leurs valeurs permises
- AC-FRONTSCHEMA-5 : Given les valeurs ambiguës en YAML (un sha `1234567` ou `1e10234`, une date, une branche `2026`, `no` ou `null`), When la clé est écrite puis relue, Then la valeur revient à l'identique, en chaîne, pour `commit`, `statusDate`, `lastUpdate`, `branch`
- AC-FRONTSCHEMA-6 : Given `check` sur un frontmatter, When il rencontre une clé inconnue, un `status` hors de son jeu ou une valeur structurée, Then la clé inconnue est conservée par tout écrivain et signalée en avertissement sans changer le code de sortie ; le `status` hors jeu et la valeur structurée sont des erreurs ; chaque signalement nomme le fichier et la ligne
- AC-FRONTSCHEMA-7 : Given les cas limites métier, When ils sont rejoués, Then une story SUBMITTED ou DONE rouverte en ACTIVE perd `statusDate`, `commit` et `branch` avec l'ancien statut ; un document sans date de statut est valide, la clé est omise ; un document `LANDED` ou `READY` est valide comme legacy

AC-FRONTSCHEMA-1, 2 and 4 are checked by reading the reference. AC-FRONTSCHEMA-3, 5, 6 and 7 need code: the tests of `frontmatter-parser` (5) and `frontmatter-migrate` (3, 6, 7) cite them by ID.

Edge cases to test:

- A SUBMITTED or DONE story reopened to ACTIVE loses `statusDate`, `commit` and `branch`.
- `SUBMITTED (2026-05-01)` without commit, `DONE (…, commit abc1234)` without branch: absent keys stay absent, no finding.
- `APPROVED (2026-08-08 — validated by the human, four arbitrations folded)`: `APPROVED`, `2026-08-08`, and the rest as a `Status note:` line.
- `IMPLEMENTED (2026-11-18, commit 4ba3c6a in rb-compound, commit d3c35da in <claude-config>)`: `commit` is `4ba3c6a`, the whole rest becomes the note.
- `**Status:**` and `**Status :**`, `**Last update:**` and `**Dernière mise à jour :**` give the same keys.
- A brainstorm's `**Date :**` gives `lastUpdate`; `**Participants :**`, `**Source :**`, `**Story :**` stay in the body.
- A story carrying `**Epic :**` keeps `epic` as an unknown key, with a warning.
- A `status` in an epic, an `owner` in a story: unknown key, warning.
- A LANDED story reads as SUBMITTED, a READY story as ACTIVE, both without finding.
- `commit: 1e10234`, `commit: 1234567`, `branch: 2026`, `branch: no`, `branch: null`, written then read: the same text.
- A design `sources` with a link holding a comma: warning, value kept.
- A legacy story with no `**Infix :**` and no `**Status :**` (`features/storyman/storyman.story.md`): two `missing-key` errors.

## Dependencies

- Depends on: nothing.
- Blocks: `frontmatter-parser`, `frontmatter-migrate`, `frontmatter-bulker`, `frontmatter-hook`, `frontmatter-agents` (epic batch B1).

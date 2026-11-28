# Design: templates, skills and agents write and read the frontmatter

**Last update:** 2026-11-28
**Feature:** frontmatter-agents
**Infix:** FRONTAGENTS
**Status:** APPROVED (2026-11-28 — validated by boss atw)
**Sources:** [story](./frontmatter-agents.story.md), [brainstorm](./frontmatter-agents.brainstorm.md), [epic](../frontmatter.epic.md), [reference](../../../skills/compound-routine/references/frontmatter.md)

## Goal

One agent rule, written once in `skills/compound-routine/SKILL.md` §Frontmatter, tells every Compound agent how to create, change and read the metadata of a document: the frontmatter key first, the header marker as fallback. The three templates, the documents created without a template (brainstorm, fix) and the 20-odd skills that quote a bold marker today are rewritten against that rule and against `references/frontmatter.md`, which does not change. No program changes. Why: [story](./frontmatter-agents.story.md).

## Boundaries

No code API is touched. The contracts are text read by agents; no API kind of the glossary (library, CLI, HTTP, MCP) applies, so the blocks below name the agent rule, as the story calls it, and the document formats. The signatures are pseudo code of the rule's contract, not code to write.

```
  Arrow = follows, from the text that applies a rule to the text that states
  it. Zoom: the packages (skill folders) of the plugin. No loop.

  templates story,       skills *-method, brainstorm,
  design, epic           open-question, README
  [modified]             [modified]
       │                      │ Read
       │                      ↓
       │          package compound-routine
       │          SKILL.md §Frontmatter [new]
       │                      │ Read
       │ keys, order          ↓
       └────────→ references/frontmatter.md   [unchanged]
                  references/headers.md       [modified]
```

### agent rule of package `compound-routine` — new

`skills/compound-routine/SKILL.md` gains a `## Frontmatter` section. Client code: every `*-method` skill that reads or writes metadata, the `brainstorm` skill, the main agent (`nxt`).

Types:

```ts
type Kind = 'epic' | 'story' | 'design' | 'brainstorm' | 'fix';
type Key;   // one of the 14 keys of frontmatter.md §Writing, in its order
type Meta;  // ordered key/value lines, already known (go/internal/frontmatter)
type Doc = {
  path: string;
  hasBlock: boolean;  // line 1 is exactly `---`
  // …
};
```

Interfaces:

```ts
interface MetadataReader {
  /** The key, read only between line 1 `---` and the closing `---`.
   *  Absent or empty: the header-zone marker that frontmatter.md
   *  §Markers to keys maps to it, key by key. A block value wins over a
   *  different marker value. A composite status reads by pieces
   *  (§Composite status). LANDED reads SUBMITTED, READY reads ACTIVE. */
  read(doc: Doc, key: Key): string | undefined;
}

interface MetadataWriter {
  /** New document only: the block of its kind first, keys in reference
   *  order and quoting, then the title line, then the body. */
  create(kind: Kind, values: Meta): string;
  /** One Edit on the key's line. Absent key: inserted by Edit at its rank,
   *  anchored on the neighbour key line. No block: Edit of the marker line,
   *  no block added. lastUpdate is set on every update. */
  set(doc: Doc, key: Key, value: string): void;
  /** Removes statusDate, commit, branch, then writes those the new status
   *  carries; one Edit over the status lines of the block. No block: the
   *  composite form of headers.md (submittedStatus, doneStatus). */
  setStatus(doc: Doc, status: string, date?: string, commit?: string,
            branch?: string): void;
}
```

Guarantees and errors:

- A document without a block never receives one from an agent: `frontmatter migrate` alone adds it.
- The block is never regenerated. A writer that rewrites the body (storyman submit condensing, epicman reshaping an epic) keeps the block bytes as read, unknown keys included, apart from the key lines it changes by Edit.
- An Edit whose old text is not unique in the file (a body example holding `status: DRAFT`) is anchored on the neighbour key line of the block; it never falls back to the first match.
- A key line found below the closing `---` is body text, as a marker below the first `## ` is.
- The rule cites `frontmatter.md` for keys, order, quoting, status sets and presence per kind; it copies none of them.

Client code, storyman submit step 3 on a story with a block:

```
Read ${CLAUDE_SKILL_DIR}/../compound-routine/SKILL.md §Frontmatter
read(story, 'status')        → ACTIVE
setStatus(story, 'SUBMITTED', '2026-11-28', 'abc1234')
  before:  infix: FRONTAGENTS / status: ACTIVE / ---
  after:   infix: FRONTAGENTS / status: SUBMITTED /
           statusDate: '2026-11-28' / commit: 'abc1234' / ---
```

### document format of the templates and created documents — modified

The block replaces the bold lines at the top; the title line (`# Story :`, `# Epic :`, `# Fix :`, `# Design:`, `# Brainstorm :`) moves below it. Placeholders are `<name>` or `YYYY-MM-DD` only; guidance text (infix hard rules, "line omitted without a module") moves to the template preamble, outside the value.

```yaml
# story, ACTIVE                         # story, SUBMITTED (DONE adds branch)
---                                     ---
lastUpdate: 'YYYY-MM-DD'                lastUpdate: 'YYYY-MM-DD'
feature: <feature-slug>                 feature: <feature-slug>
infix: <INFIX>                          infix: <INFIX>
status: ACTIVE                          status: SUBMITTED
---                                     statusDate: 'YYYY-MM-DD'
                                        commit: 'abc1234'
                                        ---
```

```yaml
# design                                # epic
---                                     ---
lastUpdate: 'YYYY-MM-DD'                lastUpdate: 'YYYY-MM-DD'
feature: <feature-slug>                 epic: <epic-slug>
infix: <INFIX>                          infix: <INFIX>
status: DRAFT                           version: <POC | MVP | V1 | V2>
sources: '<relative links>'             module: <id>
---                                     dependsOn: <epic ids>
                                        ---
```

```yaml
# brainstorm                            # fix
---                                     ---
lastUpdate: 'YYYY-MM-DD'                lastUpdate: 'YYYY-MM-DD'
feature: <feature-slug>                 owner: <relative path to the owner>
infix: <story's INFIX>                  infix: <owner's INFIX>
---                                     status: OPEN
                                        grain: BATCH
                                        ---
```

- Design APPROVED: `status: APPROVED`, `statusDate`, and a `Status note: validated by <who>` line under the title, the form `frontmatter migrate` already gives this rest (`frontmatter.md` §Composite status); no key carries the approver and nothing reads the line. IMPLEMENTED: `status`, `statusDate`, `commit`; the `## Progress` block deleted in the same run.
- Epic: `module` and `dependsOn` omitted when empty, never an empty value. Brainstorm: `feature` written when a story is the source; `Participants` stays a body line.
- `.bulk.md` and `.prd.md`: no block.

### project language rule of `references/headers.md` — modified

§Project language, step 1: the series of the first non-shared header of the story, then of the epic, settles the language; the date label no longer counts. Steps 3 and 4 (README, request) stay. No key carries the language. Client code: every writer choosing the series of the body headers, fixman included.

## Technical Constraints

- The SessionStart hook injects the body of `compound-routine/SKILL.md` and fails (exit 1, no context) above 10,000 characters (`contextCap`, `go/internal/hook/hook.go`), each `${CLAUDE_PLUGIN_ROOT}` counted at the length of the real plugin path. The body is about 6,700 characters today: §Frontmatter stays under 1,500 characters and adds no `${CLAUDE_PLUGIN_ROOT}` beyond one link to `frontmatter.md`.
- A subagent does not receive the hook context: each `*-method` reads §Frontmatter with Read through `${CLAUDE_SKILL_DIR}/../compound-routine/SKILL.md`, the path form the methods already use for `references/headers.md`.
- The Edit tool refuses an `old_string` that is not unique; the anchoring rule above is what keeps a key Edit working in a document whose body shows frontmatter examples (designs of this epic do).
- Shipped markdown is English (`ubiquitous-language.md` §Writing in French). The fallback is described by reference to `frontmatter.md` §Markers to keys, so no line outside `frontmatter.md` and `headers.md` quotes a bold marker and none needs the « repli » tag.
- Verification tools already in place: `go/bin/rb-compound frontmatter check <file>` on a document instantiated from each template (zero error, no `bold-marker` warning), `go/bin/rb-compound hook` with `CLAUDE_PLUGIN_ROOT` set (exit 0), and the grep command of the story.

## Requirements

The agent rule:

- R-FRONTAGENTS-01: `skills/compound-routine/SKILL.md` gains `## Frontmatter`, holding the read and write rule of §Boundaries; it links `references/frontmatter.md` and copies none of its keys, order, quoting or status sets.
- R-FRONTAGENTS-02: A document has a block when its line 1 is `---`; a key is read only inside the block, a marker only in the header zone.
- R-FRONTAGENTS-03: Read: the key first, the mapped marker when the key is absent or empty, key by key; the block wins over a different marker; a composite status reads by pieces; `LANDED` reads `SUBMITTED`, `READY` reads `ACTIVE`.
- R-FRONTAGENTS-04: Create: a new `.epic`, `.story`, `.design`, `.brainstorm` or `.fix` opens with the block of its kind, keys English whatever the project language; `.bulk.md` gets none.
- R-FRONTAGENTS-05: Change: one Edit per key line; an absent key inserted at its rank, anchored on the neighbour line; an ambiguous line anchored on the neighbour key; `lastUpdate` set on every update; the block never rewritten whole.
- R-FRONTAGENTS-06: Status change: `statusDate`, `commit`, `branch` removed, then those of the new status written, in one Edit.
- R-FRONTAGENTS-07: A document without a block is edited on its marker line, a dated status in the composite form of `headers.md`; no block is added.
- R-FRONTAGENTS-08: §Frontmatter stays under 1,500 characters; the hook context stays under its cap.
- R-FRONTAGENTS-09: Each `*-method` that reads or writes metadata cites §Frontmatter in one sentence and keeps only its own keys and transitions.

Templates and created documents:

- R-FRONTAGENTS-21: `skills/storyman-method/assets/story.template.md`: the ACTIVE and SUBMITTED blocks of §Boundaries; the infix hard rules move to the preamble; the preamble line on `storyman done` names the status keys.
- R-FRONTAGENTS-22: `skills/designman-method/assets/design.template.md`: the design block, `sources` included.
- R-FRONTAGENTS-23: `skills/epicman-method/assets/epic.template.md`: the epic block; the omission rules of `module` and `dependsOn` move to the preamble.
- R-FRONTAGENTS-24: `skills/bsman-method/SKILL.md` and `skills/brainstorm/SKILL.md` §Format: the brainstorm block replaces the date and `Infix` header lines; `Participants` stays in the body.
- R-FRONTAGENTS-25: `skills/fixman-method/SKILL.md` §The fix document: the fix block replaces the five header lines; the date label chosen by language and the spaced-colon rule go; the missing-Infix stop reads the owner's `infix` per the rule.

Writers:

- R-FRONTAGENTS-41: `skills/storyman-method/SKILL.md`: the `status` key is the story's switch (lifecycle paragraph); submit step 2 sets the design's `status`, `statusDate`, `commit`; step 3 the story's SUBMITTED keys; done the DONE keys with `branch`; §Output names "the status lines of the design doc" as the extra write.
- R-FRONTAGENTS-42: `skills/designman-method/SKILL.md`: the infix is read from the story's `infix` per the rule; §Status ownership and its grammar block show the key lines of DRAFT, APPROVED (with its `Status note:` line) and IMPLEMENTED; the status read by `grep -m1` becomes the `status` key of the block.
- R-FRONTAGENTS-43: `skills/boss-method/SKILL.md`: approval writes `status: APPROVED`, `statusDate` and `Status note: validated by boss[ atw]` (lines 211, 223, 247 today); epic pick reads `dependsOn` and `epic` per the rule.
- R-FRONTAGENTS-44: `skills/epicman-method/SKILL.md`: `done` changes a story's status keys only; the header date is `lastUpdate`; `module` and `dependsOn` are keys, omitted when empty; a dependency is confirmed by the `epic` value read per the rule; mode 1 on an existing epic without a block keeps its markers.
- R-FRONTAGENTS-45: `skills/codeman-method/SKILL.md` and `skills/tddman-method/SKILL.md`: the fix document flips to CLOSED through its `status` key.

Readers:

- R-FRONTAGENTS-61: `skills/compound-routine/SKILL.md` §nxt reads the status of each story and design per the rule, both formats in the same project.
- R-FRONTAGENTS-62: `skills/doneman-method/SKILL.md` §1: the story's and the designs' statuses read per the rule.
- R-FRONTAGENTS-63: `skills/wkman-method/SKILL.md`: epic lookup (step 2), story of an epic and status for close read `epic` and `status` per the rule; its `sh` and PowerShell commands match the key inside the block and the marker in the header zone.
- R-FRONTAGENTS-64: `skills/boss-method/references/roadmap.md` (`module`), `skills/boss-method/references/prepare.md` (`owner`), `skills/bulkman-method/SKILL.md` (`status`), `skills/open-question/SKILL.md` (brainstorm `infix`) name the key.

References, glossary, README:

- R-FRONTAGENTS-81: `skills/compound-routine/references/headers.md` §Project language follows §Boundaries.
- R-FRONTAGENTS-82: `headers.md`: the date labels, `doneStatus`, `submittedStatus`, `onBranch` and the shared bold markers are marked as read in fallback and edited only on a document without a block, mapped to keys by `frontmatter.md`.
- R-FRONTAGENTS-83: `skills/compound-routine/references/ubiquitous-language.md`: Infix, Status, epic (module, dependencies) and approve name the keys; Status is the `status` key, the marker in fallback.
- R-FRONTAGENTS-84: `skills/compound-routine/references/progress.md`: `<STATUS>` copies the `status` key; the block header is never a status.
- R-FRONTAGENTS-85: `README.md` §First steps (approve a design) and §boss (`dependsOn`) name the keys; §Skills says `headers.md` holds the fallback markers.
- R-FRONTAGENTS-86: Unchanged: `references/frontmatter.md`, `agents/*.md` (no marker today), `skills/frontmatter/`, every Go source.
- R-FRONTAGENTS-87: The story's grep lists only `frontmatter.md`, `headers.md` and the bulk format of `skills/designman-method/references/bulk.md`, whose two bold lines document what `go/internal/bulker/render.go` writes; bulker and the bulk stay unchanged.

## Acceptance Criteria

- AC-FRONTAGENTS-1 : Given les templates story, design et epic, et les consignes de bsman et fixman, When un agent crée un document, Then le haut du fichier est le bloc frontmatter de son type, aux clés de la référence, sans ligne grasse de métadonnée
- AC-FRONTAGENTS-2 : Given un document au frontmatter, When un agent change le statut, la date ou le commit, Then il modifie ou insère les seules lignes de clés concernées par Edit, sans réécrire le bloc ni le corps ; une story ACTIVE passée SUBMITTED gagne `statusDate` et `commit` à leur rang, une story rouverte les perd avec `branch`
- AC-FRONTAGENTS-3 : Given un document au frontmatter, When nxt, doneman ou un autre lecteur cherche statut, infix ou epic, Then il lit la clé du frontmatter et ne consulte le marqueur gras que si la clé manque ou est vide, clé par clé
- AC-FRONTAGENTS-4 : Given un document non migré, aux seuls marqueurs gras, When un lecteur le lit, Then il trouve les mêmes valeurs par le marqueur en repli, y compris le statut composite `SUBMITTED (date, commit sha)` lu par morceaux ; un agent qui le met à jour édite la ligne grasse et n'ajoute pas de bloc ; un projet mêlant documents neufs et anciens se lit sans distinguer les formats
- AC-FRONTAGENTS-5 : Given la commande `grep -rnE '\*\*(Status|Infix|Epic|Feature|Version|Dernière mise à jour|Last update) ?:' skills agents README.md`, When on la lance, Then toute ligne restante est dans `frontmatter.md`, `headers.md`, le format du bulk de `skills/designman-method/references/bulk.md`, une ligne de repli de lecture (marquée du mot « repli ») ou un exemple de migration
- AC-FRONTAGENTS-6 : Given les cas limites, When ils sont rejoués, Then un document aux deux formats de valeurs différentes lit le frontmatter ; un statut `LANDED` ou `READY` se lit `SUBMITTED` ou `ACTIVE` ; un `.bulk.md` ne reçoit aucun frontmatter ; les clés restent anglaises quelle que soit la langue du projet
- AC-FRONTAGENTS-7 : Given un projet dont les documents n'ont plus de ligne `**Dernière mise à jour :**`, When un agent détermine la langue, Then il la trouve par la série d'en-têtes de la story, puis de l'épic, puis du README

Edge cases to test:

- A story SUBMITTED moved to DONE gains `branch` after `commit`; a DONE story reopened to ACTIVE loses `statusDate`, `commit` and `branch`, the body untouched.
- A block with `status:` empty and a header-zone `**Status :**` carrying a value: the marker answers.
- A block with `infix` but no `epic`, the header zone carrying `**Epic :**`: the epic comes from the marker, the infix from the block.
- A non-migrated design whose body shows a `status: DRAFT` example: its status comes from the marker, never from the example.
- A design with a block whose body shows `status: DRAFT`: the approval Edit changes the block line only.
- A French project: a new story carries English keys and French body headers; its language reads from `## Contexte & objectif`.
- A non-migrated story reaching SUBMITTED keeps its bold line, written `SUBMITTED (AAAA-MM-JJ, commit abc1234)` in a French document.

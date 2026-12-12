---
feature: infix-grammar
infix: INFIXGRAMMAR
status: IMPLEMENTED
statusDate: '2026-12-12'
commit: 'eb41a1c'
sources: '[story](infix-grammar.story.md), [brainstorm](infix-grammar.brainstorm.md), [epic](../agent-iteration-3.epic.md)'
---

# Design: one infix rule, tied to the slug

Status note: validated by boss atw

## Goal

A new package `internal/infix` of module `go` holds the infix rule in code (at least 5 letters, at most 18 characters, uppercase words joined by single underscores) and the slug to infix derivation both ways. `internal/bulker` validates with it; the four key readers of `internal/harness` read keys through its tolerant shape. Five prose texts state the same rule, `ubiquitous-language.md` being the reference. The why is in the [story](infix-grammar.story.md).

## Boundaries

```likec4
specification {
  element package
  tag new
  tag modified
}
model {
  bulker = package 'internal/bulker' {
    #modified
  }
  harness = package 'internal/harness' {
    #modified
  }
  infix = package 'internal/infix' {
    #new
  }
  bulker -> infix 'library'
  harness -> infix 'library'
}
```

- library API of package `internal/infix` in module `go` — new

Client code: packages `internal/bulker` and `internal/harness`. Go realizes the interface below as package-level functions and constants: `infix.Valid`, `infix.ValidSlug`, `infix.FromSlug`, `infix.ToSlug`, `infix.Shape`, `infix.Loose`, `infix.Rule`.

Types: none; infixes and slugs are plain strings.

Interfaces:

```ts
interface InfixGrammar {
  /** the rule: [A-Z] words joined by single "_", none leading, trailing or doubled; >= 5 letters; <= 18 characters, "_" included */
  valid(s: string): boolean;
  /** the slug side: [a-z] words joined by single "-", same counts, no digit */
  validSlug(s: string): boolean;
  /** "skyscraper-watch" -> ["SKYSCRAPER_WATCH", true]; ["", false] when !validSlug(slug) */
  fromSlug(slug: string): [string, boolean];
  /** "SKYSCRAPER_WATCH" -> ["skyscraper-watch", true]; ["", false] when !valid(infix) */
  toSlug(infix: string): [string, boolean];
}

/** regexp source, strict shape without counts: "[A-Z]+(?:_[A-Z]+)*" */
const SHAPE: string;
/** regexp source, tolerant key reading: "[A-Za-z0-9]+(?:_[A-Za-z0-9]+)*" */
const LOOSE: string;
/** the rule in one line, quoted by every message that refuses an infix */
const RULE = "at least 5 letters, at most 18 characters, uppercase letters, an underscore only between two words";
```

Guarantees:

- Every legacy infix (`^[A-Z]{5,15}$`) is `valid`.
- For every `s` with `validSlug(s)`: `toSlug(fromSlug(s)) == s`; for every `i` with `valid(i)`: `fromSlug(toSlug(i)) == i`.
- A string matching `SHAPE` also matches `LOOSE`: every key bulker accepts, the harness reads.
- Neither source contains `-`: a key `<PREFIX>-<infix>-<n>` always splits into three fields.
- No panic, no error value: a refusal is `false`. The package imports the standard library only.

Client code, in package `internal/bulker` (`frontmatterInfix`):

```ts
import { valid, RULE } from 'internal/infix';

if (!valid(value)) {
  return ["", [`${path}: frontmatter infix "${value}" breaks the infix rule: ${RULE} — infix read from the body`]];
}
```

Client code, in package `internal/harness` (`doc.go`):

```ts
import { LOOSE } from 'internal/infix';

const acKey = new RegExp(`AC-${LOOSE}-[0-9]+`);
```

- CLI API of app `rbc` — modified

Same invocations, same exit codes, same output formats; keys whose infix carries underscores are now read, and the bulker warning gives the new rule.

```
rbc bulker <target> [--json] [--dry-run]
  reads Gap-<INFIX>-n and OQ-<INFIX>-n under the rule: OQ-AGENT_LEVELS-2 is an entry head, OQ-ABCD-1 stays an ordinary line
  warning on a frontmatter infix outside the rule, run not stopped:
    <path>: frontmatter infix "<value>" breaks the infix rule: at least 5 letters, at most 18 characters, uppercase letters, an underscore only between two words — infix read from the body
rbc harness check doc <path> [--dropped <AC key>,<AC key>]
  "lost AC-AGENT_LEVELS-1" reported like "lost AC-AGENTLEVELS-1"
rbc harness check fixes <path>
  reads "## FIX-AGENT_LEVELS-1" and "submitted with fix FIX-AGENT_LEVELS-1"
rbc harness replay …
  the report reads the entry heads OQ-AGENT_LEVELS-2 and Gap-AGENT_LEVELS-3
```

No reader of module `go` reads `R-` keys; `R-AGENT_LEVELS-01` is recognized by none, as `R-AGENTLEVELS-01` today.

## Technical Constraints

- Go 1.23, package `regexp` (RE2): no lookahead, no backreference. The letter count and the 18-character ceiling cannot sit in one regexp with the word structure; `SHAPE` carries the structure, `valid` checks the counts. A reader that embeds `SHAPE` in a larger regexp checks the captured infix with `valid` afterwards.
- ASCII only: `len` counts characters. Non-Latin alphabets are out of scope.
- `go/bin/` holds committed executables: sources changed, so `go run ./cmd/build build` rebuilds them and `fingerprint.txt` (go/README.md).

## Requirements

### Package `internal/infix`

- R-INFIXGRAMMAR-01: `valid` accepts exactly the rule: uppercase words joined by single underscores, at least 5 letters, at most 18 characters underscores included, any number of underscores.
- R-INFIXGRAMMAR-02: `validSlug` accepts exactly the slug side: lowercase words joined by single hyphens, at least 5 letters, at most 18 characters hyphens included, no digit.
- R-INFIXGRAMMAR-03: `fromSlug` uppercases and turns `-` into `_`; `toSlug` lowercases and turns `_` into `-`; each refuses an input outside its grammar.
- R-INFIXGRAMMAR-04: `RULE` is the single code statement of the rule; every message refusing an infix quotes it.

### Package `internal/bulker`

- R-INFIXGRAMMAR-21: `frontmatterInfix` accepts a value `valid` accepts; any other value gives the warning of the CLI definition and the infix is read from the body.
- R-INFIXGRAMMAR-22: `keySource` builds its infix field from `SHAPE`; `parseHeadLine` and `parseKey` treat a key whose infix `valid` refuses as no key, which is today's reading of `OQ-ABCD-1`.
- R-INFIXGRAMMAR-23: `boldInfixRe` captures `SHAPE`, then `valid` filters, so `**Infix :**` reads under the same rule.
- R-INFIXGRAMMAR-24: `epicInfixRe` has no reader in the package and is deleted.

### Package `internal/harness`

- R-INFIXGRAMMAR-41: `acKey`, `fixHead`, `submittedFix` and `entryHead` build their infix field from `LOOSE`; they never apply `valid`, so a document of `__done/` with digits in its keys is read as today. `acKey` thus also reads lowercase AC keys (`AC-foo-1` becomes tracked); none exists under `features/`.

### Prose

- R-INFIXGRAMMAR-61: `skills/compound-routine/references/ubiquitous-language.md` §Identifiers holds the reference statement: uppercase words joined by single underscores, none leading, trailing or doubled; at least 5 letters, at most 18 characters underscores included; never initials; the slug of the document's files is the infix in lowercase with `_` turned into `-`, and back (`SKYSCRAPER_WATCH`, `skyscraper-watch`); each document carries the infix of its own slug, a brainstorm, design, bulk or fix its owner's; documents created before the rule keep their frontmatter `infix`.
- R-INFIXGRAMMAR-62: `agents/epicman.md` §The Infix of the epic states the same rule, links the reference, and derives the epic infix from the epic slug at creation; a name the slug grammar refuses is shortened, or its digit removed, before the slug is written.
- R-INFIXGRAMMAR-63: `agents/storyman.md`, where it sets the default path and the slug, states the same rule for a new story: slug under the grammar, `infix` key written with the value derived from it.
- R-INFIXGRAMMAR-64: `references/storyman/story.template.md` replaces its Infix hard rule with the same rule and the example `SKYSCRAPER_WATCH` / `skyscraper-watch`.
- R-INFIXGRAMMAR-65: `go/internal/bulker/README.md` §Infix states the grammar bulker reads and that `<slug>.bulk.md` is found from the epic infix by the derivation.
- R-INFIXGRAMMAR-66: `grep "5 to 15\|5 à 15"` finds nothing in `agents/`, `skills/`, `references/` and `go/`, the expected message of `go/internal/bulker/infix_test.go` included.

### Non-regression

- R-INFIXGRAMMAR-81: the output of `rbc harness check doc` on every story and design of `features/`, and of `rbc bulker --dry-run --json` on every epic folder of `features/`, is captured before the code change and is identical after it.

## Acceptance Criteria

- AC-INFIXGRAMMAR-1 : Given la règle d'écriture d'un INFIX, When on lit `agents/epicman.md`, `agents/storyman.md`, `ubiquitous-language.md`, `story.template.md` et `bulker/README.md`, Then chacun énonce la même règle (5 lettres au moins, 18 caractères au plus underscores compris, sans limite sur les underscores entre deux mots, jamais des initiales, infix et slug en relation bijective), et `grep "5 to 15\|5 à 15"` ne trouve plus rien dans `agents/`, `skills/`, `references/` et `go/`.
- AC-INFIXGRAMMAR-2 : Given un `infix` de frontmatter, When bulker le lit, Then `REGPROVISION`, `AGENT_LEVELS`, `A_B_C_D_EFGHI` et un nom de 18 caractères à deux underscores sont acceptés, et sont refusés (avertissement, lecture de l'infix depuis le corps) `ABCD` (4 lettres), `_AGENTLEVELS`, `AGENTLEVELS_`, `AGENT__LEVELS`, `agent_levels`, `A_B_C_D` (4 lettres) et un nom de 19 caractères.
- AC-INFIXGRAMMAR-3 : Given un infix refusé, When bulker avertit, Then le message énonce la nouvelle règle (5 lettres au moins, 18 caractères au plus, underscores entre les mots) et ne contient plus « 15 ».
- AC-INFIXGRAMMAR-4 : Given un infix `AGENT_LEVELS`, When on lit `AC-AGENT_LEVELS-1`, `OQ-AGENT_LEVELS-2`, `Gap-AGENT_LEVELS-3`, `FIX-AGENT_LEVELS-1` et `R-AGENT_LEVELS-01`, Then `harness check doc`, `harness check fixes`, le rapport de replay et bulker les reconnaissent comme ils reconnaissent `AC-AGENTLEVELS-1`, et un test de table le prouve pour chaque lecteur.
- AC-INFIXGRAMMAR-5 : Given les infixes existants du dépôt, When `rbc harness check doc` et `bulker` tournent sur `features/`, Then les résultats sont identiques à ceux d'avant la story, y compris pour les documents de `__done/` et ceux dont l'infix n'est pas bijectif.
- AC-INFIXGRAMMAR-6 : Given les cas limites, When ils sont rejoués, Then un infix de 5 lettres sans underscore, un de 16 lettres à deux underscores (18 caractères), un de 17 caractères à un underscore, un de 5 lettres à plusieurs underscores passent; le tiret reste le séparateur des clés (`OQ-AGENT_LEVELS-2` se découpe en trois champs, jamais plus); un infix de frontmatter hors règle ne bloque pas le run; un infix `A_B_C` (3 lettres) est refusé; deux documents de dossiers différents dont les slugs donnent le même infix gardent chacun leurs clés distinctes par document; un document de `__done/` au slug à chiffre est lu tel quel; un slug qui ne porte aucun infix (`remove-boundaries-gate`, 22 caractères; `agent-iteration-2`, un chiffre) est raccourci par l'agent à la création d'un nouveau document, et un document existant à ce slug reste lu tel quel.
- AC-INFIXGRAMMAR-7 : Given le slug `skyscraper-watch`, When on dérive son infix, Then on obtient `SKYSCRAPER_WATCH`, et la dérivation inverse de `SKYSCRAPER_WATCH` redonne `skyscraper-watch`; Then pour tout slug conforme l'aller-retour redonne le slug de départ, `skyscraper-watch.bulk.md` est le bulk de l'epic d'infix `SKYSCRAPER_WATCH`, et un test de table prouve les deux sens, dont les refus `agent-iteration-2`, `a-b-c` (3 lettres) et un slug de 19 caractères.

Edge cases to test:

- A slug `a-b-c`: 5 characters but 3 letters, refused on both sides.
- An existing document whose frontmatter infix is not its slug's (`AGENTLEAN` for `agent-iteration-2`): keys and bulk read from the frontmatter infix, unchanged.
- Two documents of different folders whose slugs give the same infix: bulker keeps their entries apart by source path.
- A `__done/` document with a digit in its slug or keys: read by the harness as today.

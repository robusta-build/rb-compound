# Story : Lecture et écriture du frontmatter par une bibliothèque YAML Go

**Dernière mise à jour :** 2026-11-28
**Feature :** frontmatter-parser
**Infix :** FRONTPARSER
**Status :** SUBMITTED (2026-11-28, commit a2c99ff)

## Story

En tant que Nicolas, je veux une bibliothèque Go qui lit et écrit le frontmatter des documents Compound, même mal formé, et un skill `rb-compound:frontmatter` qui documente son lancement, afin que la migration, le hook, bulker et les agents partagent un seul lecteur au lieu de chercher des marqueurs gras par `grep`.

## Contexte & objectif

Le package `go/internal/frontmatter` lit le bloc `---` en YAML strict via `go.yaml.in/yaml/v3`, puis, si le YAML est invalide, en repli ligne à ligne `key: value` qui rapporte chaque ligne touchée. Aucune valeur structurée n'est lue. Le skill `rb-compound:frontmatter` reste à écrire.

## Livré

Livré par le commit a2c99ff : le package, la sous-commande `frontmatter` (usage seul) et la dépendance. Non livrés : R-FRONTPARSER-82 et AC-FRONTPARSER-6, le skill `skills/frontmatter/SKILL.md` n'existe pas.

### Exigences

- R-FRONTPARSER-01 : `Parse` reads a block opened by line 1 `---`, after an optional BOM, and closed by the next `---` line; `Body` is every byte after the closing line, unchanged.
- R-FRONTPARSER-02 : A text whose line 1 is not `---` gives an empty `Meta`, its whole text after the BOM as `Body`, and no repair.
- R-FRONTPARSER-03 : An opening `---` with no closing `---` fails with `unclosed-block` on line 1.
- R-FRONTPARSER-04 : The strict pass decodes the block into the node tree; every value is the text of its scalar as written, quoted values unquoted, never a decoded type.
- R-FRONTPARSER-05 : Entries keep read order; an unknown key read without repair keeps its source line in `Raw`.
- R-FRONTPARSER-06 : An empty value reads as an absent key: no entry.
- R-FRONTPARSER-07 : A structured value fails with `structured-value`, an anchor, alias or tag with `unsupported-yaml`, both on the key's line, in the strict pass and in the line pass.
- R-FRONTPARSER-08 : `Parse` writes nothing, opens no file and holds no state.
- R-FRONTPARSER-21 : When the strict pass fails, each block line is read alone; a line YAML does not read as the same `key: value` is split at its first `:` and reported `repaired`.
- R-FRONTPARSER-22 : A line without `:`, or whose text before the first `:` is not a key, fails with `not-key-value` naming it, and the read applies no other repair.
- R-FRONTPARSER-23 : For a repeated key the first value wins; each later line is reported `repeated-key`.
- R-FRONTPARSER-24 : A comment line is dropped and reported `comment`; a trailing ` #` comment outside quotes is removed from the value and its line reported `comment`.
- R-FRONTPARSER-25 : A blank line is dropped and reported `blank`; an empty-value line is dropped and reported `empty-value`.
- R-FRONTPARSER-26 : Each repair carries its file line number and its source text without line ending; repairs come in line order.
- R-FRONTPARSER-41 : `Stringify` writes the known keys in the order of `Keys()`, then the unknown keys in `Meta` order; an entry with `Raw` is written as `Raw`, any other as `key: value`.
- R-FRONTPARSER-42 : A value is single-quoted, an inner `'` doubled, always for `lastUpdate`, `statusDate`, `commit`, `branch` and `sources`; for another key when its plain form starts with an indicator (`-?:,[]{}#&*!|>'"%@` or a backtick), contains `: ` or ` #`, ends with `:`, or starts or ends with a space.
- R-FRONTPARSER-43 : An empty `Meta` writes no block: the BOM if read, then `Body`.
- R-FRONTPARSER-44 : `Parse(Stringify(doc))` returns the same `Meta` and `Body` and no repair; `Stringify(Parse(t))` equals a canonical `t` byte for byte.
- R-FRONTPARSER-45 : `Stringify` fails, writing nothing, on a key outside the key grammar, a repeated key or a value holding a line break.
- R-FRONTPARSER-61 : The BOM is written back when it was read, and only then.
- R-FRONTPARSER-62 : The block is written with the line ending of the opening `---` read; without a block read, with the first line ending of `Body`, LF when `Body` has none.
- R-FRONTPARSER-63 : A closing `---` read as the last line without a line ending gives an empty `Body`, and is written back without a line ending while `Body` stays empty.
- R-FRONTPARSER-81 : `rb-compound frontmatter`, with or without arguments, prints its usage on stderr and exits 1.
- R-FRONTPARSER-83 : `go.yaml.in/yaml/v3` v3.0.6 is the module's only dependency outside the standard library, imported by `internal/frontmatter` only; `go/bin/` is rebuilt with it.

### Acceptance Criteria

- AC-FRONTPARSER-1 : Given un document dont l'en-tête est un frontmatter valide, When on le lit, Then on obtient les clés connues comme texte (un sha `1e10234`, une branche `no` ou `null`, une date, reviennent tels …
- AC-FRONTPARSER-2 : Given des métadonnées lues, When on les réécrit, Then les clés connues suivent l'ordre du schéma, suivies des clés inconnues dans leur ordre de lecture et telles qu'écrites ; `lastUpdate`, `statusDate`, …
- AC-FRONTPARSER-3 : Given un frontmatter mal formé (`status:ACTIVE`, valeur non quotée contenant `: `, YAML invalide, clé répétée, ligne `# commentaire`, commentaire en fin de valeur `status: ACTIVE # old`), When on le lit, …
- AC-FRONTPARSER-4 : Given une valeur structurée (liste, objet, valeur sur plusieurs lignes), dans un bloc valide ou déjà mal formé, When on lit le document, Then la lecture échoue en nommant la ligne, au lieu de la déformer
- AC-FRONTPARSER-5 : Given un fichier avec fins de ligne CRLF ou un BOM, y compris un frontmatter CRLF suivi d'un corps LF, When on le lit puis le réécrit, Then le corps, les fins de ligne et l'absence ou la présence du BOM …
- AC-FRONTPARSER-6 : Given le skill `rb-compound:frontmatter`, When un utilisateur sous macOS, Linux ou Windows le charge, Then il y lit la commande de lancement de l'exécutable pour son OS, sans shell, et ce que la …
- AC-FRONTPARSER-7 : Given les cas limites métier, When ils sont rejoués, Then un fichier sans frontmatter donne des métadonnées vides et son corps entier, et une écriture l'ajoute en tête ; une première ligne `---` sans …

## Boundaries

Zoom : le package `frontmatter` du module `go`, et son entrée dans l'exécutable.

### library API of package `frontmatter` in module `go` — delivered

Client code : packages `bulker` et `hook` (stories suivantes), commandes `migrate` et `check` (`frontmatter-migrate`). Aucun client aujourd'hui.

```ts
type Entry = {{ key: string, value: string, raw?: string }}  // raw: ligne d'origine, clé inconnue lue sans réparation
type Meta = Entry[]               // ordonnée, valeurs lues comme texte ; Get, Set, Delete
type Document = {{ meta: Meta, body: string }}
type Repair = {{ line: number, text: string }}  // plus un code (repaired, comment, blank, ...)

Parse(text: string): [Document, Repair[], error]   // LineError nomme la ligne
Stringify(doc: Document): [string, error]
Keys(): string[]                  // les 14 clés du schéma, dans l'ordre
```

### CLI API of package `frontmatter` — delivered

- Sous-commande `frontmatter` de l'exécutable `rb-compound`, via `internal/cli` : avec ou sans argument, usage sur stderr, code 1. `migrate` et `check` arrivent avec `frontmatter-migrate`.

## Décisions

- 2026-11-28 — Submit sans le skill `rb-compound:frontmatter` : R-FRONTPARSER-82 et AC-FRONTPARSER-6 restent dus. Why : le commit d'implémentation ne le contient pas et docman n'écrit pas de skill.

## Documentation updates

- changed `go/README.md` — le package `internal/frontmatter`, la sous-commande et la dépendance
- changed `go/go.archi.md` — idem, via archiman
- changed `skills/compound-routine/references/frontmatter.md` — lecture tolérante, réparation, citation des valeurs, 14 clés quel que soit le type
- changed `README.md` §License — notice de `go.yaml.in/yaml/v3`
- créer le skill `skills/frontmatter/SKILL.md` — pourquoi : donne à Nicolas la commande documentée de lancement, Windows compris
- changer `README.md` §Skills — pourquoi : le skill `frontmatter` y est listé
- changer `README.md` §Compatibility — pourquoi : « No hook or skill calls it yet » devient faux quand le skill existe
- changer `rb-compound.archi.md` — pourquoi : le nombre de skills et le module `go`, qui ne se limite plus à `version` (`archiman root`)

## Dependencies

- Dep 1 : `frontmatter-schema` et `frontmatter-go`, livrées, lifted
- Dep 2 : cette story bloque `frontmatter-migrate`, `frontmatter-hook` et `frontmatter-bulker` (Batch B4)
- Dep 3 : les binaires de `go/bin/` sont à reconstruire quand les sources changent (empreinte)

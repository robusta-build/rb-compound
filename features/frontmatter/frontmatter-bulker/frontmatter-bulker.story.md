# Story : bulker réécrit en Go, lisant le frontmatter

**Dernière mise à jour :** 2026-11-28
**Feature :** frontmatter-bulker
**Infix :** FRONTBULKER
**Status :** SUBMITTED (2026-11-28, commit 2dcec6d)

## Story

En tant que Nicolas, je veux que `bulker` soit la sous-commande `bulker` de l'exécutable Go `rb-compound`, et qu'il lise la clé `infix` du frontmatter, afin de lancer le tour de bulk sans Node, sur Windows comme ailleurs, et de ne plus dépendre de `@masala/parser`.

## Contexte & objectif

`bulker` tournait en TypeScript sous Node 20.11, absent des machines des développeurs. Il est porté dans `go/internal/bulker` avec le même comportement ; seul l'infix d'un document vient désormais de la clé `infix` du frontmatter, le marqueur gras en repli.

## Livré

### Exigences

- R-FRONTBULKER-01 : `cmd/rb-compound` registers `bulker.Command{}` after `frontmatter`; `rb-compound bulker` runs the package, nothing else changes in `cmd/rb-compound` or `internal/cli`.
- R-FRONTBULKER-02 : `Command.Run` parses its arguments as `parseArgv` does (flags anywhere, `-h`, `-V`, hidden `refresh`, exactly one target) and prints `USAGE` and `0.6.0` byte for byte; a usage error prints `<error>\n\n<USAGE>` on stderr and returns 1.
- R-FRONTBULKER-03 : The prose report is the one of `renderReport`, the JSON report the one of `JSON.stringify(report, null, 2)`, both followed by `\n`; on a non-zero exit without `--json`, the warnings go to stderr.
- R-FRONTBULKER-04 : A zero `Command` reads the working directory and today's UTC date; set fields replace them.
- R-FRONTBULKER-05 : The skill `bulkman-method` launches the platform entry as written in §Boundaries, without Node, and stops on an entry exit 126 or 127.
- R-FRONTBULKER-21 : The target is resolved as `resolveTarget` does: project boundary from `Cwd`, symlinks followed, refusal with exit 2 before any file content is read, an epic folder, an `.epic.md` or a `.bulk.md`, either separator.
- R-FRONTBULKER-22 : The scan keeps the suffixes and skipped folders of `scan.ts` and `doc-kind.ts` (`.prd.md` read as a design, `.fix.md` not scanned).
- R-FRONTBULKER-23 : Scan order and source order use the English collation of §Technical Constraints, the epic first.
- R-FRONTBULKER-24 : Every write goes through a temp sibling then a rename; a failure returns exit 4 with the failed path and the files already replaced; `--dry-run` writes nothing and returns the real report.
- R-FRONTBULKER-41 : `Gather` reproduces `runRefresh`: the bulk rendered from the sources byte for byte, the same removal rule, `unchanged` with its stamp and mtime on an identical rerun, deletion of an empty bulk, refusal with exit 1 over an unreadable bulk.
- R-FRONTBULKER-42 : `Resolve` reproduces `runResolve`: preflight over the bulk and the sources (`no-key`, `drift`, unparsable document) returning 3 with nothing written, copy into the empty `Resolution:` line, re-parse of the copied sources, rebuild, sources written before the bulk, the same follow-up lines.
- R-FRONTBULKER-43 : A bulk written by the TypeScript version is read by `Resolve` as its own: the bulk format does not change.
- R-FRONTBULKER-44 : Outside the copied `Resolution` lines, a source keeps every byte, its line endings and its BOM, frontmatter included.
- R-FRONTBULKER-61 : The infix of a document follows the four rules of §Boundaries, frontmatter first; the bulk headings `# Epic <INFIX>` and `## Story <INFIX>` use it, the entry keys stay as written.
- R-FRONTBULKER-62 : A frontmatter `Parse` refuses, or an `infix` value outside the infix grammar, adds one warning naming the document and falls back to the body; the document is neither skipped nor unparsable, the exit code does not change.
- R-FRONTBULKER-63 : `bulker` ignores the repairs of `Parse` and never writes a frontmatter.
- R-FRONTBULKER-81 : Before any deletion, the TypeScript version, run once with the date `2026-08-08`, produces for each of the five corpus folders the bulk and the JSON report of a gathering, and for `design-pipeline-epic` keyed as the TypeScript suite keys it, one `resolve` round: bulk with filled Resolutions in, sources, bulk and JSON report out. The project root in the reports is replaced by a placeholder. Corpus and outputs are frozen in `go/internal/bulker/testdata/`; the generator lives in `bulker/test/` and is deleted with it.
- R-FRONTBULKER-82 : The Go tests replay the frozen outputs byte for byte, then the same corpus with a frontmatter `infix` added, with the bold markers removed and the frontmatter kept, and with a frontmatter `infix` differing from the bold marker and the keys. Variants are built by the test with `frontmatter.Stringify`, not stored.
- R-FRONTBULKER-83 : The guarantees of `bulker/README.md` §What you can rely on and the exit codes 0 to 4 are replayed as Go tests; the `@masala` grammar tests are not ported.
- R-FRONTBULKER-84 : `bulker/`, `skills/bulkman-method/scripts/` and every `@masala` reference outside `features/` are deleted; no `node` launch of `bulker` remains.
- R-FRONTBULKER-85 : `go.mod` and `go.sum` gain `golang.org/x/text`, imported by `internal/bulker` only; `go/bin/` is rebuilt, at the submit of the second delivered of this story and `frontmatter-hook` (story Dep 2).

### Acceptance Criteria

- AC-FRONTBULKER-1 : Given les documents du corpus, avec leurs marqueurs gras seuls puis avec un frontmatter `infix` (et un epic entièrement migré), When `bulker <target>` rassemble les entrées à date égale, Then le bulk est le même, octet pour octet, que celui de la version TypeScript, ou que celui d'avant la migration.
- AC-FRONTBULKER-2 : Given un epic aux marqueurs gras seuls, ou un mélange de documents migrés et non migrés, When `bulker` tourne, Then chaque document est lu comme avant ; si un document porte les deux, ou si l'infix du frontmatter diffère de celui des clés des entrées, le frontmatter l'emporte et le bulk montre les entrées sous cet infix, sans échec.
- AC-FRONTBULKER-3 : Given un bulk aux Resolutions remplies, y compris écrit par la version TypeScript, When `bulker resolve <target>` tourne, Then les Resolutions sont copiées dans leurs sources comme avant, le bulk est reconstruit, le rapport et les suivis (`storyman update …`) sont ceux d'aujourd'hui, un second `resolve` n'écrit rien, et un préflight en échec sur une source n'écrit ni source ni bulk (code 3).
- AC-FRONTBULKER-4 : Given les options et les codes de sortie, When `--json`, `--dry-run`, `--help` et `--version` sont passés, Then ils se comportent comme avant, `--version` affiche `0.6.0`, et les codes 0 à 4 gardent leur sens (usage, hors projet, préflight sans écriture, échec d'écriture).
- AC-FRONTBULKER-5 : Given le skill `bulkman-method`, When l'agent `rb-compound:bulkman` lance un tour, Then il appelle `go/bin/rb-compound bulker` par l'entrée de la plateforme, sans Node ni script `.mjs`, et le dépôt ne contient plus de TypeScript de `bulker`.
- AC-FRONTBULKER-6 : Given les cas limites, When ils sont rejoués, Then un frontmatter que `Parse` refuse ne fait pas échouer le document, l'infix passe au marqueur gras, le rapport porte un avertissement qui nomme le document et le code reste 0 ; un fichier CRLF ou avec BOM garde ses octets hors de la ligne `Resolution` copiée ; une cible hors du projet, y compris par lien symbolique, est refusée avant toute lecture (code 2), et une cible aux antislashs sous Windows est résolue comme avant ; un document sans section reste ignoré.

## Boundaries

Zoom : les packages du plugin. Aucun `roadmap.yaml` : pas de module déclaré.

### CLI API of subcommand `bulker` — rewritten in Go

Client code: skill `bulkman-method` (agent `rb-compound:bulkman`), Nicolas à la main.

```
go/bin/rb-compound bulker <target> [--json] [--dry-run]
go/bin/rb-compound bulker resolve <target> [--json] [--dry-run]
go/bin/rb-compound bulker --help | --version
```

Syntaxe, rapport (`--json`, `version: 2`) et codes de sortie 0 à 4 inchangés.

### library API of package `internal/bulker` — rewritten in Go

Client code: `cmd/rb-compound`. Noms livrés : `Command` (`Name`, `Run`), `Options`, `Report`, `Gather` et `Resolve` (sans erreur retournée, tout résultat est un `Report` et son `ExitCode`).

### library API of package `frontmatter` — used, unchanged

`Parse` et `Meta.Get`. Aucune écriture : `bulker` n'écrit jamais le frontmatter d'une source.

## Décisions

- 2026-11-28 — L'infix se lit dans l'ordre : clé `infix` du frontmatter, marqueur gras, clés des entrées. Pourquoi : le frontmatter est la source de la migration, le marqueur gras reste lu pour les documents non migrés.
- 2026-11-28 — L'ordre des sources reproduit la collation anglaise ICU de la version TypeScript par `golang.org/x/text/collate`. Pourquoi : un tri par octets ou une casse repliée à la main change l'ordre du bulk.

## Documentation updates

- changed `go/internal/bulker/README.md` (ancien `bulker/README.md`, réécrit) — plus de Node ni de build npm
- changed `skills/bulkman-method/SKILL.md` — lancement par `go/bin/rb-compound bulker` (fait dans le commit d'implémentation)
- changed `go/README.md` and `go/go.archi.md` — sous-commande `bulker`, package `internal/bulker`
- changed `README.md` §bulker et licence, `rb-compound.archi.md` — plus de Node ni de `@masala` pour `bulker`
- changed `agents/bulkman.md` — la commande lancée n'est plus `node`
- changed `skills/compound-routine/references/ubiquitous-language.md` §edit — renvoie à `go/internal/bulker/edit.go`

## Dépendances

- Dep 1 : `frontmatter-go` et `frontmatter-parser` (package), livrés — lifted
- Dep 2 : `frontmatter-hook` partage `go/internal/cli`, `cmd/rb-compound` et `go/bin/`, livré — lifted
- Dep 3 : `frontmatter-agents` dépend de cette story pour les skills ; `frontmatter-migrate` est indépendante.

# Story : bulker réécrit en Go, lisant le frontmatter

**Dernière mise à jour :** 2026-11-28
**Feature :** frontmatter-bulker
**Infix :** FRONTBULKER
**Status :** ACTIVE

## Story

En tant que Nicolas, je veux que `bulker` soit la sous-commande `bulker` de l'exécutable Go `rb-compound`, et qu'il lise la clé `infix` du frontmatter, afin de lancer le tour de bulk sans Node, sur Windows comme ailleurs, et de ne plus dépendre de `@masala/parser`.

## Contexte & objectif

`bulker` (TypeScript dans `bulker/`, construit en `skills/bulkman-method/scripts/bulker.mjs` avec `@masala/parser`) demande Node 20.11, absent des machines des développeurs. La fondation Go (`frontmatter-go`) et le package `frontmatter` (`frontmatter-parser`) sont livrés : `bulker` peut y passer.

Le comportement ne change pas : mêmes commandes, mêmes rapports, mêmes codes de sortie, mêmes garanties (sources vérité, écriture atomique, préflight de `resolve`, fins de ligne et BOM conservés). Seul changement de lecture : l'infix d'un document vient de la clé `infix` du frontmatter, le marqueur gras `**Infix :**` en repli, puis les clés des entrées, comme aujourd'hui.

## Ce qui change pour le lancement

- Le skill `bulkman-method` lance `go/bin/rb-compound bulker` (`go/bin/rb-compound.exe bulker` sous Windows) à la place de `node …/bulker.mjs` ; le contrôle `node --version` disparaît.
- `bulker/` (sources TypeScript, `package.json`), `skills/bulkman-method/scripts/` et `@masala/parser` sont supprimés.
- Avant toute suppression, la version TypeScript produit une fois les bulks de référence du corpus (`bulker/test/fixtures/corpus/`), figés dans `go/internal/bulker/testdata/` avec le corpus.
- Tests Go : le corpus de documents réels et les cas des garanties du README sont rejoués ; les tests de grammaire `@masala` disparaissent avec elle.

## Acceptance Criteria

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

### library API of package `bulker` — rewritten in Go (`go/internal/bulker`)

Client code: `cmd/rb-compound`. Les noms sont une esquisse, fixés par designman.

```go
// Gathers the Open Questions & Gaps of a target into <epic>.bulk.md.
func Gather(target string, opts Options) (Report, error)
// Copies the filled Resolutions of the bulk into their sources, then rebuilds the bulk.
func Resolve(target string, opts Options) (Report, error)
```

Lit l'infix par `frontmatter.Parse` (`Meta.Get("infix")`), repli sur le marqueur gras.

### library API of package `frontmatter` — used, unchanged

`Parse` et `Meta.Get`, livrés par `frontmatter-parser`. Aucune écriture : `bulker` n'écrit jamais le frontmatter d'une source.

## Documentation updates

- move `bulker/README.md` to `go/internal/bulker/README.md` and rewrite it — why: plus de Node, plus de build npm, lancement par l'exécutable Go
- change `skills/bulkman-method/SKILL.md` — why: `allowed-tools` et commandes passent à `go/bin/rb-compound bulker`, le contrôle Node disparaît
- change `go/README.md` and `go/go.archi.md` — why: la sous-commande `bulker` et le package `internal/bulker`
- change `README.md` §Compatibility et §bulker, `rb-compound.archi.md` — why: plus de Node pour `bulker`
- change `agents/bulkman.md` — why: la commande lancée n'est plus `node`
- change `skills/compound-routine/references/ubiquitous-language.md` §edit — why: il cite `edit-document.ts` et `apply-edits.ts`, supprimés avec `bulker/` ; renvoyer au code Go de `go/internal/bulker`

## Dependencies

- Dep 1 : `frontmatter-go` et `frontmatter-parser` (package), livrés.
- Dep 2 : `frontmatter-hook` ajoute la sous-commande `hook` au même exécutable ; les deux stories touchent `go/internal/cli` et `cmd/rb-compound`, et les binaires `go/bin/` sont reconstruits au submit de la seconde livrée.
- Dep 3 : `frontmatter-agents` dépend de cette story pour les skills ; `frontmatter-migrate` est indépendante.

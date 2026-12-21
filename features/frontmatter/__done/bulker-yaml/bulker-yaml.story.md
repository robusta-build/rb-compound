---
feature: bulker-yaml
epic: frontmatter
infix: BULKERYAML
status: DONE
statusDate: '2026-12-20'
commit: '4a82a01'
branch: 'epic/agent-iteration-4'
resolved: '2026-12-19'
dependsOn: answer-resolve, version-key
---
# Story : bulker écrit le bulk en YAML 0.2 ou en Markdown et convertit dans les deux sens

## Story

En tant que Nicolas, je veux que `rbc bulker` écrive le bulk d'un epic en YAML (format 0.2, avec `--yaml`) ou en Markdown (avec `--markdown`) et convertisse les deux formes par du code, et que seul `rbc:bulkman`, parmi les agents, connaisse la forme YAML, afin que les clients externes, les humains et les agents partagent un même contenu sans conversion faite par un agent, et que le reste de la routine ne connaisse que le bulk et sa forme Markdown.

## Contexte & objectif

bulker a un modèle unique du bulk et deux formes qu'il écrit et convertit lui-même : YAML 0.2 (`<epic>.bulk.yaml`, plat, pour les clients externes) et Markdown (`<epic>.bulk.md`, édité à la main), chaque écriture réconciliant les Answers des formes sur disque, avec une lecture tolérante. Parmi les agents, seul `rbc:bulkman` connaît la forme YAML (`rbc:bulkman <epic> yaml`) ; boss resynchronise par `rbc bulker <epic> --if-exists` sans nommer de forme, donebot supprime chaque `<epic>.bulk.*` à l'archivage.

## Livré

### Requirements

- R-BULKERYAML-01: A gathering writes the forms named by `--yaml`, `--markdown` or both, and every form on disk (R-BULKERYAML-02); `--if-exists` alone names none and writes only the forms on disk. With none of the three options it is refused with exit 1 before any file is read, the message naming the three (AC-BULKERYAML-8). The hidden alias `refresh` follows the same rule.
- R-BULKERYAML-02: Every write of bulker, gathering, conversion or resolve, reads every form on disk before writing anything, then writes the forms asked and every form on disk. A form is written only when its bytes change, its stamps aside (R-BULKERYAML-27, R-BULKERYAML-45). Any refusal of §Boundaries writes nothing.
- R-BULKERYAML-03: Each form is deleted, or not created, when it would hold no entry: a YAML form whose remaining entries are all keyless is deleted while the Markdown form keeps them.
- R-BULKERYAML-04: `--if-exists`, on a gathering as on `resolve`, returns exit 0 at once when no form is on disk: no source read, nothing written, `bulk`, and `bulkYaml` when `--yaml` is named, reported `none`. Without it, with no form on disk, `resolve` gathers into the Markdown form, as today, and never creates the YAML form. `--if-exists` on `convert` is a usage error, exit 1.
- R-BULKERYAML-05: `convert` builds its model from every form on disk, `<bulk file>` included, reads the epic for the header fields and no source document, writes the `--to` form and rewrites every other form on disk.
- R-BULKERYAML-06: `<target>` accepts `<slug>.bulk.yaml` as it accepts `<slug>.bulk.md`; the slug, the epic folder and the project boundary are resolved as today.
- R-BULKERYAML-07: The bulk has one model in package `bulker`, internal; the YAML adapter and the Markdown adapter each parse and render it. `render.go`, `bulkparse.go` and the bulk side of `grammar.go` become the Markdown adapter.
- R-BULKERYAML-21: `<slug>.bulk.yaml` is one YAML 1.2 document, LF, indented by two spaces, with no `---` marker, comment, anchor, alias or tag. Top-level order: `rbc`, `project`, `module`, `epic`, `infix`, `title`, `featureStatement`, `context`, the unknown keys in their read order, `questions`. A field bulker cannot fill is absent.
- R-BULKERYAML-22: An entry carries, in order: `source`, `key`, `question`, `proposition`, `rationale`, `rloq`, `route`, `answer`, `rbc`, then its unknown keys in their read order. A text field is present when its line is in the entry, an empty line giving `""`; `answer` only when filled; `rbc` only when the source document has one, with no warning otherwise.
- R-BULKERYAML-23: `rbc` is a plain scalar. Every other value bulker writes is a string: one line in double quotes, several lines in a literal block with the chomping and indentation indicators the text needs, double quotes when the encoder refuses the block. `no`, `on`, `2026`, `1e10` and `null` stay strings for any YAML reader.
- R-BULKERYAML-24: The value of a field is the text after its separator, minus one leading space when there is one, then its continuation lines, joined by LF; the question is the head line's text after the key, likewise. `rloq` is that text (`"true"`), never a boolean. `source` is the path the Markdown heading records: relative to the bulk, forward slashes.
- R-BULKERYAML-25: Entries follow the order of the Markdown form. A keyless entry never enters the YAML form, nor an entry with a text that is not valid UTF-8; each is named once in the report, by the warning a keyless entry gets today, extended with `left out of the YAML form` when the run writes that form.
- R-BULKERYAML-26: The reading is lenient. A text field reads as the text of its scalar whatever tag YAML resolves (`answer: 2026` reads `2026`); a `!!null` reads absent. `rbc`, `project`, `module`, `epic`, `infix`, `title`, `featureStatement`, `context` and the unknown keys are never checked: absent, of another type or of another version, they read without error, refusal or warning, and no version is compared.
- R-BULKERYAML-27: `rbc` is written with `Options.Version` at each write of the YAML form. The comparison that decides the write reads the file with its own `rbc`, so a run with nothing else to change writes nothing, whatever its version, and `rbc` keeps the version of the last write (AC-BULKERYAML-3).
- R-BULKERYAML-28: `project`, `module` and the unknown keys, of the bulk or of an entry, keep their YAML value, type included; their presentation may change between the forms. Aliases are expanded, anchors and tags dropped. bulker never validates nor produces `project` or `module`.
- R-BULKERYAML-29: A YAML form is unreadable when it is not YAML, repeats a key in one mapping, has a root that is not a mapping, has no `questions` sequence of mappings, has an entry without `source`, `key` or `question`, a text field that is not a scalar, a `key` outside the entry key grammar, or a `key` twice. A top-level `bulkFormat` key is the 0.1 refusal.
- R-BULKERYAML-41: Gathered from the sources, the Markdown form is rendered as today: header, synthesis, sections, entries, separators and texts byte for byte. The reference files of `testdata/golden`, `testdata/resolve` and `testdata/synthetic`, reports included, stay byte for byte, the tests adding `--markdown` to their gatherings (AC-BULKERYAML-7); `testdata/cli` follows the new usage (AC-BULKERYAML-8).
- R-BULKERYAML-42: The Markdown form carries what bulker does not rebuild from the epic, only when present: a `**Yaml:**` line after `**Epic:**` with `project`, `module` and the unknown keys of the bulk, in that order; a `- Yaml:` line after Route and before Answer with the entry's `rbc`, then its unknown keys. Each value is one YAML flow mapping on one line.
- R-BULKERYAML-43: The `Yaml` lines are read in the bulk only: a source document still refuses a `- Yaml:` line as an unrecognised field line. A `Yaml` value that is not a flow mapping makes the Markdown form unreadable, like any line the bulk grammar refuses today.
- R-BULKERYAML-44: Parsing then rendering a Markdown form bulker wrote gives the same bytes: the parse keeps the `Last update`, the epic slug, the `# Epic` infix, the `## Story` names, the separators and the raw texts. Rendered from the YAML form alone, the `# Epic` infix is `infix`, else the infix of the first key; a `## Story` name is the infix of the first key of its group; a field line is `- <Label>:`, then one space and the first line when it is not empty.
- R-BULKERYAML-45: `Last update` keeps its stamp when nothing else changes, as today; a Markdown form created from the YAML takes the run's date.
- R-BULKERYAML-61: An entry is the same across the forms by its key; a keyless entry, which only the Markdown form holds, by its source path and question text.
- R-BULKERYAML-62: An Answer filled in one form is kept. Filled in both and equal once surrounding whitespace is trimmed, the Markdown text is kept; different, the run is refused (`conflict`).
- R-BULKERYAML-63: When both forms carry an entry, its texts and `source` come from the Markdown form, and the unknown keys and `project`, `module` are the union of both, the YAML value winning on a difference. In a gathering and in the rebuild of `resolve`, texts and entry `rbc` come from the sources, as today; in a conversion, from the forms.
- R-BULKERYAML-64: `resolve` applies the filled Answers of the merged forms. Its preflight checks, before any write: the forms readable, no `conflict`, then `no-key`, `drift` (question values compared) and `unrepresentable` on each entry to apply; one edit per entry, as today. The line written is the raw Markdown text when the Answer comes from the Markdown form, else one space and the YAML value, its line breaks giving continuation lines, under the separator the source line already has.
- R-BULKERYAML-65: A YAML text bound for the Markdown form or a source loses its trailing line breaks; one that still holds a blank line, a line the entry grammar reads (an entry head, a field line, a `- Word:` line, a heading), a CR, U+2028 or U+2029 is refused (`unrepresentable`). A run that writes only the YAML form never refuses it. `go/internal/bulker/BULK-FORMAT.md` states this rule for external clients.
- R-BULKERYAML-66: A source Answer already filled wins and is never replaced: the entry leaves both forms and is reported `answered-in-source` when the bulk Answer differs, as today.
- R-BULKERYAML-81: The epic is the `.epic.md` the target resolves to today. `epic` is its frontmatter key `epic`, else the slug of its file; `infix` is its infix read as for a source (frontmatter, bold marker, first key), absent when none. Its frontmatter is never embedded.
- R-BULKERYAML-82: A folder with no epic writes no `epic`, `title`, `featureStatement` nor `context`, with no error or warning; `infix` is then the infix of `<slug>.story.md` when the folder has one, absent otherwise.
- R-BULKERYAML-83: `title` is the first level-1 heading of the epic body, outside fenced blocks: the text after `Epic :` or `Epic:`, the whole text when it has no such prefix, trailing spaces trimmed; `# Epic` alone, or no heading, gives no `title`.
- R-BULKERYAML-84: `featureStatement` is the body of `## Feature Statement`, else of `## Epic`; `context` the body of `## Context`, else of `## Contexte & architecture cible` or `## Context & target architecture`. A body runs from the line after its heading to the next level-1 or level-2 heading outside a fenced block, leading and trailing blank lines dropped, lines joined by LF; empty, it is absent. The new title wins when the epic carries both.
- R-BULKERYAML-85: The legacy titles appear in Go only in this reader and in the Go test data: the exception to AC-EPICSECTIONS-4 that R-EPICSECTIONS-61 leaves to this story.
- R-BULKERYAML-121: The report stays `version: 2`: `bulk` names the Markdown form as today, `bulkYaml`, same shape, the YAML form when the run asks for it or finds it on disk, omitted otherwise, `phase` is `convert` for a conversion, `refused` takes `conflict` and `unrepresentable`, in a refused gathering or conversion too. The prose report adds `bulk yaml: <action> (<path>)` under `bulk:` in the same case.
- R-BULKERYAML-122: An unreadable YAML form and the 0.1 refusal are reported in `unparsable`, path and line, as an unreadable Markdown form is today.
- R-BULKERYAML-141: In `agents/`, `skills/` and `references/`, only `agents/bulkman.md` names the YAML form or `<slug>.bulk.yaml`: `rbc:bulkman <epic>` gathers with `--markdown`, `rbc:bulkman <epic> yaml` with `--yaml`. `agents/boss.md` applies the Answers with `rbc bulker resolve <epic folder> --if-exists` and resyncs with `rbc bulker <epic folder> --if-exists`, naming no form, and commits the bulk whatever its forms; `agents/donebot.md` deletes every `<slug>.bulk.*` of the epic it archives, without the Go. Every call of `rbc bulker` that gathers, in `agents/`, `skills/`, `references/`, `README.md` and `go/`, names its form or `--if-exists`.
- R-BULKERYAML-142: The README of the repository, in a section for external clients, `go/internal/bulker/README.md` and `go/internal/bulker/BULK-FORMAT.md` describe the YAML form and its two accesses, `rbc:bulkman <epic> yaml` and `rbc bulker <epic> --yaml`. They, the usage and messages of `bulker`, and every passage the story writes name no specific client tool and no other project.
- R-BULKERYAML-143: `go/go.archi.md`, `go/cmd/rbc/rbc.archi.md` and `rb-compound.archi.md` list `rbc bulker` as §Boundaries states (the forms, `--if-exists`, `convert`, `<slug>.bulk.yaml` as a target); the implementation updates them, docman does not.
- R-BULKERYAML-161: `harness check clean` counts `<slug>.bulk.yaml` as a Compound document, like `<slug>.bulk.md`: an epic target of `--target` tolerates it, `--classify` classes it `target` under such a target, else `epic:<slug>` of the epic above it. The suffixes of the Compound documents in package `internal/harness` gain `.bulk.yaml`; nothing else of `check clean` changes.

### Acceptance Criteria

- AC-BULKERYAML-1 : Given les entrées en attente d'un epic, When `rbc bulker <epic> --yaml` tourne, Then il écrit `<epic>.bulk.yaml` dans le dossier de l'epic, un document YAML 1.2 sans anchor, alias ni tag, plat (tous les champs au premier niveau, dans l'ordre `rbc`, `project`, `module`, `epic`, `infix`, `title`, `featureStatement`, `context`, puis `questions`), dont bulker écrit `rbc` (la version de l'exécutable, AC-VERSIONKEY-1), `epic`, `infix`, `title`, `featureStatement` et `context` à partir de l'epic (sans y embarquer son frontmatter ; `featureStatement` et `context` pris du nouveau titre de section, sinon de l'ancien, absents quand l'epic n'a ni l'un ni l'autre), et, par entrée, `source`, `key`, `question`, `proposition`, `rationale`, `rloq`, `route` (seulement quand l'entrée porte une ligne Route), `answer` (absent tant que la question est en attente) et `rbc` (la valeur de la clé `rbc` du document source, absente sans avertissement quand il n'en a pas) ; avec `--markdown` il écrit `<epic>.bulk.md` sous son en-tête actuel, avec les mêmes entrées et, seulement quand ils sont présents, les champs que bulker ne reconstruit pas depuis l'epic (`project`, `module`, clés inconnues, `rbc` d'une entrée) ; avec les deux options, les deux fichiers
- AC-BULKERYAML-3 : Given un bulk YAML 0.2, complété par Skyscraper (`project` et `module`, infixes en majuscules, underscores permis, champs connus de bulker) ou portant d'autres clés inconnues, au niveau du bulk ou d'une entrée, When `rbc bulker` le convertit en Markdown puis le reconvertit en YAML (et inversement), ou le rassemble à nouveau après le changement d'une source, Then question, Proposition, Rationale, Rloq, Route et Answer sont inchangées, octet pour octet, `project` et `module` sont conservés avec leur valeur, les clés inconnues aussi avec leur valeur sans erreur ni avertissement, celles d'une entrée tant qu'elle reste au bulk, le `rbc` de chaque entrée reste tel quel, absent compris, `rbc` en tête est réécrit avec la version de bulker quand le fichier change, et un second passage n'écrit rien, même par un bulker d'une autre version, `rbc` gardant la version de la dernière écriture
- AC-BULKERYAML-5 : Given un bulk aux Answers remplies, sous forme YAML, Markdown ou les deux sur disque, When `rbc bulker resolve <epic>` tourne, Then chaque Answer est copiée dans la ligne `Answer:` vide de sa source, comme aujourd'hui (préflight sans écriture, code 3, rapport `version: 2`, une seule édition par entrée), une Answer remplie dans une forme et vide dans l'autre comprise, puis les formes présentes sur disque sont reconstruites, ou supprimées quand plus aucune entrée n'y reste ; un rassemblement ou une conversion lit de même les Answers de chaque forme sur disque et réécrit chaque forme présente en plus de celle demandée, sans perdre une Answer tapée dans l'autre
- AC-BULKERYAML-6 : Given les cas limites, When ils sont rejoués, Then une entrée sans clé reste dans le Markdown comme aujourd'hui, signalée une fois au rapport, et n'entre pas dans le YAML, une conversion vers le YAML l'écartant en la nommant ; une question, une Proposition ou une Answer qui se lit en YAML comme un booléen, un nombre, une date ou null (`no`, `on`, `2026`, `1e10`, `null`) revient à l'identique, relue par un parseur YAML ; un YAML invalide est refusé sans qu'aucune source ne soit écrite ; une Answer déjà remplie dans la source l'emporte sur celle du bulk, jamais remplacée en silence ; quand les deux formes sont sur disque, des Answers remplies différentes pour une même entrée arrêtent l'écriture sans rien écrire, et une forme seule se lit sans condition ; un bulk 0.1 de Skyscraper (`bulkFormat: 1`) est refusé avec un message qui nomme ce format ; chaque refus sort en code 3 dans `resolve` (préflight, rien d'écrit) et en code 1 dans un rassemblement ou une conversion, comme un rassemblement sur un bulk illisible aujourd'hui ; un dossier de feature seul, sans epic, rassemblé en YAML, donne un bulk sans `epic`, `title`, `featureStatement` ni `context`, sans erreur ni avertissement ; un bulk ou une entrée sans `rbc`, sans `project`, `module`, `epic`, `infix`, `title`, `featureStatement` ou `context`, ou d'une autre version, se lit et se convertit sans erreur, refus ni avertissement ; la version n'est jamais comparée, des versions différentes se mélangent
- AC-BULKERYAML-7 : Given le corpus gelé de `testdata/`, When bulker le rassemble en Markdown, en YAML ou le convertit, Then le rendu Markdown actuel reste identique octet pour octet et aucun fichier de référence ne change ; les deux formes gardent les règles du rassemblement (une clé présente dans deux documents n'est gardée qu'une fois, selon le rang epic, story, design puis brainstorm, avec un avertissement de doublon ; une ligne de trace `- <key> — <question> → story`, sous `## Questions reportées` / `## Moved questions` d'un brainstorm, n'est pas une entrée) ; chaque conversion passe par une sous-commande de `rbc`
- AC-BULKERYAML-8 : Given le bulk d'une epic sur disque sous une forme ou les deux, When boss applique ses Answers puis le resynchronise après ses resolves, par des appels de `rbc bulker` qui ne nomment aucune forme (`rbc bulker <epic> --if-exists`), ou que donebot archive l'epic, Then au resync chaque forme présente est reconstruite et aucune n'est créée (un bulk en Markdown seul reste sans fichier YAML, un bulk en YAML seul sans fichier Markdown), sans forme sur disque rien n'est écrit et la sortie est 0, une forme YAML suivie par git, remplie par un client externe ou reconstruite par le resync, est tolérée et commitée par boss comme la forme Markdown, et l'archivage ne laisse aucune forme du bulk sur disque ; lancée sans `--yaml`, `--markdown` ni `--if-exists`, `rbc bulker <epic>` échoue par une erreur d'usage (code 1) qui nomme les trois options et n'écrit aucun fichier
- AC-BULKERYAML-9 : Given `agents/`, `skills/`, `references/`, `README.md` et `go/` après la story, When on les lit, Then dans `agents/`, `skills/` et `references/`, seul `agents/bulkman.md` nomme la forme YAML du bulk ou `<epic>.bulk.yaml` (`rbc:bulkman <epic>` rassemble en Markdown, `rbc:bulkman <epic> yaml` en YAML) ; chaque appel de `rbc bulker` qui rassemble nomme sa forme ou `--if-exists` ; le README du dépôt, dans une section pour les clients externes, `go/internal/bulker/README.md` et `go/internal/bulker/BULK-FORMAT.md` décrivent la forme YAML et ses deux accès, `rbc:bulkman <epic> yaml` et `rbc bulker <epic> --yaml`, et, comme tout passage que la story écrit, ne nomment ni outil client précis ni autre projet ; hors `headers.md` et des jeux d'essai Go, les anciens titres d'epic n'apparaissent que dans le code de bulker qui les lit de façon tolérante, l'exception à AC-EPICSECTIONS-4 que R-EPICSECTIONS-61 laisse à cette story

## Boundaries

Zoom : les packages du module `go`. `cmd/rbc` porte le CLI de l'exécutable `rbc` ; la sous-commande `bulker` est `bulker.Command`, dans `internal/bulker/command.go`, la sous-commande `harness` passe par `internal/harness`.

```likec4
specification {
  element app
  element module
  element package
  element external
  tag modified
}
model {
  cmdRbc = package 'cmd/rbc' {
    #modified
  }
  bulker = package 'internal/bulker' {
    #modified
  }
  harness = package 'internal/harness' {
    #modified
  }
  frontmatter = package 'internal/frontmatter'
  rbcversion = package 'internal/rbcversion'
  infix = package 'internal/infix'
  goyaml = external 'go.yaml.in/yaml/v3'
  bulkman = external 'agent rbc:bulkman'
  boss = external 'agent rbc:boss'
  clientTool = external 'client externe'
  bulkman -> cmdRbc 'CLI'
  boss -> cmdRbc 'CLI'
  clientTool -> cmdRbc 'CLI'
  cmdRbc -> bulker 'library'
  cmdRbc -> harness 'library'
  bulker -> frontmatter 'library'
  bulker -> rbcversion 'library'
  bulker -> infix 'library'
  bulker -> goyaml 'library'
}
```

- CLI API of package `cmd/rbc`, sous-commande `bulker` — modified

```
rbc bulker <target> [--yaml] [--markdown] [--if-exists] [--json] [--dry-run]
rbc bulker resolve <target> [--json] [--dry-run] [--if-exists]
rbc bulker convert <bulk file> --to yaml|md [--json] [--dry-run]   (nouveau)
rbc bulker --help | --version
fichiers : <epic>.bulk.yaml (YAML 0.2, plat : rbc, project, module, epic,
           infix, title, featureStatement, context, questions)
           <epic>.bulk.md (Markdown), dans le dossier de l'epic
codes : 0 fait, 1 usage ou rassemblement et conversion refusés, 2 hors du projet,
        3 préflight de resolve, 4 écriture
stdout : le rapport, --json version 2
```

Un rassemblement porte au moins `--yaml`, `--markdown` ou `--if-exists`, sinon c'est une erreur d'usage, il n'y a pas de défaut (`--yaml --markdown` écrit les deux). `--if-exists`, dans un rassemblement comme dans `resolve` : sans forme sur disque, code 0 et rien d'écrit ; seule, elle reconstruit les formes sur disque sans en créer. `<target>` accepte aussi `<epic>.bulk.yaml`, comme `<epic>.bulk.md` ; `resolve` et `convert` lisent l'une ou l'autre forme. Toute écriture réécrit chaque forme sur disque en plus des formes demandées ; deux Answers remplies différentes pour une même entrée arrêtent l'écriture : code 3 dans `resolve`, code 1 dans un rassemblement ou une conversion.

Client code: `agents/bulkman.md` (`--markdown`, `--yaml` sur `rbc:bulkman <epic> yaml`) et `agents/boss.md` (`--if-exists`, aucune forme nommée) ; un client externe appelle le CLI ou bulkman, crée la forme YAML et y ajoute `project` et `module`.

- CLI API of package `cmd/rbc`, sous-commande `harness check clean` — modified

```
rbc harness check clean [--target <paths>] [--classify]
--target <epic> : tolère <epic>.bulk.yaml comme <epic>.bulk.md
--classify      : classe <epic>.bulk.yaml avec les documents de son epic
```

Client code: `agents/boss.md`, qui ne nomme pas la forme YAML.

- library API of package `internal/bulker` — modified

```ts
// internal/bulker/command.go ; enregistré par cmd/rbc
interface Command {
  Name(): string;                                // `bulker`
  Run(args: string[], stdio: cli.Stdio): number; // rassemble dans les formes nommées, résout ou convertit ; code de sortie
}
type Form = "yaml" | "markdown";                  // FormYAML, FormMarkdown (nouveau)
function Gather(target: string, forms: Form[], opts: Options): Report;  // modifié : prend les formes
function Resolve(target: string, opts: Options): Report;
function Convert(bulkFile: string, to: Form, opts: Options): Report;    // nouveau
```

Client code: `cmd/rbc`, qui n'appelle que `Command`. Le modèle du bulk et ses deux adaptateurs, YAML et Markdown, sont du code interne, non exportés tant qu'un second client du module `go` n'en a pas besoin.

Lus sans changement, sans définition : `frontmatter.Parse` (l'`infix` et le `rbc` d'une source), `rbcversion.Key` et `rbcversion.Current`, `infix.Valid`.

Hors figure, dans le package `agents` du plugin :

- CLI API of package `agents`, agent `rbc:bulkman` — modified

```
rbc:bulkman <epic>           # rassemble dans la forme Markdown (--markdown)
rbc:bulkman <epic> yaml      # rassemble dans la forme YAML (--yaml), nouveau
rbc:bulkman resolve <epic>   # inchangé, lit chaque forme sur disque
```

Client code: l'humain, un client externe.

## Decisions

- 2026-12-10 — le bulk s'écrit en YAML 0.2 (source, lu par Skyscraper et le relay) et en Markdown (édité à la main par les humains) ; `--yaml` ou `--markdown` obligatoire, erreur d'usage sinon ; bulkman lance `--markdown`, boss passe `--yaml` avec le relay. Why: des humains utilisent le bulk sans le relay. Réf : OQ-BULKERYAML-1.
- 2026-12-11 — le bulk YAML 0.2 est plat : `project`, `module`, `epic`, `infix`, `title`, `featureStatement`, `context`, puis `questions` ; `project` et `module` (infixes en majuscules, underscores permis) sont des champs connus que bulker conserve, il ne les ignore plus ; bulker écrit `epic`, `infix`, `title`, `featureStatement`, `context` depuis l'epic, sans son frontmatter. Why: Skyscraper et le relay valident le même gabarit. Réf : OQ-SKYWATCH-6.
- 2026-12-11 — pas de clé `bulkFormat` : tout document YAML de RB Compound, bulk compris, porte en tête une clé `rbc` (minuscules) avec la version de RB Compound qui l'a écrit ; les versions se mélangent, ni agents ni harness ne la vérifient pour l'instant, une migration automatique viendra si besoin ; un outil comme Rooftop peut être plus strict. Why: une seule règle de version pour tous les documents YAML. Réf : Gap-BULKERYAML-3.
- 2026-12-11 — bulker lit `featureStatement` et `context` sous les anciens et les nouveaux noms de sections de l'epic, sans `dependsOn` sur `epic-sections`. Why: la story peut être codée avant ou après le renommage. Réf : OQ-BULKERYAML-2.
- 2026-12-19 — réconciliation avec `version-key` : `rbc` en tête du bulk porte la version de l'exécutable, qui fait foi, sans valeur en dur dans un AC (tag actuel `v0.1.0-rc.3`, prochain `0.1.0-rc.4`) ; la version d'une entrée est la clé `rbc` de son document source, absente sans avertissement quand il n'en a pas ; la lecture en 0.1 et l'avertissement d'AC-BULKERYAML-1 sont retirés. Why: AC-VERSIONKEY-3 interdit de refuser, corriger ou signaler une version ; D22 de `agent-iteration-3` renvoie cette réconciliation ici.
- 2026-12-19 — les fichiers distribués que la story touche parlent d'un outil client, jamais du relay, de Rooftop ni de Skyscraper ; le code de bulker qui lit les anciens titres d'epic porte l'exception à AC-EPICSECTIONS-4. Why: règle de Nicolas sur les fichiers distribués ; R-EPICSECTIONS-61 et D17 de `agent-iteration-3`.
- 2026-12-19 — lecture non stricte : le socle du bulk est `source`, `key`, `question`, `proposition`, `rationale`, `rloq`, `answer` ; une clé hors socle absente, ou une autre version, ne fait ni planter ni refuser la lecture ou la conversion, sans avertissement. Why: arbitrage de Nicolas ; les autres champs aident un outil client sans conditionner le bulk.
- 2026-12-19 — le Markdown garde son en-tête actuel et ne porte en plus que `project`, `module`, les clés inconnues et le `rbc` d'une entrée, quand ils sont présents ; les champs de l'epic sont reconstruits à chaque écriture ; aucun fichier de référence du corpus gelé ne change. Why: porter tous les champs du YAML réécrivait les fichiers qu'AC-BULKERYAML-7 gèle, et les champs de l'epic n'en sont qu'une vue. Réf : Gap-BULKERYAML-4.
- 2026-12-19 — une entrée sans clé reste dans le Markdown et n'entre pas dans le YAML. Why: un outil client ne peut pas renvoyer une Answer sans clé. Réf : Gap-BULKERYAML-5.
- 2026-12-19 — boss reconstruit chaque forme présente sur disque et ne crée jamais la forme YAML ; l'outil client la crée en appelant le CLI. Why: un fichier sur disque est le seul signal que boss lit sans connaître l'outil. Réf : Gap-BULKERYAML-8.
- 2026-12-19 — toute écriture de bulker réconcilie les Answers des formes sur disque ; un conflit sort en code 3 dans `resolve`, en code 1 ailleurs. Why: les formes ne divergent jamais, et 3 reste le code du seul préflight de `resolve`. Réf : OQ-BULKERYAML-10.
- 2026-12-19 — reopened: bulkman est le seul agent qui connaît la forme YAML du bulk ; dans `agents/`, `skills/` et `references/`, aucun autre fichier ne la nomme ; boss resynchronise sans nommer de forme, donebot supprime le bulk quelles que soient ses formes, la doc officielle décrit la forme YAML pour les clients externes ; AC-BULKERYAML-8 et AC-BULKERYAML-9 changent, le design repasse par designman. Why: décision de Nicolas, la forme YAML sert les clients externes, pas la routine.
- 2026-12-19 — le resync de boss est `rbc bulker <epic> --if-exists` : un rassemblement accepte `--if-exists` sans forme nommée, reconstruit alors les formes sur disque sans en créer, et n'écrit rien sans forme sur disque (code 0) ; boss applique les Answers par `rbc bulker resolve <epic> --if-exists`. Why: l'option existe déjà dans `resolve` et garde son sens, « rien quand aucun bulk n'est sur disque » ; sans aucune des trois options, AC-BULKERYAML-8 reste une erreur d'usage.
- 2026-12-19 — `rbc:bulkman <epic> yaml` rassemble dans la forme YAML, `rbc:bulkman <epic>` reste en Markdown. Why: le Markdown reste le défaut de l'humain, un mot suffit pour l'autre forme.
- 2026-12-19 — donebot supprime chaque fichier `<epic>.bulk.*` de l'epic qu'il archive, sans passer par le Go. Why: un motif de fichier couvre les deux formes sans nommer la forme YAML.
- 2026-12-19 — `harness check clean` (`--target`, `--classify`) compte `<epic>.bulk.yaml` comme le bulk de son epic. Why: boss ne nomme plus la forme YAML ; suivie par git et modifiée, elle arrêterait boss sur un arbre jugé sale.
- 2026-12-19 — hors périmètre : le lecteur d'audit du hook (`go/internal/hook/audit_shell.go`) qui enregistre une conversion comme un rassemblement. Why: le journal d'audit est optionnel et ne pilote aucun agent ; à capturer par fixman.

## Documentation updates

- changed `agents/bulkman.md` : les deux formes, `rbc:bulkman <epic>` lance `--markdown`, `rbc:bulkman <epic> yaml` lance `--yaml` ; seul fichier de `agents/`, `skills/` et `references/` qui nomme la forme YAML
- changed `agents/boss.md` §Resolve, étapes 1 et 7 : Answers par `rbc bulker resolve <epic folder> --if-exists`, resync par `rbc bulker <epic folder> --if-exists`, sans nommer de forme
- changed `agents/donebot.md` §3 : l'archivage supprime chaque `<epic>.bulk.*`
- changed `skills/open-question/SKILL.md` §Lifecycle : l'humain répond « dans le bulk de l'epic », sans nommer ses formes
- changed `skills/compound-routine/references/ubiquitous-language.md` §bulk : le bulk et sa forme Markdown, renvoi à `rbc:bulkman` pour l'autre forme
- changed `references/designman/bulk.md` : sans forme YAML ; un rassemblement lance `--markdown`, le resync `--if-exists`, grammaire Markdown renvoyée à `go/internal/bulker/README.md`
- changed `skills/compound-routine/SKILL.md` : la ligne `rbc:bulkman <epic>` nomme la forme Markdown
- created `## External clients` in `README.md` : la forme YAML du bulk, ses deux accès, lien vers `go/internal/bulker/BULK-FORMAT.md`
- changed `go/internal/bulker/README.md` §In rb-compound, §Commands et §Flags : `--if-exists` dans un rassemblement, les deux accès d'un client externe
- changed `go/internal/bulker/BULK-FORMAT.md` : les deux accès à la forme YAML, sa reconstruction par `--if-exists`
- changed `go/go.archi.md`, `go/cmd/rbc/rbc.archi.md` et `rb-compound.archi.md` : le listing de `rbc bulker` (formes, `--if-exists`, `convert`, `<epic>.bulk.yaml` en cible), par l'agent qui a codé

## Dependencies

- Dep 1 : story `answer-resolve` (`agent-iteration-2`), DONE : elle a renommé `Resolution:` en `Answer:`, nom que reprend le champ `answer` du YAML 0.2. levée
- Dep 2 : story `version-key` (`agent-iteration-3`), SUBMITTED : elle définit la clé `rbc`, première clé de tout YAML écrit par le Go, et interdit de refuser, corriger ou signaler une version (AC-VERSIONKEY-3). levée
- Dep 3 : story `oq-bulk-format` de Rooftop, qui consomme ce format (Gap-OQFORMAT-6, répondu).

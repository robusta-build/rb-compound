---
feature: bulker-yaml
epic: frontmatter
infix: BULKERYAML
status: ACTIVE
resolved: '2026-12-19'
dependsOn: answer-resolve, version-key
---
# Story : bulker écrit le bulk en YAML 0.2 ou en Markdown et convertit dans les deux sens

## Story

En tant que Nicolas, je veux que `rbc bulker` écrive le bulk d'un epic en YAML (format 0.2, avec `--yaml`) ou en Markdown (avec `--markdown`) et convertisse les deux formes par du code, et que seul `rbc:bulkman`, parmi les agents, connaisse la forme YAML, afin que les clients externes, les humains et les agents partagent un même contenu sans conversion faite par un agent, et que le reste de la routine ne connaisse que le bulk et sa forme Markdown.

## Contexte & objectif

`bulker` n'écrivait que `<epic>.bulk.md`, et Skyscraper rendait à la main son propre bulk YAML 0.1. Depuis le commit `4bfa247`, bulker a un modèle unique du bulk et deux formes qu'il écrit et convertit lui-même : YAML 0.2 (`<epic>.bulk.yaml`, plat, lu par les clients externes) et Markdown (`<epic>.bulk.md`, édité à la main), chaque écriture réconciliant les Answers des formes sur disque. La lecture est tolérante : le socle est fait des questions et des réponses, la clé `rbc` et les autres champs ne font jamais refuser un bulk.

Rouverte le 2026-12-19 : la forme YAML sert les clients externes, pas la routine. Dans `agents/`, `skills/` et `references/`, seul `agents/bulkman.md` la décrit ; on l'obtient par `rbc:bulkman <epic> yaml`, et un client externe aussi directement par `rbc bulker <epic> --yaml`. Les autres agents ne connaissent que le bulk : boss le resynchronise par un appel qui ne nomme aucune forme, donebot le supprime à l'archivage quelles que soient ses formes, et c'est le Go qui sait quelles formes sont sur disque. La doc officielle (README du dépôt, `go/internal/bulker/README.md`, `go/internal/bulker/BULK-FORMAT.md`) décrit la forme YAML pour les clients externes.

## Acceptance Criteria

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

- change `agents/bulkman.md` — why: il décrit les deux formes, `rbc:bulkman <epic>` lance `--markdown` et `rbc:bulkman <epic> yaml` lance `--yaml` ; seul fichier de `agents/`, `skills/` et `references/` qui nomme la forme YAML
- change `agents/boss.md` §Resolve, étapes 1 et 7 (ligne 181 aujourd'hui) — why: Answers par `rbc bulker resolve <epic folder> --if-exists`, resync par `rbc bulker <epic folder> --if-exists`, sans nommer de forme ni `<epic>.bulk.yaml`
- change `agents/donebot.md` §3 Archive an epic (ligne 76) — why: l'archivage supprime le bulk, chaque `<epic>.bulk.*`, et non plus le seul `<epic>.bulk.md`
- change `skills/open-question/SKILL.md` §Lifecycle (ligne 69) — why: l'humain répond « dans le bulk de l'epic », sans nommer ses formes
- change `skills/compound-routine/references/ubiquitous-language.md` §bulk (ligne 22) — why: la définition nomme le bulk et sa forme Markdown et renvoie à `rbc:bulkman` pour l'autre forme, sans YAML, `--yaml` ni `BULK-FORMAT.md`
- change `references/designman/bulk.md` (lignes 3, 7, 19, 68 et 80) — why: retirer la forme YAML, `BULK-FORMAT.md`, `--yaml` et les lignes `Yaml` ; un rassemblement y lance `--markdown`, le resync `--if-exists`, et la grammaire complète de la forme Markdown est renvoyée à `go/internal/bulker/README.md`
- changed `skills/compound-routine/SKILL.md` : la ligne `rbc:bulkman <epic>` nomme la forme Markdown
- create a section for external clients in `README.md` — why: la forme YAML du bulk, obtenue par `rbc:bulkman <epic> yaml` ou `rbc bulker <epic> --yaml`, avec un lien vers `go/internal/bulker/BULK-FORMAT.md`, sans nom d'autre projet
- change `go/internal/bulker/README.md` §In rb-compound, §Commands et §Flags — why: `--if-exists` dans un rassemblement, et les deux accès d'un client externe à la forme YAML
- change `go/internal/bulker/BULK-FORMAT.md` — why: un client externe obtient la forme YAML par `rbc:bulkman <epic> yaml` ou `rbc bulker <epic> --yaml`, et `rbc bulker <epic> --if-exists` la reconstruit
- change `go/go.archi.md` §Boundaries (vers les lignes 28, 75 à 77 et 102) — why: `rbc bulker <target>` y est listé sans forme, sans `convert` ni `--if-exists`, et le bulk réduit à `<epic>.bulk.md` ; l'agent qui code le met à jour, docman n'écrit pas les fichiers archi
- change `go/cmd/rbc/rbc.archi.md` §Boundaries (lignes 34 et 35) — why: même listing périmé de `bulker` ; l'agent qui code le met à jour
- change `rb-compound.archi.md` §CLI API of subcommand `bulker` (lignes 162 à 172) — why: même listing périmé, `<target>` sans `<epic>.bulk.yaml` ; l'agent qui code le met à jour

## Dependencies

- Dep 1 : story `answer-resolve` (`agent-iteration-2`), DONE : elle a renommé `Resolution:` en `Answer:`, nom que reprend le champ `answer` du YAML 0.2. levée
- Dep 2 : story `version-key` (`agent-iteration-3`), SUBMITTED : elle définit la clé `rbc`, première clé de tout YAML écrit par le Go, et interdit de refuser, corriger ou signaler une version (AC-VERSIONKEY-3). levée
- Dep 3 : story `oq-bulk-format` de Rooftop, qui consomme ce format (Gap-OQFORMAT-6, répondu).

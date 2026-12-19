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

En tant que Nicolas, je veux que `rbc bulker` écrive le bulk d'un epic en YAML (format 0.2, la forme de base, avec `--yaml`) ou en Markdown (avec `--markdown`), et convertisse les deux formes dans les deux sens, par du code, afin que Skyscraper, le relay, les humains et les agents partagent un même contenu sans conversion faite par un agent, qui coûterait des tokens et ferait des erreurs.

## Contexte & objectif

Aujourd'hui `bulker` rassemble les entrées d'un epic dans `<epic>.bulk.md`, en Markdown. Skyscraper a son propre bulk YAML (format 0.1, `bulkFormat: 1`, `documentation/bulk-yaml-v1.md` du projet Rooftop), rendu à la main : deux bulks, deux producteurs. La story `oq-bulk-format` de Rooftop demande un bulk YAML 0.2 par epic ; Nicolas a tranché (Gap-OQFORMAT-6) : bulker le produit et en est responsable, avec toutes les conversions.

Le code de `go/internal/bulker` a un modèle des entrées (`entry`, `Report`) mais le Markdown y est à la fois le modèle et le format. L'objectif est un modèle unique du bulk, avec deux adaptateurs : YAML (base, 0.2) et Markdown (le `<epic>.bulk.md` actuel et l'entrée Markdown des documents : question, Proposition, Rationale, Rloq, Answer). Ce modèle garde les règles du rassemblement de `go/internal/bulker/README.md` §Guarantees.

Le bulk YAML 0.2 s'écrit dans `<epic>.bulk.yaml`, à côté de `<epic>.bulk.md` dans le dossier de l'epic, le nom dérivé de l'infix de l'epic comme aujourd'hui. Il est plat, tous les champs au premier niveau, dans cet ordre : `rbc`, `project`, `module`, `epic`, `infix`, `title`, `featureStatement`, `context`, puis `questions` (entrées `key`, `question`, …). Skyscraper et le relay valident ce même gabarit à l'identique. `project` et `module` sont des infixes en majuscules, underscores permis (exemple `SKYSCRAPER_WATCH`, grammaire de la story `infix-grammar`) ; Skyscraper les ajoute depuis le `rooftop.yaml` du projet, et bulker les connaît et les conserve dans un aller-retour YAML ↔ Markdown.

`rbc` est la clé de version de la story `version-key` : la version de l'exécutable qui écrit le fichier, qui fait foi ; il n'y a pas de clé `bulkFormat`. Dans une entrée, `rbc` porte la valeur de la clé `rbc` de son document source, absente quand il n'en a pas. Des documents de versions différentes, ou sans clé `rbc`, coexistent dans un projet, et personne ne refuse, ne corrige ni ne signale une version (AC-VERSIONKEY-3).

La lecture n'est pas stricte. Le socle du bulk, ce sont les questions et les réponses : par entrée `source`, `key`, `question`, `proposition`, `rationale`, `rloq` et `answer`. Les autres champs (`rbc`, en tête comme dans une entrée, `route`, `project`, `module`, `epic`, `infix`, `title`, `featureStatement`, `context`) sont du contenu en plus, pour qu'un outil client gère mieux le bulk : absents, ils ne font ni planter ni refuser la lecture ou la conversion.

bulker écrit lui-même `rbc`, `epic`, `infix`, `title`, `featureStatement` et `context`, pris dans l'epic, et les reconstruit à chaque écriture de l'une ou l'autre forme : `featureStatement` et `context` viennent des sections `## Feature Statement` et `## Context` (story `epic-sections`), ou des anciens titres que `headers.md` §Legacy markers liste, le nouveau titre l'emportant quand une epic porte les deux, absents quand elle n'a ni l'un ni l'autre ; `epic` et `infix` viennent de son frontmatter, qui n'est pas embarqué. Le Markdown garde son en-tête actuel et ne porte en plus que ce que bulker ne reconstruit pas depuis l'epic : `project`, `module`, les clés inconnues et le `rbc` d'une entrée, chacun écrit seulement s'il est présent.

Les deux fichiers existent : la forme de base est le YAML, lu par Skyscraper et le relay, mais des humains utilisent le bulk sans le relay et écrivent à la main dans le Markdown. La commande exige donc `--yaml` ou `--markdown`, sans défaut ; bulkman (appelé par l'humain) passe `--markdown`. Boss reconstruit chaque forme présente sur disque, `--yaml` quand la forme YAML existe, `--markdown` quand la forme Markdown existe, et ne crée jamais la forme YAML : l'outil client la crée en appelant le CLI. Toute écriture de bulker (rassemblement, conversion, resolve) lit les Answers de chaque forme sur disque et réécrit chaque forme sur disque en plus de celles demandées : les deux formes ne divergent jamais. Les fichiers distribués du plugin (`agents/`, `skills/`, `references/`, `go/`) ne nomment ni le relay, ni Rooftop, ni Skyscraper : ils parlent d'un outil client.

Depuis `answer-resolve`, la ligne de réponse s'appelle `Answer:` et non plus `Resolution:` ; le champ YAML 0.2 suit ce nom (`answer`, là où le 0.1 disait `resolution`).

## Acceptance Criteria

- AC-BULKERYAML-1 : Given les entrées en attente d'un epic, When `rbc bulker <epic> --yaml` tourne, Then il écrit `<epic>.bulk.yaml` dans le dossier de l'epic, un document YAML 1.2 sans anchor, alias ni tag, plat (tous les champs au premier niveau, dans l'ordre `rbc`, `project`, `module`, `epic`, `infix`, `title`, `featureStatement`, `context`, puis `questions`), dont bulker écrit `rbc` (la version de l'exécutable, AC-VERSIONKEY-1), `epic`, `infix`, `title`, `featureStatement` et `context` à partir de l'epic (sans y embarquer son frontmatter ; `featureStatement` et `context` pris du nouveau titre de section, sinon de l'ancien, absents quand l'epic n'a ni l'un ni l'autre), et, par entrée, `source`, `key`, `question`, `proposition`, `rationale`, `rloq`, `route` (seulement quand l'entrée porte une ligne Route), `answer` (absent tant que la question est en attente) et `rbc` (la valeur de la clé `rbc` du document source, absente sans avertissement quand il n'en a pas) ; avec `--markdown` il écrit `<epic>.bulk.md` sous son en-tête actuel, avec les mêmes entrées et, seulement quand ils sont présents, les champs que bulker ne reconstruit pas depuis l'epic (`project`, `module`, clés inconnues, `rbc` d'une entrée) ; avec les deux options, les deux fichiers
- AC-BULKERYAML-3 : Given un bulk YAML 0.2, complété par Skyscraper (`project` et `module`, infixes en majuscules, underscores permis, champs connus de bulker) ou portant d'autres clés inconnues, au niveau du bulk ou d'une entrée, When `rbc bulker` le convertit en Markdown puis le reconvertit en YAML (et inversement), ou le rassemble à nouveau après le changement d'une source, Then question, Proposition, Rationale, Rloq, Route et Answer sont inchangées, octet pour octet, `project` et `module` sont conservés avec leur valeur, les clés inconnues aussi avec leur valeur sans erreur ni avertissement, celles d'une entrée tant qu'elle reste au bulk, le `rbc` de chaque entrée reste tel quel, absent compris, `rbc` en tête est réécrit avec la version de bulker quand le fichier change, et un second passage n'écrit rien, même par un bulker d'une autre version, `rbc` gardant la version de la dernière écriture
- AC-BULKERYAML-5 : Given un bulk aux Answers remplies, sous forme YAML, Markdown ou les deux sur disque, When `rbc bulker resolve <epic>` tourne, Then chaque Answer est copiée dans la ligne `Answer:` vide de sa source, comme aujourd'hui (préflight sans écriture, code 3, rapport `version: 2`, une seule édition par entrée), une Answer remplie dans une forme et vide dans l'autre comprise, puis les formes présentes sur disque sont reconstruites, ou supprimées quand plus aucune entrée n'y reste ; un rassemblement ou une conversion lit de même les Answers de chaque forme sur disque et réécrit chaque forme présente en plus de celle demandée, sans perdre une Answer tapée dans l'autre
- AC-BULKERYAML-6 : Given les cas limites, When ils sont rejoués, Then une entrée sans clé reste dans le Markdown comme aujourd'hui, signalée une fois au rapport, et n'entre pas dans le YAML, une conversion vers le YAML l'écartant en la nommant ; une question, une Proposition ou une Answer qui se lit en YAML comme un booléen, un nombre, une date ou null (`no`, `on`, `2026`, `1e10`, `null`) revient à l'identique, relue par un parseur YAML ; un YAML invalide est refusé sans qu'aucune source ne soit écrite ; une Answer déjà remplie dans la source l'emporte sur celle du bulk, jamais remplacée en silence ; quand les deux formes sont sur disque, des Answers remplies différentes pour une même entrée arrêtent l'écriture sans rien écrire, et une forme seule se lit sans condition ; un bulk 0.1 de Skyscraper (`bulkFormat: 1`) est refusé avec un message qui nomme ce format ; chaque refus sort en code 3 dans `resolve` (préflight, rien d'écrit) et en code 1 dans un rassemblement ou une conversion, comme un rassemblement sur un bulk illisible aujourd'hui ; un dossier de feature seul, sans epic, rassemblé en YAML, donne un bulk sans `epic`, `title`, `featureStatement` ni `context`, sans erreur ni avertissement ; un bulk ou une entrée sans `rbc`, sans `project`, `module`, `epic`, `infix`, `title`, `featureStatement` ou `context`, ou d'une autre version, se lit et se convertit sans erreur, refus ni avertissement ; la version n'est jamais comparée, des versions différentes se mélangent
- AC-BULKERYAML-7 : Given le corpus gelé de `testdata/`, When bulker le rassemble en Markdown, en YAML ou le convertit, Then le rendu Markdown actuel reste identique octet pour octet et aucun fichier de référence ne change ; les deux formes gardent les règles du rassemblement (une clé présente dans deux documents n'est gardée qu'une fois, selon le rang epic, story, design puis brainstorm, avec un avertissement de doublon ; une ligne de trace `- <key> — <question> → story`, sous `## Questions reportées` / `## Moved questions` d'un brainstorm, n'est pas une entrée) ; chaque conversion passe par une sous-commande de `rbc`
- AC-BULKERYAML-8 : Given la commande `rbc bulker <epic>` lancée sans `--yaml` ni `--markdown`, When elle tourne, Then elle échoue par une erreur d'usage (code 1) qui nomme les deux options, et n'écrit aucun fichier
- AC-BULKERYAML-9 : Given `agents/`, `skills/`, `references/`, `README.md` et `go/` après la story, When on les lit, Then `agents/bulkman.md` lance `--markdown` par défaut (l'humain l'appelle), `agents/boss.md` reconstruit chaque forme présente sur disque (`--yaml` quand la forme YAML existe, `--markdown` quand la forme Markdown existe) sans jamais créer la forme YAML, si bien qu'une epic dont le bulk n'existe qu'en Markdown reste sans fichier YAML après un resync de boss, et chaque appel de `rbc bulker` qui rassemble nomme sa forme ; ni les passages que la story écrit ni `go/internal/bulker/README.md` ne nomment un outil client ou un autre projet ; hors `headers.md` et des jeux d'essai Go, les anciens titres d'epic n'apparaissent que dans le code de bulker qui les lit de façon tolérante, l'exception à AC-EPICSECTIONS-4 que R-EPICSECTIONS-61 laisse à cette story

## Boundaries

Zoom : les packages du module `go`. `cmd/rbc` porte le CLI de l'exécutable `rbc` ; la sous-commande `bulker` est `bulker.Command`, dans `internal/bulker/command.go`.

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
  frontmatter = package 'internal/frontmatter'
  rbcversion = package 'internal/rbcversion'
  infix = package 'internal/infix'
  goyaml = external 'go.yaml.in/yaml/v3'
  bulkman = external 'agent rbc:bulkman'
  boss = external 'agent rbc:boss'
  clientTool = external 'outil client (Skyscraper, relay)'
  bulkman -> cmdRbc 'CLI'
  boss -> cmdRbc 'CLI'
  clientTool -> cmdRbc 'CLI'
  cmdRbc -> bulker 'library'
  bulker -> frontmatter 'library'
  bulker -> rbcversion 'library'
  bulker -> infix 'library'
  bulker -> goyaml 'library'
}
```

- CLI API of package `cmd/rbc`, sous-commande `bulker` — modified

```
rbc bulker <target> (--yaml | --markdown) [--json] [--dry-run]
rbc bulker resolve <target> [--json] [--dry-run] [--if-exists]
rbc bulker convert <bulk file> --to yaml|md [--dry-run]      (nouveau)
rbc bulker --help | --version
fichiers : <epic>.bulk.yaml (YAML 0.2, plat : rbc, project, module, epic,
           infix, title, featureStatement, context, questions)
           <epic>.bulk.md (Markdown), dans le dossier de l'epic
codes : 0 fait, 1 usage, 2 hors du projet, 3 préflight, 4 écriture
stdout : le rapport, --json version 2
```

Sans `--yaml` ni `--markdown` c'est une erreur d'usage, il n'y a pas de défaut (`--yaml --markdown` écrit les deux). `<target>` accepte aussi `<epic>.bulk.yaml`, comme `<epic>.bulk.md` ; `resolve` et `convert` lisent l'une ou l'autre forme. Toute écriture réécrit chaque forme sur disque en plus des formes demandées ; deux Answers remplies différentes pour une même entrée arrêtent l'écriture : code 3 dans `resolve`, code 1 dans un rassemblement ou une conversion. Codes 0 à 4 inchangés.

Client code: `agents/bulkman.md` (lance `--markdown`) et `agents/boss.md` (une forme par fichier présent sur disque, jamais de création du YAML), modifiés par cette story ; l'outil client (Skyscraper) appelle le CLI, crée la forme YAML et y ajoute `project` et `module` depuis son `rooftop.yaml`.

- library API of package `internal/bulker` — modified

```ts
// existe, internal/bulker/command.go ; enregistré par cmd/rbc
interface Command {
  Name(): string;              // `bulker`
  Run(args: string[]): number; // rassemble dans les formes nommées, résout ou convertit ; code de sortie
}
// exportés : Gather, Resolve (existent) ; Convert, un fichier de bulk (nouveau)
```

Client code: `cmd/rbc`, qui n'appelle que `Command`. Le modèle du bulk et ses deux adaptateurs, YAML et Markdown, sont du code interne, non exportés tant qu'un second client du module `go` n'en a pas besoin.

Lus sans changement, sans définition : `frontmatter.Parse` (l'`infix` et le `rbc` d'une source), `rbcversion.Key` et `rbcversion.Current`, `infix.Valid`.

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

## Documentation updates

- change `go/internal/bulker/README.md` — why: commandes, formats YAML 0.2 et Markdown, `convert`, lecture de l'une ou l'autre forme par `resolve`, réécriture de chaque forme sur disque ; les anciens titres d'epic cités par renvoi à `headers.md` §Legacy markers, et l'exemple d'infix de §Infix remplacé par un exemple neutre, sans nom de projet
- change `skills/compound-routine/references/ubiquitous-language.md` §bulk et §Workflow verbs — why: le bulk a une forme YAML 0.2 (de base, `<epic>.bulk.yaml`) et une forme Markdown (`<epic>.bulk.md`), produites par `bulker` selon `--yaml` ou `--markdown` ; `bulkman <epic>` rassemble dans la forme Markdown
- change `skills/compound-routine/SKILL.md` — why: la ligne `rbc:bulkman <epic>` nomme la forme Markdown
- change `references/designman/bulk.md` — why: un appel de rassemblement sans forme, et `bulker` écrivain unique des deux formes, plus seulement de `<epic>.bulk.md`
- change `go/cmd/rbc/rbc.archi.md` §Boundaries — why: le listing du CLI de `bulker` (`--yaml`, `--markdown`, `convert`)
- change `go/go.archi.md` §Boundaries, CLI API of module `go` — why: `rbc bulker <target>` y est listé sans forme ; il nomme `--yaml` et `--markdown`, et la ligne `convert` s'ajoute
- change `agents/bulkman.md` — why: les commandes changent, il lance `--markdown` par défaut
- change `agents/boss.md` — why: il reconstruit chaque forme présente sur disque (`--yaml`, `--markdown`) et ne crée jamais la forme YAML, sans nommer l'outil client
- change `skills/open-question/SKILL.md` §Lifecycle — why: le bulk n'est plus nécessairement `<epic>.bulk.md`
- create `go/internal/bulker/BULK-FORMAT.md` — why: décrire le format 0.2 pour les outils clients, sans en nommer aucun : fichier `<epic>.bulk.yaml`, gabarit plat et son ordre, clé `rbc` en tête (renvoi à `skills/compound-routine/references/frontmatter.md`), `project` et `module` en infixes majuscules avec underscores permis (renvoi à `ubiquitous-language.md` §Identifiers, sans la dupliquer), `rbc` par entrée, absente quand le document source n'en a pas, `route` facultative, entrées sans clé absentes, clés inconnues conservées, et la règle de représentabilité : un texte YAML destiné au Markdown ou à une source perd ses sauts de ligne finaux, et celui qui garde une ligne vide, une ligne que la grammaire des entrées lit (tête d'entrée, ligne de champ, ligne `- Mot:`, titre), un CR, U+2028 ou U+2029 est refusé (`unrepresentable`, code 3 dans `resolve`, 1 ailleurs, rien d'écrit), une écriture du seul YAML ne le refusant jamais ; un outil client garde donc une Answer en un seul paragraphe

## Dépendances

- Dep 1 : story `answer-resolve` (`agent-iteration-2`), DONE : elle a renommé `Resolution:` en `Answer:`, nom que reprend le champ `answer` du YAML 0.2.
- Dep 2 : story `version-key` (`agent-iteration-3`), SUBMITTED : elle définit la clé `rbc`, première clé de tout YAML écrit par le Go, et interdit de refuser, corriger ou signaler une version (AC-VERSIONKEY-3).
- Dep 3 : story `oq-bulk-format` de Rooftop, qui consomme ce format (Gap-OQFORMAT-6, répondu).

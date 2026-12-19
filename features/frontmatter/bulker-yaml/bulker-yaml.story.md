---
feature: bulker-yaml
epic: frontmatter
infix: BULKERYAML
status: ACTIVE
resolved: '2026-12-11'
dependsOn: answer-resolve, version-key
---
# Story : bulker écrit le bulk en YAML 0.2 ou en Markdown et convertit dans les deux sens

## Story

En tant que Nicolas, je veux que `rbc bulker` écrive le bulk d'un epic en YAML (format 0.2, la forme de base, avec `--yaml`) ou en Markdown (avec `--markdown`), et convertisse les deux formes dans les deux sens, par du code, afin que Skyscraper, le relay, les humains et les agents partagent un même contenu sans conversion faite par un agent, qui coûterait des tokens et ferait des erreurs.

## Contexte & objectif

Aujourd'hui `bulker` rassemble les entrées d'un epic dans `<epic>.bulk.md`, en Markdown. Skyscraper a son propre bulk YAML (format 0.1, `bulkFormat: 1`, `documentation/bulk-yaml-v1.md` du projet Rooftop), rendu à la main : deux bulks, deux producteurs. La story `oq-bulk-format` de Rooftop demande un bulk YAML 0.2 par epic ; Nicolas a tranché (Gap-OQFORMAT-6) : bulker le produit et en est responsable, avec toutes les conversions.

Le code de `go/internal/bulker` a un modèle des entrées (`entry`, `Report`) mais le Markdown y est à la fois le modèle et le format. L'objectif est un modèle unique du bulk, avec deux adaptateurs : YAML (base, 0.2) et Markdown (le `<epic>.bulk.md` actuel et l'entrée Markdown des documents : question, Proposition, Rationale, Rloq, Answer). Ce modèle garde les règles du rassemblement de `go/internal/bulker/README.md` §Guarantees.

Le bulk YAML 0.2 est plat, tous les champs au premier niveau, dans cet ordre : `rbc`, `project`, `module`, `epic`, `infix`, `title`, `featureStatement`, `context`, puis `questions` (entrées `key`, `question`, …). Skyscraper et le relay valident ce même gabarit à l'identique. `project` et `module` sont des infixes en majuscules, underscores permis (exemple `SKYSCRAPER_WATCH`, grammaire de la story `infix-grammar`) ; Skyscraper les ajoute depuis le `rooftop.yaml` du projet, et bulker les connaît et les conserve dans un aller-retour YAML ↔ Markdown.

`rbc` est la clé de version de la story `version-key` : la version de l'exécutable qui écrit le fichier, qui fait foi ; il n'y a pas de clé `bulkFormat`. Des documents de versions différentes, ou sans clé `rbc`, coexistent dans un projet, et personne ne refuse, ne corrige ni ne signale une version (AC-VERSIONKEY-3).

La lecture n'est pas stricte. Le socle du bulk, ce sont les questions et les réponses : par entrée `source`, `key`, `question`, `proposition`, `rationale`, `rloq` et `answer`. Les autres champs (`rbc`, la version d'une entrée, `project`, `module`, `epic`, `infix`, `title`, `featureStatement`, `context`) sont du contenu en plus, pour qu'un outil client gère mieux le bulk : absents, ils ne font ni planter ni refuser la lecture ou la conversion.

bulker écrit lui-même `rbc`, `epic`, `infix`, `title`, `featureStatement` et `context`, pris dans l'epic : `featureStatement` et `context` viennent des sections `## Feature Statement` et `## Context` (story `epic-sections`), ou des anciens titres que `headers.md` §Legacy markers liste, le nouveau titre l'emportant quand une epic porte les deux ; `epic` et `infix` viennent de son frontmatter, qui n'est pas embarqué.

Les deux fichiers existent : la source est le YAML, lu par Skyscraper et le relay, mais des humains utilisent le bulk sans le relay et écrivent à la main dans le Markdown. La commande exige donc `--yaml` ou `--markdown`, sans défaut ; bulkman (appelé par l'humain) passe `--markdown`, boss passe `--yaml` quand il échange avec un outil client (le relay aujourd'hui). Les fichiers distribués du plugin (`agents/`, `skills/`, `references/`, `go/`) ne nomment ni le relay, ni Rooftop, ni Skyscraper : ils parlent d'un outil client.

Depuis `answer-resolve`, la ligne de réponse s'appelle `Answer:` et non plus `Resolution:` ; le champ YAML 0.2 suit ce nom (`answer`, là où le 0.1 disait `resolution`).

## Acceptance Criteria

- AC-BULKERYAML-1 : Given les entrées en attente d'un epic, When `rbc bulker <epic> --yaml` tourne, Then il écrit un seul fichier YAML 0.2 par epic, un document YAML 1.2 que tout parseur relit à l'identique, sans anchor, alias ni tag, plat (tous les champs au premier niveau, dans l'ordre `rbc`, `project`, `module`, `epic`, `infix`, `title`, `featureStatement`, `context`, puis `questions`), dont bulker écrit `rbc` (la version de l'exécutable, AC-VERSIONKEY-1), `epic`, `infix`, `title`, `featureStatement` et `context` à partir de l'epic (sans y embarquer son frontmatter), et, par entrée, `source`, `key`, `question`, `proposition`, `rationale`, `rloq`, `answer` (absent tant que la question est en attente) et la version RBC du document source (la valeur de sa clé `rbc`, absente sans avertissement quand il n'en a pas) ; avec `--markdown` il écrit `<epic>.bulk.md` avec le même contenu, et avec les deux options les deux fichiers
- AC-BULKERYAML-3 : Given un bulk YAML 0.2, complété par Skyscraper (`project` et `module`, infixes en majuscules, underscores permis, champs connus de bulker) ou portant d'autres clés inconnues, au niveau du bulk ou d'une entrée, When `rbc bulker` le convertit en Markdown puis le reconvertit en YAML (et inversement), Then question, Proposition, Rationale, Rloq et Answer sont inchangées, octet pour octet, `project` et `module` sont conservés avec leur valeur, les clés inconnues aussi avec leur valeur sans erreur ni avertissement, la version RBC de chaque entrée reste telle quelle, absente comprise, `rbc` est réécrit avec la version de bulker, et un second passage n'écrit rien
- AC-BULKERYAML-5 : Given un bulk aux Answers remplies, sous forme YAML ou Markdown, que l'un des fichiers, l'autre ou les deux soient sur disque, When `rbc bulker resolve <epic>` tourne, Then chaque Answer est copiée dans la ligne `Answer:` vide de sa source, comme aujourd'hui (préflight sans écriture, code 3, rapport `version: 2`, une seule édition par entrée), puis les formes présentes sur disque sont reconstruites
- AC-BULKERYAML-6 : Given les cas limites, When ils sont rejoués, Then une entrée sans clé est écartée et signalée ; un YAML invalide est refusé sans qu'aucune source ne soit écrite ; une Answer déjà remplie dans la source l'emporte sur celle du bulk, jamais remplacée en silence ; quand les deux formes sont sur disque, des Answers différentes pour une même entrée font échouer le préflight (code 3), et une forme seule se lit sans condition ; un bulk 0.1 de Skyscraper (`bulkFormat: 1`) est refusé avec un message qui nomme ce format ; un bulk ou une entrée sans `rbc`, sans version, sans `project`, `module`, `epic`, `infix`, `title`, `featureStatement` ou `context`, ou d'une autre version, se lit et se convertit sans erreur, refus ni avertissement ; la version n'est jamais comparée, des versions différentes se mélangent
- AC-BULKERYAML-7 : Given le code de `go/internal/bulker`, When les tests tournent, Then un seul modèle du bulk est partagé par les deux adaptateurs, le rendu Markdown actuel reste identique octet pour octet sur le corpus gelé de `testdata/`, les deux formes gardent les règles du rassemblement (une clé présente dans deux documents n'est gardée qu'une fois, selon le rang epic, story, design puis brainstorm, avec un avertissement de doublon ; une ligne de trace `- <key> — <question> → story`, sous `## Questions reportées` / `## Moved questions` d'un brainstorm, n'est pas une entrée), et aucun agent n'intervient dans une conversion
- AC-BULKERYAML-8 : Given la commande `rbc bulker <epic>` lancée sans `--yaml` ni `--markdown`, When elle tourne, Then elle échoue par une erreur d'usage (code 1) qui nomme les deux options, et n'écrit aucun fichier
- AC-BULKERYAML-9 : Given `agents/`, `skills/`, `references/`, `README.md` et `go/` après la story, When on les lit, Then `agents/bulkman.md` lance `--markdown` par défaut (l'humain l'appelle), `agents/boss.md` passe `--yaml` quand il échange avec un outil client, et chaque appel de `rbc bulker` qui rassemble nomme sa forme ; ni les passages que la story écrit ni `go/internal/bulker/README.md` ne nomment un outil client ou un autre projet ; hors `headers.md` et des jeux d'essai Go, les anciens titres d'epic n'apparaissent que dans le code de bulker qui les lit de façon tolérante, l'exception à AC-EPICSECTIONS-4 que R-EPICSECTIONS-61 laisse à cette story

## Boundaries

```likec4
specification {
  element app
  element module
  element package
  element external
  tag modified
}
model {
  rbc = app {
    #modified
    description 'bulker-yaml'
  }
  bulker = package 'internal/bulker' {
    #modified
    description 'bulker-yaml'
  }
  skyscraper = external 'Skyscraper (Rooftop)'
  bulkman = external 'agent rbc:bulkman'
  boss = external 'agent rbc:boss'
  bulkman -> rbc 'CLI'
  boss -> rbc 'CLI'
  skyscraper -> rbc 'CLI'
  rbc -> bulker 'library'
}
```

- CLI API of app `rbc`, sous-commande `bulker` — modified

```
rbc bulker <target> (--yaml | --markdown) [--json] [--dry-run]
rbc bulker resolve <target> [--json] [--dry-run] [--if-exists]
rbc bulker convert <bulk file> --to yaml|md [--dry-run]
rbc bulker --help | --version
```

Sortie : le bulk de l'epic, dans la forme demandée ; sans `--yaml` ni `--markdown` c'est une erreur d'usage, il n'y a pas de défaut (`--yaml --markdown` écrit les deux). `resolve` accepte l'une ou l'autre forme, ou les deux sur disque. `convert` traduit un bulk d'une forme à l'autre. Codes 0 à 4 inchangés (usage, hors projet, préflight sans écriture, échec d'écriture) ; `--json` reste `version: 2`.

- library API of package `bulker` in app `rbc` — modified

```ts
type Bulk, BulkEntry

interface BulkYAML {
  read(text: string): Bulk;
  write(bulk: Bulk): string;
}

interface BulkMarkdown {
  read(text: string): Bulk;
  write(bulk: Bulk): string;
  entry(markdown: string): BulkEntry;
}
```

Client code: `cmd/rbc` (sous-commande) ; `agents/bulkman.md` (lance `--markdown`) et `agents/boss.md` (passe `--yaml` quand il échange avec un outil client), modifiés par cette story ; Skyscraper (Rooftop) n'importe pas le package, il appelle le CLI et ajoute `project` et `module` (depuis son `rooftop.yaml`) au YAML produit ; bulker les conserve comme champs connus.

## Decisions

- 2026-12-10 — le bulk s'écrit en YAML 0.2 (source, lu par Skyscraper et le relay) et en Markdown (édité à la main par les humains) ; `--yaml` ou `--markdown` obligatoire, erreur d'usage sinon ; bulkman lance `--markdown`, boss passe `--yaml` avec le relay. Why: des humains utilisent le bulk sans le relay. Réf : OQ-BULKERYAML-1.
- 2026-12-11 — le bulk YAML 0.2 est plat : `project`, `module`, `epic`, `infix`, `title`, `featureStatement`, `context`, puis `questions` ; `project` et `module` (infixes en majuscules, underscores permis) sont des champs connus que bulker conserve, il ne les ignore plus ; bulker écrit `epic`, `infix`, `title`, `featureStatement`, `context` depuis l'epic, sans son frontmatter. Why: Skyscraper et le relay valident le même gabarit. Réf : OQ-SKYWATCH-6.
- 2026-12-11 — pas de clé `bulkFormat` : tout document YAML de RB Compound, bulk compris, porte en tête une clé `rbc` (minuscules) avec la version de RB Compound qui l'a écrit ; les versions se mélangent, ni agents ni harness ne la vérifient pour l'instant, une migration automatique viendra si besoin ; un outil comme Rooftop peut être plus strict. Why: une seule règle de version pour tous les documents YAML. Réf : Gap-BULKERYAML-3.
- 2026-12-11 — bulker lit `featureStatement` et `context` sous les anciens et les nouveaux noms de sections de l'epic, sans `dependsOn` sur `epic-sections`. Why: la story peut être codée avant ou après le renommage. Réf : OQ-BULKERYAML-2.
- 2026-12-19 — réconciliation avec `version-key` : `rbc` en tête du bulk porte la version de l'exécutable, qui fait foi, sans valeur en dur dans un AC (tag actuel `v0.1.0-rc.3`, prochain `0.1.0-rc.4`) ; la version d'une entrée est la clé `rbc` de son document source, absente sans avertissement quand il n'en a pas ; la lecture en 0.1 et l'avertissement d'AC-BULKERYAML-1 sont retirés. Why: AC-VERSIONKEY-3 interdit de refuser, corriger ou signaler une version ; D22 de `agent-iteration-3` renvoie cette réconciliation ici.
- 2026-12-19 — les fichiers distribués que la story touche parlent d'un outil client, jamais du relay, de Rooftop ni de Skyscraper ; le code de bulker qui lit les anciens titres d'epic porte l'exception à AC-EPICSECTIONS-4. Why: règle de Nicolas sur les fichiers distribués ; R-EPICSECTIONS-61 et D17 de `agent-iteration-3`.
- 2026-12-19 — lecture non stricte : le socle du bulk est `source`, `key`, `question`, `proposition`, `rationale`, `rloq`, `answer` ; une clé hors socle absente, ou une autre version, ne fait ni planter ni refuser la lecture ou la conversion, sans avertissement. Why: arbitrage de Nicolas ; les autres champs aident un outil client sans conditionner le bulk.

## Documentation updates

- change `go/internal/bulker/README.md` — why: commandes, formats YAML 0.2 et Markdown, `convert`, lecture de l'une ou l'autre forme par `resolve` ; les anciens titres d'epic cités par renvoi à `headers.md` §Legacy markers, et l'exemple d'infix de §Infix remplacé par un exemple neutre, sans nom de projet
- change `skills/compound-routine/references/ubiquitous-language.md` §bulk — why: le bulk a une forme YAML 0.2 (source) et une forme Markdown, produites par `bulker` selon `--yaml` ou `--markdown`
- change `agents/bulkman.md` — why: les commandes changent, il lance `--markdown` par défaut
- change `agents/boss.md` — why: il passe `--yaml` quand il échange avec un outil client, sans nommer l'outil, et chaque rassemblement nomme sa forme
- change `skills/open-question/SKILL.md` §Lifecycle — why: le bulk n'est plus nécessairement `<epic>.bulk.md`
- create `go/internal/bulker/BULK-FORMAT.md` — why: décrire le format 0.2 pour les outils clients, sans en nommer aucun : gabarit plat et son ordre, clé `rbc` en tête (renvoi à `skills/compound-routine/references/frontmatter.md`), `project` et `module` en infixes majuscules avec underscores permis (renvoi à `ubiquitous-language.md` §Identifiers, sans la dupliquer), version RBC par entrée, absente quand le document source n'en a pas, clés inconnues conservées

## Dépendances

- Dep 1 : story `answer-resolve` (`agent-iteration-2`), DONE : elle a renommé `Resolution:` en `Answer:`, nom que reprend le champ `answer` du YAML 0.2.
- Dep 2 : story `version-key` (`agent-iteration-3`), SUBMITTED : elle définit la clé `rbc`, première clé de tout YAML écrit par le Go, et interdit de refuser, corriger ou signaler une version (AC-VERSIONKEY-3).
- Dep 3 : story `oq-bulk-format` de Rooftop, qui consomme ce format (Gap-OQFORMAT-6, répondu).

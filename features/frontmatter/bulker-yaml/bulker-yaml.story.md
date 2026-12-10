---
lastUpdate: '2026-12-10'
feature: bulker-yaml
epic: frontmatter
infix: BULKERYAML
status: ACTIVE
dependsOn: answer-resolve
---
# Story : bulker écrit le bulk en YAML 0.2 ou en Markdown et convertit dans les deux sens

## Story

En tant que Nicolas, je veux que `rbc bulker` écrive le bulk d'un epic en YAML (format 0.2, la forme de base, avec `--yaml`) ou en Markdown (avec `--markdown`), et convertisse les deux formes dans les deux sens, par du code, afin que Skyscraper, le relay, les humains et les agents partagent un même contenu sans conversion faite par un agent, qui coûterait des tokens et ferait des erreurs.

## Contexte & objectif

Aujourd'hui `bulker` rassemble les entrées d'un epic dans `<epic>.bulk.md`, en Markdown. Skyscraper a son propre bulk YAML (format 0.1, `bulkFormat: 1`, `documentation/bulk-yaml-v1.md` du projet Rooftop), rendu à la main : deux bulks, deux producteurs. La story `oq-bulk-format` de Rooftop demande un bulk YAML 0.2 par epic ; Nicolas a tranché (Gap-OQFORMAT-6) : bulker le produit et en est responsable, avec toutes les conversions.

Le code de `go/internal/bulker` a un modèle des entrées (`entry`, `Report`) mais le Markdown y est à la fois le modèle et le format. L'objectif est un modèle unique du bulk, avec deux adaptateurs : YAML (base, 0.2) et Markdown (le `<epic>.bulk.md` actuel et l'entrée Markdown des documents : question, Proposition, Rationale, Rloq, Answer). Skyscraper ajoute seulement `project` et `module` ; bulker les ignore et les conserve comme clés inconnues.

Les deux fichiers existent : la source est le YAML, lu par Skyscraper et le relay, mais des humains utilisent le bulk sans le relay et écrivent à la main dans le Markdown. La commande exige donc `--yaml` ou `--markdown`, sans défaut ; bulkman (appelé par l'humain) passe `--markdown`, boss passe `--yaml` quand il communique avec le relay.

Depuis `answer-resolve`, la ligne de réponse s'appelle `Answer:` et non plus `Resolution:` ; le champ YAML 0.2 suit ce nom (`answer`, là où le 0.1 disait `resolution`).

## Acceptance Criteria

- AC-BULKERYAML-1 : Given les entrées en attente d'un epic, When `rbc bulker <epic> --yaml` tourne, Then il écrit un seul fichier YAML 0.2 par epic, un document YAML 1.2 que tout parseur relit à l'identique, sans anchor, alias ni tag, qui porte sa version de format 0.2 et, par entrée, `source`, `key`, `question`, `proposition`, `rationale`, `rloq`, `answer` (absent tant que la question est en attente) et la version RBC du document source (celle du frontmatter, ou 0.1 avec un avertissement dans le rapport quand le document n'en a pas) ; avec `--markdown` il écrit `<epic>.bulk.md` selon la même version, et avec les deux options les deux fichiers
- AC-BULKERYAML-3 : Given un bulk YAML 0.2, éventuellement complété par Skyscraper (`project`, `module`, ou toute clé inconnue, au niveau du bulk ou d'une entrée), When `rbc bulker` le convertit en Markdown puis le reconvertit en YAML (et inversement), Then question, Proposition, Rationale, Rloq et Answer sont inchangées, octet pour octet, les clés inconnues sont conservées avec leur valeur sans erreur ni avertissement, et un second passage n'écrit rien
- AC-BULKERYAML-5 : Given un bulk aux Answers remplies, sous forme YAML ou Markdown, que l'un des fichiers, l'autre ou les deux soient sur disque, When `rbc bulker resolve <epic>` tourne, Then chaque Answer est copiée dans la ligne `Answer:` vide de sa source, comme aujourd'hui (préflight sans écriture, code 3, rapport `version: 2`, une seule édition par entrée), puis les formes présentes sur disque sont reconstruites
- AC-BULKERYAML-6 : Given les cas limites, When ils sont rejoués, Then une entrée sans clé est écartée et signalée ; un YAML invalide, ou de version inconnue, est refusé sans qu'aucune source ne soit écrite ; une Answer déjà remplie dans la source l'emporte sur celle du bulk, jamais remplacée en silence ; quand les deux formes sont sur disque, des Answers différentes pour une même entrée font échouer le préflight (code 3), et une forme seule se lit sans condition ; un bulk 0.1 de Skyscraper (`bulkFormat: 1`) est refusé avec un message qui nomme la version
- AC-BULKERYAML-7 : Given le code de `go/internal/bulker`, When les tests tournent, Then un seul modèle du bulk est partagé par les deux adaptateurs, le rendu Markdown actuel reste identique octet pour octet sur le corpus gelé de `testdata/`, et aucun agent n'intervient dans une conversion
- AC-BULKERYAML-8 : Given la commande `rbc bulker <epic>` lancée sans `--yaml` ni `--markdown`, When elle tourne, Then elle échoue par une erreur d'usage (code 1) qui nomme les deux options, et n'écrit aucun fichier
- AC-BULKERYAML-9 : Given les agents du pipeline, When ils appellent `rbc bulker`, Then `agents/bulkman.md` lance `--markdown` par défaut (l'humain l'appelle) et `agents/boss.md` passe `--yaml` quand il communique avec le relay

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

Client code: `cmd/rbc` (sous-commande) ; `agents/bulkman.md` (lance `--markdown`) et `agents/boss.md` (passe `--yaml` avec le relay), modifiés par cette story ; Skyscraper (Rooftop) n'importe pas le package, il appelle le CLI et ajoute `project` et `module` au YAML produit.

## Decisions

- 2026-12-10 — le bulk s'écrit en YAML 0.2 (source, lu par Skyscraper et le relay) et en Markdown (édité à la main par les humains) ; `--yaml` ou `--markdown` obligatoire, erreur d'usage sinon ; bulkman lance `--markdown`, boss passe `--yaml` avec le relay. Why: des humains utilisent le bulk sans le relay. Réf : OQ-BULKERYAML-1.

## Documentation updates

- change `go/internal/bulker/README.md` — why: commandes, formats YAML 0.2 et Markdown, `convert`, lecture de l'une ou l'autre forme par `resolve`
- change `skills/compound-routine/references/ubiquitous-language.md` §bulk — why: le bulk a une forme YAML 0.2 (source) et une forme Markdown, produites par `bulker` selon `--yaml` ou `--markdown`
- change `agents/bulkman.md` — why: les commandes changent, il lance `--markdown` par défaut
- change `agents/boss.md` — why: il passe `--yaml` quand il communique avec le relay
- change `skills/open-question/SKILL.md` §Lifecycle — why: le bulk n'est plus nécessairement `<epic>.bulk.md`
- create `go/internal/bulker/BULK-FORMAT.md` — why: décrire le format 0.2 (champs, version RBC par entrée, clés inconnues conservées), repris de `documentation/bulk-yaml-v1.md` de Rooftop

## Dépendances

- Dep 1 : story `answer-resolve` (`agent-iteration-2`), SUBMITTED : elle a renommé `Resolution:` en `Answer:`, nom que reprend le champ `answer` du YAML 0.2.
- Dep 2 : la clé de version RBC du frontmatter est définie par la story `structure` de Rooftop ; tant qu'elle n'existe pas, tout document est lu en 0.1 (AC-BULKERYAML-1).
- Dep 3 : story `oq-bulk-format` de Rooftop, qui consomme ce format (Gap-OQFORMAT-6, répondu).

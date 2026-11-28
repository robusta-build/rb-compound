# Story : Le schéma du frontmatter Compound

**Dernière mise à jour :** 2026-11-28
**Feature :** frontmatter-schema
**Infix :** FRONTSCHEMA
**Status :** ACTIVE

## Story

En tant que Nicolas, je veux un schéma unique des clés du frontmatter (noms, types, valeurs permises, correspondance avec les marqueurs gras d'aujourd'hui), afin que le parser, la migration, le hook, bulker et les agents lisent et écrivent les mêmes métadonnées sans deviner.

## Contexte & objectif

Aujourd'hui les métadonnées sont des lignes grasses en deux séries, française et anglaise (`skills/compound-routine/references/headers.md`). L'epic `frontmatter` les remplace par un bloc YAML en tête de fichier. Avant tout code, il faut fixer ce que ce bloc contient. Cette story est la référence que `frontmatter-parser`, `frontmatter-migrate`, `frontmatter-bulker`, `frontmatter-hook` et `frontmatter-agents` citent ; elle n'écrit aucun programme.

## Les clés

Une seule série, en anglais, camelCase, quelle que soit la langue du projet. Valeurs : chaînes, jamais de liste ni d'objet (l'union `string | number | boolean` reste la marge d'évolution).

- `lastUpdate` : date `YYYY-MM-DD`, en chaîne. Tous les documents.
- `feature` : slug de la feature. Story, design, brainstorm.
- `epic` : slug de l'epic. Epic.
- `infix` : l'infix du document. Epic, story, design, brainstorm, fix.
- `status` : le mot seul. Story : `ACTIVE`, `SUBMITTED`, `LANDED`, `DONE`. Design : `DRAFT`, `APPROVED`, `IMPLEMENTED`. Fix : `OPEN`, `CLOSED`.
- `statusDate` : date du statut, en chaîne. Absente tant que le statut n'en porte pas (ACTIVE, DRAFT).
- `commit` : sha abrégé, toujours une chaîne.
- `branch` : branche d'intégration d'un statut DONE.
- `version` : `POC`, `MVP`, `V1`, `V2`. Epic.
- `module` : id lu dans `roadmap.yaml`. Epic, absente sans module.
- `dependsOn` : ids d'epics séparés par des virgules. Epic, absente sans dépendance.
- `owner` : chemin du document propriétaire. Fix.
- `grain` : grain du fix (`BATCH`). Fix.
- `sources` : liens relatifs séparés par des virgules. Design. Un lien contenant une virgule est signalé par `check`.

Clés par type de document :

- `.epic` : requises `lastUpdate`, `epic`, `infix`, `version` ; optionnelles `module`, `dependsOn` ; pas de `status`.
- `.story` : requises `lastUpdate`, `feature`, `infix`, `status` ; `statusDate` pour SUBMITTED et DONE, `commit` pour SUBMITTED et DONE quand il est connu, `branch` pour DONE quand elle est connue.
- `.design` : requises `lastUpdate`, `feature`, `infix`, `status` ; optionnelles `statusDate`, `sources`, et `commit` pour IMPLEMENTED quand il est connu.
- `.brainstorm` : requises `lastUpdate`, `infix` ; `feature` seulement si elle est déjà écrite.
- `.fix` : requises `lastUpdate`, `owner`, `infix`, `status`, `grain`.

Règles :

- Le `status` des designs et des fix suit la règle du mot seul, comme celui des stories ; la date et le commit vont dans `statusDate` et `commit`.
- Ordre d'écriture : `lastUpdate`, `feature`, `epic`, `infix`, `status`, `statusDate`, `commit`, `branch`, puis les autres, les clés inconnues à la fin.
- L'écrivain met entre guillemets simples (guillemet interne doublé) `lastUpdate`, `statusDate`, `commit`, `branch`, `sources`, et toute autre valeur que YAML lirait de travers ; le lecteur rend les clés connues en texte, quoi que YAML devine.
- Statut composite partiel : la date seule donne `statusDate`, les clés absentes restent absentes, le document reste valide.
- Texte libre après la date d'un statut (`APPROVED (2026-08-08 — validé par l'humain)`) : `statusDate` prend la date ; le reste est gardé sur une ligne de note du corps, sous le frontmatter, et la migration le rapporte.
- Un statut `LANDED` ou `READY` est gardé tel quel, valide en lecture comme legacy ; aucun écrivain ne produit ces mots.
- Une clé légale pour un autre type (`status` dans un epic, `owner` dans une story) compte comme clé inconnue.

## Table marqueur vers clé

Chaque marqueur, dans les deux séries, avec ou sans espace avant les deux-points (`**Status :**`, `**Status:**`), donne les mêmes clés :

- `**Dernière mise à jour :**` ou `**Last update :**` → `lastUpdate`
- `**Date :**` (brainstorm) → `lastUpdate`
- `**Feature :**`, `**Epic :**`, `**Infix :**`, `**Version :**`, `**Module :**`, `**Owner :**`, `**Grain :**` → `feature`, `epic`, `infix`, `version`, `module`, `owner`, `grain`
- `**Depends on :**` → `dependsOn`
- `**Sources:**` → `sources`
- `**Status :** <MOT>` → `status`
- `**Status :** SUBMITTED (AAAA-MM-JJ, commit abc1234)` ou sa forme anglaise → `status`, `statusDate`, `commit`
- `**Status :** DONE (AAAA-MM-JJ, commit abc1234 sur <branche>)` ou `on <branch>` → `status`, `statusDate`, `commit`, `branch`
- `**Participants :**`, `**Source :**` (brainstorm) : pas de clé, ils restent dans le corps.
- `# Story :`, `# Epic :`, `# Fix :` et tous les titres de section : pas de clé, ils restent dans le corps.

Les anciens statuts se lisent comme dans storyman : `LANDED` vaut `SUBMITTED`, `READY` vaut `ACTIVE`, sans que le schéma les écrive.

## Acceptance Criteria

- AC-FRONTSCHEMA-1 : Given un document de chaque type (`.epic`, `.story`, `.design`, `.brainstorm`, `.fix`), When on lit le schéma, Then la matrice type de document par clé donne pour chaque clé son caractère requis, optionnel ou absent, et son type de valeur
- AC-FRONTSCHEMA-2 : Given un marqueur gras de la série française ou anglaise, avec ou sans espace avant les deux-points, brainstorm compris, When on cherche son sort dans la table, Then un seul jeu de clés répond, le même pour les deux séries, ou la table le déclare texte du corps
- AC-FRONTSCHEMA-3 : Given un statut composite (`SUBMITTED (date, commit abc1234)`, `DONE (…, commit abc1234 sur <branche>)`, forme partielle ou avec texte libre), When on le décompose, Then `status` porte le mot seul, et la date, le commit et la branche présents vont dans `statusDate`, `commit`, `branch`
- AC-FRONTSCHEMA-4 : Given un fichier `.fix.md`, When on lit le schéma, Then ses clés (`owner`, `infix`, `status`, `grain`, `lastUpdate`) y figurent avec leurs valeurs permises
- AC-FRONTSCHEMA-5 : Given les valeurs ambiguës en YAML (un sha `1234567` ou `1e10234`, une date, une branche `2026`, `no` ou `null`), When la clé est écrite puis relue, Then la valeur revient à l'identique, en chaîne, pour `commit`, `statusDate`, `lastUpdate`, `branch`
- AC-FRONTSCHEMA-6 : Given `check` sur un frontmatter, When il rencontre une clé inconnue, un `status` hors de son jeu ou une valeur structurée, Then la clé inconnue est conservée par tout écrivain et signalée en avertissement sans changer le code de sortie ; le `status` hors jeu et la valeur structurée sont des erreurs ; chaque signalement nomme le fichier et la ligne
- AC-FRONTSCHEMA-7 : Given les cas limites métier, When ils sont rejoués, Then une story SUBMITTED ou DONE rouverte en ACTIVE perd `statusDate`, `commit` et `branch` avec l'ancien statut ; un document sans date de statut est valide, la clé est omise ; un document `LANDED` ou `READY` est valide comme legacy

## Boundaries

Un format que d'autres programmes lisent. Aucune API de code touchée ; le schéma contraint la bibliothèque du package `frontmatter` et sa commande `check`. Les noms sont une esquisse, fixée par designman.

### library API of package `frontmatter` — new

```ts
type Key = 'lastUpdate' | 'feature' | 'epic' | 'infix' | 'status' | 'statusDate'
  | 'commit' | 'branch' | 'version' | 'module' | 'dependsOn' | 'owner' | 'grain' | 'sources'

// some keys, strings only for now; the scalar union stays as room for later
type Meta = Partial<Record<Key, string>>
```

### CLI API of package `frontmatter` — new

- `frontmatter check <target> [--json]` : signale, par fichier, les sorts de AC-FRONTSCHEMA-6. Les codes de sortie restent ceux de l'epic.

## Documentation updates

- create le schéma des clés, la matrice par type et la table marqueur vers clé in `skills/compound-routine/references/frontmatter.md` — why: référence unique des lecteurs et des writers
- change le préambule de `skills/compound-routine/references/headers.md` — why: renvoyer les marqueurs de métadonnées vers cette référence

## Dependencies

- Dep 1 : aucune. Cette story bloque `frontmatter-parser`, `frontmatter-migrate`, `frontmatter-bulker`, `frontmatter-hook` et `frontmatter-agents` (Batch B1 de l'epic).

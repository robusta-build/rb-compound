# Story : Le schéma du frontmatter Compound

**Dernière mise à jour :** 2026-11-28
**Feature :** frontmatter-schema
**Infix :** FRONTSCHEMA
**Status :** SUBMITTED (2026-11-28, commit 1d43c0c)

## Story

En tant que Nicolas, je veux un schéma unique des clés du frontmatter (noms, types, valeurs permises, correspondance avec les marqueurs gras d'aujourd'hui), afin que le parser, la migration, le hook, bulker et les agents lisent et écrivent les mêmes métadonnées sans deviner.

## Contexte & objectif

Les métadonnées passent des lignes grasses en deux séries à un bloc YAML en tête de fichier. Cette story fixe ce bloc : les clés, la matrice par type de document et la table marqueur vers clé. Elle n'écrit aucun programme ; `frontmatter-parser`, `frontmatter-migrate`, `frontmatter-bulker`, `frontmatter-hook` et `frontmatter-agents` la citent.

## Livré

### Requirements

- R-FRONTSCHEMA-01 : the frontmatter carries only the 14 keys of `Key`, in English camelCase whatever the project's language, each value one scalar read as text.
- R-FRONTSCHEMA-02 : each document kind has its row of required, optional and unknown keys, the status-carried keys depending on the current status.
- R-FRONTSCHEMA-03 : `status`, `version`, `grain`, the two dates and `commit` accept only the values of their grammar; `LANDED` and `READY` are valid on a story as legacy.
- R-FRONTSCHEMA-21 : every marker of the header zone, French or English series, with or without a space before the colon, gives one fixed set of keys or stays body text.
- R-FRONTSCHEMA-22 : a composite status gives `status`, then `statusDate`, `commit` and `branch` when present; a rest beyond the canonical grammar becomes a `Status note:` line.
- R-FRONTSCHEMA-41 : writers emit the keys in schema order, quote the values the format names, and keep unknown keys byte for byte.
- R-FRONTSCHEMA-42 : readers return every known key as its written text, whatever YAML resolves.
- R-FRONTSCHEMA-43 : a status change removes `statusDate`, `commit` and `branch` before writing those the new status carries.
- R-FRONTSCHEMA-61 : `check` reports each finding with its file, line, severity and reason; warnings leave the exit code at 0, an error sets it to 3.
- R-FRONTSCHEMA-81 : `skills/compound-routine/references/frontmatter.md` carries the format block of this design, and `headers.md` sends its metadata markers there.

### Acceptance Criteria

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

- créé le schéma des clés, la matrice par type et la table marqueur vers clé dans `skills/compound-routine/references/frontmatter.md`
- changé le préambule de `skills/compound-routine/references/headers.md` : il renvoie les marqueurs de métadonnées vers cette référence

## Dependencies

- Dep 1 : aucune. Cette story bloque `frontmatter-parser`, `frontmatter-migrate`, `frontmatter-bulker`, `frontmatter-hook` et `frontmatter-agents` (Batch B1 de l'epic).

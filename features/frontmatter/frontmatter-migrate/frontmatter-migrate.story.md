# Story : Migration et contrôle d'un projet entier vers le frontmatter

**Dernière mise à jour :** 2026-11-28
**Feature :** frontmatter-migrate
**Infix :** FRONTMIGRATE
**Status :** ACTIVE

## Story

En tant que Nicolas, je veux deux commandes déterministes, `frontmatter migrate` et `frontmatter check`, lancées par un skill `rb-compound:frontmatter` sur un projet entier, afin de passer tous les documents Compound du marqueur gras au frontmatter, `__done/` et `__future/` compris, puis de vérifier le résultat sans agent, sous Windows comme sous macOS.

## Contexte & objectif

Le package `go/internal/frontmatter` lit et écrit un frontmatter (`Parse`, `Stringify`), mais ne connaît aucun type de document et la sous-commande `frontmatter` n'imprime que son usage. Cette story ajoute `migrate` et `check`, et les règles par type de document que le schéma (`frontmatter-schema`) a confiées ici : `Schema` et `DocKind` (D26, D28), avec la lecture des marqueurs gras et le contrôleur.

Elle porte aussi le skill `rb-compound:frontmatter`, que `frontmatter-parser` n'a pas livré (R-FRONTPARSER-82, AC-FRONTPARSER-6, D30) : c'est la première story où la sous-commande fait quelque chose.

## Livrables hors documentation

Écrits par l'implémentation, pas par docman :

- créer `skills/frontmatter/SKILL.md` : la commande de lancement par OS, entrée nommée directement, sans shell (macOS, Linux : `go/bin/rb-compound`, Windows : `go/bin/rb-compound.exe`), `migrate`, `check`, leurs options et codes de sortie, l'ordre d'usage `check`, `migrate --dry-run`, `migrate`, `check`
- changer `README.md` §Skills (le skill y est listé) et §Compatibility (« No hook or skill calls it yet » devient faux)

## Règles de migration

- Le parcours prend un dossier (racine du projet ou epic), jamais un fichier seul ; une cible hors du projet Claude est refusée. Il ignore `_done/`, `__chore/`, `node_modules/`, `dist/` et les entrées commençant par un point, mais ni `__done/` ni `__future/`.
- Seules les lignes de marqueurs de la zone d'en-tête (avant le premier titre `## `) sont migrées ; une ligne grasse plus bas est du corps et reste. Un marqueur répété dans la zone : le premier gagne, les suivants restent dans le corps.
- Une clé requise absente n'est pas inventée : `migrate` écrit ce qui existe, sort à 0, et `check` signale la clé manquante.
- Un statut hérité (`LANDED`, `READY`) est écrit tel quel, sans réécriture.
- Le frontmatter gagne sur les marqueurs gras. Les lignes grasses de même valeur sont retirées ; une valeur différente laisse seul ce fichier intact, les autres sont migrés, le run sort à 3 et le rapport nomme chaque conflit. Réf : OQ-FRONTMATTER-8
- Le programme ne vérifie pas l'état de l'arbre git ; le skill demande de lancer `migrate` sur un arbre propre.
- Chaque fichier garde ses fins de ligne (CRLF ou LF) et son absence ou sa présence de BOM ; le frontmatter écrit les reprend, le diff git se limite à l'en-tête. Réf : OQ-FRONTMATTER-9
- Les agents modifient le frontmatter avec Edit ; le programme ne fait que `migrate` et `check`. Réf : OQ-FRONTMATTER-10
- Documents visés : `.epic`, `.story`, `.design`, `.brainstorm`, `.fix`. `.bulk.md` et `.prd.md` ne sont jamais touchés.
- Un statut composite donne `status`, `statusDate`, `commit`, `branch` ; un reste hors grammaire (commit trop court, raison de réouverture) devient une ligne `Status note:` à la place de la ligne de statut. Le corps ne change pas, hors les lignes de marqueurs migrées.

## Acceptance Criteria

- AC-FRONTMIGRATE-1 : Given un projet dont les epics, stories, designs, brainstorms et fixes portent des marqueurs gras, séries française et anglaise mêlées, `__done/` et `__future/` compris, When `migrate` le traite, Then chaque document porte le frontmatter de son type avec ce qui existe (une clé requise absente n'est pas inventée), les lignes de marqueurs migrées ont quitté l'en-tête, le corps est inchangé, et le rapport liste chaque fichier écrit
- AC-FRONTMIGRATE-2 : Given un second `migrate` sur un projet déjà migré, ou des fichiers qui portent à la fois un frontmatter et des marqueurs gras, When `migrate` les traite, Then un projet déjà migré n'écrit aucun fichier et sort à 0 ; les lignes grasses de même valeur sont retirées ; un fichier à valeur différente reste intact, les autres sont migrés, le run sort à 3 et le rapport nomme chaque conflit
- AC-FRONTMIGRATE-3 : Given des fichiers CRLF, LF, avec ou sans BOM, ou aux fins de ligne mêlées, When `migrate` les écrit, Then chacun garde son BOM et ses fins de ligne, le frontmatter prend celle de la première ligne, et le diff git se limite à l'en-tête
- AC-FRONTMIGRATE-4 : Given `--dry-run` sur `migrate` et `--json` sur `migrate` comme sur `check`, When ils tournent, Then `--dry-run` n'écrit rien, liste les fichiers que le vrai run écrirait, archivés compris, et sort comme lui (3 sur un conflit) ; `--json` imprime le rapport en un seul objet sur stdout
- AC-FRONTMIGRATE-5 : Given un projet migré à moitié, When `check` le parcourt, Then il n'écrit rien, signale en erreur, avec fichier et ligne, chaque frontmatter absent, clé manquante, valeur hors grammaire, statut hors jeu et valeur structurée ; en avertissement une clé inconnue, une virgule dans un lien, une ligne réparée par la lecture tolérante et un marqueur gras resté à côté d'un frontmatter ; il sort à 3 s'il y a au moins une erreur, à 0 sinon, archives comprises
- AC-FRONTMIGRATE-6 : Given le skill `rb-compound:frontmatter`, When un utilisateur sous macOS, Linux ou Windows le charge, Then il y lit la commande de lancement de son OS, sans shell, l'usage de `migrate` et `check`, et la consigne de lancer `migrate` sur un arbre git propre
- AC-FRONTMIGRATE-7 : Given les cas limites métier, When ils sont rejoués, Then une cible hors du projet Claude sort à 2 avant toute lecture ; un usage invalide sort à 1 ; un document illisible ou à valeur structurée sort à 3 avant toute écriture ; un échec d'écriture (fichier verrouillé sous Windows) sort à 4 en nommant le fichier en échec et ceux déjà remplacés, et un second `migrate` finit le travail ; une story rouverte en `ACTIVE` perd `statusDate`, `commit` et `branch` et garde sa raison en `Status note:` ; un statut `DONE` au commit trop court garde `DONE` et le reste en `Status note:`, sans erreur au `check` ; un document sans date de statut reste valide ; une story `LANDED` ou `READY` reste valide, écrite telle quelle ; une ligne grasse après le premier `## ` reste dans le corps ; un fichier sous `node_modules/` n'est pas touché ; un fichier vide n'a pas d'en-tête à migrer et `check` le signale en erreur

## Boundaries

Zoom : le package `frontmatter` du module `go`, sa sous-commande, le skill. Noms fixés par designman.

### library API of package `frontmatter` — modified

Client code : commandes `migrate` et `check`, puis `bulker` et le hook (stories suivantes). Reprend les contrats de `frontmatter-schema` (Key, DocKind, Presence, Schema, Markers, Checker, Finding), à implémenter ici en Go.

```go
type DocKind string // epic, story, design, brainstorm, fix
func (s Schema) Presence(kind DocKind, key string, status string) Presence
func (s Schema) Validate(kind DocKind, key, value string) (Reason, bool)
func ReadMarker(line string) (meta Meta, note string, ok bool)
func Check(kind DocKind, file, text string) []Finding
```

### CLI API of package `frontmatter` — modified

- `frontmatter migrate <target> [--dry-run] [--json]` : écrit les frontmatters, rapporte ce qu'il écrit
- `frontmatter check <target> [--json]` : n'écrit rien, un signalement par ligne `<file>:<line>: <severity>: <reason> <key>`
- Codes de sortie, sur le modèle de `bulker` : 0 succès (un run sans effet compris), 1 usage, 2 cible hors du projet Claude, 3 `migrate` : document illisible ou à valeur structurée (rien écrit, contrôle préalable) ou au moins un conflit (les fichiers sans conflit sont écrits) ; `check` : au moins une erreur, 4 échec d'écriture
- Écriture atomique par fichier (fichier temporaire voisin, puis renommage) ; les écritures n'ont lieu qu'après un contrôle préalable de tout ce que le run toucherait

### skill `rb-compound:frontmatter` — new

`skills/frontmatter/SKILL.md`, sans agent : lance l'exécutable `rb-compound` par OS.

## Documentation updates

- change `skills/compound-routine/references/frontmatter.md` — why : `migrate`, ses codes de sortie dont le 4 (échec d'écriture), les règles de conflit et de fins de ligne ; les raisons de `check` : `repaired-line` et `bold-marker` en avertissement, celles du parseur (`unclosed-block`, `not-key-value`, `unsupported-yaml`, `structured-value`) en erreur
- change `go/README.md` et `go/go.archi.md` — why : les sous-commandes `migrate` et `check` ; la sous-commande `frontmatter` n'est plus « sans commande » (archiman)
- change `rb-compound.archi.md` — why : le skill `frontmatter` et le module `go` qui ne se limite plus à `version` (archiman root)

## Dependencies

- Dep 1 : `frontmatter-schema`, `frontmatter-go` et le package de `frontmatter-parser`, livrés
- Dep 2 : les binaires de `go/bin/` sont à reconstruire quand les sources changent (`go run ./cmd/build build`, puis `check`)
- Dep 3 : cette story débloque `frontmatter-agents` (B5) et, via lui, `frontmatter-dogfood` (B6)

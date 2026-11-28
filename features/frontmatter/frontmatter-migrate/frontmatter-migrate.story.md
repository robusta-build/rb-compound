# Story : Migration et contrôle d'un projet entier vers le frontmatter

**Dernière mise à jour :** 2026-11-28
**Feature :** frontmatter-migrate
**Infix :** FRONTMIGRATE
**Status :** SUBMITTED (2026-11-28, commit 27767bf)

## Story

En tant que Nicolas, je veux deux commandes déterministes, `frontmatter migrate` et `frontmatter check`, lancées par un skill `rb-compound:frontmatter` sur un projet entier, afin de passer tous les documents Compound du marqueur gras au frontmatter, `__done/` et `__future/` compris, puis de vérifier le résultat sans agent, sous Windows comme sous macOS.

## Contexte & objectif

La sous-commande `frontmatter` n'imprimait que son usage ; elle porte maintenant `migrate` et `check`, avec les règles par type de document confiées ici par `frontmatter-schema` (`Schema`, `DocKind`, lecture des marqueurs gras, contrôleur). Le skill `rb-compound:frontmatter`, que `frontmatter-parser` n'avait pas livré, est livré avec elle.

## Livré

### Exigences

- R-FRONTMIGRATE-01 : `KindOf` gives `epic`, `story`, `design`, `brainstorm`, `fix` for the five suffixes and nothing for `.bulk.md`, `.prd.md` or any other file.
- R-FRONTMIGRATE-02 : `KeyPresence` returns the presence of frontmatter.md §Presence per kind, status-carried keys by the current status, `LANDED` read as `SUBMITTED` and `READY` as `ACTIVE`.
- R-FRONTMIGRATE-03 : `Validate` accepts only the grammar of each key of frontmatter.md §Keys, legacy statuses included on a story, and flags a comma inside a link of `sources`.
- R-FRONTMIGRATE-04 : `ReadMarker` gives the keys of frontmatter.md §Markers to keys for both series, with zero or one space before the colon, `**Date :**` in a brainstorm only, and false for any other line.
- R-FRONTMIGRATE-05 : A status line gives the word as `status`, the canonical date, commit and branch its status carries, and the rest as a note; a status that carries none of them keeps the whole parenthesis as the note.
- R-FRONTMIGRATE-21 : Only markers of the header zone migrate; a later marker of a key already read stays in the body and is reported.
- R-FRONTMIGRATE-22 : Migrated lines are removed, a status line with a note becomes `Status note: <note>` in its place, and every other body byte is unchanged.
- R-FRONTMIGRATE-23 : An existing block wins: a marker of the same value is removed, an absent key is added, a different value leaves the whole text unchanged and names each conflict.
- R-FRONTMIGRATE-24 : A text with no marker in its header zone comes back unchanged and is not written, whatever its block.
- R-FRONTMIGRATE-25 : The BOM and line endings are kept; an added block takes the ending of the file's first line, LF when it has none.
- R-FRONTMIGRATE-26 : A missing required key is not invented and a legacy status is written as read.
- R-FRONTMIGRATE-27 : An unreadable block or a structured value fails the migration of that text with the line of the parser.
- R-FRONTMIGRATE-41 : `Check` reports as errors a missing frontmatter, a missing key, a value out of grammar, a status out of set, a structured value and an unreadable block, and as warnings an unknown key, a comma in a link, a repaired line and a bold marker left beside a block.
- R-FRONTMIGRATE-42 : Each finding names the file, the key's line (line 1 for a missing key or frontmatter), its severity, reason and key, in line order.
- R-FRONTMIGRATE-61 : A usage error exits 1 and a target outside the Claude project exits 2, both before reading any document.
- R-FRONTMIGRATE-62 : The walk takes a directory, includes `__done/` and `__future/`, and skips `_done/`, `__chore/`, `node_modules/`, `dist/`, dot entries and symlinks.
- R-FRONTMIGRATE-63 : `migrate` reads and migrates every document before its first write; an unreadable document exits 3 with nothing written.
- R-FRONTMIGRATE-64 : `migrate` writes each changed, conflict-free file atomically; conflicting files stay intact, the others are written, and the run exits 3 naming every conflict.
- R-FRONTMIGRATE-65 : A write failure stops the run with exit 4, naming the failed file and those already replaced; a second run finishes the job.
- R-FRONTMIGRATE-66 : `--dry-run` writes nothing and reports and exits as the real run.
- R-FRONTMIGRATE-67 : `check` writes nothing and exits 3 on at least one error finding or an unreadable file, 0 otherwise.
- R-FRONTMIGRATE-68 : `--json` prints the report as one object on stdout; paths are relative to the project root with `/` separators.
- R-FRONTMIGRATE-81 : The skill `rb-compound:frontmatter` gives the launch line of each OS without shell, the usage of `migrate` and `check`, and the order clean tree, `check`, `migrate --dry-run`, `migrate`, `check`.
- R-FRONTMIGRATE-82 : README §Skills lists the skill, README §Compatibility no longer says no skill calls the executable.
- R-FRONTMIGRATE-83 : `go/bin/` is rebuilt with the new sources and `go run ./cmd/build check` exits 0.

### Critères d'acceptation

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

## Décisions

- 2026-11-28 — Le skill `skills/frontmatter/SKILL.md`, README §Skills et §Compatibility sont livrés avec l'implémentation, et clôturent R-FRONTPARSER-82 et AC-FRONTPARSER-6. Pourquoi : la sous-commande agit enfin, le skill n'avait plus de raison d'attendre.

## Documentation updates

- changé `skills/compound-routine/references/frontmatter.md` : `migrate`, ses codes de sortie dont le 4, les règles de conflit et de fins de ligne, les raisons de `check`
- changé `go/README.md` : les sous-commandes `migrate` et `check`
- changé `go/go.archi.md` (archiman) : package `internal/frontmattercmd`, sous-commande `frontmatter`
- changé `rb-compound.archi.md` (archiman) : le skill `frontmatter` et le module `go`

## Dépendances

- Dep 1 : `frontmatter-schema`, `frontmatter-go` et le package de `frontmatter-parser`, livrés
- Dep 2 : les binaires de `go/bin/` sont à reconstruire quand les sources changent (`go run ./cmd/build build`, puis `check`)
- Dep 3 : cette story débloque `frontmatter-agents` (B5) et, via lui, `frontmatter-dogfood` (B6)

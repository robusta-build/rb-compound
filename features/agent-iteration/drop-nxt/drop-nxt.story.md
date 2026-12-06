---
lastUpdate: '2026-12-06'
feature: drop-nxt
infix: DROPNXT
status: ACTIVE
reintegration: '2026-12-06'
---
# Story : Sortir `nxt` du plugin

## Story

En tant que Nicolas, je veux que `nxt` ne soit plus une partie de rb-compound, afin que le plugin ne porte pas un raccourci personnel dont les règles divergent de celles du Boss.

## Contexte & objectif

`nxt` est un raccourci local de l'utilisateur, pas un concept du plugin. Il relit l'état de `features/` avec ses propres règles, en parallèle du Boss, et elles divergent : `nxt` propose d'intégrer les réponses avant de lancer `rbc:boss`, alors que le Boss intègre lui-même, et le fera aussi pour le bulk (story `boss-update`).

Décision de Nicolas, 2026-12-06. Hors périmètre : les fixtures `go/internal/bulker/testdata/`, les documents de `features/` déjà livrés, la copie locale de l'utilisateur (`~/.claude/skills/start/SKILL.md`, son `CLAUDE.md`).

## Où `nxt` vit aujourd'hui

- `skills/compound-routine/SKILL.md` : la section `## nxt`, l'entrée `nxt` des Words (ligne 96), et `nxt` dans la description et la liste des signaux d'appel (lignes 5-6).
- `README.md` (compound-routine, `/rbc:start`) et `rb-compound.archi.md` (package `compound-routine`, section de la skill ligne 110, `/rbc:start` ligne 131).
- `agents/boss.md` : l'exemple du rapport `boss prepare` (ligne 213) cite `drop-nxt` ; il prend un nom de story neutre, pour que la recherche de l'AC-DROPNXT-1 reste littérale (D55).
- `agents/designman.md` : la phrase sur le jeton qui cite `nxt`.
- `commands/start.md` : la description, l'étape 3 et la ligne de sortie.
- `skills/compound-routine/references/ubiquitous-language.md` : à retirer s'il le cite (aucune occurrence trouvée à ce jour).

## Acceptance Criteria

- AC-DROPNXT-1 : Given le plugin vivant, When on cherche le mot `nxt` dans `agents/`, `skills/`, `commands/`, `hooks/`, `go/` hors `testdata`, `README.md` et `rb-compound.archi.md`, Then rien ne reste, l'exemple de `agents/boss.md` compris.
- AC-DROPNXT-2 : Given `/rbc:start`, When il tourne, Then il lit `README.md` et `ubiquitous-language.md`, charge `rbc:compound-routine` si le hook ne l'a pas injectée, et affiche le but du projet en 3 lignes au plus et une ligne `<file>: absent` par fichier manquant ; il ne lit pas `features/`, n'affiche aucune option et ne crée aucun fichier ; il ne lit plus `root.archi.md`, et l'archi décrit cette commande.
- AC-DROPNXT-3 : Given la skill `rbc:compound-routine`, When on lit ses Words, Then `oq`, `rloq`, `atw`, `wk` et les autres restent inchangés, et la description ne cite plus `nxt` comme signal d'appel.
- AC-DROPNXT-4 : Given les cas limites, When ils sont rejoués, Then la phrase de `designman` sur le jeton de l'auteur unique se lit sans `nxt` et garde sa règle (`rbc:docman` d'abord, le basculement ensuite) ; un utilisateur qui tape `nxt` ne déclenche aucune réaction du plugin ni le chargement de `rbc:compound-routine` pour ce seul mot ; un projet sans `README.md` ni `ubiquitous-language.md` obtient deux lignes `<file>: absent`, aucun but et aucun fichier créé ; un document de `features/` encore en cours qui cite `nxt` est hors des chemins cherchés et reste tel quel ; les fixtures `testdata/`, les documents livrés de `features/` et la copie locale de l'utilisateur ne changent pas ; `go run ./cmd/build check` reste vert.

## Boundaries

Aucune API touchée : des fichiers de prose du plugin, et le texte de la commande `/rbc:start`.

## Décisions

- 2026-12-06 — `/rbc:start` n'affiche plus que le but du projet et les fichiers absents, sans état de `features/` ni option. Why: tout état affiché serait un second `nxt` ; l'utilisateur lance `rbc:boss` ou écrit son propre raccourci.
- 2026-12-06 — l'exemple `drop-nxt` de `agents/boss.md` est renommé, la recherche de l'AC-DROPNXT-1 reste littérale. Why: l'exemple ne désigne aucune dépendance réelle. Réf : Gap-DROPNXT-1
- 2026-12-06 — l'archi suit la commande : `rb-compound.archi.md` ligne 131 ne cite plus `root.archi.md` parmi les lectures de `/rbc:start`. Why: la commande est le texte exécuté, l'archi la décrit. Réf : OQ-DROPNXT-2

## Documentation updates

- change la section nxt, les Words et la description en `skills/compound-routine/SKILL.md` — why: `nxt` quitte la routine
- change `README.md` et `rb-compound.archi.md` (lignes 110 et 131) — why: ni package ni commande ne cite plus `nxt` ; `/rbc:start` s'arrête au but du projet, sans `root.archi.md`

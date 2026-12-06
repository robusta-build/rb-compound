---
lastUpdate: '2026-12-06'
feature: drop-nxt
infix: DROPNXT
status: SUBMITTED
statusDate: '2026-12-06'
commit: '4309057'
reintegration: '2026-12-06'
---
# Story : Sortir `nxt` du plugin

## Story

En tant que Nicolas, je veux que `nxt` ne soit plus une partie de rb-compound, afin que le plugin ne porte pas un raccourci personnel dont les règles divergent de celles du Boss.

## Contexte & objectif

`nxt` était un raccourci local de l'utilisateur relisant `features/` avec ses propres règles, en parallèle du Boss. Il est sorti du plugin ; `/rbc:start` s'arrête au but du projet. Hors périmètre : les fixtures `testdata/`, les documents livrés de `features/`, la copie locale de l'utilisateur.

## Livré

### Exigences

- R-DROPNXT-01 : `skills/compound-routine/SKILL.md` loses its `## nxt` section whole; no other section moves or changes.
- R-DROPNXT-02 : the Words lose the `nxt` entry; the entries `oq`, `rloq`, `atw`, `wk`, `lgtm`, `pmf` stay byte for byte, in their order.
- R-DROPNXT-03 : the `description` cites `nxt` neither in its scope list nor among the words that trigger a load; the rest of it stays as written.
- R-DROPNXT-21 : `commands/start.md` has the description `Load the purpose of this project and the Compound routine.`; its header comment names no `nxt` and no `Design: drop-nxt` line (the slug would match the search of R-DROPNXT-82); it adds the line `Requirements: R-DROPNXT-21, R-DROPNXT-22, R-DROPNXT-23`.
- R-DROPNXT-22 : step 3 leaves; step 1 keeps its two reads and its `No *.archi.md`, and adds that nothing in `features/` is read.
- R-DROPNXT-23 : the printed list holds the purpose and the `<file>: absent` lines only; no option, no `nxt` output.
- R-DROPNXT-41 : `agents/designman.md` §Status ownership keeps the sentence on the single author and drops the one that names `nxt`.
- R-DROPNXT-42 : `agents/boss.md`, report example of `boss prepare`: `drop-nxt` becomes `tax-rates`, a name no story of the plugin carries.
- R-DROPNXT-61 : `README.md` §Skills, bullet compound-routine: `nxt` leaves the content, the list of words and the list of explicit calls; §Command describes `/rbc:start` as per the CLI block above.
- R-DROPNXT-62 : `rb-compound.archi.md`: package `compound-routine` (line 21) and the skill bullet (line 109) drop `nxt`, the sub-bullet of line 110 leaves, the `/rbc:start` bullet (line 131) matches the CLI block above, without `root.archi.md`; `**Last updated:**` set to the delivery date.
- R-DROPNXT-81 : unchanged: `go/` (its `testdata/` included), `hooks/`, `skills/compound-routine/references/` (no occurrence of `nxt`), the documents of `features/`, the user's local copy.
- R-DROPNXT-82 : `grep -rnw nxt agents skills commands hooks go README.md rb-compound.archi.md --exclude-dir=testdata`, from the project root, prints nothing.
- R-DROPNXT-83 : the implementation edits every file of R-DROPNXT-01 to R-DROPNXT-62, `README.md` and `rb-compound.archi.md` included, so AC-DROPNXT-1 and AC-DROPNXT-3 pass before submit; at submit, docman finds those bullets of the story's Documentation updates already done and checks them.

### Acceptance Criteria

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
- 2026-12-06 — l'en-tête de `commands/start.md` perd la ligne `Design: drop-nxt` et garde la ligne `Requirements`. Why: le slug aurait fait échouer la recherche de l'AC-DROPNXT-1. Réf : OQ-DROPNXT-1

## Documentation updates

- changé la section nxt, les Words et la description en `skills/compound-routine/SKILL.md` — why: `nxt` quitte la routine
- changé `README.md` et `rb-compound.archi.md` (lignes 110 et 131) — why: ni package ni commande ne cite plus `nxt` ; `/rbc:start` s'arrête au but du projet, sans `root.archi.md`
- changé `commands/start.md` — why: `/rbc:start` s'arrête au but du projet ; la description et l'en-tête ne citent plus `nxt`, l'étape 3 (lancer `nxt`) est supprimée, l'étape 1 ne lit rien dans `features/`
- changé `agents/boss.md` — why: l'exemple `drop-nxt` d'une story bloquée devient `tax-rates`, la recherche `nxt` de l'AC-DROPNXT-1 reste littérale (D55)
- changé `agents/designman.md` — why: la phrase disant que `nxt` lit le jeton IMPLEMENTED est supprimée, `nxt` quitte le plugin

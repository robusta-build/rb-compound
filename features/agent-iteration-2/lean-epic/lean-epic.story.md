---
lastUpdate: '2026-12-08'
feature: lean-epic
infix: LEANEPIC
status: ACTIVE
reintegration: '2026-12-08'
---
# Story : Fichier d'epic court

## Story

En tant que Nicolas, je veux un fichier d'epic réduit à une ligne par story, afin que les agents ne relisent plus 2,6 Mo d'epic à chaque tour.

## Contexte & objectif

Mesure sur une autre epic (`resolveur`, 17 stories) : le fichier d'epic est relu 85 fois pour 2,6 Mo, dans une mesure totale de 3,76 milliards de tokens relus du cache. Le coût suit le nombre de tours multiplié par la taille du contexte.

Deux leviers : une epic courte, et `decisions-and-questions.md` (écrit par le harnais Go, lu par le rejeu) hors de la lecture courante de boss. Le harnais et les tests ne changent pas.

## Format de l'epic

- `## Fait` et `## À faire` : une ligne par story, `[<feature>](<chemin>) — <20 mots au plus> — <statut>`.
- Statuts : `not-ready` (des OQ à trancher), `ready` (aucune OQ), `brainstorm`, `design-file`, `submitted`, `done`. `submitted` reste dans Fait jusqu'au passage de la QA à `done`. `landed` n'est plus écrit.
- Plus d'historique de livraison dans l'epic (« Faits établis le … », « Faits vérifiés le … ») ni de section `## Stories de l'epic` qui double Fait et À faire.
- Une story à écrire n'a pas de fichier, donc pas de lien : `<slug> — <but> — not-ready`. boss lit le slug en tête de ligne.
- Le statut de la ligne suit le `status` de la story, qui fait foi ; la date et le commit de livraison restent dans le frontmatter de la story (`statusDate`, `commit`), plus dans l'epic.
- Une story archivée dans `__done/` garde sa ligne, avec le lien `__done/<story>/…` ; une story dans `__future/` n'a aucune ligne.
- Les hand-offs, aujourd'hui dans les lignes À faire, vont dans la story concernée ; pour une story pas encore écrite, ils attendent là où elle sera écrite, nommés dans sa ligne.
- boss continue d'ajouter à `decisions-and-questions.md` : seule la lecture sort de la routine.

## Acceptance Criteria

- AC-LEANEPIC-1 : Given une epic, When epicman l'écrit ou la met à jour, Then Fait et À faire portent une ligne par story avec lien, 20 mots au plus et un statut parmi `not-ready`, `ready`, `brainstorm`, `design-file`, `submitted`, `done`, , la story à écrire s'écrit `<slug> — <but> — not-ready` sans lien, et la section `## Stories de l'epic` n'existe plus.
- AC-LEANEPIC-2 : Given `decisions-and-questions.md`, When boss tourne en routine, Then il ne le lit pas ; il ne le lit que pour une décision contestée, un arrêt ou un rejeu ; il y ajoute toujours ses décisions.
- AC-LEANEPIC-3 : Given les cas limites, When ils sont rejoués, Then un historique de livraison (« Faits établis le … » à trois faits) se retrouve dans les stories concernées et plus dans l'epic ; un hand-off d'une story sans fichier attend dans la ligne de cette story ; une story `submitted` reste dans Fait, puis passe à `done` sans que l'epic grossisse d'un historique ; une story archivée est liée dans `__done/`, une story en `__future/` n'a pas de ligne ; un statut de ligne qui diffère de la story est réécrit d'après la story ; une ligne de plus de 20 mots est coupée, le détail perdu reste dans la story ; aucun test n'est modifié et la suite reste verte.

## Boundaries

Aucune API touchée : des fichiers de prose du plugin (agents, gabarits) et le format du document d'epic.

## Documentation updates

- change le format de Fait et À faire, et supprime `## Stories de l'epic`, dans `agents/epicman.md` et `references/epicman/epic.template.md` — why: l'epic devient une ligne par story
- change `agents/epicman.md` modes 2 et 3 — why: la liste « Stories de l'epic » disparaît, l'historique va dans les stories
- change `agents/boss.md` — why: `decisions-and-questions.md` hors lecture courante ; les stories à écrire (ligne 136) suivent le nouveau format
- change `agents/storyman.md`, `agents/donebot.md` — why: ils citent l'ancien format de l'epic
- change `skills/compound-routine/SKILL.md` et `skills/compound-routine/references/headers.md` (`storiesOfEpic`) — why: la section `## Stories de l'epic` est supprimée
- change `README.md` — why: format de l'epic et statuts

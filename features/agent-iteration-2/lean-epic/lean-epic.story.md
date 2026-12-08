---
lastUpdate: '2026-12-08'
feature: lean-epic
infix: LEANEPIC
status: ACTIVE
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
- Les hand-offs, aujourd'hui dans les lignes À faire, vont dans la story concernée.

## Critères d'acceptation

- AC-LEANEPIC-1 : Given une epic, When epicman l'écrit ou la met à jour, Then Fait et À faire portent une ligne par story avec lien, 20 mots au plus et un statut parmi `not-ready`, `ready`, `brainstorm`, `design-file`, `submitted`, `done`, et la section `## Stories de l'epic` n'existe plus.
- AC-LEANEPIC-2 : Given `decisions-and-questions.md`, When boss tourne en routine, Then il ne le lit pas ; il ne le lit que pour une décision contestée, un arrêt ou un rejeu.
- AC-LEANEPIC-3 : Given les cas limites, When ils sont rejoués, Then un historique de livraison ou un hand-off trouvé dans une epic est déplacé dans sa story, jamais perdu ; une story `submitted` reste dans Fait ; aucun test n'est modifié et la suite reste verte.

## Boundaries

Aucune API touchée : des fichiers de prose du plugin (agents, gabarits) et le format du document d'epic.

## Documentation updates

- change le format de Fait et À faire, et supprime `## Stories de l'epic`, dans `agents/epicman.md` et `references/epicman/epic.template.md` — why: l'epic devient une ligne par story
- change `agents/boss.md` — why: `decisions-and-questions.md` hors lecture courante
- change `README.md` — why: format de l'epic et statuts

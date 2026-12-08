---
lastUpdate: '2026-12-08'
feature: lean-reading
infix: LEANREADING
status: ACTIVE
reintegration: '2026-12-08'
---
# Story : Lecture ciblée et Boss qui ne refait pas

## Story

En tant que Nicolas, je veux que les agents lisent par grep ou plage de lignes, chiffrent en ordres de grandeur et que boss ne revérifie pas, afin de réduire les tours et la taille du contexte.

## Contexte & objectif

Mesure sur une autre epic (`resolveur`, 274 transcriptions de sous-agents) : le contexte est rempli à 48 % par des `cat` et `sed` de fichiers entiers, à 32 % par des documents Compound relus (une doc de théorie 126 fois, le README 88). Le Boss pèse 1,4 milliard en 9 341 tours parce qu'il revérifie ce que checkbot et tddman ont déjà vérifié. La sortie des tests pèse 0,8 % : les tests restent tels quels.

Les règles sont de la prose dans les fichiers d'agents, sans hook ni garde-fou en code. La règle de lecture ne lie que tddman ; l'étendre à codebot, checkbot et reviewbot est une suite à décider après mesure des transcriptions.

Hors périmètre : les leviers propres à `resolveur` (le lancer en pmf, geler ses documents de théorie), qui relèvent de l'usage du projet.

## Acceptance Criteria

- AC-LEANREADING-1 : Given une story ou un brainstorm, When on cherche des chiffres, Then ce sont des ordres de grandeur (« une centaine de fichiers ») ; aucune sonde n'est lancée pour mesurer, et submit ne corrige aucun chiffre.
- AC-LEANREADING-2 : Given tddman, When il lit un fichier de code ou de document, Then il passe par grep ou par une plage de lignes ; un fichier de quelques lignes peut être lu en entier, un gros fichier jamais par `cat`.
- AC-LEANREADING-3 : Given un run où checkbot est vert et tddman a terminé, When boss reprend la main, Then il ne relance pas les tests, ne compare pas leurs sorties et ne relit pas les documents que ces agents ont déjà vérifiés ; la règle ne couvre que le cas vert, un checkbot rouge ou absent du rapport suit les règles de reprise et de BLOCKED existantes.
- AC-LEANREADING-4 : Given les cas limites, When ils sont rejoués, Then un chiffre précis déjà présent dans un document reste tel quel et est cité tel qu'écrit, sans remesure ; une vérification demandée explicitement par l'humain est faite ; un checkbot vert sans Review de tddman relance tddman (règle existante) et boss ne vérifie pas lui-même ; aucun test n'est modifié et la suite reste verte.

## Boundaries

Aucune API touchée : des fichiers de prose du plugin (agents).

## Documentation updates

- change `agents/boss.md` — why: pas de revérification de ce que checkbot et tddman ont vérifié ; une phrase, dans le §Contrat des sous-agents et à l'étape 5 de la story tddman
- change `agents/tddman.md`, `agents/storyman.md` et `agents/bsman.md` — why: lecture par grep ou plage de lignes ; ordres de grandeur, sans sonde

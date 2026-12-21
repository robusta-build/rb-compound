---
feature: reintegration-steps
infix: REINTEGRATION
status: DONE
statusDate: '2026-12-20'
commit: '4a82a01'
branch: 'epic/agent-iteration-4'
---
# Story : Réintégrer un brainstorm est une étape, pas une question


## Story

En tant que Nicolas, je veux qu'un brainstorm ne soit terminé que lorsque sa story a réintégré les réponses, et la story de même vers l'épique, afin que le Boss n'ait plus à demander s'il doit mettre à jour la story ou l'épique.

## Contexte & objectif

Batch B4 de l'épique `harness`, action 5 du plan. La réintégration est une étape obligatoire du Boss, marquée par la clé de frontmatter `reintegration` (sans nouvelle valeur de `status`). Réintégrer, c'est réécrire le raisonnement de la story avec les réponses en contexte, pas recopier le brainstorm. La clé est connue du schéma Go `go/internal/frontmatter` ; le contrôle `reintegration-check` (B7) n'ajoute que le contrôle.

## Livré

### Exigences

- R-REINTEGRATION-01 : Phase 4 step 3 runs `storyman update <story> with brainstorm` with no question to the human, in normal, rloq and ATW runs.
- R-REINTEGRATION-02 : storyman ends every update `with brainstorm` on an existing brainstorm by writing `reintegration: '<today>'`, pending entries or not, migrating a story with no frontmatter block first; never without a brainstorm.
- R-REINTEGRATION-03 : storyman rewrites the AC, context and Boundaries an answer touches, corrects an AC the answer contradicts, and deletes the folded entry from the brainstorm.
- R-REINTEGRATION-04 : storyman's final message carries `epicman update: none | <keys>`, listing the answers that change a story Boundaries block or contradict an epic structuring decision.
- R-REINTEGRATION-05 : the Boss runs `epicman update <epic> : reintegration <story>: <keys>` in the same step, before design, when that line names keys; never otherwise.
- R-REINTEGRATION-06 : epicman Mode 2 logs each key of a reintegration event as a dated structuring decision ending `Réf : <key>`, updates the sketch it draws, and does not refuse it as an unvalidated implementation.
- R-REINTEGRATION-07 : the gate is done without a brainstorm, or when `reintegration` is on or after the brainstorm's `lastUpdate`; a brainstorm with no readable date needs only the key's presence.
- R-REINTEGRATION-08 : the Boss reads the gate in Phase 2 routing and before every designman call; not done, it goes back to Phase 4 step 3; still not done after one more storyman call, the story is an agent BLOCKED.
- R-REINTEGRATION-09 : `atw.md` §Mandatory updates cites Phase 4 step 3 and the Phase 5 gate instead of this story.
- R-REINTEGRATION-21 : `reintegration` is the fifteenth known key, written after `branch`.
- R-REINTEGRATION-22 : optional on a `.story` at every status, unknown on every other kind.
- R-REINTEGRATION-23 : its value follows the `statusDate` grammar; another value is `bad-value`.
- R-REINTEGRATION-24 : `Stringify` always writes it between single quotes.

### Acceptance Criteria

- AC-REINTEGRATION-1 : Given un brainstorm contenant des réponses, When le Boss avance, Then la réintégration dans la story est une étape du pipeline, lancée sans question à Nicolas, en mode normal, rloq comme en ATW ; seul le design s'arrête sur une RLOQ en attente
- AC-REINTEGRATION-2 : Given une story réintégrée, When on la relit, Then ses critères d'acceptance, son contexte et ses boundaries sont cohérents avec les réponses, réécrits et non recopiés du brainstorm, et l'entrée intégrée a disparu du brainstorm
- AC-REINTEGRATION-3 : Given l'étape terminée, When on ouvre la story, Then la clé `reintegration` de son frontmatter porte la date de la réintégration ; l'étape est faite quand cette date est égale ou postérieure à celle du brainstorm
- AC-REINTEGRATION-4 : Given une réponse qui change un bloc `## Boundaries` de la story ou contredit une décision structurante de l'épique, When la story est réintégrée, Then storyman nomme cette réponse, le Boss lance epicman dans la même étape, avant le design, et la décision cite `Réf : <clé>` ; une autre réponse ne relance pas epicman
- AC-REINTEGRATION-5 : Given un brainstorm dont la réintégration n'est pas marquée faite, When le Boss atteint la phase design, Then il ne lance pas designman et revient à l'étape de réintégration
- AC-REINTEGRATION-6 : Given les cas limites, When ils sont rejoués, Then un brainstorm sans réponse laisse la story intacte et la clé marque l'étape faite ; une réponse contraire à un critère corrige ce critère ; une story SUBMITTED rouverte renvoie son design à DRAFT ; un nouveau brainstorm postérieur à la clé remet l'étape à faire ; une story sans brainstorm ne porte pas la clé et ne bloque pas designman ; une RLOQ vide reste en attente et ne bloque pas l'étape
- AC-REINTEGRATION-7 : Given une `.story` portant `reintegration: 'AAAA-MM-JJ'`, When le paquet Go `frontmatter` la lit, la vérifie ou la réécrit, Then la clé est connue, sans avertissement, et sa date reste entre guillemets simples

## Boundaries

Une seule forme lue par un programme : la clé de frontmatter `reintegration` (`reintegration: 'AAAA-MM-JJ'`), clé optionnelle d'une `.story`, écrite après `branch` dans l'ordre des clés, entre guillemets simples comme `statusDate`. Clé absente = réintégration non faite. Elle est portée par les `.story`, à côté de `status`.

Modifié : le schéma Go du paquet `go/internal/frontmatter` (bibliothèque lue par les outils du harnais), avec son test.

Client code : paquet Go `frontmatter`, `reintegration-check` (B7, `go run ./cmd/build check`), `boss-method` (phases 2, 4 et 5).

## Decisions

- 2026-11-28 — Pas de nouvelle valeur de `status` : la clé `reintegration` marque l'étape. Why: `status` garde ACTIVE, SUBMITTED, DONE.

## Documentation updates

- changed les phases 2, 4 et 5 du pipeline dans `skills/boss-method/SKILL.md` et `references/atw.md`
- changed le mode `update ... with brainstorm` dans `skills/storyman-method/SKILL.md`
- changed la mise à jour d'épique dans `skills/epicman-method/SKILL.md`
- changed le frontmatter dans `skills/storyman-method/assets/story.template.md`
- changed les clés d'une `.story` dans `skills/compound-routine/references/frontmatter.md`

## Dependencies

- Dep 1 : `atw-instructions` (B3), lifted
- Dep 2 : `rloq-atw` (B4, même lot), lifted ; les deux stories ne touchent pas les mêmes sections
- Dep 3 : `reintegration-check` (B7) lit la clé définie ici ; B7 n'ajoute que le contrôle

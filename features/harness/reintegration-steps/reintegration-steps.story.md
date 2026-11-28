# Story : Réintégrer un brainstorm est une étape, pas une question

**Dernière mise à jour :** 2026-11-28
**Feature :** reintegration-steps
**Infix :** REINTEGRATION
**Status :** ACTIVE

## Story

En tant que Nicolas, je veux qu'un brainstorm ne soit terminé que lorsque sa story a réintégré les réponses, et la story de même vers l'épique, afin que le Boss n'ait plus à demander s'il doit mettre à jour la story ou l'épique.

## Contexte & objectif

Batch B4 de l'épique `harness`, action 5 du plan, partie texte. Aujourd'hui le Boss demande la permission de réécrire un document validé : c'est un réflexe du modèle, pas un arrêt de la liste de sept motifs.

Cette story rend la réintégration obligatoire et la marque d'un statut. Réintégrer, c'est réécrire le raisonnement de la story avec les réponses en contexte, pas recopier le brainstorm. Le contrôle mécanique du statut est `reintegration-check` (B7) : cette story n'écrit aucun code.

## Agents et harnais

- Agents (prompt) : le Boss enchaîne storyman puis, si besoin, epicman sans poser de question ; storyman réécrit le raisonnement ; epicman répercute ce qui touche l'épique.
- Harnais (code) : le statut est écrit dans un format exact, lisible par `node harness/check.mjs reintegration` (B7). Seule la forme du statut est fixée ici.
- Hors de cette story : les sections de `skills/boss-method/SKILL.md` que `rloq-atw` réécrit (réponses aux RLOQ), la liste des questions interdites (`atw-instructions`).

## Acceptance Criteria

- AC-REINTEGRATION-1 : Given un brainstorm contenant des réponses, When le Boss avance, Then la réintégration dans la story est une étape du pipeline, lancée sans question à Nicolas, en mode normal comme en ATW
- AC-REINTEGRATION-2 : Given une story réintégrée, When on la relit, Then ses critères d'acceptance, son contexte et ses boundaries sont cohérents avec les réponses, réécrits et non recopiés du brainstorm, et l'entrée intégrée a disparu du brainstorm
- AC-REINTEGRATION-3 : Given l'étape terminée, When on ouvre la story, Then un statut dit que la réintégration est faite, avec sa date
- AC-REINTEGRATION-4 : Given une réponse de story qui change une boundary ou une décision structurante de l'épique, When la story est réintégrée, Then l'épique est mise à jour à son tour, et la décision cite sa clé
- AC-REINTEGRATION-5 : Given un brainstorm dont la réintégration n'est pas marquée faite, When le Boss atteint la phase design, Then il ne lance pas designman et revient à l'étape de réintégration
- AC-REINTEGRATION-6 : Given les cas limites, When ils sont rejoués, Then un brainstorm sans réponse laisse la story intacte et le statut marque l'étape faite ; une réponse contraire à un critère corrige ce critère ; une story déjà SUBMITTED rouverte renvoie son design à DRAFT ; une RLOQ encore vide reste en attente et ne bloque pas l'étape

## Boundaries

Aucune API de code touchée. Une seule forme lue par un programme : le statut de réintégration, dont `reintegration-check` (B7) est le client. Son emplacement et son format sont fixés par OQ-REINTEGRATION-1.

Client code : `harness/check.mjs reintegration` (B7), `boss-method` (phases 4 et 5).

## Open Questions & Gaps

- OQ-REINTEGRATION-1 : Où et sous quelle forme s'écrit le statut de réintégration, un format que le contrôle de B7 lit ?
- Proposition : une ligne d'en-tête de la story, `**Réintégration :** faite (AAAA-MM-JJ)`, à côté de `**Status :**`, sans nouvelle valeur de Status.
- Rationale : `**Status :**` est l'interrupteur du cycle de vie ACTIVE, SUBMITTED, DONE et reste tel quel ; une ligne distincte se lit par regex et prend sa paire dans `headers.md`.
- Rloq : true
- Resolution: lgtm

- OQ-REINTEGRATION-2 : Quand le Boss relance-t-il l'épique après la réintégration d'une story ?
- Proposition : seulement quand une réponse change une boundary de l'épique ou une décision structurante, signalée par une clé `Réf : <clé>` dans la story.
- Rationale : les autres réponses restent dans la story ; relancer epicman à chaque brainstorm ajouterait des mises à jour sans effet.
- Rloq : false
- Resolution: lgtm (storyman)

## Documentation updates

- change les phases 4 et 5 du pipeline dans `skills/boss-method/SKILL.md` — why : la réintégration devient une étape marquée, sans question
- change le mode `update ... with brainstorm` dans `skills/storyman-method/SKILL.md` — why : écrire le statut et réécrire le raisonnement
- change la mise à jour d'épique dans `skills/epicman-method/SKILL.md` — why : répercuter les réponses de story qui touchent l'épique
- change l'en-tête dans `skills/storyman-method/assets/story.template.md` — why : porter la ligne de statut
- create la paire du statut dans `skills/compound-routine/references/headers.md` — why : séries française et anglaise

## Dependencies

- Dep 1 : `atw-instructions` (B3) pose la consigne ATW où cette étape s'inscrit, et la liste des questions interdites qui nomme « est-ce que je mets à jour la story ? »
- Dep 2 : `rloq-atw` (B4, même lot) réécrit d'autres sections de `skills/boss-method/SKILL.md` ; les deux stories ne touchent pas les mêmes sections.
- Dep 3 : `reintegration-check` (B7) lit le statut défini ici ; elle attend la résolution de OQ-REINTEGRATION-1.

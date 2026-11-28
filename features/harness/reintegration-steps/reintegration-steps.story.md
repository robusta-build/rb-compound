---
lastUpdate: '2026-11-28'
feature: reintegration-steps
infix: REINTEGRATION
status: ACTIVE
---
# Story : Réintégrer un brainstorm est une étape, pas une question


## Story

En tant que Nicolas, je veux qu'un brainstorm ne soit terminé que lorsque sa story a réintégré les réponses, et la story de même vers l'épique, afin que le Boss n'ait plus à demander s'il doit mettre à jour la story ou l'épique.

## Contexte & objectif

Batch B4 de l'épique `harness`, action 5 du plan, partie texte. Aujourd'hui le Boss demande la permission de réécrire un document validé : c'est un réflexe du modèle, pas un arrêt de la liste de sept motifs.

Cette story rend la réintégration obligatoire et la marque d'une clé du frontmatter, `reintegration`, sans nouvelle valeur de `status`. Réintégrer, c'est réécrire le raisonnement de la story avec les réponses en contexte, pas recopier le brainstorm. Le contrôle mécanique du statut est `reintegration-check` (B7) : cette story n'écrit aucun code.

## Agents et harnais

- Agents (prompt) : le Boss enchaîne storyman puis, si besoin, epicman sans poser de question ; storyman réécrit le raisonnement ; epicman répercute ce qui touche l'épique.
- Harnais (code) : la clé `reintegration` du frontmatter, valeur `'AAAA-MM-JJ'`, lisible par `node harness/check.mjs reintegration` (B7). Seule la forme de la clé est fixée ici.
- Hors de cette story : les sections de `skills/boss-method/SKILL.md` que `rloq-atw` réécrit (réponses aux RLOQ), la liste des questions interdites (`atw-instructions`).

## Acceptance Criteria

- AC-REINTEGRATION-1 : Given un brainstorm contenant des réponses, When le Boss avance, Then la réintégration dans la story est une étape du pipeline, lancée sans question à Nicolas, en mode normal comme en ATW
- AC-REINTEGRATION-2 : Given une story réintégrée, When on la relit, Then ses critères d'acceptance, son contexte et ses boundaries sont cohérents avec les réponses, réécrits et non recopiés du brainstorm, et l'entrée intégrée a disparu du brainstorm
- AC-REINTEGRATION-3 : Given l'étape terminée, When on ouvre la story, Then la clé `reintegration` de son frontmatter porte la date de la réintégration
- AC-REINTEGRATION-4 : Given une réponse de story qui change une boundary ou une décision structurante de l'épique, When la story est réintégrée, Then l'épique est mise à jour à son tour, et la décision cite sa clé `Réf : <clé>` ; une réponse qui ne change ni boundary ni décision structurante ne relance pas epicman
- AC-REINTEGRATION-5 : Given un brainstorm dont la réintégration n'est pas marquée faite, When le Boss atteint la phase design, Then il ne lance pas designman et revient à l'étape de réintégration
- AC-REINTEGRATION-6 : Given les cas limites, When ils sont rejoués, Then un brainstorm sans réponse laisse la story intacte et la clé `reintegration` marque l'étape faite ; une réponse contraire à un critère corrige ce critère ; une story déjà SUBMITTED rouverte renvoie son design à DRAFT ; une RLOQ encore vide reste en attente et ne bloque pas l'étape

## Boundaries

Aucune API de code touchée. Une seule forme lue par un programme : la clé de frontmatter `reintegration` (`reintegration: 'AAAA-MM-JJ'`, clé absente = réintégration non faite), dont `reintegration-check` (B7) est le client. Elle est portée par les `.story`, à côté de `status`, qui garde ACTIVE, SUBMITTED, DONE.

Client code : `harness/check.mjs reintegration` (B7), `boss-method` (phases 4 et 5).

## Open Questions & Gaps

- OQ-REINTEGRATION-3 : La clé s'appelle-t-elle `reintegration`, ajoutée aux clés d'une `.story` dans `frontmatter.md` ?
- Proposition : oui, clé optionnelle d'une `.story`, ordre d'écriture après `commit`, valeur `AAAA-MM-JJ` entre quotes simples, comme `statusDate`.
- Rationale : le frontmatter remplace les lignes d'en-tête en gras ; une clé distincte garde `status` intact et se lit sans regex de corps.
- Rloq : false
- Resolution: lgtm (storyman)

## Documentation updates

- change les phases 4 et 5 du pipeline dans `skills/boss-method/SKILL.md` — why : la réintégration devient une étape marquée, sans question
- change le mode `update ... with brainstorm` dans `skills/storyman-method/SKILL.md` — why : écrire le statut et réécrire le raisonnement
- change la mise à jour d'épique dans `skills/epicman-method/SKILL.md` — why : répercuter les réponses de story qui touchent l'épique
- change le frontmatter dans `skills/storyman-method/assets/story.template.md` — why : porter la clé `reintegration`
- change les clés d'une `.story` (présence, ordre d'écriture, grammaire) dans `skills/compound-routine/references/frontmatter.md` — why : ajouter `reintegration`

## Dependencies

- Dep 1 : `atw-instructions` (B3) pose la consigne ATW où cette étape s'inscrit, et la liste des questions interdites qui nomme « est-ce que je mets à jour la story ? »
- Dep 2 : `rloq-atw` (B4, même lot) réécrit d'autres sections de `skills/boss-method/SKILL.md` ; les deux stories ne touchent pas les mêmes sections.
- Dep 3 : `reintegration-check` (B7) lit la clé `reintegration` définie ici.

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

Batch B4 de l'épique `harness`, action 5 du plan. Aujourd'hui le Boss demande la permission de réécrire un document validé : c'est un réflexe du modèle, pas un arrêt de la liste de sept motifs.

Cette story rend la réintégration obligatoire et la marque d'une clé du frontmatter, `reintegration`, sans nouvelle valeur de `status`. Réintégrer, c'est réécrire le raisonnement de la story avec les réponses en contexte, pas recopier le brainstorm. Elle porte une petite partie code : la clé entre dans le schéma Go de `go/internal/frontmatter`, avec son test. Le contrôle du statut est `reintegration-check` (B7), qui n'ajoute que le contrôle.

## Agents et harnais

- Agents (prompt) : le Boss enchaîne storyman puis, si besoin, epicman sans poser de question, en mode normal, rloq et ATW ; storyman réécrit le raisonnement et nomme dans son rapport les réponses structurantes ; epicman répercute ce qui touche l'épique.
- Harnais (code) : la clé `reintegration` du frontmatter, valeur `'AAAA-MM-JJ'`, déclarée dans le schéma Go du paquet `frontmatter` (clé optionnelle d'une `.story`, date citée), avec son test. Elle est lue ensuite par `node harness/check.mjs reintegration` (B7).
- Hors de cette story : le contrôle `reintegration-check` (B7), les sections de `skills/boss-method/SKILL.md` que `rloq-atw` réécrit (réponses aux RLOQ), la liste des questions interdites (`atw-instructions`), la réintégration d'un brainstorm d'épique.

## Acceptance Criteria

- AC-REINTEGRATION-1 : Given un brainstorm contenant des réponses, When le Boss avance, Then la réintégration dans la story est une étape du pipeline, lancée sans question à Nicolas, en mode normal, rloq comme en ATW ; seul le design s'arrête sur une RLOQ en attente
- AC-REINTEGRATION-2 : Given une story réintégrée, When on la relit, Then ses critères d'acceptance, son contexte et ses boundaries sont cohérents avec les réponses, réécrits et non recopiés du brainstorm, et l'entrée intégrée a disparu du brainstorm
- AC-REINTEGRATION-3 : Given l'étape terminée, When on ouvre la story, Then la clé `reintegration` de son frontmatter porte la date de la réintégration ; l'étape est faite quand cette date est égale ou postérieure à celle du brainstorm, un brainstorm du même jour que la clé comptant comme réintégré
- AC-REINTEGRATION-4 : Given une réponse de story qui change un bloc `## Boundaries` de la story ou contredit une ligne de `## Décisions structurantes` de l'épique, When la story est réintégrée, Then storyman nomme cette réponse dans son rapport, le Boss lance epicman dans la même étape, avant le design, et la décision cite sa clé `Réf : <clé>` ; une autre réponse ne relance pas epicman
- AC-REINTEGRATION-5 : Given un brainstorm dont la réintégration n'est pas marquée faite (clé absente ou antérieure au brainstorm), When le Boss atteint la phase design, Then il ne lance pas designman et revient à l'étape de réintégration
- AC-REINTEGRATION-6 : Given les cas limites, When ils sont rejoués, Then un brainstorm sans réponse, ou dont toutes les entrées sont en attente, laisse la story intacte, les entrées restent dans le brainstorm et la clé marque l'étape faite ; une réponse contraire à un critère corrige ce critère ; une story déjà SUBMITTED rouverte renvoie son design à DRAFT ; un nouveau brainstorm écrit après la date de la clé remet l'étape à faire ; une story sans brainstorm, avec des réponses dans ses propres questions, ne porte pas la clé et ne bloque pas designman ; une RLOQ encore vide reste en attente et ne bloque pas l'étape
- AC-REINTEGRATION-7 : Given une `.story` dont le frontmatter porte `reintegration: 'AAAA-MM-JJ'`, When le paquet Go `frontmatter` la lit, la vérifie ou la réécrit, Then la clé est connue, sans avertissement de clé inconnue, et sa date est conservée entre guillemets simples

## Boundaries

Une seule forme lue par un programme : la clé de frontmatter `reintegration` (`reintegration: 'AAAA-MM-JJ'`), clé optionnelle d'une `.story`, écrite après `commit` dans l'ordre des clés, entre guillemets simples comme `statusDate`. Clé absente = réintégration non faite. Elle est portée par les `.story`, à côté de `status`, qui garde ACTIVE, SUBMITTED, DONE.

Modifié : le schéma Go du paquet `go/internal/frontmatter`, qui apprend la clé (et son test). Le paquet est une bibliothèque lue par les outils du harnais.

Client code : paquet Go `frontmatter`, `harness/check.mjs reintegration` (B7), `boss-method` (phases 4 et 5).

## Documentation updates

- change les phases 4 et 5 du pipeline dans `skills/boss-method/SKILL.md` — why : la réintégration devient une étape marquée, sans question
- change le mode `update ... with brainstorm` dans `skills/storyman-method/SKILL.md` — why : écrire le statut et réécrire le raisonnement
- change la mise à jour d'épique dans `skills/epicman-method/SKILL.md` — why : répercuter les réponses de story qui touchent l'épique
- change le frontmatter dans `skills/storyman-method/assets/story.template.md` — why : porter la clé `reintegration`
- change les clés d'une `.story` (présence, ordre d'écriture, grammaire) dans `skills/compound-routine/references/frontmatter.md` — why : ajouter `reintegration`, aligné sur le schéma Go
- change la règle de réintégration (date de la clé égale ou postérieure à celle du brainstorm ; pas de clé sans brainstorm ; réponse structurante) dans `skills/boss-method/SKILL.md` et `skills/storyman-method/SKILL.md` — why : rendre l'étape décidable sans question

## Dependencies

- Dep 1 : `atw-instructions` (B3) pose la consigne ATW où cette étape s'inscrit, et la liste des questions interdites qui nomme « est-ce que je mets à jour la story ? »
- Dep 2 : `rloq-atw` (B4, même lot) réécrit d'autres sections de `skills/boss-method/SKILL.md` ; les deux stories ne touchent pas les mêmes sections.
- Dep 3 : `reintegration-check` (B7) lit la clé `reintegration` définie ici et déjà connue du schéma Go ; B7 n'ajoute que le contrôle.

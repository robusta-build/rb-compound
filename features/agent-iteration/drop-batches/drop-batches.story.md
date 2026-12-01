---
lastUpdate: '2026-12-01'
feature: drop-batches
infix: DROPBATCHES
status: ACTIVE
reintegration: '2026-12-01'
---
# Story : Supprimer la notion de batch d'epic, les stories partent sur leurs dépendances

## Story

En tant que Nicolas, je veux que la notion de batch disparaisse de Compound, et que les stories d'une epic partent dès que les stories dont elles dépendent sont SUBMITTED, afin qu'une story bloquée en atw n'arrête que les stories qui en dépendent et que les autres soient livrées.

## Contexte & objectif

Les batchs `Batch Bn` sont trop compliqués : un verrou entre batchs, un batch courant, des commandes et un fichier d'état qui en dépendent. En atw, un motif d'arrêt qui touche une seule story arrête tout le run (`agents/boss.md` §Stop list) : si la story 1 bute, les stories 2 et 3, indépendantes, ne sont pas faites.

Décidé avec Nicolas : la feature est supprimée. Le mot sort du langage ubiquitaire, des skills, des agents, des références, du README et du Go. Pas d'alias, pas de lecture de compatibilité : aucun agent ne reconnaît plus une ligne `Batch Bn`. Les epics vivantes qui en portent (`frontmatter`, `harness-delivery`, `harness-mechanics`, `agent-iteration`) sont migrées par epicman : lignes de batch retirées, ordre des stories gardé, chaque « bloqué par » devient un `dependsOn` de la story ; l'ordre seul ne crée aucune dépendance. `__done/` et `__future/` restent intacts.

Ce qui remplace le verrou : les dépendances entre stories. La clé `dependsOn`, réservée aux epics aujourd'hui, s'ajoute au frontmatter des stories : des slugs de features joints par `, `. La section `## Dependencies

- Dep 1 : tdd-review-loop porte la même règle en OQ-TDDREVIEW-5 ; cette story la livre dans le Boss et le harness, tdd-review-loop s'y appuie.

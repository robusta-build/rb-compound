---
lastUpdate: '2026-11-28'
feature: atw-instructions
infix: ATWINSTRUCTIONS
status: SUBMITTED
statusDate: '2026-11-28'
commit: '1111c42'
---
# Story : Consigne ATW séparée et transmission du mode aux sous-agents

## Story

En tant que Nicolas, je veux qu'en ATW le Boss travaille depuis une consigne qui lui est propre et que chaque sous-agent sache qu'il est en ATW, afin que ni le Boss ni un sous-agent ne me renvoie une question hors de la liste d'arrêts.

## Contexte & objectif

Batch B3 de l'épique `harness`, action 3 pièces 2 et 3. En ATW, le Boss lit `skills/boss-method/references/atw.md` et chaque lancement de storyman, bsman, designman, tddman porte `Mode: atw` en ligne 1 ; ces quatre rendent `Status: <statut>` en ligne 1 du message final, jamais une question. Texte seulement, aucun hook.

## Livré

### Requirements

- R-ATWINSTRUCTIONS-01 : `skills/boss-method/references/atw.md` exists with the seven `##` sections of §Boundaries, in that order.
- R-ATWINSTRUCTIONS-02 : §Stop list cites `references/stop-list.md` by path, copies none of the seven labels, and states that a stop outside 1 to 7 is not a stop.
- R-ATWINSTRUCTIONS-03 : §Decision protocol applies `references/decision-register.md` and `SKILL.md` §Sorting Open Questions by citation, without restating the line format.
- R-ATWINSTRUCTIONS-04 : §Mandatory updates names the owner updates the Boss runs without asking, and names the reintegration step without defining it.
- R-ATWINSTRUCTIONS-05 : §Forbidden questions names the three questions of AC-ATWINSTRUCTIONS-7, each with its replacing action, and the general rule.
- R-ATWINSTRUCTIONS-21 : the `atw` bullet of the mode list sends to `references/atw.md` and declares it wins.
- R-ATWINSTRUCTIONS-22 : §References reads `atw.md` in an ATW run before Phase 1; the stop-list sentence stays.
- R-ATWINSTRUCTIONS-23 : §pmf step 3 puts `Mode: atw` on line 1 of the tddman launch and reads its result per `atw.md` §Sub-agent contract.
- R-ATWINSTRUCTIONS-24 : no other line of `SKILL.md` changes.
- R-ATWINSTRUCTIONS-41 : in ATW, every launch and relaunch of storyman, bsman, designman, tddman carries `Mode: atw` on line 1; in pmf, every launch of tddman; never another agent, never an rloq run.
- R-ATWINSTRUCTIONS-61 : each of the four methods carries `## ATW mode` before its first `##` section, with the core text and its own line of §Boundaries.
- R-ATWINSTRUCTIONS-62 : under `Mode: atw`, the final message has line 1 `Status: <status>` and, in DONE_WITH_CONCERNS with keys, line 2 `Concerns: <keys>`.
- R-ATWINSTRUCTIONS-63 : without `Mode: atw` on line 1, the section does not apply.
- R-ATWINSTRUCTIONS-81 : §Sub-agent contract holds the reading per status, the keyless reservation, the launch defect and the codeman, epicman, docman case as §Boundaries lists them.
- R-ATWINSTRUCTIONS-82 : §Sub-agent contract holds the bound of two relaunches per agent, Phase and story, then motive 7, in pmf the `wip` stop.

### Acceptance Criteria

- AC-ATWINSTRUCTIONS-1 : Given `boss atw <cible>` est lancé, When le Boss démarre, Then il lit `atw.md` et la suit, et celle-ci contient la liste d'arrêts (citée par son chemin, sans la recopier), le protocole de décision, les mises à jour obligatoires et les questions interdites nommées.
- AC-ATWINSTRUCTIONS-2 : Given une run ATW, When le Boss lance storyman, bsman, designman ou tddman, Then le prompt porte le mode ATW, à chaque lancement et à chaque relance, par une ligne `Mode: atw` en tête du prompt (B6 la remplacera par la lecture du fichier d'état). `boss pmf` implique ATW : même ligne.
- AC-ATWINSTRUCTIONS-3 : Given un sous-agent lancé en ATW, When il termine, Then il rend exactement un des quatre statuts DONE, DONE_WITH_CONCERNS, NEEDS_CONTEXT, BLOCKED, écrit en première ligne du message final (`Status: <statut>`), jamais une question en attente d'un humain.
- AC-ATWINSTRUCTIONS-4 : Given un sous-agent ATW qui trouve un doute RLOQ, When il termine, Then l'entrée est écrite comme d'habitude avec sa Proposition, le statut est DONE_WITH_CONCERNS, et la ligne `Status:` est suivie d'une ligne `Concerns: <clé>, <clé>` que seul le Boss lit (le hook ne lit que la première ligne) ; le Boss décide. Un sous-agent qui n'a écrit que des entrées `decide` (`Rloq: false`, signées par lui) rend DONE.
- AC-ATWINSTRUCTIONS-5 : Given un sous-agent ATW sans le contexte ou sans la possibilité d'avancer, When il termine, Then NEEDS_CONTEXT dit ce qui manque, BLOCKED dit la cause, et le Boss répond ou la rattache à un motif de la liste. Le Boss relance au plus deux fois par agent et par étape, puis le run s'arrête sur le motif 7 ; cette borne est écrite dans `atw.md`, la liste d'arrêts reste inchangée.
- AC-ATWINSTRUCTIONS-6 : Given une run sans ATW, When le Boss et les sous-agents travaillent, Then rien ne change : pas de ligne de mode, pas de statut imposé, RLOQ pour l'humain.
- AC-ATWINSTRUCTIONS-7 : Given les cas limites, When ils sont rejoués, Then le Boss ne pose aucune des questions interdites (« est-ce que je continue ? », résumé d'avancement, « est-ce que je mets à jour la story ? ») ; un statut hors des quatre vaut BLOCKED ; un sous-agent lancé sans ligne de mode se comporte comme en mode normal, et le Boss y lit un défaut du lancement, pas un arrêt ; un motif d'arrêt hors des numéros 1 à 7 n'arrête pas le Boss ; la cible `all-the-way` reste une cible ; un DONE dont le document garde une entrée `Rloq: true` sans Resolution est quand même décidé par le Boss, qui ne se fie pas au statut seul ; un DONE_WITH_CONCERNS sans clé (une réserve qui n'est pas une entrée) est consigné comme décision de la run, sans arrêt ; une question rendue par codeman, epicman ou docman est traitée comme un NEEDS_CONTEXT, sans relais à l'humain ; tddman devant une signature intenable rend BLOCKED avec la cause, pas une question.

## Boundaries

Package `boss-method` modifié, lu par le Boss et, plus tard, par `SubagentStop`. Les types sont ceux de l'épique, repris sans changement.

### library API of skill `boss-method` — modified

```ts
type Status = "DONE" | "DONE_WITH_CONCERNS" | "NEEDS_CONTEXT" | "BLOCKED"
```

Une ligne `Concerns: <clé>, <clé>` suit `Status:` en DONE_WITH_CONCERNS ; format interne lu par le Boss seul. Les constantes Go des statuts et leur test de dérive viennent avec atw-stop-hook (B7), son premier lecteur.

Les `skills/*-method/` des quatre sous-agents sont du texte : ils citent ce contrat, ne le redéfinissent pas. Escalade, relances et budgets restent à fixman-budgets.

Statuts et ligne de mode valent pour ces quatre agents seulement ; codeman, epicman, docman les suivront avec run-report. Archiman disparaît : ses boundaries seront traitées plus tard, hors de cette story.

## Décisions

- 2026-11-28 — Les termes `DONE`, `NEEDS_CONTEXT`, `BLOCKED` ne sont pas entrés dans le glossaire à la livraison : la limite de trois nouveaux termes par feature a été atteinte (`Mode: atw`, `Concerns:`, `DONE_WITH_CONCERNS` écrits). Pourquoi : règle de docman ; le sens de chaque statut reste dans `atw.md` §Sub-agent contract.

## Documentation updates

- changed `README.md` (puce `boss`, mode atw) : renvoie à `atw.md` et aux quatre statuts
- created les entrées `Mode: atw`, `Concerns:` et `DONE_WITH_CONCERNS` dans `skills/compound-routine/references/ubiquitous-language.md`, section « Doubt and arbitration »
- add les entrées `DONE`, `NEEDS_CONTEXT`, `BLOCKED` dans le même fichier — why: mots exacts lus par le Boss et les hooks (reste dû, limite de trois termes)
- changed `rb-compound.archi.md` (références de `boss-method`, section `## ATW mode` des quatre méthodes)

## Dependencies

- Dep 1 : stop-list (B2), livrée, levée
- Dep 2 : decision-register (B2), livrée, levée
- Dep 3 : rloq-atw et reintegration-steps (B4) réécrivent d'autres sections de `SKILL.md` ; `atw.md` les nomme sans les définir

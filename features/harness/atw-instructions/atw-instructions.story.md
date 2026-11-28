---
lastUpdate: '2026-11-28'
feature: atw-instructions
infix: ATWINSTRUCTIONS
status: ACTIVE
---
# Story : Consigne ATW séparée et transmission du mode aux sous-agents


## Story

En tant que Nicolas, je veux qu'en ATW le Boss travaille depuis une consigne qui lui est propre et que chaque sous-agent sache qu'il est en ATW, afin que ni le Boss ni un sous-agent ne me renvoie une question hors de la liste d'arrêts.

## Contexte & objectif

Batch B3 de l'épique `harness`, action 3 pièces 2 et 3. Aujourd'hui ATW tient en quelques phrases de `skills/boss-method/SKILL.md`, face à la règle générale « demande à l'humain ». Les sous-agents ne reçoivent pas le mode : storyman rend une question en attente, le Boss la relaie.

La story livre du texte, pas de code. Ce qui demande du jugement (trancher, consigner, répondre à un sous-agent) est écrit dans les prompts. Ce qui doit être exact (les quatre statuts, les numéros 1 à 7) est écrit pour être lu plus tard par les hooks de B7 et B8, sans qu'aucun hook n'existe ici.

## Répartition prompt et harnais

- Prompt, livré ici : `skills/boss-method/references/atw.md` (nouveau), la ligne de mode des lancements, les statuts, les `skills/*-method/` de storyman, bsman, designman, tddman. `SKILL.md` renvoie à `atw.md` dès `boss atw` et déclare qu'elle l'emporte ; le nettoyage des phrases du mode normal est rloq-atw (B4).
- Inchangé : `agents/boss.md` (sa description du mode reste exacte ; l'épique est alignée au prochain `epicman update`), `stop-list.md` (son motif 7 couvre déjà un agent BLOCKED).
- Harnais, hors story : hooks `Stop` et `SubagentStop` (atw-stop-hook), fichier d'état (atw-state-file), rapport (run-report). Cette story fixe seulement les mots exacts qu'ils liront.

## Acceptance Criteria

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

## Documentation updates

- change la description du mode atw dans README.md si elle en existe une — why: renvoyer à `atw.md` et aux quatre statuts
- ajoute dans `skills/compound-routine/references/ubiquitous-language.md`, section « Doubt and arbitration », une entrée par statut (DONE, DONE_WITH_CONCERNS, NEEDS_CONTEXT, BLOCKED) — why: mots exacts lus par le Boss et, plus tard, par les hooks ; sens du statut et cas des entrées `Rloq: true` sans Resolution
- ajoute dans le même fichier l'entrée `Mode: atw` (ligne de mode en tête du prompt d'un sous-agent) et l'entrée `Concerns:` (ligne qui suit `Status:` en DONE_WITH_CONCERNS) — why: ce sont des termes du contrat, lus par les sous-agents et par le Boss

## Dependencies

- Dep 1: stop-list (B2) : `atw.md` cite `skills/boss-method/references/stop-list.md` par son chemin.
- Dep 2: decision-register (B2) : le protocole de décision de `atw.md` applique son format de ruling et ses trois coûts.
- Dep 3: rloq-atw et reintegration-steps (B4) réécrivent d'autres sections de `SKILL.md` ; `atw.md` les nomme sans les définir.

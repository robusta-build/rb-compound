# Story : Consigne ATW séparée et transmission du mode aux sous-agents

**Dernière mise à jour :** 2026-11-28
**Feature :** atw-instructions
**Infix :** ATWINSTRUCTIONS
**Status :** ACTIVE

## Story

En tant que Nicolas, je veux qu'en ATW le Boss travaille depuis une consigne qui lui est propre et que chaque sous-agent sache qu'il est en ATW, afin que ni le Boss ni un sous-agent ne me renvoie une question hors de la liste d'arrêts.

## Contexte & objectif

Batch B3 de l'épique `harness`, action 3 pièces 2 et 3. Aujourd'hui ATW tient en quelques phrases de `skills/boss-method/SKILL.md`, face à la règle générale « demande à l'humain ». Les sous-agents ne reçoivent pas le mode : storyman rend une question en attente, le Boss la relaie.

La story livre du texte, pas de code. Ce qui demande du jugement (trancher, consigner, répondre à un sous-agent) est écrit dans les prompts. Ce qui doit être exact (les quatre statuts, les numéros 1 à 7) est écrit pour être lu plus tard par les hooks de B7 et B8, sans qu'aucun hook n'existe ici.

## Répartition prompt et harnais

- Prompt, livré ici : `skills/boss-method/references/atw.md` (nouveau), la ligne de mode des lancements, les statuts, les `skills/*-method/` de storyman, bsman, designman, tddman.
- Harnais, hors story : hooks `Stop` et `SubagentStop` (atw-stop-hook), fichier d'état (atw-state-file), rapport (run-report). Cette story fixe seulement les mots exacts qu'ils liront.

## Acceptance Criteria

- AC-ATWINSTRUCTIONS-1 : Given `boss atw <cible>` est lancé, When le Boss démarre, Then il lit `atw.md` et la suit, et celle-ci contient la liste d'arrêts (citée par son chemin, sans la recopier), le protocole de décision, les mises à jour obligatoires et les questions interdites nommées.
- AC-ATWINSTRUCTIONS-2 : Given une run ATW, When le Boss lance storyman, bsman, designman ou tddman, Then le prompt porte le mode ATW, à chaque lancement et à chaque relance.
- AC-ATWINSTRUCTIONS-3 : Given un sous-agent lancé en ATW, When il termine, Then il rend exactement un des quatre statuts DONE, DONE_WITH_CONCERNS, NEEDS_CONTEXT, BLOCKED, jamais une question en attente d'un humain.
- AC-ATWINSTRUCTIONS-4 : Given un sous-agent ATW qui trouve un doute RLOQ, When il termine, Then l'entrée est écrite comme d'habitude avec sa Proposition, le statut est DONE_WITH_CONCERNS et nomme les clés, et le Boss décide.
- AC-ATWINSTRUCTIONS-5 : Given un sous-agent ATW sans le contexte ou sans la possibilité d'avancer, When il termine, Then NEEDS_CONTEXT dit ce qui manque, BLOCKED dit la cause, et le Boss répond ou la rattache à un motif de la liste.
- AC-ATWINSTRUCTIONS-6 : Given une run sans ATW, When le Boss et les sous-agents travaillent, Then rien ne change : pas de ligne de mode, pas de statut imposé, RLOQ pour l'humain.
- AC-ATWINSTRUCTIONS-7 : Given les cas limites, When ils sont rejoués, Then le Boss ne pose aucune des questions interdites (« est-ce que je continue ? », résumé d'avancement, « est-ce que je mets à jour la story ? ») ; un statut hors des quatre vaut BLOCKED ; un sous-agent lancé sans ligne de mode se comporte comme en mode normal ; un motif d'arrêt hors des numéros 1 à 7 n'arrête pas le Boss ; la cible `all-the-way` reste une cible.

## Boundaries

Package `boss-method` modifié, lu par le Boss et, plus tard, par `SubagentStop`. Les types sont ceux de l'épique, repris sans changement.

### library API of skill `boss-method` — modified

```ts
type Status = "DONE" | "DONE_WITH_CONCERNS" | "NEEDS_CONTEXT" | "BLOCKED"
```

Les `skills/*-method/` des quatre sous-agents sont du texte : ils citent ce contrat, ne le redéfinissent pas. Escalade, relances et budgets restent à fixman-budgets.

## Open Questions & Gaps

- OQ-ATWINSTRUCTIONS-1: Où le sous-agent écrit-il son statut : première ligne du message final (`Status: DONE`), ou dernière ?
- Proposition: première ligne du message final, `Status: <un des quatre>`.
- Rationale: un hook et le Boss le lisent sans parser le message ; format lu plus tard par `SubagentStop`.
- Rloq: true
- Resolution: lgtm

- OQ-ATWINSTRUCTIONS-2: Les statuts et la ligne de mode valent-ils aussi pour codeman, epicman, docman et archiman, que le Boss lance aussi ?
- Proposition: non, quatre agents seulement, comme l'épique ; les autres suivent avec run-report.
- Rationale: l'ajout touche quatre méthodes de plus ; l'étendre élargit le périmètre du lot.
- Rloq: true
- Resolution: lgtm ; Noter que archiman disparait. On va travailler de façon plus efficace sur les boundaries plus tard, ce que décrivait archiman avec des mots en plus

- OQ-ATWINSTRUCTIONS-3: Comment le mode voyage-t-il avant que le fichier d'état existe (B6) ?
- Proposition: une ligne `Mode: atw` en tête du prompt de chaque lancement.
- Rationale: seul canal disponible sans code ; B6 le remplacera par la lecture du fichier d'état.
- Rloq: false
- Resolution: lgtm (storyman)

- OQ-ATWINSTRUCTIONS-4: Comment `atw.md` passe-t-elle avant les phrases du mode normal qui restent dans `SKILL.md` ?
- Proposition: `SKILL.md` renvoie à `atw.md` dès `boss atw` et déclare qu'elle l'emporte ; le nettoyage des phrases est rloq-atw (B4).
- Rationale: la consigne ne peut pas remplacer un fichier chargé en entier ; la contradiction se supprime en B4.
- Rloq: false
- Resolution: lgtm (storyman)

## Documentation updates

- change la description du mode atw dans README.md si elle en existe une — why: renvoyer à `atw.md` et aux quatre statuts

## Dependencies

- Dep 1: stop-list (B2) : `atw.md` cite `skills/boss-method/references/stop-list.md` par son chemin.
- Dep 2: decision-register (B2) : le protocole de décision de `atw.md` applique son format de ruling et ses trois coûts.
- Dep 3: rloq-atw et reintegration-steps (B4) réécrivent d'autres sections de `SKILL.md` ; `atw.md` les nomme sans les définir.

---
lastUpdate: '2026-11-28'
feature: rloq-atw
infix: RLOQATW
status: ACTIVE
---
# Story : En ATW, le Boss répond à toute RLOQ


## Story

En tant que Nicolas, je veux que le Boss en mode ATW réponde lui-même à chaque RLOQ, afin de n'être sollicité que sur les sept motifs d'arrêt de la liste fermée.

## Context & goal

Action 4 du plan, batch B4 de l'épique `harness`. Aujourd'hui `boss atw` décide déjà les RLOQ (`lgtm (boss atw)`), mais la règle « seul l'humain remplit la Resolution d'une RLOQ » est répétée dans `skills/open-question/SKILL.md`, `skills/storyman-method/`, `skills/designman-method/` et `skills/relevant-oq/SKILL.md`, et elle pèse plus lourd que l'exception ATW dite une fois. Sur une longue session, le Boss s'arrête sur des RLOQ.

Cette story est du texte seul (part prompt) : le jugement est celui du Boss, aucun contrôle code. La part code de l'action 4 est vide ; le registre à trois champs (decision-register) et la liste d'arrêts (stop-list) existent déjà quand cette story démarre.

Part prompt, ce que la story couvre :

- le Boss répond à chaque RLOQ de la story, du brainstorm et du design, avec le pourquoi et le coût consignés au registre de décisions ; Réf : OQ-RLOQATW-1 ;
- il répond à une RLOQ de l'épique seulement si une story du batch lancé la cite par sa clé, ou si sa Proposition porte sur un fichier ou une boundary de ces stories (`lgtm (boss atw)`, repliée ensuite par epicman) ; les autres entrées d'épique restent vides, vont au rapport et ne comptent pas comme un arrêt : les décisions structurantes de l'épique entière restent à Nicolas ; Réf : Gap-RLOQATW-5 ;
- en PMF, qui implique ATW, le Boss traite les RLOQ de la même façon ; la run n'a pas de story, donc il répond à toute RLOQ pendante de l'épique : le filtre du batch ne vaut que pour ATW ; Réf : Gap-RLOQATW-8 ;
- le pourquoi et le coût s'écrivent dans la ligne `D<n>` du registre ; la Resolution garde la forme courte `lgtm (boss atw)[ : <option>]` ; Réf : OQ-RLOQATW-2 ;
- une entrée ne remonte à Nicolas que si un motif de la liste s'applique, et l'arrêt cite le numéro du motif ; si aucun motif ne s'applique, le Boss réévalue le coût et écrit la ligne ; Réf : Gap-RLOQATW-4 ;
- la règle de réponse du Boss en ATW est écrite une seule fois, dans `skills/boss-method/references/atw.md` ; §Sorting Open Questions de `SKILL.md` garde le chemin rloq et les règles communes et y renvoie pour la ligne `RLOQ, atw` ; Réf : OQ-RLOQATW-7 ;
- les sous-agents écrivent une phrase valable dans les deux modes : « la Resolution naît vide ; la réponse vient de l'humain ou, en ATW, du Boss ». Ils ne reçoivent pas le mode pour cette phrase, epicman non plus ; Réf : OQ-RLOQATW-6.

## Acceptance Criteria

- AC-RLOQATW-1 : Given une RLOQ pendante en ATW ou en PMF (story, brainstorm, design, ou épique selon AC-RLOQATW-8, Gap ou OQ) qu'aucun motif de la liste ne concerne, When le Boss la traite, Then sa Resolution porte `lgtm (boss atw)` (ou `lgtm (boss atw) : <option>`) et le registre de décisions contient une ligne avec la décision, le pourquoi et le coût parmi les trois niveaux imposés.
- AC-RLOQATW-2 : Given une RLOQ en ATW, When un motif de la liste s'applique (par exemple une opération irréversible), Then la Resolution reste vide, l'arrêt est consigné avec le numéro du motif et Nicolas reçoit cette seule question ; When aucun motif ne s'applique, y compris pour un coût évalué « touche l'extérieur », Then le Boss réévalue le coût et écrit la ligne au lieu de s'arrêter.
- AC-RLOQATW-4 : Given les fichiers nommés dans Documentation updates, `references/bulk.md` de designman exclu, When on cherche les phrases « only the human fills », « filled by the human alone », « the human has not arbitrated », « the human fills », « a human arbitration », « the human must arbitrate », « the human arbitrates », « the human's act », « the question the human decides », « decision for the human » (R-RLOQATW-81 du design), Then aucune ne reste, et les phrases réécrites se lisent pareil en rloq et en ATW.
- AC-RLOQATW-5 : Given le mode rloq (défaut), When le Boss traite une RLOQ, Then rien ne change : Resolution vide, Proposition supposée, entrée au rapport.
- AC-RLOQATW-6 : Given une épique ATW terminée, When on relit les stories, brainstorms, designs du batch et son registre, Then aucune RLOQ du batch ne reste en attente hors motif d'arrêt, et chaque réponse du Boss a sa ligne au registre.
- AC-RLOQATW-7 : Given les cas limites, When ils sont rejoués, Then une Resolution déjà remplie (humain ou autre agent) n'est jamais réécrite ; la ligne `- Rloq:` de l'auteur n'est jamais modifiée par la réponse ; un `lgtm (<agent>)` qui contredit un AC reste signalé en tête du rapport au lieu d'être écrasé ; une entrée née pendant le repli d'une réponse est décidée au tour suivant ; une Proposition qui contredit un AC de la story n'est pas retenue (autre option, ou arrêt sur le motif 4), jamais une signature qui défait l'AC ; un arrêt sur une entrée laisse les entrées déjà signées avec leur signature et leur ligne de registre, et les entrées non décidées vides, listées au rapport avec le numéro du motif ; un Boss repris entre l'écriture de la ligne `D<n>` et celle de la Resolution remplit la Resolution d'après la ligne existante sans écrire de seconde ligne ; une RLOQ d'un document que le run n'a pas touché reçoit aucune réponse.
- AC-RLOQATW-8 : Given une RLOQ de l'épique en ATW, When une story du batch lancé la cite par sa clé ou que sa Proposition porte sur un fichier ou une boundary de ces stories, Then le Boss y répond comme à toute RLOQ ; sinon elle reste vide, va au rapport et ne compte pas comme un arrêt. En PMF, le filtre ne s'applique pas : le Boss répond à toute RLOQ pendante de l'épique ; Réf : Gap-RLOQATW-8.

## Boundaries

Aucune API de code touchée : la story modifie des consignes (skills). Les boundaries entre packages restent celles de l'épique : `boss-method` modifié (`rloq-atw`, dont `references/atw.md`), `*-method` des sous-agents et `relevant-oq`, `open-question` en prose seule. Les sections de `skills/boss-method/SKILL.md` que reintegration-steps touche ne sont pas réécrites ici. Le mode `boss prepare` n'est pas retiré par cette story : sa suppression est une story de l'épique `harness`, après atw-instructions (B3) ; Réf : OQ-RLOQATW-3.

## Documentation updates

- change la règle « seul l'humain remplit une RLOQ » dans `skills/open-question/SKILL.md` et `skills/relevant-oq/SKILL.md` — why: l'exception ATW y devient une règle au même niveau, pas une phrase à part
- change `skills/boss-method/references/atw.md` — why: la règle de réponse du Boss en ATW y vit une seule fois (pourquoi, coût, motif d'arrêt, entrées d'épique)
- change §Sorting Open Questions dans `skills/boss-method/SKILL.md` — why: garde le chemin rloq et les règles communes, renvoie à `atw.md` pour la ligne `RLOQ, atw`
- change les phrases équivalentes dans `skills/storyman-method/`, `skills/bsman-method/`, `skills/designman-method/`, `skills/epicman-method/` — why: phrase mode-neutre, le chemin ATW ne renvoie plus à l'humain
- change les entrées Open Question, RLOQ et Resolution de `skills/compound-routine/references/ubiquitous-language.md` — why: elles écrivent encore « the human must arbitrate », « for the human to arbitrate » et « only the human fills it »
- change l'acronyme RLOQ dans `skills/compound-routine/SKILL.md` — why: « the human arbitrates » devient une formule qui vaut en rloq et en ATW
- change la section Open Questions de `skills/brainstorm/SKILL.md` — why: « an empty `Resolution:` the human fills » devient la phrase mode-neutre
- change la puce pmf de `README.md` — why: dire qu'en pmf le Boss répond à toute RLOQ pendante de l'épique, le filtre du batch ne valant que pour atw ; Réf : Gap-RLOQATW-8
- change la puce atw de `README.md` (« a decision that would touch outside the epic stops the run ») — why: un coût « touche l'extérieur » est réévalué sans motif d'arrêt (AC-RLOQATW-2) ; la puce doit citer la liste d'arrêts, non cette phrase

## Dependencies

- Dep 1: atw-instructions (B3), qui crée `references/atw.md` et la transmission du mode aux sous-agents ; cette story y réécrit le chemin RLOQ.
- Dep 2: stop-list et decision-register (B2), pour le numéro de motif et les trois niveaux de coût.

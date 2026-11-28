# Story : En ATW, le Boss répond à toute RLOQ

**Dernière mise à jour :** 2026-11-28
**Feature :** rloq-atw
**Infix :** RLOQATW
**Status :** ACTIVE

## Story

En tant que Nicolas, je veux que le Boss en mode ATW réponde lui-même à chaque RLOQ, afin de n'être sollicité que sur les sept motifs d'arrêt de la liste fermée.

## Context & goal

Action 4 du plan, batch B4 de l'épique `harness`. Aujourd'hui `boss atw` décide déjà les RLOQ (`lgtm (boss atw)`), mais la règle « seul l'humain remplit la Resolution d'une RLOQ » est répétée dans `skills/open-question/SKILL.md`, `skills/storyman-method/`, `skills/designman-method/` et `skills/relevant-oq/SKILL.md`, et elle pèse plus lourd que l'exception ATW dite une fois. Sur une longue session, le Boss s'arrête sur des RLOQ.

Cette story est du texte seul (part prompt) : le jugement est celui du Boss, aucun contrôle code. La part code de l'action 4 est vide ; le registre à trois champs (decision-register) et la liste d'arrêts (stop-list) existent déjà quand cette story démarre.

Part prompt, ce que la story couvre :

- le Boss répond à chaque RLOQ, avec le pourquoi et le coût, consignés au registre de décisions ;
- une entrée ne remonte à Nicolas que si un motif de la liste s'applique, et l'arrêt cite le numéro du motif ;
- toute phrase du type « pour l'humain » est retirée du chemin ATW, sans changer le chemin rloq.

## Acceptance Criteria

- AC-RLOQATW-1 : Given une RLOQ pendante en ATW qu'aucun motif de la liste ne concerne, When le Boss la traite, Then sa Resolution porte `lgtm (boss atw)` (ou `lgtm (boss atw) : <option>`) et le registre de décisions contient une ligne avec la décision, le pourquoi et le coût parmi les trois niveaux imposés.
- AC-RLOQATW-2 : Given une RLOQ dont la réponse tombe dans un des sept motifs (par exemple une opération irréversible), When le Boss la traite en ATW, Then la Resolution reste vide, l'arrêt est consigné avec le numéro du motif, et Nicolas reçoit cette seule question.
- AC-RLOQATW-3 : Given un coût évalué « touche l'extérieur », When le Boss s'apprête à répondre, Then il ne l'écrit pas comme décision : c'est un arrêt (règle de decision-register).
- AC-RLOQATW-4 : Given les consignes lues par le Boss et par chaque sous-agent en ATW, When on les parcourt, Then aucune phrase du chemin ATW ne dit qu'une RLOQ attend un humain, ni ne renvoie la réponse à l'humain hors motif d'arrêt.
- AC-RLOQATW-5 : Given le mode rloq (défaut), When le Boss traite une RLOQ, Then rien ne change : Resolution vide, Proposition supposée, entrée au rapport.
- AC-RLOQATW-6 : Given une épique ATW terminée, When on relit ses stories, brainstorms, designs et son registre, Then aucune RLOQ ne reste en attente hors motif d'arrêt, et chaque réponse du Boss a sa ligne au registre.
- AC-RLOQATW-7 : Given les cas limites, When ils sont rejoués, Then une Resolution déjà remplie (humain ou autre agent) n'est jamais réécrite ; la ligne `- Rloq:` de l'auteur n'est jamais modifiée par la réponse ; un `lgtm (<agent>)` qui contredit un AC reste signalé en tête du rapport au lieu d'être écrasé ; une entrée née pendant le repli d'une réponse est décidée au tour suivant.

## Boundaries

Aucune API de code touchée : la story modifie des consignes (skills). Les boundaries entre packages restent celles de l'épique : `boss-method` modifié (`rloq-atw`), `*-method` des sous-agents et `relevant-oq`, `open-question` en prose seule. Les sections de `skills/boss-method/SKILL.md` que reintegration-steps touche ne sont pas réécrites ici.

## Open Questions & Gaps

- OQ-RLOQATW-1: En ATW, le Boss répond-il aussi aux entrées pendantes de l'épique, alors qu'il n'écrit jamais dans `<epic>.epic.md` hors `boss prepare` ?
- Proposition: oui, les RLOQ de l'épique portant sur le batch lancé reçoivent `lgtm (boss atw)`, repliées ensuite par epicman ; les décisions structurantes de l'épique entière restent à Nicolas.
- Rationale: sinon une RLOQ d'épique bloque le batch en ATW ; la limite reste la liste des sept motifs.
- Rloq: true
- Resolution: lgtm, c'est une grosse erreur de considérer boss prepare. Ce mode "prepare" doit disparaitre, c'était un fix avant de faire atw et pmf.  

- OQ-RLOQATW-2: Où s'écrivent le pourquoi et le coût d'une réponse ATW : dans la Resolution ou dans la ligne du registre ?
- Proposition: dans la ligne `D<n>` du registre ; la Resolution garde la forme courte `lgtm (boss atw)[ : <option>]`.
- Rationale: la forme existe, les outils la lisent, et le registre porte déjà les trois champs (OQ-HARNESS-12).
- Rloq: false
- Resolution: lgtm (storyman)

## Documentation updates

- change la règle « seul l'humain remplit une RLOQ » dans `skills/open-question/SKILL.md` et `skills/relevant-oq/SKILL.md` — why: l'exception ATW y devient une règle au même niveau, pas une phrase à part
- change §Sorting Open Questions dans `skills/boss-method/SKILL.md` — why: ligne RLOQ, atw : pourquoi, coût, motif d'arrêt
- change les phrases équivalentes dans `skills/storyman-method/`, `skills/bsman-method/`, `skills/designman-method/`, `skills/epicman-method/` — why: le chemin ATW ne renvoie plus à l'humain

## Dependencies

- Dep 1: atw-instructions (B3), qui crée `references/atw.md` et la transmission du mode aux sous-agents ; cette story y réécrit le chemin RLOQ.
- Dep 2: stop-list et decision-register (B2), pour le numéro de motif et les trois niveaux de coût.

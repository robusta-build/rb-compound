---
feature: free-spike
epic: agent-iteration-3
infix: FREESPIKE
status: ACTIVE
resolved: '2026-12-12'
---
# Story : Un spike ne passe par aucune quality gate

## Story

En tant que Nicolas, je veux qu'un spike n'ait à passer par aucune quality gate et que son code puisse être committé tel quel, afin d'explorer vite sans que boss ni storyman réclament des tests, un review ou un build propre pour du code jetable.

## Contexte & objectif

Décision de Nicolas, 2026-12-11, réponse à OQ-QUALITYGATES-1 de `quality-gates-epic`: « Un spike ne passe par aucune quality gate, par définition : son code peut être committé tel quel, sans repasser par tddman, qu'il soit bon ou pas. Si tddman veut ensuite en tirer quelque chose de propre, tant mieux. »

Décision de Nicolas, 2026-12-12 (OQ-FREESPIKE-1): un spike n'est pas une story, c'est du code fait à côté, hors du pipeline. Il n'y a pas de déclaration de spike (ni clé `spike`, ni marqueur): personne n'a besoin de le connaître, et le harness ne doit pas s'en mêler. Une story marquée spike qui traverse boss avec des gates levées n'existe donc pas.

Aujourd'hui `codebot` est l'agent code-first « pour les spikes » et son rapport porte `Spike: yes/no`; boss lance codebot quand la story n'a pas de design ou est un spike. Ce que devient cette notion dans les agents n'est pas tranché: voir OQ-FREESPIKE-2.

## Acceptance Criteria

- AC-FREESPIKE-4 : Given une story, When elle suit la chaîne, Then toutes les gates s'appliquent sans exception: aucune clé ni aucun marqueur de spike ne les lève.

## Boundaries

Aucune API touchée. Aucun marqueur de spike n'est introduit dans les stories ni dans le harness. L'éventuel retrait de la notion de spike des agents (boss, codebot, donebot, storyman) dépend de OQ-FREESPIKE-2.

## Documentation updates

Aucune pour l'instant: le périmètre dépend de OQ-FREESPIKE-2.

## Open Questions & Gaps

- OQ-FREESPIKE-2: Que devient cette story, puisqu'un spike est hors pipeline: retirer la notion de spike de boss, codebot, donebot et storyman, ou annuler la story ?
- Proposition: annuler la story; la notion de spike dans les agents (rapport `Spike: yes/no`, branche spike de boss) relève d'une autre story si on veut la retirer.
- Rationale: la story visait à lever les gates d'un spike dans le pipeline, ce que la réponse à OQ-FREESPIKE-1 exclut; il ne reste que le nettoyage éventuel, à cadrer à part.
- Rloq: true
- Answer:

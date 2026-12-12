---
feature: free-spike
epic: agent-iteration-3
infix: FREESPIKE
status: ACTIVE
resolved: '2026-12-12'
---
# Story : Retirer la notion de spike des agents

## Story

En tant que Nicolas, je veux que les agents ne connaissent plus la notion de spike, afin que le harness reste hors du sujet: un spike est du code fait à côté, hors du pipeline, et aucune gate ne se lève pour lui.

## Contexte & objectif

Décision de Nicolas, 2026-12-11, réponse à OQ-QUALITYGATES-1 de `quality-gates-epic`: « Un spike ne passe par aucune quality gate, par définition : son code peut être committé tel quel, sans repasser par tddman, qu'il soit bon ou pas. Si tddman veut ensuite en tirer quelque chose de propre, tant mieux. »

Décision de Nicolas, 2026-12-12 (OQ-FREESPIKE-1): un spike n'est pas une story. Il n'y a pas de déclaration de spike (ni clé `spike`, ni marqueur): personne n'a besoin de le connaître.

Décision de Nicolas, 2026-12-12 (OQ-FREESPIKE-2): la story n'est ni annulée ni scindée, elle devient le retrait de la notion de spike des agents. codebot reste l'agent code-first (story sans design, API pas encore claire) mais n'est plus « pour les spikes » et son rapport perd `Spike: yes/no`. boss lance codebot quand la story n'a pas de design file, sans branche spike. Réf : OQ-FREESPIKE-2

Seuls `agents/codebot.md` (cinq mentions: description, ligne 11 « Often the work is a spike », règle « pas de test pour du code de spike jetable », ligne 45 « A spike follows the same rules », ligne `Spike: yes/no` du rapport) et `agents/boss.md` (branche « ou est un spike » du lancement de tddman/codebot) citent le spike. Ni `skills/`, ni `README.md`, ni `go/`, ni `hooks/`; aucun lecteur Go de la ligne `Spike:`.

## Acceptance Criteria

- AC-FREESPIKE-4 : Given une story, When elle suit la chaîne, Then toutes les gates s'appliquent sans exception: aucune clé ni aucun marqueur de spike ne les lève.
- AC-FREESPIKE-5 : Given codebot, When on lit sa description, ses règles et son rapport, Then il se présente comme l'agent code-first d'une story sans design ou d'une API pas encore claire, sans mention de spike ni ligne `Spike: yes/no`.
- AC-FREESPIKE-6 : Given une story sans design file, When boss choisit l'agent de code, Then il lance codebot; avec un design file, il lance tddman; aucune branche ne dépend d'un spike.
- AC-FREESPIKE-7 : Given les cas limites métier, When on les rejoue, Then une story sans design file à API claire passe quand même par codebot: l'absence de design suffit ; une story avec design file dont l'API reste floue reste chez tddman, le retour vers codebot passe par un nouveau design ; du code écrit à côté, committé tel quel, n'est arrêté par aucune gate, car ce n'est pas une story et aucun agent n'est lancé

## Boundaries

Aucune API touchée. Deux fichiers d'agents changent: `agents/codebot.md` et `agents/boss.md`. Aucun marqueur de spike n'est introduit dans les stories ni dans le harness, qui reste hors du sujet.

## Documentation updates

- `agents/codebot.md`: retirer « For spikes, prototypes » de la description, « Often the work is a spike » (ligne 11), la règle « No test for throwaway spike code », « A spike follows the same rules » (ligne 45) et `Spike: yes/no` du rapport.
- `agents/boss.md`: la règle de lancement devient « tddman, ou codebot quand la story n'a pas de design file ».
- `docs/boss.md`: étape 6 du pipeline, « codebot for a spike or a story without design » devient « codebot for a story without design ».
- `docs/agents.md`: §codebot, « a spike, a prototype, or an API not yet clear » perd « a spike »: codebot sert une story sans design ou une API pas encore claire.

# Story : Le design doc gagne l'état IMPLEMENTED

**Dernière mise à jour :** 2026-08-09
**Feature :** design-lifecycle
**Infix :** DESIGNSTATE
**Status :** ACTIVE

## Story

En tant que mainteneur du pipeline Compound, je veux que le design doc porte un état `IMPLEMENTED` après `APPROVED`, afin qu'un document dont le code existe cesse d'être indiscernable d'un document qui attend encore son implémentation.

## Contexte & objectif

Le statut du design doc est binaire (`DRAFT → APPROVED`) et plus personne ne l'écrit après la validation. Le manque est déjà visible dans le repo : `roadmap-skill.design.md:6` porte `APPROVED (2026-07-29 — validated by lfg, implemented the same day)`, où « implemented » est contrebandé dans une parenthèse de texte libre, faute d'état pour le porter.

Le trou coûte aussi à `nxt`, dont le groupe 1 doit remonter les stories implémentées en attente de validation ou de `storyman land` : aucun grep ne dit aujourd'hui qu'une implémentation a eu lieu — la story reste ACTIVE, le design reste APPROVED. Le cas limite qui décide de porter l'état sur le design doc plutôt que sur la seule story est `roadmap-skill`, livrée sans story (décision assumée de l'epic) : le design doc y est le seul artefact, et il reste muet pour toujours.

La story **amende** la décision du 2026-07-31 (« le design doc est un handoff figé dont `designman` est le seul propriétaire ») sans l'effacer : l'invariant survit, c'est le **corps** qui reste figé. `designman` garde les interfaces, les R-/AC- et les contraintes — personne ne réécrit les contrats après coup ; le main agent gagne la seule ligne de statut.

## Les trois états

- `DRAFT` — écrit par `designman`, en attente de validation humaine.
- `APPROVED` — posé par l'humain, ou par `boss` qui s'auto-approuve et le journalise. L'implémentation démarre ici, et seulement ici.
- `IMPLEMENTED` — posé par le main agent une fois le code écrit, quel que soit le sous-agent qui a codé : ce document est désormais un handoff historique, la référence c'est le code. Transition terminale unique, sans pourcentage, sans table par exigence, sans états `⏳🧪✅`.

`LANDED` et `ARCHIVED` ne rejoignent pas cette échelle : LANDED est le statut de la story, écrit par `storyman land`, et ARCHIVED n'est pas un statut mais un lieu, `__done/`.

## Definition of done

- `agents/designman.md` déclare les trois états et réécrit sa règle « statut binaire… c'est le seul état du document » ; son template continue de naître en `DRAFT`, et `designman` n'écrit jamais IMPLEMENTED.
- Le découpage de propriété est écrit noir sur blanc : `designman` possède le corps du design doc, le main agent possède la ligne de statut — même patron d'assouplissement étroit que `storyman` pour le `ROADMAP.md` et `epicman` pour `business-rules.md`.
- `agents/tddman.md` et `agents/codeman.md` restent inchangés sur ce point : ils continuent de ne pas écrire le design doc.
- `agents/boss.md` pose IMPLEMENTED à la fin de son cycle d'implémentation, comme il pose déjà APPROVED en fin de phase design.
- La Code Routine du CLAUDE.md global dit où se pose la transition : après le commit d'implémentation, la ligne de statut portant la date et le commit quand il est connu.
- `§nxt behavior` : le signal design liste les trois états ; le groupe « ready to code » exclut IMPLEMENTED ; le groupe 1 lit « design IMPLEMENTED + story ACTIVE » comme « implémenté, en attente de validation ou de land ».
- `storyman land` vérifie que le design doc est IMPLEMENTED ; resté APPROVED, il le signale dans son compte-rendu sans bloquer le land — il n'écrit pas le design doc pour autant.
- La skill `roadmap` sait dériver le nouvel état : IMPLEMENTED avec une story ACTIVE à côté reste `wip` ; IMPLEMENTED sans story vaut livré (retrait proposé, jamais silencieux).
- Rattrapage : `features/design-pipeline-epic/roadmap-skill.design.md` passe à IMPLEMENTED avec sa date et son commit, et « implemented the same day » sort de la parenthèse d'APPROVED.
- Ne couvre pas `commands/concept.md` ni `commands/migrate.md` : leur IMPLEMENTED vient du format PRD abandonné, et ces deux fichiers sont déjà tracés en items 4 et 7 de l'epic.
- Ne couvre pas le retour d'une machinerie de progression, sous quelque forme que ce soit.

## Open Questions & Gaps

- OQ-DESIGNSTATE-1 : quel filet contre une transition oubliée ? Une consigne portée par un CLAUDE.md est un prompt, pas du code : IMPLEMENTED sera oublié par moments.
- Proposition : deux filets mous, aucun blocage — le compte-rendu de `storyman land` ci-dessus, plus un signal `nxt` où un design doc APPROVED dont la feature porte déjà des commits remonte en groupe 1 comme « état non avancé ».
- Rationale: le filet `nxt` coûte un `git log` par feature là où tous les autres signaux sont des greps, et un commit sur le dossier peut n'être que le design doc lui-même ; à arbitrer : la couverture vaut-elle ce coût, ou le compte-rendu de land suffit-il ?
- Resolution:lgtm

## Documentation updates

- change la phrase « status is binary, DRAFT or APPROVED » de `README.md` (§designman) — why: c'est la description publique du pipeline, elle devient fausse.
- change l'entrée `Status` de `ubiquitous-language.md` (§States and locations) — why: elle affirme « binary » et n'énumère que DRAFT/APPROVED ; IMPLEMENTED est un mot du vocabulaire, à définir à côté de LANDED.

## Dependencies

- Aucune : la story ne touche que des fichiers de consigne déjà en place (`agents/`, `CLAUDE.md`, `skills/roadmap`), et aucune décision amont ne reste pendante.

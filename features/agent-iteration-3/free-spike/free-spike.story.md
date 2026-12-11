---
feature: free-spike
epic: agent-iteration-3
infix: FREESPIKE
status: ACTIVE
---
# Story : Un spike ne passe par aucune quality gate

## Story

En tant que Nicolas, je veux qu'un spike n'ait à passer par aucune quality gate et que son code puisse être committé tel quel, afin d'explorer vite sans que boss ni storyman réclament des tests, un review ou un build propre pour du code jetable.

## Contexte & objectif

Décision de Nicolas, 2026-12-11, réponse à OQ-QUALITYGATES-1 de `quality-gates-epic`: « Un spike ne passe par aucune quality gate, par définition : son code peut être committé tel quel, sans repasser par tddman, qu'il soit bon ou pas. Si tddman veut ensuite en tirer quelque chose de propre, tant mieux. »

Aujourd'hui `codebot` est l'agent code-first « pour les spikes » et son rapport porte `Spike: yes/no`. Il rend à son appelant un appel `Launch: rbc:checkbot …`, que boss exécute. Boss lance codebot quand la story n'a pas de design ou est un spike. La Definition of Done de donebot exige `Checkbot: green <HEAD sha>`, et `storyman submit` lance `go run ./cmd/build check` quand les commits touchent `go/`. Rien n'exempte un spike de ces portes: il ne peut pas aller au bout sans test ni build propre.

L'objectif: un spike est exempté de toutes les gates, du code à DONE.

## Gates levées pour un spike

- checkbot: ni l'appel `Launch: rbc:checkbot …` de codebot, ni `Checkbot: green` ne sont exigés.
- reviewbot: aucun review.
- Definition of Done: le critère `tests` de donebot §1 est levé; les autres critères restent.
- build check: `storyman submit` ne lance pas `go run ./cmd/build check` pour un spike.
- tddman: le code n'y repasse pas; un tddman qui veut le reprendre le fait de lui-même, hors de la chaîne.

## Acceptance Criteria

- AC-FREESPIKE-1 : Given une story marquée spike, When boss l'implémente, Then il lance codebot, n'exécute aucun appel `Launch: rbc:checkbot …`, ne lance ni checkbot ni reviewbot, et propose le commit du code tel quel.
- AC-FREESPIKE-2 : Given un spike implémenté dont le code est rouge, sans test ou sans build propre, When `storyman submit` tourne, Then il ne refuse pas pour cette raison: docman, design, story SUBMITTED et epic suivent, et le build check n'est pas lancé même si les commits touchent `go/`.
- AC-FREESPIKE-3 : Given un spike SUBMITTED sans `Checkbot: green`, When `storyman done` applique la Definition of Done, Then le critère `tests` est levé et la story peut passer DONE; les autres critères restent vérifiés.
- AC-FREESPIKE-4 : Given une story qui n'est pas un spike, When elle suit la chaîne, Then toutes les gates s'appliquent comme avant, sans exception.
- AC-FREESPIKE-5 : Given un spike dont tddman veut tirer du code propre, When il le reprend, Then il le fait comme une nouvelle implémentation, sans que le spike lui-même soit rejoué dans les gates.
- AC-FREESPIKE-6 : Given les cas limites, When ils sont rejoués, Then un spike sans fichier design passe par codebot comme avant; une story non marquée dont codebot rapporte `Spike: yes` n'est pas exemptée; une story marquée spike dont l'implémentation est confiée à tddman suit les gates normales de tddman.

## Boundaries

Aucune API touchée: prose d'agents (boss, codebot, donebot, storyman) et de skills; un éventuel marqueur de spike dépend de OQ-FREESPIKE-1.

## Documentation updates

- change la branche spike de la Phase 6 in `agents/boss.md` — why: pas d'appel checkbot ni de review pour un spike
- change le rapport `Spike: yes/no` et l'appel `Launch: rbc:checkbot …` in `agents/codebot.md` — why: un spike ne rend pas d'appel checkbot
- change le critère `tests` in `agents/donebot.md` §1 — why: levé pour un spike
- change l'étape de build check in `agents/storyman.md` (submit) — why: non lancée pour un spike
- change la définition de spike et du marqueur in `skills/compound-routine/references/ubiquitous-language.md` — why: terme du langage commun

## Open Questions & Gaps

- OQ-FREESPIKE-1: Comment une story est-elle déclarée spike: clé `spike: true` du frontmatter, ou seulement le rapport `Spike: yes` de codebot ?
- Proposition: clé `spike: true` du frontmatter de la story, posée par l'humain ou par storyman à la création.
- Rationale: boss, storyman et donebot lisent déjà le frontmatter; le rapport de codebot arrive trop tard pour décider du chemin de la story.
- Rloq: true
- Answer:

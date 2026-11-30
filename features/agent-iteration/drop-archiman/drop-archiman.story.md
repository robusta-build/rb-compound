---
lastUpdate: '2026-12-01'
feature: drop-archiman
infix: DROPARCHIMAN
status: ACTIVE
reintegration: '2026-11-30'
---

# Story : Retirer l'agent archiman, les fichiers `*.archi.md` ne sont plus tenus par personne

## Story

En tant que Nicolas, je veux retirer l'agent archiman et sa place dans `storyman submit`, afin que le plugin ne porte plus un agent dont les fichiers (`*.archi.md`) dérivent et que personne ne relit.

## Contexte & objectif

Décision de Nicolas du 2026-11-30 (OQ-AGENTLEVELS-1 et 2) : archiman disparaît, dans sa propre story, après agent-levels qui l'a laissé parmi les *man. Les `*.archi.md` existants restent dans le dépôt tels quels, sans mainteneur : ni agent, ni étape de submit ne les rafraîchit. Le glossaire garde une entrée reformulée : un `*.archi.md` est un résumé curé posé à côté du code, aucun agent ne le maintient.

Les en-têtes de package restent à la charge de tddman et codebot, qui les mettent à jour en écrivant le code (skill `code-comments`). Un changement sans code ne rafraîchit aucun en-tête : la phrase "filet de sécurité" de `code-comments` disparaît avec archiman. `docman` continue de laisser les fichiers archi hors de son périmètre, sans nommer d'agent.

## Acceptance Criteria

- AC-DROPARCHIMAN-1 : Given le dossier `agents/`, When on le liste, Then `archiman.md` n'existe plus : quatorze agents, huit *man, cinq *bot, boss ; `rbc:archiman` tapé est un agent inconnu, sans alias.
- AC-DROPARCHIMAN-2 : Given `storyman submit` sur une feature validée, When la séquence tourne, Then la documentation est déléguée à docman seul, sans appel archiman ni contrôle `archiman check` ; le rapport de submit ne cite plus d'étape archiman, et une story déjà soumise n'est pas réécrite. Même règle pour la passe de documentation d'un fix livré par fixman : docman seul.
- AC-DROPARCHIMAN-3 : Given les fichiers suivis par git, hors `features/` et hors les `*.archi.md`, When on cherche `archiman` sans tenir compte de la casse (`git grep -il archiman -- . ':!features' ':!*.archi.md'`), Then il ne reste aucune occurrence : liste des agents du boss, `storyman`, `docman`, `fixman`, `tddman`, `codebot`, skills (`boundaries`, `deslop`, `code-comments`, `compound-routine`), glossaire, README. Les artefacts `.harness-*` non suivis ne comptent pas.
- AC-DROPARCHIMAN-4 : Given un développeur qui lit la routine ou le glossaire, When il cherche qui tient les `*.archi.md`, Then l'entrée du glossaire lui dit qu'aucun agent ne les maintient ; tddman, codebot et `/start` ne les lisent plus comme entrée obligatoire, y compris `root.archi.md`, et le mot "archi" quitte l'exemple du type `docs` de `skills/commit`.
- AC-DROPARCHIMAN-5 : Given les cas limites, When ils sont rejoués, Then les `*.archi.md` existants, les documents de `features/` et les fixtures Go sont inchangés ; un `*.archi.md` cité par un document ou une story passée n'est ni supprimé ni corrigé ; un projet qui garde ses propres `*.archi.md` les voit restés en place, non lus par `/start` ; une ligne du plan de documentation qui nomme un `*.archi.md` est toujours ignorée et signalée par docman ; `go test ./...` reste vert ; `agents/boss.md` ne liste plus archiman, un run du boss ne le lance jamais.

## Boundaries

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: the packages of the plugin. No loop.

  package `agents`  [modified]
      │ read
      ├───────────────→ package `skills`  [modified]
      │ read
      ├───────────────→ package `references`  [modified]
      │ read
      └───────────────→ package `commands`  [modified]
```

### library API of package `agents` — modified

```ts
type Agent = { name: string; level: 'boss' | 'man' | 'bot'; tools: string[]; body: string }
// removed: archiman
// boss tools: Agent(...) loses rbc:archiman; storyman submit: docman, then epicman
// tddman, codebot: no longer read *.archi.md
// docman: skips archi files, names no agent
// fixman: documentation pass = docman
```

### library API of package `skills` — modified

```ts
// compound-routine: no archiman in the agent lists
// boundaries, deslop, code-comments: no archiman among the loaders; no "safety net" sentence
// commit: no "archi" in the docs type example
```

### library API of package `references` — modified

```ts
// ubiquitous-language.md: "archi file" kept, reworded: curated summary next to the code, no agent maintains it; *man lists 8 agents
```

### library API of package `commands` — modified

```ts
// /start: reads README.md and ubiquitous-language.md, no root.archi.md
```

## Documentation updates

- change la section Agents de `skills/compound-routine/SKILL.md` — archiman retiré
- change `skills/compound-routine/references/ubiquitous-language.md` — archiman retiré des *man, entrée archi file reformulée (aucun agent ne la maintient)
- change `README.md` — archiman retiré des *man, de `submit` et de la section Agents, qui passe de « Fifteen agents » à « Fourteen agents » ; lecture des `*.archi.md` retirée
- change `commands/start.md` — `root.archi.md` n'est plus lu
- change `agents/storyman.md` — `submit` garde cinq étapes, l'étape 1 devient docman seul (plus d'appel archiman ni de `archiman check`), l'en-tête du rapport reste `of 5`
- change `agents/boss.md` — archiman retiré de la ligne `tools`, de la phrase de submit et de la liste des agents
- change `agents/fixman.md` et `agents/docman.md` — passe de documentation par docman seul, sans nommer archiman
- change `agents/tddman.md` et `agents/codebot.md` — plus de lecture ni de mise à jour des `*.archi.md`
- change `skills/boundaries/SKILL.md`, `skills/deslop/SKILL.md`, `skills/code-comments/SKILL.md` — archiman retiré des chargeurs, phrase "filet de sécurité" retirée
- change `skills/commit/SKILL.md` — "archi" retiré de l'exemple du type `docs`

## Dependencies

- Dep 1 : agent-levels SUBMITTED, qui l'a laissé en place, levée
- Dep 2 : tdd-review-loop attend cette story, qui touche les mêmes agents (B9)
- Dep 3 : reprise de Nicolas hors dépôt, après fusion : réinstaller le plugin et retirer `rbc:archiman` de ses réglages et `CLAUDE.md`

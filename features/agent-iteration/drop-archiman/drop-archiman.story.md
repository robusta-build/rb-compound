---
lastUpdate: '2026-12-01'
feature: drop-archiman
infix: DROPARCHIMAN
status: SUBMITTED
statusDate: '2026-12-01'
commit: '68c86a4'
reintegration: '2026-11-30'
---

# Story : Retirer l'agent archiman, les fichiers `*.archi.md` ne sont plus tenus par personne

## Story

En tant que Nicolas, je veux retirer l'agent archiman et sa place dans `storyman submit`, afin que le plugin ne porte plus un agent dont les fichiers (`*.archi.md`) dérivent et que personne ne relit.

## Contexte & objectif

Décision de Nicolas du 2026-11-30 (OQ-AGENTLEVELS-1 et 2) : archiman disparaît. Les `*.archi.md` existants restent dans le dépôt tels quels, sans mainteneur. Les en-têtes de package restent à la charge de tddman et codebot ; docman laisse les fichiers archi hors de son périmètre, sans nommer d'agent.

## Delivered

### Requirements

- R-DROPARCHIMAN-01 : `agents/archiman.md` est supprimé ; aucun alias ni redirection
- R-DROPARCHIMAN-02 : `agents/` compte 14 fichiers : boss, 8 *man, 5 *bot
- R-DROPARCHIMAN-21 : `storyman submit` garde cinq étapes, l'étape 1 lance docman seul
- R-DROPARCHIMAN-22 : exemple de rapport, `description` et règle d'or 2 de storyman sans archiman
- R-DROPARCHIMAN-23 : `agents/boss.md` sans archiman (`tools`, phrase de submit, liste atw)
- R-DROPARCHIMAN-24 : la passe de documentation d'un fix passe par docman seul
- R-DROPARCHIMAN-25 : étape 6 de la routine et paragraphe pmf sans archiman
- R-DROPARCHIMAN-41 : entrée glossaire "archi file" reformulée, `*man` à 8 agents
- R-DROPARCHIMAN-42 : tddman et codebot ne lisent ni ne mettent à jour les `*.archi.md`
- R-DROPARCHIMAN-43 : `commands/start.md` lit `README.md` et `ubiquitous-language.md` seulement
- R-DROPARCHIMAN-44 : docman garde les `*.archi.md` hors périmètre, une ligne de plan qui en nomme un est ignorée et signalée
- R-DROPARCHIMAN-45 : `code-comments` sans la phrase "filet de sécurité"
- R-DROPARCHIMAN-61 : `boundaries`, `deslop` et `commit` sans archiman ni "archi"
- R-DROPARCHIMAN-62 : `compound-routine` sans archiman dans `description` et §Agents
- R-DROPARCHIMAN-63 : README à "Fourteen agents", archiman retiré
- R-DROPARCHIMAN-64 : `git grep -il archiman -- . ':!features' ':!*.archi.md'` n'imprime rien
- R-DROPARCHIMAN-81 : `*.archi.md`, documents de `features/` et fichiers de `go/` inchangés
- R-DROPARCHIMAN-82 : `agents/donebot.md` inchangé

### Acceptance Criteria

- AC-DROPARCHIMAN-1 : Given le dossier `agents/`, When on le liste, Then `archiman.md` n'existe plus : quatorze agents, huit *man, cinq *bot, boss ; `rbc:archiman` tapé est un agent inconnu, sans alias.
- AC-DROPARCHIMAN-2 : Given `storyman submit` sur une feature validée, When la séquence tourne, Then la documentation est déléguée à docman seul, sans appel archiman ni contrôle `archiman check` ; le rapport de submit ne cite plus d'étape archiman, et une story déjà soumise n'est pas réécrite. Même règle pour la passe de documentation d'un fix livré par fixman : docman seul.
- AC-DROPARCHIMAN-3 : Given les fichiers suivis par git, hors `features/` et hors les `*.archi.md`, When on cherche `archiman` sans tenir compte de la casse, Then il ne reste aucune occurrence.
- AC-DROPARCHIMAN-4 : Given un développeur qui lit la routine ou le glossaire, When il cherche qui tient les `*.archi.md`, Then l'entrée du glossaire lui dit qu'aucun agent ne les maintient ; tddman, codebot et `/start` ne les lisent plus comme entrée obligatoire, et le mot "archi" quitte l'exemple du type `docs` de `skills/commit`.
- AC-DROPARCHIMAN-5 : Given les cas limites, When ils sont rejoués, Then les `*.archi.md` existants, les documents de `features/` et les fixtures Go sont inchangés ; un `*.archi.md` cité par un document passé n'est ni supprimé ni corrigé ; une ligne de plan qui nomme un `*.archi.md` est ignorée et signalée par docman ; `go test ./...` reste vert ; `agents/boss.md` ne liste plus archiman.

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

## Decisions

- 2026-12-01 — `storyman submit` garde cinq étapes, l'étape 1 devient docman seul. Why: archiman n'a jamais été une étape à part, pas de renumérotation.
- 2026-12-01 — `agents/donebot.md` reste inchangé et réécrit toujours les liens relatifs des `*.archi.md` à l'archivage. Why: corriger un chemin déplacé n'est pas maintenir le contenu.

## Documentation updates

- changed la section Agents de `skills/compound-routine/SKILL.md` — archiman retiré
- changed `skills/compound-routine/references/ubiquitous-language.md` — archiman retiré des *man, entrée archi file reformulée
- changed `README.md` — archiman retiré, « Fourteen agents », lecture des `*.archi.md` retirée
- changed `commands/start.md` — `root.archi.md` n'est plus lu
- changed `agents/storyman.md` — étape 1 de `submit` : docman seul
- changed `agents/boss.md` — archiman retiré de `tools`, de la phrase de submit et de la liste
- changed `agents/fixman.md` et `agents/docman.md` — documentation par docman seul
- changed `agents/tddman.md` et `agents/codebot.md` — plus de lecture ni de mise à jour des `*.archi.md`
- changed `skills/boundaries/SKILL.md`, `skills/deslop/SKILL.md`, `skills/code-comments/SKILL.md` — archiman retiré, phrase "filet de sécurité" retirée
- changed `skills/commit/SKILL.md` — "archi" retiré de l'exemple du type `docs`

## Dependencies

- Dep 1 : agent-levels SUBMITTED, levée
- Dep 2 : tdd-review-loop attend cette story, qui touche les mêmes agents (B9)
- Dep 3 : reprise de Nicolas hors dépôt, après fusion : réinstaller le plugin et retirer `rbc:archiman` de ses réglages et `CLAUDE.md`

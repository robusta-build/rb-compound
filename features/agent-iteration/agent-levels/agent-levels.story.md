---
lastUpdate: '2026-11-30'
feature: agent-levels
infix: AGENTLEVELS
status: SUBMITTED
statusDate: '2026-11-30'
commit: '187096b'
reintegration: '2026-11-30'
---
# Story : Trois niveaux d'agents lisibles à leur nom, boss, *man et *bot

## Story

En tant que Nicolas, je veux que le niveau de chaque agent Compound se lise à son nom, afin de savoir lequel j'appelle moi-même et lequel tourne seulement sous un autre, dans un contexte neuf.

## Contexte & objectif

Trois niveaux se lisent au nom : boss, *man (appelés par le développeur), *bot (lancés par un *man ou le boss dans un contexte neuf, appelables à la main). codeman, doneman, reviewman et wkman deviennent codebot, donebot, reviewbot et wkbot ; le skill `checker` devient l'agent checkbot, de sorte que l'agent qui écrit n'est jamais celui qui vérifie. Aucun alias des anciens noms ; `features/` reste tel qu'écrit.

## Livré

### Requirements

- R-AGENTLEVELS-01 : `agents/codeman.md`, `doneman.md`, `reviewman.md`, `wkman.md` are moved with `git mv` to `codebot.md`, `donebot.md`, `reviewbot.md`, `wkbot.md`; the `name:` key, the description and its examples, and the agent's self-references follow.
- R-AGENTLEVELS-02 : `agents/` holds 15 files: boss, nine *man (bsman, bulkman, designman, docman, epicman, fixman, storyman, tddman, archiman), five *bot (codebot, donebot, reviewbot, checkbot, wkbot).
- R-AGENTLEVELS-03 : No alias: no file, `name:` key, routine word or redirect maps an old name to a new one.
- R-AGENTLEVELS-21 : `agents/checkbot.md` carries the body of `skills/checker/SKILL.md`, its frontmatter as in §Boundaries; `/checker` reads `rbc:checkbot`, the phase is read from the prompt.
- R-AGENTLEVELS-22 : checkbot never asks a question nor commits: a dirty tree in `before` stops, lists the changed files and the four options for its caller, and runs none; its final message gives the phase, green or red per step, and the first failure.
- R-AGENTLEVELS-23 : `skills/checker/` is deleted.
- R-AGENTLEVELS-41 : tddman launches `rbc:checkbot before` at its first step and `rbc:checkbot after` at its verification step, as agents; its closing checklist reads checkbot's result; no Skill call to `rbc:checker` remains.
- R-AGENTLEVELS-42 : codebot runs no before check: it reads `git status` and reports a dirty tree; its final message never states green and ends with `Launch: rbc:checkbot after <paths>`.
- R-AGENTLEVELS-43 : boss launches the checkbot call codebot returns; red is handled like red tests (two retries, then `wip` or the fix loop); "checker green" reads "checkbot green" in Phase 6, Phase 7 and pmf; its opening paragraph names `rbc:wkbot` and `rbc:donebot` as user commands and never launches donebot.
- R-AGENTLEVELS-44 : `storyman done` launches `rbc:checkbot after` on the code the feature touched instead of loading the skill; on green it writes DONE and launches `rbc:donebot <feature>` with the line `Checkbot: green <HEAD sha>`.
- R-AGENTLEVELS-45 : donebot replaces "the checker passes" with that line, its sha equal to HEAD; absent or stale, it archives nothing and ends with `Launch: rbc:checkbot after <paths>`.
- R-AGENTLEVELS-46 : fixman, archiman, designman and epicman cite codebot, donebot and checkbot where they cited codeman, doneman and the checker.
- R-AGENTLEVELS-47 : on a story task, once `rbc:checkbot after` is green, tddman launches `rbc:reviewbot` with the story path only (plus `Mode: atw` in atw), and its final report carries reviewbot's Review as returned; a red checkbot sends tddman back to the fix, without reviewbot. On a fix task, tddman launches checkbot only (OQ-AGENTLEVELS-4).
- R-AGENTLEVELS-48 : reviewbot in story mode reads only the story, its design and the story's diff, runs no test, writes no `.harness-verdict.json` and calls no `harness verdict write`; its final message holds the two judgements, conformity to the story's AC and quality, each gap with its evidence. Launched by hand with the same prompt, it returns the same Review.
- R-AGENTLEVELS-61 : `skills/compound-routine/SKILL.md` lists the three levels, the *bot criterion, the launchers and the agents the developer calls himself, per §Boundaries.
- R-AGENTLEVELS-62 : `ubiquitous-language.md` §Actors defines boss, *man and *bot, the criterion of a *bot, the returned-call rule and reviewbot's two modes.
- R-AGENTLEVELS-63 : `skills/boundaries`, `skills/code-comments`, `progress.md` and `references/boss/delivery.md` cite the new names.
- R-AGENTLEVELS-81 : After submit (README.md by docman, `rb-compound.archi.md` by archiman), `git grep -nE 'codeman|doneman|reviewman|wkman|checker' -- ':!features' ':!go/internal/bulker/testdata'` prints nothing.
- R-AGENTLEVELS-82 : `features/` and `go/internal/bulker/testdata/` are unchanged; `go test ./...` from `go/` stays green without a Go edit.

### Acceptance Criteria

- AC-AGENTLEVELS-1 : Given le dossier `agents/`, When on le liste, Then chaque nom porte son niveau : `boss`, les huit *man ci-dessus plus `archiman` (neuf *man jusqu'à `drop-archiman`), `codebot`, `donebot`, `reviewbot`, `checkbot`, `wkbot` ; aucun fichier `codeman`, `doneman`, `reviewman` ni `wkman`.
- AC-AGENTLEVELS-2 : Given un *bot, When le boss ou un *man en a besoin, Then il le lance comme agent, dans un contexte neuf ; l'agent qui a écrit le code n'est jamais celui qui le vérifie.
- AC-AGENTLEVELS-3 : Given un développeur qui lit le glossaire ou la routine, When il cherche quel agent appeler, Then il y trouve les trois niveaux, leur critère, et la liste des agents qu'il appelle lui-même : le boss et les *man, plus checkbot et reviewbot quand il veut.
- AC-AGENTLEVELS-4 : Given le plugin vivant hors `features/`, When on cherche `codeman`, `doneman`, `reviewman` ou `wkman`, Then il ne reste aucune occurrence, la ligne `wk` de la routine comprise : agents, liste des agents que le boss peut lancer, skills, références, README, fichiers `*.archi.md`, glossaire ; les fixtures Go de `bulker` sont exclues, comme `features/`.
- AC-AGENTLEVELS-5 : Given une story que tddman implémente, When il la vérifie, Then il lance checkbot, qui rend build, lint, formatage et tests sans jugement, et reviewbot, qui rend la revue qualitative, chacun dans un contexte neuf ; le développeur lance l'un ou l'autre à la main avec le même résultat, checkbot avant le code (état propre) ou après (build, lint, formatage, tests).
- AC-AGENTLEVELS-6 : Given les cas limites, When ils sont rejoués, Then `rbc:codeman` tapé par habitude est un agent inconnu, sans alias ; les documents de `features/` et les fixtures Go de `bulker` sont inchangés ; un *bot demandé par un agent dont les `tools` ne comprennent pas Agent est rendu à l'appelant comme appel à lancer, jamais exécuté dans le contexte de l'agent qui a écrit.
- AC-AGENTLEVELS-7 : Given codebot ou donebot sans l'outil Agent qui veulent une vérification, When ils terminent, Then ils rendent l'appel `rbc:checkbot` à leur appelant : le boss pour codebot, `storyman done` pour donebot, qui lance checkbot comme agent au lieu de charger le skill `checker` ; le boss ne lance jamais donebot.

## Boundaries

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: the packages of the plugin. No loop.

  package `agents`  [modified]
      │ read
      ├───────────────→ package `skills`  [modified]
      │ read
      └───────────────→ package `references`  [modified]
```

### library API of package `agents` — modified

```ts
type Level = 'boss' | 'man' | 'bot'          // read from the name suffix
type Agent = { name: string; level: Level; tools: string[]; body: string }
// renamed: codeman -> codebot, doneman -> donebot, reviewman -> reviewbot, wkman -> wkbot
// new: checkbot; archiman unchanged here, removed by story drop-archiman
// boss tools: Agent(rbc:storyman, …, rbc:codebot, rbc:checkbot), never rbc:donebot; storyman tools: Agent(rbc:donebot, rbc:checkbot); reviewbot leaves delivery (tdd-review-loop)
// tddman tools include Agent: launches rbc:checkbot (static) and rbc:reviewbot (qualitative)
```

### library API of package `skills` — modified

```ts
// checker: removed, replaced by agent checkbot
// compound-routine: agents listed by level; glossary defines boss, *man, *bot
```

### library API of package `references` — modified

```ts
// references/boss/delivery.md: no rbc:reviewman left; reviewbot's removal from delivery belongs to tdd-review-loop
```

## Décisions

- 2026-11-30 — checkbot seul sur une tâche fix, reviewbot reste sur les tâches story. Pourquoi : une entrée fix n'a pas d'AC propre contre lequel juger la conformité ; tdd-review-loop pourra élargir (OQ-AGENTLEVELS-4).

## Documentation updates

- modifié la section Agents de `skills/compound-routine/SKILL.md` — agents listés par niveau, `wk` appelle wkbot
- modifié `skills/compound-routine/references/ubiquitous-language.md` — boss, *man, *bot et leur critère
- modifié `README.md` — agents par niveau, checkbot à la place de `checker`
- modifié `rb-compound.archi.md` — noms d'agents, package `checker` retiré

## Dependencies

- Dep 1 : renommage sans autre branche ouverte pendant l'implémentation, levée
- Dep 2 : tdd-review-loop attend cette story
- Dep 3 : reprises de Nicolas après fusion, hors dépôt : réinstaller le plugin, mettre à jour ses réglages et ses `CLAUDE.md` qui citent les anciens noms

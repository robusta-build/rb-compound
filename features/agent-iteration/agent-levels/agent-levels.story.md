---
lastUpdate: '2026-11-30'
feature: agent-levels
infix: AGENTLEVELS
status: ACTIVE
reintegration: '2026-11-30'
---
# Story : Trois niveaux d'agents lisibles à leur nom, boss, *man et *bot

## Story

En tant que Nicolas, je veux que le niveau de chaque agent Compound se lise à son nom, afin de savoir lequel j'appelle moi-même et lequel tourne seulement sous un autre, dans un contexte neuf.

## Contexte & objectif

Aujourd'hui `codeman`, `doneman`, `reviewman` portent le suffixe des agents que le développeur appelle, alors qu'ils sont presque toujours lancés par un autre agent. Le skill `checker` se charge dans le contexte de l'agent qui vient d'écrire le code : celui qui écrit est aussi celui qui vérifie.

Trois niveaux :

- boss : le premier niveau, il lance tout le pipeline.
- *man : ce que le développeur appelle lui-même quand il n'appelle pas le boss.
- *bot : lancé dans la routine par un *man ou par le boss, toujours dans un contexte neuf ; le développeur peut l'appeler à la main quand il veut.

Critère d'un *bot : la routine le lance sans que le développeur l'appelle, et son travail exige un contexte neuf. Un sous-agent dont les `tools` comprennent Agent lance un agent : le rejeu du 2026-11-30 montre le boss, lui-même sous-agent, lancer epicman, storyman et bsman. Comme pour le préfixe `rbc`, aucun ancien nom n'est relu : pas d'alias, il faudrait le garder partout. `features/` reste tel qu'écrit, comme dans rbc-prefix.

## Niveau de chaque agent

- boss : boss.
- *man : bsman, bulkman, designman, docman, epicman, fixman, storyman, tddman, huit en tout. Tous sont appelés seuls par le développeur ; docman l'est aussi par `storyman submit`, fixman par le boss. archiman, qui reste ici, fait le neuvième jusqu'à `drop-archiman`.
- *bot : codebot (ex-codeman), donebot (ex-doneman), reviewbot (ex-reviewman), checkbot (nouveau, ex-skill `checker`), wkbot (ex-wkman, renommé ici : son corps est renommé, non simplifié).
- lanceurs : le boss lance codebot et checkbot ; tddman lance checkbot et reviewbot ; `storyman done` lance donebot et checkbot. Le boss ne lance jamais donebot ni `storyman done` : done est à l'utilisateur, après la QA.
- supprimé : archiman, dans une story à part, `drop-archiman` ; ici il reste tel quel. Archiman parti, personne ne tient plus les fichiers `*.archi.md`.

checkbot et reviewbot sont deux bots distincts, tous deux lancés par tddman dans la routine :

- checkbot : le statique, build, lint, formatage et tests, sans jugement. Il remplace le skill `checker`, qui disparaît : son corps devient `agents/checkbot.md`.
- reviewbot : la revue qualitative, ex-reviewman ; il ne tourne plus à la livraison (story tdd-review-loop).

## Acceptance Criteria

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

## Documentation updates

- change la section Agents de `skills/compound-routine/SKILL.md` — les agents listés par niveau, la routine cite codebot, donebot, checkbot, et `wk` appelle wkbot
- change `skills/compound-routine/references/ubiquitous-language.md` — définir boss, *man, *bot et leur critère
- change `README.md` — la liste des agents et leurs niveaux, checkbot à la place de `checker`
- change `rb-compound.archi.md` — les noms d'agents et de skills

## Dependencies

- Dep 1 : le renommage touche les fichiers de tous les agents ; aucune autre branche ouverte pendant l'implémentation, comme pour rbc-prefix.
- Dep 2 : la story tdd-review-loop, qui fait lancer checkbot et reviewbot par tddman, attend celle-ci.
- Dep 3 : reprises de Nicolas après fusion, hors dépôt : réinstaller le plugin, mettre à jour ses réglages et ses `CLAUDE.md` qui citent les anciens noms.

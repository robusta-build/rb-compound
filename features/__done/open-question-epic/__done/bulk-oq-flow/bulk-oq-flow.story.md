---
lastUpdate: '2026-10-31'
feature: bulk-oq-flow
infix: BULKFLOW
status: DONE
statusDate: '2026-10-31'
commit: 'c976675'
branch: 'main'
---
# Story : les verbes Compound — `update` pour itérer, `submit` pour clôturer, bulk à deux verbes, sans READY ni doneman


## Story

**En tant que** mainteneur Compound, **je veux** une seule grammaire de verbes pour les agents, des statuts qui disent ce qu'ils veulent dire, un bulk à deux verbes et une commande qui intègre mes réponses dans toutes les stories d'un batch, **afin de** savoir quoi lancer sans relire les agents, et d'avancer sans relancer storyman story par story.

## Contexte & objectif

Le vocabulaire avait dérivé (`refine` et `update` synonymes, `bulker refresh` jamais lancé, `storyman ready` inutile, doneman appelé à la main, LANDED lu « mergé »). La story pose une grammaire, `<agent> <cible>` crée et `<agent> update <cible>` itère, l'échelle ACTIVE → SUBMITTED → DONE, et la boucle des réponses en trois commandes : `bulkman <epic>`, `bulkman resolve <epic>`, `storyman update <epic> [Bn]`.

## Livré

### Requirements

- R-BULKFLOW-01: `bulker <target>` rassemble exactement comme `bulker refresh <target>` aujourd'hui ; `refresh` reste parsé comme alias caché ; `resolve` et `refresh` sont les seuls mots réservés en première position.
- R-BULKFLOW-02: `bulker` sans argument positionnel, `bulker resolve` sans cible et deux cibles sortent en exit 1 avec `USAGE` sur stderr ; `USAGE` ne cite plus `refresh`.
- R-BULKFLOW-03: avec un bulk lisible, `runResolve` recopie par `planResolve`, puis planifie le bulk par `planRefresh` sur les sources recopiées reparsées et le bulk chargé au début du run ; les éditions des sources puis celle du bulk partent dans un seul `applyEdits`.
- R-BULKFLOW-04: le rebâtissage est calculé avant toute écriture ; tout refus de resolve, rebâtissage compris, sort en exit 3 sans écrire ni source ni bulk.
- R-BULKFLOW-05: sans bulk sur disque, `runResolve` rassemble comme `runRefresh`, garde `phase: "resolve"` et le dit dans `warnings`.
- R-BULKFLOW-06: un second resolve sur des sources inchangées n'écrit rien et rend `bulk.action: "unchanged"`.
- R-BULKFLOW-07: le rapport de resolve prend `bulk.action` et `pending` au rebâtissage, `applied`, `skipped` et `followUps` à la recopie, et ajoute à `warnings` celles que le rassemblement émet ; la forme `--json` ne change pas.
- R-BULKFLOW-08: aucun texte lu par un humain ne dit `refresh` : en-tête de prose, raison `drift`, avertissement de resolve sans bulk, aux textes du §CLI API.
- R-BULKFLOW-09: `followUps` nomme `storyman update <feature>` pour une story et `storyman update <feature> avec brainstorm` pour un brainstorm ; design et epic inchangés.
- R-BULKFLOW-10: les tests dont cette story change le contrat sont réécrits : ceux de `test/resolve.spec.ts` qui affirment que resolve ne touche pas le bulk (R-BULKRESOLVE-01, « no bulk » de la surface d'écriture, « keeps the bulk when its last entry is copied ») et le resolve sans bulk, ceux de `test/cli.spec.ts` sur la commande absente ou inconnue, et les chaînes `storyman refine` de `followUps`.
- R-BULKFLOW-21: `agents/bulkman.md` (description, §Run it) donne deux invocations, `bulkman <epic>` et `bulkman resolve <epic>`, et lance `bulker <target>` pour la première ; `bulkman refresh` reste un alias caché.
- R-BULKFLOW-22: le compte-rendu de resolve ajoute aux lignes par document la ligne d'epic d'AC-BULKFLOW-3, calculée depuis `applied[].source` et la présence d'un `*.epic.md` dans le dossier cible.
- R-BULKFLOW-23: `agents/bulkman.md` §Read the report back renvoie un refus `drift` à `bulkman <epic>` puis à une relecture, et ne dit plus « the next refresh re-syncs ».
- R-BULKFLOW-41: `agents/storyman.md` (description, §Les quatre modes, §Contrat d'entrée) porte les invocations du §invocation of agent `storyman`, `refine` en alias caché et le refus de `ready`.
- R-BULKFLOW-42: `update <epic> [Bn]` choisit les stories ACTIVE ou READY du dossier de l'epic (`__done/` et `__future/` exclus), restreintes aux liens de « Batch Bn » de À faire si Bn est donné, qui portent une Resolution remplie, que nomme une Resolution remplie de l'epic, ou, avec `avec brainstorms`, dont le brainstorm en porte une.
- R-BULKFLOW-43: une Resolution d'epic nomme une story quand son slug de feature apparaît dans la question, la Proposition ou la Resolution de l'entrée ; elle est déjà intégrée quand la story porte `Réf : <clé>`, une simple mention de la clé ailleurs ne compte pas.
- R-BULKFLOW-44: une story SUBMITTED, LANDED ou DONE, ou listée dans le batch hors du dossier de l'epic, n'est pas lancée et le compte-rendu la nomme, avec `storyman update <feature>` quand elle porte une réponse.
- R-BULKFLOW-45: `update <epic>` lance un Task par story candidate, en parallèle, au contrat Task du §Boundaries ; un Task en échec est rapporté et n'arrête pas les autres ; il n'écrit ni l'epic ni un design et n'appelle ni epicman ni designman.
- R-BULKFLOW-46: en intégration seule, update écrit chaque décision dans le corps, retire l'entrée, corrige l'AC ou la Boundary que la décision rend faux, ne reformule rien d'autre, passe READY à ACTIVE, et termine une décision venue de l'epic par `Réf : <clé>`.
- R-BULKFLOW-47: une réponse de brainstorm intégrée quitte le brainstorm, que l'update vienne de l'epic ou de la main ; lancé à la main sans `avec brainstorm`, update ne l'intègre pas et le compte-rendu nomme l'entrée et `storyman update <feature> avec brainstorm`.
- R-BULKFLOW-48: le compte-rendu d'`update <epic>` suit la forme du §Boundaries : par story, intégrées, en attente, non lancée et pourquoi, `designman update <feature>` quand le design porte une Resolution remplie ou qu'une réponse intégrée change un AC ou une Boundary d'une story au design APPROVED ; puis `epicman update <epic>` quand l'epic porte une Resolution remplie.
- R-BULKFLOW-49: `update <epic>` lit le bulk pour un seul usage, dire `bulkman resolve <epic>` quand une réponse y est remplie et vide dans sa source ; le bulk n'est jamais une entrée d'intégration.
- R-BULKFLOW-50: les règles d'or 2 et 4 et §Sortie de `agents/storyman.md` portent les appels et les écritures du §invocation of agent `storyman`.
- R-BULKFLOW-61: `submit <feature>` garde les cinq étapes de land, dans l'ordre et avec leurs propriétaires ; l'étape 3 écrit `**Status :** SUBMITTED (AAAA-MM-JJ, commit abc1234)` et rend « already done » sur une story SUBMITTED ou LANDED ; l'étape 5 propose seulement `storyman done <feature>` une fois mergée ; ni push ni MR.
- R-BULKFLOW-62: `templates/story.template.md` remplace sa section et son statut LANDED par SUBMITTED, et « survit au land » par « survit au submit ».
- R-BULKFLOW-63: `done <feature>` accepte SUBMITTED ou LANDED, garde ses trois contrôles (le commit du statut SUBMITTED ou LANDED sur la branche d'intégration), écrit DONE puis lance `doneman <feature>` par Task ; sur une story DONE hors de `__done/`, il ne lance que doneman ; un refus de doneman laisse DONE écrit et storyman en donne la raison.
- R-BULKFLOW-64: tous les modes lisent LANDED comme SUBMITTED et READY comme ACTIVE ; aucun n'écrit LANDED ni READY ; un LANDED ne change qu'à sa prochaine transition.
- R-BULKFLOW-81: `agents/doneman.md` (description, §Invocation, §1) accepte SUBMITTED, LANDED ou DONE et se dit appelé par `storyman done` ; son filet de sécurité roadmap nomme `storyman submit`.
- R-BULKFLOW-82: `agents/epicman.md` retire le mode ready (refus sans écriture), fait passer `done` sur les stories SUBMITTED et LANDED, lit « non SUBMITTED » dans sa règle transverse, renomme §Contrat avec storyman land en submit, et sa règle 3 fait entrer en Fait les stories SUBMITTED.
- R-BULKFLOW-83: `skills/roadmap/SKILL.md` lit livré comme story SUBMITTED ou LANDED et donne le retrait à `storyman submit`.
- R-BULKFLOW-84: `agents/boss.md` lance `storyman submit` en Phase 7, accepte `until submit` et `until land`, traite une story SUBMITTED, LANDED ou DONE comme n'ayant rien à faire, et lance `storyman update` partout où il lançait `storyman refine`.
- R-BULKFLOW-85: `agents/docman.md` §check couvre les stories SUBMITTED et LANDED.
- R-BULKFLOW-86: AC-BULKFLOW-1 se vérifie au submit par un grep des formes de commande bannies sur son périmètre ; chaque occurrence restante est une déclaration d'alias caché (`agents/storyman.md`, `agents/bulkman.md`, le parse de `src/cli.ts`), un appel d'agent à agent, ou un identifiant de code.

### Acceptance Criteria

- AC-BULKFLOW-1 : Given une commande à lancer ensuite, When un agent, une skill, la doc ou `bulker` me la propose, Then elle suit la grammaire de §Verbes et statuts et ne nomme jamais `refresh`, `storyman refine`, `storyman land`, `storyman ready`, `epicman ready`, `storyman fix` ni `doneman` ; chaque occurrence restante est la déclaration d'un alias caché ou le nom d'un agent appelé par un autre, jamais une commande proposée à l'humain ; une correction se propose par `fixman` ; l'échelle de statuts d'une story est ACTIVE → SUBMITTED → DONE. Périmètre : `agents/`, `skills/`, `templates/`, `README.md`, `CLAUDE.md`, `ubiquitous-language.md`, `code/bulker/` (README, aide, messages, `followUps`). Sous `features/`, les documents SUBMITTED, LANDED et DONE restent de l'historique ; les autres passent par leur propriétaire.
- AC-BULKFLOW-2 : Given un bulk à moitié arbitré, et une story qui a reçu une nouvelle question depuis, When je lance `bulkman resolve <epic>`, Then mes réponses sont recopiées dans leurs documents et le bulk qui en sort contient la nouvelle question, sans relancer `bulkman <epic>` ; un second resolve n'écrit rien, ni source ni bulk.
- AC-BULKFLOW-3 : Given un resolve qui a recopié des réponses, When bulkman rend son compte-rendu, Then il ajoute aux lignes par document `storyman update <epic>` si seules des stories de l'epic ont reçu une réponse, `storyman update <epic> avec brainstorms` dès qu'un brainstorm en a reçu une, stories répondues ou non, rien pour des designs seuls ; sur un dossier de feature sans epic, seulement les lignes par document.
- AC-BULKFLOW-5 : Given trois stories ACTIVE de l'epic qui portent des Resolutions remplies, dont une seule dans le batch B2, When je lance `storyman update <epic> B2`, Then seule la story de B2 est mise à jour ; sans B2, les trois le sont ; le compte-rendu donne, par story, les entrées intégrées et celles restées en attente ; l'epic n'est pas écrite et epicman n'est pas lancé.
- AC-BULKFLOW-6 : Given une story dont seul le brainstorm porte une Resolution remplie, When je lance `storyman update <epic> avec brainstorms`, Then la décision est écrite dans le corps de la story et l'entrée quitte le brainstorm ; un second passage ne relance pas la story ; sans « avec brainstorms », elle n'est pas lancée.
- AC-BULKFLOW-8 : Given une story ACTIVE dont le design est APPROVED, When je la mène jusqu'au merge sur la branche d'intégration, Then `nxt` la propose prête à coder sans statut intermédiaire ; `storyman submit` la passe SUBMITTED et propose le commit de clôture, sans pousser ni ouvrir de MR ; `storyman done` la passe DONE et la range dans `__done/` sans que j'appelle doneman.
- AC-BULKFLOW-7 : Given les cas limites métier, When on les rejoue, Then :
  - une story encore READY est traitée comme ACTIVE, et son prochain update écrit ACTIVE ; `storyman ready` ou `epicman ready` lancé par habitude n'écrit rien et dit que READY n'existe plus ; `storyman land` lancé par habitude fait un submit ;
  - une story déjà LANDED n'est pas réécrite et se lit SUBMITTED : nxt propose `storyman done`, `storyman done` et doneman l'acceptent, `storyman submit` rend « already done » ;
  - une story SUBMITTED, LANDED ou DONE, ou listée dans le batch hors du dossier de l'epic (bulk-resolve-copy en B1), n'est pas lancée par `update <epic>` et le compte-rendu la nomme ; si elle porte une réponse, il propose `storyman update <feature>` à la main, qui la rouvre en ACTIVE quand la réponse change son périmètre ;
  - une Resolution remplie de l'epic qui nomme une story lui est passée et la relance même sans réponse propre ; la story l'intègre comme une des siennes, en citant la clé de l'epic ; tant qu'`epicman update <epic>` n'a pas tourné, un second `update <epic>` ne la relance pas pour cette entrée et le compte-rendu la dit déjà intégrée ;
  - un `storyman update <feature>` lancé à la main sans `avec brainstorm` n'intègre pas la réponse du brainstorm, et le compte-rendu nomme l'entrée et la commande qui l'intégrerait ;
  - ni un design doc ni l'epic ne sont écrits : le compte-rendu propose `designman update <feature>` quand le design porte une Resolution remplie ou qu'une réponse intégrée change un AC ou une Boundary d'une story au design APPROVED, et `epicman update <epic>` quand l'epic porte une Resolution remplie ;
  - un batch inconnu n'écrit rien et le dit ; un batch « bloqué par » une story non livrée est intégré, le blocage porte sur le code, pas sur les réponses ;
  - des réponses remplies dans le bulk mais pas encore recopiées ne sont pas intégrées, et le compte-rendu dit de lancer `bulkman resolve <epic>` d'abord ;
  - un update en échec n'arrête pas les autres ;
  - un resolve sans bulk sur disque ne recopie rien, rassemble le bulk depuis les sources et le dit ;
  - un resolve refusé parce qu'une question a changé dans sa source n'écrit rien, ni source ni bulk, et renvoie à `bulkman <epic>`, qui garde la réponse, puis à une relecture de la question ;
  - une feature que doneman refuse d'archiver reste en place avec DONE écrit, et storyman donne la raison ; relancé une fois la raison levée, `storyman done` ne refait que l'archivage.

## Boundaries

```
  Arrow = depends on, labelled by how: Task call, CLI run, skill load.
  Drawn per agent mode, so no loop: storyman update <epic> launches
  storyman update <feature>, which launches nothing.

  agent `storyman` update <epic> [new]    agent `bulkman` [modified]
      │                                       │
      │ Task                                  │ CLI
      ↓                                       ↓
  agent `storyman` update <feature>       app `bulker` 0.3.0 [modified]
  [modified: was refine]

  agent `storyman` submit                 agent `storyman` done [modified]
  [modified: was land]                        │
      │                                       │ Task
      │ load                                  ↓
      ↓                                   agent `doneman` [modified]
  skill `roadmap` [modified]

  agent `epicman` [modified]

  integrators: storyman, designman, epicman
      │ load
      ↓
  skill `bulk` [modified]
```

### CLI API of app `bulker` — modified

```
bulker <target> [--json] [--dry-run]           # gather; refresh stays a hidden alias
bulker resolve <target> [--json] [--dry-run]   # copy, then rebuild the bulk
```

- Codes de sortie 0 à 4 inchangés ; un exit 3 n'écrit rien, bulk compris. Rapport `--json` version 2, forme inchangée.
- `followUps` nomme `storyman update <feature>` (story) et `storyman update <feature> avec brainstorm` (brainstorm).

### invocation of agent `bulkman` — modified

```
bulkman <epic>          # gather pending entries into <epic>.bulk.md
bulkman resolve <epic>  # copy filled Resolutions, then resync the bulk
```

### invocation of agent `storyman` — modified

```
storyman <texte | chemin | feature>                                   # create; on an existing story, same as update
storyman update <feature | chemin> [avec brainstorm] [: événement]    # iterate on one story
storyman update <epic> [Bn] [avec brainstorms]                        # one integration-only update per story
storyman submit <feature>                                             # closing sequence, Status SUBMITTED
storyman done <feature>                                               # Definition of Done, then doneman archives
```

- Alias cachés `refine` → `update`, `land` → `submit` ; `ready` n'écrit rien. LANDED se lit SUBMITTED, READY se lit ACTIVE.

### invocation of agents `epicman` and `doneman`, skill `roadmap` — modified

- `epicman ready` n'écrit rien ; `epicman done` passe à DONE les stories SUBMITTED et LANDED.
- doneman est appelé par `storyman done` et accepte SUBMITTED, LANDED ou DONE.
- roadmap : livré se lit story SUBMITTED ou LANDED ; `storyman submit` possède le retrait.

## Décisions

- 2026-10-31 — bulk-resolve-copy possède la règle de retrait des entrées recopiées, dans `planRefresh` seul ; `runResolve` rebâtit le bulk dans le même run en appelant `planRefresh` sur les sources recopiées. Pourquoi : une seule règle de retrait, et la composition se fait sans recoder quand bulk-resolve-copy livre (Gap-BULKFLOW-6, lgtm boss).
- 2026-10-31 — B2 livré avant bulk-resolve-copy, sur instruction de l'opérateur. En attendant, un resolve garde dans le bulk rebâti les entrées recopiées, Resolution remplie, et le test de composition d'AC-BULKRESOLVE-5 est un `it.todo` dans `code/bulker/test/resolve.spec.ts`. Pourquoi : les deux stories composent sur `planRefresh`.
- 2026-10-31 — Une entrée d'epic n'est « déjà intégrée » dans une story que si celle-ci porte `Réf : <clé>` ; `resolve` et `refresh` sont les seuls mots réservés en tête de `bulker` ; storyman sans Task rend les appels à lancer au lieu d'écrire. Pourquoi : choix du design, approuvé par boss.
- 2026-10-31 — `CLAUDE.md` n'est écrit par aucun agent : sa part du plan de doc est un hand-off à l'humain (design §CLAUDE.md hand-off). Pourquoi : c'est le fichier d'instructions de l'humain.

## Documentation updates

- changed the description, Run it and follow-ups of `agents/bulkman.md`
- changed Responsibilities, Integration rules, Entry identity and Lifecycle in `skills/bulk/SKILL.md`
- changed the Commands, Flags, Exit codes and « What you can rely on » sections of `code/bulker/README.md`
- changed the description, §Les quatre modes, rules 2 and 4, §Contrat d'entrée, §Sortie and §Template of `agents/storyman.md`
- changed the LANDED section into SUBMITTED in `templates/story.template.md`
- changed the description, the modes and §Contrat avec storyman submit of `agents/epicman.md`
- changed the description, §Invocation and §1 of `agents/doneman.md`, and the closing checklist of `skills/commit/SKILL.md`
- changed §Propriété du statut and §Identifiants in `agents/designman.md`
- changed `storyman update` and the reopened-story example of `agents/bsman.md`
- changed the descriptions of `agents/docman.md` and `agents/archiman.md`, and §What you never write and §check of docman
- changed Phase 7, the stops and the state rules of `agents/boss.md`
- changed `storyman refine` into `storyman update` in `agents/boss.md`, `agents/fixman.md` and `skills/brainstorm/SKILL.md`
- changed `storyman land` into `storyman submit` in `agents/tddman.md`, `agents/codeman.md`, `skills/code-comments/SKILL.md` and `skills/open-question/SKILL.md`
- changed the Lifecycle paragraph of `skills/open-question/SKILL.md`
- changed the Delivered signal and the removal owner in `skills/roadmap/SKILL.md`
- changed the story states, the ready verbs, every `storyman land` and the `bulker` paragraph of `README.md`
- created `code/bulker/bulker.archi.md` and aligned the package header of `code/bulker/src/index.ts` (archiman)
- replaced the `land`, `ready, done` and `refine, fix` entries of States and locations in `ubiquitous-language.md` with a `## Workflow verbs` section (epicman)
- change the Code Routine (intro, steps 3, 4, 5b, 7, 8, 8b, 9), the bulkman line, the Fix cycle paragraph and §nxt behavior of `CLAUDE.md` — hand-off to the human, lines listed in the design's §CLAUDE.md hand-off

## Dependencies

- Dep 1: bulk-resolve-copy SUBMITTED. Elle pose dans `planRefresh` la règle de retrait des entrées recopiées et la fin du marquage CONFLICT ; « le bulk ne montre que les questions en attente » sur le chemin de resolve, et le test de composition encore en `it.todo`, n'en tiennent qu'avec elle. Son `designman update` retire R-BULKRESOLVE-01, contredit par R-BULKFLOW-03.
- Dep 2: OQ-OPENQUESTION-2 de l'epic, pour `epicman done` seul. Retiré, il s'ajoute au périmètre (agent, `CLAUDE.md` §nxt et 8b, README, glossaire) et `designman update bulk-oq-flow` retire R-BULKFLOW-82 côté done.

---
lastUpdate: '2026-10-31'
feature: bulk-oq-flow
infix: BULKFLOW
status: IMPLEMENTED
statusDate: '2026-10-31'
commit: 'c976675'
sources: '[story](bulk-oq-flow.story.md), [brainstorm](bulk-oq-flow.brainstorm.md), [epic](../../open-question.epic.md), [bulk-resolve-copy story](../../../bulk-resolve-copy/bulk-resolve-copy.story.md) (Dep 1)'
---
# Design: Compound verbs — `update` to iterate, `submit` to close, a two-verb bulk


## Goal

Deux livrables. Dans `code/bulker/`, `bulker <target>` sans verbe rassemble et `bulker resolve` rebâtit le bulk dans le même run, en appelant `planRefresh` sur les sources recopiées : une phase d'écriture, aucune règle de retrait propre. Dans `agents/` et `skills/`, les fichiers qui portent le comportement des agents reçoivent la grammaire : `storyman update` (dont `update <epic> [Bn]`), `submit`, `done` qui appelle doneman, READY retiré, LANDED lu comme SUBMITTED. Le pourquoi est dans la [story](bulk-oq-flow.story.md).

Le code `bulker` est pour tddman, les fichiers d'agents et de skills pour codeman. Le reste du vocabulaire (README, skills citant un verbe, glossaire) suit le plan Documentation updates de la story, exécuté par docman au submit.

## Boundaries

```
  Arrow = depends on, labelled by how: Task call, CLI run, skill load.
  Drawn per agent mode, so no loop: storyman update <epic> launches
  storyman update <feature>, which launches nothing.

  agent `storyman` update <epic> [new]    agent `bulkman` [modified]
      │                                       │
      │ Task                                  │ CLI
      ↓                                       ↓
  agent `storyman` update <feature>       app `bulker` [modified]
  [modified: was refine]

  agent `storyman` submit                 agent `storyman` done [modified]
  [modified: was land]                        │
      │                                       │ Task
      │ load                                  ↓
      ↓                                   agent `doneman` [modified]
  skill `roadmap` [modified]

  agent `epicman` [modified]
```

### CLI API of app `bulker` — modified

```
bulker <target> [--json] [--dry-run]           # gather into <epic>.bulk.md
bulker resolve <target> [--json] [--dry-run]   # copy filled Resolutions, then rebuild the bulk
bulker --help | --version
```

- `refresh` reste un alias caché : `bulker refresh <target>` vaut `bulker <target>`. Absent de `USAGE`, du README et de tout message.
- Mots réservés en première position : `resolve` et `refresh`, rien d'autre. Tout autre premier argument positionnel est la cible.
- Codes de sortie 0 à 4 inchangés. `bulker` sans argument, `bulker resolve` sans cible et deux cibles sont des erreurs d'usage, exit 1.
- Stdout `--json` : `Report` version 2, forme inchangée, `phase: "refresh"` pour le rassemblement. Pour resolve, `bulk.action` et `pending` décrivent le bulk resynchronisé ; `applied`, `skipped`, `followUps` décrivent la recopie.
- Stdout prose : l'en-tête nomme l'invocation, `bulker — <target>` ou `bulker resolve — <target>`.

Le run de resolve :

```
  load sources + bulk ──→ no bulk on disk ──→ gather, phase 'resolve'
        │
        ↓
  planResolve(bulk, sources)                   refusal: exit 3, no write
        │ source edits
        ↓
  re-parse each edited source text  ──→  post-copy sources
        │
        ↓
  planRefresh(post-copy sources, loaded bulk)  drop rule: bulk-resolve-copy
        │ bulk edit: write | delete | none
        ↓
  applyEdits([...source edits, bulk edit])     one write phase
```

Garanties :

- Le rebâtissage est calculé avant toute écriture. Un échec, quel qu'il soit (preflight, bulk illisible, document recopié qui ne se reparse pas), sort en exit 3 sans rien écrire, bulk compris.
- Exit 4 : les sources sont écrites avant le bulk, la liste des fichiers déjà remplacés reste dans `warnings`. Un second resolve répare : recopies `already-copied`, bulk rebâti.
- Un second resolve sur des sources inchangées n'écrit rien : aucune source, `bulk.action: "unchanged"` (règle de R-BULKER-43).
- `--dry-run` calcule les deux plans et rend l'action que le bulk aurait reçue.

Messages lus par un humain :

- drift : `question no longer matches its source — run \`bulker <target>\`, then re-read the question`.
- resolve sans bulk : `no bulk at <path> — nothing to resolve, gathered from the sources`.
- `followUps`, une ligne par document écrit, kind par kind :
  - story → `storyman update <feature> — <n> entries resolved in <path>`
  - brainstorm → `storyman update <feature> avec brainstorm — <n> entries resolved in <path>`, l'ancien suffixe « integrated only if you ask… » disparaît : la commande le dit
  - design → `designman update <feature> — …`, epic → `epicman update <epic> — …`, inchangés

### library API of module `bulker` — modified

Client code : `src/cli.ts` et les suites Vitest, à travers `src/index.ts`. Aucun type ne change ; seuls les contrats de trois fonctions bougent.

```ts
type Report, RunDeps, ResolvePlan, RefreshPlan   // unchanged

/** Copies, then rebuilds the bulk from the post-copy sources. No bulk on disk: gathers, phase 'resolve'. */
declare function runResolve(input: string, deps: RunDeps): Promise<Report>

/** A first positional other than `resolve` or `refresh` is the target, command 'refresh'. */
declare function parseArgv(argv: string[]): Parsed

/** Signature unchanged; followUps name `storyman update` for story and brainstorm. */
declare function planResolve(bulk: Bulk, sources: SourceDoc[], options: ResolveOptions): Result<ResolvePlan, PreflightFailure>
```

`planRefresh`, `runRefresh` et le type `Phase` gardent leurs noms : ce sont des identifiants, pas des commandes proposées. Cette story n'ajoute aucune règle à `planRefresh` et n'en retire pas CONFLICT (Dep 1).

Client code, in `src/cli.ts` :

```ts
import { parseArgv, runRefresh, runResolve } from './index.js'

const parsed = parseArgv(['features/open-question-epic', '--json'])
// parsed.command === 'refresh', parsed.target === 'features/open-question-epic'
const report = parsed.command === 'resolve'
  ? await runResolve(parsed.target!, deps)
  : await runRefresh(parsed.target!, deps)
// after a resolve: report.bulk.action and report.pending describe the resynced bulk
```

### invocation of agent `bulkman` — modified

```
bulkman <epic>           # bulker <target>
bulkman resolve <epic>   # bulker resolve <target>
```

- `bulkman refresh <epic>` : alias caché du rassemblement.
- Compte-rendu de resolve : les `followUps` de bulker par document, puis une ligne d'epic selon AC-BULKFLOW-3. Le kind se lit au suffixe `.story.md` ou `.brainstorm.md` de `applied[].source` ; l'epic existe quand le dossier cible porte un `*.epic.md`. Une réponse d'epic ou de design seule n'ajoute pas de ligne d'epic.
- Refus `drift` : les clés nommées, renvoi à `bulkman <epic>` puis à une relecture de la question. Le compte-rendu dit si resolve a écrit, laissé ou supprimé le bulk.

### invocation of agent `storyman` — modified

```
storyman <texte | chemin | feature>                                   # create; on an existing story, same as update
storyman update <feature | chemin> [avec brainstorm] [: événement]    # iterate on one story
storyman update <epic> [Bn] [avec brainstorms]                        # one integration-only update per story
storyman submit <feature>                                             # closing sequence, Status SUBMITTED
storyman done <feature>                                               # Definition of Done, then doneman archives
```

- Mode epic : la cible est un dossier qui porte un `*.epic.md`, ou le chemin d'un `*.epic.md`. Toute autre cible est une story.
- Alias cachés : `refine` → `update`, `land` → `submit`. `ready` n'écrit rien et répond « READY n'existe plus : prête à coder = ACTIVE avec un design APPROVED ».
- Écritures : la story ; en update, le retrait d'une entrée intégrée du brainstorm ; en submit, l'item du `ROADMAP.md` et la ligne `**Status:**` du design doc.
- Appels d'agents : submit → docman, archiman, epicman ; done → doneman ; `update <epic>` → storyman. Aucun autre mode n'appelle d'agent.

Contrat Task entre `update <epic>` et `update <feature>` :

```
in:  storyman update <story path> — integration only [avec brainstorm] [epic entries: <key>, …]
out: integrated: <keys> | pending: <keys> | designman update: none | <feature> — <why>
```

Compte-rendu d'`update <epic>`, une ligne par story, forme :

```
storyman update open-question-epic B2 — 1 story launched
- bulk-oq-flow: integrated OQ-BULKFLOW-7, OQ-OPENQUESTION-2 (epic) — pending Gap-BULKFLOW-9 — designman update bulk-oq-flow
- bulk-resolve-copy: not launched, outside the epic folder — 1 answer: storyman update bulk-resolve-copy
epicman update open-question-epic — the epic carries 1 filled Resolution
```

Erreurs : batch inconnu → rien d'écrit, le compte-rendu le dit ; aucune story candidate → « rien à intégrer » ; réponses remplies dans le bulk et vides dans leur source → « lance `bulkman resolve <epic>` d'abord », aucun update lancé pour elles.

### invocation of agent `epicman` — modified

- `epicman ready <epic>` n'écrit rien et répond que READY n'existe plus.
- `epicman done <epic>` passe à DONE les stories SUBMITTED et LANDED (tant que Dep 2 le garde).
- `epicman <epic>` et `epicman update` inchangés ; update est appelé par `storyman submit`.

### invocation of agent `doneman` — modified

- Appelé par `storyman done`. Accepte une story SUBMITTED, LANDED ou DONE ; contrôles, déplacement et réécriture des chemins inchangés. Le scan `doneman` sans argument reste.

### skill `roadmap` — modified

- Livré : story SUBMITTED ou LANDED, dossier sous `__done/`, ou design IMPLEMENTED sans story. Le retrait d'un item livré appartient à `storyman submit`.

## Technical Constraints

- `code/bulker` : Node ≥ 20.11, TypeScript 5.7 en ESM (imports en `.js`), Vitest 2.1. Version de `@robusta/bulker` et `VERSION` de `src/cli.ts` : un mineur au-dessus de celle trouvée au début de l'implémentation (bulk-resolve-copy peut l'avoir déjà montée).
- Fidélité octet (R-BULKER-25) : le rebâtissage reparse le texte que l'écriture posera, donc `planRefresh` voit les octets du disque d'après, CRLF compris ; chemins relativisés par `relativiser`, séparateur `/` sur toutes les plateformes.
- `applyEdits` écrit fichier par fichier (temp puis rename) : l'atomicité est par fichier, pas par run, d'où l'ordre sources puis bulk et le contrat d'exit 4.
- Task : `update <epic>` et `done` reprennent le mécanisme de délégation de submit. Claude Code ne donne pas Task à un sous-agent ; quand storyman tourne sans Task, `update <epic>` n'écrit rien et rend la liste des `storyman update <story path> — integration only …` à lancer, `done` écrit DONE et rend l'appel `doneman <feature>` à lancer par l'agent appelant, jamais proposé à l'humain.
- Coût : un sous-agent par story lancée ; le mode intégration seule borne ce que chacun lit et écrit.

## Requirements

### CLI bulker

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

### Agent bulkman

- R-BULKFLOW-21: `agents/bulkman.md` (description, §Run it) donne deux invocations, `bulkman <epic>` et `bulkman resolve <epic>`, et lance `bulker <target>` pour la première ; `bulkman refresh` reste un alias caché.
- R-BULKFLOW-22: le compte-rendu de resolve ajoute aux lignes par document la ligne d'epic d'AC-BULKFLOW-3, calculée depuis `applied[].source` et la présence d'un `*.epic.md` dans le dossier cible.
- R-BULKFLOW-23: `agents/bulkman.md` §Read the report back renvoie un refus `drift` à `bulkman <epic>` puis à une relecture, et ne dit plus « the next refresh re-syncs ».

### storyman update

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

### storyman submit and done

- R-BULKFLOW-61: `submit <feature>` garde les cinq étapes de land, dans l'ordre et avec leurs propriétaires ; l'étape 3 écrit `**Status :** SUBMITTED (AAAA-MM-JJ, commit abc1234)` et rend « already done » sur une story SUBMITTED ou LANDED ; l'étape 5 propose seulement `storyman done <feature>` une fois mergée ; ni push ni MR.
- R-BULKFLOW-62: `templates/story.template.md` remplace sa section et son statut LANDED par SUBMITTED, et « survit au land » par « survit au submit ».
- R-BULKFLOW-63: `done <feature>` accepte SUBMITTED ou LANDED, garde ses trois contrôles (le commit du statut SUBMITTED ou LANDED sur la branche d'intégration), écrit DONE puis lance `doneman <feature>` par Task ; sur une story DONE hors de `__done/`, il ne lance que doneman ; un refus de doneman laisse DONE écrit et storyman en donne la raison.
- R-BULKFLOW-64: tous les modes lisent LANDED comme SUBMITTED et READY comme ACTIVE ; aucun n'écrit LANDED ni READY ; un LANDED ne change qu'à sa prochaine transition.

### Other agents and skills

- R-BULKFLOW-81: `agents/doneman.md` (description, §Invocation, §1) accepte SUBMITTED, LANDED ou DONE et se dit appelé par `storyman done` ; son filet de sécurité roadmap nomme `storyman submit`.
- R-BULKFLOW-82: `agents/epicman.md` retire le mode ready (refus sans écriture), fait passer `done` sur les stories SUBMITTED et LANDED, lit « non SUBMITTED » dans sa règle transverse, renomme §Contrat avec storyman land en submit, et sa règle 3 fait entrer en Fait les stories SUBMITTED.
- R-BULKFLOW-83: `skills/roadmap/SKILL.md` lit livré comme story SUBMITTED ou LANDED et donne le retrait à `storyman submit`.
- R-BULKFLOW-84: `agents/boss.md` lance `storyman submit` en Phase 7, accepte `until submit` et `until land`, traite une story SUBMITTED, LANDED ou DONE comme n'ayant rien à faire, et lance `storyman update` partout où il lançait `storyman refine`.
- R-BULKFLOW-85: `agents/docman.md` §check couvre les stories SUBMITTED et LANDED.
- R-BULKFLOW-86: AC-BULKFLOW-1 se vérifie au submit par un grep des formes de commande bannies sur son périmètre ; chaque occurrence restante est une déclaration d'alias caché (`agents/storyman.md`, `agents/bulkman.md`, le parse de `src/cli.ts`), un appel d'agent à agent, ou un identifiant de code.

## Acceptance Criteria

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

Edge cases to test:

- Une nouvelle question dans une story et une question changée dans une autre : exit 3, la nouvelle question n'entre pas dans le bulk, rien n'est écrit.
- Exit 4 sur l'écriture du bulk après les sources : le resolve suivant ne recopie rien et rebâtit le bulk.
- Un resolve qui ne recopie rien (toutes les entrées vides) rebâtit quand même le bulk et y fait entrer la nouvelle question.
- Une Resolution d'epic qui nomme deux stories relance les deux ; une story qui cite la clé seulement dans ses Dependencies, sans `Réf :`, est relancée.
- Une story au design APPROVED dont une réponse intégrée change un AC : `designman update <feature>` au compte-rendu, le design non écrit.

## CLAUDE.md hand-off

`CLAUDE.md` à la racine du repo est le fichier d'instructions de l'humain : aucun agent ne l'écrit dans cette story. À appliquer par l'humain avant le submit, la ligne `CLAUDE.md` du plan Documentation updates est alors déjà satisfaite. AC-BULKFLOW-1 et la partie `nxt` d'AC-BULKFLOW-8 en dépendent.

- Code Routine, intro : une story passe ACTIVE → SUBMITTED → DONE.
- Étape 3 : « Write or update the story with storyman ». Étape 4 : le brainstorm est suivi d'un `storyman update`.
- Étape 5b : supprimée.
- Étape 7 : `storyman submit` est le seul auteur d'IMPLEMENTED.
- Étape 8 : `storyman submit <my-feat>`, Status SUBMITTED ; push et MR restent à l'humain.
- Étape 8b : `storyman done <my-feat>` écrit DONE puis fait archiver par doneman ; plus d'appel humain à doneman ; `epicman done <epic>` selon Dep 2 ; puis `wk close`.
- Étape 9 : `storyman update` pour faire évoluer ; la mention `doneman <my-feat>` disparaît.
- Ligne bulkman : `bulkman <epic>` rassemble, `bulkman resolve <epic>` recopie et resynchronise, puis `storyman update <epic> [Bn]`.
- Fix cycle : « A correction that changes a contract is a `storyman update`, not a fix ».
- §nxt behavior : signal story `ACTIVE|SUBMITTED|LANDED` ; prête à coder = story ACTIVE au design APPROVED, sans `storyman ready` ; SUBMITTED ou LANDED pas encore DONE → `storyman done` une fois mergée.

## Dependencies

- Depends on: bulk-resolve-copy (Dep 1 de la story). Elle pose dans `planRefresh` la règle de retrait d'une entrée dont la source porte une Resolution remplie, retire CONFLICT du code et, par son `designman update`, R-BULKRESOLVE-01 que R-BULKFLOW-03 contredit jusque-là. Mêmes fichiers (`src/plan-resolve.ts`, `src/pipeline.ts`, `src/report.ts`) : elle merge d'abord.
  - Tiennent sans elle : R-BULKFLOW-01 à 10, AC-BULKFLOW-2 tel qu'écrit, AC-BULKFLOW-3, les puces resolve d'AC-BULKFLOW-7. Les tests affirment alors : la nouvelle question dans le bulk resynchronisé, les réponses dans leurs sources, un second resolve sans aucune écriture (sources et mtime du bulk inchangés), un drift sans écriture, un resolve sans bulk qui rassemble. Ils n'affirment rien sur la présence des entrées recopiées ni sur CONFLICT dans le bulk resynchronisé.
  - Ne tiennent qu'avec elle : la promesse du §Contexte de la story, « le bulk ne montre que les questions en attente », sur le chemin de resolve, donc AC-BULKFLOW-2 lu avec elle, et la moitié resolve d'AC-BULKRESOLVE-5 qui repose sur R-BULKFLOW-03. Le test de composition (entrées recopiées absentes du bulk resynchronisé, bulk supprimé quand resolve recopie la dernière entrée en attente) appartient à cette story et s'écrit sur un `planRefresh` qui porte la règle ; si le code démarre avant, il s'ajoute avant le submit de bulk-oq-flow.
- Depends on: OQ-OPENQUESTION-2 de l'epic (Dep 2), pour `epicman done` seul. Gardé, R-BULKFLOW-82 vaut, et une story qu'il passe à DONE attend un `storyman done <feature>` qui ne lance que doneman (R-BULKFLOW-63). Retiré, `designman update bulk-oq-flow` retire R-BULKFLOW-82 côté done.
- AC-BULKFLOW-1 ne tient qu'au submit : plan Documentation updates par docman, section Workflow verbs de `ubiquitous-language.md` par epicman, hand-off `CLAUDE.md` par l'humain.

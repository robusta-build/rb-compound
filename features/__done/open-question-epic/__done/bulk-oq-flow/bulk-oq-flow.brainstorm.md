---
lastUpdate: '2026-10-31'
infix: BULKFLOW
---
# Brainstorm : bulk-oq-flow — les verbes Compound, le bulk à deux verbes, `storyman update <epic>`

**Participants :** bsman (autonomous)
**Source :** [bulk-oq-flow.story.md](bulk-oq-flow.story.md), epic [open-question.epic.md](../../open-question.epic.md)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Décision (autonome):** for review.

Les clés de ce brainstorm commencent à 6 : l'epic cite OQ-BULKFLOW-4 et OQ-BULKFLOW-5, nés dans des documents antérieurs.

Pris comme acquis, non rediscutés : READY retiré, SUBMITTED remplace LANDED, `storyman submit` remplace `storyman land` (alias caché), anciens statuts lus et jamais réécrits, corrections par fixman ; la source fait autorité sur le bulk, une Resolution déjà remplie dans la source l'emporte, plus de marquage CONFLICT (`skills/bulk/SKILL.md` §Authority rule, entrée `bulk` de `ubiquitous-language.md`).

---

## Acceptance Criteria challenge

Verdict par AC :

- AC-BULKFLOW-1 : testable par un grep sur le périmètre, mais tel qu'écrit il échoue par construction. `agents/storyman.md` doit déclarer `refine` et `land` comme alias cachés, `code/bulker/src/cli.ts` doit parser `refresh`, la section Workflow verbs de l'UL nomme les alias, et `storyman done` nomme doneman qu'il appelle. Proposé à storyman : « chaque occurrence restante est la déclaration d'un alias caché, ou le nom d'un agent appelé par un autre ; aucune n'est une commande proposée à l'humain ». Le plan de Documentation updates oublie deux fichiers du périmètre : `agents/bsman.md` (`storyman refine`, l'exemple « a story reopened after READY ») et `agents/designman.md` l.55 (`storyman refine`, hors §Propriété du statut).
- AC-BULKFLOW-2 : testable (Vitest, `test/resolve.spec.ts`). Il ne tient qu'une fois bulk-resolve-copy livré : sans la règle de retrait d'AC-BULKRESOLVE-5 dans le rassemblement, le bulk resynchronisé garderait les entrées recopiées. Voir Gap-BULKFLOW-6.
- AC-BULKFLOW-3 : testable, insuffisant sur le cas mixte (story et brainstorm répondus dans le même resolve) : cas E2.
- AC-BULKFLOW-5 : testable par scénario. « en parallèle » n'est pas observable par l'humain ; proposé à storyman de le garder dans les Boundaries seulement.
- AC-BULKFLOW-6 : testable et suffisant.
- AC-BULKFLOW-7 : chaque puce est testable. Le Given « les cas limites métier » n'en est pas un, mais c'est la forme de la maison (AC-BULKRESOLVE-6) : accepté.
- AC-BULKFLOW-8 : testable, en langage métier.

Hors AC, à corriger dans la story :

- §Contexte : « Le bulk ne montre que les questions en attente et les conflits » contredit la décision du jour ; « et les conflits » disparaît.
- Dep 1 : R-BULKRESOLVE-01 ne tombe pas avec bulk-oq-flow. La story bulk-resolve-copy raffinée fait déjà écrire le bulk par resolve (AC-BULKRESOLVE-5) ; c'est son design qui retire le requirement. Voir Gap-BULKFLOW-6.

Cas limites métier manquants, proposés à storyman :

- E1 : Given une Resolution remplie de l'epic qui nomme une story, déjà intégrée par un premier `storyman update <epic>`, et `epicman update <epic>` pas encore lancé, When je relance `storyman update <epic>`, Then la story n'est pas relancée pour cette entrée et le compte-rendu la dit déjà intégrée. La story reconnaît l'entrée parce que la décision écrite dans son corps cite la clé de l'epic (« Réf : OQ-OPENQUESTION-2 »).
- E2 : Given un resolve qui a recopié des réponses dans une story et dans le brainstorm d'une autre, When bulkman rend son compte-rendu, Then il propose `storyman update <epic> avec brainstorms`. Une réponse de brainstorm suffit à proposer la forme longue ; l'humain choisit de la lancer.
- E3 : Given une story dont seul le brainstorm porte une Resolution remplie, When je lance `storyman update <feature>` à la main sans nommer le brainstorm, Then la réponse n'est pas intégrée et le compte-rendu nomme l'entrée et la commande qui l'intégrerait.
- E4 : Given une story SUBMITTED de l'epic qui a reçu une Resolution par resolve, When je lance `storyman update <epic>`, Then elle n'est pas lancée et le compte-rendu propose `storyman update <feature>` à la main, qui la rouvre en ACTIVE si la réponse change son périmètre.

---

## 1. Product Role

**Problème :** le vocabulaire des agents a dérivé et le LLM le recopie : il propose `bulker refresh`, `storyman ready`, `doneman` que personne ne lance.

**Décision (autonome):** bulk-oq-flow est la story de la grammaire des verbes Compound et de l'échelle de statuts ACTIVE → SUBMITTED → DONE, plus deux capacités : resolve qui resynchronise le bulk, et `storyman update <epic> [Bn]`. Elle n'est ni le tri des doutes (relevant-oq), ni le retrait des entrées recopiées ni la fin de CONFLICT (bulk-resolve-copy), ni une migration des documents livrés.

**Rationale :** chaque capacité retire un appel manuel ou un verbe ; ce qui change le contrat d'une entrée reste à bulk-resolve-copy.

---

## 2. Target Audience

**Décision (autonome):** deux publics. Nicolas, mainteneur Compound, qui lance les commandes ; et les agents LLM, qui lisent `agents/`, `skills/`, `CLAUDE.md` et le README de bulker, puis proposent la commande suivante. Le second est le vrai lecteur du vocabulaire : un verbe cité dans un document actif finit proposé.

**Rationale :** c'est le LLM qui a remis `bulker refresh` en circulation ; AC-BULKFLOW-1 vise ce lecteur-là.

---

## 3. Core Problem

**Problème :** trois coûts. Proposer un verbe mort ou ambigu (refine/update, land, ready) ; intégrer les réponses d'un batch demande un `storyman refine` par story ; resolve laisse un bulk périmé qu'il faut rafraîchir à la main.

**Décision (autonome):** le problème central est le nombre d'invocations entre « j'ai répondu dans le bulk » et « les stories sont à jour ». Cible : trois commandes, `bulkman <epic>`, `bulkman resolve <epic>`, `storyman update <epic> [Bn]`.

**Rationale :** la grammaire sert cette boucle ; sans elle, le compte-rendu de resolve proposerait encore un verbe mort.

---

## 4. Unique Value Proposition

**Options considérées :**
- Statu quo : un `storyman refine` par story, à la main.
- `epicman refine` qui délègue par Task : écarté le 2026-10-30, epicman écrirait par procuration dans des stories.
- `storyman update <epic> [Bn]` : storyman se lance lui-même par story.

**Décision (autonome):** `storyman update <epic> [Bn]`, en mode intégration seule : décision écrite, entrée retirée, AC ou Boundary rendu faux corrigé, rien d'autre reformulé.

**Rationale :** chaque story garde son seul auteur, et six stories intégrées d'un coup se relisent au diff.

---

## 5. Functional Scope

**Décision (autonome):**

- Dedans : grammaire et retraits (AC-1) ; `bulker <target>` sans verbe, `refresh` alias caché ; resolve qui rebâtit le bulk dans le même run, resolve sans bulk qui rassemble (AC-2) ; suivis du compte-rendu (AC-3) ; `storyman update <epic> [Bn] [avec brainstorms]` (AC-5, AC-6) ; submit, done qui appelle doneman, lecture de LANDED et READY (AC-7, AC-8).
- Dehors : la règle de retrait d'une entrée recopiée et la suppression de CONFLICT (bulk-resolve-copy, AC-BULKRESOLVE-5 et 6) ; le sort d'`epicman done` (Dep 2, OQ-OPENQUESTION-2 de l'epic) ; tout fan-out pour designman ou epicman ; le push et la MR ; la réécriture des documents SUBMITTED, LANDED, DONE.

Deux chemins pour la resynchronisation de resolve. Le chemin B est retenu : une seule règle de retrait, dans le rassemblement, que resolve réutilise.

```
  Path A: two removal rules                Path B: one rule (chosen)

  planResolve                              planResolve
    copy + drop copied entries               copy into source texts
    (bulk-resolve-copy)                        │
      │                                        ↓
      ↓                                    planRefresh on copied texts
  then bulk-oq-flow adds a re-gather         drops copied, adds new
    → two code paths, one thrown away          │
                                               ↓
                                           one write phase
```

**Rationale :** le chemin B livre AC-BULKRESOLVE-5 côté resolve et AC-BULKFLOW-2 avec le même code ; la répartition entre les deux designs est l'objet de Gap-BULKFLOW-6.

---

## 6. Core Features

### Feature: grammaire des verbes et retraits

**Capability :** une seule grammaire dans tout le périmètre ; `refine`, `land`, `refresh` acceptés comme alias cachés ; `ready` refusé avec un message ; aucun agent ne propose doneman ni `storyman fix`.

**Acceptance Criteria :** AC-BULKFLOW-1, AC-BULKFLOW-7 (puces 1 et 2)
- Proposé à storyman : l'exception des déclarations d'alias dans AC-1 (voir le challenge).

**Test Approach :** un script de grep sur le périmètre d'AC-1, avec une liste blanche nominative des lignes de déclaration d'alias ; rejoué à `storyman submit`.

---

### Feature: bulk à deux verbes, resolve qui resynchronise

**Capability :** `bulker <target>` rassemble ; `bulker resolve` recopie puis rebâtit le bulk depuis les sources recopiées, dans un seul run et une seule phase d'écriture ; sans bulk sur disque, il rassemble.

**Acceptance Criteria :** AC-BULKFLOW-2, AC-BULKFLOW-7 (resolve sans bulk, resolve refusé pour drift)

**Test Approach :** tests Vitest d'intégration du pipeline sur fixtures (`test/resolve.spec.ts`, `test/cli.spec.ts`, `test/cross-platform.spec.ts`) : nouvelle question apparue, second resolve sans écriture, resolve sans bulk, drift sans écriture du bulk.

---

### Feature: compte-rendu de resolve

**Capability :** bulkman ajoute aux lignes par document la commande d'intégration de l'epic.

**Acceptance Criteria :** AC-BULKFLOW-3
- Proposé à storyman : cas E2 (réponses mixtes → `avec brainstorms`).

**Test Approach :** tests unitaires de `followUps` (`storyman update <feature>` pour story et brainstorm) ; la ligne epic de bulkman est vérifiée par un scénario rejoué sur une epic de fixture.

---

### Feature: `storyman update <epic> [Bn] [avec brainstorms]`

**Capability :** un update par story ACTIVE du dossier de l'epic (du batch si donné) qui porte une Resolution remplie, que nomme une Resolution remplie de l'epic, ou dont le brainstorm en porte une avec `avec brainstorms`. Intégration seule ; ni l'epic ni un design ne sont écrits.

**Acceptance Criteria :** AC-BULKFLOW-5, AC-BULKFLOW-6, AC-BULKFLOW-7 (puces 3 à 8)
- Proposé à storyman : cas E1 (Resolution d'epic déjà intégrée), E3 (brainstorm hors update à la main), E4 (story SUBMITTED répondue).

**Test Approach :** scénario d'acceptation sur une epic de fixture à trois stories et un batch, rejoué à la main ; le diff de chaque story est relu, et le compte-rendu est comparé à la liste attendue.

---

### Feature: échelle ACTIVE → SUBMITTED → DONE

**Capability :** `storyman submit` reprend les cinq étapes de land et écrit SUBMITTED ; `storyman done` écrit DONE puis appelle doneman ; LANDED se lit SUBMITTED, READY se lit ACTIVE.

**Acceptance Criteria :** AC-BULKFLOW-8, AC-BULKFLOW-7 (puces 1, 2 et la dernière)

**Test Approach :** scénario de bout en bout sur une feature de fixture : nxt, submit, merge, done, archivage ; plus une story LANDED et une READY laissées telles quelles.

---

## 7. Critical Edge Cases

**Décision (autonome):** les cas E1 à E4 du challenge. Les autres cas métier sont déjà couverts par AC-BULKFLOW-7.

**Rationale :** E1 est le seul qui casse la promesse « un second passage ne relance pas » : une Resolution d'epic reste dans l'epic jusqu'à `epicman update`, donc elle relancerait la même story à chaque passage.

---

## 8. Non-Functional Constraints

**Décision (autonome):**

- Idempotence : un second resolve n'écrit rien, bulk compris. Le rebâtissage reprend la règle de `planRefresh` (R-BULKER-43) : seule la ligne `Last update` aurait bougé, donc le bulk reste `unchanged`.
- Atomicité : un run, une phase d'écriture, sources puis bulk ; un exit 3 n'écrit rien ; un exit 4 liste les fichiers déjà remplacés, comme aujourd'hui.
- Fidélité octet et multiplateforme : contraintes de bulk-resolve-copy inchangées, CRLF et séparateurs Windows compris.
- Coût : un sous-agent storyman par story lancée ; le mode intégration seule borne la lecture et l'écriture de chacun.
- Lisibilité : le diff d'une story intégrée ne touche que les lignes que les décisions rendent fausses, plus la ligne Status d'une story READY.

**Rationale :** ce sont les garanties qu'AC-2 et AC-5 promettent ; aucune n'exige de mécanisme nouveau.

---

## 9. External Dependencies

**Décision (autonome):**

- bulk-resolve-copy (Dep 1) : la règle de retrait d'AC-BULKRESOLVE-5 et la fin de CONFLICT. bulk-oq-flow en dépend pour AC-2 (le bulk resynchronisé sans les entrées recopiées), pour le refus drift qui n'écrit pas le bulk, et pour `followUps`, qu'il renomme. B2 démarre après son submit. Le Gap-OPENQUESTION-1 de l'epic est tranché de fait par la story bulk-resolve-copy raffinée ; il reste à l'arbitrer dans l'epic.
- OQ-OPENQUESTION-2 de l'epic (Dep 2) : seul `epicman done` en dépend.
- relevant-oq (B1, parallèle) : touche aussi `skills/open-question/SKILL.md` ; le §Lifecycle revient à bulk-resolve-copy puis à bulk-oq-flow, dans cet ordre.
- Outil Task de Claude Code : storyman l'utilise déjà en mode land ; `update <epic>` et `done` réutilisent le même mécanisme.

**Rationale :** aucune dépendance externe au repo ; l'ordre de merge des trois stories est la seule contrainte réelle.

---

## 10. Major Risks

**Décision (autonome):**

- Réponse périmée : après un refus drift, `bulkman <epic>` garde la réponse sous la question changée ; un resolve lancé sans relecture la recopie. La story l'a décidé ainsi ; le compte-rendu de bulkman nomme les clés à relire, c'est la seule protection.
- Alias appris : les documents livrés sous `features/` citent encore `storyman land` et READY, et le LLM les relit. Aucune description d'agent ni de skill ne cite un alias ; AC-1 le vérifie.
- Double implémentation avec bulk-resolve-copy sur `plan-resolve.ts` : Gap-BULKFLOW-6.
- Charge de relecture : six diffs d'un coup ; le mode intégration seule et le compte-rendu par story la bornent.

**Rationale :** seul le troisième change le travail à faire ; les autres sont bornés par des contrats déjà dans la story.

---

## 11. Boundaries

**Décision (autonome):** mêmes frontières que la story ; le changement de code se concentre dans `runResolve`, qui compose `planResolve` puis `planRefresh`. Aucune nouvelle dépendance de storyman vers bulker : `update <epic>` détecte les Resolutions remplies en lisant les documents, comme tout intégrateur.

**Rationale :** une flèche storyman → bulker coûterait un contrat CLI de plus pour une lecture que storyman fait déjà sur sa propre story.

```
  Arrow = depends on, labelled by how: Task, CLI, load.
  Drawn per agent mode: update <feature> launches nothing.

  agent `storyman` update <epic> [new]    agent `bulkman` [modified]
      │ Task                                  │ CLI
      ↓                                       ↓
  agent `storyman` update <feature>       app `bulker` [modified]
  [modified: was refine]

  agent `storyman` done [modified]        agent `storyman` submit
      │ Task                              [modified: was land]
      ↓                                       │ load
  agent `doneman` [modified]                  ↓
                                          skill `roadmap` [modified]

  integrators: storyman, designman, epicman
      │ load
      ↓
  skill `bulk` [modified]
```

### CLI API of app `bulker` — modified

```
bulker <target> [--json] [--dry-run]           # gather; refresh: hidden alias
bulker resolve <target> [--json] [--dry-run]   # copy, then rebuild the bulk
```

- `resolve`, `refresh`, `help` et `version` sont des mots réservés en première position ; `bulker resolve` sans cible est une erreur d'usage, exit 1.
- Codes 0 à 4 inchangés ; `USAGE` de `src/cli.ts` ne cite plus `refresh`.
- Les messages lus par un humain (`src/report.ts` raison `drift`, `src/pipeline.ts` resolve sans bulk) renvoient à `bulker <target>`.

### library API of module `bulker` — modified

Client code : `src/cli.ts`, à travers `src/index.ts`.

- `runResolve` (existant) : recopie via `planResolve`, puis rebâtit le bulk via `planRefresh` sur les textes recopiés, en mémoire ; sans bulk, se comporte comme `runRefresh`.
- `planRefresh` (existant) : porte seul la règle de retrait d'une entrée dont la source a une Resolution remplie (livrée par bulk-resolve-copy).
- `planResolve` (existant) : la table `INTEGRATORS` nomme `storyman update` pour story et brainstorm.
- `parseArgv` (existant) : une commande absente vaut rassemblement.

### invocation of agent `bulkman` — modified

- Deux verbes, `bulkman <epic>` et `bulkman resolve <epic>`.
- Compte-rendu de resolve : lignes par document, puis `storyman update <epic>` ou `storyman update <epic> avec brainstorms` (cas E2), rien pour des designs seuls ; les clés refusées pour drift, à relire.

### invocation of agent `storyman` — modified

- `update <feature | chemin> [: événement]`, `update <epic> [Bn] [avec brainstorms]`, `submit <feature>`, `done <feature>` ; alias cachés `refine` et `land`.
- `update <epic>` : sélectionne les stories, lance un `update <feature>` par Task avec les entrées d'epic qui les nomment, agrège les comptes-rendus. Saute une entrée d'epic déjà citée par la story (cas E1).
- `done` : appelle doneman par Task.
- Règle 2 de l'agent : submit appelle docman, archiman, epicman ; done appelle doneman ; `update <epic>` appelle storyman ; aucun autre mode n'appelle d'agent.

### invocation of agent `doneman` — modified

- Appelé par `storyman done` ; accepte SUBMITTED, LANDED, DONE.

### skill `bulk` et skill `roadmap` — modified

- bulk : les renvois à `refresh` deviennent `bulkman <epic>` ou resolve.
- roadmap : livré se lit SUBMITTED ou LANDED ; `storyman submit` possède le retrait.

---

## Next Steps

- `storyman refine bulk-oq-flow` (futur `storyman update`) : intégrer le challenge des AC, les cas E1 à E4, la correction « et les conflits », les deux fichiers oubliés du plan de documentation.
- Arbitrer Gap-BULKFLOW-6, puis `designman update bulk-resolve-copy` sur la répartition retenue.
- `designman bulk-oq-flow` après le submit de bulk-resolve-copy (B2).

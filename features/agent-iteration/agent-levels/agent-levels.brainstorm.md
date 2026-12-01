---
lastUpdate: '2026-11-30'
feature: agent-levels
infix: AGENTLEVELS
---
# Brainstorm : Trois niveaux d'agents lisibles à leur nom, boss, *man et *bot

Participants: bsman (autonomous)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Décision (autonome):** for review.

Source: `features/agent-iteration/agent-levels/agent-levels.story.md`, epic `features/agent-iteration/agent-iteration.epic.md` (batch B7). Faits relevés dans l'arbre : `agents/` compte 14 fichiers (archiman, boss, bsman, bulkman, codeman, designman, docman, doneman, epicman, fixman, reviewman, storyman, tddman, wkman) ; `skills/checker/SKILL.md` est le seul skill à remplacer ; `codeman|doneman|reviewman` apparaît hors `features/` dans 14 fichiers (agents boss, codeman, archiman, storyman, epicman, fixman, doneman, designman, reviewman, skills boundaries, compound-routine, code-comments, `references/boss/delivery.md`, `progress.md`, `ubiquitous-language.md`, `README.md`, `rb-compound.archi.md`) plus des fixtures Go de `bulker` ; `rbc:checker` est cité par codeman, tddman, storyman et doneman ; seuls boss (liste `Agent(...)`) et storyman (`Agent`) portent l'outil Agent ; tddman n'a pas de ligne `tools` (il hérite de tous les outils).

---

## Acceptance Criteria challenge

- AC-AGENTLEVELS-1 : testable (`ls agents/`), en langage métier. Insuffisant : « les neuf *man ci-dessus » en liste huit (bsman, bulkman, designman, docman, epicman, fixman, storyman, tddman) ; archiman, qui reste ici, fait le neuvième mais n'est pas nommé ; wkbot figure dans la liste des *bot et pas dans l'AC, alors que `agents/wkman.md` existe (Gap-AGENTLEVELS-1).
- AC-AGENTLEVELS-2 : testable par lecture de `tools` (qui lance quoi) et par un rejeu. « L'agent qui a écrit n'est jamais celui qui vérifie » est vérifiable seulement par le contenu des agents, pas par un état mesurable : à garder, sans test d'exécution.
- AC-AGENTLEVELS-3 : testable par grep sur le glossaire et la routine. Précis : le critère d'un *bot est écrit dans la story, il se copie.
- AC-AGENTLEVELS-4 : testable par `grep -r`. Le périmètre doit inclure `wkman` si wkbot est retenu, et la ligne de `compound-routine` qui cite `rbc:wkman` (`wk`) ; il exclut `features/` et les fixtures Go de `bulker` (AC-6), ce que l'AC ne dit pas : l'AC dit « plugin vivant hors `features/` » alors que les fixtures sont sous `go/`. Les fixtures de `bulker` citent `roadmap` et d'anciens noms comme données de test, elles restent.
- AC-AGENTLEVELS-5 : testable, mais deux ACs en un (tddman lance les deux bots ; le développeur les lance à la main). Dépend de tdd-review-loop pour le comportement de tddman : ici seule la phrase « lance checkbot » remplace le skill `checker` ; reviewbot ne tourne plus à la livraison relève de l'autre story.
- AC-AGENTLEVELS-6 : trois cas dans un seul AC ; testable chacun. Le troisième est le seul qui décrit un comportement d'exécution ; les deux autres sont des constats sur l'arbre.

Cas limites métier proposés à storyman :

- Given codebot, lancé par le boss et sans l'outil Agent, When il termine son code et veut faire vérifier, Then il rend à l'appelant un appel `rbc:checkbot` à lancer et ne lance pas lui-même la vérification ; le boss lance checkbot.
- Given donebot, qui vérifie aujourd'hui « le checker passe » avant d'archiver, When il n'a pas l'outil Agent, Then il rend l'appel checkbot à son appelant (storyman done ou le boss) plutôt que de lire un résultat périmé.
- Given storyman done, qui charge aujourd'hui `rbc:checker` dans son propre contexte, When la story est soumise, Then il lance checkbot comme agent (storyman porte déjà l'outil Agent) ; la phrase « load the `rbc:checker` skill » disparaît.
- Given checkbot appelé par un humain à la main, When il tourne avant le code (état propre) ou après (build, lint, formatage, tests), Then les deux phases `before` et `after` du skill actuel restent distinguées ; l'AC-5 ne cite que l'après.
- Given un `settings.local.json` ou un `CLAUDE.md` d'un autre projet qui nomme `rbc:codeman`, When il est utilisé après la fusion, Then l'agent est inconnu (AC-6) : repris par Nicolas, déjà noté en Dep 3.
- Given le glossaire, When « workflow agent » liste aujourd'hui les agents d'une liste fermée, Then la liste porte les nouveaux noms et la mention des niveaux.

---

## 1. Product Role

Ce que c'est : une convention de nommage qui porte le niveau de chaque agent, plus un agent checkbot qui sépare le contrôle statique de l'agent qui écrit. Ce que ce n'est pas : un changement de méthode des agents, ni de la boucle de tddman (tdd-review-loop), ni la suppression d'archiman (drop-archiman).

**Décision (autonome):** une story de renommage et de migration de `checker`, rien d'autre.

**Rationale:** le périmètre est déjà celui de la story ; garder les deux suivantes séparées évite un diff qui mélange nom et comportement.

---

## 2. Target Audience

Nicolas, seul développeur, qui tape les noms d'agents ; ensuite les agents eux-mêmes, qui lisent la routine et le glossaire pour savoir lesquels lancer.

**Décision (autonome):** Nicolas est le lecteur premier ; les agents lisent la liste des agents que le boss peut lancer.

**Rationale:** le niveau doit se lire au nom, sans ouvrir de fichier.

---

## 3. Core Problem

**Problème:** `codeman`, `doneman` et `reviewman` portent le suffixe des agents qu'on appelle, alors qu'ils sont presque toujours lancés par un autre agent ; `checker` est un skill chargé dans le contexte de l'agent qui a écrit le code.

**Options considérées:**
- Garder les noms et ajouter une colonne niveau dans le glossaire : lisible dans un document seulement, pas dans la commande tapée.
- Renommer par suffixe : le niveau est dans le nom, au prix d'un renommage sans alias.

**Décision (autonome):** renommer par suffixe, comme la story.

**Rationale:** le nom est la seule chose lue à chaque appel.

---

## 4. Unique Value Proposition

Le niveau d'un agent se lit à son nom, et la vérification statique tourne toujours dans un contexte neuf : celui qui écrit n'est pas celui qui vérifie.

**Décision (autonome):** retenir ces deux gains, rien de plus.

**Rationale:** ce sont les deux critères de la story ; le reste (revue, boucle) est ailleurs.

---

## 5. Functional Scope

Dedans : renommer codeman, doneman, reviewman ; créer checkbot depuis le corps du skill `checker` ; supprimer `skills/checker/` ; mettre à jour la liste `Agent(...)` du boss et les phrases des agents qui chargeaient `rbc:checker` ; glossaire, routine, README, `rb-compound.archi.md` ; wkman selon le Gap-AGENTLEVELS-1.

Dehors : archiman (drop-archiman), le comportement de tddman et la suppression de la revue à la livraison (tdd-review-loop), `features/`, les fixtures de `bulker`, les `CLAUDE.md` d'autres projets, le renommage de `rb-compound.archi.md` lui-même.

**Décision (autonome):** périmètre de la story, sans ajout.

**Rationale:** Dep 2 ordonne déjà les trois stories.

---

## 6. Core Features

### Feature: Renommage en *bot

**Capability:** `agents/codebot.md`, `donebot.md`, `reviewbot.md` à la place de `codeman.md`, `doneman.md`, `reviewman.md` ; les références vivantes suivent ; le `name:` du frontmatter change avec le fichier.

**Acceptance Criteria:** AC-AGENTLEVELS-1, AC-AGENTLEVELS-4, AC-AGENTLEVELS-6 (de la story) ; verdict : testables, AC-4 à compléter de wkman.

**Test Approach:** `ls agents/` et `grep -rE 'codeman|doneman|reviewman'` hors `features/` et fixtures `bulker` ; test Go de `go/` s'il lit ces noms (à chercher à la conception).

---

### Feature: checkbot remplace le skill `checker`

**Capability:** `agents/checkbot.md` reprend le corps de `skills/checker/SKILL.md` ; le skill est supprimé ; codebot, tddman, storyman, doneman et fixman (qui cite « checker green ») renvoient à checkbot. Rend build, lint, formatage et tests, sans jugement.

**Acceptance Criteria:** AC-AGENTLEVELS-2, AC-AGENTLEVELS-5 (de la story) ; cas limites proposés ci-dessus (before/after, appelant sans l'outil Agent).

**Test Approach:** lecture du corps de checkbot contre celui de `checker` (copie sans réécriture, comme methods-into-agents) ; rejeu d'un agent sans l'outil Agent qui demande checkbot, résultat : appel rendu, jamais exécuté (AC-6).

---

### Feature: Les trois niveaux dans la routine et le glossaire

**Capability:** `compound-routine` liste les agents par niveau ; `ubiquitous-language.md` définit boss, *man, *bot et leur critère ; `README.md` liste les agents et leurs niveaux.

**Acceptance Criteria:** AC-AGENTLEVELS-3 (de la story).

**Test Approach:** lecture ; grep des trois termes dans le glossaire.

---

## 7. Critical Edge Cases

Voir la section Acceptance Criteria challenge ; les cas à porter par storyman sont codebot et donebot sans outil Agent, storyman done qui lance checkbot, les phases before/after de checkbot.

**Décision (autonome):** aucun autre cas métier que ceux-là.

**Rationale:** le reste (entrées invalides, noms inconnus) est couvert par AC-6.

---

## 8. Non-Functional Constraints

Pas de sécurité, de coût ni de performance en jeu. Contrainte de contexte : un checkbot par vérification ajoute un contexte neuf par appel, donc un coût en tokens à chaque story ; accepté, c'est la décision de l'épique. Aucun alias : une habitude `rbc:codeman` casse, par choix (AC-6).

**Décision (autonome):** aucune garde supplémentaire.

**Rationale:** la décision du 2026-11-30 de l'épique tranche le coût.

---

## 9. External Dependencies

Claude Code : le suffixe n'a aucun effet pour lui, le niveau est une convention de lecture ; `Agent(rbc:...)` dans `tools` détermine ce qu'un agent lance. Dépendance de Claude Code : un sous-agent qui n'a pas l'outil Agent ne lance pas d'agent (constat du rejeu du 2026-11-30, cité par la story). Les réglages de permission de Nicolas, `settings.local.json`, qui citent les anciens noms (Dep 3, hors dépôt).

**Décision (autonome):** aucune dépendance nouvelle.

**Rationale:** la story les couvre en Dep 3.

---

## 10. Major Risks

- Renommage mécanique oubliant une occurrence : grep AC-4 comme garde.
- Un agent qui doit lancer checkbot sans en avoir le droit : AC-6 le couvre ; la liste `Agent(...)` du boss doit ajouter `rbc:checkbot` et `rbc:donebot`, et l'oubli est silencieux.
- Collision avec tdd-review-loop, qui réécrit tddman : l'ordre de l'épique (B7 puis B9) l'évite ; ici tddman ne change que la phrase `rbc:checker`.
- Les trois étapes B7, B8, B9 touchent les mêmes fichiers : une branche à la fois (Dep 1).

**Décision (autonome):** aucun nouveau garde-fou hors AC-4 et AC-6.

**Rationale:** le risque est mécanique, le grep l'attrape.

---

## 11. Boundaries

Zoom : les packages du plugin, comme l'épique. Noms relevés dans l'arbre : `agents/`, `skills/`, `references/`, `skills/compound-routine/references/`.

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: the packages of the plugin. No loop.

  package `agents`  [modified: agent-levels]
      │ read
      ├───────────────→ package `skills`  [modified: agent-levels]
      │ read
      └───────────────→ package `references`  [modified: agent-levels]
```

### library API of package `agents` — modified

```ts
type Level = 'boss' | 'man' | 'bot'            // read from the name suffix
type Agent = { name: string; level: Level; tools: string[] }
// renamed: codeman -> codebot, doneman -> donebot, reviewman -> reviewbot
// new: checkbot (body of skill checker)
// wkman -> wkbot: see Gap-AGENTLEVELS-1
// boss tools: Agent(..., rbc:codebot, rbc:donebot, rbc:checkbot, rbc:reviewbot)
// a bot whose tools lack Agent returns the call to launch to its caller
```

### library API of package `skills` — modified

```ts
// checker: removed
// compound-routine: agents listed by level; glossary defines boss, *man, *bot
```

### library API of package `references` — modified

```ts
// references/boss/delivery.md: no rbc:reviewman left
// compound-routine/references/ubiquitous-language.md: the three levels and the "workflow agent" list
```

Les dépendances vont de `agents` vers `skills` et `references`, jamais l'inverse ; aucune boucle.

**Décision (autonome):** reprendre les blocs de la story, ajouter checkbot dans la liste `Agent(...)` du boss.

**Rationale:** l'API du package `agents` est la liste des noms et des outils ; rien d'autre ne bouge.

---

## Open Questions & Gaps

### Gaps


### Open Questions


## Next Steps

- storyman update agent-levels avec brainstorm : répondre à Gap-AGENTLEVELS-1, ajouter wkman à AC-4, ajouter les quatre cas limites, décompter AC-1 des neuf *man (archiman compris).
- designman agent-levels : chercher dans `go/` les tests qui lisent les anciens noms ; fixer la liste `Agent(...)` du boss.
- Faire suivre B8 (drop-archiman) et B9 (tdd-review-loop) après la livraison.

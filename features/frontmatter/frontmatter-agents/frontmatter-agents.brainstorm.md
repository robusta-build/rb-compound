---
lastUpdate: '2026-11-28'
infix: FRONTAGENTS
---
# Brainstorm : Les templates, skills et agents écrivent et lisent le frontmatter

**Participants :** bsman (autonomous)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Decision (autonomous):** for review.

Source : `features/frontmatter/frontmatter-agents/frontmatter-agents.story.md`. Référence du contrat : `skills/compound-routine/references/frontmatter.md`.

Mesure faite sur le dépôt : 24 fichiers de `skills/` et le `README.md` portent des marqueurs gras de métadonnée (une centaine d'occurrences), `agents/*.md` aucun. Les trois templates sont `skills/storyman-method/assets/story.template.md`, `skills/designman-method/assets/design.template.md`, `skills/epicman-method/assets/epic.template.md`.

---

## Acceptance Criteria challenge

Verdict par AC de la story.

- AC-FRONTAGENTS-1 : testable (lire le haut d'un document créé). Insuffisant : seuls story, design et epic ont un template ; bsman crée des `.brainstorm.md` et fixman des `.fix.md` sans template, et la référence leur donne un frontmatter (`lastUpdate`, `infix` ; `lastUpdate`, `owner`, `infix`, `status`, `grain`). Langage métier : oui.
- AC-FRONTAGENTS-2 : testable. Insuffisant : « modifie la ligne de la clé par Edit » suppose la clé présente. Une story qui passe `SUBMITTED` n'a pas encore `statusDate` ni `commit` ; un statut qui change retire puis réécrit `statusDate`, `commit`, `branch` (référence §Writing). Langage métier : oui.
- AC-FRONTAGENTS-3 : testable par lecture des skills. Insuffisant : « ne cherche plus de ligne grasse » est faux par construction, puisque AC-4 impose le repli. À reformuler : la clé d'abord, le marqueur seulement quand la clé manque ou est vide.
- AC-FRONTAGENTS-4 : testable avec un document de référence aux seuls marqueurs gras. Suffisant pour le cas simple ; ne couvre pas le statut composite `SUBMITTED (date, commit sha)` que le repli doit lire par morceaux.
- AC-FRONTAGENTS-5 : testable, mais « il ne reste que les repli de lecture » n'a pas de définition mécanique. Sans une commande `grep` figée et une liste de fichiers autorisés, deux relecteurs concluent différemment. Langage : technique, acceptable pour un AC de documentation.
- AC-FRONTAGENTS-6 : fourre-tout de quatre cas, un seul résultat testable chacun. À scinder en quatre AC pour qu'un échec se lise seul.

### Cas limites métier proposés à storyman

- Proposed to storyman : Given une story au frontmatter passant de ACTIVE à SUBMITTED, When storyman écrit le statut, Then il édite `status` et ajoute `statusDate` et `commit` à leur place dans l'ordre des clés, sans réécrire les autres lignes.
- Proposed to storyman : Given une story SUBMITTED rouverte, When le statut revient à ACTIVE, Then `statusDate`, `commit` et `branch` disparaissent du bloc et le corps reste intact.
- Proposed to storyman : Given un frontmatter dont `status` est vide mais dont la ligne grasse `**Status :**` porte une valeur, When un lecteur lit, Then la clé vide compte pour absente et le marqueur répond (référence §Block).
- Proposed to storyman : Given un frontmatter qui a `infix` mais pas `epic`, et un corps qui porte `**Epic :**`, When un lecteur cherche l'epic, Then le repli joue clé par clé, pas document par document.
- Proposed to storyman : Given un projet dont les documents n'ont plus de ligne `**Dernière mise à jour :**`, When un agent détermine la langue du projet, Then la règle de `headers.md` §Project language trouve la langue autrement (aujourd'hui l'étape 1 lit ce marqueur).
- Proposed to storyman : Given un brainstorm ou un `.fix.md` créé après la story, When l'agent l'écrit, Then le haut du fichier est le bloc de la référence pour son type.
- Proposed to storyman : Given un projet non migré où un document neuf (frontmatter) côtoie des anciens (marqueurs), When nxt lit l'ensemble, Then il lit les deux formats sans les distinguer (suite de OQ-FRONTAGENTS-1).
- Proposed to storyman : Given un document au frontmatter qui garde une ligne grasse de valeur différente, When un lecteur lit, Then le frontmatter l'emporte et `check` signale le marqueur oublié.

---

## 1. Product Role

Problème : la chaîne livrée (schéma, parser, migrate, check, hook, bulker) lit le frontmatter, mais les agents continuent d'écrire des lignes grasses : chaque document neuf ajoute de la dette à migrer.

Ce que c'est : un alignement de texte (templates, skills, README) sur la référence `frontmatter.md`. Ce que ce n'est pas : un changement de programme, une migration de `features/` (c'est `frontmatter-dogfood`), un changement du corps des documents.

**Décision (autonome):** le travail est de la rédaction de skills uniquement, aucun code Go.

**Rationale:** le programme est livré ; seul le comportement des agents, décrit par du texte, est en retard.

---

## 2. Target Audience

Nicolas, qui lit les documents dans IntelliJ, et les agents Compound, qui sont les vrais lecteurs et écrivains. Secondaire : les projets clients au format ancien, lus en repli.

**Décision (autonome):** le texte s'écrit pour un agent qui exécute (une règle, un exemple), non pour un humain qui doit comprendre le pourquoi.

**Rationale:** un skill est une consigne ; le pourquoi est dans la référence et l'épic.

---

## 3. Core Problem

Problème : 25 fichiers répètent chacun leur variante de « écris la ligne `**Status :**` ». Sans règle commune, une mise à jour partielle laisse des skills qui se contredisent, et un agent écrit l'ancien format.

**Options considérées :**
- Option A : réécrire chaque skill avec la règle complète, cohérence par copier-coller — rapide à faire, dérive à la première évolution.
- Option B : une règle de lecture et d'écriture unique dans `compound-routine/SKILL.md`, chaque `*-method` y renvoie en une phrase et garde ses clés propres — un seul endroit à tenir.

**Décision (autonome):** option B ; la règle (Edit sur la ligne de la clé, statut qui retire `statusDate`/`commit`/`branch`, lecture clé puis repli) vit dans `compound-routine/SKILL.md`, la liste des clés reste dans `frontmatter.md`.

**Rationale:** la story demande que les skills « y renvoient sans le recopier » ; l'option A le contredit.

---

## 4. Unique Value Proposition

Les documents créés dès maintenant sont au standard, donc `frontmatter-dogfood` ne migre que l'existant et ne rattrape pas un flux qui continue d'écrire l'ancien format. Les projets non migrés restent lisibles.

**Décision (autonome):** le repli de lecture reste, sans date de retrait.

**Rationale:** le retirer casserait les projets clients non migrés ; sa suppression est une décision d'une story ultérieure.

---

## 5. Functional Scope

Dans le périmètre : templates story, design, epic ; skills `*-method`, `compound-routine`, `brainstorm`, `open-question` ; `headers.md`, `ubiquitous-language.md` ; README ; `agents/*.md` (aucun marqueur gras aujourd'hui, donc a priori aucun changement).

Hors périmètre : corps des documents, `.bulk.md`, `.prd.md`, programmes Go, migration de `features/`, retrait du repli.

**Décision (autonome):** ajouter à la liste les documents sans template, brainstorm et fix : leurs skills (`bsman-method`, `fixman-method`) décrivent déjà un en-tête gras qui doit passer au bloc.

**Rationale:** sinon un brainstorm écrit demain réintroduit l'ancien format, ce que l'AC-5 doit empêcher.

---

## 6. Core Features

### Feature: Templates au frontmatter

**Capability:** le haut des trois templates devient le bloc de la référence ; la ligne de titre (`# Story : …`) et le corps restent.

**Acceptance Criteria:** AC-FRONTAGENTS-1 (insuffisant : brainstorm et fix absents)
- Proposed to storyman : Given un brainstorm ou un fix créé, When l'agent l'écrit, Then le bloc de son type en tête, sans marqueur gras de métadonnée.

**Test Approach:** lecture des trois templates ; `frontmatter check` sur un document produit à partir de chacun, zéro erreur, zéro avertissement `bold-marker`.

---

### Feature: Écriture par Edit sur la clé

**Capability:** les six écrivains (storyman, epicman, designman, bsman, fixman, boss) modifient une métadonnée par Edit de sa ligne, y compris `lastUpdate` à chaque mise à jour ; un changement de statut applique la règle de la référence.

**Acceptance Criteria:** AC-FRONTAGENTS-2 (insuffisant)
- Proposed to storyman : Given ACTIVE vers SUBMITTED, When le statut change, Then `statusDate` et `commit` sont ajoutés à leur rang d'ordre des clés.
- Proposed to storyman : Given SUBMITTED rouverte, When le statut revient, Then les clés de statut sont retirées.

**Test Approach:** scénario sur une copie de story : trois transitions (ACTIVE, SUBMITTED, DONE, retour ACTIVE), `git diff` ne montre que les lignes de clés touchées, `frontmatter check` à zéro erreur après chaque pas.

---

### Feature: Lecture frontmatter puis repli

**Capability:** les huit lecteurs lisent la clé ; si elle est absente ou vide, le marqueur gras ; la clé l'emporte en cas de valeur différente. Le statut composite et les statuts legacy (`LANDED`, `READY`) se lisent comme la référence le dit.

**Acceptance Criteria:** AC-FRONTAGENTS-3, AC-FRONTAGENTS-4, AC-FRONTAGENTS-6
- Proposed to storyman : voir les cas « clé vide » et « clé par clé » ci-dessus.

**Test Approach:** trois documents de test (frontmatter seul, marqueurs seuls, les deux avec valeurs différentes) ; un lecteur (nxt) donne le même résultat attendu sur chacun ; vérifie `LANDED` lu `SUBMITTED`.

---

### Feature: Nettoyage des consignes grasses

**Capability:** `headers.md`, `ubiquitous-language.md`, README et skills n'enseignent plus la ligne grasse ; `headers.md` renvoie aux clés.

**Acceptance Criteria:** AC-FRONTAGENTS-5 (insuffisant : pas de commande figée)
- Proposed to storyman : Given la commande `grep -rnE '\*\*(Status|Infix|Epic|Feature|Version|Dernière mise à jour|Last update) ?:' skills agents README.md`, When on la lance, Then toute ligne restante est dans une liste de fichiers autorisés nommée dans la story (`frontmatter.md`, `headers.md`, lignes de repli, exemples de migration).

**Test Approach:** la commande ci-dessus, sortie comparée à la liste autorisée ; les lignes de repli portent un repère commun (par exemple le mot « repli ») pour être triées mécaniquement.

---

## 7. Critical Edge Cases

Les cas sont dans la section Acceptance Criteria challenge. Les deux plus lourds : la langue du projet, que `headers.md` lit aujourd'hui sur la ligne `**Dernière mise à jour :**` et qui disparaît des documents neufs ; l'ajout d'une clé absente au bon rang d'ordre.

**Décision (autonome):** la langue d'un projet se lit désormais sur la série du premier en-tête non partagé de la story, puis de l'épic, puis le README (la règle actuelle de repli, promue au rang 1).

**Rationale:** la langue n'a pas besoin d'une clé ; l'ajouter au frontmatter violerait « clés anglaises, schéma figé ».

---

## 8. Non-Functional Constraints

- Cohérence : un seul endroit porte la règle, 24 fichiers y renvoient.
- Coût : aucun runtime ; le coût est le nombre d'occurrences à réécrire (une centaine).
- Sécurité, conformité : sans objet.
- Lisibilité Nicolas : les exemples de skills respectent la règle d'écriture de la référence (guillemets simples, ordre des clés).

**Décision (autonome):** `frontmatter check` sur un document produit par chaque template est le contrôle de non-régression.

**Rationale:** l'outil existe et tranche sans relecture humaine.

---

## 9. External Dependencies

- `frontmatter-schema`, `frontmatter-parser`, `frontmatter-migrate` : livrées, la référence est la source.
- `frontmatter-dogfood` : bloquée par cette story.
- Le hook SessionStart et bulker lisent déjà le frontmatter (Go) ; aucun appel nouveau.

**Décision (autonome):** aucune dépendance ajoutée, aucune sur un programme Go modifié.

**Rationale:** la story est du texte ; toute exigence de code appartient à une autre story.

---

## 10. Major Risks

- Dérive : un skill oublié parmi 25 garde l'ancienne consigne. Parade : le `grep` de l'AC-5.
- Un agent applique la règle d'Edit à un document non migré et ajoute un bloc : parade, OQ-FRONTAGENTS-1, la ligne grasse est éditée.
- Un document créé avec frontmatter dans un projet mêlé fait lire deux formats au même lecteur : accepté, c'est le but du repli.
- La langue du projet casse silencieusement : cas traité à l'axe 7.

**Décision (autonome):** le `grep` de l'AC-5 est la parade principale, d'où la demande de le figer.

**Rationale:** c'est le seul contrôle de complétude mécanique sur du texte.

---

## 11. Boundaries

Aucune API de code. Le contrat est documentaire ; le sens des dépendances va des consommateurs de texte vers la référence.

```
  templates (3)     skills *-method (13)     README, agents
        |                   |                      |
        |                   v                      |
        |        compound-routine/SKILL.md         |
        |        [modified: règle unique]          |
        |                   |                      |
        +-------------------+----------------------+
                            |
                            v
          references/frontmatter.md  (inchangée)
          references/headers.md      [modified]
```

Aucun bloc d'API à dessiner : `frontmatter.md` n'est pas modifié, la règle d'agent vit dans `compound-routine/SKILL.md`. Aucune flèche ne pointe vers un template ou un skill depuis la référence.

**Décision (autonome):** la règle d'agent est écrite dans `compound-routine/SKILL.md`, pas dans `frontmatter.md`.

**Rationale:** la référence décrit le format que les programmes lisent ; la règle d'agent décrit un comportement, et `compound-routine` est déjà dans la liste de la story.

---

## Next Steps

- `storyman update frontmatter-agents avec brainstorm` : reprendre les cas limites proposés (AC-2 clé absente et réouverture, AC-3 reformulé, AC-5 avec `grep` figé et liste autorisée, AC-6 scindé en quatre, brainstorm et fix dans l'AC-1), plier OQ-FRONTAGENTS-2 à 4.
- Ajouter à la story la mention de `headers.md` §Project language dans la section Documentation updates.
- `designman` : plan de réécriture par fichier (24 fichiers de `skills/` et `README.md`), la règle unique dans `compound-routine/SKILL.md`, le `grep` de contrôle.

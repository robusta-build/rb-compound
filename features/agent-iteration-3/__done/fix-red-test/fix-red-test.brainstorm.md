---
feature: fix-red-test
infix: FIXREDTEST
---
# Brainstorm : Un fix commence par un test rouge, sinon le Boss s'arrête

Participants: bsman (autonomous)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Décision (autonome):** for review.

Source : `features/agent-iteration-3/__done/fix-red-test/fix-red-test.story.md`.

---

## Challenge des Acceptance Criteria

- AC-FIXREDTEST-1 : testable (rapport tddman : test vu rouge puis vert). Suffisant. Le critère « fichiers couverts par un test runner » est le pivot du routage; voir OQ-FIXREDTEST-1.
- AC-FIXREDTEST-2 : testable, langage métier. Reprend le comportement actuel, rien à ajouter.
- AC-FIXREDTEST-3 : testable (rapport sans correction, cause nommée). Le critère d'adéquation est précis (échoue pour la raison du bug, passe après). Manque le sort du test inadéquat laissé dans l'arbre; voir OQ-FIXREDTEST-3.
- AC-FIXREDTEST-4 : testable (motif 7, détail, trois solutions dans l'ordre, aucun choix seul). Limité à atw; hors atw le comportement n'est pas dit; voir OQ-FIXREDTEST-2.
- AC-FIXREDTEST-5 : testable. Suffisant.
- AC-FIXREDTEST-6 : regroupe quatre cas limites en un seul critère; chacun est testable, mais un échec n'indique pas lequel. À scinder si storyman le juge utile.

Cas limites métier proposés à storyman :

- Given un fix dont une partie des fichiers est couverte et une autre non, When le fix est implémenté, Then il passe par tddman (le critère de l'AC-2 est « aucun fichier couvert »), et le test rouge porte sur la partie couverte.
- Given un fix qui ne touche que de la documentation ou de la prose d'agent, When le fix est implémenté, Then aucun test runner ne le couvre et il passe par codebot (AC-2).
- Given tddman qui a écrit un test non adéquat avant de rendre la main, When il rend sa main, Then ce test n'est pas laissé dans l'arbre et le fix reste ouvert.
- Given Nicolas qui choisit « j'écris ou j'indique le test », When le test existe, Then le fix repart chez tddman avec ce test comme point de départ, sans compter de tentative d'avant le test.
- Given un fix tamponné `Fixed:` puis rouvert par `fixman reopen`, When il est réimplémenté, Then la règle du test rouge s'applique de nouveau (déjà dans l'AC-6).

---

## 1. Rôle du produit

Problème : le cycle fix laisse codebot corriger sans preuve.

Décision (autonome) : une règle de cycle, écrite en prose dans les agents et la référence de la boucle fix. Ce n'est ni un outil ni un nouveau mécanisme; ce n'est pas un moteur de détection de runner.

Rationale : le story l'impose (aucun code Go ne change).

---

## 2. Public cible

Décision (autonome) : Nicolas, qui arbitre seul le passage en force; en second lieu Boss en atw, qui lit le rapport de tddman.

Rationale : les deux seuls acteurs nommés par le story.

---

## 3. Problème central

Problème : un bug corrigé sans test rouge préalable n'est pas prouvé; un test écrit après coup ne prouve rien.

Décision (autonome) : imposer le test rouge par tddman, et l'arrêt sans retry quand il ne s'écrit pas.

Rationale : reprend OQ-QUALITYGATES-2 de l'epic `quality-gates`, déjà tranchée par Nicolas.

---

## 4. Proposition de valeur

Décision (autonome) : chaque fix est prouvé avant d'être fait; l'échec à prouver devient une décision humaine explicite, pas un contournement silencieux.

Rationale : l'alternative (laisser tddman réessayer) consomme du budget sans garantie.

---

## 5. Périmètre fonctionnel

Dans le périmètre : routage du fix (tddman si un runner couvre, codebot sinon), rendu de main de tddman, arrêt du Boss motif 7 avec trois solutions, passage en force.

Hors périmètre : nouveau motif d'arrêt, `harness attempt`, `stopmotive.go`, détection automatique des runners.

Décision (autonome) : périmètre du story tel quel.

Rationale : prose seulement, un seul motif existant.

---

## 6. Fonctionnalités clés

### Feature : routage du fix vers tddman avec test rouge

Capability : sur une entrée de fix couverte par un runner, tddman écrit le test rouge, le voit échouer pour la raison du bug, corrige, le voit passer.

Acceptance Criteria : AC-FIXREDTEST-1, AC-FIXREDTEST-6 (test qui passe d'emblée refusé).
- Proposé à storyman : fix partiellement couvert, voir plus haut.

Test Approach : relecture des quatre fichiers de prose contre les AC, puis une exécution réelle d'un fix sur un projet jouet avec runner (rapport tddman avec test rouge vu).

---

### Feature : voie sans runner

Capability : codebot corrige sans test, tampon `Fixed:`, doc périmée rapportée.

Acceptance Criteria : AC-FIXREDTEST-2.
- Proposé à storyman : fix de documentation seule, voir plus haut.

Test Approach : relecture de `agents/codebot.md`; un fix de prose joué de bout en bout.

---

### Feature : arrêt du Boss sans retry

Capability : tddman rend la main sans corriger, nomme la cause; Boss s'arrête motif 7 sans tentative comptée et propose trois solutions.

Acceptance Criteria : AC-FIXREDTEST-3, AC-FIXREDTEST-4, AC-FIXREDTEST-6.
- Proposé à storyman : test inadéquat laissé dans l'arbre, voir plus haut.

Test Approach : scénario atw avec un bug dont le test ne s'écrit pas; vérifier le détail `<clé>: test rouge impossible` et l'absence d'appel `harness attempt`.

---

### Feature : passage en force

Capability : sur choix de Nicolas, codebot corrige sans test; le rapport dit que le fix est passé sans test.

Acceptance Criteria : AC-FIXREDTEST-5.

Test Approach : suite du scénario précédent avec le choix « passage en force ».

---

## 7. Cas limites critiques

Décision (autonome) : les cinq cas proposés dans la section Challenge, à faire reprendre par `rbc:storyman update`.

Rationale : ce sont des situations du domaine que les AC ne couvrent pas.

---

## 8. Contraintes non fonctionnelles

Décision (autonome) : aucune contrainte de sécurité ni de coût nouvelle; la règle économise du budget de tentatives. Le texte des agents reste court.

Rationale : changement de prose.

---

## 9. Dépendances externes

Décision (autonome) : aucune. Dépend de OQ-QUALITYGATES-2 (déjà tranchée) et du motif 7 de `fix-loop.md`.

Rationale : tout est dans le dépôt.

---

## 10. Risques majeurs

- Un agent juge « aucun runner » trop vite pour éviter le test rouge : le routage vers codebot devient une échappatoire. Atténuation : OQ-FIXREDTEST-1.
- Les trois solutions sont ignorées par un Boss qui en choisit une seul : l'AC-4 l'interdit; à vérifier à la relecture de `agents/boss.md`.
- Deux sources de vérité sur le cycle fix (SKILL.md, fix-loop.md) divergent : les mettre à jour dans le même commit.

Décision (autonome) : accepter ces risques avec ces atténuations.

Rationale : prose, réversible.

---

## 11. Frontières

Aucune API touchée : prose d'agents et de références (`skills/compound-routine/SKILL.md`, `skills/compound-routine/references/fix-loop.md`, `agents/tddman.md`, `agents/codebot.md`, `agents/boss.md`). Rien à dessiner, aucun code Go ne change.

---

## Open Questions & Gaps

---

## Next Steps

- `rbc:storyman update fix-red-test with brainstorm` : reprendre les cinq cas limites, scinder éventuellement l'AC-FIXREDTEST-6, résoudre les trois entrées signées.
- `rbc:designman` ensuite : plan de modification des cinq fichiers de prose.

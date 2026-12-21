---
feature: grave-objections
infix: GRAVEOBJECTION
---
# Brainstorm : Les objections graves du reviewer remontent à Nicolas en atw

Participants: bsman (autonomous)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Decision (autonomous):** for review.

Source : `features/agent-iteration-3/__done/grave-objections/grave-objections.story.md`. Code lu : `agents/reviewbot.md` (grammaire `Objection O<n> <jugement>`, ligne 19), `agents/tddman.md` (boucle de revue, étape 9, RLOQ de revue), `agents/boss.md` (§Decision register).

---

## Acceptance Criteria challenge

- AC-GRAVEOBJECTION-1 : testable (le mot `grave` est présent ou absent), en langage métier. Suffisant sur les trois critères de gravité. Un doute reste : un reviewer peut juger "grave" un AC non tenu qui n'est qu'un détail d'AC ; le critère "montre un AC non tenu" est jugé par le reviewer seul, sans seuil. Voir OQ-GRAVEOBJECTION-1.
- AC-GRAVEOBJECTION-2 : testable sur le rapport de tddman. Manque : la gravité peut changer entre les deux appels du reviewer (grave au premier, non grave au second). La story ne dit pas laquelle compte. Voir OQ-GRAVEOBJECTION-2.
- AC-GRAVEOBJECTION-3 : testable sur le rapport final de boss. Suffisant, le contenu est borné : objection, décision, signature.
- AC-GRAVEOBJECTION-4 : formulé comme une règle de non-dépendance au nom du canal ; vérifiable en relecture de la prose de `boss.md` (le mot "rapport final" n'est pas figé). Acceptable, test par lecture.
- AC-GRAVEOBJECTION-5 : testable (le statut et le déroulé du run ne changent pas). Suffisant.
- AC-GRAVEOBJECTION-6 : regroupe quatre cas dans un seul AC ; testable cas par cas, mais un échec est moins lisible. Proposition à storyman : le scinder en un AC par cas.

Cas limites métier manquants, proposés à storyman en Given/When/Then :

- Given une objection grave tenue dont la RLOQ de revue est tranchée par boss en atw, When un autre run reprend la story (reopen) et le reviewer la lève, Then la ligne du rapport du premier run reste, rien n'est effacé après coup.
- Given deux objections graves tenues sur la même story, When boss tranche, Then le rapport final en liste deux, chacune avec sa décision et sa signature.
- Given une objection grave tenue dont la RLOQ de revue est déjà répondue par Nicolas dans le design, When boss passe en atw, Then elle n'est pas retranchée par boss et remonte avec la réponse de Nicolas comme décision.
- Given une objection marquée grave au premier appel et non marquée au second appel du reviewer, When tddman rend son rapport, Then c'est la marque du dernier appel qui fait foi (voir OQ-GRAVEOBJECTION-2).

---

## 1. Product Role

Problème : en atw, boss tranche la RLOQ de revue et l'objection du seul regard extérieur disparaît dans `decisions-and-questions.md`.

Decision (autonomous) : une marque de gravité portée par l'objection, relayée par tddman puis boss jusqu'au rapport final. Ce n'est pas un mécanisme de blocage ni un nouveau document.

Rationale : la décision de Nicolas du 2026-12-11 demande de remonter sans arrêter le run.

---

## 2. Target Audience

Decision (autonomous) : Nicolas, lecteur du rapport final de boss après un run atw ; en second, les agents reviewbot, tddman et boss qui lisent et écrivent la prose.

Rationale : un seul humain, un seul point de lecture.

---

## 3. Core Problem

Problème : une objection grave perd sa visibilité quand boss la tranche seul.

Options considérées :
- A : marque sur l'objection et relais dans les rapports — minimal, suit la chaîne existante.
- B : arrêter le run sur une objection grave — contredit AC-GRAVEOBJECTION-5.

Decision (autonomous) : option A.

Rationale : la story exclut l'arrêt du run.

---

## 4. Unique Value Proposition

Decision (autonomous) : le reviewer reste utile en atw sans coût de blocage ; Nicolas relit une liste courte, bornée aux cas graves.

Rationale : le tri par gravité évite de noyer le rapport sous chaque objection.

---

## 5. Functional Scope

Dans le scope :
- Le mot `grave` et ses critères dans la grammaire de la Review.
- Le relais dans le rapport de tddman et dans le rapport final de boss.

Hors scope :
- Tout arrêt, blocage ou changement de statut dû à la gravité.
- Tout changement hors atw.
- Une échelle de gravité à plusieurs niveaux.
- Du code Go.

Decision (autonomous) : un seul niveau, grave ou non, sans échelle.

Rationale : trois critères fermés suffisent, une échelle ajoute du jugement sans usage.

---

## 6. Core Features

### Feature: Marque de gravité du reviewer

Capability : `reviewbot` écrit `grave` après le jugement (`O2 quality grave kept: …`) selon trois critères fermés.

Acceptance Criteria : AC-GRAVEOBJECTION-1, AC-GRAVEOBJECTION-6 (objection sans preuve jamais grave)
- Proposed to storyman : voir cas limites ci-dessus, grave puis non marquée au second appel.

Test Approach : relecture de la prose de `agents/reviewbot.md` et revue rejouée sur une diff fabriquée (un AC non tenu, un style douteux) ; la sortie porte `grave` sur la première seulement.

---

### Feature: Relais par tddman

Capability : l'`Objection` de la boucle porte la marque ; le rapport nomme les graves tenues avec gravité, `<path>:<line>` et clé de la RLOQ de revue.

Acceptance Criteria : AC-GRAVEOBJECTION-2, AC-GRAVEOBJECTION-6
- Proposed to storyman : une grave retirée ne figure pas au rapport (déjà dans AC-6).

Test Approach : rejeu de la boucle sur une objection grave tenue, retirée, corrigée puis retirée ; lecture du rapport.

---

### Feature: Relais par boss

Capability : le rapport final et le Decision register de boss listent l'objection grave tranchée, la décision et sa signature ; le run continue.

Acceptance Criteria : AC-GRAVEOBJECTION-3, AC-GRAVEOBJECTION-4, AC-GRAVEOBJECTION-5
- Proposed to storyman : cas de deux graves, cas d'une RLOQ déjà répondue par Nicolas.

Test Approach : run atw d'essai sur une story avec une objection grave tenue ; vérifier la ligne du rapport final et le statut du run.

---

## 7. Critical Edge Cases

Voir la section Acceptance Criteria challenge. Tous les cas sont des situations métier proposées à storyman.

Decision (autonomous) : rien d'autre à ajouter au scope.

Rationale : les cas se traitent par la prose des trois agents.

---

## 8. Non-Functional Constraints

Decision (autonomous) : aucune contrainte de sécurité, de coût ou de performance. Une contrainte de lisibilité : la ligne du rapport tient sur une ligne, sans copier l'objection entière.

Rationale : prose d'agents, pas de service.

---

## 9. External Dependencies

Decision (autonomous) : aucune. Dépend seulement du fait que `reviewbot`, `tddman` et `boss` restent les trois points de la chaîne.

Rationale : AC-GRAVEOBJECTION-4 couvre le remplacement du rapport final.

---

## 10. Major Risks

- Le reviewer marque trop d'objections graves, le rapport perd son signal. Atténuation : critères fermés (AC non tenu, perte de données, faille), style et doublons exclus.
- La marque se perd entre deux appels du reviewer. Atténuation : la ligne `Objection` de la boucle de tddman la porte.
- La règle citant "le rapport final" fige un nom. Atténuation : AC-GRAVEOBJECTION-4.

Decision (autonomous) : ces trois risques sont traités par la rédaction de la prose, sans mécanisme de plus.

Rationale : un risque de prose se traite par une règle de prose.

---

## 11. Boundaries

Aucune API touchée : prose d'agents (`agents/reviewbot.md`, `agents/tddman.md`, `agents/boss.md`), aucun code Go ne lit la Review. Pas de figure ni de définition.

Decision (autonomous) : le contrat est la ligne `Objection O<n> <jugement> [grave] <statut>: …` entre trois agents, un format de texte lu par des agents, noté ici au niveau de la grammaire seulement.

Rationale : confirmé par un grep des trois fichiers, aucune lecture hors agents.

---

## Open Questions & Gaps

---

## Next Steps

- `rbc:storyman update grave-objections with brainstorm` : scinder AC-GRAVEOBJECTION-6 en un AC par cas, intégrer les quatre cas limites proposés, absorber les deux décisions signées.
- Puis `rbc:designman` sur la story, pour les trois fichiers d'agents.

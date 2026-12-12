---
feature: infix-grammar
infix: INFIXGRAMMAR
---
# Brainstorm : Une seule règle pour écrire un INFIX, liée au slug

Participants: bsman (autonomous)
Source: [infix-grammar.story.md](infix-grammar.story.md)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Decision (autonomous):** for review.

---

## Acceptance Criteria challenge

Verdict par AC de la story.

- AC-INFIXGRAMMAR-1: testable (grep + lecture des cinq textes), suffisant, langage métier. Le grep couvre `agents/`, `skills/`, `references/` et `go/`; il attrape aussi les deux messages d'erreur. OK.
- AC-INFIXGRAMMAR-2: testable par un test de table, suffisant sur la grammaire de l'infix. Il mêle un cas de domaine (réglage de la grammaire) et le repli sur le corps du document, déjà couvert avant la story. OK.
- AC-INFIXGRAMMAR-3: testable, une assertion sur le texte du message. OK.
- AC-INFIXGRAMMAR-4: testable, un test de table par lecteur. Les lecteurs actuels du harness acceptent `[A-Za-z0-9]` ou `[A-Z0-9]` et le tiret sépare les champs: l'AC couvre le vrai trou. OK.
- AC-INFIXGRAMMAR-5: testable par comparaison avant/après sur `features/`; il faut figer la sortie d'avant. OK.
- AC-INFIXGRAMMAR-6: testable mais composite: sept cas limites, trois règles différentes (grammaire, séparateur de clé, slug trop long). Suffisant; un découpage serait plus lisible, sans changer la couverture.
- AC-INFIXGRAMMAR-7: testable par un test de table, dans les deux sens.

Cas limites métier proposés à storyman:

- Given un slug `a-b-c` (5 caractères, 3 lettres), When on le dérive, Then la story l'accepte côté slug (5 à 18 caractères) mais son infix `A_B_C` n'a que 3 lettres et est refusé: voir Gap-INFIXGRAMMAR-1.
- Given un document existant dont l'infix de frontmatter n'est pas celui de son slug, When un nouveau document de la même hiérarchie est créé, Then le nouveau porte l'infix de son propre slug, jamais celui de son voisin.
- Given deux documents de dossiers différents dont les slugs donnent le même infix, When bulker lit leurs clés, Then chaque clé reste identifiée par son document (déjà accepté pour les clés d'entrée; à rejouer avec un underscore).
- Given un document de `__done/` dont le slug porte un chiffre, When le harness le lit, Then il est lu tel quel (couvert par AC-INFIXGRAMMAR-5, à citer explicitement).

---

## 1. Product Role

Problème: la règle de l'infix vit à six endroits et trois grammaires de code; elle ne dit rien du slug.

Décision (autonome): le changement est une règle unique, énoncée une fois dans le glossaire (`ubiquitous-language.md`), citée par les quatre autres textes, appliquée par un seul point de code par lecteur. Ce n'est pas un nouveau contrôle: aucune vérification de la bijection n'est ajoutée au CLI.

Rationale: le besoin est la cohérence du texte et la lecture des clés avec underscore; un contrôle de bijection sortirait de la story.

---

## 2. Target Audience

Décision (autonome): Nicolas, storyman et epicman (qui dérivent l'infix du slug à la création), et les lecteurs de code (`harness`, `bulker`).

Rationale: les agents appliquent la règle par la prose, le code par des regex.

---

## 3. Core Problem

Problème: `AGENT_LEVELS` ou `OPEN_QUESTION_FLOW` ne passent aucune grammaire, et la clé ne mène pas au fichier sans table de correspondance.

Décision (autonome): élargir la grammaire (underscore entre deux mots, 18 caractères) et fixer la dérivation slug vers infix pour les nouveaux documents.

Rationale: deux changements indépendants, un seul énoncé.

---

## 4. Unique Value Proposition

Décision (autonome): la clé lit le fichier: `OQ-SKYSCRAPER_WATCH-2` mène à `skyscraper-watch.*.md`.

Rationale: alternative, une table infix vers slug, écartée: une table de plus à maintenir.

---

## 5. Functional Scope

Dans le périmètre: la grammaire de l'infix (bulker et lecteurs du harness), les cinq textes, la dérivation slug vers infix et retour (test de table).

Hors périmètre: migration des infixes existants, renommage de slugs existants, alphabets non latins, contrôle automatique de la bijection.

Décision (autonome): la grammaire accepte les anciens infixes sans les migrer.

Rationale: AC-INFIXGRAMMAR-5 impose des résultats identiques sur `features/`.

---

## 6. Core Features

### Feature: Grammaire élargie de l'infix

Capability: bulker et les lecteurs de clés (`acKey`, `fixHead`, `submittedFix`, `entryHead`, `keySource`, `epicInfixRe`, `boldInfixRe`) reconnaissent un infix avec underscores, 5 lettres au moins, 18 caractères au plus.

Acceptance Criteria: AC-INFIXGRAMMAR-2, AC-INFIXGRAMMAR-3, AC-INFIXGRAMMAR-4, AC-INFIXGRAMMAR-6 (de la story)
- Proposed to storyman: Given un infix `A_B_C` (3 lettres, 5 caractères), When bulker le lit, Then il est refusé, car la règle compte des lettres, pas des caractères.

Test Approach: tests de table par lecteur, avec acceptés et refusés de l'AC-INFIXGRAMMAR-2.

---

### Feature: Dérivation slug et infix

Capability: passage du slug à l'infix et retour, avec refus des slugs hors grammaire.

Acceptance Criteria: AC-INFIXGRAMMAR-7, AC-INFIXGRAMMAR-6 (de la story)
- Proposed to storyman: Given le slug `a-b-c`, When on dérive, Then le refus dépend de Gap-INFIXGRAMMAR-1.

Test Approach: test de table sur l'aller-retour, plus les refus `agent-iteration-2` et un slug de 19 caractères.

---

### Feature: Une règle, cinq textes

Capability: les cinq textes énoncent la même règle; plus aucun « 5 to 15 » ni « 5 à 15 ».

Acceptance Criteria: AC-INFIXGRAMMAR-1 (de la story)

Test Approach: grep de non-régression sur `agents/`, `skills/`, `references/`, `go/`, relecture des cinq énoncés.

---

### Feature: Non-régression sur les documents existants

Capability: les résultats de `harness check doc` et de bulker sur `features/` ne changent pas.

Acceptance Criteria: AC-INFIXGRAMMAR-5 (de la story)

Test Approach: sortie de référence prise avant le changement, comparée après.

---

## 7. Critical Edge Cases

Voir la section « Acceptance Criteria challenge ». Le point à surveiller est le slug de 5 caractères sous 5 lettres (Gap-INFIXGRAMMAR-1).

Décision (autonome): les cas limites proposés vont à storyman, pas dans ce document.

Rationale: la story possède ses AC.

---

## 8. Non-Functional Constraints

Décision (autonome): aucun nouveau contrôle, aucun accès réseau; les regex restent ancrées. Les codes de sortie du CLI ne changent pas.

Rationale: l'API du CLI est inchangée (boundaries de la story).

---

## 9. External Dependencies

Décision (autonome): aucune. Le code est celui du module `go`, la règle est de la prose.

---

## 10. Major Risks

- Un lecteur oublié garde l'ancienne grammaire: une clé avec underscore est ignorée en silence. Parade: un test de table par lecteur (AC-INFIXGRAMMAR-4), et un grep des classes `[A-Z...]` dans `go/`.
- Les slugs existants ne portent pas tous un infix: la bijection ne vaut que pour les nouveaux documents, et personne ne la vérifie. Parade: la prose de storyman et epicman, voir OQ-INFIXGRAMMAR-2.

---

## 11. Boundaries

Décision (autonome): une seule frontière, le CLI de l'app `rbc`. La dérivation slug vers infix est un code interne de `go`, éprouvé par un test de table, sans API exposée.

Rationale: la story ne demande aucune commande nouvelle; les agents dérivent l'infix par la prose.

```likec4
specification {
  element app
  element external
  tag modified
}
model {
  author = external 'Nicolas, documents Compound'
  rbc = app {
    #modified
  }
  author -> rbc 'CLI'
}
```

- CLI API of app `rbc` — modified

```
rbc harness check doc     inchangé: accepte `AC-AGENT_LEVELS-1`; mêmes codes de sortie
rbc harness check fixes   inchangé: accepte `FIX-AGENT_LEVELS-1`
rbc bulker ...            inchangé: infix de frontmatter 5 lettres au moins, 18 caractères au plus
```

Noms réels du code touchés: `infixGrammar`, `keySource`, `epicInfixRe`, `boldInfixRe` (bulker); `acKey`, `fixHead`, `submittedFix`, `entryHead` (harness). Dépendances: le harness et bulker n'en partagent pas la grammaire aujourd'hui; la story ne dit pas s'ils la partagent demain, ce qui est un détail du design.

---

## Open Questions & Gaps

---

## Next Steps

- `rbc:storyman update infix-grammar with brainstorm`: reprendre les cas limites proposés et arbitrer Gap-INFIXGRAMMAR-1.
- Relever en design les classes de caractères des lecteurs (`go/internal/bulker`, `go/internal/harness`) et leur partage éventuel.

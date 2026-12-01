---
lastUpdate: '2026-12-01'
feature: definition-of-done
infix: DEFINITIONDONE
---

# Brainstorm : definition-of-done

Participants: bsman (autonomous)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Décision (autonome):** for review.

Terrain relu : agent-levels, drop-archiman, remove-boundaries-gate, tdd-review-loop et submit-with-fix sont SUBMITTED. Lu dans le code : `agents/donebot.md` §1 Finished and tested (la liste la plus large, avec la ligne `Checkbot: green <sha>`, le fix ouvert par `rbc harness check fixes`, et le texte « a deliberate duplication »), `agents/storyman.md` §done (« the only definition of the criteria », « duplication accepted », merge sur la branche d'intégration, lancement de checkbot, fix ouvert), `agents/epicman.md` mode 3 (lit storyman §done, outils sans Agent), `skills/commit/SKILL.md` l. 25, `ubiquitous-language.md` (AC définis, aucune entrée Definition of Done).

---

## Acceptance Criteria challenge

La story est écrite avant les cinq stories livrées : ses mots sont périmés, ses AC tiennent encore. Verdicts :

- AC-DEFINITIONDONE-1 : testable (grep des critères dans `agents/`). Insuffisant tel quel : la liste vit aujourd'hui à deux endroits qui divergent, storyman §done (merge sur la branche d'intégration, checkbot lancé) et donebot §1 (design IMPLEMENTED, aucune entrée ouverte, epic, ligne `Checkbot: green`). Le critère « commit du submit sur la branche d'intégration » de la story n'existe pas chez donebot : la liste unique doit l'absorber, avec la règle de lecture de la branche d'intégration.
- AC-DEFINITIONDONE-2 : « rbc:doneman » est devenu `rbc:donebot`. « Même verdict » est vrai seulement si les trois savent évaluer chaque critère ; ce n'est pas le cas du critère tests (voir Gap-DEFINITIONDONE-1). Le verdict de donebot d'un candidat sans ligne `Checkbot: green` est « Launch: rbc:checkbot », pas un échec : à nommer dans l'AC.
- AC-DEFINITIONDONE-3 : testable (lecture de `skills/commit/SKILL.md`). Suffisant.
- AC-DEFINITIONDONE-4 : testable par lecture de la prose de storyman. Suffisant. Déjà vrai pour le template ; reste la règle d'écriture.
- AC-DEFINITIONDONE-5 : déjà vrai à la lecture du dépôt (seuls les `__done/`, les fixtures Go et l'epic citent « Definition of done »). À garder comme garde-fou ; aucun travail attendu.
- AC-DEFINITIONDONE-6 : fourre-tout de cinq cas dans un seul AC, difficile à tester d'un bloc. Le cas « scan de doneman » se lit « scan de donebot » et se heurte à la ligne `Checkbot`. Le cas « DONE forcé » est flou face à donebot (Gap/OQ ci-dessous).

Cas limites métier proposés à storyman :

- Given une feature sans ligne `Checkbot: green <sha>` dans le prompt, When le scan de donebot la rencontre, Then elle n'est ni archivée ni refusée : donebot rend `Launch: rbc:checkbot after <paths>` et le verdict final vient à la relance.
- Given un `Checkbot: green <sha>` dont le sha n'est plus HEAD, When donebot vérifie, Then il refuse comme absent (tests périmés).
- Given une story SUBMITTED dont le commit n'existe que sur une branche non mergée, When la liste est appliquée (storyman, epicman ou donebot en scan), Then le critère merge échoue, et le scan de donebot n'archive pas.
- Given une story DONE hors `__done/` portant un fix ouvert, When donebot l'archive, Then elle est archivée et les clés ouvertes sont nommées dans le rapport (règle de submit-with-fix, à garder dans la liste).
- Given une story ancienne avec une section Definition of done, When bsman ou designman la lisent, Then ils nomment le `rbc:storyman update` à lancer sans bloquer (déjà dans AC-6, à garder).
- Given une story sans entrée `## Documentation updates`, When la liste est appliquée, Then le critère documentation passe à vide (à confirmer par storyman).

---

## 1. Product Role

Une règle unique de passage à DONE, lue par trois appelants. Ce n'est pas un nouvel agent, ni un contrôle Go.

**Décision (autonome):** la liste vit dans donebot §Finished and tested, en prose, lue avec Read par storyman et epicman.

**Rationale:** donebot est l'agent qui archive ; il la refait déjà, c'est la plus complète et celle que le scan atteint sans passer par storyman.

---

## 2. Target Audience

Nicolas (PO), et les agents qui appliquent la liste : storyman done, epicman done, donebot, boss en atw.

**Décision (autonome):** aucune persona supplémentaire.

**Rationale:** l'outil est interne au plugin.

---

## 3. Core Problem

**Problème:** deux listes divergentes (storyman §done, donebot §1), annoncées « duplication accepted » ; et la Definition of Done se confond avec les AC au submit.

**Options considérées:**
- Garder storyman comme source : déjà la source lue par epicman, mais donebot l'étend et le scan n'y passe pas.
- Un fichier de référence neutre : une troisième liste de plus à maintenir.

**Décision (autonome):** donebot, comme la story le décide.

**Rationale:** le moins de déplacement, et la liste la plus complète y est déjà.

---

## 4. Unique Value Proposition

Un seul verdict, quel que soit l'appelant ; un changement de règle touche un fichier.

**Décision (autonome):** rien à ajouter.

**Rationale:** c'est le gain de la story.

---

## 5. Functional Scope

Dedans : fusion des deux listes dans donebot §1, renvois de storyman §done et epicman mode 3, ligne de `commit`, règle d'écriture des AC, entrée UL.

Dehors : contrôle Go, renommage de statuts, fixtures et `__done/`. La mécanique d'orchestration reste chez storyman : écrire DONE, lancer checkbot puis donebot avec `Checkbot: green <sha>`.

**Décision (autonome):** storyman §done garde la séquence (précondition, branche d'intégration lue, lancement de checkbot, écriture des clés de statut, refus et forçage) mais plus la liste des critères.

**Rationale:** la séquence est du pilotage, pas un critère ; la ligne de passage est « tous les critères de donebot §1 ».

---

## 6. Core Features

### Feature : Liste unique dans donebot

**Capability:** donebot §1 porte tous les critères : statut, merge sur la branche d'intégration (avec sa règle de lecture), design IMPLEMENTED, documentation au passé, aucune entrée ouverte, epic en Done, ligne `Checkbot: green` égale à HEAD, aucun fix ouvert (`rbc harness check fixes`).

**Acceptance Criteria:** AC-DEFINITIONDONE-1, AC-DEFINITIONDONE-2 (verdicts ci-dessus).
- Proposed to storyman : cas merge non mergé et sha périmé, ci-dessus.

**Test Approach:** grep de recopie (aucun critère listé hors donebot), lecture croisée des trois agents sur une story d'essai SUBMITTED, une LANDED, une DONE.

---

### Feature : Lecture sans recopie

**Capability:** `rbc:storyman done` et `rbc:epicman done` lisent donebot §1 avec Read.

**Acceptance Criteria:** AC-DEFINITIONDONE-1, AC-DEFINITIONDONE-2.

**Test Approach:** grep de « duplication accepted » et « deliberate duplication » : zéro résultat ; rejouer storyman done et epicman done sur la même story, même verdict.

---

### Feature : Soumission au nom des AC

**Capability:** `skills/commit/SKILL.md` propose `rbc:storyman submit` quand les AC semblent tenus.

**Acceptance Criteria:** AC-DEFINITIONDONE-3.

**Test Approach:** relecture de la ligne.

---

### Feature : Refus d'une section Definition of done, et entrée UL

**Capability:** règle de prose de storyman (puces → AC ou contexte) ; entrée Definition of Done distincte d'AC dans `ubiquitous-language.md`.

**Acceptance Criteria:** AC-DEFINITIONDONE-4, AC-DEFINITIONDONE-5.

**Test Approach:** storyman update sur un texte d'essai portant une section Definition of done ; grep des stories hors `__done/`.

---

## 7. Critical Edge Cases

Voir la section Acceptance Criteria challenge. Retenus : le critère tests dont epicman ne peut pas lancer l'agent, le scan sans ligne `Checkbot`, le merge absent de donebot, le DONE forcé face à donebot.

**Décision (autonome):** le scan sans ligne `Checkbot` rend `Launch: rbc:checkbot after <paths>`, comme donebot le fait déjà.

**Rationale:** la convention existe ; elle rend le verdict identique sans lancer d'agent depuis donebot, qui n'en appelle aucun.

---

## 8. Non-Functional Constraints

Prose seulement, pas de coût d'exécution ajouté. La liste doit rester lisible sans lire storyman ; chaque critère en échec est nommé.

**Décision (autonome):** une puce par critère, un nom court réutilisé par les trois sorties.

**Rationale:** AC-2 exige que la sortie nomme chaque critère en échec.

---

## 9. External Dependencies

`git merge-base --is-ancestor`, `rbc harness check fixes`, la ligne `Checkbot: green <sha>` de checkbot. Rien d'externe.

**Décision (autonome):** aucune dépendance nouvelle.

**Rationale:** tout existe depuis agent-levels et submit-with-fix.

---

## 10. Major Risks

- Dérive des trois lecteurs : atténuée par la lecture sans recopie.
- Perte du critère merge si la fusion oublie qu'il n'est pas chez donebot : relecture de la liste de storyman §done contre le résultat.
- Dependances obsolètes de la story : Dep 1 et Dep 2 sont levées (agent-levels et submit-with-fix livrés) ; la story se réécrit au nom de donebot et de checkbot.

**Décision (autonome):** la story est à reprendre par `rbc:storyman update definition-of-done avec brainstorm` (noms, deps, AC-2, AC-6, liste).

**Rationale:** c'est une action d'agent, nommée dans les Next Steps.

---

## 11. Boundaries

Zoom : packages du plugin, prose seulement. Les noms existent dans le code : `agents/donebot.md`, `agents/storyman.md`, `agents/epicman.md`, `skills/commit/SKILL.md`, `skills/compound-routine/references/ubiquitous-language.md`.

```
  Arrow = reads, from client to the text it uses.

  package `agents` [modified: definition-of-done]
      donebot §Finished and tested  <---- storyman §done
                                   <---- epicman mode 3
  package `skills` [modified: definition-of-done]
      commit, ubiquitous-language
```

### library API of package `agents` — modified

Client code : `rbc:storyman done`, `rbc:epicman done`, le scan de `rbc:donebot`.

```ts
type DoneVerdict, FailedCriterion

interface DefinitionOfDone {
  /** liste unique de donebot, une puce par critère */
  check(feature: string): DoneVerdict;
}
```

Sketch de prose : donebot est la définition, storyman et epicman la lisent, la dépendance va des deux vers donebot, jamais l'inverse (donebot n'appelle aucun agent).

### library API of package `skills` — modified

`commit` : proposition de submit au nom des AC. `ubiquitous-language.md` : entrée Definition of Done.

---

## Open Questions & Gaps

---

## Next Steps

- Lancer `rbc:storyman update definition-of-done avec brainstorm` : noms donebot et checkbot, Dep 1 et Dep 2 levées, AC-2 et AC-6 resserrés (scan sans ligne `Checkbot`, merge non mergé, sha périmé), AC-6 éclaté si possible.
- Ordre du design : fusionner d'abord la liste dans donebot §1 (merge sur la branche d'intégration inclus), puis réduire storyman §done à la séquence et epicman mode 3 à la lecture.
- Batch B12 de l'epic bloqué par cette story : à relire une fois la story reprise.

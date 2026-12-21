# Brainstorm : En ATW, le Boss répond à toute RLOQ

Date : 2026-11-28
Participants : bsman (autonomous)
**Infix :** RLOQATW
Source : [story](./rloq-atw.story.md), [epic](../../harness.epic.md), [plan](../../plan-action-boss.md), designs et stories amont : stop-list, decision-register (design approuvé), atw-instructions (story seule)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Décision (autonome):** for review.

---

## Acceptance Criteria challenge

Verdict par AC de la story.

- AC-RLOQATW-1: testable (Resolution signée + ligne `D<n>` aux trois champs). Suffisante pour story, brainstorm, design. Le mot « épique » y entre sans critère : voir Gap-RLOQATW-5.
- AC-RLOQATW-2: testable. Ne dit pas ce que deviennent les autres entrées du run quand une seule s'arrête : voir l'edge case 2.
- AC-RLOQATW-3: testable, mais elle contredit decision-register (AC-DECISIONREG-3) : « c'est un arrêt » sans condition, alors que le design dit arrêt sur un motif de la liste, sinon le coût est réévalué. Voir Gap-RLOQATW-4.
- AC-RLOQATW-4: testable seulement comme un parcours de fichiers (grep des phrases connues, plus rejeu baseline) ; « aucune phrase » n'est pas démontrable en langage métier. À reformuler en : les phrases listées dans la story ont disparu du chemin ATW de chaque skill nommé.
- AC-RLOQATW-5: testable, suffisante.
- AC-RLOQATW-6: testable par relecture d'une épique rejouée ; dépend du périmètre des RLOQ d'épique (Gap-RLOQATW-5).
- AC-RLOQATW-7: quatre cas dans un seul AC ; à scinder pour qu'un test échoue en nommant le cas. Les quatre cas sont couverts par les règles actuelles de `boss-method` (§Sorting Open Questions : Resolution remplie jamais réécrite, `- Rloq:` jamais touchée, `lgtm (<agent>)` contre un AC en tête de rapport, deux tours de repli).

Business edge cases proposés à storyman (Given/When/Then) :

1. Given une épique lancée en PMF, When une RLOQ de l'épique est pendante, Then le Boss la traite comme en ATW (PMF implique ATW), avec la même ligne de registre.
2. Given un arrêt sur une entrée (motif 4, par exemple), When le run s'arrête, Then les entrées déjà signées gardent leur signature et leur ligne de registre, les entrées non décidées restent vides et le rapport les liste avec le numéro du motif.
3. Given une RLOQ dont la Proposition contredit un AC de la story, When le Boss la traite en ATW, Then il ne la retient pas ; il retient une autre option ou s'arrête sur le motif 4, jamais une signature qui défait l'AC.
4. Given un Gap avec `- Rloq: true` (et non une OQ), When le Boss le traite en ATW, Then le même chemin s'applique : signature et ligne de registre.
5. Given un Boss repris après interruption entre l'écriture de la ligne `D<n>` et celle de la Resolution, When il reprend, Then il remplit la Resolution d'après la ligne existante et n'écrit pas de seconde ligne (R-DECISIONREG-23).
6. Given une RLOQ pendante d'un document que le run n'a pas touché (story hors batch lancé), When le Boss tourne, Then il n'y répond pas.

---

## 1. Product Role

Problème : en ATW, la règle « seul l'humain remplit une RLOQ » est répétée dans cinq skills et pèse plus lourd que l'exception ATW dite une fois.

Ce que c'est : une réécriture de consignes (texte) pour que le chemin ATW traite toute RLOQ comme une décision du Boss, tracée au registre. Ce que ce n'est pas : du code, un nouveau mode, un nouveau statut, la suppression de `boss prepare` (OQ-RLOQATW-3, déjà repliée).

**Décision (autonome):** une règle de réponse écrite une fois pour ATW, des phrases de sous-agents rendues neutres vis-à-vis du mode.

**Rationale:** la règle générale gagne parce qu'elle est répétée ; la contre-règle doit n'avoir qu'un endroit.

---

## 2. Target Audience

Nicolas, qui lance `boss atw` / `boss pmf` et ne veut être sollicité que sur les sept motifs. Contrainte : le mode rloq (défaut) ne change pas.

**Décision (autonome):** pas d'autre persona ; les sous-agents sont des lecteurs de texte, pas des utilisateurs.

**Rationale:** story texte seul, un seul lecteur humain.

---

## 3. Core Problem

Sur une longue session, le Boss s'arrête sur des RLOQ : « RLOQ pour l'humain » (cinq occurrences) contre « atw décide » (une).

Options considérées :
- Option A : ajouter des « sauf en ATW » dans chaque skill. Cinq exceptions à tenir à jour ; la phrase générale reste la plus lourde.
- Option B : rendre la phrase des sous-agents mode-neutre (« la Resolution naît vide ; la réponse vient de l'humain ou, en ATW, du Boss »), et mettre le protocole de réponse à un seul endroit.

**Décision (autonome):** option B (OQ-RLOQATW-7 pour l'endroit).

**Rationale:** aucun sous-agent ne remplit une RLOQ ; seul le Boss le fait, donc le sous-agent n'a pas besoin de connaître le mode pour cette phrase.

---

## 4. Unique Value Proposition

Une RLOQ décidée en ATW laisse une trace contestable (D-line : décision, pourquoi, coût, confiance) au lieu d'un arrêt ou d'une signature muette. Contre l'alternative « tout demander » : le coût d'interruption ; contre « signer sans trace » : plus de relecture avant merge.

**Décision (autonome):** la valeur est l'autonomie tracée, pas l'autonomie seule.

**Rationale:** le registre est la contrepartie voulue par le plan (action 2).

---

## 5. Functional Scope

Dedans :
- Le Boss répond à chaque RLOQ de la story, du brainstorm, du design ; aux RLOQ de l'épique du batch lancé (Gap-RLOQATW-5).
- Le pourquoi et le coût vont dans la ligne `D<n>` ; la Resolution garde `lgtm (boss atw)[ : <option>]`.
- L'arrêt cite le numéro du motif.
- Retrait des phrases « pour l'humain » du chemin ATW.

Dehors :
- Le chemin rloq.
- La suppression de `boss prepare`.
- La liste des motifs (stop-list), le format du registre (decision-register), la consigne `atw.md` et la ligne de mode (atw-instructions).
- Les sections de `SKILL.md` que reintegration-steps réécrit.
- Les phrases de `tddman-method` (aucune phrase RLOQ n'y est).

**Décision (autonome):** périmètre de la story inchangé, avec le Gap-RLOQATW-5 pour l'épique.

**Rationale:** les autres stories de B2 et B3 possèdent le reste.

---

## 6. Core Features

### Feature: Réponse du Boss à une RLOQ

**Capability:** le Boss retient une option, l'écrit dans la Resolution et consigne la ligne `D<n>` avant la Resolution.

**Acceptance Criteria:** AC-RLOQATW-1, AC-RLOQATW-6, AC-RLOQATW-7 (verdicts ci-dessus)
- Proposé à storyman : edge cases 1, 3, 4, 5, 6.

**Test Approach:** rejeu sur l'épique rejouable de harness-baseline (compte des arrêts hors liste, lecture du registre) ; lecture de contrôle des Resolutions d'une épique ATW terminée.

---

### Feature: Arrêt sur motif

**Capability:** une entrée qui tombe dans un motif reste vide, l'arrêt porte le numéro du motif, Nicolas reçoit cette seule question.

**Acceptance Criteria:** AC-RLOQATW-2, AC-RLOQATW-3 (conflit : Gap-RLOQATW-4)
- Proposé à storyman : edge case 2.

**Test Approach:** cas de rejeu avec une RLOQ irréversible (motif 1) ; un coût `touches-outside` sans motif, qui doit donner une réévaluation.

---

### Feature: Retrait des phrases « pour l'humain »

**Capability:** les sentences de `open-question`, `relevant-oq`, `storyman-method`, `bsman-method`, `designman-method`, `epicman-method` se lisent pareil en rloq et en ATW.

**Acceptance Criteria:** AC-RLOQATW-4, AC-RLOQATW-5

**Test Approach:** grep des phrases listées dans la story sur les fichiers nommés ; lecture du chemin rloq avant/après (rien ne change).

---

## 7. Critical Edge Cases

Voir la section « Acceptance Criteria challenge », six cas proposés à storyman.

**Décision (autonome):** aucun cas de plus ; les validations d'entrées sont hors sujet.

**Rationale:** les cas métier tiennent dans les six.

---

## 8. Non-Functional Constraints

- Texte seul, aucun contrôle code : aucun coût d'exécution, aucun secret.
- Cohérence : le chemin rloq reste identique (AC-RLOQATW-5).
- Lisibilité : la règle d'ATW ne doit pas dépasser son poids actuel dans le prompt du Boss, d'où un seul endroit.
- Ordre de livraison : après stop-list, decision-register (B2) et atw-instructions (B3) ; les trois éditent aussi `SKILL.md`, dont §Sorting Open Questions : rloq-atw s'applique sur le texte déjà modifié.

**Décision (autonome):** aucune contrainte de plus.

**Rationale:** story texte, risques portés par les dépendances.

---

## 9. External Dependencies

- stop-list : le fichier `skills/boss-method/references/stop-list.md` et ses numéros.
- decision-register : la ligne `D<n>` aux trois champs, ses trois coûts, son lecteur Go (pas utilisé ici).
- atw-instructions : `references/atw.md`, la ligne `Mode: atw`.
- reintegration-steps : autres sections de `SKILL.md` ; ne pas écrire dedans.

**Décision (autonome):** les dépendances sont des fichiers de prompt, pas d'API.

**Rationale:** rien d'externe au dépôt.

---

## 10. Major Risks

- Le Boss signe trop vite une réponse chère : parade = coût obligatoire à trois niveaux, `touches-outside` interdit à l'écriture.
- Les sous-agents continuent de rendre des questions en attente : traité par atw-instructions ; ici la phrase mode-neutre évite une contradiction.
- Conflit d'édition de `SKILL.md` entre quatre stories : ordre B2, B3, B4.
- Réponse du Boss sur une RLOQ d'épique qui engage l'épique entière : Gap-RLOQATW-5.

**Décision (autonome):** risques portés par les entrées ouvertes et l'ordre des lots.

**Rationale:** pas de mécanisme nouveau à ajouter.

---

## 11. Boundaries

Zoom : les skills touchés. Tout est du texte lu par un agent ; aucune API de code.

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: the skills touched by this story. No loop.

  skills `storyman-method`, `bsman-method`, `designman-method`,
         `epicman-method`  [modified: one RLOQ sentence each]
      │
      │ library (the format they write)
      ↓
  skill `open-question` [modified: Rules, Resolution sentence]
  skill `relevant-oq`   [modified: one sentence]

  skill `boss-method` [modified: §Sorting Open Questions, references/atw.md]
      │                    │
      │ library (sorts)    │ file format (stop-list.md, decision-register.md)
      ↓                    ↓
  skill `relevant-oq`   skill `boss-method` references [existing or new in B2/B3]
```

### library API of skill `open-question` — modified

Client code: storyman, bsman, designman, epicman, boss.

```ts
// the Resolution sentence, same in rloq and atw
type Resolution = "" | "lgtm" | "lgtm (<agent>)" | "lgtm (<agent> <mode>)[ : <option>]" | string
// born empty; filled by the human or, in atw, by boss
```

### file format API of skill `boss-method` — modified

Client code: the Boss; Nicolas reads the register and the report.

```
Resolution: lgtm (boss atw)[ : <option, one line>]
- D<n> — atw <key> — <file> — decided: … Why: … Cost-if-wrong: … Confidence: …   (format of decision-register)
stop: motive <1..7> + detail in the report, Resolution stays empty
```

Les noms sont ceux du code existant (`lgtm (boss atw)`, `decisions-and-questions.md`) ; la ligne `D<n>` et `references/atw.md` sont nouveaux (B2, B3). Les dépendances vont des skills de sous-agents vers `open-question`, et du Boss vers `relevant-oq` et ses références : aucune boucle.

**Décision (autonome):** deux blocs, pas de nouvelle API.

**Rationale:** la story ne crée aucun type ni contrat de code.

---

## Open Questions & Gaps

---

## Next Steps

- `rb-compound:storyman update rloq-atw avec brainstorm` : replier les edge cases proposés, scinder AC-RLOQATW-7, reformuler AC-RLOQATW-4, corriger AC-RLOQATW-3 selon Gap-RLOQATW-4.
- Arbitrer Gap-RLOQATW-4 et Gap-RLOQATW-5 avant le design.
- Écrire le design après stop-list, decision-register et atw-instructions (B2, B3) : il édite `SKILL.md` §Sorting Open Questions déjà modifié par eux.

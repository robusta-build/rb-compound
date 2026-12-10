---
lastUpdate: '2026-12-10'
feature: resolved-key
infix: RESOLVEDKEY
---
# Brainstorm : La clé `resolved`

Participants: bsman (autonomous)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Décision (autonome):** for review.

Source: `features/agent-iteration-2/resolved-key/resolved-key.story.md`. Projet français: labels en français, corps en anglais.

---

## Acceptance Criteria challenge

- AC-RESOLVEDKEY-1: testable (clé écrite après `branch`, `reintegration` jamais écrite). Contradiction avec AC-RESOLVEDKEY-2 sur le cas « rien porté », voir Gap-RESOLVEDKEY-1.
- AC-RESOLVEDKEY-2: testable, en langage métier. Couvre tous les types de source. Le « octet pour octet » est vérifiable par diff. Reste ambigu sur `resolve … with brainstorm`.
- AC-RESOLVEDKEY-3: testable. Le cas « les deux clés » est bien posé. Manque le cas d'une valeur ancienne illisible (voir edge cases).
- AC-RESOLVEDKEY-4: testable, la porte garde ses faits. Le « brainstorm non commité compte pour aujourd'hui » est précis; le cas hors git manque.
- AC-RESOLVEDKEY-5: testable par grep (`reintegration` absente hors lecture, fixture, `features/`). Suffisant.
- AC-RESOLVEDKEY-6: dense (six cas dans une phrase). Testable cas par cas, mais mal lisible: à découper en Given/When/Then par cas si storyman le juge utile.
- AC-RESOLVEDKEY-7: testable par grep sur `lastUpdate` dans le code et les documents du projet. L'ampleur (environ deux cent cinquante documents, archives comprises) est un risque d'exécution, pas un défaut du critère.

Edge cases métier proposés à storyman:

- Given une story portant `reintegration: 'pas-une-date'`, When elle est lue, Then la clé est illisible comme n'importe quelle date invalide et le prochain resolve écrit `resolved`.
- Given un brainstorm jamais commité (nouveau fichier), When la porte tourne, Then sa date est aujourd'hui, comme un brainstorm modifié non commité.
- Given un repo sans historique git (copie sans `.git`), When la porte tourne, Then elle échoue sur un fait nommé, sans planter.
- Given un resolve le même jour que le commit du brainstorm, When la porte compare, Then `resolved` égale à la date du brainstorm passe (comparaison stricte « plus ancienne »).
- Given une story relue par un outil tiers qui ajoute sa clé, When rbc réécrit la story, Then la clé tierce reste octet pour octet à sa place relative.

---

## 1. Product Role

Problem: la clé `reintegration` nomme un artefact (le brainstorm) alors que le fait est un resolve, toutes sources confondues.

Décision (autonome): `resolved` est une métadonnée de story, la date du dernier resolve; ce n'est ni un journal ni un statut.

Rationale: une date unique suffit à la porte avant le design; l'historique est dans git et les logs.

---

## 2. Target Audience

Décision (autonome): Nicolas, boss (client de la porte), les agents storyman et epicman, et les projets suivis par Rooftop qui portent déjà `reintegration`.

Rationale: la lecture synonyme évite toute migration en masse chez eux.

---

## 3. Core Problem

Problem: nom trompeur, et une `lastUpdate` obligatoire que seule la porte lit, sans que l'édition manuelle la fasse bouger.

Options considérées:
- Renommer seulement: laisse une clé morte obligatoire.
- Renommer et retirer `lastUpdate` du code: choix de la story.

Décision (autonome): suivre la story, les deux changements ensemble.

Rationale: la porte lit déjà la date git du brainstorm, `lastUpdate` n'a plus de lecteur.

---

## 4. Unique Value Proposition

Décision (autonome): un nom aligné sur le verbe `resolve`, une porte fondée sur git (fiable), et un schéma qui tolère les clés inconnues, donc ouvert aux outils tiers.

Rationale: RBC reste une base que d'autres outils étendent sans conflit.

---

## 5. Functional Scope

In: clé `resolved` (lecture de `reintegration` en synonyme), porte `rbc harness check resolved`, retrait de `lastUpdate` du schéma, des agents, des templates et des documents de rb-compound, avertissement sur clé inconnue, prose (agents, references, archi, README).

Out: migration en masse des projets suivis; réécriture des stories SUBMITTED, LANDED, DONE; réécriture de l'historique sous `features/`; alias CLI `check reintegration`.

Décision (autonome): périmètre de la story tel quel.

Rationale: pas de migration forcée, la lecture synonyme absorbe l'existant.

---

## 6. Core Features

### Feature: Clé `resolved` écrite par tout resolve

Capability: `resolved: '<date>'` après `branch`, écrite quand au moins une entrée answered est portée, quelle que soit la source.

Acceptance Criteria: AC-RESOLVEDKEY-1, AC-RESOLVEDKEY-2 (contradiction, voir Gap-RESOLVEDKEY-1)
- Proposed to storyman: Given un resolve sans entrée answered, When il se termine, Then la story est identique octet pour octet (sauf `with brainstorm`, selon l'arbitrage du Gap).

Test Approach: tests Go du writer de frontmatter (ordre, guillemets, absence de réécriture) et scénarios d'agent sur fixtures de stories.

---

### Feature: Lecture de l'ancienne clé

Capability: `reintegration` se lit comme `resolved`, remplacée au prochain resolve qui écrit, ignorée sur SUBMITTED, LANDED, DONE.

Acceptance Criteria: AC-RESOLVEDKEY-3, AC-RESOLVEDKEY-6
- Proposed to storyman: Given une story portant `reintegration` et `resolved`, When un resolve l'écrit, Then `resolved` est mise à jour et `reintegration` disparaît.

Test Approach: tests Go de lecture/écriture avec fixture ancienne clé, cas des deux clés, cas status terminal.

---

### Feature: Porte `resolved` avant le design

Capability: mêmes faits qu'aujourd'hui, date du brainstorm lue dans git.

Acceptance Criteria: AC-RESOLVEDKEY-4
- Proposed to storyman: Given un repo sans git, When la porte tourne, Then elle échoue avec un fait nommé.

Test Approach: tests Go avec repo git temporaire (commit, modifié non commité, non suivi) et sortie `rbc harness check resolved`.

---

### Feature: Retrait de `lastUpdate` et tolérance des clés inconnues

Capability: schéma sans `lastUpdate`; clé inconnue lue, conservée, avertie, exit 0.

Acceptance Criteria: AC-RESOLVEDKEY-6, AC-RESOLVEDKEY-7
- Proposed to storyman: Given un frontmatter avec une clé tierce, When `rbc frontmatter check` tourne, Then un avertissement et exit 0.

Test Approach: tests Go sur le check et tous les writers (aller-retour octet pour octet); grep de `lastUpdate` dans `go/`, `agents/`, `skills/`, `references/`, et dans les documents du projet.

---

### Feature: Prose alignée

Capability: agents, references, templates, archi et README écrivent `resolved`.

Acceptance Criteria: AC-RESOLVEDKEY-5
Test Approach: grep `reintegration` hors lecture, fixture et `features/`.

---

## 7. Critical Edge Cases

Voir la section Acceptance Criteria challenge. Retenus: valeur illisible, brainstorm non suivi par git, repo sans git, même jour, clé tierce.

Décision (autonome): les cas sont proposés à storyman, aucun n'ajoute de `R-`.

Rationale: le story possède ses AC.

---

## 8. Non-Functional Constraints

- Compatibilité: aucune cassure des projets suivis (lecture synonyme, clés inconnues tolérées).
- Octet pour octet: tout écrivain conserve les clés inconnues, garantie donnée aux outils tiers.
- Performance: un `git log -1` par porte, négligeable.
- Sécurité: git appelé sans shell, chemin passé en argument (déjà le cas via `rawGit`).

Décision (autonome): garder `rawGit` pour la date du brainstorm.

Rationale: l'appel git existe déjà dans la porte.

---

## 9. External Dependencies

- `git` à l'exécution de la porte (déjà requis par le repli actuel).
- Les projets suivis par Rooftop, qui portent l'ancienne clé.

Décision (autonome): git devient la seule source de date; pas de repli sur le frontmatter.

Rationale: `lastUpdate` disparaît, un repli la ferait revivre.

---

## 10. Major Risks

- Retrait de `lastUpdate` de environ deux cent cinquante documents, archives comprises: grosse édition mécanique, risque de toucher `features/frontmatter/` (autre session) et de casser des frontmatters. Mitigation: grep de contrôle et `rbc frontmatter check` après coup.
- Date de granularité jour: un resolve et un commit le même jour passent la porte; accepté.
- Oubli d'une occurrence de `reintegration` dans la prose: couvert par le grep d'AC-5.

Décision (autonome): faire le retrait de `lastUpdate` en dernier, après le code, pour garder les tests Go verts à chaque étape.

Rationale: le schéma doit d'abord tolérer la clé inconnue avant que les documents la perdent.

---

## 11. Boundaries

```likec4
specification {
  element app
  element module
  element package
  element external
  tag new
  tag modified
  tag deleted
}
model {
  boss = external 'boss (agent)'
  go = module {
    #modified
  }
  boss -> go 'CLI'
}
```

- CLI API of module `go` (`rbc`) — modified

Client code: `boss` (agent, prose).

```
rbc harness check resolved <story path>
  exit 0 passes, 1 a fact fails, 5 invalid usage
  stdout: one line per failed fact, reasons name `resolved`
rbc harness check reintegration <story path>   removed from the docs
rbc frontmatter check <path>
  unknown key: warning, exit code unchanged
```

Dépendances: `boss` appelle `rbc`; `rbc` appelle `git`; rien ne dépend de `boss`. Noms réels vus dans le code: `CheckReintegration`, `BrainstormPath` (package `harness`), `schema.go`, `write.go` (package `frontmatter`), renommage interne laissé à designman.

---

---

## Next Steps

- storyman: `rbc:storyman update resolved-key with brainstorm` pour arbitrer Gap-RESOLVEDKEY-1, ajouter les cinq edge cases et le cas hors git.
- designman: fixer le nom interne du package de la porte, l'ordre de livraison (code d'abord, retrait de `lastUpdate` des documents en dernier), le contrôle `rbc frontmatter check` après coup.

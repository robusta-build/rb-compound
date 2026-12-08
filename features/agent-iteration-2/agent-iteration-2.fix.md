---
lastUpdate: '2026-12-08'
owner: agent-iteration-2.epic.md
infix: AGENTLEAN
status: OPEN
---

# Fix : Agents plus légers à relire sur une grande epic

## FIX-AGENTLEAN-1 — Storyman traduit le header Acceptance Criteria (P2)

### Problem

Le header `Acceptance Criteria` est identique dans les deux séries et ne se traduit jamais. Storyman l'écrit `Critères d'acceptation` dans une story française, et `harness check doc` échoue.

### Context

    harness check doc : missing section Acceptance Criteria

Vu trois fois sur epic/agent-iteration, chaque fois réparé par une relance de storyman :

- 2026-12-06, boss-update submit : `### Critères d'acceptation` dans la story condensée.
- 2026-12-08, token-diet split (22c5f9a) : `## Critères d'acceptation` dans lean-epic, lean-reading, boundaries-likec4.
- 2026-12-08, boss atw agent-iteration-2 : échec sur les trois stories, une relance par story (D2 de decisions-and-questions.md).

Les sources sont en anglais : headers.md (liste des headers non traduits), story.template.md (lignes 38 et 101), storyman.md (ligne 245), doc.go (lignes 28, 36). Seul boss lance le contrôle : une story écrite hors boss garde le mauvais header jusqu'au prochain passage de boss.

### Intended fix

Storyman recopie les headers fixes tels quels depuis le template. Il lance `harness check doc <story>` avant de rendre la main, pour que l'erreur ne quitte pas storyman.

### Resolution proposal

- Retenu : règle explicite dans storyman (headers fixes verbatim) plus contrôle `harness check doc` en fin de run ; coût : un appel par story.
- Écarté : accepter `Critères d'acceptation` dans doc.go, car headers.md range ce header parmi les identiques aux deux séries.
- Contrainte : le contrôle doit tourner aussi hors boss.
- Arbitrage (Nicolas, 2026-12-08) : il n'y a aucun doute là-dessus. Le bon terme est "Acceptance Criteria" en anglais. Les documents ayant un autre headers sont faux et devront être corrigé. De plus il faut éviter que rbc reproduise cette traduction. Ca n'a jamais été le cas jusqu'à présent

- Fixed: 2026-12-08 

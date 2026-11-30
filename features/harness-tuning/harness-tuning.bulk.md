# Epic HARNESSREPLAY

**Last update:** 2026-11-28
**Epic:** harness-tuning

3 entries across 2 documents: 0 gaps, 3 open questions.
0 filled Resolutions ready for `bulker resolve`, 3 pending.

## Story HARNESSREPLAY

### Story OQ (harness-replay/harness-replay.story.md)

Open Questions:

- OQ-HARNESSREPLAY-1: Quel budget de modèle par rejeu, et le rejeu tourne-t-il à la main ou en CI ?
- Proposition: à la main, une fois par changement du Boss, sur l'épique choisie par harness-baseline.
- Rationale: un rejeu complet coûte des sessions de modèle ; seul Nicolas connaît le budget.
- Rloq: true
- Resolution:

- OQ-HARNESSREPLAY-2: Qu'est-ce qu'un ruling « annulé après coup » : remplacé par un ruling postérieur, ou défait par Nicolas ?
- Proposition: les deux, reconnus par une ligne du registre qui cite le ruling annulé.
- Rationale: la mesure doit se lire par regex dans le registre de decision-register, sans jugement.
- Rloq: true
- Resolution:

## Story MODESPRESETS

### Story OQ (modes-presets/modes-presets.story.md)

Open Questions:

- OQ-MODESPRESETS-1: Que retire exactement la revue « allégée » du PMF : seulement la revue adversariale de la branche, ou aussi les contrôles mécaniques ?
- Proposition: PMF garde les tests verts et le registre, et retire la revue adversariale et la porte de merge.
- Rationale: sans pull request, la porte de merge n'a rien à garder ; le plan écrit « allégée » sans la définir.
- Rloq: true
- Resolution:

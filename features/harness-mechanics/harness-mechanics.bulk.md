# Epic ATWSTATEFILE

**Last update:** 2026-11-28
**Epic:** harness-mechanics

10 entries across 6 documents: 4 gaps, 6 open questions.
0 filled Resolutions ready for `bulker resolve`, 10 pending.

## Story ATWSTATEFILE

### Story OQ (atw-state-file/atw-state-file.story.md)

Open Questions:

- OQ-ATWSTATEFILE-1: Quand Nicolas relance `boss atw` sur un état existant, les compteurs de budget repartent-ils à zéro ?
- Proposition: non pour le même batch : le Boss reprend avec ses compteurs et efface seulement l'arrêt traité ; un `--reset` explicite remet tout à zéro, un autre batch écrit un état neuf.
- Rationale: une relance sans mémoire contournerait les budgets (motif 7) ; Nicolas seul sait s'il veut redonner du crédit après un arrêt.
- Rloq: true
- Resolution:

## Story ATWSTOPHOOK

### Story OQ (atw-stop-hook/atw-stop-hook.story.md)

Gaps:

- Gap-ATWSTOPHOOK-1: L'API du fichier d'état n'a aucune commande pour compter une relance du hook ; atw-state-file la fournit-il, ou ce hook écrit-il le JSON lui-même ?
- Proposition: atw-state-file ajoute `state.mjs bump hookRelaunches` et une lecture en bibliothèque ; le hook n'écrit jamais le JSON seul.
- Rationale: un seul écrivain du fichier garde le schéma exact ; le contrat est celui de la story qui précède.
- Rloq: true
- Resolution:

Open Questions:

- OQ-ATWSTOPHOOK-2: Quand un arrêt valide est écrit, le Boss peut-il poser sa question à Nicolas avec l'outil de question, ou la fin de tour suffit-elle ?
- Proposition: l'outil reste refusé tant qu'aucun arrêt valide n'est écrit, puis autorisé : la question est alors la forme de l'arrêt.
- Rationale: Nicolas voit la question sur son téléphone (`psh`), et les décisions ordinaires restent bloquées en amont.
- Rloq: true
- Resolution:

## Story BOUNDARIESGATE

### Story OQ (boundaries-gate/boundaries-gate.story.md)

Gaps:

- Gap-BOUNDARIESGATE-1: L'épique `harness` n'a aucun `roadmap.yaml` et ses boundaries sont au zoom package : la porte résout-elle des packages, ou seulement des modules ?
- Proposition: la porte résout des modules par `roadmap.yaml` ; une boundary au zoom package porte le chemin du package, et sans `roadmap.yaml` la porte échoue (AC-BOUNDARIESGATE-5).
- Rationale: suit OQ-HARNESS-10 de l'épique ; un passage silencieux sans module déclaré ferait de la porte un décor.
- Rloq: true
- Resolution:

Open Questions:

- OQ-BOUNDARIESGATE-2: Où s'écrit le mode d'une boundary dans l'épique, puisque le script le lit : une ligne `Mode :` sous chaque bloc, ou un champ dans le titre du bloc ?
- Proposition: une ligne `Mode : read-only` ou `Mode : modifiable-by-this-epic` sous le titre du bloc.
- Rationale: format qu'un autre programme lit ; une ligne se lit par regex et ne change pas le titre déjà utilisé par `boundaries`.
- Rloq: true
- Resolution:

## Story FIXMANBUDGETS

### Story OQ (fixman-budgets/fixman-budgets.story.md)

Gaps:

- Gap-FIXMANBUDGETS-1: Le Boss ne peut lancer ni Fixman ni aucun agent hors ses huit, alors que la boucle l'exige : l'ajoute-t-on à ses outils ?
- Proposition: oui, `rb-compound:fixman` rejoint les outils de `agents/boss.md`, en ATW seulement.
- Rationale: sans lui, l'échelon Fixman reste une phrase ; l'ajout change la liste des agents que le Boss lance, donc l'API du plugin.
- Rloq: true
- Resolution:

- Gap-FIXMANBUDGETS-2: L'épique dit que Fixman corrige, mais `fixman-method` répertorie seulement et laisse l'agent d'implémentation remplir `Fixed` : qui applique la correction ?
- Proposition: Fixman répertorie et enrichit le document fix, tddman (ou codeman) applique, le Boss tient la boucle.
- Rationale: respecte `fixman-method` (un fichier écrit par Fixman, aucun autre agent appelé) ; l'échelon Fixman devient « réécrire l'entrée avec plus de contexte ».
- Rloq: true
- Resolution:

Open Questions:

- OQ-FIXMANBUDGETS-3: Où l'épique déclare-t-elle son périmètre, ce qui décide si un bug est dedans ou dehors ?
- Proposition: les modules déclarés modifiables par l'épique (mode de boundary de boundaries-gate) ; tant qu'il n'existe pas, les chemins des stories de l'épique.
- Rationale: une seule déclaration pour le périmètre et la porte de boundaries ; le format est lu par un script, donc il engage les autres stories.
- Rloq: true
- Resolution:

## Story REINTCHECK

### Story OQ (reintegration-check/reintegration-check.story.md)

Open Questions:

- OQ-REINTCHECK-1: Le contrôle couvre-t-il aussi la réintégration de la story vers l'épique, ou la story seule ?
- Proposition: la story seule ; le passage vers l'épique reste une consigne texte de `reintegration-steps`, sans contrôle.
- Rationale: la ligne du batch ne vise que la story ; un second contrôle ajoute un argument à la CLI que le plan ne demande pas.
- Rloq: true
- Resolution:

## Story RUNREPORT

### Story OQ (run-report/run-report.story.md)

Open Questions:

- OQ-RUNREPORT-1: Où vit le rapport : dans le dossier de l'épique, versionné avec `decisions-and-questions.md`, ou dans le worktree, ignoré par git ?
- Proposition: dans le worktree, ignoré par git, un fichier par exécution de sous-agent.
- Rationale: un rapport décrit une exécution, pas une décision ; `merge-review` et `harness-replay` le lisent sur le worktree, sans alourdir l'historique.
- Rloq: true
- Resolution:

---
epic: harness-mechanics
infix: HARNESSMECH
version: MVP
dependsOn: harness
---
# Epic : La mécanique du harnais ATW : fichier d'état, hooks, contrôles, budgets, rapport


## Epic

En tant que Nicolas, je veux que la part code du harnais ATW existe (fichier d'état, hooks `Stop` et `SubagentStop`, contrôle de réintégration, budgets de correction, rapport factuel), afin que ce qui doit être exact soit fait par le harnais et que le Boss ne s'arrête que sur la liste fermée de sept motifs.

## Contexte & architecture cible

Deuxième des quatre épiques issues du découpage de `harness` (décision du 2026-11-28). Le plan, le principe structurant (une part code, une part prompt par action), les contraintes de plateforme et les décisions structurantes de la famille restent dans [harness.epic.md](../harness/harness.epic.md) ; le plan source est [plan-action-boss.md](../harness/plan-action-boss.md). Les Gap-HARNESS-n et OQ-HARNESS-n y restent aussi.

Cette épique couvre la mécanique, lots B6 à B8 :

- Action 3, pièces 1 et 4 : fichier d'état (sous-commande Go `rb-compound harness`), hooks `Stop` et `SubagentStop`, refus de l'outil de question en ATW.
- Action 5, partie contrôle : `rb-compound harness check reintegration` (livré, Go).
- Action 6 : compteurs et budgets dans le fichier d'état, échelle d'escalade, arrêt motif 7.

- Action 7, rapport factuel : début, fin et durée mesurés par les hooks `SubagentStart` et `SubagentStop`.

Contraintes qui pèsent sur ces six stories (détail dans `harness.epic.md` §Contexte) :

- Les hooks lancent l'exécutable Go `rbc hook` (`hooks/hooks.json`), sans shell et sans dépendance, sur Windows, macOS et Linux.
- Chaque hook ne fait rien sans fichier d'état.
- Les hooks `SubagentStart`, `SubagentStop` et `PreToolUse` vivent dans `hooks/hooks.json`, pas dans les agents.

Dépendances venues d'ailleurs : B6 attend goal-trial (B5), dont le compte rendu choisit le hook `command` et dit si `allowManagedHooksOnly` bloque les hooks d'un plugin. Les stories lisent aussi stop-list (B2), atw-instructions (B3) et reintegration-steps (B4), de l'épique `harness`.

## Fait

- [atw-state-file](atw-state-file/atw-state-file.story.md) — fichier d'état écrit par `boss atw <batch>`, package Go `internal/harness` — submitted
- [atw-stop-hook](__done/atw-stop-hook/atw-stop-hook.story.md) — hooks `Stop`, `SubagentStop` et `PreToolUse` renvoyant le Boss au travail hors motif de la liste — done
  - À vérifier au rejeu de bout en bout : `agent_type` `rbc:boss` et `stop_hook_active` (HARNESSMECH-1, HARNESSMECH-2).
- [reintegration-check](__done/reintegration-check/reintegration-check.story.md) — `rb-compound harness check reintegration`, pas de design file sans réintégration — done
- boundaries-gate — `rb-compound harness check boundaries`, mode par boundary d'épique (`read-only`, `modifiable-by-this-epic`) — submitted
- [fixman-budgets](__done/fixman-budgets/fixman-budgets.story.md) — bug du périmètre corrigé en boucle dans un budget, motif 7 à l'épuisement — done
  - Rejeu des parties prompt de AC-FIXMANBUDGETS-1, -4, -6 et -7 (D41 de `decisions-and-questions.md`).
- [run-report](__done/run-report/run-report.story.md) — rapport factuel de chaque sous-agent, durées mesurées par le harnais — done
  - Rejeu : Gap-RUNREPORT-20 (timing `SubagentStart`/`SubagentStop` en arrière-plan, `agent_id` à la reprise, cwd d'un sous-agent en worktree). Consommé par merge-review (`harness-delivery`).

## À faire

- [pmf-indicator](pmf-indicator/pmf-indicator.story.md) — indicateur pmf écrit par le hook sur `UserPromptSubmit`, lu par les gardes, au lieu de `pmf on` transmis — ready

## Décisions structurantes

- 2026-11-28 — Découpage de l'épique `harness` (21 stories en 13 lots, trop) en quatre épiques séquentielles, suivant les lots existants : `harness` (B1 à B5, texte), `harness-mechanics` (B6 à B8, cette épique), `harness-delivery` (B9 à B12), `harness-tuning` (B13). La numérotation des lots reste globale (B6, B7, B8), car les stories la citent. `harness` reste la racine : plan, contraintes, décisions structurantes et Open Questions & Gaps d'épique. Décidé par Nicolas.
- 2026-11-28 — Durées et compteurs sont mesurés par le harnais, jamais déclarés par l'agent (plan, action 8 ; copié de `harness`). Vaut pour run-report et fixman-budgets.
- 2026-11-28 — Chaque hook du harnais ne fait rien sans fichier d'état, car les hooks d'un plugin tournent dans toutes les sessions (copié de `harness`).
- 2026-11-28 — Le fichier d'état est du JSON à la racine du worktree, ignoré par git ; les scripts de contrôle vivent dans un package `harness/` à la racine du plugin, `hooks/` ne gardant que les points d'entrée des hooks (OQ-HARNESS-11 et OQ-HARNESS-13, résolues `lgtm (epicman)` ; copié de `harness`).
- 2026-11-28 — La correspondance entre modules et chemins du dépôt vit dans `roadmap.yaml` ; boundaries-gate ajoute un champ de chemins seulement si un module en demande plusieurs (OQ-HARNESS-10, résolue `lgtm (epicman)` ; copié de `harness`).
- 2026-11-28 — Le package `harness` est du Go, pas du node : `go/internal/harness` et la sous-commande `rb-compound harness`, lancée par le Boss avec les `allowed-tools` de `skills/boss-method`. Seuls les points d'entrée des hooks restent en `hooks/*.mjs`. Le fichier d'état garde son nom `.harness-state.json` et son exclusion par `info/exclude` (atw-state-file, commit 3d2483d).
- 2026-11-29 — Les hooks du harnais sont aussi du Go : une seule sous-commande `rb-compound hook` aiguille sur `hook_event_name` (`Stop`, `SubagentStop`, `PreToolUse` sur `AskUserQuestion|SubagentHandback`), sans `hooks/atw-stop.mjs` ; les relances sont décomptées par `StateStore.Bump` (atw-stop-hook, commit 6f6c07f ; clôt Gap-ATWSTOPHOOK-1).
- 2026-11-29 — Le contrôle de réintégration est du Go, pas `check.mjs` : `rb-compound harness check reintegration <story>`, lancé par le Boss avant le design file (reintegration-check, commit 081c43a).
- 2026-11-29 — La porte des boundaries est du Go, pas `check.mjs` : `rb-compound harness check boundaries`, qui lit l'épique, `roadmap.yaml` et git, jamais le fichier d'état ; un fait du diff, `roadmap.yaml` absent compris, est un échec (code 1), un appel impossible est le code 5 (boundaries-gate, commit 60cb16a).
- 2026-11-29 — Le compteur de budget de correction est tenu par `rb-compound harness attempt`, en Go, par bug : le fichier d'état passe en version 2 et refuse deux tentatives du même modèle sans changement (fixman-budgets, commit 103ee84).
- 2026-11-29 — Le rapport de sous-agent est du Go : `ReportStore` (`go/internal/harness`) et `Verdict.Context` (`go/internal/hook`), sans `hooks/run-report.mjs` ; un refus de fin sans rapport compte dans `budgets.hookRelaunches` par run, puis le rapport est marqué manquant (run-report, commit 5e75ce3).
- 2026-11-28 — Les valeurs de budget par défaut sont 5 tours de correction, 3 relances du hook et 15 minutes sans avancée réelle, réglées dans le fichier d'état et ajustables après harness-baseline (OQ-HARNESS-9, résolue `lgtm (epicman)` ; copié de `harness`).
- 2026-12-11 — Le Boss porte l'`agent_type` `rbc:boss` à `SubagentStop`, et non `rb-compound:boss` : le hook attend `rbc:boss` (`bossType` dans `go/internal/hook/atw.go`, commit eaedeb0 ; AC-ATWSTOPHOOK-6 et -7 le nomment). La valeur reste à confirmer au prochain rejeu complet d'une épique. Réf : OQ-HARNESSMECH-1
- 2026-12-11 — Rien ne change dans le hook sur `stop_hook_active` tant que le rejeu de bout en bout ne montre ni arrêt hors liste ni boucle de relance ; le budget de relances borne la boucle dans les deux cas. Réf : OQ-HARNESSMECH-2

## Open Questions & Gaps

## Hors scope

- Le rangement des commits, la garde de push, le relecteur, la porte de merge et l'auto-merge : `harness-delivery`.
- Les préréglages et la boucle d'amélioration : `harness-tuning`.
- Le format YAML complet des boundaries d'épique et son rendu en diagramme : seul le champ de mode entre ici (boundaries-gate).

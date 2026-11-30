---
lastUpdate: '2026-11-29'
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

//TODO: supprimer dans le code l'attribut `boundaries` dans `check.mjs boundaries`

Contraintes qui pèsent sur ces six stories (détail dans `harness.epic.md` §Contexte) :

//TODO: on avait prévu go plutot que node
- Les hooks lancent `node` sans shell, sans dépendance, sur Windows, macOS et Linux ; un script lit du JSON.
- Chaque hook ne fait rien sans fichier d'état.
- Les hooks `SubagentStart`, `SubagentStop` et `PreToolUse` vivent dans `hooks/hooks.json`, pas dans les agents.

Dépendances venues d'ailleurs : B6 attend goal-trial (B5), dont le compte rendu choisit le hook `command` et dit si `allowManagedHooksOnly` bloque les hooks d'un plugin. Les stories lisent aussi stop-list (B2), atw-instructions (B3) et reintegration-steps (B4), de l'épique `harness`.

## Stories de l'epic

- [atw-state-file](atw-state-file/atw-state-file.story.md) — le fichier d'état écrit par `boss atw <batch>`, package Go `internal/harness` — landed
- [atw-stop-hook](atw-stop-hook/atw-stop-hook.story.md) — hooks `Stop`, `SubagentStop` et `PreToolUse` qui renvoient le Boss au travail sans motif de la liste — landed
- [reintegration-check](reintegration-check/reintegration-check.story.md) — `rb-compound harness check reintegration`, le Boss ne passe pas au design file sans réintégration — landed
- [fixman-budgets](fixman-budgets/fixman-budgets.story.md) — bug du périmètre corrigé en boucle dans un budget, motif 7 à l'épuisement — landed
- [run-report](run-report/run-report.story.md) — rapport factuel de chaque sous-agent, durées mesurées par le harnais — landed



## Fait

- 2026-11-28 — [atw-state-file](atw-state-file/atw-state-file.story.md) (B6), validé par l'utilisateur, commit 3d2483d : package Go `internal/harness`, sous-commande `rb-compound harness` (`write`, `stop`, `finish`, `read`, `bump`), fichier `.harness-state.json` par worktree, écriture atomique et verrou. Documenté dans `go/internal/harness/README.md`, `go/README.md` et `go.archi.md`. Design IMPLEMENTED, story SUBMITTED. `README.md` §Hook soldé par atw-stop-hook.

- 2026-11-29 — [atw-stop-hook](atw-stop-hook/atw-stop-hook.story.md) (B7), validé par l'utilisateur (demande boss `boss atw harness-mechanics` sur `epic/harness`), commit 6f6c07f : sous-commande Go `rb-compound hook` (package `go/internal/hook`) qui aiguille sur `hook_event_name` : `Stop` et `SubagentStop` renvoient le Boss au travail sans motif de la liste, `PreToolUse` refuse `AskUserQuestion` et `SubagentHandback` en ATW ; relances décomptées par `StateStore.Bump`. Entrées dans `hooks/hooks.json`. Documenté dans `README.md` §Hook, `go/go.archi.md`, `hooks/hooks.archi.md` et `go/internal/hook/hook.archi.md`. Design IMPLEMENTED, story SUBMITTED. Deux faits restent à vérifier au rejeu de bout en bout (HARNESSMECH-1, HARNESSMECH-2).

- 2026-11-29 — [reintegration-check](reintegration-check/reintegration-check.story.md) (B7), validé par l'utilisateur (demande boss `boss atw harness-mechanics` sur `epic/harness`), commit 081c43a : sous-commande Go `rb-compound harness check reintegration <story>` dans `go/internal/harness` (exit 0 passe, 1 échec, 5 usage). Documenté dans `go/internal/harness/README.md`, `skills/boss-method/SKILL.md` (phase 5, étape 0), `go/go.archi.md`, `go/internal/harness/harness.archi.md` et `go/cmd/rb-compound/rb-compound.archi.md`. Design IMPLEMENTED, story SUBMITTED.

- 2026-11-29 — [boundaries-gate](boundaries-gate/boundaries-gate.story.md) (B8), validé par l'utilisateur (demande boss `boss atw harness-mechanics` sur `epic/harness`), commit 60cb16a : sous-commande Go `rb-compound harness check boundaries [--epic <path>] [--base <ref>]` dans `go/internal/harness` (exit 0 passe, 1 échec, 5 appel impossible). Notation du mode par boundary d'épique (`read-only`, `modifiable-by-this-epic`) ajoutée à `skills/boundaries/` et `skills/epicman-method/`. Documenté dans `go/internal/harness/README.md`, `skills/boss-method/SKILL.md`, `go/go.archi.md`, `go/internal/harness/harness.archi.md` et `go/cmd/rb-compound/rb-compound.archi.md`. Design IMPLEMENTED, story SUBMITTED.

- 2026-11-29 — [fixman-budgets](fixman-budgets/fixman-budgets.story.md) (B8), validé par l'utilisateur (demande boss `boss atw harness-mechanics` sur `epic/harness`), commit 103ee84 : sous-commande Go `rb-compound harness attempt --bug <key> --model <id> --changed <text>` (exit 0 compté, 1 refus `same-model-no-change` ou `budget-exhausted`, 3 sans fichier d'état) ; fichier d'état en version 2 (`counters.fixRounds` par bug, `attempts`) ; boucle de correction ATW dans `skills/fixman-method` (`references/fix-loop.md`) et `skills/boss-method` ; agent `fixman` ajouté à `agents/boss.md` (clôt Gap-FIXMANBUDGETS-1). Documenté dans `README.md`, `go/internal/harness/README.md` et `harness.archi.md`. Design IMPLEMENTED, story SUBMITTED. AC-FIXMANBUDGETS-1, -4, -6 et -7 dans leurs parties prompt restent à un rejeu (D41 de `decisions-and-questions.md`).

- 2026-11-29 — [run-report](run-report/run-report.story.md) (B8), validé par l'utilisateur (demande boss `boss atw harness-mechanics` sur `epic/harness`), commit 5e75ce3 : les hooks Go `SubagentStart` (ajoute le chemin du rapport en `additionalContext`), `SubagentStop` et `PreToolUse` sur `SubagentHandback` vérifient `.harness-reports/<agent_id>.json` ; le harnais mesure début, fin et durée ; les refus sont décomptés par run dans `budgets.hookRelaunches`, et le rapport est marqué manquant (stub) quand le budget est épuisé. Section `## Run report` ajoutée aux skills `*-method` des sous-agents. `ReportStore` dans `go/internal/harness`, `Verdict.Context` dans `go/internal/hook`. Documenté dans `README.md`, `go/internal/harness/README.md` et les fichiers archi. Design IMPLEMENTED, story SUBMITTED. Reste à vérifier au rejeu : Gap-RUNREPORT-20 (timing `SubagentStart`/`SubagentStop` des agents en arrière-plan, `agent_id` conservé à la reprise, cwd d'un sous-agent isolé en worktree).

## À faire

Les lots gardent leur numéro global de l'épique `harness`, que les stories citent. Les lots B6 et B7 sont livrés, ainsi que toutes les stories de B8. Les lots B9 à B13 sont dans `harness-delivery` et `harness-tuning`.

* Batch B8 — stories livrées ; reste le rejeu, bloqué par stop-list (B2), atw-instructions (B3), reintegration-steps (B4) et goal-trial (B5), épique `harness`
    - Rejeu de bout en bout de fixman-budgets (AC-FIXMANBUDGETS-1, -4, -6, -7, parties prompt) et de run-report (Gap-RUNREPORT-20), avec HARNESSMECH-1 et HARNESSMECH-2. Run-report est consommé par merge-review (B9, épique `harness-delivery`).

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

## Open Questions & Gaps

- OQ-HARNESSMECH-1: Quel `agent_type` porte le Boss à `SubagentStop`, `rb-compound:boss` comme le hook le suppose, ou une autre valeur ?
- Proposition: garder `rb-compound:boss` et le vérifier au rejeu d'une épique de bout en bout (dernière clause de AC-ATWSTOPHOOK-7).
- Rationale: la valeur ne se lit qu'à l'exécution ; une valeur différente fait ignorer le Boss par le hook.
- Rloq: true
- Resolution: 

- OQ-HARNESSMECH-2: `stop_hook_active` reste-t-il vrai entre deux relances successives du Boss, ou retombe-t-il à faux ?
- Proposition: ne rien changer tant que le rejeu de bout en bout ne montre ni arrêt hors liste ni boucle de relance.
- Rationale: le budget de relances borne la boucle dans les deux cas ; seul le rejeu dit si le drapeau sert de garde.
- Rloq: true
- Resolution:

## Hors scope

- Le rangement des commits, la garde de push, le relecteur, la porte de merge et l'auto-merge : `harness-delivery`.
- Les préréglages et la boucle d'amélioration : `harness-tuning`.
- Le format YAML complet des boundaries d'épique et son rendu en diagramme : seul le champ de mode entre ici (boundaries-gate).

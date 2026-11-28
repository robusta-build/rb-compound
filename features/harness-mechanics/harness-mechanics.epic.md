# Epic : La mécanique du harnais ATW : fichier d'état, hooks, contrôles, budgets, rapport, porte des boundaries

**Dernière mise à jour :** 2026-11-28
**Epic :** harness-mechanics
**Infix :** HARNESSMECH
**Version :** MVP
**Depends on :** harness

## Epic

En tant que Nicolas, je veux que la part code du harnais ATW existe (fichier d'état, hooks `Stop` et `SubagentStop`, contrôle de réintégration, budgets de correction, rapport factuel, porte des boundaries), afin que ce qui doit être exact soit fait par le harnais et que le Boss ne s'arrête que sur la liste fermée de sept motifs.

## Contexte & architecture cible

Deuxième des quatre épiques issues du découpage de `harness` (décision du 2026-11-28). Le plan, le principe structurant (une part code, une part prompt par action), les contraintes de plateforme et les décisions structurantes de la famille restent dans [harness.epic.md](../harness/harness.epic.md) ; le plan source est [plan-action-boss.md](../harness/plan-action-boss.md). Les Gap-HARNESS-n et OQ-HARNESS-n y restent aussi.

Cette épique couvre la mécanique, lots B6 à B8 :

- Action 3, pièces 1 et 4 : fichier d'état (`harness/state.mjs`), hooks `Stop` et `SubagentStop`, refus de l'outil de question en ATW.
- Action 5, partie contrôle : `check.mjs reintegration`.
- Action 6 : compteurs et budgets dans le fichier d'état, échelle d'escalade, arrêt motif 7.
- Action 7 : mode par boundary, correspondance modules-chemins, `check.mjs boundaries`.
- Action 8, rapport factuel : début, fin et durée mesurés par les hooks `SubagentStart` et `SubagentStop`.

Contraintes qui pèsent sur ces six stories (détail dans `harness.epic.md` §Contexte) :

- Les hooks lancent `node` sans shell, sans dépendance, sur Windows, macOS et Linux ; un script lit du JSON.
- Chaque hook ne fait rien sans fichier d'état.
- Les hooks `SubagentStart`, `SubagentStop` et `PreToolUse` vivent dans `hooks/hooks.json`, pas dans les agents.

Dépendances venues d'ailleurs : B6 attend goal-trial (B5), dont le compte rendu choisit le hook `command` et dit si `allowManagedHooksOnly` bloque les hooks d'un plugin. Les stories lisent aussi stop-list (B2), atw-instructions (B3) et reintegration-steps (B4), de l'épique `harness`.

## Stories de l'epic

- [atw-state-file](atw-state-file/atw-state-file.story.md) — crée le package `harness/` et le fichier d'état écrit par `boss atw <batch>` — à faire
- [atw-stop-hook](atw-stop-hook/atw-stop-hook.story.md) — hooks `Stop`, `SubagentStop` et `PreToolUse` qui renvoient le Boss au travail sans motif de la liste — à faire
- [reintegration-check](reintegration-check/reintegration-check.story.md) — `check.mjs reintegration`, le Boss ne passe pas au design file sans réintégration — à faire
- [fixman-budgets](fixman-budgets/fixman-budgets.story.md) — bug du périmètre corrigé en boucle dans un budget, motif 7 à l'épuisement — à faire
- [run-report](run-report/run-report.story.md) — rapport factuel de chaque sous-agent, durées mesurées par le harnais — à faire
- [boundaries-gate](boundaries-gate/boundaries-gate.story.md) — `check.mjs boundaries` compare le diff aux boundaries déclarées — à faire

## Boundaries

Zoom : les packages du module `rb-compound`. Aucun `roadmap.yaml` à la racine : pas de module déclaré. Les noms de commandes et de types sont des esquisses, fixés par designman. Les autres commandes du package `harness` (`tidy`, `replay`, `check.mjs tree|gate|report|verdict|forge`) viennent des épiques `harness-delivery` et `harness-tuning`.

Création du package `harness/` : atw-state-file (B6) le crée ; OQ-STOPLIST-2 (ouverte, épique `harness`) propose `harness/stop-motives.mjs` comme son premier fichier, dès stop-list (B2), et atw-state-file l'adopte.

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: the packages of the plugin. Nothing points into an app, no loop.

  package `hooks`                         skill `boss-method`
  [modified: atw-stop-hook, run-report]   [modified: atw-state-file,
      │                                    fixman-budgets, run-report,
      │ library                            boundaries-gate]
      ↓                                       │
  package `harness` [new: atw-state-file,     │ CLI
   reintegration-check, fixman-budgets,       │
   boundaries-gate]  ←────────────────────────┘

  Prose only, no arrow: `*-method` of the sub-agents, `fixman-method`,
  `boundaries`, `epicman-method`
```

### CLI API of package `harness` — new

Client code: `boss-method` (le Boss lance les commandes), `hooks/*.mjs`.

```
node harness/state.mjs write --preset atw|pmf --batch <Bn> [--reset]
                                                    exit 0, writes the state file
node harness/state.mjs stop --motive 1..7 --detail "<text>"
                                                    exit 0, records the stop
node harness/state.mjs read                         exit 0 prints JSON,
                                                    3 absent, 1 invalid
node harness/state.mjs bump hookRelaunches          counts a hook relaunch
                                                    (Gap-ATWSTOPHOOK-1, open)
node harness/state.mjs attempt --bug <key> --model <id> --changed "<what differs>"
                                                    exit 0 attempt counted,
                                                    1 same-model-no-change |
                                                    budget-exhausted
node harness/check.mjs reintegration <story path>   exit 0 pass, 1 fail
node harness/check.mjs boundaries [--epic <path>] [--base <ref>]
                                                    exit 0 pass, 1 fail
```

Sortie des contrôles : une ligne par vérification échouée. Les stories fixent les arguments dans leurs Boundaries.

### library API of package `harness` — new

Le fichier d'état, lu par le Boss, les hooks et les contrôles.

```ts
type Stop = { motive: number; detail: string }   // motive 1..7
type Budgets = { fixRounds: number; hookRelaunches: number; minutes: number }
type Delivery = { branch: string; merge: "auto-to-develop" | "none"; tidy: boolean }

type HarnessState = {
  presets: string[]       // "atw", "pmf" : étiquettes, pas des modes exclusifs
  batch: string
  delivery: Delivery
  budgets: Budgets
  stop: Stop | null
  // … settings (action 10), counters spent
}
```

`presets` n'est qu'une étiquette : atw-state-file porte des réglages indépendants (OQ-HARNESS-4, épique `harness`). fixman-budgets ajoute `attempts` et `counters`.

### CLI API of package `hooks` — modified

Événements ajoutés à `hooks/hooks.json` : `Stop`, `SubagentStop` et `PreToolUse` sur l'outil de question (atw-stop-hook, `hooks/atw-stop.mjs`), `SubagentStart` et `SubagentStop` (run-report, `hooks/run-report.mjs`). Les deux stories partagent l'événement `SubagentStop`. Entrée JSON sur stdin, sortie `{ "decision": "block", "reason": "…" }` pour renvoyer le Boss au travail ou refuser la fin d'un sous-agent, rien et exit 0 sinon, y compris sans fichier d'état. `PermissionDenied` et le `PreToolUse` de push appartiennent à permission-guard (épique `harness-delivery`).

### library API of skill `boss-method` — modified

Le contrat de rendu des sous-agents, lu par le Boss et par `SubagentStop`. run-report étend `RunReport` d'une part `measured`, écrite par le harnais seul.

```ts
type Status = "DONE" | "DONE_WITH_CONCERNS" | "NEEDS_CONTEXT" | "BLOCKED"
type Cost = "reversible-in-story" | "reversible-in-epic" | "touches-outside"

type Ruling = { decided: string; why: string; costIfWrong: Cost; origin: string }
type RunReport = { agent: string; story: string; status: Status; ruled: Ruling[]
  measured?: { start: string; end: string; seconds: number } }  // written by the harness
```

### library API of skill `boundaries` — modified

Chaque boundary d'épique porte un mode, `read-only` ou `modifiable-by-this-epic`, et chaque module de `roadmap.yaml` se résout en chemins du dépôt (OQ-HARNESS-10, résolue : `roadmap.yaml`). Modifié par boundaries-gate.

## Fait

Rien n'est livré.

## À faire

Les lots gardent leur numéro global de l'épique `harness`, que les stories citent. Les lots B9 à B13 sont dans `harness-delivery` et `harness-tuning`.

* Batch B6 — bloqué par goal-trial (B5, épique `harness`)
    - [atw-state-file](atw-state-file/atw-state-file.story.md) — story écrite, pas commencée. Action 3, pièce 1. Nouveau package `harness/` : `state.mjs`, schéma JSON du fichier d'état (préréglage, batch, livraison, budgets, arrêt), écrit par `boss atw <batch>`, relu par le Boss à chaque étape. Le schéma prévoit déjà les réglages de l'action 10. Fondation : seule dans son lot. Le champ `delivery` ne s'active que sur une livraison explicite (Gap-HARNESS-1).

* Batch B7 — bloqué par atw-state-file
    - [atw-stop-hook](atw-stop-hook/atw-stop-hook.story.md) — story écrite, pas commencée. Action 3, pièce 4. Hooks `Stop` et `SubagentStop` plus `hooks/atw-stop.mjs` : sans motif et numéro écrits dans l'état, le hook renvoie le Boss au travail ; lit `stop_hook_active` et `background_tasks`, respecte le budget de relances, ne fait rien sans fichier d'état. `PreToolUse` sur l'outil de question, refusé en ATW. Dépend aussi de stop-list (B2), atw-instructions (B3) et goal-trial (B5). Gap-ATWSTOPHOOK-1 (ouvert) : décompte des relances par `state.mjs bump hookRelaunches`. Partage `SubagentStop` avec run-report (B8).
    - [reintegration-check](reintegration-check/reintegration-check.story.md) — story écrite, pas commencée. Action 5, partie contrôle. `node harness/check.mjs reintegration` échoue si la story n'a pas bougé après un brainstorm, avant le design file ; appelé par le Boss. Dépend de reintegration-steps (B4, épique `harness`), dont le format du statut est OQ-REINTEGRATION-1 (ouverte).

* Batch B8 — bloqué par B7
    - [fixman-budgets](fixman-budgets/fixman-budgets.story.md) — story écrite, pas commencée. Action 6. Périmètre déclaré d'une épique : un bug dedans est répertorié et corrigé en boucle par Fixman, dans un budget ; compteurs de tours et de relances dans le fichier d'état ; échelle réessayer, Fixman, modèle plus capable, Nicolas ; jamais deux fois le même modèle sans rien changer ; budget épuisé donne l'arrêt motif 7. Touche `skills/fixman-method/`, le schéma d'état, le chemin ATW de `skills/boss-method/`. Dépend de boundaries-gate (même lot B8) pour le périmètre (OQ-FIXMANBUDGETS-3). Gap-FIXMANBUDGETS-1 (ouvert) : Fixman n'est pas dans la liste `Agent(...)` de `agents/boss.md`.
    - [run-report](run-report/run-report.story.md) — story écrite, pas commencée. Action 8, rapport factuel. Chaque agent écrit un rapport à la fin (fichiers, commandes, tests, rulings, statut) ; le harnais ajoute début, fin et durée par `SubagentStart` et `SubagentStop`, qui refuse la fin d'un sous-agent sans rapport. Touche `hooks/hooks.json`, `hooks/run-report.mjs`, les méthodes des sous-agents. Consommé par merge-review (B9, épique `harness-delivery`).
    - [boundaries-gate](boundaries-gate/boundaries-gate.story.md) — story écrite, pas commencée. Action 7. Mode par boundary d'épique (lecture seule, modifiable), correspondance modules-chemins par `roadmap.yaml`, `node harness/check.mjs boundaries` compare les modules touchés par le diff aux modules déclarés. Un module non déclaré fait échouer la porte sans que le Boss en juge ; motif 5. Touche `skills/boundaries/`, `skills/epicman-method/`, `skills/boss-method/references/roadmap.md`. Appelée plus tard par merge-review (B9) et merge-gate (B11).

## Décisions structurantes

- 2026-11-28 — Découpage de l'épique `harness` (21 stories en 13 lots, trop) en quatre épiques séquentielles, suivant les lots existants : `harness` (B1 à B5, texte), `harness-mechanics` (B6 à B8, cette épique), `harness-delivery` (B9 à B12), `harness-tuning` (B13). La numérotation des lots reste globale (B6, B7, B8), car les stories la citent. `harness` reste la racine : plan, contraintes, décisions structurantes et Open Questions & Gaps d'épique. Décidé par Nicolas.
- 2026-11-28 — Durées et compteurs sont mesurés par le harnais, jamais déclarés par l'agent (plan, action 8 ; copié de `harness`). Vaut pour run-report et fixman-budgets.
- 2026-11-28 — Chaque hook du harnais ne fait rien sans fichier d'état, car les hooks d'un plugin tournent dans toutes les sessions (copié de `harness`).
- 2026-11-28 — Le fichier d'état est du JSON à la racine du worktree, ignoré par git ; les scripts de contrôle vivent dans un package `harness/` à la racine du plugin, `hooks/` ne gardant que les points d'entrée des hooks (OQ-HARNESS-11 et OQ-HARNESS-13, résolues `lgtm (epicman)` ; copié de `harness`).
- 2026-11-28 — La correspondance entre modules et chemins du dépôt vit dans `roadmap.yaml` ; boundaries-gate ajoute un champ de chemins seulement si un module en demande plusieurs (OQ-HARNESS-10, résolue `lgtm (epicman)` ; copié de `harness`).
- 2026-11-28 — Les valeurs de budget par défaut sont 5 tours de correction, 3 relances du hook et 15 minutes sans avancée réelle, réglées dans le fichier d'état et ajustables après harness-baseline (OQ-HARNESS-9, résolue `lgtm (epicman)` ; copié de `harness`).

## Hors scope

- Le rangement des commits, la garde de push, le relecteur, la porte de merge et l'auto-merge : `harness-delivery`.
- Les préréglages et la boucle d'amélioration : `harness-tuning`.
- Le format YAML complet des boundaries d'épique et son rendu en diagramme : seul le champ de mode entre ici (boundaries-gate).

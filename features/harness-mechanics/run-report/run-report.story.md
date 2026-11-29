---
lastUpdate: '2026-11-29'
feature: run-report
infix: RUNREPORT
status: ACTIVE
---
# Story : Rapport factuel de chaque sous-agent, durées mesurées par le harnais


## Story

En tant que Nicolas, je veux que chaque sous-agent laisse un rapport factuel de son travail, dont le harnais mesure lui-même le début, la fin et la durée, afin que le relecteur et la porte de merge s'appuient sur des pièces et non sur le récit de l'auteur.

## Contexte & objectif

Action 8 du plan, partie rapport factuel, épique `harness-mechanics` (batch B8). Aujourd'hui un sous-agent rend un récit : rien ne dit quels fichiers il a touchés, quelles commandes il a lancées, ni combien de temps il a pris. Un agent n'a pas d'horloge fiable, il invente ses durées.

Partage jugement / exactitude. Les agents (prompt) écrivent la part déclarée : fichiers modifiés, commandes lancées, tests, rulings, statut. Le harnais (code Go) mesure le début, la fin et la durée par les hooks `SubagentStart` et `SubagentStop`, et refuse la fin d'un sous-agent dont le rapport manque ou est mal formé. Juger si le rapport dit vrai n'est pas ici : c'est `merge-review`, qui compare le rapport au diff.

Règles retenues :

- Fichier : `.harness-reports/<agent_id>.json` à la racine du worktree, exclu de git comme le fichier d'état, instants en RFC 3339 UTC, champ `version` à 1.
- Qui doit un rapport : les agents dont le `agent_type` commence par `rb-compound:`, Boss excepté (même liaison que `atwStatus`, D14). Les hooks n'agissent que si `State.Enforced()` est vrai.
- Le chemin est donné à l'agent par le `additionalContext` de `SubagentStart`, répété dans la raison de chaque refus.
- Le rapport est contrôlé au `PreToolUse` sur `SubagentHandback` (la plateforme redemande l'appel jusqu'à trois fois), et au `SubagentStop` pour un agent sans cet outil ; même raison de refus dans les deux cas.
- Les refus sont comptés par exécution de sous-agent, dans la limite de `budgets.hookRelaunches`, sans toucher au compteur du Boss.
- Le harnais ne tranche pas entre le rapport et le `Status:` du message final : merge-review compare.

## Acceptance Criteria

- AC-RUNREPORT-1 : Given une épique ATW en cours, When un sous-agent Compound (hors Boss) termine son travail, Then un rapport existe avec son agent, sa story, son statut parmi les quatre (`DONE`, `DONE_WITH_CONCERNS`, `NEEDS_CONTEXT`, `BLOCKED`), ses fichiers modifiés, ses commandes, ses tests et ses rulings.
- AC-RUNREPORT-2 : Given un sous-agent qui s'est lancé et terminé, When on lit son rapport, Then début, fin et durée y figurent, écrits par le harnais, et toute valeur de temps fournie par l'agent est écrasée. Si le harnais n'a pas vu le début, seule la fin figure : le relecteur lit « durée inconnue », aucune durée n'est inventée.
- AC-RUNREPORT-3 : Given un sous-agent qui veut rendre la main sans rapport, ou avec un rapport illisible, incomplet ou au statut hors des quatre, When il appelle `SubagentHandback` (ou, sans cet outil, quand `SubagentStop` s'exécute), Then l'appel ou la fin est refusé, avant que le Boss lise quoi que ce soit, et la raison redonne le chemin, les champs attendus et les quatre statuts.
- AC-RUNREPORT-4 : Given un refus répété, When le budget de refus de cette exécution est épuisé, Then le sous-agent est laissé finir, le harnais écrit dans le fichier de rapport de l'exécution une pièce marquée « rapport manquant » avec sa part mesurée, visible du relecteur ; le hook ne boucle pas, le fichier d'état n'est pas touché et le compteur du Boss n'est pas consommé.
- AC-RUNREPORT-5 : Given aucun fichier d'état, un état `finished`, un état qui ne lie pas le Boss, le Boss lui-même, un agent hors Compound ou un agent interne de Claude Code (suggestion de prompt, `/btw`), When un sous-agent démarre ou termine, Then les hooks ne font rien : ni rapport exigé, ni horodatage, ni refus.
- AC-RUNREPORT-6 : Given les cas limites, When ils sont rejoués, Then :
  - un sous-agent qui rend `BLOCKED` ou `NEEDS_CONTEXT` écrit quand même son rapport et termine sans refus : le statut n'est pas un échec du rapport ;
  - un sous-agent lancé en arrière-plan n'est pas jugé fini avant sa vraie fin ;
  - deux sous-agents en parallèle sur la même story ont chacun leur rapport ;
  - un sous-agent relancé après refus garde son début d'origine ;
  - un sous-agent terminé puis repris commence une nouvelle exécution : le rapport précédent reste lisible sous un nom numéroté par le harnais, le nouveau a un début neuf ;
  - un rapport qui dit `DONE` face à un message final `Status: BLOCKED` (ou l'inverse) n'est pas refusé ;
  - le rapport n'apparaît pas dans le diff du run et `boundaries-gate` ne le compte pas comme un module touché.

## Boundaries

Zoom : packages du module `rb-compound` (exécutable `go/bin/rb-compound`). Esquisses, noms fixés par designman.

```
  Arrow = depends on, from client code to the API it uses.

  Claude Code ──► `rb-compound hook` ──► package `go/internal/hook`
                  (CLI)                  [modified: run-report]
                                             │ library
                                             ↓
                                         package `go/internal/harness`
                                         [modified: run-report]

  prose: `*-method` of the sub-agents [modified: run-report]
```

### CLI API of `rb-compound hook` — modified

Événements `SubagentStart` (ajouté) et `SubagentStop` dans `hooks/hooks.json`, même commande que les autres événements, sans matcher. Pas de script : le hook est une branche du binaire du plugin, distribuée par `hook_event_name` (`go/internal/hook`). Entrée JSON sur stdin.

- `SubagentStart` : rien et exit 0 pour se taire, ou `hookSpecificOutput.additionalContext` portant le chemin et le format du rapport.
- `SubagentStop` : `{ "decision": "block", "reason": "…" }` pour refuser, rien sinon.
- `PreToolUse` sur `SubagentHandback` : `permissionDecision: "deny"` pour refuser, rien sinon.
- Sans fichier d'état : rien, exit 0.

Les gardes sont enregistrées par événement ; celles de run-report viennent après `atwTurnEnd` et `atwStatus` (R-ATWSTOPHOOK-83), sans toucher aux gardes ATW. Cette story ne juge que le rapport factuel sur disque, pas le bloc `Status:` lu par `atw-stop-hook`.

### library API of `go/internal/harness` — modified

Le contrat `RunReport` de l'épique (types `Status`, `Ruling`) est repris ; la story ajoute `version` et la part mesurée, écrite par le harnais seul. Un fichier par exécution de sous-agent, dossier exclu de git.

```go
type Measured struct {
    Start   string // empty when the start was not seen
    End     string
    Seconds *int   // nil when the start was not seen
}

type RunReport struct {
    Version      int
    Agent, Story string
    Status       Status
    Files        []string
    Commands     []string
    Tests        struct{ Passed, Failed int }
    Ruled        []Ruling
    Measured     *Measured // nil until the end hook writes
    Missing      bool      // harness-written stub, budget spent
}
```

## Documentation updates

- create le format du rapport (`.harness-reports/<agent_id>.json`, JSON, version 1, exclu de git) et la règle « durées mesurées, jamais déclarées » in `README.md` §Hook — why: le rapport est lu par des hooks et par merge-review
- change la branche `SubagentStart` / `SubagentStop` / `PreToolUse` in `go/internal/hook/hook.archi.md` — why: nouvelles gardes après `atwTurnEnd` et `atwStatus`
- change la fin de mission de chaque sous-agent in `skills/*-method/SKILL.md` — why: écrire le rapport au chemin reçu avant de rendre la main

## Dependencies

- Dep 1: `atw-state-file` (B6) : fichier d'état, base de l'inactivité des hooks.
- Dep 2: `atw-stop-hook` (B7, SUBMITTED) : `hooks/hooks.json`, le dispatch de `go/internal/hook` par `hook_event_name`, l'ordre des gardes (R-ATWSTOPHOOK-83) et le budget de relances.
- Dep 3: `atw-instructions` (B3) : les quatre statuts de sous-agent et leur transmission.
- Dep 4: consommé par `merge-review` (B9), qui juge le rapport contre le diff.

---
lastUpdate: '2026-11-29'
feature: atw-stop-hook
epic: '[harness-mechanics](../harness-mechanics.epic.md)'
infix: ATWSTOPHOOK
status: ACTIVE
---
# Story : Un hook d'arrêt renvoie le Boss au travail tant qu'il n'a pas de motif de la liste


## Story

En tant que Nicolas, je veux que le harnais empêche le Boss et ses sous-agents de s'arrêter en mode ATW sans un des sept motifs de la liste, et refuse l'outil de question, afin de ne plus être sollicité pour des décisions que le Boss peut trancher lui-même.

## Contexte & objectif

Action 3, pièce 4 du plan. Aujourd'hui rien n'empêche le Boss de finir son tour par une question ou un « je continue ? ». Le fichier d'état (atw-state-file) porte l'arrêt éventuel ; ce hook le lit par le package Go `internal/harness` et décide.

Répartition de l'épique :

- Code (cette story) : les hooks `Stop`, `SubagentStop` et `PreToolUse` dans `hooks/hooks.json`, qui lancent le sous-commande `hook` du binaire `go/bin/rb-compound`, la validation du numéro 1 à 7, le décompte des relances, la sortie sur budget épuisé. Du Go déterministe, pas un modèle ni du Node (décision de structure de l'épique harness, 2026-11-28).
- Prompt (hors story) : la liste de sept motifs et son usage par le Boss (stop-list, atw-instructions), les statuts rendus par les sous-agents (atw-instructions). Cette story ne réécrit aucune consigne.

## Critères d'acceptation

Qui est lié, par `agent_type` : le Boss (`rb-compound:boss`) doit avoir un arrêt valide écrit ; les autres agents `rb-compound:*` doivent rendre un statut ; tout autre agent passe. La session principale (`Stop`) suit la règle du Boss ; le Boss, sous-agent, finit par `SubagentStop`.

- AC-ATWSTOPHOOK-1 : Given aucun fichier d'état dans le worktree de la session, When `Stop`, `SubagentStop` ou `PreToolUse` se déclenche, Then le hook ne dit rien, sort avec le code 0 et n'écrit aucun fichier ; un état illisible ne bloque rien et écrit une ligne sur stderr (exit 0) ; le hook tourne sans shell sur Windows, macOS et Linux.
- AC-ATWSTOPHOOK-2 : Given un état ATW qui lie le Boss (`Enforced`) sans arrêt écrit, When le Boss ou la session principale tente de finir son tour, Then le hook le renvoie au travail avec une raison qui rappelle la liste fermée et la commande, chemin complet, pour écrire un motif, et compte une relance par `Bump`.
- AC-ATWSTOPHOOK-3 : Given un état ATW portant un arrêt, When le Boss (`SubagentStop`) ou la session principale (`Stop`) finit son tour, Then il passe si le numéro est un entier de 1 à 7 avec un détail non vide, et il est renvoyé au travail sinon, comme sans arrêt. Ce « sinon » couvre les arrêts que le fichier d'état peut contenir (un arrêt sans motif valide écrit, ou aucun arrêt) ; un numéro hors de 1 à 7 ne peut venir que d'une édition à la main, rend l'état illisible et suit AC-ATWSTOPHOOK-1 (le hook passe, une ligne sur stderr).
- AC-ATWSTOPHOOK-4 : Given le Boss ou la session principale déjà relancé par le hook, When il tente encore de s'arrêter, Then le hook lit `stop_hook_active` et le budget `hookRelaunches` ; la relance qui épuise le budget (`Bump` sort en `ErrBudgetExhausted`) écrit l'arrêt motif 7 avec le détail « budget de relances épuisé » et laisse passer ; un tour qui attend un sous-agent en arrière-plan (`background_tasks` non vide) passe sans compter. Seules les fins de tour du Boss et de la session principale comptent. Le décompte compte les relances consécutives : le hook le remet à zéro par `StateStore.Update` quand le tour s'ouvre sans `stop_hook_active`.
- AC-ATWSTOPHOOK-5 : Given un état ATW, When le Boss appelle l'outil de question (`AskUserQuestion`), Then l'appel est refusé avec une raison qui renvoie à la décision et au registre, sauf si un arrêt valide est déjà écrit : l'outil reste refusé tant qu'aucun arrêt valide n'existe (aussi après un `reset` ou un `write` qui efface l'arrêt), puis autorisé, la question étant alors la forme de l'arrêt.
- AC-ATWSTOPHOOK-6 : Given un état ATW, When un sous-agent `rb-compound:*` rend son rapport par `SubagentHandback` sans l'un des quatre statuts (`DONE`, `DONE_WITH_CONCERNS`, `NEEDS_CONTEXT`, `BLOCKED`) ou en laissant une question en attente, Then `PreToolUse` sur `SubagentHandback` refuse le rapport avec la raison et le sous-agent le refait ; avec un statut, il passe. `SubagentStop` ne lit `last_assistant_message` que pour un sous-agent sans outil de rapport, et ne le bloque qu'une fois (il passe quand `stop_hook_active` est `true`), sans compter dans le budget.
- AC-ATWSTOPHOOK-7 : Given les cas limites, When ils sont rejoués, Then : un état que `Enforced` dit libre (droit de s'arrêter libre, run terminé par `finished`) n'active aucun refus, quelle que soit l'étiquette de préréglage ; un sous-agent hors Compound (Explore, agent de l'utilisateur) passe sans `Status:` ; un état `Enforced` resté d'un run interrompu renvoie une session ordinaire au travail au plus 3 fois, écrit l'arrêt motif 7 puis la libère, sans règle d'âge ; le Boss en arrière-plan ne bloque pas le tour de la session principale ; deux fins de tour simultanées ne perdent aucune relance ; une épique rejouée de bout en bout ne produit aucun arrêt hors liste et aucune boucle de relance.

## Boundaries

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: the packages of the plugin binary.

  package `internal/hook` [modified: atw-stop-hook]
      │
      │ library
      ↓
  package `internal/harness` [from atw-state-file, unchanged here]
```

### CLI API of package `internal/hook` — modified

Client code: Claude Code, qui lance `${CLAUDE_PLUGIN_ROOT}/go/bin/rb-compound hook` sans shell (`hooks/hooks.json` le fait déjà pour `SessionStart`). Le sous-commande lit l'événement JSON sur stdin et choisit sa branche par `hook_event_name`. Événements ajoutés à `hooks/hooks.json` par cette story : `Stop`, `SubagentStop`, `PreToolUse` (sur `AskUserQuestion` et `SubagentHandback`). Les autres événements de l'épique (`SubagentStart`, `PermissionDenied`) sont à run-report et permission-guard.

```
rb-compound hook                         stdin: event JSON
    nothing, exit 0                      let through (also: no state file, not Enforced)
    { "decision": "block", "reason" }    Stop, SubagentStop: back to work
    deny with reason                     PreToolUse on AskUserQuestion, SubagentHandback
```

### library API of package `internal/harness` — used, not modified; atw-state-file stays closed

```
store, err := harness.Open(dir)
state, err := store.Read()        // ErrAbsent: let through
state.Enforced()                  // false: let through; never read Presets
state.Stop                        // null or { Motive, Detail }
store.Stop(motive, detail)        // budget exhausted: motive 7
remaining, err := store.Bump(harness.HookRelaunches)   // ErrBudgetExhausted
store.Update(...)                 // reset of hookRelaunches; no new CLI command
```

Le hook ne lit ni n'écrit jamais le JSON à la main ; il n'écrit que par `StateStore`.

## Documentation updates

- change la section Hook et la liste des événements dans `README.md` — why: trois événements ajoutés, ne rien faire sans fichier d'état
- create la description des branches `Stop`, `SubagentStop` et `PreToolUse` et de leurs sorties dans l'archi du package `go/internal/hook` — why: archiman suit le contrat du hook

## Dependencies

- Dep 1: atw-state-file (B6, SUBMITTED), package Go `internal/harness` : `Open`, `Read`, `Stop`, `Bump`, `Update` (remise à zéro du décompte), `Enforced`.
- Dep 2: stop-list (B2), constantes des motifs 1 à 7 que le hook valide.
- Dep 3: atw-instructions (B3), statuts des sous-agents et la consigne qui nomme la commande d'écriture d'un arrêt ; sans elle le hook renvoie le Boss sans lui dire comment sortir.
- Dep 4: goal-trial (B5), qui dit si `allowManagedHooksOnly` bloque les hooks d'un plugin et si le Boss pose ses questions avec un outil que `Stop` ne voit pas.

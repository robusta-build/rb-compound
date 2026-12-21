---
feature: atw-stop-hook
epic: '[harness-mechanics](../../harness-mechanics.epic.md)'
infix: ATWSTOPHOOK
status: DONE
statusDate: '2026-12-20'
commit: '4a82a01'
branch: 'epic/agent-iteration-4'
resolved: '2026-12-11'
---
# Story : Un hook d'arrêt renvoie le Boss au travail tant qu'il n'a pas de motif de la liste

## Story

En tant que Nicolas, je veux que le harnais empêche le Boss et ses sous-agents de s'arrêter en mode ATW sans un des sept motifs de la liste, et refuse l'outil de question, afin de ne plus être sollicité pour des décisions que le Boss peut trancher lui-même.

## Contexte & objectif

Le sous-commande Go `rb-compound hook` lit le fichier d'état par `internal/harness` et, sur `Stop`, `SubagentStop` et `PreToolUse`, renvoie le Boss au travail tant qu'aucun arrêt valide n'est écrit. Il refuse l'outil de question et le rapport d'un sous-agent sans statut. Sans fichier d'état, il ne fait rien. La liste de sept motifs et les consignes restent au prompt, hors story.

## Livré

### Requirements

- R-ATWSTOPHOOK-01: `Run` reads stdin once and dispatches on `hook_event_name`; `Stop`, `SubagentStop` and `PreToolUse` go to their guards, any other value, a missing field or a non-JSON stdin to the SessionStart branch, whose outputs and exit codes are unchanged.
- R-ATWSTOPHOOK-02: no state file or a `cwd` outside a git repository lets through, exit 0, nothing on stdout or stderr, no file and no lock written.
- R-ATWSTOPHOOK-03: an unreadable state, a stop with a motive outside 1 to 7 included, or any write error of `internal/harness` lets through, exit 0, one line on stderr.
- R-ATWSTOPHOOK-04: every ATW guard lets through when `State.Enforced()` is false; no guard reads `Presets`.
- R-ATWSTOPHOOK-05: the caller is classified from `agent_id` and `agent_type`: main session, Boss, Compound sub-agent, other; other always passes.
- R-ATWSTOPHOOK-06: the hook writes the state only through `StateStore.Update`, `Bump` and `Stop`.
- R-ATWSTOPHOOK-21: at a turn end of the main session or the Boss with `stop_hook_active` false, a non-zero `counters.hookRelaunches` is reset to 0 by `StateStore.Update` before the decision.
- R-ATWSTOPHOOK-22: a non-empty `background_tasks` lets through without counting.
- R-ATWSTOPHOOK-23: a stop with motive 1 to 7 and a non-blank detail lets through.
- R-ATWSTOPHOOK-24: otherwise `Bump(HookRelaunches)` counts one relaunch and the hook blocks with the turn-end reason, which names the closed list, the full command path and the relaunches left.
- R-ATWSTOPHOOK-25: `ErrBudgetExhausted` from `Bump` writes the stop motive 7 with the detail `budget de relances épuisé`, then lets through.
- R-ATWSTOPHOOK-26: `PreToolUse` on `SubagentHandback` from the Boss applies R-ATWSTOPHOOK-22 to -25 without the reset, a block written as a deny.
- R-ATWSTOPHOOK-41: `PreToolUse` on `AskUserQuestion` from the main session or the Boss is denied with the question reason while no valid stop exists, and allowed once one exists; nothing is counted.
- R-ATWSTOPHOOK-42: a deny uses `hookSpecificOutput` with `permissionDecision: "deny"` and `permissionDecisionReason`.
- R-ATWSTOPHOOK-61: `PreToolUse` on `SubagentHandback` from a Compound sub-agent is denied with the status reason when `tool_input.message` has no valid status block; nothing is counted.
- R-ATWSTOPHOOK-62: `SubagentStop` of a Compound sub-agent reads the report from the last `SubagentHandback` of its transcript, else `last_assistant_message`, blocks once without a valid status block, and lets through when `stop_hook_active` is true; nothing is counted.
- R-ATWSTOPHOOK-63: the status block grammar is the one of §Boundaries, aligned on `atw.md` §Sub-agent contract.
- R-ATWSTOPHOOK-81: `hooks/hooks.json` declares `Stop`, `SubagentStop` and `PreToolUse` (matcher `AskUserQuestion|SubagentHandback`) with the command, args and timeout of `SessionStart`.
- R-ATWSTOPHOOK-82: `Run` takes `Deps`; `cmd/rb-compound/hook.go` passes `harness.Open`.
- R-ATWSTOPHOOK-83: guards are registered per event in order, the first block wins; run-report adds its `SubagentStop` guard without touching the ATW guards.

### Acceptance Criteria

- AC-ATWSTOPHOOK-1 : Given aucun fichier d'état dans le worktree de la session, When `Stop`, `SubagentStop` ou `PreToolUse` se déclenche, Then le hook ne dit rien, sort avec le code 0 et n'écrit aucun fichier ; un état illisible ne bloque rien et écrit une ligne sur stderr (exit 0) ; le hook tourne sans shell sur Windows, macOS et Linux.
- AC-ATWSTOPHOOK-2 : Given un état ATW qui lie le Boss (`Enforced`) sans arrêt écrit, When le Boss ou la session principale tente de finir son tour, Then le hook le renvoie au travail avec une raison qui rappelle la liste fermée et la commande, chemin complet, pour écrire un motif, et compte une relance par `Bump`.
- AC-ATWSTOPHOOK-3 : Given un état ATW portant un arrêt, When le Boss (`SubagentStop`) ou la session principale (`Stop`) finit son tour, Then il passe si le numéro est un entier de 1 à 7 avec un détail non vide, et il est renvoyé au travail sinon, comme sans arrêt. Ce « sinon » couvre les arrêts que le fichier d'état peut contenir (un arrêt sans motif valide écrit, ou aucun arrêt) ; un numéro hors de 1 à 7 ne peut venir que d'une édition à la main, rend l'état illisible et suit AC-ATWSTOPHOOK-1 (le hook passe, une ligne sur stderr).
- AC-ATWSTOPHOOK-4 : Given le Boss ou la session principale déjà relancé par le hook, When il tente encore de s'arrêter, Then le hook lit `stop_hook_active` et le budget `hookRelaunches` ; la relance qui épuise le budget (`Bump` sort en `ErrBudgetExhausted`) écrit l'arrêt motif 7 avec le détail « budget de relances épuisé » et laisse passer ; un tour qui attend un sous-agent en arrière-plan (`background_tasks` non vide) passe sans compter. Seules les fins de tour du Boss et de la session principale comptent. Le décompte compte les relances consécutives : le hook le remet à zéro par `StateStore.Update` quand le tour s'ouvre sans `stop_hook_active`.
- AC-ATWSTOPHOOK-5 : Given un état ATW, When le Boss appelle l'outil de question (`AskUserQuestion`), Then l'appel est refusé avec une raison qui renvoie à la décision et au registre, sauf si un arrêt valide est déjà écrit : l'outil reste refusé tant qu'aucun arrêt valide n'existe (aussi après un `reset` ou un `write` qui efface l'arrêt), puis autorisé, la question étant alors la forme de l'arrêt.
- AC-ATWSTOPHOOK-6 : Given un état ATW, When un sous-agent `rbc:*` rend son rapport par `SubagentHandback` sans l'un des quatre statuts (`DONE`, `DONE_WITH_CONCERNS`, `NEEDS_CONTEXT`, `BLOCKED`) ou en laissant une question en attente, Then `PreToolUse` sur `SubagentHandback` refuse le rapport avec la raison et le sous-agent le refait ; avec un statut, il passe. `SubagentStop` ne lit `last_assistant_message` que pour un sous-agent sans outil de rapport, et ne le bloque qu'une fois (il passe quand `stop_hook_active` est `true`), sans compter dans le budget.
- AC-ATWSTOPHOOK-7 : Given les cas limites, When ils sont rejoués, Then : un état que `Enforced` dit libre (droit de s'arrêter libre, run terminé par `finished`) n'active aucun refus, quelle que soit l'étiquette de préréglage ; un sous-agent hors Compound (Explore, agent de l'utilisateur) passe sans `Status:` ; un état `Enforced` resté d'un run interrompu renvoie une session ordinaire au travail au plus 3 fois, écrit l'arrêt motif 7 puis la libère, sans règle d'âge ; le Boss en arrière-plan ne bloque pas le tour de la session principale ; deux fins de tour simultanées ne perdent aucune relance ; une épique rejouée de bout en bout, où le hook reconnaît le Boss à son `agent_type` `rbc:boss`, ne produit aucun arrêt hors liste et aucune boucle de relance (Réf : OQ-HARNESSMECH-1).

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

## Décisions

- 2026-11-29 — Les gardes sont enregistrés par événement dans une table, le premier blocage gagne ; run-report y ajoute son garde `SubagentStop` sans toucher aux gardes ATW. Why: les deux stories partagent `SubagentStop`.
- 2026-11-29 — Le hook échoue ouvert : tout état illisible laisse passer avec une ligne sur stderr. Why: un hook de plugin tourne dans toutes les sessions.

## Documentation updates

- changed la section Hook et la liste des événements dans `README.md`
- created la description des branches `Stop`, `SubagentStop` et `PreToolUse` dans `go/internal/hook/hook.archi.md`
- changed `go/go.archi.md` et `hooks/hooks.archi.md` pour les trois événements et la signature de `Run`

## Dependencies

- Dep 1: atw-state-file (B6, SUBMITTED), package Go `internal/harness` — lifted
- Dep 2: stop-list (B2), constantes des motifs 1 à 7
- Dep 3: atw-instructions (B3), statuts des sous-agents et commande d'écriture d'un arrêt
- Dep 4: goal-trial (B5), hook `command` choisi

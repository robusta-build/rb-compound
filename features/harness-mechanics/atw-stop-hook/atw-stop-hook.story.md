# Story : Un hook d'arrêt renvoie le Boss au travail tant qu'il n'a pas de motif de la liste

**Dernière mise à jour :** 2026-11-28
**Feature :** atw-stop-hook
**Epic :** [harness-mechanics](../harness-mechanics.epic.md)
**Infix :** ATWSTOPHOOK
**Status :** ACTIVE

## Story

En tant que Nicolas, je veux que le harnais empêche le Boss et ses sous-agents de s'arrêter en mode ATW sans un des sept motifs de la liste, et refuse l'outil de question, afin de ne plus être sollicité pour des décisions que le Boss peut trancher lui-même.

## Contexte & objectif

Action 3, pièce 4 du plan. Aujourd'hui rien n'empêche le Boss de finir son tour par une question ou un « je continue ? ». Le fichier d'état (atw-state-file) porte l'arrêt éventuel ; ce hook le lit et décide.

Répartition de l'épique :

- Code (cette story) : les hooks `Stop`, `SubagentStop` et `PreToolUse` dans `hooks/hooks.json`, le script `hooks/atw-stop.mjs`, la validation du numéro 1 à 7, le décompte des relances, la sortie sur budget épuisé. Un script déterministe, pas un modèle.
- Prompt (hors story) : la liste de sept motifs et son usage par le Boss (stop-list, atw-instructions), les statuts rendus par les sous-agents (atw-instructions). Cette story ne réécrit aucune consigne.

## Critères d'acceptation

- AC-ATWSTOPHOOK-1 : Given aucun fichier d'état dans le worktree de la session, When `Stop`, `SubagentStop` ou `PreToolUse` se déclenche, Then le hook ne dit rien, sort avec le code 0 et n'écrit aucun fichier.
- AC-ATWSTOPHOOK-2 : Given un état ATW sans arrêt écrit, When le Boss tente de finir son tour, Then le hook le renvoie au travail avec une raison qui rappelle la liste fermée et la commande pour écrire un motif, et compte une relance.
- AC-ATWSTOPHOOK-3 : Given un état ATW portant un arrêt, When le Boss finit son tour, Then il passe si le numéro est un entier de 1 à 7 avec un détail non vide, et il est renvoyé au travail sinon, comme sans arrêt.
- AC-ATWSTOPHOOK-4 : Given le Boss déjà relancé par le hook, When il tente encore de s'arrêter, Then le hook lit `stop_hook_active` et le budget `hookRelaunches` ; une relance dépassant le budget écrit l'arrêt motif 7 avec le détail « budget de relances épuisé » et laisse passer ; un tour qui attend un sous-agent en arrière-plan (`background_tasks` non vide) passe sans compter.
- AC-ATWSTOPHOOK-5 : Given un état ATW, When le Boss appelle l'outil de question, Then l'appel est refusé avec une raison qui renvoie à la décision et au registre, sauf si un arrêt valide est déjà écrit (OQ-ATWSTOPHOOK-2).
- AC-ATWSTOPHOOK-6 : Given un état ATW, When un sous-agent veut finir sans l'un des quatre statuts (`DONE`, `DONE_WITH_CONCERNS`, `NEEDS_CONTEXT`, `BLOCKED`) ou en laissant une question en attente, Then `SubagentStop` le renvoie à son travail avec la raison ; avec un statut, il passe.
- AC-ATWSTOPHOOK-7 : Given les cas limites, When ils sont rejoués, Then un état de préréglage `pmf` n'active aucun refus ; un état illisible ne bloque rien et écrit une ligne sur stderr (OQ-ATWSTOPHOOK-4) ; le hook tourne sans shell sur Windows, macOS et Linux ; une épique rejouée de bout en bout ne produit aucun arrêt hors liste et aucune boucle de relance.

## Boundaries

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: the packages of the plugin.

  package `hooks` [modified: atw-stop-hook]
      │
      │ library
      ↓
  package `harness` [from atw-state-file, unchanged here]
```

### CLI API of package `hooks` — modified

Client code: Claude Code, qui lance `node hooks/atw-stop.mjs` sans shell. Événements ajoutés à `hooks/hooks.json` par cette story : `Stop`, `SubagentStop`, `PreToolUse` (sur l'outil de question). Les autres événements de l'épique (`SubagentStart`, `PermissionDenied`) sont à run-report et permission-guard.

```
node hooks/atw-stop.mjs                  stdin: event JSON
    nothing, exit 0                      let through (also: no state file)
    { "decision": "block", "reason" }    Stop, SubagentStop: back to work
    deny with reason                     PreToolUse on the question tool
```

### library API of package `harness` — used, not modified

Le hook lit `HarnessState` (arrêt, budgets) et les constantes des motifs 1 à 7 de stop-list ; il ne lit jamais le JSON à la main (Gap-ATWSTOPHOOK-1).

## Open Questions & Gaps

### Gaps

- Gap-ATWSTOPHOOK-1: L'API du fichier d'état n'a aucune commande pour compter une relance du hook ; atw-state-file la fournit-il, ou ce hook écrit-il le JSON lui-même ?
- Proposition: atw-state-file ajoute `state.mjs bump hookRelaunches` et une lecture en bibliothèque ; le hook n'écrit jamais le JSON seul.
- Rationale: un seul écrivain du fichier garde le schéma exact ; le contrat est celui de la story qui précède.
- Rloq: true
- Resolution:

### Open Questions

- OQ-ATWSTOPHOOK-2: Quand un arrêt valide est écrit, le Boss peut-il poser sa question à Nicolas avec l'outil de question, ou la fin de tour suffit-elle ?
- Proposition: l'outil reste refusé tant qu'aucun arrêt valide n'est écrit, puis autorisé : la question est alors la forme de l'arrêt.
- Rationale: Nicolas voit la question sur son téléphone (`psh`), et les décisions ordinaires restent bloquées en amont.
- Rloq: true
- Resolution:

- OQ-ATWSTOPHOOK-3: Le décompte des relances se remet-il à zéro, et quand ?
- Proposition: il compte les relances consécutives et repart à zéro quand le tour suivant s'ouvre sans `stop_hook_active`.
- Rationale: une valeur réglable dans le fichier d'état ; le budget borne les boucles sans pénaliser une longue épique.
- Rloq: false
- Resolution: lgtm (storyman)

- OQ-ATWSTOPHOOK-4: Que fait le hook devant un fichier d'état illisible : bloquer, ou ne rien faire ?
- Proposition: ne rien faire et écrire une ligne sur stderr.
- Rationale: un fichier corrompu ne doit pas enfermer une session ; l'absence de garde se voit dans la sortie.
- Rloq: false
- Resolution: lgtm (storyman)

## Documentation updates

- change la section Hook et la liste des événements dans `README.md` — why: trois événements ajoutés, ne rien faire sans fichier d'état
- create la description du script `atw-stop.mjs` et de ses sorties dans `hooks/` (archi du package) — why: archiman suit le contrat du hook

## Dependencies

- Dep 1: atw-state-file (B6), fichier d'état et API de lecture, y compris le décompte des relances (Gap-ATWSTOPHOOK-1).
- Dep 2: stop-list (B2), constantes des motifs 1 à 7 que le hook valide.
- Dep 3: atw-instructions (B3), statuts des sous-agents et la consigne qui nomme la commande d'écriture d'un arrêt ; sans elle le hook renvoie le Boss sans lui dire comment sortir.
- Dep 4: goal-trial (B5), qui dit si `allowManagedHooksOnly` bloque les hooks d'un plugin et si le Boss pose ses questions avec un outil que `Stop` ne voit pas.

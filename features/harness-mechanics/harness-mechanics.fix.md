---
lastUpdate: '2026-12-04'
owner: harness-mechanics.epic.md
infix: HARNESSMECH
status: CLOSED
---

# Fix : La mécanique du harnais ATW

## FIX-HARNESSMECH-1 — Le hook Stop ATW lie toute session du worktree, pas la session du run (P1)

### Problem

Seule la session qui a lancé `rbc:boss` doit être liée par le hook d'arrêt ATW. Toute session principale du même worktree est bloquée et consomme le budget de relances partagé, jusqu'à arrêter le run d'une autre session.

### Context

Repro du 2026-12-02, autre dépôt, branche `epic/anvil` : la session A lance `boss atw anvil` (état : cible anvil, preset atw, 11 stories running). La session B, fork de A (`claude --resume <id> --fork-session`) dans le même dossier, travaille sur un autre epic.

    B fin de tour ─► atwTurnEnd ─► isBound(B) = true
                        │            (MainSession : AgentID == "")
                        ▼
                 Bump(HookRelaunches) ─► .harness-state.json (racine git, partagé avec A)
                        │ 4e blocage
                        ▼
                 ErrBudgetExhausted ─► Store.Stop {motive: 7, detail: "budget de relances épuisé"}

Vérifié dans le code :

- `Event` (`go/internal/hook/event.go`) ne lit pas `session_id`.
- `isBound` (`go/internal/hook/atw.go`) vaut `State.Enforced() && (Caller == MainSession || Caller == Boss)` ; `classify` donne MainSession dès que `AgentID` est vide.
- `harness.Open` résout la racine git du cwd ; `State` (`go/internal/harness/state.go`) n'a aucun champ session ni propriétaire.
- Les blocages de B incrémentent `HookRelaunches`, ses arrêts normaux (`!StopHookActive`) le remettent à zéro : le budget de A est faussé dans les deux sens.
- `atwQuestion` utilise le même `isBound` : `AskUserQuestion` est refusé dans toute session du worktree.

À propos du point de capture : `runReportStart` ne traite que `CompoundAgent` (Boss exclu) ; aucun garde ne reçoit aujourd'hui le SubagentStart de `rbc:boss`. Que ce payload porte `session_id` n'est pas vérifié dans le code.

L'état `.harness-state.json` de l'autre dépôt porte encore `stop` motif 7, intact. L'effacer pour reprendre le run est la décision de Nicolas.

### Intended fix

Le run enregistre la session qui l'a lancé, et seuls cette session et son Boss sont liés. Toute autre session, fork compris, passe sans blocage et sans toucher au compteur.

### Resolution proposal

- Retenu : enregistrer le `session_id` propriétaire dans l'état au démarrage du run (SubagentStart de `rbc:boss`), lire `session_id` dans `Event`, filtrer dans `isBound` ; coût : un champ d'état, donc une version de schéma.
- Un fork reçoit un nouveau `session_id`, donc n'est pas lié.
- Contrainte : test de non-régression, deux sessions sur le même worktree, une seule liée, le compteur de l'autre jamais touché.
- Contrainte : `atwQuestion` et la remise à zéro du compteur passent par le même filtre.
- Point ouvert : un ancien état sans propriétaire ne lie personne ou garde le comportement actuel, non tranché.

- Fixed: 2026-12-04

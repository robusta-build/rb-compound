---
feature: pmf-indicator
epic: harness-mechanics
infix: PMFINDICATOR
status: ACTIVE
resolved: '2026-12-12'
---

# Story : un indicateur pmf écrit par le hook, par session

## Story

En tant que Nicolas, je veux que `pmf on` et `pmf off` soient écrits par le hook sur le message que je tape, dans un indicateur par session, afin que boss lancé en arrière-plan et les gardes de push connaissent pmf sans que l'agent principal le leur transmette.

## Contexte & objectif

Aujourd'hui `pmf on` ne vaut que pour l'agent principal et n'écrit rien (`agents/boss.md` §pmf, `skills/compound-routine/SKILL.md` §pmf). Boss tourne en sous-agent, en arrière-plan: il ne reçoit que son prompt de lancement. `pmf on` puis `boss` répond « I need a feature name »; `pmf on` puis `boss <epic>` se déroule hors pmf et ne pousse pas. Le seul état durable, le preset `pmf` de `.harness-state.json`, n'est écrit que par un boss qui sait déjà que pmf est actif. Transmettre `pmf on` dans le prompt de boss est fragile: l'agent principal peut l'oublier après une compaction, ou l'écrire sans que je l'aie tapé.

Le but: un indicateur `.harness-pmf.json` à la racine du worktree, écrit seulement par `rbc hook` sur un nouvel événement `UserPromptSubmit` synchrone, lu par les gardes. Aucun modèle n'est dans la boucle d'écriture. Les fichiers du harnais sont déjà exclus de git par `.git/info/exclude`; celui-ci s'y ajoute.

Le hook ne reconnaît que le message entier `pmf on` ou `pmf off`, après un trim (espaces et casse tolérés), jamais la première ligne d'un message plus long. Il reconnaît aussi tout champ de la charge utile qui distingue un message tapé, si la documentation en donne un (elle n'en montre aucun): la garantie qu'aucun modèle n'active pmf n'est pas promise absolue, un compte rendu de sous-agent identique au message entier étant seulement improbable, à confirmer au design. Réf : Gap-PMFINDICATOR-1, OQ-PMFINDICATOR-2.

Le fichier vit à la racine du worktree, jamais dans le dossier git commun: pmf pousse la branche courante, un run d'un autre worktree n'en hérite pas. Réf : OQ-PMFINDICATOR-4.

Pour une session, pmf est actif si son identifiant figure dans le fichier. Fichier absent, illisible ou sans la session: pmf coupé. Une liste de sessions et non un champ unique: deux sessions du même worktree ne s'écrasent pas, même famille de bug que FIX-HARNESSMECH-1 (corrigé, liaison par `session_id`).

Pourquoi `harness-mechanics`: la story ajoute un événement de hook, un fichier du harnais et un contexte de départ de sous-agent, comme `atw-stop-hook` et `run-report`. Elle ne double ni l'un ni l'autre ni FIX-HARNESSMECH-1. Elle ajoute une entrée distincte de `hooks/hooks.json`, synchrone, à côté de l'entrée asynchrone `UserPromptSubmit` de la story `audit-journal` (épique `agent-iteration-3`).

## Qui lit l'indicateur

- `SubagentStart` pour `rbc:boss`: quand l'indicateur est actif, ajoute « pmf: on » au contexte de départ, comme la consigne de rapport (`Verdict.Context`). `boss.md` §pmf lit pmf dans ce contexte seulement; « le message de lancement compris » disparaît. Un `pmf on` écrit dans le prompt de boss ne compte pour rien: l'indicateur est la seule source. Réf : OQ-PMFINDICATOR-5.
- `PreToolUse` sur `Bash|PowerShell`: refuse `harness write --preset pmf` quand l'indicateur est coupé; `pushGuardBinds` exige l'indicateur, en plus du preset, pour laisser pousser un run pmf.
- `SessionStart` (`startup|clear|compact|resume`): nettoyage des sessions absentes; à la reprise (`--resume`, `--continue`, `/resume`) la session est retirée, pmf est coupé et je retape `pmf on` (l'identifiant ne change pas, pmf resterait actif des jours sans que je le sache); après une compaction, rappel « pmf: on » à l'agent principal. Réf : OQ-PMFINDICATOR-3.
- La statusline (« PMF » tant que l'indicateur est actif) reste optionnelle; aucun AC ne la couvre.

## À vérifier avant le design

Faits de la documentation de Claude Code (hooks), relus le 2026-12-11. Chaque point est une vérification de designman, sans entrée.

- `UserPromptSubmit` porte le texte tapé dans le champ `prompt`, peut bloquer (`decision: "block"` avec `reason`, ou exit 2) et ajouter `additionalContext`.
- `SubagentStart` peut injecter `additionalContext`, ré-injecté après compaction automatique. La documentation ne dit rien des sous-agents en arrière-plan: confirmer que boss lancé en arrière-plan reçoit « pmf: on ».
- Dans un sous-agent la documentation donne `agent_id` et `agent_type`, et `session_id` comme « identifiant de la session courante », sans dire s'il s'agit de la session principale. Observé: `.harness-state.json` a `owner` égal à la session principale et les transcripts des sous-agents portent son `sessionId`. Confirmer pour `SubagentStart` et `PreToolUse`.
- `SessionStart` accepte le matcher `resume` (`--resume`, `--continue`, `/resume`), avec `source: "resume"`; `fork` existe aussi. La documentation ne dit pas si `session_id` est conservé à la reprise. Un fork reçoit un nouvel identifiant (FIX-HARNESSMECH-1), donc ne reprend pas pmf.
- Comment `SessionStart` distingue une session absente d'une session vivante du même worktree: le nettoyage ne doit jamais couper pmf d'une session ouverte.

## Acceptance Criteria

- AC-PMFINDICATOR-1 : Given une session sans pmf, When je tape le message `pmf on`, Then le hook ajoute la session à `.harness-pmf.json`, fichier créé à la racine du worktree et exclu de git; When je tape `pmf off`, Then la session en est retirée et le fichier est supprimé s'il ne reste personne; tout autre message rend la main aussitôt, sans lecture ni écriture.
- AC-PMFINDICATOR-2 : Given deux sessions dans le même worktree, When l'une tape `pmf on` ou `pmf off`, Then l'autre garde son état: pmf n'est actif que pour la session inscrite.
- AC-PMFINDICATOR-3 : Given une session pmf qui lance `rbc:boss` en arrière-plan, When `SubagentStart` se déclenche, Then le contexte de départ de boss porte « pmf: on » et boss lit pmf là seulement; sans indicateur actif la ligne est absente, et un `pmf on` écrit dans le prompt de boss ne compte pour rien.
- AC-PMFINDICATOR-4 : Given l'indicateur coupé pour la session, When un agent lance `harness write --preset pmf`, Then `PreToolUse` refuse; Given un run au preset `pmf`, When un push est tenté, Then il passe seulement si l'indicateur est actif pour la session.
- AC-PMFINDICATOR-5 : Given pmf actif, When une session démarre, est effacée (`/clear`), est reprise (`resume`) ou est compactée, Then les sessions absentes sont retirées au démarrage et au `/clear`, la session reprise est retirée à son tour (pmf coupé, je retape `pmf on`), et après la compaction l'agent principal reçoit le rappel « pmf: on »; rien n'est rappelé si pmf est coupé.
- AC-PMFINDICATOR-6 : Given `pmf off` dont l'écriture échoue (binaire absent, délai dépassé, disque), When je tape le message, Then le hook le bloque avec « pmf off a échoué : <cause> », jamais en silence, et la sortie de secours `rm .harness-pmf.json` est documentée.
- AC-PMFINDICATOR-7 : Given les cas limites, When ils sont rejoués, Then fichier absent, illisible ou corrompu = pmf coupé pour tous les lecteurs, donc aucun push; session plantée sans `pmf off` = ignorée par les autres sessions et nettoyée au `SessionStart` suivant; run dans un autre worktree (`wk`) = indicateur non vu, cohérent puisque pmf pousse la branche courante, à documenter; reprise de session = pmf coupé; message qui contient `pmf on` sans l'être entièrement (hors espaces et casse) = ignoré, première ligne d'un message plus long comprise.

## Boundaries

```likec4
specification {
  element module
  element external
  tag modified
}
model {
  claudeCode = external 'Claude Code (hooks)'
  user = external 'Nicolas (messages pmf on|off)'
  go = module 'go (rbc)' {
    #modified
    description 'pmf-indicator'
  }
  claudeCode -> go 'CLI'
  user -> claudeCode 'prompt'
}
```

- CLI API of module `go` (`rbc`) — modified

Client code: Claude Code, qui appelle `rbc hook` sur chaque événement enregistré.

```
rbc hook   +1 event: UserPromptSubmit (sync, own entry in hooks/hooks.json)
           message "pmf on"  (whole message, trimmed, case-insensitive) -> add session to .harness-pmf.json
           message "pmf off" -> remove session, delete file when empty
           other message     -> exit 0 at once, no read, no write
           SubagentStart rbc:boss -> context "pmf: on" when the session is active
           PreToolUse Bash|PowerShell -> refuse `harness write --preset pmf`, gate pmf pushes
           SessionStart       -> clean absent sessions, remind "pmf: on" after compact
.harness-pmf.json  { "version": 1, "sessions": { "<session_id>": "<UTC time>" } }
```

Le nom des fichiers Go, le découpage interne et la lecture de `session_id` par `Event` sont arrêtés par designman. `rbc harness` n'écrit pas l'indicateur.

## Documentation updates

- change §pmf, `pmf on` et `pmf off` écrivent l'indicateur in `skills/compound-routine/SKILL.md` — why: la section dit aujourd'hui que pmf n'écrit rien
- change §pmf, pmf lu dans le contexte de départ, « le message de lancement compris » retiré in `agents/boss.md` — why: boss lit l'indicateur, plus le prompt
- change l'événement `UserPromptSubmit` synchrone et le matcher de `SessionStart` in `hooks/README.md` — why: nouvelle entrée de `hooks.json`
- change le fichier `.harness-pmf.json`, ses lecteurs et la sortie de secours in `go/internal/hook/README.md` et `go/go.archi.md` — why: nouveau fichier du harnais et nouveaux lecteurs
- create le terme indicateur pmf in `skills/compound-routine/references/ubiquitous-language.md` — why: terme nouveau

## Dependencies

- Dep 1: `no-slang` (épique `agent-iteration-3`) — `pmf on|off` reste une commande documentée, OQ-NOSLANG-4 (signée `lgtm (storyman)`); la reconnaissance du message ne change pas.
- Dep 2: `no-git-flow` (épique `agent-iteration-3`) — si OQ-NOGITFLOW-3 retire le push de pmf, la garde de push de AC-PMFINDICATOR-4 perd son objet et l'indicateur ne sert plus qu'à boss.
- Dep 3: `audit-journal` (épique `agent-iteration-3`) — il enregistre un `UserPromptSubmit` asynchrone; celui-ci en est un second, synchrone, en entrée distincte de `hooks/hooks.json`.

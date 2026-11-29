---
lastUpdate: '2026-11-29'
feature: run-report
infix: RUNREPORT
status: SUBMITTED
statusDate: '2026-11-29'
commit: '5e75ce3'
---
# Story : Rapport factuel de chaque sous-agent, durées mesurées par le harnais

## Story

En tant que Nicolas, je veux que chaque sous-agent laisse un rapport factuel de son travail, dont le harnais mesure lui-même le début, la fin et la durée, afin que le relecteur et la porte de merge s'appuient sur des pièces et non sur le récit de l'auteur.

## Context & goal

Action 8 du plan, épique `harness-mechanics` (B8). Les agents écrivent la part déclarée du rapport (fichiers, commandes, tests, rulings, statut) ; le harnais mesure début, fin et durée par `SubagentStart` et `SubagentStop` et refuse la fin d'un sous-agent sans rapport valable. Juger si le rapport dit vrai revient à `merge-review`.

## Delivered

### Requirements

- R-RUNREPORT-01 : `hooks/hooks.json` declares `SubagentStart`, no matcher, with the command, args and timeout of the other entries.
- R-RUNREPORT-02 : `guards` gains `SubagentStart: {runReportStart}`; `runReportEnd` is appended last to `SubagentStop` and `PreToolUse`; the ATW guards and their order are unchanged (R-ATWSTOPHOOK-83).
- R-RUNREPORT-03 : `Verdict` gains `Context`; at `SubagentStart` a non-empty `Context` prints `hookSpecificOutput {hookEventName: "SubagentStart", additionalContext}`; the first verdict with `Block` or `Context` ends the dispatch.
- R-RUNREPORT-04 : the run-report guards act only when `State.Enforced()` is true and the caller is `CompoundAgent`; otherwise they return the zero `Verdict` without opening the report store.
- R-RUNREPORT-05 : `Deps` gains `Reports` and `Now`; `cmd/rb-compound/hook.go` passes `harness.OpenReports` and `time.Now`; a nil `Reports` lets through.
- R-RUNREPORT-06 : `runReportEnd` acts at `PreToolUse` only on `SubagentHandback`; it reads the report on disk, never `tool_input`, `Status:` of the message, nor `background_tasks`.
- R-RUNREPORT-21 : the report of the current run is `<worktree root>/.harness-reports/<agent_id>.json`; `Path` returns it absolute, `ErrInvalidAgentID` for an unsafe id.
- R-RUNREPORT-22 : the report file follows §Report file: declared keys required, `files`, `commands`, `ruled` possibly empty, `version` 1, `story` non-blank for every agent (epic slug or prompt target when there is no story).
- R-RUNREPORT-23 : `Check` returns `ErrNoReport` for an absent file and a `*FieldError` naming the JSON path for every other fault of §Contracts; a status among the four passes whatever its value.
- R-RUNREPORT-24 : `measured` and `missing` written by the agent are replaced by the harness.
- R-RUNREPORT-41 : `runReportStart` calls `Begin` and returns the context of §Reasons with the returned path.
- R-RUNREPORT-42 : `Begin` keeps the start of a run not ended, and after an ended run archives the report as `<agent_id>.<n>.json` and starts a new run.
- R-RUNREPORT-43 : `Complete` writes `measured` from the recorded start and `now`; without a recorded start, only `end` is written.
- R-RUNREPORT-44 : the end of a run is written once: at the accepted hand-back, or at `SubagentStop` when the run is not ended; an end event on an ended run writes nothing.
- R-RUNREPORT-45 : times come from `Deps.Now` only, RFC 3339 UTC, whole seconds, `seconds` never negative.
- R-RUNREPORT-46 : one record and one report per `agent_id`, atomic writes, no lock.
- R-RUNREPORT-61 : a fault at `PreToolUse` on `SubagentHandback` calls `Refuse` with `State.Budgets.HookRelaunches`: a count left → deny with the refusal reason; `ErrBudgetExhausted` → `Missing`, let through.
- R-RUNREPORT-62 : at `SubagentStop` on a run not ended, a transcript holding a `SubagentHandback` call is a final end: valid → `Complete`, fault → `Missing`, never a block. Without that call: valid → `Complete`; fault → `Refuse`, block while a count is left, `Missing` and let through once spent.
- R-RUNREPORT-63 : the refusal reason is the same at both events and names the absolute path, the fault, the expected fields, the four statuses and the refusals left.
- R-RUNREPORT-64 : the refusal count lives in the run's record; the run-report guards never write the state file and never touch `counters.hookRelaunches`.
- R-RUNREPORT-65 : the stub carries `version`, `agent` (the event's `agent_type`), `missing: true`, `fault` and `measured`, and replaces the agent's file.
- R-RUNREPORT-81 : `Begin` creates `.harness-reports/` and adds `/.harness-reports/` once to `info/exclude`; `excludeFromGit` takes the line to add, the state file keeps its line.
- R-RUNREPORT-82 : the record of a run lives in `.harness-reports/.runs/<agent_id>.json`, read and written by the store only.
- R-RUNREPORT-83 : every `skills/*-method/SKILL.md` except `boss-method` carries the end-of-mission paragraph of §Prose.

### Acceptance Criteria

- AC-RUNREPORT-1 : Given une épique ATW en cours, When un sous-agent Compound (hors Boss) termine son travail, Then un rapport existe avec son agent, sa story, son statut parmi les quatre (`DONE`, `DONE_WITH_CONCERNS`, `NEEDS_CONTEXT`, `BLOCKED`), ses fichiers modifiés, ses commandes, ses tests et ses rulings.
- AC-RUNREPORT-2 : Given un sous-agent qui s'est lancé et terminé, When on lit son rapport, Then début, fin et durée y figurent, écrits par le harnais, et toute valeur de temps fournie par l'agent est écrasée. Si le harnais n'a pas vu le début, seule la fin figure : le relecteur lit « durée inconnue », aucune durée n'est inventée.
- AC-RUNREPORT-3 : Given un sous-agent qui veut rendre la main sans rapport, ou avec un rapport illisible, incomplet ou au statut hors des quatre, When il appelle `SubagentHandback` (ou, sans cet outil, quand `SubagentStop` s'exécute), Then l'appel ou la fin est refusé, avant que le Boss lise quoi que ce soit, et la raison redonne le chemin, les champs attendus et les quatre statuts.
- AC-RUNREPORT-4 : Given un refus répété, When le budget de refus de cette exécution est épuisé, Then le sous-agent est laissé finir, le harnais écrit dans le fichier de rapport de l'exécution une pièce marquée « rapport manquant » avec sa part mesurée, visible du relecteur ; le hook ne boucle pas, le fichier d'état n'est pas touché et le compteur du Boss n'est pas consommé.
- AC-RUNREPORT-5 : Given aucun fichier d'état, un état `finished`, un état qui ne lie pas le Boss, le Boss lui-même, un agent hors Compound ou un agent interne de Claude Code (suggestion de prompt, `/btw`), When un sous-agent démarre ou termine, Then les hooks ne font rien : ni rapport exigé, ni horodatage, ni refus.
- AC-RUNREPORT-6 : Given les cas limites, When ils sont rejoués, Then :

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


## Decisions

- 2026-11-29 — Le rapport est contrôlé au `PreToolUse` sur `SubagentHandback` et au `SubagentStop` pour un agent sans cet outil, avec la même raison de refus. Why: la plateforme redemande l'appel jusqu'à trois fois.
- 2026-11-29 — Les refus sont comptés dans le registre de l'exécution, dans la limite de `budgets.hookRelaunches`, sans écrire le fichier d'état. Why: le compteur du Boss reste intact.

## Open Questions & Gaps

- Gap-RUNREPORT-20 : le rejeu de bout en bout repose sur trois faits non vérifiés : instants `SubagentStart` / `SubagentStop` d'un sous-agent en arrière-plan, `agent_id` conservé à la reprise, `cwd` d'un sous-agent isolé en worktree.
- Proposition: rejouer les trois cas dans une vraie session ATW avant B9 (`merge-review`).
- Rloq: false
- Resolution: lgtm (storyman)

## Documentation updates

- changed le format du rapport, le dossier `.harness-reports/` et la règle « durées mesurées, jamais déclarées » in `README.md` §Hook
- changed `go/internal/harness/README.md` (§Run reports, `ReportStore`)
- changed la branche `SubagentStart` / `SubagentStop` / `PreToolUse` in `go/internal/hook/hook.archi.md`, `hooks/hooks.archi.md`, `go/internal/harness/harness.archi.md`, `go/go.archi.md`, `go/cmd/rb-compound/rb-compound.archi.md`
- changed la fin de mission de chaque sous-agent in `skills/*-method/SKILL.md` (section Run report)

## Dependencies

- Dep 1: `atw-state-file` (B6) : fichier d'état, base de l'inactivité des hooks.
- Dep 2: `atw-stop-hook` (B7, SUBMITTED) : `hooks/hooks.json`, le dispatch de `go/internal/hook` par `hook_event_name`, l'ordre des gardes (R-ATWSTOPHOOK-83) et le budget de relances.
- Dep 3: `atw-instructions` (B3) : les quatre statuts de sous-agent et leur transmission.
- Dep 4: consommé par `merge-review` (B9), qui juge le rapport contre le diff.

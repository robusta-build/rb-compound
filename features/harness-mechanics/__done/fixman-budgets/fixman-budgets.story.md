---
feature: fixman-budgets
infix: FIXMANBUDGETS
status: DONE
statusDate: '2026-12-20'
commit: '4a82a01'
branch: 'epic/agent-iteration-4'
---
# Story : Un bug dans le périmètre se corrige en boucle, dans un budget

## Story

En tant que Nicolas, je veux qu'en mode ATW un bug du périmètre de l'épique soit répertorié et corrigé en boucle, dans un budget compté par le harnais, afin que le Boss ne me pose aucune question sur un bug qu'il peut corriger et ne s'arrête que budget épuisé (motif 7).

## Context & goal

Action 6 du plan. Un bug du périmètre déclaré par l'épique (lignes `Mode : modifiable-by-this-epic`) est répertorié par Fixman et corrigé en boucle par le Boss ; le harnais compte les tours, refuse une tentative sans changement sur le même modèle et signale le budget épuisé, qui arrête la course sur le motif 7. Le jugement reste aux agents, l'exactitude au harnais.

## Delivered

### Requirements

- R-FIXMANBUDGETS-01 : `harness attempt --bug <key> --model <id> [--changed <text>]` calls `StateStore.Attempt` and, counted, exits 0 with the rounds left for the bug on stdout.
- R-FIXMANBUDGETS-02 : A refusal exits 1 with one stdout line, `same-model-no-change` or `budget-exhausted` followed by every spent counter as `<counter> <n>/<max>`, comma-separated, order fixRounds, hookRelaunches, minutes; stderr empty.
- R-FIXMANBUDGETS-03 : A missing or blank `--bug` or `--model`, or an unknown argument, exits 1 with one stderr line and counts nothing; `--changed` absent reads as empty.
- R-FIXMANBUDGETS-04 : No state file exits 3, outside a repository 2, a write failure or a held lock 4; nothing is counted.
- R-FIXMANBUDGETS-05 : `bump` keeps refusing every counter but `hookRelaunches`; the `harness` usage line lists `attempt`.
- R-FIXMANBUDGETS-21 : The schema is version 2: `counters.fixRounds` is an object of round counts keyed by bug, and `attempts`, a list of `{bug, round, model, changed, at}`, follows `counters`.
- R-FIXMANBUDGETS-22 : A version 1 file is read with `counters.fixRounds` dropped and version 2 in memory, rewritten as version 2 at the next write only; a version above 2 is refused.
- R-FIXMANBUDGETS-23 : The file always writes `fixRounds` as an object and `attempts` as a list, never `null`.
- R-FIXMANBUDGETS-24 : A non-object `counters.fixRounds`, a negative round count, an attempt with a blank `bug` or `model`, a `round` below 1 or an `at` outside RFC 3339 is refused with a `FieldError` named by its path.
- R-FIXMANBUDGETS-25 : `Attempt` runs its read, checks and write under the lock of `Update`; a refusal or an error leaves the file unchanged.
- R-FIXMANBUDGETS-26 : `Attempt` refuses with `BudgetExhausted` when the bug's rounds, `hookRelaunches` or the minutes without progress reach their budget, listing every spent counter; this check comes before the change check.
- R-FIXMANBUDGETS-27 : Minutes without progress run from the earliest attempt not older than the committer date of HEAD; with none, the call opens the loop at 0 minutes.
- R-FIXMANBUDGETS-28 : `Attempt` refuses with `SameModelNoChange` when the bug's previous attempt used the same model and the trimmed `changed` is empty or equal to the previous one; the first attempt of a bug and an attempt on another model pass.
- R-FIXMANBUDGETS-29 : An accepted attempt adds one to the bug's round count, appends an `Attempt` stamped with its round and the current UTC time, and returns the bug's budget minus its round.
- R-FIXMANBUDGETS-30 : `Spent()` and the resume check of `Launch` read `hookRelaunches` only; `Bump` refuses `fixRounds` and `minutes` with a `FieldError` on `counter`.
- R-FIXMANBUDGETS-31 : `Launch` on the same batch keeps the round counts and the attempts; `--reset` and another batch start them empty.
- R-FIXMANBUDGETS-41 : `agents/boss.md` lists `rb-compound:fixman` among its agents, and `boss-method` launches it in an ATW run only.
- R-FIXMANBUDGETS-42 : `fixman-method` gains `references/fix-loop.md`, the ladder `retry-with-change`, `fixman`, `stronger-model`, `nicolas` and the loop contract, read by the Boss with Read in ATW.
- R-FIXMANBUDGETS-43 : In ATW, in an epic carrying at least one `Mode :` line, a bug whose correction touches only boundaries the epic declares `Mode : modifiable-by-this-epic`, and tests still red after the two relaunches of Phase 6, are captured by Fixman in the epic's fix document before any attempt; the entry key is the `--bug`.
- R-FIXMANBUDGETS-44 : The Boss runs `harness attempt` before each correction and launches tddman on the fix entry only on exit 0, with the attempt's model.
- R-FIXMANBUDGETS-45 : Each failed attempt climbs one rung, never back and never skipped by choice; the stronger-model rung repeats with a new declared change while `attempt` accepts.
- R-FIXMANBUDGETS-46 : A `budget-exhausted` refusal, or no tier above the previous model, ends the loop on motive 7 with a detail naming the bug key and its counters; no other question about that bug reaches Nicolas.
- R-FIXMANBUDGETS-47 : After each attempt the Boss runs `harness check boundaries`; exit 1 stops the run on motive 5 with the gate's lines, without a further attempt.
- R-FIXMANBUDGETS-48 : A bug outside the declared scope becomes a Fixman ticket with no attempt; the independent stories go on, motive 5 when the rest depends on it (OQ-HARNESS-7).
- R-FIXMANBUDGETS-49 : A bug without reproduction is captured and gets no attempt.
- R-FIXMANBUDGETS-50 : `fixman-method` gains an ATW mode ending its report with the `Status:` line, and `references/atw.md` puts `Mode: atw` on line 1 of each fixman launch.
- R-FIXMANBUDGETS-51 : `stop-list.md` hands red tests after the Phase 6 relaunches to the fix loop when the epic carries a `Mode :` line; motive 7 keeps the nicolas rung, an agent BLOCKED, the failing design check, a stopped submit, and red tests in an epic without a `Mode :` line.
- R-FIXMANBUDGETS-52 : The Boss never edits `.harness-state.json` nor states a counter; on exit 3 it runs each rung once, uncounted.
- R-FIXMANBUDGETS-53 : In an epic without a `Mode :` line the loop is off: no fix entry, no `harness attempt`, no gate call from the loop; red tests after the two relaunches of Phase 6 stop on motive 7.

### Acceptance Criteria

- AC-FIXMANBUDGETS-1 : Given un bug dans le périmètre déclaré de l'épique, When le Boss le rencontre en ATW, Then il est répertorié dans le document fix de l'épique et corrigé en boucle, sans question à Nicolas.
- AC-FIXMANBUDGETS-2 : Given une tentative de correction, When le Boss la lance, Then le harnais l'enregistre avec son modèle et le changement déclaré depuis la précédente, et le compteur de tours du bug monte sans que l'agent le déclare ; les compteurs de deux bugs restent séparés.
- AC-FIXMANBUDGETS-3 : Given une tentative sur le même modèle que la précédente avec un changement vide ou identique à celui de la précédente, When le Boss la demande, Then le harnais la refuse et le Boss doit changer le contexte, le découpage, le plan ou le modèle.
- AC-FIXMANBUDGETS-4 : Given les tentatives échouées, When le Boss monte l'échelle, Then l'ordre est réessayer avec un changement, Fixman, modèle plus capable, puis Nicolas, sans échelon sauté ni répété à l'identique (vérifié par un essai : worktree jetable, test en échec posé, budget abaissé à 2, la course finit en motif 7 nommant le bug).
- AC-FIXMANBUDGETS-5 : Given un budget épuisé (tours, relances ou temps sans avancée), When le Boss veut tenter encore, Then le harnais refuse, le refus nomme le compteur épuisé, le Boss s'arrête avec le motif 7 et un détail nommant le bug et les compteurs, et c'est la seule question posée à Nicolas pour ce bug.
- AC-FIXMANBUDGETS-6 : Given un bug dont la correction sort du périmètre, When le Boss le rencontre, Then il suit la proposition de OQ-HARNESS-7 de l'épique (ticket Fixman, poursuite des stories indépendantes, arrêt motif 5 si la suite en dépend), réf : OQ-HARNESS-7.
- AC-FIXMANBUDGETS-7 : Given les cas limites, When ils sont rejoués, Then un bug corrigé qui en fait apparaître un autre ouvre une nouvelle entrée avec son propre budget de tours ; un bug rouvert par `fixman reopen` garde ses tours déjà comptés ; un fichier d'état absent ne compte rien et ne bloque rien (sortie 3) ; une correction qui touche un module en lecture seule est un arrêt motif 5 de la porte, jamais une tentative de plus ; un bug sans reproduction reste répertorié sans tentative comptée.

## Boundaries

Zoom : les packages du plugin, esquisses ; les noms sont fixés par designman.

```
  Arrow = depends on, from client code to the API it uses.

  skill `boss-method`  [modified: atw path]
      │ CLI
      ↓
  package `harness`  [modified: fixman-budgets]
      ↑ prose only
  skill `fixman-method`  [modified: fixman-budgets]
```

### CLI API of package `harness` — modified

Client code: skill `boss-method`, through the executable `rb-compound`.

```
rb-compound harness attempt --bug <key> --model <id> --changed "<what differs>"
    exit 0 attempt counted; stdout: remaining rounds of the bug
    exit 1 refused; stdout: same-model-no-change | budget-exhausted <counter n/max>
    exit 3 no state file; nothing counted
```

L'arrêt motif 7 passe par la commande existante `rb-compound harness stop --motive 7 --detail "<text>"` (atw-state-file).

### library API of package `harness` — modified

```go
type Attempt struct { Bug string; Round int; Model string; Changed string }
// Counters.FixRounds changes from int to map[string]int (per bug): version 2
type Counters struct { FixRounds map[string]int; HookRelaunches int; LastProgressAt string }
// State gains: Attempts []Attempt
// StateStore gains: Attempt(bug, model, changed string) (remaining int, err error)
```

Le fichier passe à `version: 2` : le changement de type de `counters.fixRounds` impose le bump (notes de conception d'atw-state-file). Un fichier de version 1 se lit avec `fixRounds` abandonné (map vide) et se réécrit en version 2 à la prochaine écriture. `Spent()` et la reprise de `write` ignorent les tours par bug (un bug épuisé refuse une tentative, il n'arrête pas la course) ; `Bump` refuse `fixRounds` : seul `attempt` compte les tours.

### library API of skill `fixman-method` — modified

Le Boss lit l'échelle et le contrat de la boucle ; Fixman répertorie, il ne compte pas.

```
Rung = retry-with-change | fixman | stronger-model | nicolas
```

## Decisions

- 2026-11-29 — Implémentation validée par l'utilisateur (demande boss `boss atw harness-mechanics` sur `epic/harness`), commit 103ee84. Why: commande `harness attempt`, schéma d'état version 2 et boucle de correction livrés en Go et en prompt, vérifications vertes (go vet, gofmt, go test, `go run ./cmd/build check`).
- 2026-11-29 — AC-FIXMANBUDGETS-1, -4, -6 et -7, dans leurs parties de prompt, restent à un rejeu : worktree jetable, test en échec posé, `budgets.fixRounds` à 2, course finie sur le motif 7 nommant le bug (D41 de `features/harness-mechanics/decisions-and-questions.md`). Why: ces AC décrivent le comportement du Boss dans une course ATW réelle, que seule une session Claude sans surveillance mesure ; la lancer est le choix de Nicolas.

## Documentation updates

- changed la section ATW de `README.md` : la boucle de correction, les budgets et leur réglage dans le fichier d'état
- changed `go/internal/harness/README.md` : sous-commande `attempt`, tentatives, compteurs par bug, `version` 2
- changed `go/internal/harness/harness.archi.md`, `go/go.archi.md` et `go/cmd/rb-compound/rb-compound.archi.md` : struct `State` en version 2, `attempt`

## Dependencies

- Dep 1: atw-state-file (B6), le schéma d'état et le package Go `go/internal/harness` avec sa CLI `rb-compound harness`, que cette story étend
- Dep 2: atw-stop-hook (B7), qui valide le numéro 7 et laisse passer l'arrêt
- Dep 3: stop-list (B2), la définition du motif 7 ; atw-instructions (B3), le chemin ATW du Boss que cette story complète
- Dep 4: boundaries-gate (B8, même lot, codée en premier), pour les lignes `Mode : modifiable-by-this-epic` qui déclarent le périmètre

---
lastUpdate: '2026-12-01'
feature: drop-batches
infix: DROPBATCHES
status: IMPLEMENTED
statusDate: '2026-12-01'
commit: '9868268'
sources: '[story](drop-batches.story.md), [brainstorm](drop-batches.brainstorm.md), [epic](../agent-iteration.epic.md)'
---

# Design: drop batches, stories start on their dependencies

Status note: validated by boss atw

## Goal

The run state of the harness moves from one batch and one stop to one target and one status per story; the Go validates `dependsOn` (unknown slug, cycle, dependency waiting outside the run) and the hook ends a turn when no story of the run is still running. The Boss picks the next story on `dependsOn`, a story-scoped stop skips only its dependants, and the words batch and grain leave the prose and the Go. The why is in the [story](drop-batches.story.md).

## Boundaries

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: directories of the plugin repository. No loop.

  agents [modified]
    │ read                 │ read                      │ CLI
    ↓                      ↓                           ↓
  skills/compound-routine  references/epicman      go/cmd/rbc [modified]
  [modified]               [modified]                │ library      │ library
                                                     ↓              ↓
                                          go/internal/hook ──→ go/internal/harness
                                          [modified] library   [modified]
                                                                  │ library
                                                                  ↓
                                                       go/internal/frontmatter
                                                       [modified]
```

### CLI API of package `cmd/rbc` in module `go` — modified

Client code: agent `boss`.

```
rbc harness write --preset atw|pmf --target <slug> [--deliver <branch>] [--reset]
  stdout  fresh <target> | resumed <target> | reset <target> | replaced <old target> by <target>
          then, unchanged: preset: <old> -> <new> | rollback: git reset --hard pmf/<target>/avant | warning: …
  exit 1  --batch or --epic: unknown argument; no --target; a slug that names no story nor epic, or both;
          pmf on a story; a state file holding `batch` without --reset (field named on stderr);
          the refusals of today (detached HEAD, no commit, --deliver with pmf, bad branch)
rbc harness stop [--story <slug>] --motive <1..7> --detail "<text>"
  with --story  a story stop; exit 1 when the story is not in the run or the motive is not 4 or 7
  without       the run stop, unchanged
rbc harness read                   // the state as JSON, with `target` and `stories`
rbc frontmatter check <target>     // `dependsOn` accepted on a .story; a `grain:` line reads as an unknown key
```

Exit codes of `write`, `stop` and `read` are unchanged (1 refused, 2 not a repository, 3 no state file, 4 write failure). `--epic` keeps its meaning on `check gate` and `forge open-pr`, where it is a path.

### library API of package `harness` in module `go` — modified

Client code: packages `hook` and `cmd/rbc`; the replay launches through it.

Types:

```ts
type Stop;                     // unchanged: motive, detail
type StoryStatus = 'running' | 'submitted' | 'stopped' | 'skipped';
type StoryRun = {
  story: string;               // feature slug
  dependsOn: string[];         // the story's frontmatter, re-read at each sync
  status: StoryStatus;
  stop?: Stop;                 // stopped only
  cause?: string;              // skipped only: the stopped story at the root, or the dependency waiting outside the run
};
type State = {
  version: 3;
  target: string;              // replaces batch: the slug of the epic or story the run works on
  stories: StoryRun[];         // order of discovery
  stop?: Stop;                 // the run stop
  // … presets, settings, delivery, budgets, counters, attempts, finished unchanged
};
type LaunchRequest = { preset: Preset; target: string; reset: boolean };   // Batch and Epic removed
type Launch = { outcome: LaunchOutcome; oldTarget: string; /* … switched, rollback, dirty unchanged */ };
```

Interfaces:

```ts
interface StateStore {
  /** resolves the target, then fresh, resumed (same target), replaced (other target) or reset; syncs the stories */
  Launch(req: LaunchRequest): Launch;
  /** the run stop, unchanged */
  Stop(stop: Stop): void;
  /** a story stop: the story is in the run, motive 4 or 7; its transitive dependants become skipped */
  StopStory(story: string, stop: Stop): void;
  /** re-reads the stories of the target from features/ under the lock, writes and returns the state */
  Sync(): State;
  // … Read, Deliver, Finish, Bump, Attempt, Update unchanged
}

/** the turn may end: finished, a valid run stop, or at least one story and none running */
function RunOver(s: State): boolean;
```

Errors, all `*FieldError` unless named, leaving the file unchanged:

- `target`: `no story or epic <slug>`, `<slug> is a story and an epic`, `pmf runs an epic`.
- `batch: unknown field`, `target: required`: a file written before this story; `--reset` rewrites it.
- `stop.story`: `not a story of the run`. `stop.motive`: `a story stop is motive 4 or 7`.
- `ErrAbsent` from `Sync` without a state file.

Guarantees:

- Target resolution: `features/**/<slug>/<slug>.story.md` is a story, `features/**/<slug>/` holding a `*.epic.md` is an epic; `__done/`, `__future/` and `__chore/` excluded.
- Stories of the run: a story target is the run's only story; an epic target lists every `*.story.md` under the epic directory, the three excluded folders aside, read ACTIVE or READY when first seen. A story written during the run joins at the next sync.
- `submitted` is never written by a client: sync reads SUBMITTED, LANDED or DONE in the story file (frontmatter key, else the legacy marker), or finds it under `__done/`.
- Dependency resolution: `features/**/<slug>/<slug>.story.md`, `__done/` and `__future/` included; a story outside `__done/` wins over one under `__done/`. Delivered: under `__done/`, or SUBMITTED, LANDED, DONE. A SUBMITTED story with an open fix is delivered.
- Stops written by sync, motive 4: `dependsOn unknown: <slug>` when the slug resolves to nothing or to two stories outside `__done/`; `dependsOn cycle: <a>, <b>` on each story of a cycle among the run's stories, a story depending on itself included.
- `skipped`, recomputed at each sync: a dependency stopped or skipped (cause: the stopped story at the root), or a dependency neither delivered nor in the run (cause: that slug). A dependency waiting outside the run is not a stop.
- `stopped` stays stopped on a resume; only `--reset` clears it, and redoes nothing submitted. A resume clears the run stop and `finished`, as today.
- A `stopped` story carries its `stop`, a `skipped` one its `cause`, the others neither.

Client code, in package `hook`:

```ts
import { harness } from 'internal/harness';

const state = scope.Store.Sync();
if (ev.BackgroundTasks.length > 0 || harness.RunOver(state)) return letThrough;
```

### hook API of package `hook` in module `go` — modified

Client code: Claude Code, through `rbc hook`.

```
Stop, SubagentStop (main session, Boss), PreToolUse SubagentHandback (Boss) → atwTurnEnd
  Sync, then let through on background tasks or RunOver(state);
  otherwise bump hookRelaunches and block, the reason naming the running stories and both stop commands
  (with and without --story); budget spent → run stop, motive 7, detail unchanged
PreToolUse AskUserQuestion → atwQuestion
  blocked until RunOver(Sync())
```

Sync runs only in these two guards, never on the other PreToolUse events.

### library API of package `frontmatter` in module `go` — modified

Client code: packages `frontmattercmd` and `harness`.

```ts
Keys(): string[];                                // 13 keys: grain removed
KeyPresence('story', 'dependsOn', status);       // Optional, any status
KeyPresence('fix', 'grain', status);             // Unknown: a warning, never required
Validate(kind, 'dependsOn', value);              // story and epic: items without space or comma, joined by ", "; else BadValue
ReadMarker(kind, '**Grain :** …');               // body text, no longer a marker
```

### library API of package `agents` — modified

Client code: the user, `nxt`, the agents that launch each other.

```ts
type Story = { feature: string; status: string; dependsOn: string[] };

// boss [atw | all the way] <feature> | <epic> | new story <name> [until <step>]     `batch <Bn>` unknown
// rbc:storyman update <epic> [with brainstorms]                                     `<Bn>` unknown
// rbc:fixman <bug>                                                                   one <owner>.fix.md, one entry per bug
```

Boss guarantees:

- Pick: the next story is the first, in the order of the epic's To do, that is ACTIVE, `running` in `harness read` (atw, pmf), and whose every `dependsOn` reads SUBMITTED, LANDED, DONE or lies under `__done/`. It never waits on a story it does not depend on.
- Story stop: motive 7, or a motive 4 that concerns one story (D40), runs `harness stop --story`; the run goes on with the stories that do not depend on it. An unruled review RLOQ is a story stop, motive 7, detail `review RLOQ <key>` (D39).
- Run stop: motives 1, 2, 3, 5, 6, a motive 4 on the epic, the hook budget, a refused `harness write`, a delivery step.
- rloq reads the same rule from the files, without state file.
- A To do line that is neither a story link nor a "story to write" line is never run; a slug without a story file is never launched.

### library API of package `references` — modified

`references/epicman/epic.template.md`: To do holds one bullet per story or item, in order, no grouping line; a story's wait lives in its `dependsOn`.

### library API of package `skills` — modified

`compound-routine`: `SKILL.md`, `ubiquitous-language.md`, `headers.md`, `frontmatter.md` describe `dependsOn` on a story and carry no batch, `B-<INFIX>-n`, `Outside batch` nor Grain.

## Technical Constraints

- Go 1.23, no cgo. `go/bin` is rebuilt with `go run ./cmd/build build` (fingerprint last) once the Go change lands.
- The hook runs the installed plugin's binary: the run implementing this story keeps its `batch` state file until the plugin is reinstalled. After reinstall, the first atw or pmf run of a worktree holding an old file needs `--reset`, written by the user.
- Sync walks `features/` under the state lock: a few dozen story files per turn end, acceptable; it is not called on every tool use.
- The replay clone has no story ACTIVE at a ref where the epic is finished: an empty `stories` list is not over, the replay ends on `finish` or a stop as today.
- `agents/boss.md` plus `references/boss/*.md` stay under 7 574 words (`wc -w`, 7 481 before the change).

## Requirements

Go, state of a run:

- R-DROPBATCHES-01: `State.Batch` is removed and `State.Target` keys the run; schema version 3; a file holding `batch` or lacking `target` is refused, `--reset` rewrites it.
- R-DROPBATCHES-02: `State.Stories` holds one `StoryRun` per story of the run, status `running`, `submitted`, `stopped` or `skipped`; `State.Stop` stays the run stop.
- R-DROPBATCHES-03: `Launch` resolves the target to a story or an epic and lists the run's stories as §Boundaries says; pmf accepts an epic only.
- R-DROPBATCHES-04: the same target resumes (counters and story statuses kept, run stop and `finished` cleared), another target replaces and names the old one, `--reset` starts fresh.
- R-DROPBATCHES-05: `Sync` adds the stories written during the run, marks `submitted` from the files, writes the motive 4 stops of an unknown dependency and of a cycle, and recomputes `skipped` with its root cause.
- R-DROPBATCHES-06: `StopStory` stops a story of the run on motive 4 or 7 and skips its transitive dependants.
- R-DROPBATCHES-07: `RunOver` is true on `finished`, a valid run stop, or at least one story with none running.

Go, command, hook, replay:

- R-DROPBATCHES-21: `harness write` takes `--target`, `--deliver`, `--reset`; `--batch` and `--epic` are unknown arguments; the rollback tag is `pmf/<target>/avant`.
- R-DROPBATCHES-22: `harness stop --story <slug>` records a story stop; without `--story`, the run stop of today.
- R-DROPBATCHES-23: `atwTurnEnd` and `atwQuestion` sync, then let through on `RunOver`; the relaunch reason names the running stories.
- R-DROPBATCHES-24: the replay launches with the target set to the folder name of the replayed epic; its report counts the run stop and every story stop, one entry of channel stop each (`at`: `state`, or `state:<story>`), and is complete on `RunOver`.
- R-DROPBATCHES-25: the Go tests that pass a batch or a grain are rewritten; `harness/testdata` and `hook/testdata` stay fixtures, the only exemption.

Go, frontmatter:

- R-DROPBATCHES-41: `dependsOn` is optional on a `.story`; its value, on a story or an epic, is items without space or comma joined by `, `.
- R-DROPBATCHES-42: `grain` leaves the known keys, the required keys of `.fix`, `Validate` and the markers; a `grain:` line reads as an unknown key.
- R-DROPBATCHES-43: the `grain:` line of `features/frontmatter/frontmatter.fix.md` is removed; `__done/` is not touched.

Prose of the agents:

- R-DROPBATCHES-61: `boss`: `batch <Bn>`, the current batch, the lock, the `no batch` refusal and `Outside batch` leave §Input, §Pipeline Overview and Phase 2; the pick of §Boundaries replaces them, and "no story can start" becomes an end of run, not a motive.
- R-DROPBATCHES-62: `boss` §Stop list: the story stops and run stops of §Boundaries; the review RLOQ of Phase 6 step 6 runs `harness stop --story`, its dependants read from `dependsOn`, no longer from `## Dependencies` nor the epic.
- R-DROPBATCHES-63: `boss` launches `harness write --preset atw|pmf --target <target>`; pmf picks the next unblocked epic, then its stories on their dependencies.
- R-DROPBATCHES-64: `boss` Phase 8: header `boss [atw] <target> — <branch>`, one `Stopped:` line per stopped story, `skipped: depends on <story>`; `held by the lock` and `outside the batch` disappear.
- R-DROPBATCHES-65: `storyman`: `update <epic> [with brainstorms]`; it writes a story's `dependsOn` from the stories its `## Dependencies` must see SUBMITTED, and from the wait of a "story to write" line.
- R-DROPBATCHES-66: `epicman`: §Batches removed; To do one bullet per story or item; a migration turns each "blocked by" into the `dependsOn` of the story, the only story key it writes besides the status keys.
- R-DROPBATCHES-67: `fixman`: one mode, `<owner>.fix.md`, one entry per bug; §Grain, its example line and the description's two modes leave; a bug that needs a brainstorm or a design is reported with a `rbc:storyman` proposal.

References and skills:

- R-DROPBATCHES-81: `references/epicman/epic.template.md` per §Boundaries.
- R-DROPBATCHES-82: `compound-routine/SKILL.md`: description, Epic step, `nxt` options and acronyms carry no batch.
- R-DROPBATCHES-83: `ubiquitous-language.md`: the batch terms and Grain removed, the fix entry reworded, `dependsOn` of a story defined.
- R-DROPBATCHES-84: `headers.md`: `outsideBatch`, `* Batch Bn` and `**Grain :**` removed; `frontmatter.md`: `grain` removed, `dependsOn` on `.story`, key order without `grain`.

Migration, last step of the implementation:

- R-DROPBATCHES-101: epicman migrates the To do of `frontmatter`, `harness-delivery`, `harness-mechanics` and `agent-iteration`: batch and `Hors batch` lines removed, bullets kept in order, each "blocked by" of a story becomes its `dependsOn`. None of these lines blocks a story file today: the migration writes no `dependsOn`. Dated decisions and context prose stay as written (D38).

## Acceptance Criteria

- AC-DROPBATCHES-1 : Given une epic écrite, mise à jour ou migrée par epicman, When on lit sa section À faire, Then aucune ligne `Batch Bn` ni `Hors batch` / `Outside batch` ; les dépendances d'une story se lisent dans la clé `dependsOn` de son frontmatter, que `frontmatter check` accepte sur une story ; une ligne « story à écrire » passe ses dépendances à storyman, qui les écrit dans `dependsOn`.
- AC-DROPBATCHES-2 : Given un run du Boss sur une epic, When il choisit la story suivante, Then il prend une story ACTIVE dont toutes les stories de `dependsOn` sont SUBMITTED ou DONE, sans attendre les stories dont elle ne dépend pas ; une dépendance pas encore SUBMITTED (DRAFT ou arrêtée) bloque ; les slugs se résolvent dans `features/` puis `__done/` ; un slug sans fichier story n'est pas lancé.
- AC-DROPBATCHES-3 : Given un run atw où la story 1 est arrêtée par le motif 7 ou par un motif 4 qui ne touche qu'elle, y compris le RLOQ de revue non tranché, When le run continue, Then les stories 2 et 3, qui n'en dépendent pas, sont implémentées et soumises ; les stories qui dépendent de la 1, directement ou non, sont sautées ; le rapport nomme la story arrêtée, son motif et, pour chaque story sautée, la cause.
- AC-DROPBATCHES-4 : Given un motif d'arrêt qui ne tient à aucune story (motifs 1, 2, 3, 5, 6, un motif 4 sur l'epic, budget de relances du hook épuisé, `harness write` refusé, une étape de livraison), When il survient, Then tout le run s'arrête, comme aujourd'hui.
- AC-DROPBATCHES-5 : Given le harness, When un run atw ou pmf tourne, Then `harness write` se lance par la cible, sans option de regroupement ; l'état garde le statut de chaque story ; `harness stop --story <story> --motive <n> --detail <text>` garde un arrêt par story, et un arrêt sur RLOQ de revue s'enregistre en motif 7, détail `review RLOQ <clé>` ; le hook `atwTurnEnd` laisse finir le tour quand chaque story est soumise, arrêtée ou sautée, ou sur un arrêt de run ; le replay compte tous les arrêts ; un fichier d'état avec la clé `batch` est refusé, `--reset` le réécrit.
- AC-DROPBATCHES-6 : Given le dépôt hors `features/__done/`, `features/__future/` et les fixtures de test, When on cherche « batch », casse ignorée, dans `skills/`, `agents/`, `references/`, `README.md`, `go/` et les sections À faire des `*.epic.md` de `features/`, ainsi que « grain » dans les mêmes lieux et les `*.fix.md`, Then aucune occurrence ; les tests Go sont réécrits, seules les fixtures sont exemptées ; l'ancienne syntaxe est refusée comme argument inconnu, sans alias (seul `rbc harness write --batch` est testable comme binaire).
- AC-DROPBATCHES-7 : Given les cas limites, When ils sont rejoués, Then un cycle de `dependsOn`, dont l'auto-dépendance, arrête les stories du cycle et laisse partir les autres ; un `dependsOn` vers une story inconnue arrête la story qui le porte ; une dépendance archivée sous `__done/` compte comme livrée ; une story SUBMITTED avec un fix ouvert débloque ses dépendantes ; un À faire réordonné ne crée aucune dépendance.

Edge cases to test:

- A story depending on itself: stopped, motive 4, the others go on.
- Story A stopped, B depends on A and on a submitted C: B skipped, its cause A, not C.
- C depends on B, B on stopped A: B and C skipped, both with cause A.
- A dependency in another epic, not delivered: its dependant is skipped, no stop, the run ends when nothing else runs.
- A dependency under `__done/` and a SUBMITTED dependency with an open fix: both delivered, the dependant runs and the report reads `inherits <key> from <story>`.
- A story written during the run from a "story to write" line joins the run and waits for its `dependsOn`.
- An rloq run where a story stays at design DRAFT on a pending RLOQ: its dependants are not coded, the independent stories are.
- A resume on the same target: submitted stories are not redone, stopped stories keep their motive; another target replaces the state.
- A run stop (motive 1, or the hook budget) ends the turn while stories are still running.
- Two independent stories run in the order of the epic's To do, whatever their reordering by a human.

## Dependencies

- Depends on: submit-with-fix (SUBMITTED with an open fix), tdd-review-loop (review RLOQ, OQ-TDDREVIEW-5), agent-levels (agent names); all SUBMITTED.

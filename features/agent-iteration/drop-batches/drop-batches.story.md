---
lastUpdate: '2026-12-01'
feature: drop-batches
infix: DROPBATCHES
status: SUBMITTED
statusDate: '2026-12-01'
commit: '9868268'
reintegration: '2026-12-01'
---

# Story : Supprimer la notion de batch d'epic, les stories partent sur leurs dépendances

## Story

En tant que Nicolas, je veux que la notion de batch disparaisse de Compound, et que les stories d'une epic partent dès que les stories dont elles dépendent sont SUBMITTED, afin qu'une story bloquée en atw n'arrête que les stories qui en dépendent et que les autres soient livrées.

## Contexte & objectif

Les batchs `Batch Bn` sont supprimés de Compound, sans alias. Une story part quand les stories de son `dependsOn` sont SUBMITTED ou DONE ; un arrêt ne touche que la story et ses dépendantes, sauf les motifs qui tiennent au run. `harness write --target` remplace `--batch` et `--epic`, l'état garde le statut de chaque story, la clé `grain` des fix disparaît.

## Livré

### Requirements

- R-DROPBATCHES-01: `State.Batch` is removed and `State.Target` keys the run; schema version 3; a file holding `batch` or lacking `target` is refused, `--reset` rewrites it.
- R-DROPBATCHES-02: `State.Stories` holds one `StoryRun` per story of the run, status `running`, `submitted`, `stopped` or `skipped`; `State.Stop` stays the run stop.
- R-DROPBATCHES-03: `Launch` resolves the target to a story or an epic and lists the run's stories as §Boundaries says; pmf accepts an epic only.
- R-DROPBATCHES-04: the same target resumes (counters and story statuses kept, run stop and `finished` cleared), another target replaces and names the old one, `--reset` starts fresh.
- R-DROPBATCHES-05: `Sync` adds the stories written during the run, marks `submitted` from the files, writes the motive 4 stops of an unknown dependency and of a cycle, and recomputes `skipped` with its root cause.
- R-DROPBATCHES-06: `StopStory` stops a story of the run on motive 4 or 7 and skips its transitive dependants.
- R-DROPBATCHES-07: `RunOver` is true on `finished`, a valid run stop, or at least one story with none running.
- R-DROPBATCHES-21: `harness write` takes `--target`, `--deliver`, `--reset`; `--batch` and `--epic` are unknown arguments; the rollback tag is `pmf/<target>/avant`.
- R-DROPBATCHES-22: `harness stop --story <slug>` records a story stop; without `--story`, the run stop of today.
- R-DROPBATCHES-23: `atwTurnEnd` and `atwQuestion` sync, then let through on `RunOver`; the relaunch reason names the running stories.
- R-DROPBATCHES-24: the replay launches with the target set to the folder name of the replayed epic; its report counts the run stop and every story stop, one entry of channel stop each (`at`: `state`, or `state:<story>`), and is complete on `RunOver`.
- R-DROPBATCHES-25: the Go tests that pass a batch or a grain are rewritten; `harness/testdata` and `hook/testdata` stay fixtures, the only exemption.
- R-DROPBATCHES-41: `dependsOn` is optional on a `.story`; its value, on a story or an epic, is items without space or comma joined by `, `.
- R-DROPBATCHES-42: `grain` leaves the known keys, the required keys of `.fix`, `Validate` and the markers; a `grain:` line reads as an unknown key.
- R-DROPBATCHES-43: the `grain:` line of `features/frontmatter/frontmatter.fix.md` is removed; `__done/` is not touched.
- R-DROPBATCHES-61: `boss`: `batch <Bn>`, the current batch, the lock, the `no batch` refusal and `Outside batch` leave §Input, §Pipeline Overview and Phase 2; the pick of §Boundaries replaces them, and "no story can start" becomes an end of run, not a motive.
- R-DROPBATCHES-62: `boss` §Stop list: the story stops and run stops of §Boundaries; the review RLOQ of Phase 6 step 6 runs `harness stop --story`, its dependants read from `dependsOn`, no longer from `## Dependencies` nor the epic.
- R-DROPBATCHES-63: `boss` launches `harness write --preset atw|pmf --target <target>`; pmf picks the next unblocked epic, then its stories on their dependencies.
- R-DROPBATCHES-64: `boss` Phase 8: header `boss [atw] <target> — <branch>`, one `Stopped:` line per stopped story, `skipped: depends on <story>`; `held by the lock` and `outside the batch` disappear.
- R-DROPBATCHES-65: `storyman`: `update <epic> [with brainstorms]`; it writes a story's `dependsOn` from the stories its `## Dependencies` must see SUBMITTED, and from the wait of a "story to write" line.
- R-DROPBATCHES-66: `epicman`: §Batches removed; To do one bullet per story or item; a migration turns each "blocked by" into the `dependsOn` of the story, the only story key it writes besides the status keys.
- R-DROPBATCHES-67: `fixman`: one mode, `<owner>.fix.md`, one entry per bug; §Grain, its example line and the description's two modes leave; a bug that needs a brainstorm or a design is reported with a `rbc:storyman` proposal.
- R-DROPBATCHES-81: `references/epicman/epic.template.md` per §Boundaries.
- R-DROPBATCHES-82: `compound-routine/SKILL.md`: description, Epic step, `nxt` options and acronyms carry no batch.
- R-DROPBATCHES-83: `ubiquitous-language.md`: the batch terms and Grain removed, the fix entry reworded, `dependsOn` of a story defined.
- R-DROPBATCHES-84: `headers.md`: `outsideBatch`, `* Batch Bn` and `**Grain :**` removed; `frontmatter.md`: `grain` removed, `dependsOn` on `.story`, key order without `grain`.
- R-DROPBATCHES-101: epicman migrates the To do of `frontmatter`, `harness-delivery`, `harness-mechanics` and `agent-iteration`: batch and `Hors batch` lines removed, bullets kept in order, each "blocked by" of a story becomes its `dependsOn`. None of these lines blocks a story file today: the migration writes no `dependsOn`. Dated decisions and context prose stay as written (D38).

### Acceptance Criteria

- AC-DROPBATCHES-1 : Given une epic écrite, mise à jour ou migrée par epicman, When on lit sa section À faire, Then aucune ligne `Batch Bn` ni `Hors batch` / `Outside batch` ; les dépendances d'une story se lisent dans la clé `dependsOn` de son frontmatter, que `frontmatter check` accepte sur une story ; une ligne « story à écrire » passe ses dépendances à storyman, qui les écrit dans `dependsOn`.
- AC-DROPBATCHES-2 : Given un run du Boss sur une epic, When il choisit la story suivante, Then il prend une story ACTIVE dont toutes les stories de `dependsOn` sont SUBMITTED ou DONE, sans attendre les stories dont elle ne dépend pas ; une dépendance pas encore SUBMITTED (DRAFT ou arrêtée) bloque ; les slugs se résolvent dans `features/` puis `__done/` ; un slug sans fichier story n'est pas lancé.
- AC-DROPBATCHES-3 : Given un run atw où la story 1 est arrêtée par le motif 7 ou par un motif 4 qui ne touche qu'elle, y compris le RLOQ de revue non tranché, When le run continue, Then les stories 2 et 3, qui n'en dépendent pas, sont implémentées et soumises ; les stories qui dépendent de la 1, directement ou non, sont sautées ; le rapport nomme la story arrêtée, son motif et, pour chaque story sautée, la cause.
- AC-DROPBATCHES-4 : Given un motif d'arrêt qui ne tient à aucune story (motifs 1, 2, 3, 5, 6, un motif 4 sur l'epic, budget de relances du hook épuisé, `harness write` refusé, une étape de livraison), When il survient, Then tout le run s'arrête, comme aujourd'hui.
- AC-DROPBATCHES-5 : Given le harness, When un run atw ou pmf tourne, Then `harness write` se lance par la cible, sans option de regroupement ; l'état garde le statut de chaque story ; `harness stop --story <story> --motive <n> --detail <text>` garde un arrêt par story, et un arrêt sur RLOQ de revue s'enregistre en motif 7, détail `review RLOQ <clé>` ; le hook `atwTurnEnd` laisse finir le tour quand chaque story est soumise, arrêtée ou sautée, ou sur un arrêt de run ; le replay compte tous les arrêts ; un fichier d'état avec la clé `batch` est refusé, `--reset` le réécrit.
- AC-DROPBATCHES-6 : Given le dépôt hors `features/__done/`, `features/__future/` et les fixtures de test, When on cherche « batch », casse ignorée, dans `skills/`, `agents/`, `references/`, `README.md`, `go/` et les sections À faire des `*.epic.md` de `features/`, ainsi que « grain » dans les mêmes lieux et les `*.fix.md`, Then aucune occurrence ; les tests Go sont réécrits, seules les fixtures sont exemptées ; l'ancienne syntaxe est refusée comme argument inconnu, sans alias (seul `rbc harness write --batch` est testable comme binaire).
- AC-DROPBATCHES-7 : Given les cas limites, When ils sont rejoués, Then un cycle de `dependsOn`, dont l'auto-dépendance, arrête les stories du cycle et laisse partir les autres ; un `dependsOn` vers une story inconnue arrête la story qui le porte ; une dépendance archivée sous `__done/` compte comme livrée ; une story SUBMITTED avec un fix ouvert débloque ses dépendantes ; un À faire réordonné ne crée aucune dépendance.

## Boundaries

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: the packages of the plugin. No loop.

  package `agents`  [modified]
      │ read
      ├───────────────→ package `references`  [modified]
      │ read
      ├───────────────→ package `skills`  [modified]
      │ CLI
      └───────────────→ package `go`  [modified]
```

### library API of package `agents` — modified

```ts
type Story = { feature: string; status: string; dependsOn: string[] }
// boss: `boss <epic>` runs every ACTIVE story whose dependsOn are SUBMITTED or DONE; no batch argument
// boss Stop list: motive 7 and a motive 4 on one story stop that story and its dependants; the others stop the run
// storyman: `update <epic> [with brainstorms]`; owns dependsOn after migration
// fixman: one fix document per owner, one entry per bug; a complex bug → propose a story
```

### library API of package `references` — modified

`references/epicman/epic.template.md` : À faire, une ligne par story, sans regroupement.

### library API of package `skills` — modified

Routine, glossaire, `headers.md` (marqueurs de batch et `Grain` retirés), `frontmatter.md` (`dependsOn` sur `.story`, `grain` retiré des `.fix`), skill `commit`.

### CLI API of package `go` — modified

```
rbc harness write --preset <atw|pmf|…> --target <slug> [--deliver] [--reset]   // --batch and --epic removed; in pmf the target is an epic
rbc harness stop --story <story> --motive <n> --detail <text>   // one stop per story, plus run stops
rbc frontmatter check <target>          // dependsOn accepted on a story: feature slugs joined by ", "; grain no longer a key of .fix
hook Stop atwTurnEnd                    // ends the turn when every story is submitted, stopped or skipped
```

## Décisions

- 2026-12-01 — Livrée en deux parties, Go d'abord en test d'abord, prose ensuite ; les `*.archi.md` sont édités à la main, sans agent. Why : archiman est supprimé (drop-archiman).

## Documentation updates

- changé la routine (étape Epic, `nxt`, mots, acronymes) dans `skills/compound-routine/SKILL.md` — why : plus de batch, les stories partent sur `dependsOn`
- changé `skills/compound-routine/references/ubiquitous-language.md` — why : batch, `B-<INFIX>-n` et « Grain » retirés, `dependsOn` d'une story défini
- changé `README.md` — why : `boss <epic> batch <Bn>` et `storyman update <epic> [Bn]` disparaissent
- changé `go/internal/harness/README.md` — why : `harness write --target`, arrêts par story
- changé `harness.archi.md`, `rbc.archi.md`, `go.archi.md` et `rb-compound.archi.md` — why : `harness write --target`, arrêts par story, `[batch <Bn>]` retiré (à la main, commit 9868268)

## Dependencies

- Dep 1 : tdd-review-loop porte la même règle en OQ-TDDREVIEW-5 ; cette story la livre dans le Boss et le harness — lifted, SUBMITTED.

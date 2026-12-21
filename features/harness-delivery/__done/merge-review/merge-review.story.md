---
feature: merge-review
infix: MERGEREVIEW
status: DONE
statusDate: '2026-12-20'
commit: '4a82a01'
branch: 'epic/agent-iteration-4'
---
# Story : Relecteur indépendant avant la porte de merge


## Story

En tant que Nicolas, je veux qu'un relecteur indépendant juge chaque épique sur ses pièces brutes avant la porte de merge, afin qu'aucune épique n'arrive dans develop sur la seule parole de son auteur.

## Contexte & objectif

Epic `harness`, batch B9. Sans relecteur, la fin de l'épique repose sur ce que l'auteur déclare. Deux étages : un contrôle de code sans modèle (rapports contre diff, AC cités, boundaries), puis une revue adversariale de toute la branche par un agent du palier `high`, qui rend deux verdicts, conformité et qualité. Le harnais est le seul écrivain de `.harness-verdict.json`, estampillé du sha du head.

## Livré

### Requirements

- R-MERGEREVIEW-01: `CheckReport` compares the current run reports with the committed net diff of the merge-base with `develop`, else `main`, and prints one line per failed fact; no model call, no write.
- R-MERGEREVIEW-02: Current reports are those of the run records; archived reports are ignored; a run with no report or with a `missing` stub fails as `report <id>: missing`.
- R-MERGEREVIEW-03: A reported file touched by no commit of the branch fails; a file reported then reverted inside the branch passes.
- R-MERGEREVIEW-04: A file of the net diff listed by no current report fails, outside the exemption list: `go/bin/`, the harness's own files, the epic's `decisions-and-questions.md`.
- R-MERGEREVIEW-05: Each `AC-<infix>-<n>` of each story of the epic must appear in a test file of the net diff or in a current report; a story with no infix or no AC fails by name.
- R-MERGEREVIEW-06: When the epic carries a `Mode :` line, `CheckBoundaries` runs and each of its lines is printed after `boundaries: `; without one, it does not run.
- R-MERGEREVIEW-07: An empty net diff prints the single line `empty review` and exits 1.
- R-MERGEREVIEW-21: `verdict write` reads the two judgements on stdin, refuses an invalid shape or any extra field, stamps the HEAD sha and the time, and writes `.harness-verdict.json` atomically, git-excluded.
- R-MERGEREVIEW-22: `check verdict` exits 0 only when both judgements pass on the current HEAD; otherwise its first stdout line is `missing`, `stale` or `fail`, with that precedence, and an invalid file reads `missing`.
- R-MERGEREVIEW-23: `CheckVerdict` is a library function that writes nothing, for `check verdict` and the merge gate.
- R-MERGEREVIEW-41: `agents/reviewman.md` is a thin agent bound to the `high` tier through its `model:` frontmatter, its method in `skills/reviewman-method`, with no model id in the method.
- R-MERGEREVIEW-42: The reviewer's prompt holds the mode line and the epic path only; its method lists the allowed inputs (stories, diff, tests it runs, reports as an index) and the forbidden ones (commit messages, the decisions log, the state file, rulings and statuses of the reports).
- R-MERGEREVIEW-43: The reviewer hands two judgements, conformity and quality, only through `verdict write`, and reviews a documentation-only story like any other.
- R-MERGEREVIEW-61: In atw, once every story of the epic is SUBMITTED, the Boss runs `check report`, then reviewman, then `check verdict`, and routes each outcome as §library API of skill `boss-method` says.
- R-MERGEREVIEW-62: The Boss never writes, edits or deletes the verdict; every new head after a verdict restarts the sequence at `check report`.
- R-MERGEREVIEW-63: `agents/boss.md` and `boss-method` list `rb-compound:reviewman` among the agents the Boss launches.
- R-MERGEREVIEW-64: A failed `check report` (outside `boundaries:` lines) or a `fail` verdict enters the fix loop when the epic carries a `Mode :` line, and stops on motive 7 only once the fix budget is exhausted; without one, it stops the run on motive 7 with the failure lines; the stop list's motive 7 line names both cases, and `fix-loop.md` names them as bugs of the loop.
- R-MERGEREVIEW-65: The `boundaries:` lines of a failed `check report` never enter the fix loop: they stop the run on motive 5, as Phase 6 step 4, even when other lines are printed.

### Acceptance Criteria

- AC-MERGEREVIEW-1 : Given une épique dont le travail est terminé, When la revue se lance, Then le relecteur ne reçoit que les stories, le diff et les résultats de tests, et aucun récit de l'auteur ; le rapport factuel n'est donné que comme index.
- AC-MERGEREVIEW-2 : Given un rapport qui déclare un fichier modifié absent du diff, ou un fichier du diff absent des rapports hors liste de dispense, When l'étage mécanique tourne, Then il échoue et nomme chaque écart, sans appel à l'agent du palier `high`.
- AC-MERGEREVIEW-3 : Given une story dont un critère d'acceptance n'est cité dans aucun test ni aucun rapport, When l'étage mécanique tourne, Then il échoue en nommant le critère, sans appel de modèle.
- AC-MERGEREVIEW-4 : Given une épique portant une ligne `Mode :` et un diff qui touche un module non déclaré, When l'étage mécanique tourne, Then il échoue par `rb-compound harness check boundaries`, sans que le relecteur en juge, et l'échec se lit comme un échec de boundaries, y compris sans `roadmap.yaml` ; sans ligne `Mode :`, le contrôle n'est pas lancé et ne bloque pas.
- AC-MERGEREVIEW-5 : Given l'étage mécanique passé, When l'étage adversarial tourne, Then il lit toute la branche en contexte neuf, par un agent lié au palier `high` et sans modèle écrit en dur, et rend deux verdicts distincts, conformité et qualité.
- AC-MERGEREVIEW-6 : Given un verdict absent, périmé ou en échec, When le Boss lit `check verdict`, Then la première ligne dit lequel des trois ; absent ou périmé relance la revue, en échec (`check report` en échec, ou verdict `fail`) dépend de l'épique, hors lignes `boundaries:` : sans ligne `Mode :`, il n'y a pas de boucle de correctifs et le Boss s'arrête sur le motif 7 ; avec une ligne `Mode :`, les écarts entrent dans la boucle Fixman de `fixman-budgets`, et le Boss ne s'arrête sur le motif 7 que si le budget est épuisé ; les lignes `boundaries:` d'un `check report` en échec n'entrent jamais dans la boucle de correctifs et arrêtent le Boss sur le motif 5 (AC-MERGEREVIEW-4) ; dans tous les cas, le Boss ne contourne ni n'efface le verdict. Réf : D8, D10
- AC-MERGEREVIEW-7 : Given les cas limites, When ils sont rejoués, Then un rapport absent échoue l'étage 1 ; une épique sans diff est refusée comme revue vide ; un fichier rapporté puis annulé par un correctif n'est pas un écart ; une story sans AC est nommée comme écart de l'étage 1, sans AC inventé ; un correctif ou un nouveau head après verdict impose une nouvelle revue complète ; un verdict `pass` sur une épique modifiée depuis est refusé comme périmé ; un verdict invalide vaut absence de verdict.

## Boundaries

Zoom : les packages du module `rb-compound` (le harnais est en Go, `go/internal/harness`). Les noms sont des esquisses, fixés par designman.

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: the packages of the plugin. Nothing points into an app, no loop.

  package `boss-method` [modified: merge-review]
      │                        │
      │ CLI                    │ library
      ↓                        ↓
  package `harness`       package `agents`
  [modified: merge-review] [new: reviewer agent]
      ↑                        │
      └── CLI: verdict write ──┘
```

### CLI API of package `harness` — modified

Client code : `boss-method`, qui lance les commandes avant la porte de merge, et l'agent relecteur, qui envoie ses verdicts. Le harnais est en Go (Réf : D3 de harness-mechanics).

```
rb-compound harness check report <epic>    exit 0 pass, 1 fail; stdout: one line per mismatch
rb-compound harness check verdict <epic>   exit 0 both verdicts pass and current, 1 otherwise;
                                           first stdout line: missing | stale | fail
rb-compound harness verdict write <epic>   [new] stdin: two verdicts; stamps the head sha,
                                           rejects an invalid shape
```

### library API of package `agents` — new

Le relecteur rend deux verdicts ; le harnais les écrit et les relit, lui n'accepte aucun récit.

```ts
type Verdict = { kind: "conformity" | "quality"; result: "pass" | "fail"; gaps: Gap[] }
type Gap = { story: string; ac?: string; evidence: string }   // evidence: path or test

interface MergeReviewer {
  review(epic: string, headSha: string): Verdict[]   // two verdicts, never one; a fail has a gap
}
```

## Decisions

- 2026-11-29 — Le verdict est le fichier `.harness-verdict.json`, git-exclu, estampillé du sha du head ; un autre sha le rend périmé. Why: le harnais seul l'écrit, le Boss ne le contourne pas (OQ-MERGEREVIEW-1).
- 2026-11-29 — Le palier `high` se lit dans le `model:` du frontmatter de `agents/reviewman.md` tant que `compound.yaml` n'existe pas. Why: OQ-HARNESS-8.

## Documentation updates

- changed la phase de livraison dans `skills/boss-method/SKILL.md`
- created `agents/reviewman.md` et `skills/reviewman-method/SKILL.md`
- changed `README.md` (§Agents, §boss)
- changed `go/internal/harness/README.md`
- changed `go/internal/harness/harness.archi.md`
- changed `go/cmd/rb-compound/rb-compound.archi.md`
- changed `skills/boss-method/references/atw.md` (prompt du relecteur)
- changed `skills/boss-method/references/stop-list.md` (motif 7)
- changed `skills/fixman-method/references/fix-loop.md` (règle d'entrée)

## Dependencies

- Dep 1: `boundaries-gate` (B8), lifted
- Dep 2: `run-report` (B8), lifted
- Dep 3: agent mince et skill de méthode, lifted
- Dep 4: palier `high` par le `model:` du frontmatter, lifted
- Dep 5: `fixman-budgets`

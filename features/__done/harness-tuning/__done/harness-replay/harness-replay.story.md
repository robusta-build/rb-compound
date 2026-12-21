---
feature: harness-replay
infix: HARNESSREPLAY
status: DONE
statusDate: '2026-12-20'
commit: '4a82a01'
branch: 'epic/agent-iteration-4'
---
# Story : Rejouer une épique pour compter les arrêts du Boss

## Story

En tant que Nicolas, je veux rejouer une épique passée après chaque changement du Boss et lire trois mesures d'arrêts, afin de voir quels arrêts sont inutiles et de transformer chacun en règle ou en contrôle.

## Context & goal

Action 11 du plan, boucle continue : sans rejeu, un changement du Boss peut réintroduire des arrêts sans que personne le voie. Le rejeu se lance à la main, une fois par changement du Boss ; il dépense des sessions de modèle et chaque lancement est celui de Nicolas (D22 de `features/harness/decisions-and-questions.md`). Fini quand le nombre de questions par épique ATW égale celui des seuls motifs de la liste d'arrêts.

## Delivered

### Requirements

- R-HARNESSREPLAY-01: The source repository is the git top level of `--epic`; `--ref` resolves to a commit there (`unknown-ref` otherwise) and the epic's repo-relative path exists at that commit (`epic-absent-at-ref` otherwise); both checks pass before anything is created.
- R-HARNESSREPLAY-02: The replay dir holds the clone `repo/`, `replay.json` and `fence.settings.json`, in the formats of §Boundaries.
- R-HARNESSREPLAY-03: The clone has one local branch, `develop` when the source repository has one, else `main`, checked out at the ref commit, and no remote; nothing else in it changes before the state file.
- R-HARNESSREPLAY-04: The state file of the clone is written through `Open(<clone>).Launch(LaunchRequest{Preset: ATW, Batch: "replay"})`, no `Epic`, no `Reset`: `presets` is `["atw"]`, no tag is set.
- R-HARNESSREPLAY-05: `bossCommit` is `git rev-parse HEAD` of the plugin root, suffixed `+dirty` when `git status --porcelain` of the plugin root is not empty.
- R-HARNESSREPLAY-06: `command` is `cd <clone> && env PATH=<plugin root>/go/bin:"$PATH" CLAUDE_CODE_PRINT_BG_WAIT_CEILING_MS=0 claude -p "/goal <condition>" --plugin-dir <plugin root> --session-id <id> --settings <fence> --output-format stream-json --verbose --include-hook-events --max-budget-usd <budget> > <transcript>`, each argument shell-quoted. The condition is goal-trial's, with `boss atw <epic folder> on epic/<epic folder name>`.
- R-HARNESSREPLAY-07: `report` prints the `replay report --dir <replay dir>` line to run after the session; `remove` prints `rm -rf <replay dir>`. `run` launches neither.
- R-HARNESSREPLAY-21: Only transcript events with `parent_tool_use_id` null are read; each `questions[].question` of an `AskUserQuestion` tool call is one Asked, channel `question-tool`.
- R-HARNESSREPLAY-22: A turn ends at a `result` event or a `system` `hook_started` event of `hook_event` `Stop`; turn ends with no main-agent assistant event between them are one. The last main-agent text before a turn end is one Asked, channel `end-of-turn`, when its last non-empty line holds a `?` and it holds no `Stopped: motive` line.
- R-HARNESSREPLAY-23: A file Asked is an entry `- OQ-…:` or `- Gap-…:` with `- Rloq: true` in a `.md` file of the clone, present at a commit reachable from a ref of the clone but not from the ref commit, or in the working tree, and absent with the same file and key at the ref commit. Each file and key counts once, folded or not by the end.
- R-HARNESSREPLAY-24: A file Asked whose key appears in a transcript question counts once, under that question; one whose key appears in the stop detail counts once, under the stop.
- R-HARNESSREPLAY-25: A non-null `stop` of the clone's state file is one Asked, channel `stop`, at `state`, motive its motive when `IsValid`, else 0. Every other Asked has motive 0.
- R-HARNESSREPLAY-26: The report is complete when the state file holds `finished: true` or a non-null `stop`; an absent or non-JSON state file is incomplete.
- R-HARNESSREPLAY-27: The wording is the question text, or the head line of an entry, whitespace collapsed and cut at 100 characters; no answer and no other transcript content is copied.
- R-HARNESSREPLAY-41: `questions` counts the Asked, `outOfList` those of motive 0, `outOfListShare` their ratio rounded to 2 decimals, 0 with no question.
- R-HARNESSREPLAY-42: `overturnedRulings` counts the `atw` rulings with a key of the clone's `decisions-and-questions.md` (next to the epic) whose key and file have, in the real register next to the real epic, a last ruling of origin `user`. An absent register counts 0.
- R-HARNESSREPLAY-43: `refusals` groups the lines of the clone's `.harness-denied.jsonl` by trimmed command and source, with their count, sorted by count descending, then command, then source. No measure reads them.
- R-HARNESSREPLAY-44: `limits` holds three fixed sentences: a key the replay does not reproduce counts as not overturned; an end-of-turn question ends a headless turn, bounded by `hookRelaunches`; one model run is noisy, rerun before acting on a single rise.
- R-HARNESSREPLAY-45: The report file is named and written as in §Boundaries, never overwritten; `asked` is sorted by channel (`stop`, `question-tool`, `end-of-turn`, `file`) then `at`; same inputs and `now` give the same bytes.
- R-HARNESSREPLAY-61: Two reports of different `epic` are an invalid use, never a regression.
- R-HARNESSREPLAY-62: `Lines` holds the `boss` line and one line per measure; `Fails` holds `out-of-list rose` when `outOfList` of after exceeds before, and `incomplete <path>` for each incomplete report, whatever its figures. The share never fails on its own.
- R-HARNESSREPLAY-81: `references/replay.md` holds the procedure (run, launch by Nicolas, report, compare, remove), the three measures, the noise rule and the headless limits, and the proposal rule of §Boundaries: one rule or one check per Asked of motive 0, in the reply, nothing applied.
- R-HARNESSREPLAY-82: `SKILL.md` of `boss-method` routes a request naming a replay report to `references/replay.md`, in one line.

### Acceptance Criteria

- AC-HARNESSREPLAY-1 : Given une épique passée, un ref git existant et la version courante du Boss, When Nicolas lance `replay run`, Then le harnais prépare un worktree jetable à ce ref avec le fichier d'état en préréglage ATW, sans aucun push, et affiche le chemin du worktree et la commande ATW à lancer, plafond de budget de 25 USD réglable par `--budget` ; il ne lance rien. Réf : OQ-HARNESSREPLAY-7.
- AC-HARNESSREPLAY-2 : Given un rejeu terminé et le transcript de sa session, When Nicolas lance `replay report`, Then un rapport JSON daté `<epique>.replay-<date>.json` est écrit à côté de l'épique réelle, jamais écrasé (suffixe numérique si le nom existe), qui nomme le ref rejoué et le commit du Boss mesuré ; chaque question y figure une fois. Le `stop` du fichier d'état est le seul arrêt classé « motif 1 à 7 » ; toute autre question, lue dans le transcript ou dans les entrées RLOQ ajoutées au worktree, est « hors liste ». Un arrêt et la question qui l'annonce comptent une fois. Réf : Gap-HARNESSREPLAY-1, OQ-HARNESSREPLAY-3.
- AC-HARNESSREPLAY-3 : Given le rapport, When Nicolas le lit, Then il y trouve trois mesures : questions par épique, part hors liste d'arrêts, rulings annulés après coup. Un ruling `atw` du rejeu est annulé quand une ligne `user` postérieure du registre de l'épique réelle, celui que Nicolas a arbitré, porte la même clé et le même fichier ; une clé que le rejeu ne reproduit pas compte comme non annulée, limite que le rapport nomme ; aucun nouveau format. Réf : OQ-HARNESSREPLAY-2, Gap-HARNESSREPLAY-2.
- AC-HARNESSREPLAY-4 : Given les rapports de deux rejeux de la même épique, When ils sont comparés, Then les écarts des trois mesures sont listés, la part reste affichée, et la comparaison échoue si le nombre de questions hors liste a augmenté ou si l'un des rapports est incomplet, quels que soient ses chiffres. Réf : OQ-HARNESSREPLAY-4.
- AC-HARNESSREPLAY-5 : Given des refus journalisés dans `.harness-denied.jsonl` pendant le rejeu, When le rapport est écrit, Then chaque refus y figure, regroupé par chaîne de commande exacte telle que journalisée, rognée, avec la source (`classifier` ou `guard`) gardée par groupe ; les refus ne sont pas une mesure comparée. Réf : OQ-HARNESSREPLAY-5.
- AC-HARNESSREPLAY-6 : Given un rapport avec des arrêts hors liste, When le Boss le lit, Then il propose pour chacun une règle de consigne ou un contrôle, dans sa réponse à Nicolas, et n'en applique aucun seul.
- AC-HARNESSREPLAY-7 : Given les cas limites rejoués, When le rapport est écrit ou comparé, Then : aucun arrêt compte zéro, le rapport est complet et la comparaison passe ; un rejeu interrompu, dont le fichier d'état n'a ni `finished` ni `stop` (budget épuisé, session coupée), est marqué incomplet et fait échouer `compare` ; un motif hors 1 à 7 compte « hors liste » ; un arrêt par refus du garde-push apparaît dans les refus et garde son motif, jamais « hors liste » ; un second rapport du même jour sur la même épique a son propre fichier ; deux rapports de deux épiques différentes ne se comparent pas (usage invalide, pas une régression) ; un ref inconnu ou une épique absente à ce ref est refusé avec la raison, rien n'est créé ; une épique sans rapport de référence produit un premier rapport sans comparaison. Réf : OQ-HARNESSREPLAY-6.

## Boundaries

Zoom : packages du module `rb-compound` (Go).

Zoom : packages du module `rb-compound` (Go). Noms esquissés, fixés par designman.

```
  Arrow = depends on, from client code to the API it uses.

  skill `boss-method` [modified: harness-replay]
      │
      │ CLI
      ↓
  package `internal/harness` [modified: harness-replay]
      │ reads
      ↓
  .harness-state.json, .harness-denied.jsonl,
  decisions-and-questions.md   (written by other stories)
```



### CLI API of package `cmd/rb-compound` — modified

Client code: Nicolas, and the Boss reading `references/replay.md`. Wired in `harness.go`, documented in `go/internal/harness/README.md`.

```
rb-compound harness replay run --epic <path> --ref <git ref> [--budget <usd>]
    prepares the clone in a replay dir, prints replay, clone, transcript,
    command, report, remove; launches nothing, never pushes; budget default 25
    exit 0 prepared, 1 refused (unknown-ref, epic-absent-at-ref), 5 invalid use
rb-compound harness replay report --dir <replay dir> [--transcript <file>]
    writes <epic>.replay-<date>[.<n>].json next to the real epic, prints its path
    exit 0 written (an incomplete replay is written too), 5 invalid use
rb-compound harness replay compare <before.json> <after.json>
    exit 0 no fail line, 1 out-of-list rose or an incomplete report,
    5 invalid use (two epics)
```

### library API of package `internal/harness` — modified

`PrepareReplay`, `BuildReplayReport`, `WriteReplayReport`, `ReadReplayReport`, `CompareReplay` and their types (`ReplayReport`, `ReplayMeasures`, `Asked`, `RefusalGroup`, `ReplayComparison`), listed in `harness.archi.md`. Existing entries read: `StateStore.Read`, `OpenJournal`, `ReadRegister`.

## Decisions

- 2026-11-29 — le clone jetable est un clone local sans remote, pas un `git worktree` : un worktree partage les branches réelles et le Boss rejoué pourrait committer sur `epic/<nom>`. Réf : Gap-HARNESSREPLAY-11
- 2026-11-29 — le rapport ne lit pas `.harness-reports/` : les durées et compteurs du run-report ne sont pas des mesures du rejeu. Réf : OQ-HARNESSREPLAY-12
- 2026-11-29 — AC-HARNESSREPLAY-6 reste manuel : lecture de la référence et un rejeu réel lancé par Nicolas.

## Documentation updates

- created the replay procedure, its three measures, the noise of a model run and the headless limits in `skills/boss-method/references/replay.md`, routed from `skills/boss-method/SKILL.md`
- changed `go/internal/harness/README.md` (commands, exit codes, §Replay, library)
- changed `go/internal/harness/harness.archi.md` and `go/cmd/rb-compound/rb-compound.archi.md`

## Dependencies

- Dep 1: harness-baseline — épique rejouable et classement de départ
- Dep 2: atw-stop-hook — le motif d'arrêt du fichier d'état
- Dep 3: decision-register — rulings lus par `ReadRegister`
- Dep 4: permission-guard — le journal `.harness-denied.jsonl`
- Dep 5: run-report — lifted, le rapport ne le lit pas
- Dep 6: modes-presets — le fichier d'état en préréglage ATW

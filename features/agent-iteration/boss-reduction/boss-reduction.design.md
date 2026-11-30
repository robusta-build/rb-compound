---
lastUpdate: '2026-11-30'
feature: boss-reduction
infix: BOSSREDUCTION
status: IMPLEMENTED
statusDate: '2026-11-30'
commit: '2589ea8'
sources: '[story](boss-reduction.story.md), [brainstorm](boss-reduction.brainstorm.md), [epic](../agent-iteration.epic.md), [audit](../audit-boss/audit-boss.report.md)'
---

# Design: Boss under 7 574 words, delivery read on demand, one Status rule

Status note: validated by boss atw

## Goal

Cut `agents/boss.md` by audit line until it and `references/boss/delivery.md` weigh at most 7 544 words together (`wc -w`), move Review, Delivery, Pull request and auto-merge and Merge gate into that side file, read only when `harness read` shows `delivery.branch`, and replace the three `Status:` sentences with one rule that matches the hook. Every cut is traced in a ledger, `boss-reduction.report.md`. Why: [story](boss-reduction.story.md).

## Boundaries

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: the packages of the plugin. No loop.

  package `agents`  [modified]
      │ read, only when delivery.branch is set
      └──────────────→ package `references`  [modified: references/boss/ new]
```

The Go is read, never changed, apart from one test adaptation (R-BOSSREDUCTION-82). The hook (`go/internal/hook/atw.go`) cites three titles of `agents/boss.md` in its refusals, and two test files read sections of it as a fixture: that is test code and message text, not an arrow of the plugin at run time.

### library API of package `agents` — modified

Mode : modifiable-by-this-epic
Path : agents

`agents/boss.md`, the Boss method. What other programs read in it stays; what the Go applies shrinks to the command call.

```ts
type Section = { title: string; body: string }

interface BossAgent {
  /** "## ATW instructions", cited by the hook; holds the single Status rule (§Sub-agent contract) */
  atwInstructions(): Section;
  /** "## Stop list", cited by the hook, read by stopmotive_test.go:
   *  exactly seven lines `<n>. <label> — <example>`, n = 1..7, no other line starting with `<digits>.` */
  stopList(): Section;
  /** "## Decision register", cited by the hook, read by register_test.go:
   *  the template line, the origin values, exactly three bullets `- `<level>` — `, the three confidence values in backticks */
  decisionRegister(): Section;
  /** end of the stories: harness read, then delivery.md or Phase 8 (see references block) */
  afterLastStory(): Section;
}
```

Invariants:

- The titles `## ATW instructions`, `## Decision register`, `## Stop list` stay verbatim; each section still ends at the next `## ` line, as `readBossSection` cuts it.
- In `## Decision register`, no other bullet has the shape `` - `<word>` — ``: `levelLine` counts exactly three.
- The `Paths:` sentence gains the side files, as `agents/designman.md` writes it: `your own files (delivery.md) at ${CLAUDE_PLUGIN_ROOT}/references/boss/<file>`; unfilled → stop, naming the file.
- The frontmatter `description` keeps what a caller needs to route a request (target grammar, `atw`, `until`, pmf), nothing else.

### library API of package `references` — modified

Mode : modifiable-by-this-epic
Path : references

`references/boss/delivery.md`, new. It holds, with their headings unchanged (`fix-loop.md` cites "Phase 7 bis of `rbc:boss`"):

- `## Phase 7 bis: Review`, `## Delivery`, `### Pull request and auto-merge`, `### Merge gate`, reduced like the rest;
- the rules that act only inside them: the settings bullets `settings.pullRequest`, `settings.review`, `delivery.tidy` of §Pipeline Overview, the fixup bullet of §Commits, and the reviewman prompt (§ATW instructions §Review prompt, one statement, in Phase 7 bis step 2).

```ts
type SideFile = { agent: "boss"; path: "references/boss/delivery.md" }

/** read condition, evaluated once every story of the run is SUBMITTED and committed */
type DeliveryRead = {
  stateFile: boolean;        // the run wrote .harness-state.json (atw, pmf)
  deliveryBranch: string;    // `delivery.branch` of `harness read`, "" when unset
}
// read ⇔ stateFile && deliveryBranch !== ""
```

Client code, the Boss at the end of the stories (`agents/boss.md`):

```
harness read
  delivery.branch set   → Read ${CLAUDE_PLUGIN_ROOT}/references/boss/delivery.md, follow it, then Phase 8
  delivery.branch ""    → Phase 8: no tidy run, no review, no push, no gate
  no state file (rloq)  → Phase 8
```

Order inside the file, unchanged: `tidy run`, `tidy push`, `check forge`, `forge open-pr`, Phase 7 bis, `check gate --wait 540`, `forge auto-merge`. The file is read at the entry of the delivery, never at launch: a run that ends earlier (`until`, a stop, the lock) never opens it.

### Document `boss-reduction.report.md` — new

The ledger of the reduction, `features/agent-iteration/boss-reduction/boss-reduction.report.md`, in French like the audit, bullet lists only, written by the implementing agent and committed with the reduction; its final message gives the totals and the path. Audit ids are quoted verbatim (`S101`, `T22`, `LR5`, `R13`, `Y02`, `TF1`, `LN3`…).

```
# Réduction du Boss : registre des coupes

## En-tête
- Avant : 9933 mots, agents/boss.md à 24bf058
- Après : <n> mots (agents/boss.md <n>, references/boss/delivery.md <n>)
- Commande : wc -w agents/boss.md references/boss/*.md
- Comptes par étape : doublons <n> ; Go <n> ; en partie <n> ; hors audit <n> ; exemples <n>   (arrêt au premier compte <= 7544)

## Coupes
- <id> : <mots avant> -> <mots après>[ ; delivery.md][ ; doublon supprimé]
- hors audit — <passage> : <mots avant> -> <mots après>

## Règles prose seule gardées
- <id> : <mots> — « <phrase d'ancrage> »

## Rejeux
- rbc harness replay run --epic <epic> --ref 24bf058 --budget <usd>
- rbc harness replay run --epic <epic> --ref <commit de la réduction> --budget <usd>
```

- `mots après` is the `wc -w` of the rewritten text; the authority is the file total of the header, not the sum of the lines.
- A line moved to `delivery.md` without change still gets its ledger line, `n -> n ; delivery.md`.
- A step of the cut order that was not reached shows `—` in Comptes par étape.

## Technical Constraints

- Count: `wc -w` counts whitespace-separated tokens, frontmatter, headings, code fences and markdown markers included, on the working tree before the commit. Every file of `references/boss/` counts, read in one case or not; moving text saves no word.
- `${CLAUDE_PLUGIN_ROOT}` is substituted in the agent body text; in the Boss's Bash it is empty (epic, facts of 2026-11-29): the side file is opened with Read on the substituted path.
- `delivery.branch` is set only by `harness write --deliver` in an atw launch: a resumed launch clears it (`nextState`, `go/internal/harness/store.go`), `--preset pmf` refuses it, an rloq run writes no state file. So the side file is read only by an atw run whose own request carried `deliver`.
- The hook (`atwStatus`) refuses the handback of any `rbc:*` agent other than the Boss while the state is enforced (`!finished && stopRight == "stop-list"`, both presets). Its grammar is the end of the message: last line `Status: <one of four>`, or `Status: DONE_WITH_CONCERNS` then a last `Concerns:` line (`validStatus`, `go/internal/hook/status.go`). The Boss rule says "ends with", never "line 1 of the message". The hook's refusal text teaches the grammar to codeman, epicman, docman and archiman: their prompts add nothing.
- Test fixtures: `readBossSection` cuts on `"\n## " + title + "\n"`; `motiveLine` is `^(\d+)\. (.+?) — (.+)$`; `levelLine` is ``^- `([a-z-]+)` — ``. A reworded line that changes these shapes breaks `go test`, not the run.
- Public repository: the new text carries no other project's name, no absolute home path, no `rb-compound:`.

## Requirements

Measure and ledger

- R-BOSSREDUCTION-01: The total `wc -w agents/boss.md references/boss/*.md` ends at most 7 544 (under 7 574 with a 30-word margin); cutting stops at the first count that reaches it.
- R-BOSSREDUCTION-02: Cut order: audit doublons, then `Go` lines, then `en partie` lines, then text written after the audit (frontmatter `description`, headers, the `Design:` citation lines), then examples and rewordings (REJECT/ACCEPT, request syntax block, the two relevant-OQ examples, report format detail). Never a `prose seule` rule; nothing is added beyond R-BOSSREDUCTION-42, R-BOSSREDUCTION-61 and the `Paths:` extension.
- R-BOSSREDUCTION-03: The ledger follows §Document `boss-reduction.report.md`: one line per audit line touched, one `hors audit` line per post-audit passage cut, one line per kept `prose seule` audit line with its words and its anchor phrase, the before (9 933 at 24bf058) and after totals.
- R-BOSSREDUCTION-04: The ledger carries the two replay lines, epic and budget as placeholders, "après" naming the reduction commit; the implementing agent reports them as a hand-off to Nicolas. Nothing launches a replay.
- R-BOSSREDUCTION-05: The common first line of the fourteen agents ("Search inside the project…") stays.

Rules reduced

- R-BOSSREDUCTION-21: A `Go` line reduces to the command call; an `en partie` line to the call plus the part the audit names as left in prose (the exit → motive mapping, the moment of the call, the relaunch caps). Exit codes, stdout grammar and field validation that the Go applies are not restated.
- R-BOSSREDUCTION-22: What the Boss writes and the Go checks only later keeps one format line and the value names: the register template line, the origins `atw <key>`, `atw`, `user <key>`, `user`, the three cost levels, the three confidence values, the signature `lgtm (boss atw)[ : <option>]`.
- R-BOSSREDUCTION-23: The nine doublons of audit §4 (S19, S37, S88, S132, S170, S171, T10, T12, LN3) are deleted; the winning wording stays once.

Delivery on demand

- R-BOSSREDUCTION-41: `references/boss/delivery.md` holds the sections and rules listed in §library API of package `references`, headings unchanged; `agents/boss.md` keeps none of them.
- R-BOSSREDUCTION-42: Once every story of the run is SUBMITTED and committed, the Boss reads `harness read`; `delivery.branch` set: it reads `delivery.md` with Read and follows it; otherwise it goes to Phase 8.
- R-BOSSREDUCTION-43: Without `delivery.branch`, no `tidy run`, no review, no push, no gate (epic decision of 2026-11-30).
- R-BOSSREDUCTION-44: The pmf sentence that sends pmf through Phase 7 bis and Delivery is removed; pmf's push rules stay in `agents/boss.md`.
- R-BOSSREDUCTION-45: The `deliver` word of §Input still launches `harness write --preset atw --batch <batch> --deliver <expected branch>`; that line stays in `agents/boss.md`.

Status rule

- R-BOSSREDUCTION-61: One rule, in §ATW instructions §Sub-agent contract: every sub-agent of a run that wrote the state file ends its final message with the status block; a missing or invalid block reads BLOCKED.
- R-BOSSREDUCTION-62: The "launch defect" sentence (T29) is deleted; no sentence ties `Status:` to `Mode: atw`. §Launching a sub-agent states `Mode: atw` as the decision protocol, for storyman, bsman, designman, tddman, fixman and reviewman.
- R-BOSSREDUCTION-63: In an rloq run, no state file: a result without `Status:` is read as a normal-mode result, never BLOCKED.

Titles and tests

- R-BOSSREDUCTION-81: The invariants of §library API of package `agents` hold: three titles verbatim, seven motive lines, three level bullets, three confidence values.
- R-BOSSREDUCTION-82: When the examples block of §Decision register goes, `TestReferenceExamplesReadAsRulings` (`go/internal/harness/register_test.go`) is adapted in the same commit: it reads the template line of the section, fills its placeholders once keyed (`atw OQ-DEMO-1`) and once keyless (`atw`), and `ReadRegister` returns two rulings and no problem. `TestReferenceLevelsMatchCostConstants` and `TestStopListFileMatchesConstants` stay as they are.
- R-BOSSREDUCTION-83: `go test ./...` and the checker are green; `grep` finds no `boss prepare`, `boss roadmap`, `rb-compound:` or absolute home path in `agents/boss.md` and `references/boss/`.

## Acceptance Criteria

- AC-BOSSREDUCTION-1 : Given `agents/boss.md` réduit, When on compte `wc -w` de l'agent et des fichiers de `references/boss/` qu'il lit, Then le total est inférieur à 7 574 mots, et le rapport de run donne le chiffre avant (9 933 à 24bf058) et après.
- AC-BOSSREDUCTION-2 : Given une règle classée Go ou en partie par l'audit, When on la lit dans le Boss, Then elle se réduit à l'appel de la commande (plus la part restée en prose pour `en partie`), sauf une ligne de format et les noms de valeurs pour ce que le Boss écrit et que le Go valide après ; chaque doublon de l'audit est supprimé ; le rapport rattache chaque coupe à une ligne de l'audit (`<id> : mots avant -> après`), ou la nomme "hors audit" avec ses mots avant et après.
- AC-BOSSREDUCTION-3 : Given un run sans le mot `deliver`, When le Boss avance, Then il ne lit ni la revue, ni la livraison, ni la porte de merge, et ne lance pas `tidy run` ; avec `deliver`, il lit `references/boss/delivery.md` à l'entrée de la phase et l'ordre `tidy`, `forge`, revue, porte, `auto-merge` est inchangé.
- AC-BOSSREDUCTION-4 : Given la contradiction `Status:`, When on lit le Boss, Then une seule règle dit que tout sous-agent d'un run avec fichier d'état termine par `Status:` ; aucune phrase ne réserve la ligne aux agents lancés avec `Mode: atw` ; la ligne « défaut de lancement » est supprimée ; dans un run rloq, un résultat sans `Status:` se lit comme avant et ne vaut pas BLOCKED.
- AC-BOSSREDUCTION-5 : Given les rejeux avant et après, When Nicolas les lance et lit `rbc harness replay compare`, Then la part de questions hors liste ne monte pas et la comparaison sort 0 ; si la première comparaison sort 1 sur une seule hausse, il rejoue l'"après" une fois et la story se juge sur la seconde ; le rapport porte les deux commandes préparées, et la story n'est pas validée sur ce point tant que Nicolas n'a pas lancé les rejeux.
- AC-BOSSREDUCTION-6 : Given le dépôt après la réduction, When le checker tourne, Then il est vert : les tests Go qui lisent des sections de `agents/boss.md` (registre, exemples et niveaux, liste d'arrêt) lisent ce qui reste ; un test qui fige une prose retirée est adapté dans le même commit, jamais supprimé en silence.
- AC-BOSSREDUCTION-7 : Given les cas limites, When ils sont rejoués, Then aucune règle `prose seule` de l'audit n'a perdu son effet (le rapport donne, par ligne gardée, ses mots et la phrase d'ancrage qui porte l'effet) ; pmf, rloq et atw gardent leur flux ; les motifs d'arrêt 1 à 7 sont intacts ; un run sans ligne `Mode :` dans l'épique s'arrête sur le motif 7 ; `boss atw <epic> until design deliver` ne lit jamais le fichier de livraison, ni un run rloq avec `deliver` (pas de `harness write`), ni un run sans `delivery.branch` arrivé à la fin des stories (il passe à la phase 8) ; aucun mot ne réintroduit `boss prepare`, `boss roadmap`, `rb-compound:` ou un chemin absolu de home.

Edge cases to test:

- `boss atw <epic> until design deliver`: `delivery.branch` is set at launch, the run ends at design, `delivery.md` is never opened.
- `boss <epic> deliver` in rloq: no `harness write`, no state file, nothing of the delivery is read.
- An atw run without `deliver` reaching the end of its stories: Phase 8, no `tidy run`, no review.
- An atw run with `deliver`, then the same request relaunched without it: the resume clears `delivery.branch`, the second run does not deliver.
- A pmf run: no `delivery.branch` possible, nothing of the delivery read, the push of §pmf unchanged.
- In atw, codeman returning without a status block after the hook let it through: BLOCKED. In rloq, the same result: read as before.
- An atw run without `deliver` still writes register lines that follow the kept format line, though no gate checks them.

## Dependencies

- Depends on: `rbc-prefix` (eaedeb0), delivered.
- Validation of AC-BOSSREDUCTION-5 waits for Nicolas's replays (story Dep 2).

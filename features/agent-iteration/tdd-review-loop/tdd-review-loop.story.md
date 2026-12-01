---
lastUpdate: '2026-12-01'
feature: tdd-review-loop
infix: TDDREVIEW
status: SUBMITTED
statusDate: '2026-12-01'
commit: 'da41eb6'
reintegration: '2026-12-01'
---

# Story : tddman discute les objections de reviewbot et la revue d'épique disparaît

## Story

En tant que Nicolas, je veux que tddman discute les objections de reviewbot au lieu de les exécuter, et que la revue d'épique de `deliver` disparaisse, afin que chaque story soit relue une fois, de façon adversariale, avec ou sans `deliver`.

## Contexte & objectif

tddman lance checkbot puis reviewbot (mode story) dans sa boucle, discute les objections et lève une RLOQ de revue au design quand un désaccord persiste. La revue d'épique est supprimée : Phase 7 bis, mode épique de reviewbot, `harness check verdict`, `harness verdict write`, `harness check report`, condition `reviewer`, `settings.review`. Aucune revue n'est lancée en CI par Compound.

## Livré

### Requirements

- R-TDDREVIEW-01: On a story task, once checkbot is green, tddman launches `rbc:reviewbot` with the story path (plus `Mode: atw` first in atw, `Base:` per §Technical Constraints) and reads its Review; step 9's "discussing its objections is not yours" is removed.
- R-TDDREVIEW-02: For each standing objection with evidence, tddman corrects it when it judges it founded, else writes one argument paragraph; a correction is answered `corrected: <path>:<line>`. After a correction, checkbot runs before reviewbot; red sends back to the fix, without a reviewbot call.
- R-TDDREVIEW-03: The next reviewbot call is the reply of §Boundaries: the story, `Base:`, each answered objection with its answer, nothing else.
- R-TDDREVIEW-04: Responses are counted per objection: a correction or an argument is one response. An objection still kept after tddman's second response becomes a review RLOQ; a new objection starts at zero.
- R-TDDREVIEW-05: An objection without evidence (no `<path>:<line>` of an existing file) is never answered nor counted, and the final report names it.
- R-TDDREVIEW-06: The loop ends when no objection is answerable. A Review without objection, first call or later, writes nothing in the design.
- R-TDDREVIEW-07: A review RLOQ is appended to the design per §Boundaries, after loading `rbc:open-question`; it is tddman's only write in the design. The design's status is unchanged.
- R-TDDREVIEW-08: A bot answer that is not readable is relaunched once; unreadable again, tddman is BLOCKED and names the bot.
- R-TDDREVIEW-09: The final report carries checkbot's result, the last Review, the ignored objections and `Review RLOQ: <keys>`; in atw a review RLOQ makes the status `DONE_WITH_CONCERNS`, `Concerns:` listing the same keys.
- R-TDDREVIEW-10: Launched with `Rulings: <keys>`, or finding a review RLOQ of its design with a filled Resolution, tddman applies each ruling (`lgtm`: the Proposition; otherwise the option written), runs checkbot when the code changed, and launches no reviewbot: the ruling closed the exchange.
- R-TDDREVIEW-11: Unchanged and kept: a fix task (`FIX-<INFIX>-n`) runs checkbot only; a pmf bullet has no story and runs checkbot only; a story that touches only documentation goes through both bots.
- R-TDDREVIEW-21: reviewbot keeps only its story mode: §Inputs (epic mode), §Writing the verdict, §ATW mode (epic mode), the epic sentences of the opening and of the `description` and its epic example are removed. A path line that is not a `.story.md`: BLOCKED in atw, the cause in the body; the cause alone otherwise.
- R-TDDREVIEW-22: reviewbot reads the reply prompt of §Boundaries: the `Objection` and `Reply` lines are its only accepted account; it keeps or withdraws each id given and may raise new objections on the current diff, numbered after the highest id given.
- R-TDDREVIEW-23: Its final message follows the grammar of §Boundaries, ids from `O1` on the first call; no evidence, no objection.
- R-TDDREVIEW-41: `rbc:reviewbot` leaves boss's `tools` and the sentence on what boss launches in an ATW run only; the `Mode: atw` line of §Launching a sub-agent no longer names reviewbot.
- R-TDDREVIEW-42: Phase 6 commits a tddman story only when its report holds a green checkbot and a Review; otherwise the result reads BLOCKED, relaunch counted.
- R-TDDREVIEW-43: A review RLOQ in atw follows §Decision protocol (one `D<n>` line, `lgtm (boss atw)[ : <option>]`); boss then relaunches tddman with `Rulings: <keys>`, without a `designman update` before it: tddman reads the signed Resolution, designman folds the entry at its next pass. That relaunch is outside the bound of two; a relaunch after an unreadable answer, BLOCKED or an invalid status counts.
- R-TDDREVIEW-44: A review RLOQ not ruled in the run (rloq; atw when a stop motive applies to it): a `wip(<story>): review RLOQ <key>` commit, no `harness stop`, the story stops. A story whose `## Dependencies` names it, or that the epic marks blocked by it, is skipped, and so are the stories depending on a skipped one; the others are implemented and submitted.
- R-TDDREVIEW-45: §Stop list §Rules: "a motive that touches one story stops the whole run" excepts the review RLOQ of R-TDDREVIEW-44.
- R-TDDREVIEW-46: Phase 8: the stopped story reads `wip <sha>, review RLOQ <key>`, each skipped one `skipped: depends on <story>`; an rloq run lists the key in its RLOQs block, an atw run in `Not reached` with its motive.
- R-TDDREVIEW-47: The words of `agents/boss.md` and `references/boss/*.md` stay under 7 574.
- R-TDDREVIEW-61: `references/boss/delivery.md` per §Boundaries; boss's §Delivery and review no longer names a review.
- R-TDDREVIEW-62: `fix-loop.md` per §Boundaries.
- R-TDDREVIEW-63: `agents/designman.md` §Status ownership and `agents/tddman.md` §Final Report state the single exception: tddman appends review RLOQ entries to the design, designman folds them at its next pass; `skills/open-question/SKILL.md` per §Boundaries.
- R-TDDREVIEW-81: `harness verdict write`, `harness check verdict` and `harness check report` are removed from `cmd/rbc/harness.go`, their usage lines included; each answers as an unknown command or check.
- R-TDDREVIEW-82: `CheckGate` evaluates `ci` then `registry`; `GateReviewer` and `reviewerLines` are removed.
- R-TDDREVIEW-83: `Settings.Review` is removed from the type, the defaults, the pmf preset and the closed values; a state file carrying `settings.review`, any value, decodes without error.
- R-TDDREVIEW-84: `review.go`, `verdict.go` and their tests are deleted, `headOfWorktree` kept; the package comment of `stopmotive.go` no longer names the independent review of an epic.
- R-TDDREVIEW-85: `go test ./...` from `go/` is green; `go/bin/` is rebuilt and `go run ./cmd/build check` exits 0.
- R-TDDREVIEW-91: After submit (README, harness README, routine and glossary by docman), `git grep -nE 'verdict write|check verdict|check report|settings\.review|7 bis|harness-verdict|reviewer:' -- ':!features' ':!*.archi.md'` prints nothing.

### Acceptance Criteria

- AC-TDDREVIEW-1 : Given une story que tddman implémente, avec ou sans `deliver`, en rloq comme en atw, When ses tests sont verts ou qu'il vient de corriger une objection, Then checkbot tourne dans un contexte neuf, puis reviewbot dans un contexte neuf si checkbot est vert, avant le commit ; aucune story passée par tddman n'est commitée sans un checkbot vert et une réponse de reviewbot ; un checkbot rouge après une correction renvoie à la correction sans nouvel appel à reviewbot.
- AC-TDDREVIEW-2 : Given reviewbot lancé, When il relit, Then il ne lit que la story, son design et le diff courant de la story, jamais le compte rendu de tddman, et rend deux jugements, conformité aux AC et qualité (style compris), chaque objection avec sa preuve (fichier et ligne). Déjà livré pour le premier appel (agent-levels).
- AC-TDDREVIEW-3 : Given une objection, When tddman la lit, Then il corrige ce qu'il juge fondé et répond au reste en un paragraphe ; le second appel de reviewbot lit la story, son design, le diff courant (corrections comprises) et chaque objection avec la réponse de tddman, rien d'autre, et maintient ou retire chaque objection ; une objection encore maintenue après la seconde réponse de tddman devient une RLOQ au format `open-question`, que tddman ajoute à la section Open Questions du design de la story (clé `OQ-<INFIX>-n` à la suite du fichier, designman la reprend à son prochain passage).
- AC-TDDREVIEW-4 : Given une RLOQ de revue dans un run atw, When elle est levée, Then le boss la tranche et la signe `lgtm (boss atw)` comme les autres RLOQ du run, jamais le bot qui l'a soulevée, une ligne au registre de décisions ; tddman relancé applique le ruling sans nouvel appel à reviewbot sur cette objection et continue jusqu'au submit ; cette relance ne compte pas dans la borne de deux relances du boss, une relance causée par un échec (réponse illisible, BLOCKED, statut invalide) y compte.
- AC-TDDREVIEW-5 : Given une RLOQ de revue que personne ne tranche dans le run, When le run continue, Then la story s'arrête avec un commit `wip`, les stories qui n'en dépendent pas sont implémentées et soumises, celles qui en dépendent (`Dependencies` de la story, « bloqué par » de l'épique) sont sautées, en rloq comme en atw, et le rapport nomme la story, la clé et les stories sautées.
- AC-TDDREVIEW-6 : Given un run avec `deliver`, When il atteint la livraison, Then aucune revue d'épique n'est lancée, reviewbot ne garde que le mode story, la porte de merge ne lit aucun verdict de revue, les commandes supprimées sont inconnues du harness, et un `.harness-state.json` qui porte encore `settings.review` est lu sans erreur.
- AC-TDDREVIEW-7 : Given les cas limites, When ils sont rejoués, Then un bot qui ne rend aucune réponse lisible est relancé une fois, puis la story est BLOCKED ; un checkbot rouge après des tests verts renvoie à la correction sans lancer reviewbot, jamais compté comme un vert ; une objection sans preuve est ignorée et nommée dans le rapport ; une correction qui corrige une objection et en casse une autre fait lever une nouvelle objection au relancement, le compte de réponses repart par objection, non par story ; deux `pass` sans objection n'écrivent rien dans le design ; une story qui ne touche que de la documentation passe par les deux bots ; un fix d'une story déjà SUBMITTED lance checkbot seul, pas reviewbot.

## Boundaries

Zoom : les packages du plugin. Les agents sont des fichiers de prose ; leur API est leur prompt et leur message final. reviewbot rend sa réponse à tddman dans son message final, sans fichier.

```
  Arrow = depends on, from client code to the API it uses.

  package `agents` [modified: tddman, reviewbot, boss]
    boss   ──launch──→ tddman
    tddman ──launch, fresh context──→ checkbot    (exists)
    tddman ──launch, fresh context──→ reviewbot   (exists, story mode)

  package `harness` [modified]
    boss (deliver) ──CLI──→ harness check gate    (ci, registry)
```

### library API of package `agents` — modified

Seul l'échange est nouveau ; checkbot et reviewbot (mode story) existent.

```ts
type Objection = { what: string; evidence: string; ac?: string }      // no evidence, no objection
type Review = { conformity: "pass" | "fail"; quality: "pass" | "fail"; objections: Objection[] }

interface ReviewBot {
  /** exists: story mode, fresh context; story, design, diff */
  review(story: string): Review;
  /** new: story, design, current diff, and tddman's one-paragraph reply per objection; keeps or withdraws each */
  reply(story: string, answers: { objection: Objection; argument: string }[]): Review;
}
```

### CLI API of package `harness` — modified

- removed : `harness check verdict`, `harness verdict write`, `harness check report`, la condition `reviewer` de `harness check gate`, le fichier `.harness-verdict.json`, le réglage `settings.review` (`full`, `light`) ; les lignes `boundaries:` de `check report` sont déjà parties avec remove-boundaries-gate.
- `harness check gate` passe de `ci`, `reviewer`, `registry` à `ci`, `registry`.

## Décisions

- 2026-12-01 — `.harness-verdict.json` reste cité dans `go/internal/harness/gate_test.go` : le test vérifie que le fichier est ignoré. Why: les commandes sont supprimées, un fichier résiduel ne doit rien changer.

## Documentation updates

- changed l'étape Code de la routine dans `skills/compound-routine/SKILL.md`
- changed la description de la revue (par story, une fois, plus à la livraison) dans `README.md`
- changed la section Review et la condition `reviewer` de `go/internal/harness/README.md`
- changed l'entrée reviewbot et added « objection » dans `skills/compound-routine/references/ubiquitous-language.md`

## Dependencies

- Dep 1 : agent-levels (SUBMITTED, 187096b), lifted.
- Dep 2 : boss-reduction (SUBMITTED, 2589ea8), lifted.
- Dep 3 : remove-boundaries-gate, lifted.

---
feature: review-security
infix: REVIEWSECURITY
status: IMPLEMENTED
statusDate: '2026-12-12'
commit: 'e6cfc68'
sources: '[review-security.story.md](review-security.story.md), [review-security.brainstorm.md](review-security.brainstorm.md), [agent-iteration-3.epic.md](../../agent-iteration-3.epic.md)'
---

# Design: the Review always judges security and performance

Status note: validated by boss atw

## Goal

reviewbot's Review gains two judgements, `security` and `performance`, rendered on every story review after `conformity` and `quality`, with the objection grammar of `quality`. tddman reads them in its existing review loop. Agent prose only: no Go code changes, the epic-level merge verdict stays at two judgements. The why is in the [story](review-security.story.md).

## Boundaries

No library, HTTP or MCP API changes. One text contract moves: the Review, final message of agent `reviewbot`, read by agent `tddman` (step 9). No figure: both ends are agents, neither an app, a module nor a package.

- CLI API of agent `reviewbot` (`agents/reviewbot.md`) — modified

Invocation, unchanged:

```
Mode: atw                                              (atw only)
<story path>
Base: <ref>                                            (optional, HEAD by default)
Objection O<n> <judgement>: <what> — <path>:<line>[ — <AC key>]
Reply O<n>: <argument on one line | corrected: <path>:<line>>
```

Final message (stdout), both calls:

```
Status: DONE | BLOCKED                                 (atw only, line 1)
conformity: pass | fail
quality: pass | fail
security: pass | fail                                  (new)
performance: pass | fail                               (new)
- O<n> <judgement> new: <what> — <path>:<line>[ — <AC key>]
- O<n> <judgement> kept: <what> — <path>:<line>[ — <AC key>]
- O<n> withdrawn

<judgement> = conformity | quality | security | performance
```

Rules of the contract:

- The four judgement lines are always present, in this order, one per line, lowercase, value `pass` or `fail`. No caller flag and no design key turns one on or off.
- `<j>: fail` exactly when a standing objection (`new` or `kept`) carries `<j>`; a judgement with no standing objection is `pass`.
- An objection carries one judgement: a flaw is `security`, a cost is `performance`, never also `quality`.
- Every id of the prompt appears once, `kept` or `withdrawn`; new ids follow the highest id given.
- No evidence, no objection: `<path>:<line>` is a line of the story's diff.

Errors: a message missing one of the four judgement lines, out of order, or with a value other than `pass`/`fail` is out of grammar; tddman relaunches once, then is BLOCKED naming reviewbot (rule already in step 9, unchanged).

Client code, agent `tddman` step 9, reply call after one security and one performance objection:

```
Mode: atw
features/agent-iteration-3/__done/review-security/review-security.story.md
Base: 1a2b3c4
Objection O1 security: token written to the log — go/cmd/rbc/hook.go:42
Reply O1: corrected: go/cmd/rbc/hook.go:42
Objection O2 performance: file re-read per entry, quadratic on the journal — go/internal/audit/write.go:88
Reply O2: <argument on one line>
```

Out of this boundary, unchanged: `Verdict` of package `harness` in module `go` (`Conformity`, `Quality`), written by `rbc harness verdict write`, which refuses any other field.

## Technical Constraints

- reviewbot holds `Bash` and `Write` in its tools; the prose forbids using them to run a test, a benchmark or the code, or to write in the repository, performance included. The performance judgement comes from reading the diff.
- The Review is parsed by an LLM, not by code: the judgement names are exact tokens, the same in reviewbot's §Final message, tddman's step 9 `Objection` line, and the UL glossary.
- [grave-objections](../grave-objections/grave-objections.story.md) inserts `grave` after the judgement in the same objection line (`O<n> <judgement> grave kept: …`). The four judgement names and the `grave` word compose; neither story changes the other's tokens.

## Requirements

reviewbot:

- R-REVIEWSECURITY-01: every Review renders the four judgements `conformity`, `quality`, `security`, `performance`, in that order, one per line, each `pass` or `fail`, whatever the story, the design or the prompt says.
- R-REVIEWSECURITY-02: `security` judges flaws the diff introduces or makes reachable (injection, secret in clear, missing access control or input limit, dangerous command recommended). An absence is cited at the diff line where the control belongs; an absence with no such line is no objection. A weakness older than the diff, neither touched nor made reachable by it, is not raised.
- R-REVIEWSECURITY-03: `performance` judges only an abnormal cost the diff introduces, a big problem, never a micro-optimisation; no threshold is fixed, reviewbot judges by reading.
- R-REVIEWSECURITY-04: a security or performance objection follows the grammar and evidence rule of `quality` (`<what> — <path>:<line>[ — <AC key>]`), and its judgement is `fail` while it stands.
- R-REVIEWSECURITY-05: a documentation-only diff gets the four judgements; `security` looks for a secret or a dangerous command recommended, `performance` is `pass` with no objection.
- R-REVIEWSECURITY-06: the reply call reads `security` and `performance` objections like the others; an objection withdrawn with no other standing objection of its judgement turns that judgement to `pass` in the same Review.
- R-REVIEWSECURITY-07: reviewbot runs no test and writes nothing, even to measure performance.

tddman:

- R-REVIEWSECURITY-21: step 9 reads the four judgement lines; the `<judgement>` of its `Objection` line takes the four values.
- R-REVIEWSECURITY-22: a security objection is answered by a correction; an argument only shows that the flaw cannot happen (false positive), and counts as one response.
- R-REVIEWSECURITY-23: a performance objection is corrected only for a big problem and without heavier code; otherwise tddman answers with an argument. A performance objection still kept leaves `performance: fail`.
- R-REVIEWSECURITY-24: an objection of either judgement kept after the second response becomes a review RLOQ, same entry as for `quality`.
- R-REVIEWSECURITY-25: a fix task or a pmf bullet without story launches no review, so no judgement exists (unchanged).

Merge gate:

- R-REVIEWSECURITY-41: the epic-level `Verdict` (package `harness`, module `go`) and `.harness-verdict.json` keep two judgements, `conformity` and `quality`; no Go file changes.

## Acceptance Criteria

- AC-REVIEWSECURITY-1 : Given une story dont tddman lance la review, When reviewbot rend sa Review, Then elle porte deux jugements distincts, `security` et `performance`, chacun `pass` ou `fail`, en plus de la conformité et de la qualité, sans que le design ni l'appelant les demande.
- AC-REVIEWSECURITY-2 : Given une faille ou un coût anormal dans le diff, When reviewbot le relève, Then l'objection cite sa preuve (`<chemin>:<ligne>`) comme toute objection, et le jugement concerné vaut `fail` tant qu'elle tient.
- AC-REVIEWSECURITY-3 : Given une objection de sécurité ou de performance, When tddman la reçoit, Then elle suit la boucle des autres objections : tddman corrige la sécurité signalée, ne corrige la performance que pour un gros problème sans alourdir le code, puis relance de reviewbot, objection gardée après la deuxième réponse devenue RLOQ de review; une performance qu'il ne parvient pas à corriger laisse le jugement à `fail`.
- AC-REVIEWSECURITY-4 : Given un diff qui ne touche que de la documentation, When la review a lieu, Then les deux jugements sont rendus comme pour tout diff; la sécurité relève un secret ou une commande dangereuse recommandée, la performance vaut `pass` sans objection, et un jugement sans objection vaut `pass`.
- AC-REVIEWSECURITY-5 : Given les cas limites, When ils sont rejoués, Then une faille d'absence (contrôle d'accès ou limite d'entrée manquants) cite la ligne du diff où le contrôle devrait se trouver, et sans telle ligne il n'y a pas d'objection ; une faiblesse antérieure que le diff ne touche pas et ne rend pas atteignable n'est pas relevée, mais un diff qui la rend atteignable est une faille du diff ; une objection de performance gardée après la réponse laisse `performance` à `fail`, et la seconde réponse gardée devient une RLOQ de review comme pour `quality` ; une objection de sécurité retirée après la réponse, sans autre objection de sécurité, fait passer `security` à `pass` dans la même Review ; une tâche fix ou un bullet pmf sans story ne lance aucune review ; reviewbot ne lance aucun test et n'écrit rien, même pour mesurer la performance ; l'appel de reply lit les objections de sécurité et de performance comme les autres.

Edge cases to test:

- Missing access check on a new entry point: the objection cites the diff line of the entry point; a missing check with no diff line to cite gives no objection.
- Old weakness untouched by the diff: not raised; the same weakness made reachable by a new call in the diff: a `security` objection on that call.
- Performance objection argued twice and kept: `performance: fail`, review RLOQ written as for `quality`.
- Security objection withdrawn on the reply call, no other security objection: `security: pass` in that Review.
- Documentation-only diff recommending `rm -rf` or carrying a token: `security: fail`; `performance: pass`.
- Fix task or pmf bullet: no reviewbot launch, no judgement.

## Dependencies

- Shares `agents/reviewbot.md` §Final message and `agents/tddman.md` step 9 with [grave-objections](../grave-objections/grave-objections.story.md); no order required, the second to land keeps the other's tokens.
- Shares `agents/reviewbot.md` with [document-access](../document-access/document-access.story.md) (its `## Document access` section); no overlap of lines.

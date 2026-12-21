---
feature: review-security
epic: agent-iteration-3
infix: REVIEWSECURITY
status: DONE
statusDate: '2026-12-20'
commit: '4a82a01'
branch: 'epic/agent-iteration-4'
resolved: '2026-12-12'
---
# Story : La review vérifie toujours la sécurité et la performance

## Story

En tant que Nicolas, je veux que la review lancée par tddman comprenne toujours une vérification de sécurité et de performance, afin qu'une faille ou une régression de coût ne passe pas parce que seuls la conformité et la qualité ont été jugées.

## Context & goal

reviewbot rendait deux jugements, conformité aux AC et qualité. Il en rend désormais quatre, toujours, sans drapeau du design ni de l'appelant (décision du 2026-12-11, OQ-QUALITYGATES-6). Le verdict de merge au niveau epic reste à conformité et qualité.

## Delivered

### Requirements

- R-REVIEWSECURITY-01: every Review renders the four judgements `conformity`, `quality`, `security`, `performance`, in that order, one per line, each `pass` or `fail`, whatever the story, the design or the prompt says.
- R-REVIEWSECURITY-02: `security` judges flaws the diff introduces or makes reachable (injection, secret in clear, missing access control or input limit, dangerous command recommended). An absence is cited at the diff line where the control belongs; an absence with no such line is no objection. A weakness older than the diff, neither touched nor made reachable by it, is not raised.
- R-REVIEWSECURITY-03: `performance` judges only an abnormal cost the diff introduces, a big problem, never a micro-optimisation; no threshold is fixed, reviewbot judges by reading.
- R-REVIEWSECURITY-04: a security or performance objection follows the grammar and evidence rule of `quality` (`<what> — <path>:<line>[ — <AC key>]`), and its judgement is `fail` while it stands.
- R-REVIEWSECURITY-05: a documentation-only diff gets the four judgements; `security` looks for a secret or a dangerous command recommended, `performance` is `pass` with no objection.
- R-REVIEWSECURITY-06: the reply call reads `security` and `performance` objections like the others; an objection withdrawn with no other standing objection of its judgement turns that judgement to `pass` in the same Review.
- R-REVIEWSECURITY-07: reviewbot runs no test and writes nothing, even to measure performance.
- R-REVIEWSECURITY-21: step 9 reads the four judgement lines; the `<judgement>` of its `Objection` line takes the four values.
- R-REVIEWSECURITY-22: a security objection is answered by a correction; an argument only shows that the flaw cannot happen (false positive), and counts as one response.
- R-REVIEWSECURITY-23: a performance objection is corrected only for a big problem and without heavier code; otherwise tddman answers with an argument. A performance objection still kept leaves `performance: fail`.
- R-REVIEWSECURITY-24: an objection of either judgement kept after the second response becomes a review RLOQ, same entry as for `quality`.
- R-REVIEWSECURITY-25: a fix task or a pmf bullet without story launches no review, so no judgement exists (unchanged).
- R-REVIEWSECURITY-41: the epic-level `Verdict` (package `harness`, module `go`) and `.harness-verdict.json` keep two judgements, `conformity` and `quality`; no Go file changes.

### Acceptance Criteria

- AC-REVIEWSECURITY-1 : Given une story dont tddman lance la review, When reviewbot rend sa Review, Then elle porte deux jugements distincts, `security` et `performance`, chacun `pass` ou `fail`, en plus de la conformité et de la qualité, sans que le design ni l'appelant les demande.
- AC-REVIEWSECURITY-2 : Given une faille ou un coût anormal dans le diff, When reviewbot le relève, Then l'objection cite sa preuve (`<chemin>:<ligne>`) comme toute objection, et le jugement concerné vaut `fail` tant qu'elle tient.
- AC-REVIEWSECURITY-3 : Given une objection de sécurité ou de performance, When tddman la reçoit, Then elle suit la boucle des autres objections : tddman corrige la sécurité signalée, ne corrige la performance que pour un gros problème sans alourdir le code, puis relance de reviewbot, objection gardée après la deuxième réponse devenue RLOQ de review; une performance qu'il ne parvient pas à corriger laisse le jugement à `fail`.
- AC-REVIEWSECURITY-4 : Given un diff qui ne touche que de la documentation, When la review a lieu, Then les deux jugements sont rendus comme pour tout diff; la sécurité relève un secret ou une commande dangereuse recommandée, la performance vaut `pass` sans objection, et un jugement sans objection vaut `pass`.
- AC-REVIEWSECURITY-5 : Given les cas limites, When ils sont rejoués, Then une faille d'absence (contrôle d'accès ou limite d'entrée manquants) cite la ligne du diff où le contrôle devrait se trouver, et sans telle ligne il n'y a pas d'objection ; une faiblesse antérieure que le diff ne touche pas et ne rend pas atteignable n'est pas relevée, mais un diff qui la rend atteignable est une faille du diff ; une objection de performance gardée après la réponse laisse `performance` à `fail`, et la seconde réponse gardée devient une RLOQ de review comme pour `quality` ; une objection de sécurité retirée après la réponse, sans autre objection de sécurité, fait passer `security` à `pass` dans la même Review ; une tâche fix ou un bullet pmf sans story ne lance aucune review ; reviewbot ne lance aucun test et n'écrit rien, même pour mesurer la performance ; l'appel de reply lit les objections de sécurité et de performance comme les autres.

## Boundaries

Aucune API touchée : prose d'agent, aucun code Go ne change. La Review que tddman lit gagne les jugements `security` et `performance`, au format d'objection de `quality`.

## Decisions

- 2026-12-12 — Livrée avec le commit d'implémentation e6cfc68, tddman et reviewbot verts. Why: validation par `boss atw agent-iteration-3`.

## Documentation updates

- changed les jugements et le format du message final in `agents/reviewbot.md` (§Judgements, §Final message, description)
- changed la phrase sur la Review in `skills/compound-routine/references/ubiquitous-language.md` (reviewbot)
- changed la phrase sur la Review in `docs/agents.md` (reviewbot)
- changed la lecture de la Review in `agents/tddman.md` (étape 9, grammaire du message de reviewbot)

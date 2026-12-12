---
feature: review-security
epic: agent-iteration-3
infix: REVIEWSECURITY
status: ACTIVE
resolved: '2026-12-12'
---
# Story : La review vérifie toujours la sécurité et la performance

## Story

En tant que Nicolas, je veux que la review lancée par tddman comprenne toujours une vérification de sécurité et de performance, afin qu'une faille ou une régression de coût ne passe pas parce que seuls la conformité et la qualité ont été jugées.

## Context & goal

reviewbot (`agents/reviewbot.md` §Judgements) rend deux jugements, conformité aux AC et qualité. Rien ne couvre la sécurité ni la performance.

Décision du 2026-12-11 (OQ-QUALITYGATES-6 de `quality-gates-epic`) : l'agent adverse n'a rien à voir avec designman. Il intervient après tddman, qui lance la review, et cette review comprend toujours une vérification de sécurité et de performance. Pas de déclenchement à la demande, pas de drapeau posé par le design.

Le message final liste les jugements dans l'ordre conformité, qualité, sécurité, performance, un par ligne. Les deux jugements ajoutés sont distincts, `security` et `performance`, chacun `pass` ou `fail`, avec la même ligne d'objection que `quality`. Les objections de sécurité sont corrigées par tddman. Pour la performance, pas de suroptimisation : le code reste simple et lisible; seul un gros problème de performance justifie une modification importante, et si tddman n'y arrive pas, le jugement vaut `fail`. Aucun seuil n'est fixé pour reconnaître un gros problème : reviewbot fait au mieux, il sera revu de fond en comble plus tard.

Le verdict de merge au niveau epic (Go, `Verdict` du paquet `harness`) reste à conformité et qualité : seule la Review de story change. Le reste du cycle ne bouge pas : tddman lance reviewbot après ses tests et répond aux objections en boucle; reviewbot ne lance aucun test et n'écrit rien. Une story qui ne touche que la documentation est relue comme les autres.

## Acceptance Criteria

- AC-REVIEWSECURITY-1 : Given une story dont tddman lance la review, When reviewbot rend sa Review, Then elle porte deux jugements distincts, `security` et `performance`, chacun `pass` ou `fail`, en plus de la conformité et de la qualité, sans que le design ni l'appelant les demande.
- AC-REVIEWSECURITY-2 : Given une faille ou un coût anormal dans le diff, When reviewbot le relève, Then l'objection cite sa preuve (`<chemin>:<ligne>`) comme toute objection, et le jugement concerné vaut `fail` tant qu'elle tient.
- AC-REVIEWSECURITY-3 : Given une objection de sécurité ou de performance, When tddman la reçoit, Then elle suit la boucle des autres objections : tddman corrige la sécurité signalée, ne corrige la performance que pour un gros problème sans alourdir le code, puis relance de reviewbot, objection gardée après la deuxième réponse devenue RLOQ de review; une performance qu'il ne parvient pas à corriger laisse le jugement à `fail`.
- AC-REVIEWSECURITY-4 : Given un diff qui ne touche que de la documentation, When la review a lieu, Then les deux jugements sont rendus comme pour tout diff; la sécurité relève un secret ou une commande dangereuse recommandée, la performance vaut `pass` sans objection, et un jugement sans objection vaut `pass`.
- AC-REVIEWSECURITY-5 : Given les cas limites, When ils sont rejoués, Then une faille d'absence (contrôle d'accès ou limite d'entrée manquants) cite la ligne du diff où le contrôle devrait se trouver, et sans telle ligne il n'y a pas d'objection ; une faiblesse antérieure que le diff ne touche pas et ne rend pas atteignable n'est pas relevée, mais un diff qui la rend atteignable est une faille du diff ; une objection de performance gardée après la réponse laisse `performance` à `fail`, et la seconde réponse gardée devient une RLOQ de review comme pour `quality` ; une objection de sécurité retirée après la réponse, sans autre objection de sécurité, fait passer `security` à `pass` dans la même Review ; une tâche fix ou un bullet pmf sans story ne lance aucune review ; reviewbot ne lance aucun test et n'écrit rien, même pour mesurer la performance ; l'appel de reply lit les objections de sécurité et de performance comme les autres.

## Boundaries

Aucune API touchée : prose d'agent, aucun code Go ne change. La Review que tddman lit gagne les jugements `security` et `performance`, au format d'objection de `quality`.

## Documentation updates

- change les jugements et le format du message final in `agents/reviewbot.md` (§Judgements, §Final message, description) — why: deux jugements de plus
- change la phrase sur la Review in `skills/compound-routine/references/ubiquitous-language.md` (reviewbot, ligne 76) — why: la Review ne tient plus en conformité et qualité
- change la phrase sur la Review in `docs/agents.md` (ligne 108) — why: elle dit encore conformité et qualité
- change la lecture de la Review in `agents/tddman.md` (étape 9, grammaire du message de reviewbot) — why: lire les jugements ajoutés

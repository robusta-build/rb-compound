---
lastUpdate: '2026-11-29'
feature: audit-boss
infix: AUDITBOSS
status: ACTIVE
reintegration: '2026-11-29'
---
# Story : Audit du Boss, ce que le Go garantit et que la prose décrit encore

## Story

En tant que Nicolas, je veux un rapport qui classe chaque règle de la prose du Boss et des agents selon qu'un code Go l'applique, l'applique en partie ou ne l'applique pas, et qui liste les commandes Go que la prose n'appelle jamais, afin que `boss-reduction` sache quoi réduire à l'appel d'une commande, quoi garder, quoi supprimer.

## Contexte & objectif

Le Boss pèse 12 795 mots selon l'épique (7 574 pour l'ancien agent) : le harnais devait déplacer la mécanique dans le Go, la prose a grossi à côté. Aucune liste ne dit aujourd'hui quelle règle est déjà garantie par une commande ou un hook, laquelle ne l'est qu'à moitié, laquelle n'est que du texte.

Référence de comptage : `wc -w` de `skills/boss-method/SKILL.md` et de ses six références (12 737 mots aujourd'hui), sans l'agent mince `agents/boss.md`. Le rapport écrit cette méthode et ce chiffre en tête : le total de l'épique (12 795) ne se reproduit pas depuis l'arbre.

Unité de règle : une phrase ou une puce qui porte une obligation ; un paragraphe de plusieurs obligations donne plusieurs lignes, et la prose explicative compte sous l'obligation qu'elle sert.

Le rapport est `features/agent-iteration/audit-boss/audit-boss.report.md`, ses premières lignes nomment le commit lu et la méthode de comptage. Il est lu depuis l'arbre commité.

L'audit est en lecture seule : il décrit, il ne corrige rien. Les sections que `drop-roadmap-prepare` supprime (`boss prepare`, `boss roadmap` et leurs références) sont listées à part, sans classement : elles partent de toute façon.

## Périmètre lu

- Prose du Boss : `skills/boss-method/SKILL.md` et ses références `atw.md`, `stop-list.md`, `decision-register.md`, `replay.md`, plus `fix-loop.md` que le Boss lit aussi.
- Prose des treize autres méthodes (`skills/*-method/SKILL.md`), pour les règles qui nomment une commande ou une garantie du Go : ligne `Status:`, rapport de run, `harness verdict write`, `bulker`, `frontmatter migrate`.
- Go : `go/cmd/rb-compound` et `go/internal` (`harness`, `hook`, `bulker`, `frontmattercmd`, `frontmatter`), avec leurs tests.

## Premiers constats

Relevés à la lecture, à confirmer par l'audit.

- Appliqué par le Go : les motifs d'arrêt 1 à 7 (`harness stop`), le format du registre de décisions (`ReadRegister`), les budgets et compteurs (`harness attempt`, état), la porte de réintégration, la porte boundaries, la revue mécanique (`check report`), le verdict, le tidy, le forge, la porte de merge, le refus de push sur branche protégée, le refus de poser une question en ATW, la ligne `Status:` d'un sous-agent, le rapport de run.
- En partie : la table qui relie une ligne de la porte à un motif d'arrêt, le choix de la branche attendue (le Go ne refuse que HEAD détaché ou sans commit), la boucle de correction (le Go compte les tours, l'échelle est en prose), la lecture des lignes `Mode :`.
- Prose seule : l'ordre des phases, les lots et le verrou, le tri des questions ouvertes, la vérification que chaque AC est citée telle quelle dans le design, les règles de commit, le format du rapport, le Pick de pmf.
- Contradiction déjà connue : la porte boundaries échoue sur `roadmap.yaml missing`, que la prose et `fix-loop.md` traitent comme un arrêt de motif 5.
- Jamais appelées par la prose : `harness bump`, `harness check tree`, `harness check permissions`, `harness replay report` (lancée seulement par la ligne que `replay run` imprime).

## Acceptance Criteria

- AC-AUDITBOSS-1 : Given la prose du Boss, When l'audit la parcourt, Then chaque règle (une phrase ou une puce qui porte une obligation) tient en une ligne : son énoncé, son emplacement (fichier et section), sa classe (Go, en partie, prose seule) et son poids en mots dans le Boss.
- AC-AUDITBOSS-2 : Given une règle classée Go ou en partie, When on lit sa ligne, Then elle nomme la commande ou le hook qui l'applique et le fichier de test qui le couvre, le rapport dit quelle part de la règle reste en prose, et, pour une règle réduite à l'appel d'une commande, les mots qui restent une fois réduite. Un hook compte comme une commande : la ligne le nomme avec son test.
- AC-AUDITBOSS-3 : Given les treize autres méthodes, When l'audit les parcourt, Then les règles qui nomment une commande ou une garantie du Go (ligne `Status:`, rapport de run, verdict, bulker, frontmatter) sont classées de la même façon ; les autres règles ne sont pas listées.
- AC-AUDITBOSS-4 : Given le Go, When l'audit le parcourt, Then chaque commande et sous-commande figure dans la liste inverse avec son appelant en prose, ou `jamais appelée` et qui l'utilise alors (un hook, un humain, une autre commande).
- AC-AUDITBOSS-5 : Given le rapport fini, When `boss-reduction` le lit, Then il y trouve par classe le total de mots du Boss, de quoi viser les 7 574 mots sans relire la prose. La somme des poids de toutes les classes et des sections apart (`boss prepare`, `boss roadmap`, avec leur poids) égale le total de référence, donné en tête du rapport.
- AC-AUDITBOSS-6 : Given les cas limites, When ils sont rejoués, Then une règle écrite à deux endroits (`SKILL.md` et `atw.md`, où `atw.md` l'emporte) compte une fois, et la formulation de `SKILL.md` est listée comme doublon à supprimer avec ses mots ; une règle qui cite une commande mais dont le Go n'applique qu'une partie est classée en partie, jamais Go ; une règle dont la commande existe et est testée mais qu'aucune prose, aucun hook ni aucune autre commande n'appelle (`harness bump`) est classée en partie, la ligne dit qu'aucun appelant ne la déclenche, et la commande figure aussi dans la liste inverse comme jamais appelée ; une règle que la prose contredit à l'état du Go est signalée à part ; les sections de `boss prepare` et `boss roadmap` sont listées sans classement.
- AC-AUDITBOSS-7 : Given l'audit terminé, When on compare l'arbre à son état initial, Then aucun fichier de `skills/`, `agents/`, `go/` ou `hooks/` n'a changé : le seul fichier écrit est le rapport.

## Boundaries

Aucune API touchée. Le paquet `go` est lu sans être écrit (Mode : read-only, Path : go), comme l'épique le déclare.

## Documentation updates

- create le rapport d'audit dans `features/agent-iteration/audit-boss/` — why: entrée de `boss-reduction`, à relire par Nicolas.

## Dependencies

- Aucune. Le batch B1 démarre sans prérequis ; `boss-reduction` (B5) en dépend.

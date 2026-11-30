---
lastUpdate: '2026-11-29'
feature: audit-boss
infix: AUDITBOSS
status: SUBMITTED
statusDate: '2026-11-29'
commit: 'e2cb479'
reintegration: '2026-11-29'
---
# Story : Audit du Boss, ce que le Go garantit et que la prose décrit encore

## Story

En tant que Nicolas, je veux un rapport qui classe chaque règle de la prose du Boss et des agents selon qu'un code Go l'applique, l'applique en partie ou ne l'applique pas, et qui liste les commandes Go que la prose n'appelle jamais, afin que `boss-reduction` sache quoi réduire à l'appel d'une commande, quoi garder, quoi supprimer.

## Contexte & objectif

Le Boss a grossi à côté du Go qui devait porter sa mécanique. Le rapport d'audit classe chaque règle (Go, en partie, prose seule) et liste les commandes jamais appelées, en entrée de `boss-reduction`. Total de référence : 12 737 mots (`wc -w` de `SKILL.md` et de ses six références).

## Livré

### Exigences

- R-AUDITBOSS-01: The report is `features/agent-iteration/audit-boss/audit-boss.report.md`, in French, bullet lists only, following §Report layout.
- R-AUDITBOSS-02: Its first lines name the short sha of the commit read and the counting method: `wc -w` of `skills/boss-method/SKILL.md` and its six references, `agents/boss.md` excluded, the per-file counts, the reference total, and one sentence saying the epic's 12 795 does not reproduce from the tree.
- R-AUDITBOSS-03: Every word of the seven reference files belongs to exactly one line: a rule, a duplicate or an apart passage. Words carrying no obligation get no bucket of their own: a heading counts under the next rule of its section, the frontmatter under the first rule of its file, an example under the rule it illustrates. A line's weight is the `wc -w` of the text assigned to it.
- R-AUDITBOSS-04: The totals block gives the words per class with the duplicates they include, the apart words, the sum, equal to the reference total, the words left after reduction for `Go` and `en partie`, and, outside the sum, the `fix-loop.md` and other-method weights.
- R-AUDITBOSS-21: Each rule of the Boss (a sentence or bullet carrying an obligation; a paragraph of several obligations gives several lines) is one line: statement, place, class, weight.
- R-AUDITBOSS-22: A `Go` or `en partie` line names the command or the hook applying the rule, the test file covering it, the part left in prose, and the words left once reduced to the call. A hook line names its event and its test under `go/internal/hook`.
- R-AUDITBOSS-23: `Go` only when the Go applies the whole rule. A rule citing a command that applies part of it is `en partie`. A rule whose command exists and is tested but has no caller (prose, hook, other command) is `en partie`, and the line says `aucun appelant`.
- R-AUDITBOSS-24: The class rests on what the Go checks, read in its code and its tests, not on the command name.
- R-AUDITBOSS-25: Statements paraphrase the prose; the report carries no other project's name and no absolute home path.
- R-AUDITBOSS-41: A rule written in `SKILL.md` and in a reference counts once, under the reference (`atw.md` §Scope and precedence: it wins over `SKILL.md`). The `SKILL.md` wording goes to Doublons with its words, which count in the class of the rule.
- R-AUDITBOSS-42: Each contradiction between the prose and the Go at the commit read cites the prose place (`file:line`), the Go file and both behaviours. The rule keeps its class and weight; the list adds no words. It holds at least the boundaries gate failing on `roadmap.yaml missing` (`go/internal/harness/boundaries.go`) while `skills/fixman-method/references/fix-loop.md:27` and the Boss prose read that exit as motive 5.
- R-AUDITBOSS-43: À part lists, unclassed and with their weight, `prepare.md`, `roadmap.md` and the passages of `SKILL.md` and `atw.md` whose whole obligation concerns `boss prepare` or `boss roadmap`. A rule that only mentions them, `roadmap.yaml` among lasting obligations included, keeps its class and full weight, and its line names the words that leave with `drop-roadmap-prepare`.
- R-AUDITBOSS-44: The rules of `fix-loop.md` use the rule grammar in their own section; their weight is outside the reference total.
- R-AUDITBOSS-61: In the thirteen other `skills/*-method/SKILL.md`, a rule is listed when it names a Go command (any entry of the reverse list) or a Go guarantee (`Status:` line, run report, verdict, `bulker`, `frontmatter`); it uses the rule grammar, its weight is outside the reference total. Other rules are not listed.
- R-AUDITBOSS-62: The reverse list holds every command and subcommand, derived from the code, not from the prose: the `Name()` of each command registered by `go/cmd/rb-compound` (`version`, `hook`, `harness`, `bulker`, `frontmatter`), then the dispatch of each `Run`, the eight `harness check` kinds and the three `harness replay` subcommands included. Callers are searched in live `skills/` and `agents/`, hooks in `hooks/hooks.json`.
- R-AUDITBOSS-81: The audit writes only the report. Extracts and helper scripts stay in the session scratchpad. Afterwards `git status --short -- skills agents go hooks` is empty.

### Critères d'acceptation

- AC-AUDITBOSS-1 : Given la prose du Boss, When l'audit la parcourt, Then chaque règle (une phrase ou une puce qui porte une obligation) tient en une ligne : son énoncé, son emplacement (fichier et section), sa classe (Go, en partie, prose seule) et son poids en mots dans le Boss.
- AC-AUDITBOSS-2 : Given une règle classée Go ou en partie, When on lit sa ligne, Then elle nomme la commande ou le hook qui l'applique et le fichier de test qui le couvre, le rapport dit quelle part de la règle reste en prose, et, pour une règle réduite à l'appel d'une commande, les mots qui restent une fois réduite. Un hook compte comme une commande : la ligne le nomme avec son test.
- AC-AUDITBOSS-3 : Given les treize autres méthodes, When l'audit les parcourt, Then les règles qui nomment une commande ou une garantie du Go (ligne `Status:`, rapport de run, verdict, bulker, frontmatter) sont classées de la même façon ; les autres règles ne sont pas listées.
- AC-AUDITBOSS-4 : Given le Go, When l'audit le parcourt, Then chaque commande et sous-commande figure dans la liste inverse avec son appelant en prose, ou `jamais appelée` et qui l'utilise alors (un hook, un humain, une autre commande).
- AC-AUDITBOSS-5 : Given le rapport fini, When `boss-reduction` le lit, Then il y trouve par classe le total de mots du Boss, de quoi viser les 7 574 mots sans relire la prose. La somme des poids de toutes les classes et des sections apart (`boss prepare`, `boss roadmap`, avec leur poids) égale le total de référence, donné en tête du rapport.
- AC-AUDITBOSS-6 : Given les cas limites, When ils sont rejoués, Then une règle écrite à deux endroits (`SKILL.md` et `atw.md`, où `atw.md` l'emporte) compte une fois, et la formulation de `SKILL.md` est listée comme doublon à supprimer avec ses mots ; une règle qui cite une commande mais dont le Go n'applique qu'une partie est classée en partie, jamais Go ; une règle dont la commande existe et est testée mais qu'aucune prose, aucun hook ni aucune autre commande n'appelle (`harness bump`) est classée en partie, la ligne dit qu'aucun appelant ne la déclenche, et la commande figure aussi dans la liste inverse comme jamais appelée ; une règle que la prose contredit à l'état du Go est signalée à part ; les sections de `boss prepare` et `boss roadmap` sont listées sans classement.
- AC-AUDITBOSS-7 : Given l'audit terminé, When on compare l'arbre à son état initial, Then aucun fichier de `skills/`, `agents/`, `go/` ou `hooks/` n'a changé : le seul fichier écrit est le rapport.

## Boundaries

Aucune API touchée. Le paquet `go` est lu sans être écrit (Mode : read-only, Path : go), comme l'épique le déclare.

## Décisions

- 2026-11-29 — le total de référence est 12 737 mots, lus dans l'arbre commité. Why: les 12 795 de l'épique ne se reproduisent pas.

## Documentation updates

- créé le rapport d'audit dans `features/agent-iteration/audit-boss/audit-boss.report.md` — why: entrée de `boss-reduction`, à relire par Nicolas.

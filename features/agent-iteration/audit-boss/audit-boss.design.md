---
lastUpdate: '2026-11-29'
feature: audit-boss
infix: AUDITBOSS
status: IMPLEMENTED
statusDate: '2026-11-29'
commit: 'e2cb479'
sources: '[story](audit-boss.story.md), [brainstorm](audit-boss.brainstorm.md), [epic](../agent-iteration.epic.md)'
---

# Design: Audit of the Boss, what the Go guarantees and the prose still describes

Status note: validated by boss atw

## Goal

Produce one read-only report, `audit-boss.report.md`, that classes each rule of the Boss prose (and the Go-related rules of the thirteen other methods) as `Go`, `en partie` or `prose seule`, with evidence and word weights that sum to the Boss reference total, then lists every Go command with its caller. Why: [story](audit-boss.story.md).

## Boundaries

No API is created or modified. Packages `skills`, `agents`, `go` and `hooks` are read, never written (story §Boundaries). The only contract is the layout of the report, read by `boss-reduction` (B5).

### Report layout

The report is written in French, like the story, with bullet lists only (no table). Class labels are the story's, verbatim: `Go`, `en partie`, `prose seule`, `jamais appelée`. Sections, in this order:

1. En-tête: commit read, counting method, per-file word counts, reference total, rule unit, counting conventions.
2. Totaux: words per class, the apart sections, the sum check, the reduced totals.
3. Règles du Boss: one line per rule, grouped by class, then by file and section.
4. Doublons.
5. Contradictions.
6. À part (`boss prepare`, `boss roadmap`).
7. `fix-loop.md`.
8. Autres méthodes: one subsection per method, only the rules in scope.
9. Liste inverse des commandes Go.

Line grammar, one bullet per line:

```
rule:          - <énoncé> — `<fichier>` §<section> — <classe> — <n> mots
               [— <commande ou hook> ; test `<fichier de test>` ; reste en prose : <part> ; après réduction : <n> mots]
duplicate:     - <énoncé> — `SKILL.md` §<section> — doublon de `<référence>` §<section> — <n> mots
contradiction: - <règle> — prose `<fichier>:<ligne>` — Go `<fichier>` — <ce que dit la prose> / <ce que fait le Go>
apart:         - <passage> — `<fichier>` §<section> — <n> mots
reverse list:  - `<commande> <sous-commande>` — appelée par `<fichier>` §<section>[, …]
               - `<commande> <sous-commande>` — jamais appelée — utilisée par <hook | humain | `<autre commande>`>
```

Totals block:

```
Total de référence : <n> mots (SKILL.md <n>, atw.md <n>, stop-list.md <n>, decision-register.md <n>, replay.md <n>, prepare.md <n>, roadmap.md <n>)
Go : <n> (dont doublons <n> ; après réduction <n>)
en partie : <n> (dont doublons <n> ; après réduction <n>)
prose seule : <n> (dont doublons <n>)
à part : <n>
somme : <n> = total de référence
hors référence : fix-loop.md <n>, autres méthodes <n>
```

## Technical Constraints

- Every count reads the committed tree: `git show <sha>:<path> | wc -w`. The working tree, and any uncommitted change in another checkout, is out of scope; the header says so.
- `wc -w` counts whitespace-separated tokens, frontmatter, headings, code blocks and markdown markers included. File totals and line weights use the same `wc`, or the sum check does not close.
- Go is read, not built. `go test` is optional; when run, the tree is checked clean afterwards (R-AUDITBOSS-81).

## Requirements

Header and totals

- R-AUDITBOSS-01: The report is `features/agent-iteration/audit-boss/audit-boss.report.md`, in French, bullet lists only, following §Report layout.
- R-AUDITBOSS-02: Its first lines name the short sha of the commit read and the counting method: `wc -w` of `skills/boss-method/SKILL.md` and its six references, `agents/boss.md` excluded, the per-file counts, the reference total, and one sentence saying the epic's 12 795 does not reproduce from the tree.
- R-AUDITBOSS-03: Every word of the seven reference files belongs to exactly one line: a rule, a duplicate or an apart passage. Words carrying no obligation get no bucket of their own: a heading counts under the next rule of its section, the frontmatter under the first rule of its file, an example under the rule it illustrates. A line's weight is the `wc -w` of the text assigned to it.
- R-AUDITBOSS-04: The totals block gives the words per class with the duplicates they include, the apart words, the sum, equal to the reference total, the words left after reduction for `Go` and `en partie`, and, outside the sum, the `fix-loop.md` and other-method weights.

Rule lines

- R-AUDITBOSS-21: Each rule of the Boss (a sentence or bullet carrying an obligation; a paragraph of several obligations gives several lines) is one line: statement, place, class, weight.
- R-AUDITBOSS-22: A `Go` or `en partie` line names the command or the hook applying the rule, the test file covering it, the part left in prose, and the words left once reduced to the call. A hook line names its event and its test under `go/internal/hook`.
- R-AUDITBOSS-23: `Go` only when the Go applies the whole rule. A rule citing a command that applies part of it is `en partie`. A rule whose command exists and is tested but has no caller (prose, hook, other command) is `en partie`, and the line says `aucun appelant`.
- R-AUDITBOSS-24: The class rests on what the Go checks, read in its code and its tests, not on the command name.
- R-AUDITBOSS-25: Statements paraphrase the prose; the report carries no other project's name and no absolute home path.

Lists apart

- R-AUDITBOSS-41: A rule written in `SKILL.md` and in a reference counts once, under the reference (`atw.md` §Scope and precedence: it wins over `SKILL.md`). The `SKILL.md` wording goes to Doublons with its words, which count in the class of the rule.
- R-AUDITBOSS-42: Each contradiction between the prose and the Go at the commit read cites the prose place (`file:line`), the Go file and both behaviours. The rule keeps its class and weight; the list adds no words. It holds at least the boundaries gate failing on `roadmap.yaml missing` (`go/internal/harness/boundaries.go`) while `skills/fixman-method/references/fix-loop.md:27` and the Boss prose read that exit as motive 5.
- R-AUDITBOSS-43: À part lists, unclassed and with their weight, `prepare.md`, `roadmap.md` and the passages of `SKILL.md` and `atw.md` whose whole obligation concerns `boss prepare` or `boss roadmap`. A rule that only mentions them, `roadmap.yaml` among lasting obligations included, keeps its class and full weight, and its line names the words that leave with `drop-roadmap-prepare`.
- R-AUDITBOSS-44: The rules of `fix-loop.md` use the rule grammar in their own section; their weight is outside the reference total.

Other methods and Go

- R-AUDITBOSS-61: In the thirteen other `skills/*-method/SKILL.md`, a rule is listed when it names a Go command (any entry of the reverse list) or a Go guarantee (`Status:` line, run report, verdict, `bulker`, `frontmatter`); it uses the rule grammar, its weight is outside the reference total. Other rules are not listed.
- R-AUDITBOSS-62: The reverse list holds every command and subcommand, derived from the code, not from the prose: the `Name()` of each command registered by `go/cmd/rb-compound` (`version`, `hook`, `harness`, `bulker`, `frontmatter`), then the dispatch of each `Run`, the eight `harness check` kinds and the three `harness replay` subcommands included. Callers are searched in live `skills/` and `agents/`, hooks in `hooks/hooks.json`.

Read-only

- R-AUDITBOSS-81: The audit writes only the report. Extracts and helper scripts stay in the session scratchpad. Afterwards `git status --short -- skills agents go hooks` is empty.

## Acceptance Criteria

- AC-AUDITBOSS-1 : Given la prose du Boss, When l'audit la parcourt, Then chaque règle (une phrase ou une puce qui porte une obligation) tient en une ligne : son énoncé, son emplacement (fichier et section), sa classe (Go, en partie, prose seule) et son poids en mots dans le Boss.
- AC-AUDITBOSS-2 : Given une règle classée Go ou en partie, When on lit sa ligne, Then elle nomme la commande ou le hook qui l'applique et le fichier de test qui le couvre, le rapport dit quelle part de la règle reste en prose, et, pour une règle réduite à l'appel d'une commande, les mots qui restent une fois réduite. Un hook compte comme une commande : la ligne le nomme avec son test.
- AC-AUDITBOSS-3 : Given les treize autres méthodes, When l'audit les parcourt, Then les règles qui nomment une commande ou une garantie du Go (ligne `Status:`, rapport de run, verdict, bulker, frontmatter) sont classées de la même façon ; les autres règles ne sont pas listées.
- AC-AUDITBOSS-4 : Given le Go, When l'audit le parcourt, Then chaque commande et sous-commande figure dans la liste inverse avec son appelant en prose, ou `jamais appelée` et qui l'utilise alors (un hook, un humain, une autre commande).
- AC-AUDITBOSS-5 : Given le rapport fini, When `boss-reduction` le lit, Then il y trouve par classe le total de mots du Boss, de quoi viser les 7 574 mots sans relire la prose. La somme des poids de toutes les classes et des sections apart (`boss prepare`, `boss roadmap`, avec leur poids) égale le total de référence, donné en tête du rapport.
- AC-AUDITBOSS-6 : Given les cas limites, When ils sont rejoués, Then une règle écrite à deux endroits (`SKILL.md` et `atw.md`, où `atw.md` l'emporte) compte une fois, et la formulation de `SKILL.md` est listée comme doublon à supprimer avec ses mots ; une règle qui cite une commande mais dont le Go n'applique qu'une partie est classée en partie, jamais Go ; une règle dont la commande existe et est testée mais qu'aucune prose, aucun hook ni aucune autre commande n'appelle (`harness bump`) est classée en partie, la ligne dit qu'aucun appelant ne la déclenche, et la commande figure aussi dans la liste inverse comme jamais appelée ; une règle que la prose contredit à l'état du Go est signalée à part ; les sections de `boss prepare` et `boss roadmap` sont listées sans classement.
- AC-AUDITBOSS-7 : Given l'audit terminé, When on compare l'arbre à son état initial, Then aucun fichier de `skills/`, `agents/`, `go/` ou `hooks/` n'a changé : le seul fichier écrit est le rapport.

Edge cases to test:

- A rule in both `SKILL.md` and `atw.md`: one rule line under `atw.md`, one Doublons line for `SKILL.md`, both weights in the same class.
- `harness bump`: its rule is `en partie` with `aucun appelant`, and the reverse list shows it `jamais appelée`; same check for `harness check tree`, `harness check permissions`, `harness replay report`.
- The boundaries gate and `roadmap.yaml missing`: the rule keeps its class and also appears under Contradictions, dated to the commit read.
- A `SKILL.md` sentence that mentions `roadmap.yaml` among lasting obligations (root detection in Phase 1) stays classified; `prepare.md` goes to À part whole.
- An uncommitted edit of a Boss file: the counts still match `git show <sha>:<path> | wc -w`.

## Dependencies

- Blocks: `boss-reduction` (B5). `drop-roadmap-prepare` (B2) starts after it by the epic's order; the report names its commit because B2 changes the Go it reads.

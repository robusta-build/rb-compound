---
feature: stop-list
epic: '[harness](../../harness.epic.md)'
infix: STOPLIST
status: DONE
statusDate: '2026-12-20'
commit: '4a82a01'
branch: 'epic/agent-iteration-4'
---
# Story : Une liste fermée de sept motifs d'arrêt, écrite une seule fois

## Story

**En tant que** Nicolas, **je veux** une seule liste fermée de sept motifs d'arrêt, lue par le Boss et validée par le code, **afin que** le Boss en ATW ne s'arrête que sur ces sept motifs et que le hook d'arrêt de B7 sache lesquels sont valides.

## Contexte & objectif

Action 1 du plan, batch B2. Les sept motifs d'arrêt du Boss en ATW sont écrits à un seul endroit, `skills/boss-method/references/stop-list.md`, cité par `SKILL.md`, et leurs numéros sont des constantes Go que le hook de B7 validera. Le mode rloq garde sa liste.

## Livré

### Requirements

- R-STOPLIST-01 : `skills/boss-method/references/stop-list.md` exists, in English, with the skeleton and the seven lines of §Boundaries; one numbered list only, every other list a `- ` bullet list.
- R-STOPLIST-02 : The file opens on its scope: ATW only; rloq keeps the stops of `SKILL.md` §Pipeline Overview; pmf keeps §pmf.
- R-STOPLIST-03 : `## Rules` states one number per stop, the smallest when two apply; a motive on one story stops the whole run; the `Stopped:` report line; no eighth number.
- R-STOPLIST-04 : `## Not a stop` names each case of §Boundaries with what the Boss does instead: decide and log, per `SKILL.md` §Sorting Open Questions.
- R-STOPLIST-05 : `## Ends of run, not motives` names `until <step>` and the lock between batches.
- R-STOPLIST-06 : Until fixman-budgets, motive 7 covers, in ATW: red tests after the two retries of Phase 6, an agent BLOCKED, the design check still failing after its one update, a submit that stops; each of them stops the run.
- R-STOPLIST-21 : §Pipeline Overview keeps today's stops for rloq and, for ATW, cites `references/stop-list.md` and names `<stop>` and the lock as ends of run.
- R-STOPLIST-22 : The `atw` bullet of the two modes cites `references/stop-list.md`.
- R-STOPLIST-23 : Phases 5, 6 and 7 keep the story-level stop for rloq; in ATW the same events are motive 7 and stop the run.
- R-STOPLIST-24 : Phase 8 adds, in ATW, the `Stopped: motive <n> — <story> — <detail>` line right after the header.
- R-STOPLIST-25 : §References names `references/stop-list.md`, read in ATW before the first stop decision.
- R-STOPLIST-26 : `SKILL.md` carries none of the seven labels; §Sorting Open Questions and §pmf are not edited.
- R-STOPLIST-41 : `go/internal/harness/stopmotive.go` declares `StopMotive`, the seven constants, `ErrInvalidMotive`, `IsValid` and `Parse` of §Boundaries; standard library only.
- R-STOPLIST-42 : `IsValid` is true for 1 to 7 only.
- R-STOPLIST-43 : `Parse` accepts exactly one ASCII digit from 1 to 7; any other text, the empty one included, is refused with an error wrapping `ErrInvalidMotive` that quotes the text.
- R-STOPLIST-44 : `go/bin/` and `fingerprint.txt` are rebuilt in the commit that adds the package.
- R-STOPLIST-61 : It extracts the motives of `stop-list.md` with `(?m)^(\d+)\. (.+?) — (.+)$`; a line starting with digits and a dot that does not match fails, naming the line.
- R-STOPLIST-62 : It compares the numbers of the file with `{n in -1..100 : IsValid(n)}`; each difference fails naming the number and the side that holds it; a number twice in the file fails naming it.
- R-STOPLIST-63 : It checks that `SKILL.md` contains `references/stop-list.md` and none of the labels read from the file, case-insensitive; a label found fails naming it.
- R-STOPLIST-64 : The comparison of R-STOPLIST-62 runs also on inline texts, so that an added, removed or renumbered motive is shown to fail without touching the real file.

### Acceptance Criteria

- AC-STOPLIST-1 : Étant donné le Boss en ATW qui envisage de s'arrêter, quand il cherche les motifs permis, alors il trouve les sept motifs, numérotés de 1 à 7, dans un seul fichier, chacun avec son libellé et un exemple ; le fichier dit que les sept motifs gouvernent le mode ATW seul, le mode rloq garde sa liste.
- AC-STOPLIST-2 : Étant donné le chemin ATW de `skills/boss-method/SKILL.md`, quand on le lit, alors il cite `stop-list.md` et ne porte aucun des sept libellés : la liste n'existe qu'à un endroit.
- AC-STOPLIST-3 : Étant donné le fichier de la liste et le jeu de constantes, quand le test s'exécute, alors il passe si les deux portent les mêmes numéros ; il échoue en nommant le numéro si un motif est ajouté, retiré ou renuméroté d'un seul côté.
- AC-STOPLIST-4 : Étant donné le jeu de constantes, quand on lui présente un numéro hors de 1 à 7 (0, 8) ou un texte (non numérique, vide), alors il le refuse.
- AC-STOPLIST-5 : Étant donné un doute qui n'est dans aucun des sept motifs (une RLOQ, un bug dans le périmètre, « est-ce que je continue ? »), quand le Boss relit la liste, alors elle lui dit que ce n'est pas un arrêt : il tranche et consigne.
- AC-STOPLIST-6 : Étant donné les cas limites, quand ils sont relus contre la liste, alors : la fusion de l'épique dans develop n'est pas un arrêt du motif 3 ; la release vers main n'est pas lancée par le Boss, donc pas un arrêt (OQ-HARNESS-6) ; un bug hors périmètre n'arrête que si la suite en dépend, motif 5 (OQ-HARNESS-7) ; un budget d'escalade épuisé est le motif 7, et tests rouges ou agent BLOCKED avec tentatives Fixman restantes ne sont pas un arrêt ; une situation qui tient dans deux motifs porte un seul numéro, le plus petit ; un motif qui touche une story arrête tout le run, rapport avec le numéro et la story ; la fin de la demande (`until`) et le verrou entre batches sont des fins de course, pas des motifs ; un huitième numéro n'existe pas.

## Boundaries

Zoom : les packages touchés. Le nom du fichier Go est une esquisse, fixé par designman. Rien dans `boss-method` ne pointe vers `harness` dans cette story : le Boss lit un fichier, il ne lance aucune commande. La boucle `boss-method` / `harness` de l'épique naît avec les commandes de B6, pas ici.

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: the packages touched by this story. No loop.

  package `harness` in module `go` [new: go/internal/harness, constants file, stop-list test]
      │
      │ library (reads the list file)
      ↓
  skill `boss-method` [modified: stop-list.md, SKILL.md ATW path]
```

### library API of skill `boss-method` — modified

Client code: le Boss, et le test de `harness`.

Le motif 3 est libellé « effet hors du worktree, non délégué », la publication en exemple. Une ligne par motif, du numéro 1 au numéro 7 sans trou, que le test lit par expression régulière :

```
1. <libellé> — <exemple>
…
7. <libellé> — <exemple>
```

### library API of package `go/internal/harness` — new

Client code: le test de la liste ; plus tard le hook d'arrêt et le fichier d'état ATW, en Go (B6, B7). atw-state-file adopte le package.

```go
type StopMotive int // 1..7

// IsValid is false for 0, 8 and any number outside 1..7.
func IsValid(motive StopMotive) bool

// Parse refuses text, empty and out-of-range values.
func Parse(text string) (StopMotive, error)
```

## Décisions

- 2026-11-28 — Le motif 3 est libellé « effet hors du worktree, non délégué ». Pourquoi : la publication en est l'exemple, la fusion de l'épique dans develop ne l'est pas.

## Documentation updates

- changed la liste des packages de `go/go.archi.md` : ajout de `internal/harness`
- changed le diagramme de dépendances de `go/go.archi.md` : `internal/harness`, sans flèche
- created la section `### library API of package internal/harness` dans `go/go.archi.md`

## Dependencies

- Dep 1: harness-baseline (B1) : livrée, la mesure ne change pas le nombre de motifs. lifted
- Dep 2: aucune.

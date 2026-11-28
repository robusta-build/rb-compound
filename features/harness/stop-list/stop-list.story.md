---
lastUpdate: '2026-11-28'
feature: stop-list
epic: '[harness](../harness.epic.md)'
infix: STOPLIST
status: ACTIVE
---
# Story : Une liste fermée de sept motifs d'arrêt, écrite une seule fois


## Story

**En tant que** Nicolas, **je veux** une seule liste fermée de sept motifs d'arrêt, lue par le Boss et validée par le code, **afin que** le Boss en ATW ne s'arrête que sur ces sept motifs et que le hook d'arrêt de B7 sache lesquels sont valides.

## Contexte & objectif

Action 1 du plan, batch B2. Aujourd'hui les arrêts du Boss sont dispersés dans `skills/boss-method/SKILL.md` (§Pipeline Overview) et la règle « demande à l'humain » pèse plus lourd que le mode ATW. La liste de sept motifs est déjà arrêtée par Nicolas (épique, Décisions structurantes) : cette story l'écrit à un seul endroit et la rend vérifiable.

En ATW, les sept motifs remplacent la liste d'arrêts de `SKILL.md` §Pipeline Overview côté arrêt demandé à l'humain. Tests rouges et agent BLOCKED passent par la boucle Fixman puis le motif 7. La fin de la demande (`until`) et le verrou entre batches restent des fins de course, pas des motifs. Le mode rloq garde sa liste.

Cette story livre la liste et ses numéros. Le registre de décisions (decision-register), la consigne ATW complète (atw-instructions) et le hook (atw-stop-hook) viennent dans leurs stories.

## Prompt et code

- Prompt : `skills/boss-method/references/stop-list.md` (nouveau), les sept motifs avec numéro, libellé et exemple ; le chemin ATW de `skills/boss-method/SKILL.md` la cite sans la recopier. Le jugement « ce cas tombe-t-il dans la liste » reste au Boss.
- Code : les numéros 1 à 7 comme jeu de constantes dans un fichier Go, premier fichier du package `go/internal/harness` (module `go`, `go/go.mod` ; nom du fichier fixé par designman ; les programmes du harnais sont en Go, décision structurante de l'épique du 2026-11-28), plus un test qui lit les numéros du fichier et les compare aux constantes. Le hook de B7 valide un motif d'après ces constantes.

## Acceptance Criteria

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

## Documentation updates

- change la liste des packages dans `go/go.archi.md` : ajouter `internal/harness` (`go/internal/harness/stopmotive.go`) — why: nouveau package du module `go`, les sept numéros de motif d'arrêt, `IsValid` et `Parse`
- change le diagramme de dépendances de `go/go.archi.md` : ajouter `internal/harness`, sans flèche entrante ni sortante — why: aucun package n'en dépend avant B6 et B7
- create la section `### library API of package internal/harness` dans `go/go.archi.md` — why: `StopMotive`, `IsValid` et `Parse` sont l'API que le hook de B7 et le fichier d'état de B6 appelleront

## Dependencies

- Dep 1: harness-baseline (B1) : la mesure peut corriger un exemple ou un libellé, jamais le nombre de motifs. Lot bloqué selon l'épique.
- Dep 2: aucune : OQ-HARNESS-6 et OQ-HARNESS-7 sont repliées dans l'épique (Décisions du 2026-11-28), AC-STOPLIST-6 les applique.

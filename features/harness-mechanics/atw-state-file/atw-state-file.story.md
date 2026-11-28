---
lastUpdate: '2026-11-28'
feature: atw-state-file
infix: ATWSTATEFILE
status: SUBMITTED
statusDate: '2026-11-28'
commit: '3d2483d'
---

# Story : Le fichier d'état du harnais ATW


## Story

En tant que Nicolas, je veux que `boss atw <batch>` écrive un fichier d'état que le Boss relit à chaque étape et que les hooks lisent, afin que le mode, le batch, la livraison, les budgets et le motif d'arrêt vivent hors de la conversation et survivent aux longues sessions.

## Contexte & objectif

Le fichier d'état `.harness-state.json` rend le mode d'ATW lisible par du code : les hooks, les contrôles et les budgets des stories suivantes le lisent. Le schéma porte déjà les réglages de l'action 10 ; le préréglage (`atw`, `pmf`) n'est qu'une étiquette que les hooks ne lisent jamais.

## Livré

### Requirements

- R-ATWSTATEFILE-01 : The state lives in `.harness-state.json` at the root given by `git rev-parse --show-toplevel`, one file per worktree.
- R-ATWSTATEFILE-02 : The file carries `version`, `presets`, `batch`, `settings`, `delivery`, `budgets`, `counters`, `stop` and `finished`, in that order, two-space indented.
- R-ATWSTATEFILE-03 : The `atw` and `pmf` presets write the same fields and differ only by their values; `presets` is a label no reader of the library decides on.
- R-ATWSTATEFILE-04 : Default budgets are 5 fix rounds, 3 hook relaunches and 15 minutes; counters start at 0, `stop` at null, `finished` at false.
- R-ATWSTATEFILE-05 : A field missing from a file of version 1 or lower takes its default; `version`, `presets` and `batch` are required.
- R-ATWSTATEFILE-06 : An unknown field, a version above 1, a value outside its closed set, a negative or non-integer budget or counter, a motive outside 1 to 7 or an empty detail is refused with a `FieldError` naming the field.
- R-ATWSTATEFILE-07 : `delivery` is written with `branch: ""` and `merge: "none"` by every preset of this story.
- R-ATWSTATEFILE-21 : `Launch` without a file or with `reset` writes a fresh state; with another batch it writes a fresh state and returns the old batch.
- R-ATWSTATEFILE-22 : `Launch` on the same batch keeps the counters and clears the stop and the end marker.
- R-ATWSTATEFILE-23 : `Launch` on the same batch with a spent counter records stop motive 7 with a detail naming the spent counters and `--reset`, and returns `ErrBudgetExhausted`.
- R-ATWSTATEFILE-24 : `Stop` validates motive and detail before writing; a refusal leaves the file byte-identical. A new stop replaces the previous one.
- R-ATWSTATEFILE-25 : `Finish` sets `finished`; `Enforced` is false on a finished state and on a state whose `stopRight` is `free`.
- R-ATWSTATEFILE-26 : `Bump` increments a counter below its budget and returns the remaining count; at the budget it returns `ErrBudgetExhausted` and writes nothing.
- R-ATWSTATEFILE-27 : `Read` returns `ErrAbsent` when the file does not exist and never for an invalid file; `Read` writes nothing.
- R-ATWSTATEFILE-41 : Every write is a locked read-modify-write: exclusive lock file, temporary file in the same directory, sync, rename over the target.
- R-ATWSTATEFILE-42 : An interrupted write leaves the previous file valid.
- R-ATWSTATEFILE-43 : A writer finding the lock retries for 2 s, removes a lock older than 10 s, then fails with `ErrLocked` naming the lock path; no write is lost between two concurrent writers.
- R-ATWSTATEFILE-44 : `Launch` appends `/.harness-state.json*` to the exclude file of `git rev-parse --git-path info/exclude` when the line is absent, and touches neither `.gitignore` nor the index.
- R-ATWSTATEFILE-45 : Outside a git repository, `Open` returns `ErrNotRepository`.
- R-ATWSTATEFILE-46 : `internal/harness` uses the standard library only and imports no other package of the repository.
- R-ATWSTATEFILE-61 : `rb-compound harness` offers `write`, `stop`, `finish`, `read` and `bump hookRelaunches` with the arguments, stdout lines and exit codes of §Boundaries.
- R-ATWSTATEFILE-62 : `read` maps `ErrAbsent` and `ErrNotRepository` to exit 3 and an invalid file to exit 1; the other commands map `ErrNotRepository` to 2, `ErrAbsent` to 3, a write failure or `ErrLocked` to 4.
- R-ATWSTATEFILE-63 : Each error is one stderr line starting with `rb-compound harness: ` and naming the faulty field or flag.
- R-ATWSTATEFILE-64 : The five executables are rebuilt and committed with the sources.
- R-ATWSTATEFILE-81 : `boss atw <target>` runs `harness write --preset atw --batch <batch>` before its first phase, and stops on exit 1 with the stderr line as detail.
- R-ATWSTATEFILE-82 : The Boss runs `harness read` at the start of each phase and after each sub-agent returns, and takes presets, batch, budgets, counters and stop from it, not from the conversation.
- R-ATWSTATEFILE-83 : The Boss records each stop with `harness stop` before ending its turn, and the normal end of the run with `harness finish`.
- R-ATWSTATEFILE-84 : The `allowed-tools` line of `boss-method` carries the `Bash` and `PowerShell` patterns of `rb-compound harness`.

### Acceptance Criteria

- AC-ATWSTATEFILE-1 : Given un worktree sans fichier d'état, When Nicolas lance `boss atw <batch>`, Then un fichier JSON existe à la racine du worktree avec le préréglage, le batch, la livraison, les réglages, les budgets par défaut (5 tours de correction, 3 relances, 15 minutes sans avancée), des compteurs à zéro et aucun arrêt, et git l'ignore
- AC-ATWSTATEFILE-2 : Given une session longue dont le contexte est compacté, When le Boss reprend une étape, Then il retrouve préréglage, batch, budgets, compteurs et arrêt en relisant le seul fichier, sans question à Nicolas
- AC-ATWSTATEFILE-3 : Given un fichier d'état, When le Boss inscrit un arrêt avec un motif de 1 à 7 et un détail, Then l'arrêt est lu tel quel par tout lecteur ; Given un motif hors de 1 à 7 ou un détail vide, Then la commande échoue, nomme le champ fautif et le fichier reste inchangé
- AC-ATWSTATEFILE-4 : Given un fichier écrit par `boss atw`, When on compare avec celui d'un préréglage pmf, Then les deux portent les mêmes champs et ne diffèrent que par les valeurs : passer d'un mode à l'autre ne demande aucune migration ; Given un état dont le droit de s'arrêter est libre, When le Boss termine son tour, Then aucun hook ne le bloque, quelle que soit son étiquette, car les hooks lisent les réglages et jamais l'étiquette
- AC-ATWSTATEFILE-5 : Given un fichier d'état existant, When Nicolas relance `boss atw` sur le même batch, Then le Boss reprend avec ses compteurs et n'efface que l'arrêt traité ; seul `--reset` remet tout à zéro, et un autre batch écrit un état neuf en nommant l'ancien batch ; Given un arrêt de motif 7 et des budgets épuisés, When Nicolas relance sans `--reset`, Then le Boss s'arrête aussitôt avec un détail qui nomme `--reset`
- AC-ATWSTATEFILE-6 : Given les cas limites, When ils sont rejoués, Then fichier absent : lecteurs informés « absent », jamais une erreur, les hooks ne font rien ; fichier illisible ou hors schéma : erreur qui nomme le champ, jamais traité comme absent ; fichier d'une version plus ancienne : le champ manquant prend sa valeur par défaut, rien n'est refusé ; écriture interrompue : l'ancien fichier reste valide ; deux écrivains simultanés (le Boss et un hook) : aucune écriture perdue, sinon une erreur claire après une courte reprise ; deux worktrees : deux fichiers distincts ; budget ou compteur négatif ou non entier : refusé
- AC-ATWSTATEFILE-7 : Given un run terminé normalement (batch livré), When le Boss lance `harness finish`, Then le fichier porte une marque de fin, plus aucun hook ne repousse une session ordinaire de ce worktree au travail, et un nouveau `write` efface la marque ; Given 3 relances autorisées, When un hook lance `harness bump hookRelaunches` trois fois, Then chaque appel compte et indique les relances restantes, et le quatrième sort en budget épuisé, le compteur restant à 3

## Boundaries

Zoom : packages du plugin. Les noms de commandes, de champs et les codes de sortie 2 (hors dépôt git) et 4 (échec d'écriture) sont fixés par designman, sur la convention de `frontmatter` et `bulker`.

```
  Arrow = depends on, from client code to the API it uses.

  skill `boss-method`          package `hooks`  [modified later:
  [modified: atw-state-file]    hooks.json, atw-stop-hook]
      │                              │
      │ CLI                          │ CLI (`rb-compound hook`)
      ↓                              ↓
  module `go`  cmd/rb-compound [modified: atw-state-file]
                    │
                    ↓
              internal/cli
                    │ library
                    ↓
              internal/harness [modified: atw-state-file]
```

### CLI API of module `go` — modified

Client code: skill `boss-method` ; les hooks et les contrôles des stories suivantes appellent directement la bibliothèque.

```
rb-compound harness write --preset atw|pmf --batch <Bn> [--reset]
                                          exit 0 state written
rb-compound harness stop --motive 1..7 --detail "<text>"
                                          exit 0 stop recorded, 1 refused (field named)
rb-compound harness finish                exit 0 end marker set
rb-compound harness read                  exit 0 prints JSON, 3 absent, 1 invalid
rb-compound harness bump hookRelaunches   exit 0 counted, 1 budget exhausted
```

### library API of package `internal/harness` — modified

Client code: `cmd/rb-compound`, plus le hook `Stop` et les contrôles (stories suivantes).

```ts
// existing: StopMotive, IsValid, Parse, Ruling, ReadRegister
type Stop = { motive: StopMotive; detail: string }        // motive 1..7
type Budgets = { fixRounds: number; hookRelaunches: number; minutes: number }
type Counters = { fixRounds: number; hookRelaunches: number }
type Delivery = { branch: string; merge: string; tidy: boolean }

type HarnessState = {
  version: number
  presets: string[]       // "atw", "pmf" : étiquettes, pas des modes exclusifs
  batch: string
  delivery: Delivery
  budgets: Budgets        // allowances
  counters: Counters      // spent values
  stop: Stop | null
  finished: boolean       // end marker
  // … settings (action 10)
}

interface StateStore {
  read(root: string): HarnessState                 // ErrAbsent when no file, error naming the field when invalid
  write(root: string, state: HarnessState): void   // atomic, validated
  stop(root: string, stop: Stop): void
  finish(root: string): void
  bump(root: string, counter: string): number      // remaining, ErrBudgetExhausted
}
```

Direction : `cmd/rb-compound` et plus tard `internal/hook` dépendent de `internal/harness` ; `internal/harness` ne dépend de rien d'autre du dépôt. La racine du worktree vient de `git rev-parse --show-toplevel` (le `cwd` de l'entrée standard pour un hook) ; hors dépôt git, `write` échoue en nommant l'erreur et `read` répond « absent ». Dans un worktree lié, l'entrée d'exclusion appartient au répertoire commun : le nom est ignoré dans tous les worktrees du dépôt, il est réservé au harnais.

## Décisions

- 2026-11-28 — AC-ATWSTATEFILE-2 est un comportement de prompt : le code (`read` renvoie tout l'état) est testé, le comportement du Boss après compaction se vérifie par un replay. Why: aucun test unitaire ne l'atteint.
- 2026-11-28 — Les programmes du harnais sont en Go (`rb-compound harness`, `go/internal/harness`), pas en `node harness/state.mjs`. Why: décision de `harness` du même jour.

## Documentation updates

- créé `go/internal/harness/README.md` : schéma du fichier d'état, commandes, codes de sortie
- changé `go/README.md` §Sources : la sous-commande `harness` et le package `internal/harness`
- changé `skills/boss-method/SKILL.md` : `boss atw` écrit l'état, le relit, le clôt par `finish` ; `allowed-tools` reçoit les motifs de `harness`
- change `README.md` §Hook — why: le fichier d'état est la condition d'activité de chaque hook du harnais, à écrire quand atw-stop-hook livre

## Dependencies

- Dep 1: goal-trial (B5) : lifted, le hook `command` est retenu
- Dep 2: stop-list (B2) : lifted, les constantes `StopMotive` sont réutilisées
- Dep 3: Gap-HARNESS-1 (épique) : le champ `delivery` ne s'active que sur une livraison explicite ; le push reste hors de cette story
- Dep 4: les stories sœurs nomment encore `node harness/state.mjs` ; elles suivent la sous-commande Go à leur prochaine mise à jour

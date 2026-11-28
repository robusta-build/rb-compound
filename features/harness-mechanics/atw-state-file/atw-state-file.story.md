---
lastUpdate: '2026-11-28'
feature: atw-state-file
infix: ATWSTATEFILE
status: ACTIVE
---
# Story : Le fichier d'état du harnais ATW


## Story

En tant que Nicolas, je veux que `boss atw <batch>` écrive un fichier d'état que le Boss relit à chaque étape et que les hooks lisent, afin que le mode, le batch, la livraison, les budgets et le motif d'arrêt vivent hors de la conversation et survivent aux longues sessions.

## Contexte & objectif

Aujourd'hui ATW est un paragraphe de `skills/boss-method/SKILL.md` : sur une longue session, la règle générale « les RLOQ sont pour l'humain » gagne. Le fichier d'état est la pièce 1 de l'action 3 du plan : il rend le mode lisible par du code. Les hooks `Stop` et `SubagentStop` (atw-stop-hook), les contrôles (reintegration-check, boundaries-gate, merge-gate) et les budgets (fixman-budgets) lisent tous ce fichier ; la story est donc seule dans son lot.

Le schéma porte déjà les réglages de l'action 10 (qui répond aux RLOQ, droit de s'arrêter, branche de travail, pull request, rangement des commits, revue) pour que modes-presets n'impose aucune migration. PMF implique ATW (OQ-HARNESS-4 dans `features/harness/harness.epic.md`, décision de Nicolas du 2026-11-28) : le préréglage pmf écrit les valeurs d'autonomie d'ATW (`rloqAnswer: boss`, `stopRight: stop-list`) et ses propres valeurs de livraison, avec `presets ["atw","pmf"]`. Le fichier ne porte pas un « mode » unique mais des réglages séparés ; le nom du préréglage n'est qu'une étiquette, que les hooks ne lisent jamais.

## Part code, part prompt

- Code (cette story) : la sous-commande `rb-compound harness` et le package Go `go/internal/harness` (les programmes du harnais sont en Go, décision de `harness` du 2026-11-28). Le fichier `.harness-state.json` à la racine du worktree, un champ `version`, les valeurs par défaut des champs absents d'un ancien fichier, la validation (motif 1 à 7 par les constantes `StopMotive` déjà présentes, budgets et compteurs entiers positifs, champs obligatoires), l'écriture atomique (fichier temporaire, `fsync`, renommage), un fichier de verrou à création exclusive autour de chaque lecture-modification-écriture, l'ignorance par git via `.git/info/exclude` (le nom y est ajouté une seule fois par `write`, sans toucher au `.gitignore` versionné ni créer de commit), la reconstruction des cinq binaires.
- Prompt (cette story) : `boss atw <batch>` appelle `harness write` au lancement ; le Boss relit le fichier à chaque étape, inscrit son arrêt par `harness stop` et la fin normale du run par `harness finish` ; la consigne tient en quelques lignes de `skills/boss-method/SKILL.md`, dont la ligne `allowed-tools`.
- Hors story : les hooks qui lisent le fichier (atw-stop-hook), la commande `attempt` et la règle d'épuisement (fixman-budgets), la liste des sept motifs (stop-list), la livraison (harness-delivery), le catalogue de préréglages (harness-tuning).

## Acceptance Criteria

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

## Documentation updates

- create `go/internal/harness/README.md` — why: le schéma du fichier d'état, les commandes `rb-compound harness`, les codes de sortie, la consigne de ne mettre aucun secret dans `detail`, lus par les stories suivantes
- change `go/README.md` §Sources — why: la sous-commande `harness` et le package `internal/harness` rejoignent la liste des sous-commandes et des packages
- change `README.md` §Hook — why: le fichier d'état est la condition d'activité de chaque hook du harnais
- change `skills/boss-method/SKILL.md` — why: `boss atw` écrit l'état, le Boss le relit à chaque étape et le clôt par `finish` ; la ligne `allowed-tools` reçoit les deux motifs de `harness`

## Dependencies

- Dep 1: goal-trial (B5) : son compte rendu retient le hook `command` ; les hooks lisent donc le fichier par le binaire du plugin, sans `/goal` ni Node.
- Dep 2: stop-list (B2) : les motifs 1 à 7 validés ici sont les constantes `StopMotive` déjà présentes dans `internal/harness`, sans seconde copie.
- Dep 3: Gap-HARNESS-1 (épique) : le champ `delivery` ne s'active que sur une livraison explicite de `boss atw`, d'après sa Proposition ; le push de la branche de feature reste hors de cette story.
- Dep 4: les stories sœurs (atw-stop-hook, fixman-budgets et deux autres) nomment encore `node harness/state.mjs` ; elles suivent la sous-commande Go à leur prochaine mise à jour.

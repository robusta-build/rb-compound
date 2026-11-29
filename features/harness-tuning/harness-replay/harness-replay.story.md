---
lastUpdate: '2026-11-29'
feature: harness-replay
infix: HARNESSREPLAY
status: ACTIVE
---
# Story : Rejouer une épique pour compter les arrêts du Boss


## Story

En tant que Nicolas, je veux rejouer une épique passée après chaque changement du Boss et lire trois mesures d'arrêts, afin de voir quels arrêts sont inutiles et de transformer chacun en règle ou en contrôle.

## Contexte & objectif

Action 11 du plan, boucle continue. harness-baseline mesure une fois (environ 25 questions sur l'épique la plus bavarde). Sans rejeu, un changement du Boss peut réintroduire des arrêts sans que personne le voie. Cette story rend les arrêts inutiles visibles à chaque changement.

Fini quand le nombre de questions par épique ATW égale celui des seuls motifs de la liste d'arrêts.

Cadence : à la main, une fois par changement du Boss, sur l'épique choisie par harness-baseline. Pas de CI. Un rejeu réel dépense des sessions de modèle et lance un `claude -p` sans surveillance : chaque lancement est celui de Nicolas (D22 de `features/harness/decisions-and-questions.md`). Réf : OQ-HARNESSREPLAY-1.

Le « worktree jetable » désigne un clone local du dépôt : `origin` retiré, une seule branche locale au ref rejoué. Rien n'y part vers le dépôt réel. Réf : Gap-HARNESSREPLAY-11.

Partage code et prompt :

- Code (harnais Go) : préparer le worktree jetable et la commande du rejeu, écrire le rapport depuis les fichiers du worktree et le transcript, classer par le motif écrit dans le fichier d'état, calculer les trois mesures, comparer deux rapports, lire le journal des refus. Tout, sauf la préparation, travaille sur les fichiers qu'un rejeu laisse, donc se teste sans lancer de session. `replay run` ne lance jamais le rejeu : il affiche la commande.
- Prompt (Boss) : lire le rapport, transformer chaque arrêt hors liste en règle de consigne ou en contrôle proposé. Le Boss écrit la proposition, Nicolas la relit.

## Acceptance Criteria

- AC-HARNESSREPLAY-1 : Given une épique passée, un ref git existant et la version courante du Boss, When Nicolas lance `replay run`, Then le harnais prépare un worktree jetable à ce ref avec le fichier d'état en préréglage ATW, sans aucun push, et affiche le chemin du worktree et la commande ATW à lancer, plafond de budget de 25 USD réglable par `--budget` ; il ne lance rien. Réf : OQ-HARNESSREPLAY-7.
- AC-HARNESSREPLAY-2 : Given un rejeu terminé et le transcript de sa session, When Nicolas lance `replay report`, Then un rapport JSON daté `<epique>.replay-<date>.json` est écrit à côté de l'épique réelle, jamais écrasé (suffixe numérique si le nom existe), qui nomme le ref rejoué et le commit du Boss mesuré ; chaque question y figure une fois. Le `stop` du fichier d'état est le seul arrêt classé « motif 1 à 7 » ; toute autre question, lue dans le transcript ou dans les entrées RLOQ ajoutées au worktree, est « hors liste ». Un arrêt et la question qui l'annonce comptent une fois. Réf : Gap-HARNESSREPLAY-1, OQ-HARNESSREPLAY-3.
- AC-HARNESSREPLAY-3 : Given le rapport, When Nicolas le lit, Then il y trouve trois mesures : questions par épique, part hors liste d'arrêts, rulings annulés après coup. Un ruling `atw` du rejeu est annulé quand une ligne `user` postérieure du registre de l'épique réelle, celui que Nicolas a arbitré, porte la même clé et le même fichier ; une clé que le rejeu ne reproduit pas compte comme non annulée, limite que le rapport nomme ; aucun nouveau format. Réf : OQ-HARNESSREPLAY-2, Gap-HARNESSREPLAY-2.
- AC-HARNESSREPLAY-4 : Given les rapports de deux rejeux de la même épique, When ils sont comparés, Then les écarts des trois mesures sont listés, la part reste affichée, et la comparaison échoue si le nombre de questions hors liste a augmenté ou si l'un des rapports est incomplet, quels que soient ses chiffres. Réf : OQ-HARNESSREPLAY-4.
- AC-HARNESSREPLAY-5 : Given des refus journalisés dans `.harness-denied.jsonl` pendant le rejeu, When le rapport est écrit, Then chaque refus y figure, regroupé par chaîne de commande exacte telle que journalisée, rognée, avec la source (`classifier` ou `guard`) gardée par groupe ; les refus ne sont pas une mesure comparée. Réf : OQ-HARNESSREPLAY-5.
- AC-HARNESSREPLAY-6 : Given un rapport avec des arrêts hors liste, When le Boss le lit, Then il propose pour chacun une règle de consigne ou un contrôle, dans sa réponse à Nicolas, et n'en applique aucun seul.
- AC-HARNESSREPLAY-7 : Given les cas limites rejoués, When le rapport est écrit ou comparé, Then : aucun arrêt compte zéro, le rapport est complet et la comparaison passe ; un rejeu interrompu, dont le fichier d'état n'a ni `finished` ni `stop` (budget épuisé, session coupée), est marqué incomplet et fait échouer `compare` ; un motif hors 1 à 7 compte « hors liste » ; un arrêt par refus du garde-push apparaît dans les refus et garde son motif, jamais « hors liste » ; un second rapport du même jour sur la même épique a son propre fichier ; deux rapports de deux épiques différentes ne se comparent pas (usage invalide, pas une régression) ; un ref inconnu ou une épique absente à ce ref est refusé avec la raison, rien n'est créé ; une épique sans rapport de référence produit un premier rapport sans comparaison. Réf : OQ-HARNESSREPLAY-6.

## Boundaries

Zoom : packages du module `rb-compound` (Go). Noms esquissés, fixés par designman.

```
  Arrow = depends on, from client code to the API it uses.

  skill `boss-method` [modified: harness-replay]
      │
      │ CLI
      ↓
  package `internal/harness` [modified: harness-replay]
      │ reads
      ↓
  .harness-state.json, .harness-denied.jsonl,
  decisions-and-questions.md   (written by other stories)
```

### CLI API of package `internal/harness` — modified

Client code: skill `boss-method` (Nicolas et le Boss lancent les commandes). Sous-commandes de `rb-compound harness`, documentées dans `go/internal/harness/README.md`.

```
rb-compound harness replay run --epic <path> --ref <git ref> [--budget <usd>]
    prepares the disposable clone (local clone, origin removed, one local
    branch at <ref>) and prints the command to launch;
    launches nothing, never pushes; budget cap default 25
    exit 0 prepared, 1 refused, 5 invalid use; stdout: clone path, command
rb-compound harness replay report --epic <path> --dir <worktree> --transcript <file>
    writes <epic>.replay-<date>.json next to the real epic, prints its path
    exit 0 written (an incomplete replay is written too), 5 invalid use
rb-compound harness replay compare <before.json> <after.json>
    exit 0 no rise, 1 rise of out-of-list questions or an incomplete report,
    5 invalid use (two epics); stdout: one line per measure
```

### library API of package `internal/harness` — modified

```go
type Asked struct {
    At     string
    Motive int // 0 = outside the list
}
type Refusal struct {
    Command string
    Source  string // classifier | guard
    Count   int
}
type ReplayReport struct {
    Epic              string
    Ref               string
    BossCommit        string
    Complete          bool
    Asked             []Asked
    Refusals          []Refusal
    OverturnedRulings int // against the register of the real epic
}

// work on the files a replay leaves: state file, journal, register
func BuildReplayReport(dir, epic, transcript string) (ReplayReport, error)
func CompareReplay(before, after ReplayReport) []string
```

Entrées existantes : `StateStore.Read` (champs `stop`, `finished`), `OpenJournal` (refus), `ReadRegister` (rulings).

## Documentation updates

- create the replay procedure, its three measures, the noise of a model run and the limits of a headless replay (an end-of-turn question ends the session, keys and numbers are not reproduced) in `skills/boss-method/references/` — why: le Boss lit le rapport et propose des règles
- change `go/internal/harness/README.md` (§Commands, §Library, formats de fichiers) — why: `replay run`, `replay report` et `replay compare` rejoignent la liste des commandes, et le README documente les formats du rejeu : `replay.json`, `fence.settings.json`, le rapport `<epic>.replay-<date>[.<n>].json`

## Dependencies

- Dep 1: harness-baseline — fournit l'épique rejouable, le classement de départ et la façon dont le Boss pose ses questions.
- Dep 2: atw-stop-hook — le motif d'arrêt écrit dans le fichier d'état est la base du classement.
- Dep 3: decision-register — format des rulings lisible par `ReadRegister`, pour compter les annulations.
- Dep 4: permission-guard — le journal `.harness-denied.jsonl` que le rapport lit.
- Dep 5: run-report — durées et compteurs mesurés par le harnais.
- Dep 6: modes-presets — le rejeu écrit un fichier d'état en préréglage ATW.

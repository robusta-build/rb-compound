# Story : Rejouer une épique pour compter les arrêts du Boss

**Dernière mise à jour :** 2026-11-28
**Feature :** harness-replay
**Infix :** HARNESSREPLAY
**Status :** ACTIVE

## Story

En tant que Nicolas, je veux rejouer une épique passée après chaque changement du Boss et lire trois mesures d'arrêts, afin de voir quels arrêts sont inutiles et de transformer chacun en règle ou en contrôle.

## Contexte & objectif

Action 11 du plan, boucle continue. harness-baseline mesure une fois (environ 25 questions sur l'épique la plus bavarde). Sans rejeu, un changement du Boss peut réintroduire des arrêts sans que personne le voie. Cette story rend les arrêts inutiles visibles à chaque changement.

Fini quand le nombre de questions par épique ATW égale celui des seuls motifs de la liste d'arrêts.

Partage code et prompt :

- Code (harnais) : lancer le rejeu dans un worktree jetable, compter, classer par le numéro de motif écrit dans le fichier d'état, calculer les trois mesures, comparer deux rapports, lire le journal des refus de `PermissionDenied`. Rien de cela ne passe par le jugement du Boss.
- Prompt (Boss) : lire le rapport, transformer chaque arrêt hors liste en règle de consigne ou en contrôle proposé. Le Boss écrit la proposition, Nicolas la relit.

## Acceptance Criteria

- AC-HARNESSREPLAY-1 : Given une épique passée et la version courante du Boss, When Nicolas lance le rejeu, Then l'épique est rejouée en ATW depuis son état d'origine dans un worktree jetable, sans aucun push, et un rapport est écrit.
- AC-HARNESSREPLAY-2 : Given un rejeu terminé, When le rapport est lu, Then chaque question ou arrêt du Boss y figure une fois, classé « motif 1 à 7 » d'après le fichier d'état ou « hors liste ».
- AC-HARNESSREPLAY-3 : Given le rapport, When Nicolas le lit, Then il y trouve trois mesures : questions par épique, part hors liste d'arrêts, rulings annulés après coup.
- AC-HARNESSREPLAY-4 : Given les rapports de deux rejeux, When ils sont comparés, Then les écarts des trois mesures sont listés et la comparaison échoue si les questions hors liste ont augmenté.
- AC-HARNESSREPLAY-5 : Given des refus journalisés par `PermissionDenied` pendant le rejeu, When le rapport est écrit, Then chaque refus y figure, regroupé par commande, dans la même boucle que les arrêts.
- AC-HARNESSREPLAY-6 : Given un rapport avec des arrêts hors liste, When le Boss le lit, Then il propose pour chacun une règle de consigne ou un contrôle, écrits pour relecture de Nicolas, et n'en applique aucun seul.
- AC-HARNESSREPLAY-7 : Given les cas limites rejoués, When le rapport est écrit, Then : aucun arrêt compte zéro et ne fait pas échouer ; un rejeu interrompu est marqué incomplet et jamais comparé ; un motif hors 1 à 7 compte « hors liste » ; un même arrêt n'est compté qu'une fois ; une épique sans rapport de référence produit un premier rapport sans comparaison.

## Boundaries

Zoom : packages du module `rb-compound`. Noms esquissés, fixés par designman.

```
  Arrow = depends on, from client code to the API it uses.

  package `boss-method` [modified: references]
      │
      │ CLI
      ↓
  package `harness` [new: harness-replay]
      │ reads
      ↓
  state file, PermissionDenied journal   (written by other stories)
```

### CLI API of package `harness` — new

Client code: `boss-method` (Nicolas et le Boss lancent les commandes).

```
node harness/replay.mjs run --epic <path> --ref <git ref>
    exit 0 report written, 1 replay failed; stdout: the report path
node harness/replay.mjs compare <before.json> <after.json>
    exit 0 no rise, 1 rise of out-of-list questions; stdout: one line per measure
```

### library API of package `harness` — new

```ts
type Asked = { at: string; motive: number | null }   // null = outside the list
type ReplayReport = {
  epic: string
  complete: boolean
  asked: Asked[]
  refusals: { command: string; count: number }[]
  overturnedRulings: number
}
```

## Open Questions & Gaps

- OQ-HARNESSREPLAY-1: Quel budget de modèle par rejeu, et le rejeu tourne-t-il à la main ou en CI ?
- Proposition: à la main, une fois par changement du Boss, sur l'épique choisie par harness-baseline.
- Rationale: un rejeu complet coûte des sessions de modèle ; seul Nicolas connaît le budget.
- Rloq: true
- Resolution:

- OQ-HARNESSREPLAY-2: Qu'est-ce qu'un ruling « annulé après coup » : remplacé par un ruling postérieur, ou défait par Nicolas ?
- Proposition: les deux, reconnus par une ligne du registre qui cite le ruling annulé.
- Rationale: la mesure doit se lire par regex dans le registre de decision-register, sans jugement.
- Rloq: true
- Resolution:

- OQ-HARNESSREPLAY-3: Où se range le rapport d'un rejeu ?
- Proposition: un fichier JSON par rejeu, daté, dans le dossier de l'épique.
- Rationale: Node le lit sans dépendance, et l'historique suit l'épique.
- Rloq: false
- Resolution: lgtm (storyman)

## Documentation updates

- create the replay procedure and its three measures in `skills/boss-method/references/` — why: le Boss lit le rapport et propose des règles
- change the package list in README (§Hook) — why: le package `harness/` gagne une commande

## Dependencies

- Dep 1: harness-baseline — fournit l'épique rejouable, le classement de départ et la façon dont le Boss pose ses questions.
- Dep 2: atw-stop-hook — le motif d'arrêt écrit dans le fichier d'état est la base du classement.
- Dep 3: decision-register — format des rulings lisible par regex, pour compter les annulations.
- Dep 4: permission-guard — le journal `PermissionDenied` que le rapport lit.
- Dep 5: run-report — durées et compteurs mesurés par le harnais.
- Dep 6: modes-presets — le rejeu écrit un fichier d'état en préréglage ATW.

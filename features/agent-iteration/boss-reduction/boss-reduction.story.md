---
lastUpdate: '2026-11-30'
feature: boss-reduction
infix: BOSSREDUCTION
status: SUBMITTED
statusDate: '2026-11-30'
commit: '2589ea8'
reintegration: '2026-11-30'
---
# Story : Réduire le Boss sous 7 574 mots, sans perdre une règle que le Go n'applique pas

## Story

En tant que Nicolas, je veux que `agents/boss.md` pèse moins que l'ancien agent (7 574 mots) en ne décrivant plus ce que le Go garantit déjà, afin d'avoir un Boss plus court à lire, à faire évoluer et à faire tenir dans le contexte d'un run.

## Contexte & objectif

Lot B5 de l'épique agent-iteration. `agents/boss.md` passe de 9 933 à 6 728 mots ; avec `references/boss/delivery.md` (774), le total est 7 502, sous 7 574. Ce que le Go garantit se réduit à l'appel de la commande ; Review, Delivery, Pull request et Merge gate ne se lisent qu'avec `deliver`.

## Livré

### Exigences

- R-BOSSREDUCTION-01 : The total `wc -w agents/boss.md references/boss/*.md` ends at most 7 544 (under 7 574 with a 30-word margin); cutting stops at the first count that reaches it.
- R-BOSSREDUCTION-02 : Cut order: audit doublons, then `Go` lines, then `en partie` lines, then text written after the audit (frontmatter `description`, headers, the `Design:` citation lines), then examples and rewordings (REJECT/ACCEPT, request syntax block, the two relevant-OQ examples, report format detail). Never a `prose seule` rule; nothing is added beyond R-BOSSREDUCTION-42, R-BOSSREDUCTION-61 and the `Paths:` extension.
- R-BOSSREDUCTION-03 : The ledger follows §Document `boss-reduction.report.md`: one line per audit line touched, one `hors audit` line per post-audit passage cut, one line per kept `prose seule` audit line with its words and its anchor phrase, the before (9 933 at 24bf058) and after totals.
- R-BOSSREDUCTION-04 : The ledger carries the two replay lines, epic and budget as placeholders, "après" naming the reduction commit; the implementing agent reports them as a hand-off to Nicolas. Nothing launches a replay.
- R-BOSSREDUCTION-05 : The common first line of the fourteen agents ("Search inside the project…") stays.
- R-BOSSREDUCTION-21 : A `Go` line reduces to the command call; an `en partie` line to the call plus the part the audit names as left in prose (the exit → motive mapping, the moment of the call, the relaunch caps). Exit codes, stdout grammar and field validation that the Go applies are not restated.
- R-BOSSREDUCTION-22 : What the Boss writes and the Go checks only later keeps one format line and the value names: the register template line, the origins `atw <key>`, `atw`, `user <key>`, `user`, the three cost levels, the three confidence values, the signature `lgtm (boss atw)[ : <option>]`.
- R-BOSSREDUCTION-23 : The nine doublons of audit §4 (S19, S37, S88, S132, S170, S171, T10, T12, LN3) are deleted; the winning wording stays once.
- R-BOSSREDUCTION-41 : `references/boss/delivery.md` holds the sections and rules listed in §library API of package `references`, headings unchanged; `agents/boss.md` keeps none of them.
- R-BOSSREDUCTION-42 : Once every story of the run is SUBMITTED and committed, the Boss reads `harness read`; `delivery.branch` set: it reads `delivery.md` with Read and follows it; otherwise it goes to Phase 8.
- R-BOSSREDUCTION-43 : Without `delivery.branch`, no `tidy run`, no review, no push, no gate (epic decision of 2026-11-30).
- R-BOSSREDUCTION-44 : The pmf sentence that sends pmf through Phase 7 bis and Delivery is removed; pmf's push rules stay in `agents/boss.md`.
- R-BOSSREDUCTION-45 : The `deliver` word of §Input still launches `harness write --preset atw --batch <batch> --deliver <expected branch>`; that line stays in `agents/boss.md`.
- R-BOSSREDUCTION-61 : One rule, in §ATW instructions §Sub-agent contract: every sub-agent of a run that wrote the state file ends its final message with the status block; a missing or invalid block reads BLOCKED.
- R-BOSSREDUCTION-62 : The "launch defect" sentence (T29) is deleted; no sentence ties `Status:` to `Mode: atw`. §Launching a sub-agent states `Mode: atw` as the decision protocol, for storyman, bsman, designman, tddman, fixman and reviewman.
- R-BOSSREDUCTION-63 : In an rloq run, no state file: a result without `Status:` is read as a normal-mode result, never BLOCKED.
- R-BOSSREDUCTION-81 : The invariants of §library API of package `agents` hold: three titles verbatim, seven motive lines, three level bullets, three confidence values.
- R-BOSSREDUCTION-82 : When the examples block of §Decision register goes, `TestReferenceExamplesReadAsRulings` (`go/internal/harness/register_test.go`) is adapted in the same commit: it reads the template line of the section, fills its placeholders once keyed (`atw OQ-DEMO-1`) and once keyless (`atw`), and `ReadRegister` returns two rulings and no problem. `TestReferenceLevelsMatchCostConstants` and `TestStopListFileMatchesConstants` stay as they are.
- R-BOSSREDUCTION-83 : `go test ./...` and the checker are green; `grep` finds no `boss prepare`, `boss roadmap`, `rb-compound:` or absolute home path in `agents/boss.md` and `references/boss/`.

### Critères d'acceptation

- AC-BOSSREDUCTION-1 : Given `agents/boss.md` réduit, When on compte `wc -w` de l'agent et des fichiers de `references/boss/` qu'il lit, Then le total est inférieur à 7 574 mots, et le rapport de run donne le chiffre avant (9 933 à 24bf058) et après.
- AC-BOSSREDUCTION-2 : Given une règle classée Go ou en partie par l'audit, When on la lit dans le Boss, Then elle se réduit à l'appel de la commande (plus la part restée en prose pour `en partie`), sauf une ligne de format et les noms de valeurs pour ce que le Boss écrit et que le Go valide après ; chaque doublon de l'audit est supprimé ; le rapport rattache chaque coupe à une ligne de l'audit (`<id> : mots avant -> après`), ou la nomme "hors audit" avec ses mots avant et après.
- AC-BOSSREDUCTION-3 : Given un run sans le mot `deliver`, When le Boss avance, Then il ne lit ni la revue, ni la livraison, ni la porte de merge, et ne lance pas `tidy run` ; avec `deliver`, il lit `references/boss/delivery.md` à l'entrée de la phase et l'ordre `tidy`, `forge`, revue, porte, `auto-merge` est inchangé.
- AC-BOSSREDUCTION-4 : Given la contradiction `Status:`, When on lit le Boss, Then une seule règle dit que tout sous-agent d'un run avec fichier d'état termine par `Status:` ; aucune phrase ne réserve la ligne aux agents lancés avec `Mode: atw` ; la ligne « défaut de lancement » est supprimée ; dans un run rloq, un résultat sans `Status:` se lit comme avant et ne vaut pas BLOCKED.
- AC-BOSSREDUCTION-5 : Given les rejeux avant et après, When Nicolas les lance et lit `rbc harness replay compare`, Then la part de questions hors liste ne monte pas et la comparaison sort 0 ; si la première comparaison sort 1 sur une seule hausse, il rejoue l'"après" une fois et la story se juge sur la seconde ; le rapport porte les deux commandes préparées, et la story n'est pas validée sur ce point tant que Nicolas n'a pas lancé les rejeux.
- AC-BOSSREDUCTION-6 : Given le dépôt après la réduction, When le checker tourne, Then il est vert : les tests Go qui lisent des sections de `agents/boss.md` (registre, exemples et niveaux, liste d'arrêt) lisent ce qui reste ; un test qui fige une prose retirée est adapté dans le même commit, jamais supprimé en silence.
- AC-BOSSREDUCTION-7 : Given les cas limites, When ils sont rejoués, Then aucune règle `prose seule` de l'audit n'a perdu son effet (le rapport donne, par ligne gardée, ses mots et la phrase d'ancrage qui porte l'effet) ; pmf, rloq et atw gardent leur flux ; les motifs d'arrêt 1 à 7 sont intacts ; un run sans ligne `Mode :` dans l'épique s'arrête sur le motif 7 ; `boss atw <epic> until design deliver` ne lit jamais le fichier de livraison, ni un run rloq avec `deliver` (pas de `harness write`), ni un run sans `delivery.branch` arrivé à la fin des stories (il passe à la phase 8) ; aucun mot ne réintroduit `boss prepare`, `boss roadmap`, `rb-compound:` ou un chemin absolu de home.

AC-BOSSREDUCTION-5 reste ouvert : Nicolas lance les deux rejeux du registre `boss-reduction.report.md` (avant 24bf058, après 2589ea8) et lit `rbc harness replay compare`.

## Boundaries

Deux blocs touchés ; le Go est lu, jamais modifié (hors adaptation d'un test, AC-6).

### library API of package `agents` — modified

Mode : modifiable-by-this-epic
Path : agents

```ts
type Agent = { name: "boss"; body: string }   // body + side files < 7574 words
```

### library API of package `references` — modified

Mode : modifiable-by-this-epic
Path : references

```ts
type SideFile = { agent: "boss"; path: string }   // references/boss/delivery.md, read with Read when delivery.branch is set
```

## Décisions

- 2026-11-30 — Le Go gagne sur `Status:` : une seule règle dans le Sous-agent contract, un bloc absent vaut BLOCKED avec fichier d'état ; en rloq, lecture comme avant. Why: le hook refuse déjà tout retour sans bloc.

## Documentation updates

- changé la lecture de la revue et de la livraison (avec `deliver` seulement) dans `README.md`
- `skills/compound-routine/SKILL.md` : aucune phrase à changer, aucune ne réserve `Status:` à `Mode: atw`

## Dépendances

- Dep 1: B4 livré (`rbc-prefix`, eaedeb0) — levée
- Dep 2: rejeux de Nicolas pour AC-BOSSREDUCTION-5 — ouverte

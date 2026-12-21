---
feature: merge-gate
infix: MERGEGATE
status: DONE
statusDate: '2026-12-20'
commit: '4a82a01'
branch: 'epic/agent-iteration-4'
---
# Story : Porte de merge exécutable avant la demande d'auto-merge

## Story

En tant que Nicolas, je veux une commande `rb-compound harness check gate` qui prouve les conditions de merge sur l'état rangé de la branche, afin que le Boss ne demande l'auto-merge qu'avec des pièces, jamais sur sa seule parole.

## Contexte & objectif

Épique harness, batch B11 : la porte assemble les pièces livrées (arbre rangé, verdict du relecteur, boundaries, registre de décisions) en une réponse oui, non ou attente. Elle lit et ne fusionne pas ; la demande d'auto-merge est forge-auto-merge (B12). Elle lit la CI par `gh` seulement, le lecteur GitLab arrive avec forge-auto-merge. Réf : D29

## Livré

### Requirements

- R-MERGEGATE-01: `CheckGate` evaluates ci, reviewer, boundaries and registry against the current HEAD on every call, all four, in that order, and keeps nothing between calls.
- R-MERGEGATE-02: The result is pass with no line, pending when the only line is `ci: pending`, fail otherwise; a failed condition beats a pending CI.
- R-MERGEGATE-03: The reviewer condition is `CheckVerdict`; it passes only on `VerdictPassed`; missing, stale and fail each fail it.
- R-MERGEGATE-04: The boundaries condition runs `CheckBoundaries` only when the epic carries a `Mode` line, the predicate shared with `CheckReport`; otherwise it prints nothing and does not count.
- R-MERGEGATE-05: The registry condition reads `decisions-and-questions.md` next to the epic; absent, it passes; it fails on every `Problem` and on every `atw` `touches-outside` ruling no later `user` ruling of the same key and file overrides, whatever its cost, naming each line.
- R-MERGEGATE-06: The gate writes nothing, pushes nothing, merges nothing: files, refs, index and the forge are unchanged after a call.
- R-MERGEGATE-07: With `Wait`, the gate evaluates again every 30 s while its lines are only `ci: pending` or only `ci: no run for`, up to `Wait`, and returns the last evaluation.
- R-MERGEGATE-21: `CIReader.Read(dir, branch)` returns the sha the forge ran the CI on and one job per check with its state pass, fail or pending; any error is an unreadable forge.
- R-MERGEGATE-22: The ci condition answers, first match: `unreadable` (detached HEAD, reader error), `stale` (CI head differs from HEAD), `no run for <sha>` (no job), `failed <job>[; …]`, `pending`, else pass.
- R-MERGEGATE-23: `GitHubCI` runs `gh pr view <branch> --json number,state,headRefOid,statusCheckRollup` without shell and without handling a token; a missing `gh`, a failing `gh`, a pull request not open and an undecodable output are errors.
- R-MERGEGATE-24: `GitHubCI` maps a check run or a status context to pass, fail or pending as the invariants say; an unknown value is fail.
- R-MERGEGATE-41: `check gate [--epic <path>] [--wait <seconds>]` exits 0 with an empty stdout, 1 or 2 with one `<check>: <reason>[ <detail>]` line per failed condition, 5 on invalid use with one stderr line.
- R-MERGEGATE-42: `harnessCommand` carries a `CIReader`; nil uses `GitHubCI{}`.
- R-MERGEGATE-81: In atw with `delivery.branch`, `boss-method` §Delivery runs `check gate --epic <epic> --wait 540` after Phase 7 bis, and maps exit 0, exit 2 and each exit 1 line as the skill block says.
- R-MERGEGATE-82: `stop-list.md` names the gate's lines under motives 3, 5 and 7.

### Acceptance Criteria

- AC-MERGEGATE-1 : Given la CI verte, un verdict `.harness-verdict.json` positif sur la tête, un contrôle des boundaries passé ou non lancé, et aucun ruling `touches-outside` d'origine `atw` au registre, When le Boss lance la porte, Then elle sort en succès et le Boss peut passer à la demande d'auto-merge
- AC-MERGEGATE-2 : Given une ou plusieurs conditions en échec, When la porte tourne, Then elle sort en échec avec une ligne par condition (CI, relecteur, boundaries, registre), toutes évaluées sans s'arrêter à la première, rien n'étant gardé d'une exécution à l'autre ; un échec l'emporte sur une CI en cours (code 1, avec la ligne `ci: pending`) ; la condition boundaries n'est évaluée que si l'épique porte une ligne `Mode :`, sinon elle est absente et ne bloque pas
- AC-MERGEGATE-3 : Given une CI verte ou un verdict obtenus sur un commit autre que la tête actuelle (correction ou rangement depuis, story rouverte après un verdict), When la porte tourne, Then la condition échoue (`ci: stale`, `reviewer: stale`) : une preuve périmée ne compte pas ; une tête poussée dont la CI n'est pas encore enregistrée échoue en `ci: no run for <sha>`
- AC-MERGEGATE-4 : Given un échec de CI ou de relecteur, When le Boss lit la ligne, Then seuls `ci: failed <job>` et `reviewer` ouvrent la boucle Fixman, avec une ligne `Mode :` à l'épique, dans le budget de fixman-budgets, puis il relance la porte sur la nouvelle tête après correction, rangement et push, et s'arrête sur le motif 7 budget épuisé ; `ci: stale` mène à `tidy push` puis à une relance ; la pause sur `ci: no run for` (et `ci: pending`) se fait dans un seul appel de la porte (`check gate --wait <secondes>`, relecture toutes les 30 s) ; un `ci: no run for` encore présent après un appel attendu s'arrête sur le motif 7 sans relance ; la sortie 2 est relancée au plus 3 fois, puis motif 7 ; `ci: unreadable` (forge illisible, pas de `gh`, pas de pull request) s'arrête sur le motif 7 sans Fixman ; sans ligne `Mode :`, il n'y a pas de boucle et il s'arrête sur le motif 7 avec les lignes d'échec. Réf : D8, D32, D33
- AC-MERGEGATE-5 : Given une épique portant une ligne `Mode :` et un échec du contrôle des boundaries, When le Boss lit la ligne, Then il s'arrête sur le motif 5 sans passer par Fixman ; sans ligne `Mode :`, le contrôle n'est pas lancé et ne bloque pas. Réf : D10
- AC-MERGEGATE-6 : Given un ruling `touches-outside` d'origine `atw` au registre, When la porte tourne, Then elle échoue en nommant la ligne, et le Boss s'arrête sur le motif 3, la ligne nommée dans le détail de l'arrêt : ce n'est pas une décision mais un arrêt ; un ruling de même coût d'origine `user` est l'arbitrage de cet arrêt et passe. Réf : D25, D27
- AC-MERGEGATE-7 : Given les cas limites, When ils sont rejoués, Then une CI encore en cours, tout le reste passant, sort en code 2 « en attente », distinct du code 1, le Boss attend et relance la porte sans ouvrir Fixman (Réf : D26) ; une ligne du registre au coût inconnu ou illisible fait échouer la porte, un registre absent la laisse passer ; un verdict ou une CI absents échouent, ils ne passent jamais par défaut ; la porte n'écrit rien, ne pousse rien et ne fusionne rien ; la porte n'est pas appelée sans livraison explicite (`deliver`) ; sous livraison sans pull request elle est appelée et s'arrête sur `ci: unreadable` (motif 7) jusqu'à ce que forge-auto-merge ouvre la pull request. Réf : D31

## Boundaries

Zoom : une commande du package `harness` du module `rb-compound` (Go, `go/internal/harness`) ; seule la sous-commande `check gate` est ajoutée aux commandes livrées. Noms livrés : `CheckGate`, `CIReader`, `GitHubCI` (package `internal/harness`), `harnessCommand` portant un `CIReader` (nil : `GitHubCI{}`).

### CLI API of package `harness` — modified

Client code : `skills/boss-method` (phase de livraison), Nicolas à la main. La porte lit sans écrire : forge (CI de la tête, avec son sha, via `gh`), `.harness-verdict.json` (`check verdict`), `check boundaries` quand l'épique porte une ligne `Mode :`, registre `decisions-and-questions.md` de l'épique.

```
rb-compound harness check gate [--epic <path>] [--wait <seconds>]
    exit 0 pass, 1 fail, 2 pending (CI running), 5 invalid use
    stdout on fail: one line per failed check, `<check>: <reason>`
    check in: ci | reviewer | boundaries | registry
    ci reasons: failed <job> | pending | no run for <sha> | stale | unreadable
```

## Décisions

- 2026-11-29 — La porte n'est appelée que sous livraison explicite (`deliver`) ; sous livraison, une CI absente reste un échec. Why: une preuve absente ne passe jamais par défaut. Réf : D28

## Documentation updates

- created la section `Merge gate` (entrée, codes de sortie, conditions) in `go/internal/harness/README.md`
- changed la phase de livraison in `skills/boss-method/SKILL.md` §Merge gate
- changed le motif 3 in `skills/boss-method/references/stop-list.md`

## Dependencies

- Dep 1: merge-review (B9) — lifted
- Dep 2: branch-tidy (B10) — lifted
- Dep 3: boundaries-gate et fixman-budgets — lifted
- Dep 4: decision-register (B2) — lifted

---
lastUpdate: '2026-11-29'
feature: merge-gate
infix: MERGEGATE
status: ACTIVE
---
# Story : Porte de merge exécutable avant la demande d'auto-merge


## Story

En tant que Nicolas, je veux une commande `rb-compound harness check gate` qui prouve les conditions de merge sur l'état rangé de la branche, afin que le Boss ne demande l'auto-merge qu'avec des pièces, jamais sur sa seule parole.

## Contexte & objectif

Épique harness, batch B11, action 9 étape 6 du plan. Les pièces sont livrées, chacune dans sa story : arbre rangé et livraison explicite (branch-tidy), verdicts du relecteur (merge-review), contrôle des boundaries (boundaries-gate), registre de décisions (decision-register). Cette story les assemble en une seule porte qui répond oui, non ou attente, et branche l'échec sur la boucle Fixman de fixman-budgets quand l'épique l'ouvre.

La porte ne fusionne pas et ne demande pas l'auto-merge : elle lit, elle répond. La demande d'auto-merge est forge-auto-merge (B12). Cible de forge : GitHub avec auto-merge, GitLab 17.7 ou plus (Gap-HARNESS-3, décidé). La porte lit la CI par GitHub (`gh`) seulement ; le lecteur GitLab arrive avec forge-auto-merge. Réf : D29

Le Boss n'appelle la porte que sous livraison explicite (`deliver`) ; sans elle la porte n'est pas lancée, et sous livraison une CI absente reste un échec. Réf : D28

## Ce qui est code, ce qui est prompt

- Code, `go/internal/harness` : lecture de la CI sur le commit de tête (lecteur de CI remplaçable, GitHub par `gh`) avec le sha sur lequel elle a tourné, du verdict `.harness-verdict.json` (`check verdict`), du contrôle des boundaries (`check boundaries`), du registre (`harness.ReadRegister`) ; code de sortie ; une ligne par condition en échec. Le Boss ne juge aucune de ces conditions.
- Prompt, phase de livraison de `skills/boss-method/` : lancer la porte après `tidy run`, `tidy push` et la revue, lire les lignes d'échec, ouvrir la boucle Fixman ou s'arrêter, relancer la porte après chaque correction.

## Acceptance Criteria

- AC-MERGEGATE-1 : Given la CI verte, un verdict `.harness-verdict.json` positif sur la tête, un contrôle des boundaries passé ou non lancé, et aucun ruling `touches-outside` d'origine `atw` au registre, When le Boss lance la porte, Then elle sort en succès et le Boss peut passer à la demande d'auto-merge
- AC-MERGEGATE-2 : Given une ou plusieurs conditions en échec, When la porte tourne, Then elle sort en échec avec une ligne par condition (CI, relecteur, boundaries, registre), toutes évaluées sans s'arrêter à la première, rien n'étant gardé d'une exécution à l'autre ; un échec l'emporte sur une CI en cours (code 1, avec la ligne `ci: pending`) ; la condition boundaries n'est évaluée que si l'épique porte une ligne `Mode :`, sinon elle est absente et ne bloque pas
- AC-MERGEGATE-3 : Given une CI verte ou un verdict obtenus sur un commit autre que la tête actuelle (correction ou rangement depuis, story rouverte après un verdict), When la porte tourne, Then la condition échoue (`ci: stale`, `reviewer: stale`) : une preuve périmée ne compte pas ; une tête poussée dont la CI n'est pas encore enregistrée échoue en `ci: no run for <sha>`
- AC-MERGEGATE-4 : Given un échec de CI ou de relecteur, When le Boss lit la ligne, Then seuls `ci: failed <job>` et `reviewer` ouvrent la boucle Fixman, avec une ligne `Mode :` à l'épique, dans le budget de fixman-budgets, puis il relance la porte sur la nouvelle tête après correction, rangement et push, et s'arrête sur le motif 7 budget épuisé ; `ci: stale` mène à `tidy push` puis à une relance ; la pause sur `ci: no run for` (et `ci: pending`) se fait dans un seul appel de la porte (`check gate --wait <secondes>`, relecture toutes les 30 s) ; un `ci: no run for` encore présent après un appel attendu s'arrête sur le motif 7 sans relance ; la sortie 2 est relancée au plus 3 fois, puis motif 7 ; `ci: unreadable` (forge illisible, pas de `gh`, pas de pull request) s'arrête sur le motif 7 sans Fixman ; sans ligne `Mode :`, il n'y a pas de boucle et il s'arrête sur le motif 7 avec les lignes d'échec. Réf : D8, D32, D33
- AC-MERGEGATE-5 : Given une épique portant une ligne `Mode :` et un échec du contrôle des boundaries, When le Boss lit la ligne, Then il s'arrête sur le motif 5 sans passer par Fixman ; sans ligne `Mode :`, le contrôle n'est pas lancé et ne bloque pas. Réf : D10
- AC-MERGEGATE-6 : Given un ruling `touches-outside` d'origine `atw` au registre, When la porte tourne, Then elle échoue en nommant la ligne, et le Boss s'arrête sur le motif 3, la ligne nommée dans le détail de l'arrêt : ce n'est pas une décision mais un arrêt ; un ruling de même coût d'origine `user` est l'arbitrage de cet arrêt et passe. Réf : D25, D27
- AC-MERGEGATE-7 : Given les cas limites, When ils sont rejoués, Then une CI encore en cours, tout le reste passant, sort en code 2 « en attente », distinct du code 1, le Boss attend et relance la porte sans ouvrir Fixman (Réf : D26) ; une ligne du registre au coût inconnu ou illisible fait échouer la porte, un registre absent la laisse passer ; un verdict ou une CI absents échouent, ils ne passent jamais par défaut ; la porte n'écrit rien, ne pousse rien et ne fusionne rien ; la porte n'est pas appelée sans livraison explicite (`deliver`) ; sous livraison sans pull request elle est appelée et s'arrête sur `ci: unreadable` (motif 7) jusqu'à ce que forge-auto-merge ouvre la pull request. Réf : D31

## Boundaries

Zoom : une commande du package `harness` du module `rb-compound` (Go, `go/internal/harness`) ; seule la sous-commande `check gate` est ajoutée aux commandes livrées. Noms esquissés, fixés par designman.

### CLI API of package `harness` — modified

Client code : `skills/boss-method` (phase de livraison), Nicolas à la main. La porte lit sans écrire : forge (CI de la tête, avec son sha, via `gh`), `.harness-verdict.json` (`check verdict`), `check boundaries` quand l'épique porte une ligne `Mode :`, registre `decisions-and-questions.md` de l'épique.

```
rb-compound harness check gate [--epic <path>] [--wait <seconds>]
    exit 0 pass, 1 fail, 2 pending (CI running), 5 invalid use
    stdout on fail: one line per failed check, `<check>: <reason>`
    check in: ci | reviewer | boundaries | registry
    ci reasons: failed <job> | pending | no run for <sha> | stale | unreadable
```

## Documentation updates

- create la section `check gate` (entrée, codes de sortie, conditions) in `go/internal/harness/README.md` — why: la commande est aussi appelée à la main, hors Boss
- change la phase de livraison in `skills/boss-method/SKILL.md` §delivery — why: la porte suit `tidy push` et la revue, et précède la demande d'auto-merge
- change le motif 3 in `skills/boss-method/references/stop-list.md` — why: il nomme le ruling `touches-outside` de la porte

## Dependencies

- Dep 1: merge-review (B9, SUBMITTED) : `check report`, `verdict write`, `check verdict`, fichier `.harness-verdict.json` estampillé du sha de tête
- Dep 2: branch-tidy (B10, SUBMITTED) : `check tree`, `tidy run|push`, livraison explicite `deliver` ; la CI et la porte tournent sur l'état rangé
- Dep 3: boundaries-gate (harness-mechanics, livré) et fixman-budgets (B8) : `check boundaries`, lancé seulement avec une ligne `Mode :` (D38 de harness-mechanics) ; boucle et budgets de correction
- Dep 4: decision-register (B2, livré) : format `skills/boss-method/references/decision-register.md`, lu par `harness.ReadRegister`

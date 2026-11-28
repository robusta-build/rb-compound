# Story : Porte de merge exécutable avant la demande d'auto-merge

**Dernière mise à jour :** 2026-11-28
**Feature :** merge-gate
**Infix :** MERGEGATE
**Status :** ACTIVE

## Story

En tant que Nicolas, je veux une commande `node harness/check.mjs gate` qui prouve les quatre conditions de merge sur l'état rangé de la branche, afin que le Boss ne demande l'auto-merge qu'avec des pièces, jamais sur sa seule parole.

## Contexte & objectif

Épique harness, batch B11, action 9 étape 6 du plan. Les pièces existent déjà, chacune dans sa story : CI et arbre rangé (branch-tidy), verdicts du relecteur (merge-review), contrôle des boundaries (boundaries-gate), registre de décisions (decision-register). Cette story les assemble en une seule porte qui répond oui ou non, et branche l'échec sur la boucle Fixman de fixman-budgets.

La porte ne fusionne pas et ne demande pas l'auto-merge : elle lit, elle répond. La demande d'auto-merge est forge-auto-merge (B12).

## Ce qui est code, ce qui est prompt

- Code, `harness/` : lecture de la CI sur le commit de tête, des deux verdicts du relecteur, du résultat de boundaries-gate et du registre ; code de sortie ; une ligne par condition en échec. Le Boss ne juge aucune de ces conditions.
- Prompt, phase de livraison de `skills/boss-method/` : lancer la porte après le rangement et le push, lire les lignes d'échec, ouvrir la boucle Fixman ou s'arrêter, relancer la porte après chaque correction.

## Acceptance Criteria

- AC-MERGEGATE-1 : Given la CI verte, les verdicts de conformité et de qualité positifs, le contrôle des boundaries passé et aucun ruling « touche l'extérieur » au registre, When le Boss lance la porte, Then elle sort en succès et le Boss peut passer à la demande d'auto-merge
- AC-MERGEGATE-2 : Given une ou plusieurs conditions en échec, When la porte tourne, Then elle sort en échec avec une ligne par condition (CI, relecteur, boundaries, registre), toutes évaluées sans s'arrêter à la première
- AC-MERGEGATE-3 : Given une CI verte ou un verdict obtenus sur un commit autre que la tête actuelle (correction ou rangement depuis), When la porte tourne, Then la condition échoue : une preuve périmée ne compte pas
- AC-MERGEGATE-4 : Given un échec de CI ou de relecteur, When le Boss lit la ligne, Then il ouvre la boucle Fixman dans le budget de fixman-budgets, et après correction, rangement et push, il relance la porte sur la nouvelle tête ; budget épuisé, il s'arrête sur le motif 7
- AC-MERGEGATE-5 : Given un échec du contrôle des boundaries, When le Boss lit la ligne, Then il s'arrête sur le motif 5 sans passer par Fixman (règle de boundaries-gate)
- AC-MERGEGATE-6 : Given un ruling « touche l'extérieur » au registre, When la porte tourne, Then elle échoue en nommant le ruling, et le Boss s'arrête : ce n'est pas une décision mais un arrêt
- AC-MERGEGATE-7 : Given les cas limites, When ils sont rejoués, Then une ligne du registre au coût inconnu ou illisible fait échouer la porte ; un verdict ou une CI absents échouent, ils ne passent jamais par défaut ; la porte n'écrit rien, ne pousse rien et ne fusionne rien ; en PMF, sans pull request, elle n'est pas appelée

## Boundaries

Zoom : une commande du package `harness`, `check.mjs` existant par boundaries-gate et branch-tidy ; seul le sous-commande `gate` est ajouté. Noms esquissés, fixés par designman.

### CLI API of package `harness` — modified

Client code : `skills/boss-method` (phase de livraison). La porte lit sans écrire : forge (CI de la tête), verdicts de merge-review, `check.mjs boundaries`, registre `decisions-and-questions.md` de l'épique.

```
node harness/check.mjs gate --epic <epic> --head <sha>
    exit 0 pass, 1 fail
    stdout on fail: one line per failed check, `<check>: <reason>`
    check in: ci | reviewer | boundaries | registry
```

## Open Questions & Gaps

- Gap-MERGEGATE-1: L'épique renvoie tout échec de la porte à la boucle Fixman, mais un ruling « touche l'extérieur » est un arrêt, sans numéro de motif : lequel ?
- Proposition: arrêt motif 3 (effet de bord hors du worktree non délégué), le ruling nommé dans le détail de l'arrêt.
- Rationale: un ruling qui touche l'extérieur sort du périmètre de l'épique ; Fixman ne le corrige pas, et le motif 5 est déjà pris par les boundaries.
- Rloq: true
- Resolution:

- OQ-MERGEGATE-2: Une CI encore en cours doit-elle sortir avec un code distinct de l'échec, pour que le Boss attende au lieu d'ouvrir Fixman ?
- Proposition: oui, code 2 « en attente », distinct du code 1 ; seul le code 1 ouvre Fixman.
- Rationale: le Boss lit ce code ; sans lui, une CI lente déclenche des corrections inutiles qui brûlent le budget.
- Rloq: true
- Resolution:

## Documentation updates

- create la section `gate` (entrée, sorties, quatre conditions) in `harness/README.md` — why: la commande est aussi appelée à la main, hors Boss
- change la phase de livraison in `skills/boss-method/SKILL.md` §delivery — why: la porte précède la demande d'auto-merge

## Dependencies

- Dep 1: merge-review (B9) : verdicts du relecteur, leur forme et leur lien avec le commit de tête
- Dep 2: branch-tidy (B10) : la CI et la porte tournent sur l'état rangé
- Dep 3: boundaries-gate et fixman-budgets (B8) : contrôle des boundaries, boucle et budgets de correction
- Dep 4: decision-register (B2) : format du registre lisible par regex
- Dep 5: Gap-HARNESS-3 de l'épique : la lecture de la CI suit la forge cible, GitHub par défaut

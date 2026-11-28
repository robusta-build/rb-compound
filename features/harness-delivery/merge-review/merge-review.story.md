# Story : Relecteur indépendant avant la porte de merge

**Dernière mise à jour :** 2026-11-28
**Feature :** merge-review
**Infix :** MERGEREVIEW
**Status :** ACTIVE

## Story

En tant que Nicolas, je veux qu'un relecteur indépendant juge chaque épique sur ses pièces brutes avant la porte de merge, afin qu'aucune épique n'arrive dans develop sur la seule parole de son auteur.

## Contexte & objectif

Epic `harness`, batch B9, action 8 du plan. Le Boss et ses sous-agents écrivent le code, les tests et leur propre rapport. Sans relecteur, la fin de l'épique repose sur ce que l'auteur déclare.

Deux étages. Le premier vérifie ce qui se prouve : le rapport correspond au diff, les critères d'acceptance sont cochés, les boundaries tiennent. Le second est une revue adversariale de toute la branche, en contexte neuf, sur le modèle le plus capable. Le relecteur lit la story, le diff et les tests, jamais le récit de l'auteur ; le rapport factuel lui sert d'index, pas de preuve.

Répartition de l'épique. Harnais (code) : comparaison rapport-diff, contrôle des boundaries (appel de `boundaries-gate`), écriture et lecture du verdict. Agents (prompt) : jugement de la conformité aux critères et de la qualité du code.

## Livrable du relecteur

- Étage 1, mécanique : un contrôle de code compare les fichiers et commandes du rapport au diff réel ; un modèle économique vérifie, critère par critère, qu'un test ou une pièce couvre chaque AC de chaque story.
- Étage 2, adversarial : un relecteur en contexte neuf, sans l'historique du Boss, lit le diff de toute la branche contre les stories et leurs AC.
- Deux verdicts, rendus séparément : conformité (la story est-elle faite ?) et qualité (le code est-il sain ?). Chacun porte `pass` ou `fail` et la liste des écarts, un par ligne, avec la pièce qui le prouve.

## Acceptance Criteria

- AC-MERGEREVIEW-1 : Given une épique dont le travail est terminé, When la revue se lance, Then le relecteur ne reçoit que les stories, le diff et les résultats de tests, et aucun récit de l'auteur ; le rapport factuel n'est donné que comme index.
- AC-MERGEREVIEW-2 : Given un rapport qui déclare un fichier modifié absent du diff, ou un fichier du diff absent du rapport, When l'étage mécanique tourne, Then il échoue et nomme chaque écart, sans appel au modèle le plus capable.
- AC-MERGEREVIEW-3 : Given une story dont un critère d'acceptance n'est couvert par aucun test ni aucune pièce, When l'étage mécanique tourne, Then il échoue en nommant le critère.
- AC-MERGEREVIEW-4 : Given un diff qui touche un module non déclaré, When l'étage mécanique tourne, Then il échoue par le contrôle de `boundaries-gate`, sans que le relecteur en juge.
- AC-MERGEREVIEW-5 : Given l'étage mécanique passé, When l'étage adversarial tourne, Then il lit toute la branche en contexte neuf sur le modèle le plus capable et rend deux verdicts distincts, conformité et qualité.
- AC-MERGEREVIEW-6 : Given un verdict en échec, When le Boss le lit, Then les écarts repartent vers la boucle Fixman de `fixman-budgets` ; le Boss ne contourne ni n'efface le verdict, et ne s'arrête que sur le motif 7 si le budget est épuisé.
- AC-MERGEREVIEW-7 : Given les cas limites, When ils sont rejoués, Then un rapport absent échoue l'étage 1 ; une épique sans diff est refusée comme revue vide ; un correctif après verdict impose une nouvelle revue complète ; un verdict `pass` sur une épique modifiée depuis est refusé comme périmé.

## Boundaries

Zoom : les packages du module `rb-compound`. Les noms sont des esquisses, fixés par designman.

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: the packages of the plugin. Nothing points into an app, no loop.

  package `boss-method` [modified: merge-review]
      │                        │
      │ CLI                    │ library
      ↓                        ↓
  package `harness`       package `agents`
  [modified: merge-review] [new: reviewer agent, OQ-HARNESS-14]
```

### CLI API of package `harness` — modified

Client code : `boss-method`, qui lance la commande avant la porte de merge.

```
node harness/check.mjs report <epic>      exit 0 pass, 1 fail; stdout: one line per mismatch
node harness/check.mjs verdict <epic>     exit 0 both verdicts pass and current, 1 otherwise
```

### library API of package `agents` — new

Le relecteur rend un verdict lu par le harnais, qui lui n'accepte aucun récit.

```ts
type Verdict = { kind: "conformity" | "quality"; result: "pass" | "fail"; gaps: Gap[] }
type Gap = { story: string; ac?: string; evidence: string }   // evidence: path or test

interface MergeReviewer {
  review(epic: string, headSha: string): Verdict[]   // two verdicts, never one
}
```

## Open Questions & Gaps

- OQ-MERGEREVIEW-1: Où le verdict du relecteur est-il écrit et sous quel format, puisque `merge-gate` le lira ?
- Proposition: un fichier JSON à côté de l'épique, portant le sha du dernier commit relu ; le verdict d'un autre sha est périmé.
- Rationale: format lu par un autre programme (`merge-gate`) ; le sha rend le verdict périmé dès qu'un commit s'ajoute.
- Rloq: true
- Resolution:

## Documentation updates

- change la phase de livraison, avant la porte de merge, dans `skills/boss-method/SKILL.md` — why: le Boss lance la revue et lit les verdicts
- create la méthode du relecteur dans `skills/` et son agent dans `agents/` (nom et forme : OQ-HARNESS-14) — why: contrat de rendu de deux verdicts
- change `README.md` (§Agents, §Harnais) — why: un nouvel agent et deux commandes de contrôle

## Dependencies

- Dep 1: `boundaries-gate` (B8), l'étage mécanique appelle son contrôle.
- Dep 2: `run-report` (B8), le rapport factuel que l'étage mécanique compare au diff.
- Dep 3: OQ-HARNESS-14 (nouvel agent ou prompt du Boss) fixe la forme du relecteur ; le corps de la story suit sa Proposition, un agent mince.
- Dep 4: OQ-HARNESS-8 fixe le modèle de l'étage 2 ; le corps suit sa Proposition, le modèle Claude le plus capable, sans autre fournisseur.

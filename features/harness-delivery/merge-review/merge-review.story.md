---
lastUpdate: '2026-11-29'
feature: merge-review
infix: MERGEREVIEW
status: ACTIVE
---
# Story : Relecteur indépendant avant la porte de merge


## Story

En tant que Nicolas, je veux qu'un relecteur indépendant juge chaque épique sur ses pièces brutes avant la porte de merge, afin qu'aucune épique n'arrive dans develop sur la seule parole de son auteur.

## Contexte & objectif

Epic `harness`, batch B9, action 8 du plan. Le Boss et ses sous-agents écrivent le code, les tests et leur propre rapport. Sans relecteur, la fin de l'épique repose sur ce que l'auteur déclare.

Deux étages. Le premier vérifie ce qui se prouve : le rapport correspond au diff, les critères d'acceptance sont cochés, les boundaries tiennent. Le second est une revue adversariale de toute la branche, en contexte neuf, par un agent lié au palier `high` de `compound.yaml`. Le relecteur lit la story, le diff et les tests, jamais le récit de l'auteur ; le rapport factuel lui sert d'index, pas de preuve.

Répartition de l'épique. Harnais (code) : comparaison rapport-diff, contrôle des boundaries (appel de `rb-compound harness check boundaries`, seulement si l'épique porte une ligne `Mode :`), écriture et lecture du verdict. Le verdict est un fichier JSON à la racine du worktree, jamais commité, à côté de `.harness-state.json` ; il porte le sha du head relu, et un autre sha le rend périmé. Réf : OQ-MERGEREVIEW-1

Agents (prompt) : jugement de la conformité aux critères et de la qualité du code.

## Livrable du relecteur

- Étage 1, mécanique : un contrôle de code compare les fichiers et commandes du rapport (`.harness-reports/<agent_id>.json`) au diff réel ; un modèle économique vérifie, critère par critère, qu'un test ou une pièce couvre chaque AC de chaque story.
- Étage 2, adversarial : un relecteur en contexte neuf, sans l'historique du Boss, lit le diff de toute la branche contre les stories et leurs AC.
- Deux verdicts, rendus séparément : conformité (la story est-elle faite ?) et qualité (le code est-il sain ?). Chacun porte `pass` ou `fail` et la liste des écarts, un par ligne, avec la pièce qui le prouve.

## Acceptance Criteria

- AC-MERGEREVIEW-1 : Given une épique dont le travail est terminé, When la revue se lance, Then le relecteur ne reçoit que les stories, le diff et les résultats de tests, et aucun récit de l'auteur ; le rapport factuel n'est donné que comme index.
- AC-MERGEREVIEW-2 : Given un rapport qui déclare un fichier modifié absent du diff, ou un fichier du diff absent du rapport, When l'étage mécanique tourne, Then il échoue et nomme chaque écart, sans appel à l'agent du palier `high`.
- AC-MERGEREVIEW-3 : Given une story dont un critère d'acceptance n'est couvert par aucun test ni aucune pièce, When l'étage mécanique tourne, Then il échoue en nommant le critère.
- AC-MERGEREVIEW-4 : Given une épique portant une ligne `Mode :` et un diff qui touche un module non déclaré, When l'étage mécanique tourne, Then il échoue par `rb-compound harness check boundaries`, sans que le relecteur en juge ; sans ligne `Mode :`, le contrôle n'est pas lancé et ne bloque pas.
- AC-MERGEREVIEW-5 : Given l'étage mécanique passé, When l'étage adversarial tourne, Then il lit toute la branche en contexte neuf, par un agent lié au palier `high` et sans modèle écrit en dur, et rend deux verdicts distincts, conformité et qualité.
- AC-MERGEREVIEW-6 : Given un verdict en échec, When le Boss le lit, Then les écarts repartent vers la boucle Fixman de `fixman-budgets` ; le Boss ne contourne ni n'efface le verdict, et ne s'arrête que sur le motif 7 si le budget est épuisé.
- AC-MERGEREVIEW-7 : Given les cas limites, When ils sont rejoués, Then un rapport absent échoue l'étage 1 ; une épique sans diff est refusée comme revue vide ; un correctif après verdict impose une nouvelle revue complète ; un verdict `pass` sur une épique modifiée depuis est refusé comme périmé.

## Boundaries

Zoom : les packages du module `rb-compound` (le harnais est en Go, `go/internal/harness`). Les noms sont des esquisses, fixés par designman.

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: the packages of the plugin. Nothing points into an app, no loop.

  package `boss-method` [modified: merge-review]
      │                        │
      │ CLI                    │ library
      ↓                        ↓
  package `harness`       package `agents`
  [modified: merge-review] [new: reviewer agent]
```

### CLI API of package `harness` — modified

Client code : `boss-method`, qui lance la commande avant la porte de merge. Le harnais est en Go (Réf : D3 de harness-mechanics).

```
rb-compound harness check report <epic>   exit 0 pass, 1 fail; stdout: one line per mismatch
rb-compound harness check verdict <epic>  exit 0 both verdicts pass and current, 1 otherwise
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

## Documentation updates

- change la phase de livraison, avant la porte de merge, dans `skills/boss-method/SKILL.md` — why: le Boss lance la revue et lit les verdicts
- create la méthode du relecteur dans `skills/` et son agent dans `agents/` (agent mince, méthode dans un skill) — why: contrat de rendu de deux verdicts
- change `README.md` (§Agents, §Harnais) — why: un nouvel agent et deux commandes de contrôle

## Dependencies

- Dep 1: `boundaries-gate` (B8), l'étage mécanique appelle `rb-compound harness check boundaries` quand l'épique porte une ligne `Mode :` ; le contrôle échoue sans `roadmap.yaml`.
- Dep 2: `run-report` (B8), les rapports `.harness-reports/<agent_id>.json` que l'étage mécanique compare au diff.
- Dep 3: un agent mince, sa méthode dans un skill, nommés selon la convention des agents. Réf : OQ-HARNESS-14
- Dep 4: l'agent est lié à un palier de modèle de `compound.yaml`, `high` pour le relecteur, jamais un modèle écrit en dur ; tant que `compound.yaml` n'existe pas, le palier se lit dans le `model:` du frontmatter de l'agent. Réf : OQ-HARNESS-8

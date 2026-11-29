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

Deux étages. Le premier vérifie ce qui se prouve, sans appel de modèle : le rapport correspond au diff, les critères d'acceptance sont cités, les boundaries tiennent. Le second est une revue adversariale de toute la branche, en contexte neuf, par un agent lié au palier `high` de `compound.yaml`. Le relecteur lit la story, le diff et les tests, jamais le récit de l'auteur ; le rapport factuel lui sert d'index, pas de preuve. L'absence de récit tient à la méthode et à la liste des entrées, pas à un mur technique.

Répartition de l'épique. Harnais (code) : comparaison rapport-diff, contrôle des boundaries (appel de `rb-compound harness check boundaries`, seulement si l'épique porte une ligne `Mode :`), écriture et lecture du verdict. Le harnais est le seul écrivain du verdict : le relecteur lui envoie ses deux verdicts, il pose le sha du head et valide la forme. Réf : Gap-MERGEREVIEW-1 (brainstorm)

Le verdict est le fichier JSON `.harness-verdict.json` à la racine du worktree, jamais commité, à côté de `.harness-state.json` ; il porte le sha du head relu, et un autre sha le rend périmé, même après un tri de branche qui garde le même arbre. Réf : OQ-MERGEREVIEW-1

Agents (prompt) : jugement de la conformité aux critères et de la qualité du code.

## Livrable du relecteur

- Étage 1, mécanique, sans modèle : un contrôle de code compare les fichiers des rapports courants (`.harness-reports/<agent_id>.json`, hors archivés) au diff réel ; les commandes du rapport ne sont pas comparées, elles restent un index pour le relecteur. Réf : OQ-MERGEREVIEW-5 (brainstorm)
- Base du diff : `git diff $(git merge-base develop HEAD)..HEAD`, changements commités seulement. Réf : OQ-MERGEREVIEW-3 (brainstorm)
- Fichiers du diff dispensés de rapport : `go/bin/` (binaires reconstruits), les fichiers propres du harnais et le `decisions-and-questions.md` de l'épique, que le Boss écrit seul. Tout autre fichier doit figurer dans un rapport. Réf : OQ-MERGEREVIEW-1 (brainstorm)
- Couverture des AC : le contrôle cherche `AC-<INFIX>-n` dans les fichiers de test et les rapports, pour chaque AC de chaque story. Qu'un test couvre vraiment le critère reste jugé par le verdict de conformité. Réf : OQ-MERGEREVIEW-2 (brainstorm)
- Étage 2, adversarial : un relecteur en contexte neuf, sans l'historique du Boss, lit le diff de toute la branche contre les stories et leurs AC.
- Deux verdicts, rendus séparément : conformité (la story est-elle faite ?) et qualité (le code est-il sain ?). Chacun porte `pass` ou `fail` et la liste des écarts, un par ligne, avec la pièce qui le prouve. Un `fail` sans écart, ou un fichier qui ne porte pas les deux verdicts, est invalide et vaut absence de verdict.
- Revue d'une story qui ne touche que de la documentation : comme les autres, sans exemption.

## Acceptance Criteria

- AC-MERGEREVIEW-1 : Given une épique dont le travail est terminé, When la revue se lance, Then le relecteur ne reçoit que les stories, le diff et les résultats de tests, et aucun récit de l'auteur ; le rapport factuel n'est donné que comme index.
- AC-MERGEREVIEW-2 : Given un rapport qui déclare un fichier modifié absent du diff, ou un fichier du diff absent des rapports hors liste de dispense, When l'étage mécanique tourne, Then il échoue et nomme chaque écart, sans appel à l'agent du palier `high`.
- AC-MERGEREVIEW-3 : Given une story dont un critère d'acceptance n'est cité dans aucun test ni aucun rapport, When l'étage mécanique tourne, Then il échoue en nommant le critère, sans appel de modèle.
- AC-MERGEREVIEW-4 : Given une épique portant une ligne `Mode :` et un diff qui touche un module non déclaré, When l'étage mécanique tourne, Then il échoue par `rb-compound harness check boundaries`, sans que le relecteur en juge, et l'échec se lit comme un échec de boundaries, y compris sans `roadmap.yaml` ; sans ligne `Mode :`, le contrôle n'est pas lancé et ne bloque pas.
- AC-MERGEREVIEW-5 : Given l'étage mécanique passé, When l'étage adversarial tourne, Then il lit toute la branche en contexte neuf, par un agent lié au palier `high` et sans modèle écrit en dur, et rend deux verdicts distincts, conformité et qualité.
- AC-MERGEREVIEW-6 : Given un verdict absent, périmé ou en échec, When le Boss lit `check verdict`, Then la première ligne dit lequel des trois ; absent ou périmé relance la revue, en échec (`check report` en échec, ou verdict `fail`) dépend de l'épique, hors lignes `boundaries:` : sans ligne `Mode :`, il n'y a pas de boucle de correctifs et le Boss s'arrête sur le motif 7 ; avec une ligne `Mode :`, les écarts entrent dans la boucle Fixman de `fixman-budgets`, et le Boss ne s'arrête sur le motif 7 que si le budget est épuisé ; les lignes `boundaries:` d'un `check report` en échec n'entrent jamais dans la boucle de correctifs et arrêtent le Boss sur le motif 5 (AC-MERGEREVIEW-4) ; dans tous les cas, le Boss ne contourne ni n'efface le verdict. Réf : D8, D10
- AC-MERGEREVIEW-7 : Given les cas limites, When ils sont rejoués, Then un rapport absent échoue l'étage 1 ; une épique sans diff est refusée comme revue vide ; un fichier rapporté puis annulé par un correctif n'est pas un écart ; une story sans AC est nommée comme écart de l'étage 1, sans AC inventé ; un correctif ou un nouveau head après verdict impose une nouvelle revue complète ; un verdict `pass` sur une épique modifiée depuis est refusé comme périmé ; un verdict invalide vaut absence de verdict.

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
      ↑                        │
      └── CLI: verdict write ──┘
```

### CLI API of package `harness` — modified

Client code : `boss-method`, qui lance les commandes avant la porte de merge, et l'agent relecteur, qui envoie ses verdicts. Le harnais est en Go (Réf : D3 de harness-mechanics).

```
rb-compound harness check report <epic>    exit 0 pass, 1 fail; stdout: one line per mismatch
rb-compound harness check verdict <epic>   exit 0 both verdicts pass and current, 1 otherwise;
                                           first stdout line: missing | stale | fail
rb-compound harness verdict write <epic>   [new] stdin: two verdicts; stamps the head sha,
                                           rejects an invalid shape
```

### library API of package `agents` — new

Le relecteur rend deux verdicts ; le harnais les écrit et les relit, lui n'accepte aucun récit.

```ts
type Verdict = { kind: "conformity" | "quality"; result: "pass" | "fail"; gaps: Gap[] }
type Gap = { story: string; ac?: string; evidence: string }   // evidence: path or test

interface MergeReviewer {
  review(epic: string, headSha: string): Verdict[]   // two verdicts, never one; a fail has a gap
}
```

## Documentation updates

- change la phase de livraison, avant la porte de merge, dans `skills/boss-method/SKILL.md` — why: le Boss lance `check report`, le relecteur, puis `check verdict`, et distingue absent, périmé et en échec
- create la méthode du relecteur dans `skills/` et son agent dans `agents/` (agent mince, méthode dans un skill) — why: contrat de rendu de deux verdicts
- change `README.md` (§Agents, §Harnais) — why: un nouvel agent, deux commandes de contrôle et `verdict write`
- change `go/internal/harness/README.md` — why: les commandes `check report`, `check verdict` et `verdict write`, et le fichier `.harness-verdict.json`
- change `go/internal/harness/harness.archi.md` — why: le package porte l'étage mécanique et l'écriture du verdict
- change `go/cmd/rb-compound/rb-compound.archi.md` — why: les nouvelles sous-commandes `check report`, `check verdict` et `verdict write`
- change `skills/boss-method/references/atw.md` (prompt du relecteur) — why: les entrées du relecteur et ses deux verdicts
- change `skills/boss-method/references/stop-list.md` (ligne du motif 7) — why: le motif 7 couvre aussi un échec de revue sans ligne `Mode :`, ou budget épuisé avec
- change `skills/fixman-method/references/fix-loop.md` (règle d'entrée dans la boucle) — why: un `check report` en échec et un verdict `fail` sont des bugs dans le périmètre de la boucle, hors lignes `boundaries:`

## Dependencies

- Dep 1: `boundaries-gate` (B8), l'étage mécanique appelle `rb-compound harness check boundaries` quand l'épique porte une ligne `Mode :` ; le contrôle échoue sans `roadmap.yaml`.
- Dep 2: `run-report` (B8), les rapports `.harness-reports/<agent_id>.json` que l'étage mécanique compare au diff.
- Dep 3: un agent mince, sa méthode dans un skill, nommés selon la convention des agents. Réf : OQ-HARNESS-14
- Dep 4: l'agent est lié à un palier de modèle de `compound.yaml`, `high` pour le relecteur, jamais un modèle écrit en dur ; tant que `compound.yaml` n'existe pas, le palier se lit dans le `model:` du frontmatter de l'agent. Réf : OQ-HARNESS-8
- Dep 5: `fixman-budgets`, la boucle Fixman où repartent les écarts (AC-MERGEREVIEW-6).

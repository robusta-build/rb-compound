# Story : Rapport factuel de chaque sous-agent, durées mesurées par le harnais

**Dernière mise à jour :** 2026-11-28
**Feature :** run-report
**Infix :** RUNREPORT
**Status :** ACTIVE

## Story

En tant que Nicolas, je veux que chaque sous-agent laisse un rapport factuel de son travail, dont le harnais mesure lui-même le début, la fin et la durée, afin que le relecteur et la porte de merge s'appuient sur des pièces et non sur le récit de l'auteur.

## Contexte & objectif

Action 8 du plan, partie rapport factuel, épique `harness-mechanics` (batch B8). Aujourd'hui un sous-agent rend un récit : rien ne dit quels fichiers il a touchés, quelles commandes il a lancées, ni combien de temps il a pris. Un agent n'a pas d'horloge fiable, il invente ses durées.

Partage jugement / exactitude. Les agents (prompt) écrivent la part déclarée : fichiers modifiés, commandes lancées, tests, rulings, statut. Le harnais (code) mesure le début, la fin et la durée par les hooks `SubagentStart` et `SubagentStop`, et refuse la fin d'un sous-agent dont le rapport manque ou est mal formé. Juger si le rapport dit vrai n'est pas ici : c'est `merge-review`, qui compare le rapport au diff.

## Acceptance Criteria

- AC-RUNREPORT-1 : Given une épique ATW en cours, When un sous-agent termine son travail, Then un rapport existe avec son agent, sa story, son statut parmi les quatre (`DONE`, `DONE_WITH_CONCERNS`, `NEEDS_CONTEXT`, `BLOCKED`), ses fichiers modifiés, ses commandes, ses tests et ses rulings.
- AC-RUNREPORT-2 : Given un sous-agent qui s'est lancé et terminé, When on lit son rapport, Then début, fin et durée y figurent, écrits par le harnais, et aucune valeur de temps n'a été fournie par l'agent.
- AC-RUNREPORT-3 : Given un sous-agent qui veut terminer sans rapport, ou avec un rapport illisible ou au statut hors des quatre, When le hook `SubagentStop` s'exécute, Then la fin est refusée et la raison redonne au sous-agent l'instruction d'écrire un rapport conforme.
- AC-RUNREPORT-4 : Given un refus répété, When le budget de relances du hook est épuisé, Then le sous-agent est laissé finir, l'absence de rapport est consignée dans l'état et visible du relecteur, et le hook ne boucle pas.
- AC-RUNREPORT-5 : Given aucun fichier d'état (session hors ATW, hors harnais), When un sous-agent démarre ou termine, Then les hooks ne font rien : ni rapport exigé, ni horodatage, ni refus.
- AC-RUNREPORT-6 : Given les cas limites, When ils sont rejoués, Then un sous-agent qui rend `BLOCKED` ou `NEEDS_CONTEXT` écrit quand même son rapport ; un sous-agent lancé en arrière-plan n'est pas jugé fini avant sa vraie fin ; deux sous-agents en parallèle sur la même story ont chacun leur rapport ; un sous-agent relancé après refus garde son début d'origine.

## Boundaries

Zoom : packages du module `rb-compound`. Esquisses, noms fixés par designman.

```
  Arrow = depends on, from client code to the API it uses.

  package `hooks` [modified: run-report]    package `boss-method`
      │                                     [modified: run-report]
      │ library                                  ▲
      ↓                                          │ prose
  package `harness` (state file, existing   `*-method` of the sub-agents
   by atw-state-file)                       [modified: run-report]
```

### CLI API of package `hooks` — modified

Événements `SubagentStart` et `SubagentStop` dans `hooks/hooks.json`, script `hooks/run-report.mjs`. Entrée JSON sur stdin ; sortie `{ "decision": "block", "reason": "…" }` pour refuser la fin, rien et exit 0 sinon, y compris sans fichier d'état.

### library API of skill `boss-method` — modified

Le contrat `RunReport` de l'épique (types `Status`, `Ruling`) est repris tel quel ; la story ajoute la part mesurée, écrite par le harnais seul.

```ts
type Measured = { start: string; end: string; seconds: number }

type RunReport = {
  agent: string; story: string; status: Status
  files: string[]; commands: string[]
  tests: { passed: number; failed: number }
  ruled: Ruling[]
  measured?: Measured   // absent tant que le hook de fin n'a pas écrit
}
```

## Open Questions & Gaps

- OQ-RUNREPORT-1: Où vit le rapport : dans le dossier de l'épique, versionné avec `decisions-and-questions.md`, ou dans le worktree, ignoré par git ?
- Proposition: dans le worktree, ignoré par git, un fichier par exécution de sous-agent.
- Rationale: un rapport décrit une exécution, pas une décision ; `merge-review` et `harness-replay` le lisent sur le worktree, sans alourdir l'historique.
- Rloq: true
- Resolution:

- OQ-RUNREPORT-2: Quel format de rapport : JSON ou YAML comme l'exemple du plan ?
- Proposition: JSON, comme le fichier d'état.
- Rationale: un script Node lit du JSON sans dépendance (OQ-HARNESS-11).
- Rloq: false
- Resolution: lgtm (storyman)

## Documentation updates

- create le format du rapport et la règle « durées mesurées, jamais déclarées » in `README.md` §Hook — why: le rapport est lu par des hooks et par merge-review
- change la fin de mission de chaque sous-agent in `skills/*-method/SKILL.md` — why: écrire le rapport avant de rendre la main

## Dependencies

- Dep 1: `atw-state-file` (B6) : fichier d'état, base de l'inactivité des hooks.
- Dep 2: `atw-stop-hook` (B7) : `hooks/hooks.json` et le budget de relances du hook.
- Dep 3: `atw-instructions` (B3) : les quatre statuts de sous-agent et leur transmission.
- Dep 4: consommé par `merge-review` (B9), qui juge le rapport contre le diff.

---
feature: run-trace
epic: agent-iteration-3
infix: RUNTRACE
status: ACTIVE
dependsOn: audit-journal
resolved: '2026-12-12'
---

# Story : la trace d'un run de `boss`, lisible sans relire les transcripts

## Story

En tant que Nicolas, je veux que le journal d'audit trace chaque sous-agent d'un run, les décisions des hooks et les sous-agents encore en cours, sous un identifiant de run commun, afin de débugger un run de `boss atw` sans relire 178 transcripts.

## Contexte & objectif

Le run `boss atw peluche` (10 et 11/12/2026, projet symetries) a lancé 178 sous-agents et bloqué deux stories sur des refus de hooks. Pour comprendre pourquoi, seuls les transcripts sont complets, et il faut des scripts pour les lire. `.harness-reports/` garde la durée et le statut mais ni le parent ni l'appel d'origine; `.harness-reports/.runs/` garde un compteur `refusals` sans raison; aucun journal ne dit quels sous-agents tournaient à la fin d'un tour.

Cette story étend le journal de la story `audit-journal`, sans le doubler: même dossier `rbc-audit/`, même clé d'activation de `rbc.yaml`, désactivé par défaut, même règle de vie privée, même clé JSON `project`. Elle ajoute des `kind` de ligne et remplit `run` et `agentId`, que `audit-journal` laisse libres. Les rapports `.harness-reports/` et la story `run-report` (features/harness-mechanics) ne bougent pas: elle y lit, le journal est le seul endroit écrit. Elle ne corrige aucun des problèmes du run (refus de `SubagentStop`, boucles d'attente): elle donne de quoi les voir.

Fait connu du run: un sous-agent repris garde son `agentId` et déclenche un nouveau `SubagentStart`; les rapports repris sont les `.N.json`, et 44 des 45 rapports manquants en venaient. Aucune trace réelle de la charge de `SubagentStop` n'existe, car `rbc hook` ne journalise jamais son entrée. De cette charge, la trace garde quatre champs: id, type et statut de l'agent, type d'agent des tâches de fond; jamais la commande, la description ni l'entrée entière, qui peuvent contenir des secrets.

## Ce que la trace couvre

- agent: début, fin, statut, durée, agent parent, appel d'origine; chaque reprise est une ligne de début de plus
- décision de hook: chaque blocage ou refus, avec son événement et sa raison; rapport refusé ou tardif compris
- sous-agents en cours: ceux encore actifs à un rapport ou à une fin de tour, ainsi que ce que `background_tasks` en contient
- shell: pour chaque appel, sa catégorie (tests, build, git, autre) et un SHA-1 de la commande, jamais son texte; durée, code de sortie (dont 143), passages en arrière-plan à 180 s, tâches de fond, processus laissés derrière un agent terminé
- tests: durée des runs de la catégorie tests et nombre d'agents actifs; charge machine (load average) notée à chaque événement sur Mac et Linux, rien sur Windows
- run: un identifiant commun créé par le harness au démarrage de `boss`, écrit dans `.harness-state.json`, les rapports écrits en fichier et le journal; rien dans le frontmatter des documents; vide hors `boss`

## Acceptance Criteria

- AC-RUNTRACE-1 : Given l'audit activé et un run de sous-agents, When un sous-agent démarre puis se termine, Then le journal porte pour lui un début et une fin avec statut, durée, `agentId`, agent parent et appel d'origine.
- AC-RUNTRACE-2 : Given l'audit activé, When un hook bloque ou refuse (fin de tour, rapport, statut), Then une ligne donne l'événement, le nom du garde et la raison, et un rapport refusé ou tardif y est distinguable.
- AC-RUNTRACE-3 : Given l'audit activé, When un rapport est exigé ou qu'un tour se termine, Then la ligne liste les sous-agents encore en cours, avec id, type et statut, et pour les tâches de fond leur type d'agent, sans commande ni description.
- AC-RUNTRACE-4 : Given l'audit activé, When une commande shell expire (143), passe en arrière-plan ou laisse un processus après la fin de son agent, Then une ligne le note, avec sa catégorie, le SHA-1 de la commande, sa durée et son code de sortie, sans jamais le texte de la commande.
- AC-RUNTRACE-5 : Given l'audit activé, When une suite de tests tourne, Then le journal donne sa catégorie `tests`, sa durée, le nombre d'agents actifs et, sur Mac et Linux, la charge machine; sur Windows, la charge est absente.
- AC-RUNTRACE-6 : Given un run de `boss`, When le harness, qui crée l'identifiant de run au démarrage de `boss`, écrit `.harness-state.json`, les rapports de ses agents et le journal, Then tous portent le même identifiant de run, et une ligne du journal se rapproche de son rapport par cet identifiant et l'`agentId`.
- AC-RUNTRACE-7 : Given les cas limites, When ils sont rejoués, Then audit inactif: aucune ligne ni fichier de plus ; agent repris: une ligne de début par reprise, même `agentId`; agent sans parent (lancé par la session principale): parent vide; charge de hook sans `background_tasks`: liste vide, aucun échec; échec d'écriture: la décision du hook et la session restent intactes; aucune ligne ne contient prompt, message de commit, texte de commande ni description de tâche; hors `boss`: identifiant de run vide.

## Boundaries

```likec4
specification {
  element module
  element external
  tag modified
}
model {
  claudeCode = external 'Claude Code (hooks)'
  boss = external 'rbc:boss'
  go = module 'go (rbc)' {
    #modified
    description 'run-trace'
  }
  claudeCode -> go 'CLI'
  boss -> go 'CLI'
}
```

- CLI API of module `go` (`rbc`) — modified

Client code: Claude Code, qui appelle `rbc hook`, et `rbc:boss`, au démarrage duquel le harness crée l'identifiant de run.

```
rbc hook   +kinds in rbc-audit/<AAAA-MM>.jsonl: agent (start|end), decision, running, shell, test
           run and agentId filled; same activation key and journal as audit-journal
```

Les noms de `kind`, de champs et de hooks sont arrêtés par designman. Les fichiers `.harness-state.json` et les rapports reçoivent la clé d'identifiant de run, ajoutée.

## Open Questions & Gaps

- OQ-RUNTRACE-4 : Le SHA-1 de la commande tient-il dans la règle de vie privée d'`audit-journal`, qui écrit « ni commande », ou cette règle doit-elle nommer l'empreinte ?
- Proposition: oui, l'empreinte est admise et la règle d'`audit-journal` la nomme; seul le texte de la commande reste exclu.
- Rationale: une empreinte permet de regrouper des appels identiques sans révéler le texte; la règle est partagée par les deux stories.
- Rloq: true
- Answer:

## Documentation updates

- change les nouveaux `kind`, `run` et `agentId` dans la section de l'audit de `README.md` — why: le journal ne dit plus seulement les actions et interruptions
- change la liste des événements et ce qu'ils journalisent in `hooks/README.md` — why: `SubagentStart`, `SubagentStop` et refus des gardes écrivent dans le journal
- change l'identifiant de run in la documentation de `.harness-state.json` et des rapports — why: clé ajoutée
- create le terme `run-trace` in `skills/compound-routine/references/ubiquitous-language.md` — why: terme nouveau

## Dependencies

- Dep 1: `audit-journal` — fournit le journal, sa clé d'activation, la règle de vie privée et les champs `run` et `agentId`

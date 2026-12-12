---
feature: project-config
epic: agent-iteration-3
infix: PROJECTCONFIG
status: SUBMITTED
statusDate: '2026-12-12'
commit: 'b971fe6'
resolved: '2026-12-12'
---

# Story : `rbc.yaml`, les niveaux des agents et les défauts du harnais par projet

## Story

En tant que Nicolas, je veux changer par projet le modèle et l'effort de chaque agent, et les défauts du harnais, dans un fichier `rbc.yaml` que l'exécutable Go lit et valide, afin que les agents suivent ma session principale tant que je ne dis rien, et que les niveaux et les défauts soient énoncés clairement.

## Context & goal

Le frontmatter des agents ne fixe plus aucun niveau (`model: inherit`, pas d'`effort`): un agent sans entrée dans `rbc.yaml` tourne sur le modèle et l'effort de l'agent principal. Les niveaux proposés vivent en commentaires du gabarit que `rbc config init` écrit, les défauts du harnais se résolvent flag, `rbc.yaml`, défaut intégré. Le harnais ne vérifie ni n'impose aucun niveau; le lanceur passe `model` et `effort` de la table injectée par le hook sur l'appel d'Agent.

## Delivered

### Requirements

- R-PROJECTCONFIG-01: `rbc.yaml` at the project root is the only file read; its sections are `agents`, `settings`, `delivery`, `budgets` and `replay`, all optional.
- R-PROJECTCONFIG-02: an `agents` entry maps a workflow agent, by bare name, to a model among `sonnet`, `opus`, `haiku`, `fable` and an effort among `low`, `medium`, `high`, `xhigh`, `max`, at least one of the two.
- R-PROJECTCONFIG-03: the harness keys accepted are `settings.rloqAnswer|stopRight|workBranch|pullRequest`, `delivery.merge|tidy`, `budgets.fixRounds|hookRelaunches|minutes` and `replay.budget`, with the values the state file accepts and a decimal > 0 for `replay.budget`.
- R-PROJECTCONFIG-04: a file is valid or rejected whole: an unknown key, a bad value, a duplicate key or a non-YAML file yields one error naming the key and the value, or saying the file is unreadable; an empty or comments-only file reads absent.
- R-PROJECTCONFIG-05: the workflow agents and their proposed levels live in one table of `internal/config`, kept equal to `agents/` by a test.
- R-PROJECTCONFIG-21: `rbc config check` exits 0, 1 or 5 as in §Boundaries.
- R-PROJECTCONFIG-22: `rbc config show` prints each agent field and harness key with its source, `session` without a value for an agent field `rbc.yaml` does not set.
- R-PROJECTCONFIG-23: `rbc config init` writes the template at the project root and refuses an existing `rbc.yaml`, writing nothing.
- R-PROJECTCONFIG-24: the template carries the proposed levels and the harness defaults as comments; uncommenting any subset of its value lines gives a file `config check` accepts.
- R-PROJECTCONFIG-41: `harness write` resolves each harness key as flag, then `rbc.yaml`, then built-in default, at every launch, resume included.
- R-PROJECTCONFIG-42: `harness write` on an invalid `rbc.yaml` exits 1 naming the key and the value, and writes neither state file, tag nor git exclusion.
- R-PROJECTCONFIG-43: `harness replay run` takes its budget from `--budget`, then `replay.budget`, then 25.
- R-PROJECTCONFIG-44: no command and no gate of the harness reads or checks the level an agent ran at.
- R-PROJECTCONFIG-61: `rbc hook` appends the levels table to the context of SessionStart and of every SubagentStart when `rbc.yaml` sets at least one agent, from the file as it is at that event.
- R-PROJECTCONFIG-62: on an invalid `rbc.yaml`, `rbc hook` injects no table and warns in `systemMessage`, the rest of its output unchanged.
- R-PROJECTCONFIG-63: `rbc hook` shows the welcome message at the first interactive startup after installation, once per `${CLAUDE_PLUGIN_DATA}`, never per project.
- R-PROJECTCONFIG-81: the frontmatter of every file of `agents/` carries `model: inherit` and no `effort` line.
- R-PROJECTCONFIG-82: `agents/boss.md` gains no line and no per-agent case; the launch rule lives in the routine (documentation plan of the story).

### Acceptance Criteria

- AC-PROJECTCONFIG-1 : Given le plugin installé, When on lit le README §Agents et le gabarit de `rbc.yaml`, Then le README énonce que chaque agent suit l'agent principal sauf entrée dans `rbc.yaml`, où vivent les niveaux proposés (commentaires du gabarit) et les défauts du harnais avec l'endroit où chacun vit; le gabarit, que `rbc config init` écrit à la racine du projet sans écraser un `rbc.yaml` existant, porte les niveaux proposés en commentaires.
- AC-PROJECTCONFIG-2 : Given un projet sans `rbc.yaml`, When les agents tournent, Then chacun tourne sur le modèle et l'effort de l'agent principal; les défauts du harnais ne changent pas; la première session après l'installation affiche un message de bienvenue unique (lien https://robusta.build/rbcompound, `rbc.yaml` optionnel pour configurer), repérée par un fichier témoin dans `${CLAUDE_PLUGIN_DATA}`, et aucune session suivante ne l'affiche, ni par démarrage ni par projet.
- AC-PROJECTCONFIG-3 : Given un `rbc.yaml` qui surcharge des agents (modèle, effort) et des valeurs du harnais (budgets, settings, delivery, budget du replay), When une commande Go le valide, Then elle sort en 0 si les agents sont connus, les modèles dans `sonnet`, `opus`, `haiku`, `fable`, les efforts dans `low`, `medium`, `high`, `xhigh`, `max` et les clés du harnais connues; Given une clé inconnue (dont un agent renommé ou supprimé), un modèle qui n'est pas un alias, une valeur invalide ou un fichier qui n'est pas du YAML, Then sortie non nulle qui nomme la clé et la valeur, ou dit que le fichier est illisible; un fichier vide vaut absent.
- AC-PROJECTCONFIG-4 : Given un `rbc.yaml` valide ou absent, When on demande les valeurs effectives, Then une commande Go les affiche, chaque valeur avec sa source (`rbc.yaml`, défaut du harnais, ou `session` pour un agent sans entrée, le nom `session` et non une valeur); chaque champ a sa propre source: un agent dont `rbc.yaml` ne fixe que le modèle a le modèle de `rbc.yaml` et l'effort `session`.
- AC-PROJECTCONFIG-5 : Given une valeur du harnais présente à la fois en flag de `harness write`, dans `rbc.yaml` et en défaut intégré, When le harnais l'écrit, Then le flag gagne, puis `rbc.yaml`, puis le défaut; Given un `rbc.yaml` invalide, Then `harness write` échoue en nommant la clé et la valeur, sans rien écrire.
- AC-PROJECTCONFIG-6 : Given un `rbc.yaml` qui surcharge au moins un agent, When une session ou un sous-agent démarre, Then le contexte injecté porte la table des agents surchargés avec leurs valeurs, dit pour les autres « modèle et effort de la session » sans valeur chiffrée, et la règle générale de la routine « passe `model` et `effort` de cette table sur l'appel d'Agent, et ceux de la session pour un agent sans entrée »; la table est celle du fichier courant à cet événement, même modifié en cours de session; sans surcharge, rien n'est injecté; avec un `rbc.yaml` invalide, rien n'est injecté et le hook avertit; `agents/boss.md` ne grossit pas et ne porte aucun cas par agent.
- AC-PROJECTCONFIG-7 : Given les cas limites, When ils sont rejoués, Then un agent absent de `rbc.yaml` suit l'agent principal; un `rbc.yaml` invalide n'est jamais appliqué à moitié; `rbc config init` sur un `rbc.yaml` existant n'écrit rien et sort non nul; un agent fixé sur un autre modèle que la session ne reçoit pas l'effort de la session, seulement celui de `rbc.yaml` s'il existe, sinon l'effort par défaut de son modèle; le message de bienvenue ne revient pas après une mise à jour du plugin tant que `${CLAUDE_PLUGIN_DATA}` survit; la variable `CLAUDE_CODE_EFFORT_LEVEL` l'emporte sur l'effort passé à l'appel et l'effort de session ne passe pas à un sous-agent d'un autre modèle; un agent sans entrée, lancé par un agent surchargé, reçoit de son lanceur le modèle et l'effort de la session, sauf si `rbc.yaml` fixe cet agent, auquel cas `rbc.yaml` l'emporte; `hookRelaunches` surchargé change aussi le budget de refus de reviewbot; aucune commande ni aucune porte du harnais ne vérifie le niveau sous lequel un agent a tourné.

## Boundaries

```likec4
specification {
  element module
  element external
  tag modified
}
model {
  launchers = external 'main session, boss, tddman, storyman'
  go = module 'go (rbc)' {
    #modified
  }
  launchers -> go 'CLI'
}
```

- CLI API of module `go` (`rbc`) — modified

Client code: les lanceurs, et l'utilisateur.

```
rbc config check [<project path>]    0 valid or absent rbc.yaml | 1 unknown key or bad value (names it) | 5 bad usage
rbc config show  [<project path>]    one line per agent and per harness key: value, source (rbc.yaml | default | session)
rbc config init [<project path>]    writes the commented template at the project root, refuses to overwrite an existing rbc.yaml
```

- `rbc hook` injecte la table effective des agents surchargés au SessionStart et au SubagentStart quand `rbc.yaml` surcharge un agent, avec le modèle et l'effort de la session pour les agents sans entrée.
- `rbc hook` affiche au SessionStart le message de bienvenue, une seule fois, selon un fichier témoin de `${CLAUDE_PLUGIN_DATA}`.
- `rbc harness write` résout chaque valeur dans l'ordre flag, `rbc.yaml`, défaut intégré; face à un `rbc.yaml` invalide, il échoue sans rien écrire.
- Le frontmatter de `agents/*.md` passe à `model: inherit`, sans ligne `effort`.

Le groupe `rbc config` accueillera d'autres sous-commandes plus tard (par exemple `rbc config update`). Le reste du plugin (agents, routine, README) est de la prose, sans API.

## Decisions

- 2026-12-11 — les surcharges vivent dans `rbc.yaml`, pas dans CLAUDE.md. Why: l'exécutable Go le lit et le valide, une instruction de CLAUDE.md n'est prouvée par rien. CLAUDE.md garde la prose (`## Document access`, `## Resolve policy`), `rbc.yaml` ne porte que des valeurs typées.
- 2026-12-11 — le lanceur transmet le modèle et l'effort de la session à un agent sans réglage propre, sauf si `rbc.yaml` fixe cet agent. Why: tient la promesse « sans entrée, l'agent suit la session » malgré l'héritage d'un sous-agent imbriqué.
- 2026-12-11 — le gabarit commenté est écrit par `rbc config init`, qui refuse d'écraser un `rbc.yaml`. Why: les niveaux proposés vivent à un seul endroit, le code, que `config check` et `config show` lisent aussi.
- 2026-12-11 — le message de bienvenue s'affiche une seule fois, à la première session après l'installation. Why: Claude Code n'a pas de hook d'installation; à chaque démarrage ce serait du bruit.
- 2026-12-11 — le harnais ne vérifie pas le niveau d'un agent et n'en impose aucun. Why: contrainte posée par Nicolas; le harnais ne gagne aucune contrainte sur les niveaux.
- 2026-12-12 — la table injectée nomme les agents surchargés avec leurs valeurs et dit « modèle et effort de la session » pour les autres, sans valeur chiffrée. Why: le Go ne lit ni modèle ni effort de session, une valeur devinée serait fausse. Réf : Gap-PROJECTCONFIG-1
- 2026-12-12 — la session principale nomme son propre alias de modèle et son effort dans le prompt d'un lanceur qu'elle démarre, quand la table des agents est présente; la règle est celle de la routine. Why: le Go ne lit pas la session, seule la session connaît ses valeurs. Réf : Gap-PROJECTCONFIG-1
- 2026-12-12 — `rbc.yaml` a une section `agents` (`<nom>: {model, effort}`), puis `settings`, `delivery`, `budgets` et `replay` aux noms de clés de `harness write`. Why: un seul vocabulaire.
- 2026-12-12 — `rbc harness write` échoue sur un `rbc.yaml` invalide, clé et valeur nommées, sans rien écrire; le hook n'injecte rien et avertit. Why: des défauts appliqués en silence cacheraient l'erreur.
- 2026-12-11 — le frontmatter des agents devient `model: inherit` sans `effort`; les niveaux proposés passent en commentaires du gabarit de `rbc.yaml`. Why: décision de Nicolas; sans entrée, un agent suit l'agent principal.

## Documentation updates

- changed la ligne des agents et un renvoi à `rbc.yaml` in `README.md`
- created le terme `rbc.yaml` in `skills/compound-routine/references/ubiquitous-language.md`
- changed la règle de lancement in `skills/compound-routine/SKILL.md`
- create le format de `rbc.yaml`, le gabarit commenté et les commandes in `go/cmd/rbc/rbc.archi.md` — why: nouvelle API CLI
- create le package de lecture et de validation de `rbc.yaml` (clés, alias, résolution des sources) in `go/internal/config/config.archi.md` — why: nouveau package
- change l'injection de la table des agents surchargés (SessionStart, SubagentStart), le message de bienvenue et son fichier témoin in `go/internal/hook/hook.archi.md` — why: nouveau comportement du hook
- change la résolution flag, `rbc.yaml`, défaut intégré de `harness write` et l'échec sur un `rbc.yaml` invalide in `go/internal/harness/harness.archi.md` — why: nouvel ordre de résolution des valeurs
- change `docs/agents.md` (ligne 11, anciens niveaux par agent) and `docs/boss.md` (ligne 197, budgets "set by hand", remis à zéro à chaque reprise) — why: périmés

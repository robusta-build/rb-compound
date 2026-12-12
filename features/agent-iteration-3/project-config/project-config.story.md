---
feature: project-config
epic: agent-iteration-3
infix: PROJECTCONFIG
status: ACTIVE
resolved: '2026-12-12'
---

# Story : `rbc.yaml`, les niveaux des agents et les défauts du harnais par projet

## Story

En tant que Nicolas, je veux changer par projet le modèle et l'effort de chaque agent, et les défauts du harnais, dans un fichier `rbc.yaml` que l'exécutable Go lit et valide, afin que les agents suivent ma session principale tant que je ne dis rien, et que les niveaux et les défauts soient énoncés clairement.

## Context & goal

Les niveaux des agents sont fixés par le frontmatter du plugin (README, §Agents) et les défauts du harnais par le code Go; un projet ne peut rien y changer. Un projet exigeant veut opus sur storyman, un projet sobre veut haiku sur checkbot, un autre veut 8 tours de fix au lieu de 5.

Décision (2026-12-11): le frontmatter des agents ne fixe plus aucun niveau, il porte `model: inherit` et aucune ligne `effort`. Un agent sans entrée dans `rbc.yaml` tourne sur le modèle et l'effort de l'agent principal. Les niveaux proposés (ceux d'hier) vivent en commentaires dans le gabarit de `rbc.yaml`; l'utilisateur décommente ce qu'il veut.

Exemple: la session principale tourne sur Opus 5.5 à l'effort xhigh, `rbc.yaml` fixe bsman sur `fable` à l'effort max. bsman tourne sur Fable max; tous les autres agents rbc tournent sur Opus 5.5 à xhigh.

Forme de `rbc.yaml`: une section `agents` (`<nom>: {model, effort}`), puis `settings`, `delivery`, `budgets` et `replay` qui reprennent les noms de clés de `harness write`; designman fixe le détail. Le hook relit le fichier à chaque événement, sans cache.

Les surcharges vont dans `rbc.yaml` à la racine du projet, pas dans CLAUDE.md, pour que `rbc` les lise et les valide. Claude peut éditer `rbc.yaml` quand il le faut. Contrainte posée: aucune nouvelle contrainte du harnais sur les niveaux; le harnais n'impose ni ne vérifie le modèle ou l'effort sous lequel tourne un agent; `rbc config show` donne les valeurs voulues, pas les valeurs appliquées.

Claude Code n'offre aucune clé de settings pour fixer le modèle ou l'effort d'un agent nommé, et un agent de projet ne peut pas masquer `rbc:<agent>`. Le seul levier par projet et par agent est le lanceur (session principale, boss, tddman, storyman) qui passe `model` et `effort` sur chaque appel d'Agent pour une entrée décommentée.

Faits de Claude Code:

- Le paramètre `model` de l'appel d'Agent n'accepte qu'un alias: `sonnet`, `opus`, `haiku`, `fable`. `fable` désigne le modèle Fable courant; une version ne se fixe pas par l'appel. Les valeurs de `rbc.yaml` sont des alias.
- Les valeurs d'effort permises à l'appel: `low`, `medium`, `high`, `xhigh`, `max`.
- Ordre du modèle: paramètre `model` de l'appel, frontmatter (`inherit` laisse passer), variable `CLAUDE_CODE_SUBAGENT_MODEL`, modèle du parent. Effort: variable `CLAUDE_CODE_EFFORT_LEVEL`, paramètre `effort` de l'appel, effort de session.
- L'effort de session s'applique à un sous-agent du même modèle, pas à un sous-agent d'un autre modèle.
- Un sous-agent imbriqué hérite du sous-agent qui le lance, pas de l'agent principal.

## Niveaux proposés et défauts du harnais

Niveaux proposés, en commentaires du gabarit de `rbc.yaml` (les anciens niveaux du frontmatter):

- opus, effort high: boss, designman, reviewbot
- haiku, effort low: docman
- sonnet, effort medium: les dix autres

Harnais (`defaults()` dans `go/internal/harness/state.go`, sauf mention):

- settings: `rloqAnswer` boss, `stopRight` stop-list, `workBranch` feature, `pullRequest` true; `harness write --preset atw` les change
- delivery: `branch` vide, `merge` none, `tidy` true
- budgets: `fixRounds` 5, `hookRelaunches` 3 (aussi le budget de refus de reviewbot), `minutes` 15
- budget du replay: 25.0 (`go/internal/harness/replay.go`)

Le harnais ne fixe aucun niveau d'agent: aucun code Go ne lit `model` ni `effort`. Le seul `--model` est celui de `harness attempt`, qui refuse un second essai de fix sur le même modèle sans changement.

## Acceptance Criteria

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

Le groupe `rbc config` accueillera d'autres sous-commandes plus tard (par exemple `rbc config update`). Les noms `config check`, `config show` et `config init` sont proposés, designman les arrête. Le reste du plugin (agents, routine, README) est de la prose, sans API.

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

- change la ligne des agents (suivent l'agent principal sauf entrée dans `rbc.yaml`, niveaux proposés dans le gabarit, défauts du harnais et où ils vivent) et un renvoi à `rbc.yaml` in `README.md` §Agents — why: les défauts sont énoncés clairement et changeables
- create le terme `rbc.yaml` in `skills/compound-routine/references/ubiquitous-language.md` — why: terme nouveau
- change la règle de lancement (passer `model` et `effort` de la table effective sur l'appel d'Agent; la session principale nomme son propre alias et son effort dans le prompt d'un lanceur qu'elle démarre quand la table est présente) in `skills/compound-routine/SKILL.md` — why: règle générale unique qui évite un cas par agent dans `agents/boss.md`
- create le format de `rbc.yaml`, le gabarit commenté et les commandes in `go/cmd/rbc/rbc.archi.md` — why: nouvelle API CLI
- create le package de lecture et de validation de `rbc.yaml` (clés, alias, résolution des sources) in `go/internal/config/config.archi.md` — why: nouveau package
- change l'injection de la table des agents surchargés (SessionStart, SubagentStart), le message de bienvenue et son fichier témoin in `go/internal/hook/hook.archi.md` — why: nouveau comportement du hook
- change la résolution flag, `rbc.yaml`, défaut intégré de `harness write` et l'échec sur un `rbc.yaml` invalide in `go/internal/harness/harness.archi.md` — why: nouvel ordre de résolution des valeurs

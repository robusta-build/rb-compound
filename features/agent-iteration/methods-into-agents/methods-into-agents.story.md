---
lastUpdate: '2026-11-29'
feature: methods-into-agents
infix: METHODSAGENTS
status: ACTIVE
---
# Story : Le corps de chaque skill de méthode devient l'agent

## Story

En tant que Nicolas, je veux que le corps de chacune des quatorze skills `<agent>-method` devienne le corps de `agents/<agent>.md`, et que les fichiers annexes se lisent à la demande sous `references/<agent>/`, afin d'avoir de simples agents Claude Code sans skill de méthode à charger.

## Contexte & objectif

Décision de l'épique [agent-iteration](../agent-iteration.epic.md) : un agent mince charge aujourd'hui `skills/<agent>-method/SKILL.md`, où vit la méthode. Le corps passe dans l'agent, par copie, sans réécriture. `boss prepare` et `boss roadmap` sont déjà supprimés (drop-roadmap-prepare, commit 3815651) : les fichiers annexes du Boss sont `atw.md`, `stop-list.md`, `decision-register.md` et `replay.md`, fusionnés dans le corps de l'agent.

Pas de brainstorm ni de design : codeman directement, un commit de livraison, le préfixe `rb-compound` reste (le renommage est `rbc-prefix`, lot B4).

## Déplacement

- Les quatorze : archiman, boss, bsman, bulkman, codeman, designman, docman, doneman, epicman, fixman, reviewman, storyman, tddman, wkman.
- Dans chaque agent : la ligne `skills:` de préchargement et la phrase « Load your method with the Skill tool » disparaissent ; le reste du frontmatter (modèle, effort, outils) reste, l'outil `Skill` aussi pour les skills partagées.
- Fichiers annexes sous `references/<agent>/`, à la racine du plugin : `designman` (`design.template.md`, `bulk.md`), `epicman` (`epic.template.md`), `storyman` (`story.template.md`). Chemins dans les corps : `${CLAUDE_PLUGIN_ROOT}/references/<agent>/...`.
- `fix-loop.md` rejoint `skills/compound-routine/references/` ; fixman et le Boss le lisent par `${CLAUDE_PLUGIN_ROOT}/skills/compound-routine/references/fix-loop.md`.
- Les chemins `${CLAUDE_SKILL_DIR}/../compound-routine/...` des corps deviennent `${CLAUDE_PLUGIN_ROOT}/skills/compound-routine/...`.
- Les quatorze dossiers `skills/<agent>-method/` sont supprimés. Restent des skills : relevant-oq, open-question, boundaries, deslop, code-comments, commit, checker, schematic, frontmatter, start, compound-routine, brainstorm.
- Les références vivantes à `-method` (168 fichiers) pointent vers l'agent ou le fichier annexe ; les tests Go `stopmotive_test.go` et `register_test.go` lisent leurs chemins dans `agents/boss.md`. Les tests sous `__done` qui vérifient la forme d'agent mince sont retirés.

## Critères d'acceptation

- AC-METHODSAGENTS-1 : Given les quatorze agents, When on lit `agents/<agent>.md`, Then le corps est celui de l'ancienne skill `<agent>-method`, copié sans réécriture hors des chemins, et le frontmatter ne précharge plus aucune skill de méthode ; `skills/*-method/` n'existe plus.
- AC-METHODSAGENTS-2 : Given `agents/boss.md`, When on le lit, Then il porte le contenu d'`atw.md`, `stop-list.md`, `decision-register.md` et `replay.md`, sans `boss prepare` ni `boss roadmap`, et `references/boss/` n'existe pas.
- AC-METHODSAGENTS-3 : Given designman, epicman et storyman, When ils écrivent un document, Then ils lisent leur gabarit sous `${CLAUDE_PLUGIN_ROOT}/references/<agent>/` ; designman lit aussi `bulk.md` au même endroit.
- AC-METHODSAGENTS-4 : Given fixman et le Boss, When ils appliquent la boucle de correction, Then ils lisent `fix-loop.md` sous `skills/compound-routine/references/`.
- AC-METHODSAGENTS-5 : Given le plugin chargé par `--plugin-dir` sur ce worktree, When on lance un agent avec `claude -p --agent` puis en sous-agent, Then `${CLAUDE_PLUGIN_ROOT}` est remplacé par un vrai chemin, un fichier annexe se lit avec Read, et le dossier `references/` n'est listé comme agent ni comme skill. La même vérification est refaite sur le plugin réellement installé par Nicolas après fusion et réinstallation ; tant qu'elle n'est pas faite, la story n'est pas validée sur ce point.
- AC-METHODSAGENTS-6 : Given le dépôt vivant (hors `__done`), When on cherche `-method`, `CLAUDE_SKILL_DIR` et `skills/boss-method`, Then il n'y a aucune occurrence qui désigne une skill supprimée, et les tests Go et le checker passent.
- AC-METHODSAGENTS-7 : Given les cas limites, When ils sont rejoués, Then un agent dont la skill avait un seul fichier (neuf cas) ne change que de forme ; un chemin annexe cité dans la prose d'un autre agent est corrigé ; les documents `__done` sont inchangés.

## Boundaries

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: the packages of the plugin. No loop.

  package `agents` [modified]
      │ read   (${CLAUDE_PLUGIN_ROOT}/...)
      ├───────────────→ package `references`  [new]
      │ read
      └───────────────→ package `skills`  [modified]
```

### library API of package `agents` — modified

Mode : modifiable-by-this-epic
Path : agents

```ts
type Agent = { name: string; model: string; effort: string; tools: string[]; body: string }
// body = former SKILL.md of <agent>-method; boss body also holds atw, stop-list, decision-register, replay
```

### library API of package `references` — new

Mode : modifiable-by-this-epic
Path : references

```ts
type SideFile = { agent: "designman" | "epicman" | "storyman"; path: string }  // read through ${CLAUDE_PLUGIN_ROOT}
```

### library API of package `skills` — modified

Mode : modifiable-by-this-epic
Path : skills

```ts
// the 14 <agent>-method skills leave; fix-loop.md joins compound-routine/references/
```

Le package `go` n'est touché que dans ses tests (chemins de `skills/boss-method/`).

## Décisions

- 2026-11-29 — Le préfixe `rb-compound` reste dans cette story. Why: le renommage est `rbc-prefix` (B4), un commit après celui-ci. Ref: épique agent-iteration.
- 2026-11-29 — La vérification sur le plugin installé se fait en deux temps. Why: le plugin que Nicolas exécute est installé depuis `~/code/robusta/rb-compound` (branche develop) ; la nouvelle disposition n'existe que dans ce worktree jusqu'à la fusion et la réinstallation. Pendant la story : `--plugin-dir` sur le worktree. Après fusion et réinstallation : Nicolas, sur le plugin réellement installé.

## Documentation updates

- changer `README.md` et `rb-compound.archi.md` : les méthodes vivent dans `agents/`, les annexes sous `references/<agent>/`
- changer `skills/compound-routine/SKILL.md` et ses références : plus de skill `<agent>-method`
- créer `references/` : aucun README si le dossier ne porte que des fichiers annexes ; la disposition est décrite dans `rb-compound.archi.md`

## Dependencies

- Dep 1 : la modification non commitée de `skills/boss-method/SKILL.md` du checkout principal (`~/code/robusta/rb-compound`, branche develop) est commitée avant le déplacement ; ce worktree est propre.
- Dep 2 : drop-roadmap-prepare est livrée (commit 3815651), levée.
- Dep 3 : aucune autre branche ouverte pendant ce lot et le suivant (mêmes fichiers).

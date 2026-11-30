---
lastUpdate: '2026-11-30'
feature: methods-into-agents
infix: METHODSAGENTS
status: SUBMITTED
statusDate: '2026-11-30'
commit: '376945e'
---
# Story : Le corps de chaque skill de méthode devient l'agent

## Story

En tant que Nicolas, je veux que le corps de chacune des quatorze skills `<agent>-method` devienne le corps de `agents/<agent>.md`, et que les fichiers annexes se lisent à la demande sous `references/<agent>/`, afin d'avoir de simples agents Claude Code sans skill de méthode à charger.

## Contexte & objectif

Décision de l'épique [agent-iteration](../agent-iteration.epic.md) : le corps des quatorze skills `<agent>-method` devient le corps de `agents/<agent>.md`, par copie. Les annexes se lisent sous `${CLAUDE_PLUGIN_ROOT}/references/<agent>/`. Le préfixe `rb-compound` reste (lot `rbc-prefix`).

## Livré

### Critères d'acceptation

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

- 2026-11-30 — Reste à Nicolas après fusion et réinstallation : rejouer AC-METHODSAGENTS-5 sur le plugin installé. Why: la moitié `--plugin-dir` est vérifiée (gabarit storyman lu par `claude -p --plugin-dir <worktree> --agent rb-compound:storyman`, gabarit epicman lu en sous-agent, `${CLAUDE_PLUGIN_ROOT}` remplacé, `references/` non listé comme agent ni skill). Ref: D11.
- 2026-11-30 — Les motifs de permission `Bash(.../rb-compound harness *)` et `bulker *` portés par l'`allowed-tools` des skills ont disparu avec elles. Why: boss et bulkman s'appuient désormais sur leur outil Bash et sur les réglages de permission de Nicolas.

## Documentation updates

- changed `README.md` : agents, annexes sous `references/<agent>/`, `fix-loop.md` parmi les références de compound-routine
- changed `rb-compound.archi.md` et les quatre `*.archi.md` de `go/` : disposition `agents/` et `references/`, dates
- checked `skills/compound-routine/SKILL.md` et ses références : aucune skill `<agent>-method` citée
- `references/` : aucun README, la disposition est décrite dans `rb-compound.archi.md`

## Dependencies

- Dep 1 : modification non commitée de `skills/boss-method/SKILL.md` du checkout principal, lifted
- Dep 2 : drop-roadmap-prepare livrée (3815651), lifted
- Dep 3 : aucune autre branche ouverte pendant ce lot et le suivant (mêmes fichiers)

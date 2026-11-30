---
lastUpdate: '2026-11-30'
feature: rbc-prefix
infix: RBCPREFIX
status: SUBMITTED
statusDate: '2026-11-30'
commit: 'eaedeb0'
---
# Story : Le préfixe `rb-compound` devient `rbc`, l'exécutable Go aussi

## Story

En tant que Nicolas, je veux que le plugin et son exécutable s'appellent `rbc`, afin de lancer `rbc:boss` et `rbc harness ...` sans l'ancien préfixe, partout hors `__done`.

## Contexte & objectif

Décision de l'épique [agent-iteration](../agent-iteration.epic.md), lot B4, livrée en un commit (eaedeb0) sans brainstorm ni design. Le nom du dépôt et la marketplace `robusta-build` restent ; le plugin s'installe sous `rbc@robusta-build`. Aucune lecture double de l'ancien préfixe.

## Livré

### Critères d'acceptation

- AC-RBCPREFIX-1 : Given le dépôt vivant (hors `__done`), When on cherche `rb-compound:`, Then il ne reste aucune occurrence du préfixe d'agent, de skill ou de commande (agents, skills, références, messages et tests Go, fixtures, README, CLAUDE.md), et `.claude-plugin/plugin.json` nomme le plugin `rbc`.
- AC-RBCPREFIX-2 : Given le dossier `go`, When on le lit, Then `go/cmd/rb-compound` est devenu `go/cmd/rbc`, les binaires de `go/bin/` s'appellent `rbc-*` (et `rbc`, `rbc.exe`), les scripts et tests de `go/cmd/build` et `go/cmd/launch` suivent, les tests Go et le checker passent.
- AC-RBCPREFIX-3 : Given `hooks/hooks.json`, When un événement de hook se déclenche, Then il appelle `${CLAUDE_PLUGIN_ROOT}/go/bin/rbc` (ou `rbc-*`) et le hook répond comme avant.
- AC-RBCPREFIX-4 : Given `questionReason`, When le hook refuse une question en ATW, Then le message cite les sections `## ATW instructions` et `## Decision register` de `agents/boss.md`, et un test le garde.
- AC-RBCPREFIX-5 : Given `go/cmd/rbc/main.go`, When on lit son en-tête, Then il porte le bloc `Design:` / `Requirements:` de drop-roadmap-prepare (R-DROPROADMAP-25, R-DROPROADMAP-26) ; l'empreinte de `go/bin/` correspond au code reconstruit.
- AC-RBCPREFIX-6 : Given le rapport de run de l'implémentation, When on le lit, Then il porte les trois reprises de Nicolas (voir Documentation updates et Dependencies) : réinstallation `rbc@robusta-build` sur chaque machine, réglages de permission qui nomment l'ancien chemin du binaire, liste des `CLAUDE.md` d'autres projets qui citent `rb-compound:`, chemins relatifs à `~/`, sans nom de projet.
- AC-RBCPREFIX-7 : Given les cas limites, When ils sont rejoués, Then les documents `__done` sont inchangés ; le nom du dépôt, la marketplace `robusta-build` et les noms de dossiers `rb-compound` du dépôt restent ; une occurrence de `rb-compound` qui n'est pas le préfixe (chemin du dépôt, URL) n'est pas touchée ; aucun chemin absolu de home ni nom d'un autre projet n'entre dans un fichier commité.

## Boundaries

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: the packages of the plugin. No loop.

  package `agents`  [modified: prefix]
      │ read
      ├───────────────→ package `skills`  [modified: prefix]
      │ CLI
      └───────────────→ package `go`  [modified: rbc]
      │ hook
      └───────────────→ package `hooks`  [modified: rbc]
```

### library API of package `agents` — modified

Mode : modifiable-by-this-epic
Path : agents

```ts
// agents are addressed as rbc:<agent>; bodies cite rbc: and ${CLAUDE_PLUGIN_ROOT}/go/bin/rbc
```

### library API of package `skills` — modified

Mode : modifiable-by-this-epic
Path : skills

```ts
// skills are addressed as rbc:<skill>; prose and references cite rbc:
```

### CLI API of package `go` — modified

Mode : modifiable-by-this-epic
Path : go

```
rbc <command>   // was rb-compound; go/cmd/rbc, go/bin/rbc-*; messages, tests, fixtures say rbc:
```

### library API of package `hooks` — modified

Mode : modifiable-by-this-epic
Path : hooks

```ts
// hooks/hooks.json command = ${CLAUDE_PLUGIN_ROOT}/go/bin/rbc, args ["hook"]
```

## Décisions

- 2026-11-30 — Tout `features/` reste tel qu'écrit (autres épiques, brainstorms, rapports, bulks, épique agent-iteration), pas seulement `__done/` : ces documents consignent des décisions passées (D13). Pourquoi : les renommer réécrirait l'historique.
- 2026-11-30 — Deux correctifs portés par le commit Go : `questionReason` cite les sections `## ATW instructions` et `## Decision register` de `agents/boss.md`, gardé par `TestQuestionReasonCitesBossSections` ; l'en-tête `Design:` / `Requirements:` de drop-roadmap-prepare est dans `go/cmd/rbc/main.go`. Pourquoi : ils attendaient le rebuild de `go/bin/`.

## Documentation updates

- changé `README.md` — le préfixe `rbc:`, la commande `rbc`, l'installation `rbc@robusta-build`
- changé `rb-compound.archi.md` et les `*.archi.md` de `go/` — noms de l'exécutable et des binaires, dates ; en-têtes de `go/cmd/rbc/main.go` et `go/internal/hook/hook.go` complétés
- changé `skills/compound-routine/` — le préfixe dans les exemples et les commandes
- `CLAUDE.md` du dépôt : absent du worktree, rien à changer

## Dependencies

- Dep 1 : methods-into-agents livrée (376945e), lifted
- Dep 2 : aucune autre branche ouverte pendant ce lot, lifted
- Dep 3 : reprises de Nicolas, hors du worktree, après fusion :
  - réinstaller `rbc@robusta-build` sur chaque machine, et remplacer l'entrée `rb-compound@robusta-build` de ses réglages
  - ses réglages globaux citent `rb-compound:*` dans le texte d'une règle : à mettre à jour
  - aucun `CLAUDE.md` d'autre projet sous `~/code` ne cite `rb-compound:`
  - surveiller les motifs de permission `Bash(.../rb-compound harness *)` et `bulker *` (voir l'épique)
- Dep 4 : le lot B5 (boss-reduction) attend cette story, lifted

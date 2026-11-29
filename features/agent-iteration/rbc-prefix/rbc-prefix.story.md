---
lastUpdate: '2026-11-30'
feature: rbc-prefix
infix: RBCPREFIX
status: ACTIVE
---
# Story : Le préfixe `rb-compound` devient `rbc`, l'exécutable Go aussi

## Story

En tant que Nicolas, je veux que le plugin et son exécutable s'appellent `rbc`, afin de lancer `rbc:boss` et `rbc harness ...` sans l'ancien préfixe, partout hors `__done`.

## Contexte & objectif

Décision de l'épique [agent-iteration](../agent-iteration.epic.md), lot B4 : sans brainstorm ni design, codeman directement, un commit pour le renommage, après le déplacement des méthodes (376945e). Le nom du dépôt et la marketplace `robusta-build` restent ; le plugin s'installe sous `rbc@robusta-build`.

Aucune lecture double du préfixe : les anciennes transcriptions, l'historique de runs et les baselines sous l'ancien préfixe ne sont pas conservés. Les documents `__done` restent tels quels.

## Reports portés par le commit Go

Le commit Go reconstruit `go/bin/` ; deux correctifs en attente y entrent.

- Messages du hook : `questionReason` (`go/internal/hook/atw.go`) cite encore `references/atw.md` et `references/decision-register.md` ; ce sont désormais les sections `## ATW instructions` et `## Decision register` de `agents/boss.md` (décision D12).
- En-tête de design : `go/cmd/rbc/main.go` reçoit l'en-tête `Design:` / `Requirements:` de drop-roadmap-prepare, R-DROPROADMAP-25 et -26 (décision D10).

## Acceptance Criteria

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

## Documentation updates

- change `README.md` — le préfixe `rbc:`, la commande `rbc`, l'installation `rbc@robusta-build`
- change `rb-compound.archi.md` et les `*.archi.md` de `go/` — noms de l'exécutable et des binaires, dates
- change `CLAUDE.md` du dépôt et `skills/compound-routine/` — le préfixe dans les exemples et les commandes
- note dans le rapport de run, pas dans un fichier commité : réinstaller `rbc@robusta-build` sur chaque machine ; mettre à jour les réglages de permission de Nicolas qui nomment l'ancien chemin du binaire (motifs `Bash(.../rb-compound harness *)`, `bulker *`, à surveiller selon l'épique) ; lister les `CLAUDE.md` d'autres projets qui citent `rb-compound:`

## Dependencies

- Dep 1 : methods-into-agents livrée (376945e), lifted
- Dep 2 : aucune autre branche ouverte pendant ce lot (mêmes fichiers que le lot précédent)
- Dep 3 : actions de Nicolas hors du worktree, après fusion : réinstallation `rbc@robusta-build` sur chaque machine ; réglages de permission mis à jour ; `CLAUDE.md` d'autres projets mis à jour d'après la liste du rapport de run. L'implémentation donne cette liste par chemins relatifs à `~/`, sans nommer les projets dans un fichier commité (dépôt public)
- Dep 4 : le lot B5 (boss-reduction) attend cette story

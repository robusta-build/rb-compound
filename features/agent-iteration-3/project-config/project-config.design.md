---
feature: project-config
infix: PROJECTCONFIG
status: IMPLEMENTED
statusDate: '2026-12-12'
commit: 'b971fe6'
sources: '[story](project-config.story.md), [brainstorm](project-config.brainstorm.md), [epic](../agent-iteration-3.epic.md)'
---

# Design: `rbc.yaml`, agent levels and harness defaults per project

Status note: validated by boss atw

## Goal

A new package `internal/config` of module `go` reads and validates `rbc.yaml` at the project root, all or nothing. `rbc config check|show|init` exposes it on the CLI, `rbc harness write` and `rbc harness replay run` take their defaults from it, and `rbc hook` injects the table of the overridden agents at SessionStart and SubagentStart and shows the welcome message once. The agents' frontmatter drops its levels (`model: inherit`, no `effort`). The why is in the [story](project-config.story.md).

## Boundaries

```likec4
specification {
  element package
  element external
  tag new
  tag modified
}
model {
  callers = external 'user, main session, boss, tddman, storyman'
  cmdRbc = package 'cmd/rbc' {
    #modified
  }
  config = package 'internal/config' {
    #new
  }
  harness = package 'internal/harness' {
    #modified
  }
  hook = package 'internal/hook' {
    #modified
  }
  callers -> cmdRbc 'CLI'
  cmdRbc -> config 'library'
  cmdRbc -> harness 'library'
  cmdRbc -> hook 'library'
  hook -> config 'library'
  hook -> harness 'library'
  harness -> config 'library'
}
```

`internal/config` is a leaf: it imports only `go.yaml.in/yaml/v3` and runs `git rev-parse`. It never imports `harness`, which owns the built-in defaults; `cmd/rbc` joins the two for `show` and `init`.

Prose outside the Go code, no API: the frontmatter of the 14 files of `agents/` becomes `model: inherit` with no `effort` line. `agents/boss.md` is not touched.

### CLI API of package `cmd/rbc` — modified

Client code: the user, and the launchers through the injected table.

```
rbc config check [<project path>]
  0  rbc.yaml valid, absent, empty or comments only; stdout empty
  1  one stdout line: `rbc.yaml: <key>: <value>: <reason>` or `rbc.yaml: unreadable: <reason>`
  5  bad usage (unknown argument, path not a directory); one stderr line

rbc config show [<project path>]
  0  one line per field, `<key> <source> [<value>]`, source rbc.yaml | default | session; no value for session
  1  the line of `config check`; nothing else on stdout
  5  bad usage

rbc config init [<project path>]
  0  writes <root>/rbc.yaml from the template, prints its path
  1  `rbc.yaml exists: <path>` or a write failure; nothing written
  5  bad usage

rbc harness write ...                  flags unchanged; an invalid rbc.yaml: exit 1, one stderr line `rbc.yaml: …`, nothing written
rbc harness replay run ... [--budget <usd>]   default: replay.budget of rbc.yaml, then 25
```

`<project path>` defaults to the working directory. The project root is the git top level of the path, the path itself outside a repository. `config show` prints the agent fields first (workflow agents in name order, `model` then `effort`), then the harness keys in file order:

```
agents.boss.model session
agents.boss.effort session
agents.bsman.model rbc.yaml fable
agents.bsman.effort rbc.yaml max
settings.rloqAnswer default boss
budgets.fixRounds rbc.yaml 8
replay.budget default 25
```

Format of `rbc.yaml`, every section optional, a null section reads empty:

```yaml
agents:                 # <workflow agent name, bare>: {model?, effort?}, at least one field
  bsman: {model: fable, effort: max}
settings:               # rloqAnswer human|boss, stopRight free|stop-list, workBranch feature|current, pullRequest bool
delivery:               # merge none|auto-to-develop, tidy bool
budgets:                # fixRounds, hookRelaunches, minutes: integer >= 0
replay:                 # budget: decimal > 0
```

`delivery.branch` stays out of `rbc.yaml`: it remains the `--deliver` flag's, a per-run value cleared at each resume.

The template that `init` writes keeps every section header uncommented and every value commented: the proposed level of each of the 14 workflow agents (opus/high for boss, designman, reviewbot; haiku/low for docman; sonnet/medium for the ten others) and each harness default. Uncommenting any subset of its lines gives a valid file.

### library API of package `internal/config` — new

Client code: `cmd/rbc`, `internal/harness`, `internal/hook`.

Types:

```ts
type Model = 'sonnet' | 'opus' | 'haiku' | 'fable';
type Effort = 'low' | 'medium' | 'high' | 'xhigh' | 'max';
type Level = { model?: Model; effort?: Effort };
type Config = {
  agents: Map<string, Level>;   // workflow agent name -> level, empty when rbc.yaml is absent
  settings: SettingsOverride;   // each field optional: unset reads the built-in default
  delivery: DeliveryOverride;
  budgets: BudgetsOverride;
  replay: { budget?: number };
};
type Source = 'rbc.yaml' | 'default' | 'session';
type Value = { key: string; source: Source; value?: string };  // no value for session
type AgentDefault = { name: string; proposed: Level };
type KeyError = { key: string; value: string; reason: string }; // error
```

Interfaces:

```ts
interface ConfigPackage {
  /** git top level of dir, dir itself outside a repository */
  Root(dir: string): string;
  /** absent, empty or comments-only file: empty Config; else KeyError or ErrUnreadable, never a partial Config */
  Load(root: string): Config;
  /** the 14 workflow agents with their proposed level, in name order */
  Agents(): AgentDefault[];
  /** two values per workflow agent, source session for a field rbc.yaml does not set */
  AgentValues(c: Config): Value[];
  /** the commented template; harnessDefaults is harness.Effective of an empty Config */
  Template(harnessDefaults: Value[]): string;
  /** creates <root>/rbc.yaml exclusively, returns its path; ErrExists leaves the file untouched */
  Init(root: string, content: string): string;
}
```

Client code, in `cmd/rbc`:

```ts
import { config } from 'internal/config';
import { harness } from 'internal/harness';

const cfg = config.Load(config.Root(dir));       // KeyError | ErrUnreadable -> exit 1
for (const v of [...config.AgentValues(cfg), ...harness.Effective(cfg)]) {
  print(v.value === undefined ? `${v.key} ${v.source}` : `${v.key} ${v.source} ${v.value}`);
}
```

Errors and guarantees:

- `KeyError` names the dotted key path and the value as written: `agents.storymann: {…}: unknown agent`, `agents.bsman.model: gpt-5: must be sonnet, opus, haiku or fable`, `budgets.fixRounds: -1: must be an integer >= 0`, `settings.foo: true: unknown key`, `agents.bsman: {}: must set model or effort`. A duplicate key is a `KeyError`.
- `ErrUnreadable`: not YAML, a top level that is not a mapping, an I/O error.
- The closed sets of the harness keys are declared once, in `internal/config`; `harness.validate` reads them.
- The known agents are the workflow agents of the glossary, one table in `internal/config`; a test keeps it equal to the files of `agents/`.

### library API of package `internal/harness` — modified

Client code: `cmd/rbc`, `internal/hook`.

```ts
type Config, Value;           // from internal/config
type LaunchRequest, Launch;   // unchanged

interface HarnessPackage {
  /** settings, delivery.merge, delivery.tidy, budgets, replay.budget in file order; source default or rbc.yaml, flags excluded */
  Effective(c: Config): Value[];
}

interface StateStore {
  /** existing; also loads rbc.yaml at the worktree root. KeyError or ErrUnreadable leaves the state file, the tags and info/exclude unchanged */
  Launch(req: LaunchRequest): Launch;
  // other methods unchanged
}
```

- Each `Launch` (fresh, reset, replaced or resumed) sets `settings`, `delivery.merge`, `delivery.tidy` and `budgets` to: built-in default, overridden by `rbc.yaml`, overridden by the preset, overridden by `--deliver`. A preset counts as a flag only for the fields it moves off the base: `pmf` sets `workBranch` current, `pullRequest` false, `tidy` false; `atw` sets none. Counters, attempts and stories stay on a resume, so a budget raised in `rbc.yaml` applies at the next resume.
- `PrepareReplay` with `Budget` 0 takes `replay.budget` of the repository's `rbc.yaml`, then 25. Its launch in the clone reads the clone's `rbc.yaml`, the one at the replayed ref.
- `hookRelaunches` reaches the refusal budget of the run report through the state file (`scope.State.Budgets.HookRelaunches`), without new code.
- `harness attempt --model` stays the only `model` read by Go; no command checks the level an agent ran at.

### library API of package `internal/hook` — modified

Client code: `cmd/rbc`.

```ts
type Deps = {
  // existing fields unchanged
  Config?: (cwd: string) => Config;   // config.Load(config.Root(cwd)); absent: no table, no warning
  // …
};
```

Output contracts, the file read at every event, no cache:

- SessionStart: `additionalContext` is the routine context, then the levels table when `rbc.yaml` sets at least one agent. `systemMessage` joins, one per line: the welcome message, the free-version reminder, the warning.
- SubagentStart, any sub-agent: `additionalContext` is the run report context (existing rule, enforced run only), then the levels table. The table does not depend on the state file. Stdout stays empty when both parts are empty.
- Invalid `rbc.yaml`: no table; `systemMessage` carries `rbc.yaml: <key>: <value>: <reason>; agent levels not injected`. The routine context and the report context are unchanged.
- No agent overridden (absent file, or only harness keys): no table, no message.

Levels table, read by the launchers:

```
Agent levels (rbc.yaml). On each Agent call, pass `model` and `effort` from this table; for an agent with no row, pass the model and effort of the session.
- rbc:bsman: model fable, effort max
- rbc:storyman: model opus, no effort (pass none)
- rbc:docman: model of the session, effort low
Other agents: model and effort of the session.
```

- The session's level reaches a launcher through its prompt: when the table is present, the main session names its own model alias and effort in the prompt of a launcher it starts (routine rule, documentation plan of the story). A launcher without them passes neither, and Claude Code gives the agent the launcher's level.

Welcome message, at the first interactive startup (source `startup`, not an `sdk-` entrypoint, the rule of the free-version reminder); a headless first session neither sees nor marks it:

- Marker `${CLAUDE_PLUGIN_DATA}/welcome-shown`, created exclusively; the message is shown only by the call that created it.
- `CLAUDE_PLUGIN_DATA` unset or empty, or a marker that cannot be written: no message, nothing written, exit unchanged.
- Text: `Welcome to Compound: https://robusta.build/rbcompound. An optional rbc.yaml at the project root sets agent levels and harness defaults; rbc config init writes its template.`

## Technical Constraints

- Go 1.23; `go.yaml.in/yaml/v3` is already required by `go.mod`. Key paths in errors require decoding through `yaml.Node` rather than struct tags with `KnownFields`, whose messages carry line numbers and Go type names.
- `additionalContext` of SessionStart is capped at 10,000 characters (`contextCap`), the routine body takes about 8,100 today. A table that would push the whole over the cap is dropped with a `systemMessage` warning; `rbc.yaml` never makes SessionStart fail.
- Hooks have a 10 s timeout and run at every SubagentStart: `Load` is one file read and one `git rev-parse`.
- The model aliases and effort values mirror the Agent call of Claude Code; each set lives in one place in `internal/config`.
- `Init` creates the file with `O_EXCL`, so two concurrent calls cannot both write.

## Requirements

`rbc.yaml` and package `internal/config`:

- R-PROJECTCONFIG-01: `rbc.yaml` at the project root is the only file read; its sections are `agents`, `settings`, `delivery`, `budgets` and `replay`, all optional.
- R-PROJECTCONFIG-02: an `agents` entry maps a workflow agent, by bare name, to a model among `sonnet`, `opus`, `haiku`, `fable` and an effort among `low`, `medium`, `high`, `xhigh`, `max`, at least one of the two.
- R-PROJECTCONFIG-03: the harness keys accepted are `settings.rloqAnswer|stopRight|workBranch|pullRequest`, `delivery.merge|tidy`, `budgets.fixRounds|hookRelaunches|minutes` and `replay.budget`, with the values the state file accepts and a decimal > 0 for `replay.budget`.
- R-PROJECTCONFIG-04: a file is valid or rejected whole: an unknown key, a bad value, a duplicate key or a non-YAML file yields one error naming the key and the value, or saying the file is unreadable; an empty or comments-only file reads absent.
- R-PROJECTCONFIG-05: the workflow agents and their proposed levels live in one table of `internal/config`, kept equal to `agents/` by a test.

CLI `rbc config`:

- R-PROJECTCONFIG-21: `rbc config check` exits 0, 1 or 5 as in §Boundaries.
- R-PROJECTCONFIG-22: `rbc config show` prints each agent field and harness key with its source, `session` without a value for an agent field `rbc.yaml` does not set.
- R-PROJECTCONFIG-23: `rbc config init` writes the template at the project root and refuses an existing `rbc.yaml`, writing nothing.
- R-PROJECTCONFIG-24: the template carries the proposed levels and the harness defaults as comments; uncommenting any subset of its value lines gives a file `config check` accepts.

Harness:

- R-PROJECTCONFIG-41: `harness write` resolves each harness key as flag, then `rbc.yaml`, then built-in default, at every launch, resume included.
- R-PROJECTCONFIG-42: `harness write` on an invalid `rbc.yaml` exits 1 naming the key and the value, and writes neither state file, tag nor git exclusion.
- R-PROJECTCONFIG-43: `harness replay run` takes its budget from `--budget`, then `replay.budget`, then 25.
- R-PROJECTCONFIG-44: no command and no gate of the harness reads or checks the level an agent ran at.

Hook:

- R-PROJECTCONFIG-61: `rbc hook` appends the levels table to the context of SessionStart and of every SubagentStart when `rbc.yaml` sets at least one agent, from the file as it is at that event.
- R-PROJECTCONFIG-62: on an invalid `rbc.yaml`, `rbc hook` injects no table and warns in `systemMessage`, the rest of its output unchanged.
- R-PROJECTCONFIG-63: `rbc hook` shows the welcome message at the first interactive startup after installation, once per `${CLAUDE_PLUGIN_DATA}`, never per project.

Plugin prose:

- R-PROJECTCONFIG-81: the frontmatter of every file of `agents/` carries `model: inherit` and no `effort` line.
- R-PROJECTCONFIG-82: `agents/boss.md` gains no line and no per-agent case; the launch rule lives in the routine (documentation plan of the story).

## Acceptance Criteria

- AC-PROJECTCONFIG-1 : Given le plugin installé, When on lit le README §Agents et le gabarit de `rbc.yaml`, Then le README énonce que chaque agent suit l'agent principal sauf entrée dans `rbc.yaml`, où vivent les niveaux proposés (commentaires du gabarit) et les défauts du harnais avec l'endroit où chacun vit; le gabarit, que `rbc config init` écrit à la racine du projet sans écraser un `rbc.yaml` existant, porte les niveaux proposés en commentaires.
- AC-PROJECTCONFIG-2 : Given un projet sans `rbc.yaml`, When les agents tournent, Then chacun tourne sur le modèle et l'effort de l'agent principal; les défauts du harnais ne changent pas; la première session après l'installation affiche un message de bienvenue unique (lien https://robusta.build/rbcompound, `rbc.yaml` optionnel pour configurer), repérée par un fichier témoin dans `${CLAUDE_PLUGIN_DATA}`, et aucune session suivante ne l'affiche, ni par démarrage ni par projet.
- AC-PROJECTCONFIG-3 : Given un `rbc.yaml` qui surcharge des agents (modèle, effort) et des valeurs du harnais (budgets, settings, delivery, budget du replay), When une commande Go le valide, Then elle sort en 0 si les agents sont connus, les modèles dans `sonnet`, `opus`, `haiku`, `fable`, les efforts dans `low`, `medium`, `high`, `xhigh`, `max` et les clés du harnais connues; Given une clé inconnue (dont un agent renommé ou supprimé), un modèle qui n'est pas un alias, une valeur invalide ou un fichier qui n'est pas du YAML, Then sortie non nulle qui nomme la clé et la valeur, ou dit que le fichier est illisible; un fichier vide vaut absent.
- AC-PROJECTCONFIG-4 : Given un `rbc.yaml` valide ou absent, When on demande les valeurs effectives, Then une commande Go les affiche, chaque valeur avec sa source (`rbc.yaml`, défaut du harnais, ou `session` pour un agent sans entrée, le nom `session` et non une valeur); chaque champ a sa propre source: un agent dont `rbc.yaml` ne fixe que le modèle a le modèle de `rbc.yaml` et l'effort `session`.
- AC-PROJECTCONFIG-5 : Given une valeur du harnais présente à la fois en flag de `harness write`, dans `rbc.yaml` et en défaut intégré, When le harnais l'écrit, Then le flag gagne, puis `rbc.yaml`, puis le défaut; Given un `rbc.yaml` invalide, Then `harness write` échoue en nommant la clé et la valeur, sans rien écrire.
- AC-PROJECTCONFIG-6 : Given un `rbc.yaml` qui surcharge au moins un agent, When une session ou un sous-agent démarre, Then le contexte injecté porte la table des agents surchargés avec leurs valeurs, dit pour les autres « modèle et effort de la session » sans valeur chiffrée, et la règle générale de la routine « passe `model` et `effort` de cette table sur l'appel d'Agent, et ceux de la session pour un agent sans entrée »; la table est celle du fichier courant à cet événement, même modifié en cours de session; sans surcharge, rien n'est injecté; avec un `rbc.yaml` invalide, rien n'est injecté et le hook avertit; `agents/boss.md` ne grossit pas et ne porte aucun cas par agent.
- AC-PROJECTCONFIG-7 : Given les cas limites, When ils sont rejoués, Then un agent absent de `rbc.yaml` suit l'agent principal; un `rbc.yaml` invalide n'est jamais appliqué à moitié; `rbc config init` sur un `rbc.yaml` existant n'écrit rien et sort non nul; un agent fixé sur un autre modèle que la session ne reçoit pas l'effort de la session, seulement celui de `rbc.yaml` s'il existe, sinon l'effort par défaut de son modèle; le message de bienvenue ne revient pas après une mise à jour du plugin tant que `${CLAUDE_PLUGIN_DATA}` survit; la variable `CLAUDE_CODE_EFFORT_LEVEL` l'emporte sur l'effort passé à l'appel et l'effort de session ne passe pas à un sous-agent d'un autre modèle; un agent sans entrée, lancé par un agent surchargé, reçoit de son lanceur le modèle et l'effort de la session, sauf si `rbc.yaml` fixe cet agent, auquel cas `rbc.yaml` l'emporte; `hookRelaunches` surchargé change aussi le budget de refus de reviewbot; aucune commande ni aucune porte du harnais ne vérifie le niveau sous lequel un agent a tourné.

Edge cases to test:

- An agent with only `model` in `rbc.yaml`: `show` gives the model from `rbc.yaml` and the effort `session`; its table row says to pass no effort.
- `rbc.yaml` edited mid-session: the next SubagentStart injects the table of the current file.
- `rbc.yaml` that overrides only harness keys: no table injected.
- `--preset pmf` beats `workBranch`, `pullRequest` and `tidy` set in `rbc.yaml`; `--budget` beats `replay.budget`.
- `hookRelaunches` raised in `rbc.yaml`: the next resume of a run whose relaunch budget was spent passes, and the refusal budget of the run report follows.
- An invalid `rbc.yaml` under a running session: SessionStart still injects the routine, no table, one warning.
- Second session after the first, in another project or after a plugin update with the same `${CLAUDE_PLUGIN_DATA}`: no welcome message.
- A first session that is headless (`sdk-` entrypoint): no welcome message, no marker.
- `config init` on an existing `rbc.yaml`: file unchanged byte for byte, exit 1.
- The template with every value line uncommented passes `config check`.

## Dependencies

- Blocks: audit-journal, ticket-key, version-key, which add keys to `rbc.yaml` through `internal/config` and `config check|show`.
- no-git-flow removes `settings.workBranch`: its `rbc.yaml` key and closed set go with it, in `internal/config`.

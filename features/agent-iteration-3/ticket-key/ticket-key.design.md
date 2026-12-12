---
feature: ticket-key
infix: TICKETKEY
status: IMPLEMENTED
statusDate: '2026-12-12'
commit: '5af5faa'
sources: '[story](ticket-key.story.md), [brainstorm](ticket-key.brainstorm.md), [epic](../agent-iteration-3.epic.md)'
---

# Design: the `ticket` key on stories and epics, required by an option of `rbc.yaml`

Status note: validated by boss atw

## Goal

`rbc frontmatter check` accepts an optional `ticket` key on `.story` and `.epic`. `rbc.yaml` gains the boolean `stories.ticketRequired`, validated by `rbc config check` and read by `storyman submit` through a new `rbc config get`. storyman and epicman write the key when a request gives it, the commit skill and the closing commit of submit append it to the commit subject. No tracker is read or called. Why: [story](ticket-key.story.md).

## Boundaries

```likec4
specification {
  element package
  element external
  tag modified
}
model {
  launchers = external 'storyman, epicman, commit skill, user'
  cmdRbc = package 'cmd/rbc' {
    #modified
  }
  frontmattercmd = package 'internal/frontmattercmd'
  frontmatter = package 'internal/frontmatter' {
    #modified
  }
  projectconfig = package 'internal/projectconfig' {
    #modified
    description 'created by project-config'
  }
  launchers -> cmdRbc 'CLI'
  cmdRbc -> frontmattercmd 'library'
  frontmattercmd -> frontmatter 'library'
  cmdRbc -> projectconfig 'library'
}
```

`internal/projectconfig` is the package that reads and validates `rbc.yaml`, created by project-config; this document uses that name and follows the one the project-config design fixes.

- CLI API of module `go` (`rbc`) — modified

Client code: agent `storyman` (`submit` entry condition, `config get`), the user (`config check|show|init`, `frontmatter check`).

```
rbc frontmatter check <target> [--json]      exit codes unchanged (0 pass or warnings, 3 an error)
  ticket on .story (any status) or .epic, value without whitespace or comma:  no finding
  ticket with whitespace or comma (SBLF 73, A,B):  <file>:<line>: error: bad-value ticket
  ticket: with an empty value:  read as absent, existing repaired-line warning, exit 0
  ticket on .design, .brainstorm, .fix:  warning: unknown-key ticket

rbc config check [<project path>]            exit codes of project-config
  stories.ticketRequired other than true | false:  exit 1, one line naming stories.ticketRequired and the value
  unknown key under stories:  exit 1, unknown key named (project-config rule)

rbc config show [<project path>]             one more line: stories.ticketRequired <true|false> <rbc.yaml|default>

rbc config get <key> [<project path>]        new
  <key>: a dotted key of the rbc.yaml schema, the names config show prints (stories.ticketRequired, budgets.fixRounds, agents.<name>.model)
  exit 0  the effective value alone on stdout, one line (session for an agent field without entry)
  exit 1  rbc.yaml invalid or unreadable: the stderr line config check prints for the first fault, stdout empty
  exit 5  invalid use, one stderr line: no key, unknown key, extra argument

rbc config init [<project path>]             the template carries, commented:
  # stories:
  #   ticketRequired: false   # true: storyman submit refuses a story without ticket
```

- library API of package `internal/frontmatter` in module `go` — modified

Client code: packages `internal/frontmattercmd`, `internal/bulker`, `internal/harness` (unchanged use).

Types: `DocKind`, `Presence`, `Reason`, `Meta` already known, unchanged.

```ts
interface Frontmatter {
  /** the 13 known keys in writing order: feature, epic, infix, ticket, status, statusDate, commit, branch, resolved, version, dependsOn, owner, sources */
  Keys(): string[];
  /** ticket: Optional on story (any status) and epic; Unknown on design, brainstorm, fix */
  KeyPresence(kind: DocKind, key: string, status: string): Presence;
  /** ticket: one run of characters without whitespace or comma, else BadValue (error severity) */
  Validate(kind: DocKind, key: string, value: string): [Reason, boolean];
}
```

Errors: `BadValue` is an error finding, so `frontmatter check` exits 3; no new `Reason`.

- library API of package `internal/projectconfig` in module `go` — modified

Client code: package `cmd/rbc` (`config check|show|get|init`). No other package reads `Stories`.

Types:

```ts
type Config;   // project-config: the validated rbc.yaml, defaults applied
type Source;   // project-config: "rbc.yaml" | "default" | "session"
type Stories = {
  ticketRequired: boolean;   // default false
};
// Config gains the field stories: Stories
type UnknownKeyError;        // the key given to Get is not in the schema
```

Interfaces:

```ts
interface ProjectConfig {
  /** project-config: absent or empty rbc.yaml = defaults; error names the first bad key and value, or says unreadable */
  Load(projectPath: string): [Config, error];
  /** effective value of a dotted key, as config show prints it; UnknownKeyError for a key outside the schema */
  Get(cfg: Config, key: string): [string, Source, error];
}
```

Client code, in package `cmd/rbc`:

```ts
import { Load, Get } from 'internal/projectconfig';

const [cfg, err] = Load(projectPath);
if (err) { printErr(err.Error()); return 1; }
const [value, , kerr] = Get(cfg, key);
if (kerr) { printErr(kerr.Error()); return 5; }
print(value);
return 0;
```

Client code of the CLI, in `agents/storyman.md` (submit entry condition):

```
"${CLAUDE_PLUGIN_ROOT}/go/bin/rbc" config get stories.ticketRequired
true
```

The rest (storyman, epicman, the commit skill, the templates, `headers.md`) is prose of the plugin, without API.

## Technical Constraints

- `go.yaml.in/yaml/v3` decodes the YAML 1.1 booleans (`yes`, `on`, `y`) into a typed Go `bool`. The check of `stories.ticketRequired` reads the scalar text: `true` and `false` only, anything else is a bad value.
- In the frontmatter, `#` opens a YAML comment: `ticket: #89` reads as an empty value. An agent writing a value that starts with a YAML indicator (`#`, `&`, `*`, `!`, `%`, `@`, `` ` ``) single-quotes it, per `frontmatter.md` §Writing.
- Agents run the executable as `${CLAUDE_PLUGIN_ROOT}/go/bin/rbc`, `rbc.exe` on Windows (PowerShell `&`).
- The only Go reader of commit subjects is `branchCommits` in `go/internal/harness/tidy.go`, which matches the `fixup! ` prefix. A key at the end of the subject changes nothing for it; `git commit --fixup` copies the target subject, key included.

## Requirements

### Frontmatter key

- R-TICKETKEY-01: `ticket` is a known key of `internal/frontmatter`, optional on `.story` with any status and on `.epic`, unknown on `.design`, `.brainstorm` and `.fix`.
- R-TICKETKEY-02: `Validate` refuses a `ticket` value holding whitespace or a comma with `bad-value`, naming the key; no other pattern is imposed (`SBLF-73`, `salf-89`, `'#89'` pass).
- R-TICKETKEY-03: The writing order places `ticket` right after `infix`; `Keys()` returns 13 keys.
- R-TICKETKEY-04: An empty `ticket:` reads as an absent key, as any empty value: the document stays valid (exit 0).

### `rbc.yaml` option and `rbc config`

- R-TICKETKEY-21: `rbc.yaml` accepts a `stories` section with one key, `ticketRequired`, `true` or `false`; absent file, section or key give `false` with source `default`.
- R-TICKETKEY-22: `rbc config check` exits 1 on any other value of `stories.ticketRequired`, naming the key and the value; an unknown key under `stories` is an unknown key per project-config.
- R-TICKETKEY-23: `rbc config show` prints `stories.ticketRequired` with its effective value and its source.
- R-TICKETKEY-24: `rbc config get <key> [<project path>]` prints the effective value alone; exit 0, 1 on an invalid or unreadable `rbc.yaml` (nothing on stdout), 5 on invalid use.
- R-TICKETKEY-25: The template written by `rbc config init` carries the `stories` section commented, with `ticketRequired: false` and one comment line.
- R-TICKETKEY-26: No Go code outside `cmd/rbc` config commands reads `stories.ticketRequired`: `rbc hook`, `rbc harness` and its gates are unchanged.

### storyman and epicman

- R-TICKETKEY-41: storyman create and update write `ticket` in the story frontmatter when the request gives a non-empty value, replacing an existing one; an update that names no ticket, or an empty one, leaves the key as it is; storyman never invents a key, never copies the epic's.
- R-TICKETKEY-42: epicman writes `ticket` in the epic frontmatter under the same rules, never copies it into a story, and refuses nothing for a missing ticket (create, update, done).
- R-TICKETKEY-43: The `submit` entry condition, on an `ACTIVE` (or `READY`) story and after the existing validation check, runs `rbc config get stories.ticketRequired`; on `true` and no non-empty `ticket` on the story, it refuses with "missing ticket — nothing submitted" and writes nothing. The epic's key does not count.
- R-TICKETKEY-44: `rbc config get` exiting non-zero during the entry condition refuses with its stderr line followed by ` — nothing submitted`, nothing written.
- R-TICKETKEY-45: A story already `SUBMITTED`, `LANDED` or `DONE` gets no ticket check (the step 3 "already done" path, `storyman done`, donebot); a story reopened to `ACTIVE` is checked at its next submit.
- R-TICKETKEY-46: Step 3 (SUBMITTED condensation) and `storyman done` keep the `ticket` key as written.
- R-TICKETKEY-47: The closing commit proposed at step 5 follows the ticket rule of the commit skill.
- R-TICKETKEY-48: In atw, the ticket refusal is `NEEDS_CONTEXT`, like "awaiting user validation".
- R-TICKETKEY-49: `headers.md` §Refusals gains `storymanTicketRefusal: ticket manquant — rien soumis | missing ticket — nothing submitted`; the English form is written, the French form read only.
- R-TICKETKEY-50: `references/storyman/story.template.md` and `references/epicman/epic.template.md` name `ticket` as an optional frontmatter key, written only from a request.

### Commit message

- R-TICKETKEY-61: The final TODO of `skills/commit/SKILL.md` becomes a rule: the subject ends with ` <ticket>` after the description (`feat(auth): add login SBLF-73`), the value copied verbatim.
- R-TICKETKEY-62: The ticket comes from the story of the commit (named by the task, or whose folder holds the committed documents), else from its epic (nearest folder above holding an `*.epic.md`), read in the file and never copied into the story; else the subject is unchanged.
- R-TICKETKEY-63: A commit covering several stories carries the ticket of their common epic, else no key; never several keys.
- R-TICKETKEY-64: `fixup! <subject>` subjects are not rewritten; no format read by the harness changes.

## Acceptance Criteria

- AC-TICKETKEY-1 : Given une story ou une epic dont le frontmatter porte la clé `ticket`, When `rbc frontmatter check` la lit, Then elle est acceptée sans avertissement; sans clé, ou clé vide, le document reste valide; une valeur avec espace ou virgule (`SBLF 73`, `A,B`) est refusée en nommant la clé.
- AC-TICKETKEY-2 : Given une demande de création ou de mise à jour qui donne un ticket, When storyman ou epicman écrit le document, Then la clé est écrite au frontmatter; un update qui n'en parle pas ne la modifie ni ne l'efface, et aucun agent n'en invente une.
- AC-TICKETKEY-3 : Given un `rbc.yaml` absent ou sans l'option, When une story sans ticket est soumise, Then rien ne change: le ticket est facultatif.
- AC-TICKETKEY-4 : Given l'option active et une story sans ticket, When `storyman submit` tourne, Then il refuse avec « ticket manquant — rien soumis » et n'écrit rien; avec un ticket, la soumission suit son cours.
- AC-TICKETKEY-5 : Given l'option active, When une epic sans ticket avance (création, update, done), Then aucun refus; `rbc config check` rejette une valeur invalide de l'option en nommant la clé.
- AC-TICKETKEY-6 : Given une story ou une epic qui porte un ticket, When la routine propose un message de commit (skill commit, commit de clôture de submit), Then le message porte la clé en fin de ligne d'objet, après la description (`feat(auth): ajoute le login SBLF-73`); la clé de la story prime, sinon celle de l'epic est lue (jamais recopiée), sinon le message ne change pas.
- AC-TICKETKEY-7 : Given les cas limites, When ils sont rejoués, Then une story déjà SUBMITTED ou DONE n'est jamais refusée rétroactivement, mais rouverte par `update` puis resoumise sans ticket elle est refusée (nouvelle soumission); une story créée avant l'activation de l'option n'est refusée qu'à sa prochaine soumission; un update qui demande un ticket vide n'efface pas celui qui existe; la clé de l'epic ne vaut pas ticket de la story pour le refus; l'option n'ajoute aucune vérification à donebot ni aux portes du harnais; aucun appel réseau ni lecture d'un tracker; une epic sans ticket dont les stories en portent ne bloque rien; la clé d'une epic ne se recopie pas dans ses stories.

AC-TICKETKEY-4 cites the French form of the refusal; storyman writes the English form, the two being the same string (R-TICKETKEY-49).

Edge cases to test:

- Option on, a SUBMITTED story without ticket: a submit rerun reports "already done", `storyman done` passes.
- Option on, a story reopened to ACTIVE by `update`, resubmitted without ticket: refused.
- A story created before the option was turned on: refused at its next submit only.
- An update asking for an empty ticket on a story that carries one: the key is unchanged.
- Option on, the epic carries a ticket, the story none: submit refused; a commit of that story carries the epic's key.
- An epic without ticket whose stories carry one: nothing refused, each story commit carries its own key.
- Option on, a story with `ticket:` and no value: refused, the empty value reads as absent.

## Dependencies

- Depends on: project-config (`internal/projectconfig`, the `rbc config` group, the shape of `rbc.yaml`).
- Shares `go/internal/frontmatter/schema.go` and the key list of `frontmatter.go` with epic-done and version-key: the second to land rebases on the key order of the first.

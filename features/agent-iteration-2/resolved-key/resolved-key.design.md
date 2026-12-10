---
lastUpdate: '2026-12-10'
feature: resolved-key
infix: RESOLVEDKEY
status: APPROVED
statusDate: '2026-12-10'
sources: '[story](resolved-key.story.md), [brainstorm](resolved-key.brainstorm.md), [epic](../agent-iteration-2.epic.md)'
---

# Design: the `resolved` key, date of the last resolve

Status note: validated by boss atw

## Goal

The story key `reintegration` becomes `resolved`, written by every storyman run that resolves at least one answered entry; `reintegration` stays readable as its legacy name. The gate before the design becomes `rbc harness check resolved` and dates the brainstorm from git. `lastUpdate` leaves the frontmatter schema, the agents and the documents of rb-compound, and becomes an unknown key like any third-party key. Why: [story](resolved-key.story.md).

## Boundaries

```likec4
specification {
  element package
  element external
  tag modified
}
model {
  boss = external 'agent boss'
  storyman = external 'agent storyman'
  git = external 'git'
  cmdRbc = package 'cmd/rbc' {
    #modified
  }
  frontmattercmd = package 'internal/frontmattercmd'
  harness = package 'internal/harness' {
    #modified
  }
  frontmatter = package 'internal/frontmatter' {
    #modified
  }
  boss -> cmdRbc 'CLI'
  storyman -> cmdRbc 'CLI'
  cmdRbc -> harness 'library'
  cmdRbc -> frontmattercmd 'library'
  frontmattercmd -> frontmatter 'library'
  harness -> frontmatter 'library'
  harness -> git 'CLI'
}
```

- CLI API of module `go` (`rbc`) — modified

Client code: agent `boss` (the gate, Phase 4 step 3 and Phase 5 step 0), agent `storyman` (`frontmatter migrate` before writing the key).

```
rbc harness check resolved <story path>
  exit 0  pass, stdout empty (no brainstorm next to the story: pass)
  exit 1  one stdout line per failed fact: <story path>: <reason> (brainstorm <brainstorm path>)
          reasons, in this order:
            no resolved key | unreadable resolved key | resolved older than brainstorm
            no git history
            story unchanged since brainstorm
  exit 5  invalid use, one stderr line: no path, story not found, unknown check

rbc harness check reintegration <story path>      deleted: unknown check, exit 5

rbc frontmatter check <target> [--json]            exit codes unchanged
  lastUpdate, a third-party key, `resolved` outside a story:  <file>:<line>: warning: unknown-key <key>
  missing-key never names lastUpdate

rbc frontmatter migrate <target> [--dry-run] [--json]   exit codes unchanged
  markers `Dernière mise à jour`, `Last update`, `Date` (brainstorm): line removed from the header zone, no key written
```

- library API of package `internal/harness` in module `go` — modified

Client code: package `cmd/rbc`. `CheckReintegration`, `ReintegrationReason`, `ReintegrationFailure` and their constants are deleted, replaced by:

Types:

```ts
type ResolvedReason = string; // NoResolvedKey, UnreadableResolvedKey, ResolvedOlder, NoGitHistory, StoryUnchanged
type ResolvedFailure = {
  Story: string;
  Brainstorm: string;
  Reason: ResolvedReason;
};
```

Interfaces:

```ts
interface Harness {
  /** <dir>/<name>.brainstorm.md, unchanged */
  BrainstormPath(storyPath: string): string;
  /** failed facts in reason order; empty: pass; error wraps ErrNotStory for a missing path, a directory or a non *.story.md */
  CheckResolved(storyPath: string): [ResolvedFailure[], error];
}
```

Client code, in package `cmd/rbc`:

```ts
import { CheckResolved, BrainstormPath } from 'internal/harness';

const [failures, err] = CheckResolved(path);
if (err) return harnessFail(stdio, exitCheckUsage, err.Error());
for (const f of failures) print(`${given}: ${f.Reason} (brainstorm ${BrainstormPath(given)})`);
return failures.length > 0 ? exitCheckFailed : 0;
```

- library API of package `internal/frontmatter` in module `go` — modified

Client code: packages `internal/harness`, `internal/frontmattercmd`, `internal/bulker` (unchanged use).

Types: `Meta`, `DocKind`, `Presence`, `Reason`, `Document` already known, unchanged.

Interfaces:

```ts
interface Frontmatter {
  /** the 12 known keys in writing order: feature, epic, infix, status, statusDate, commit, branch, resolved, version, dependsOn, owner, sources */
  Keys(): string[];
  /** key, then its legacy names: Aliases("resolved") = ["resolved", "reintegration"]; [key] for any other key */
  Aliases(key: string): string[];
  /** story: resolved and reintegration Optional with any status; lastUpdate Unknown on every kind */
  KeyPresence(kind: DocKind, key: string, status: string): Presence;
  /** resolved and reintegration: a calendar date YYYY-MM-DD, else BadValue */
  Validate(kind: DocKind, key: string, value: string): [Reason, boolean];
  /** a dropped label (Dernière mise à jour, Last update, brainstorm Date): ok with an empty Meta */
  ReadMarker(kind: DocKind, line: string): [Meta, string, boolean];
}

interface Meta { // methods of the existing type; Get, Set, Delete unchanged
  /** value of key, else of its first legacy name present */
  Lookup(key: string): [string, boolean];
}
```

Client code, in package `internal/harness`:

```ts
import { Parse, Validate } from 'internal/frontmatter';

const [doc, , err] = Parse(story);
const [key, present] = doc.Meta.Lookup('resolved');
if (err || (present && !Validate('story', 'resolved', key)[1])) fail(UnreadableResolvedKey);
else if (!present) fail(NoResolvedKey);
```

Guarantees of the three definitions:

- A story carrying `resolved` and `reintegration` reads `resolved`. No rbc writer creates `reintegration`; `Stringify` keeps a read one at the rank of `resolved`.
- An unknown key read without repair is written back byte for byte, after the known keys, in read order: the guarantee given to third-party tools. A `lastUpdate` line of another project moves to the end of the block only when `migrate` rewrites that block.
- The gate never reads the brainstorm frontmatter nor its header markers.
- `bulker resolve` and the relays write `Answer:` lines only, never `resolved`. The `**Last update:**` header of a `.bulk.md` is not a frontmatter key and stays.

The rest of the plugin (agents, skills, references, templates) is prose, without API.

## Technical Constraints

- Go 1.23 (`go.mod`). git ≥ 2.21 for `--format=%cs`; the machine runs 2.39.
- git is run without a shell through the existing `runGit` and `rawGit`, in the story directory, the file passed as `./<name>` after `--`.
- Today is the local date of the machine (`YYYY-MM-DD`); `%cs` is the committer date in the committer's timezone. A one-day gap around midnight across timezones is accepted: the gate works at day granularity.
- `go/bin/` holds the committed executables and `fingerprint.txt`. Every commit that changes Go sources runs `go run ./cmd/build` and commits `go/bin/` with them: agents call `go/bin/rbc`, and the prose naming `check resolved` must never ship beside a binary that only knows `check reintegration`.
- Gate tests build a temporary git repository and set `GIT_COMMITTER_DATE` to fix the brainstorm date.

## Requirements

Frontmatter schema, package `internal/frontmatter`:

- R-RESOLVEDKEY-01: The known keys are the 12 of `Keys()`; `lastUpdate` leaves the key list, the required keys of every kind, the always-quoted keys and the date grammar. Required keys: epic `epic`, `infix`, `version`; story and design `feature`, `infix`, `status`; brainstorm `infix`; fix `owner`, `infix`, `status`.
- R-RESOLVEDKEY-02: `resolved` is optional on a story with any status, a calendar date always single-quoted, written after `branch`; on an epic, a design, a brainstorm or a fix it is an unknown key.
- R-RESOLVEDKEY-03: `reintegration` is the legacy name of `resolved`: on a story, `KeyPresence`, `Validate` and `Meta.Lookup("resolved")` read it as `resolved`; when both are present `resolved` wins. `reintegration` appears in Go only in the legacy table behind `Aliases` and in its test fixture.
- R-RESOLVEDKEY-04: An unknown key, a `lastUpdate` of another project or a third-party key, is read without error, reported by `Check` as `unknown-key` (warning, exit code unchanged) and kept byte for byte by `Stringify`.
- R-RESOLVEDKEY-05: The header markers `Dernière mise à jour`, `Last update` and `Date` of a brainstorm map to no key: `Migrate` removes their line and writes no key, they never raise a conflict, `Check` reports one left beside a block as `bold-marker`.

Gate, packages `internal/harness` and `cmd/rbc`:

- R-RESOLVEDKEY-21: `CheckResolved` replaces `CheckReintegration`, file `resolved.go` (and `resolved_test.go`) replacing `reintegration.go`. Facts and order: the key fact (`no resolved key`, `unreadable resolved key` for an unparsable block or an invalid date, `resolved older than brainstorm`), then `no git history`, then `story unchanged since brainstorm`. No brainstorm: pass.
- R-RESOLVEDKEY-22: The brainstorm date is today when `git status --porcelain -- <brainstorm>` lists the file (modified, staged or untracked), else the output of `git log -1 --format=%cs -- <brainstorm>`, else today (no commit touches it).
- R-RESOLVEDKEY-23: When `git status` fails (no repository, git missing), the fact `no git history` is reported and replaces the date comparison and the unchanged fact; nothing falls back on the brainstorm frontmatter. An absent or invalid key is still reported first.
- R-RESOLVEDKEY-24: "Older" is strict: `resolved < brainstorm date` on the `YYYY-MM-DD` text; a resolve on the day of the brainstorm commit passes.
- R-RESOLVEDKEY-25: The unchanged fact compares the story with its version at the last brainstorm commit, without the block lines of every name of `Aliases("resolved")`, on git proof only, every git doubt abstaining, as today.
- R-RESOLVEDKEY-26: `rbc harness check resolved` keeps the output line, the exit codes 0, 1, 5 and the relative path handling of the former command; the usage line names `resolved`; `reintegration` is an unknown check (exit 5).

Agent prose, through the story's documentation plan:

- R-RESOLVEDKEY-41: storyman writes `resolved: '<today>'` last, once the story is written: at the end of every `update … with brainstorm`, even when nothing was carried; at the end of any other run (`resolve <story>`, each story of `resolve <epic>`, the resolve pass of an update without brainstorm) that carried at least one answered entry into the story, whatever its source. No answered entry: the key is not touched, and a `resolve` leaves the story byte for byte.
- R-RESOLVEDKEY-42: The key is written by one Edit: the `reintegration` line, when present, becomes the `resolved` line; else the `resolved` line is updated, or inserted after `branch` anchored on its neighbour key line; a story carrying both loses its `reintegration` line in the same write. A failed run leaves the key as it was; a story without block is migrated first, and a conflict (exit 3) ends BLOCKED with no key. A status change keeps `resolved`. No SUBMITTED, LANDED or DONE story is rewritten only to rename its key.
- R-RESOLVEDKEY-43: boss runs `harness check resolved` as the gate and the event `rbc:epicman update <epic> : resolved <story>: <key>, <key>`; epicman names that event.
- R-RESOLVEDKEY-44: No agent, skill, template or reference writes `lastUpdate`: `skills/compound-routine/SKILL.md` §Frontmatter, `references/headers.md` (its three `lastUpdate` marker lines), `references/frontmatter.md`, `skills/brainstorm/SKILL.md`, the agents (`bsman`, `epicman`, `fixman`, `tddman`), the story, epic and design templates. `frontmatter.md` states the legacy reading of `reintegration` and the unknown-key guarantee (warning, kept byte for byte, exit 0).
- R-RESOLVEDKEY-45: The Go prose names `resolved`, `CheckResolved` and the git date: `go.archi.md`, `cmd/rbc/rbc.archi.md`, `internal/harness/harness.archi.md` and `README.md`, `internal/frontmatter/frontmatter.archi.md`, the package comment of `internal/harness` (`stopmotive.go`). A `Design:` header citing a path under `features/` keeps its path and its `R-REINTEGRATION-*` keys.

Documents of rb-compound and delivery:

- R-RESOLVEDKEY-61: Delivery order, `go test ./...` green after each step: (1) package `internal/frontmatter` and its tests; (2) packages `internal/harness` and `cmd/rbc`, their tests, `go/bin/` rebuilt; (3) the prose of R-RESOLVEDKEY-41 to 45; (4) last, the removal of `lastUpdate` from the documents, in its own commit `chore(resolved-key): drop lastUpdate from the documents`.
- R-RESOLVEDKEY-62: Step 4 deletes only the `lastUpdate:` line inside the frontmatter block of each `.epic`, `.story`, `.design`, `.brainstorm` and `.fix` document of rb-compound, `__done/` and `__future/` included; a `lastUpdate` in a body, a code fence, a Go test string or a `testdata` fixture stays. The deletion is line-based and idempotent, never a rewrite of the block.
- R-RESOLVEDKEY-63: Control of step 4: `rbc frontmatter check features` saved before and after; the after list equals the before list minus its `unknown-key lastUpdate` warnings; `git diff --numstat` of the commit shows 0 added and 1 deleted line per file; no block line starts with `lastUpdate:`. The control runs again after the IMPLEMENTED flip; a document that regained the key (an agent of the previous installed plugin) is cleaned by a second run of the same deletion.

## Acceptance Criteria

- AC-RESOLVEDKEY-1 : Given un `update … with brainstorm` sur une story avec brainstorm, When il se termine, Then `resolved: '<aujourd'hui>'` est écrite après `branch`, même quand rien n'a été porté (la porte avant le design a besoin de la clé), et `reintegration` n'est plus jamais écrite.
- AC-RESOLVEDKEY-2 : Given un resolve autre que `update … with brainstorm` (`resolve <story>`, `resolve <epic>`, ou la passe d'un `update` sans brainstorm) qui porte au moins une entrée answered, quelle que soit sa source (brainstorm, bulk, relay, `Answer:` en place), When la story est écrite, Then `resolved` vaut aujourd'hui; Given aucune entrée answered, Then la story reste identique octet pour octet, clé comprise.
- AC-RESOLVEDKEY-3 : Given une story qui porte `reintegration`, When le frontmatter, la porte ou un agent la lit, Then la clé se lit comme `resolved` (valeur validée comme une date); au prochain resolve qui l'écrit, `reintegration` disparaît au profit de `resolved`; une story qui porte les deux garde `resolved`; les stories SUBMITTED, LANDED et DONE ne sont pas réécrites.
- AC-RESOLVEDKEY-4 : Given une story avec brainstorm, When la porte avant le design tourne, Then elle vérifie les mêmes faits qu'aujourd'hui (clé absente, illisible, plus ancienne que le brainstorm, story inchangée depuis le brainstorm) sur `resolved`, la date du brainstorm étant celle de son dernier commit git (un brainstorm modifié, ou jamais commité, compte pour aujourd'hui) et non sa `lastUpdate`; sa sortie nomme `resolved`; Given un repo sans historique git, Then elle échoue sur le fait nommé `no git history` (exit 1), sans repli sur le frontmatter.
- AC-RESOLVEDKEY-5 : Given le plugin, When on le lit, Then `agents/storyman.md`, `agents/boss.md`, `agents/epicman.md` (événement `resolved <story>: <key>`), `frontmatter.md`, le template de story, la prose Go (`go.archi.md`, `rbc.archi.md`, `harness.archi.md`, README) et les tests écrivent `resolved`; `reintegration` ne reste que dans la lecture de l'ancienne clé, sa fixture de test, et les documents sous `features/` qui gardent leur historique.
- AC-RESOLVEDKEY-6 : Given les cas limites, When ils sont rejoués, Then une story sans bloc frontmatter est migrée avant l'écriture et un conflit (exit 3) termine BLOCKED sans clé; un changement de status garde `resolved`; une date invalide, `reintegration` comprise, est illisible et le prochain resolve écrit `resolved`; un resolve le même jour que le commit du brainstorm passe la porte (comparaison stricte « plus ancienne »); une epic, un design ou un brainstorm qui porte `resolved` la lit comme clé inconnue; un resolve de story qui échoue laisse la clé comme elle était; une clé inconnue (la `lastUpdate` d'un autre projet, la clé d'un outil tiers) est lue sans erreur, conservée octet pour octet par tout écrivain et signalée par `rbc frontmatter check` en avertissement, exit 0; les tests Go restent verts.
- AC-RESOLVEDKEY-7 : Given le plugin et le code de rbc, When on les lit, Then `lastUpdate` n'est plus requise par le schéma ni écrite par les agents et par `rbc`, et aucun code ne la lit; les documents du projet rb-compound ne la portent plus comme clé de frontmatter, archives comprises; les autres projets gardent la leur sans erreur.

Edge cases to test:

- A story carrying `reintegration: 'pas-une-date'`: the gate reports `unreadable resolved key`.
- A story carrying both keys, `resolved` newer than the brainstorm and `reintegration` older: the gate passes.
- A brainstorm modified and not committed, or never committed: its date is today, a `resolved` of yesterday fails as older.
- A story whose `resolved` equals the day of the brainstorm commit: pass.
- A story and its brainstorm copied outside any git repository: `no git history`, exit 1.
- An epic, a design or a brainstorm carrying `resolved`: `check` reports `unknown-key resolved`, exit 0.
- A story of another project with `lastUpdate` and a third-party key: `check` warns twice, exit 0; `migrate` of that story keeps both lines byte for byte.
- A brainstorm without block whose header carries `**Date :**`: `migrate` removes the line and writes no `lastUpdate`.

## Dependencies

- Depends on: answer-resolve (SUBMITTED), the single verb `resolve` whose name the key takes.
- Epic scope (decided 2026-12-10): the epic's exception for Go harness changes extends to resolved-key, which changes `internal/frontmatter`, `internal/harness`, `cmd/rbc` and their tests: `rbc:epicman update agent-iteration-2 : resolved-key changes the frontmatter schema and the resolved gate of module go` names resolved-key beside answer-resolve in the epic's out-of-scope line and Boundaries.

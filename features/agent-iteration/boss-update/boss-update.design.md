---
lastUpdate: '2026-12-06'
feature: boss-update
infix: BOSSUPDATE
status: IMPLEMENTED
statusDate: '2026-12-06'
commit: 'b223d21'
sources: '[story](boss-update.story.md), [brainstorm](boss-update.brainstorm.md), [epic](../agent-iteration.epic.md)'
---

# Design: boss integrates the user's answers before every run

Status note: validated by boss atw

## Goal

Every run of boss starts with an update: `rbc bulker resolve --if-exists` copies the bulk answers, the integrators fold every filled Resolution of the target, and one `docs(<scope>)` commit records the target's Compound documents. `harness check clean --target` stops refusing those documents, so a hand-written answer no longer blocks the run. Why: [story](boss-update.story.md).

## Boundaries

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: the packages of the plugin. No loop.

  package `agents`  [modified: boss.md]
      │ CLI
      └──────────→ package `rbc` in module `go`  [modified]
                       │ library
                       ├──────→ package `bulker` in module `go`  [modified]
                       │ library
                       └──────→ package `harness` in module `go`  [modified]
```

### CLI API of package `rbc` in module `go` — modified

Client code: `agents/boss.md`, through Bash.

```
rbc bulker resolve <target> --if-exists [--json] [--dry-run]
  bulk on disk    : as today; exit 0, 3 (preflight, nothing written) or 4 (write failure)
  no bulk on disk : exit 0, no source read, nothing written, no bulk created
                    stdout `bulk: none (<bulk path>)`; json `bulk.action: "none"`, every list empty
rbc bulker <target> --if-exists
  exit 1, usage error: `--if-exists applies to resolve only`
rbc bulker resolve <target>               (no flag)
  unchanged: no bulk on disk, it gathers one from the sources

rbc harness check clean [--target <path>[,<path>…]]
  <path>  : a `.story.md`, an `.epic.md`, or a folder holding an `*.epic.md`; relative to the working directory
  stdout  : one refused path per line; a tolerated path is never printed
  exit 0  : no refused path
  exit 1  : refused paths listed
  exit 5  : not a repository, unknown argument, or a <path> that is none of the three (one stderr line)
  no --target : today's behaviour, every tracked path that differs from HEAD is refused
```

Tolerated paths, tracked and differing from HEAD, staged or not:

- story target: `<slug>.story.md`, `<slug>.brainstorm.md`, `<slug>.design.md` in the story's folder, and the fix document of the story's owner (fixman §Resolve the owner: `<epic stem>.fix.md` next to the epic, else `<slug>.fix.md`).
- epic target: every file under the epic folder, at any depth, ending in `.epic.md`, `.story.md`, `.brainstorm.md`, `.design.md`, `.fix.md` or `.bulk.md`; `__done/`, `__future/`, `__chore/` and dotted folders skipped.
- an unmerged path is refused, tolerated document included.

### library API of package `bulker` in module `go` — modified

```ts
type Report // unchanged, version 2
type Options = {
  Cwd: string;
  Today: string;
  DryRun: boolean;
  IfExists: boolean; // new: Resolve with no bulk on disk returns at once
}

interface bulker {
  /** IfExists and no bulk on disk: ExitCode 0, Phase "resolve", Bulk {Path: <bulk path>, Action: "none"}, no source read.
   *  A target refusal keeps exit 1 or 2. Otherwise as today. */
  Resolve(target: string, opts: Options): Report;
  /** ignores IfExists; the CLI refuses the combination */
  Gather(target: string, opts: Options): Report;
}
```

Client code, in package `rbc` (`bulker.Command.Run`, which parses `--if-exists`):

```ts
const report = bulker.Resolve(p.target, { Cwd: c.Cwd, Today: c.Today, DryRun: p.dryRun, IfExists: p.ifExists });
```

### library API of package `harness` in module `go` — modified

```ts
interface harness {
  /** tracked paths that differ from HEAD, staged or not, unmerged included, minus the Compound documents of targets; sorted; empty: clean. Writes nothing.
   *  Errors: ErrNotRepository; *FieldError{Field: "target"} when a target is not a story file, an epic file or an epic folder. */
  CheckClean(dir: string, ...targets: string[]): string[];
}
```

Client code, in package `rbc` (`harnessCommand.checkClean`):

```ts
const f = flags(args, ["--target"], []);
const targets = f["--target"] ? f["--target"].split(",") : [];
const refused = harness.CheckClean(c.dir(), ...targets); // *FieldError → exit 5
refused.forEach(p => stdio.Out.println(p));
return refused.length > 0 ? exitCheckFailed : 0;
```

### agent API of package `agents` (`boss`) — modified

An agent's API is its request and its final message.

```
boss update <target> [on <branch>]
  <target> : an epic or a story, resolved as Phase 2 Target
  runs     : Phase 1, Target, the update chain, its commit, the report; nothing else
  refused  : a mode word, `until`, `deliver`, `new story`
             `boss refused: update takes a target and on <branch> only.`
```

Order of every other run, every mode: Target (read only) → `harness check clean --target <target paths>` → branch → `harness write` (atw, pmf) → update → Pick → phases. pmf: Pick of the epic first, read only, then the same order. `new story <name>`: target is the named epic, else no `--target` and no update.

Update chain, epic target:

1. `rbc bulker resolve <epic folder> --if-exists --json`; exit other than 0 stops the update.
2. Grep, in the target's story, brainstorm, design and epic documents, the lines `- Resolution:` followed by text; the bulk is not read. None, and no Compound document of the target differs from HEAD: update ends, `nothing to integrate`, no agent, no commit.
3. A story or a brainstorm carries one: `rbc:storyman update <epic> with brainstorms`.
4. Each design that carries one: `rbc:designman update <story> : fold the resolved entries`.
5. The epic carries one: `rbc:epicman update <epic> : fold the resolved entries`.
6. A bulk on disk and an integrator ran: `rbc bulker <epic folder>`, the bulk resynced with the folds.
7. Commit, see R-BOSSUPDATE-44.

Story target: no bulker; step 2 on the story, its brainstorm and its design; `rbc:storyman update <story> with brainstorm` (without `with brainstorm` when no brainstorm exists), step 4, step 7. Several named stories: the same per story, one commit.

Report, the line under the header of Phase 8 (and the whole report of `boss update`):

```
Update: nothing to integrate
Update: storyman, designman landing-page, epicman — commit 4f2a9c1
Update stopped: bulker exit 3 — <first refused key and label> — nothing committed
```

In atw and pmf a stopped update adds `Stopped: motive 7 — <target> — update: <step>: <cause>`: motive 7, the run stop, already covers an agent BLOCKED and a failed check; no new motive.

## Technical Constraints

- Go 1.23, no cgo. A change under `go/` rebuilds the five committed executables, `cd go && go run ./cmd/build build`; `go run ./cmd/build check` then passes on the fingerprint.
- `CheckClean` stays read-only: `git status` and the file system, no state file.
- `git status --porcelain` prints paths relative to the worktree root with `/`; target paths are compared in that form on every platform, Windows included.
- `--target` takes a comma list like `--dropped`: Compound slugs are kebab-case, a comma never appears in a target path.

## Requirements

Bulker:

- R-BOSSUPDATE-01: `bulker resolve --if-exists` with no bulk on disk exits 0, reads no source, writes nothing and creates no bulk.
- R-BOSSUPDATE-02: with a bulk on disk, `--if-exists` changes nothing: partial copy, source wins over the bulk (`answered-in-source`), entry gone from its source (`not-in-source`), exits 3 and 4, as today.
- R-BOSSUPDATE-03: `--if-exists` on a gathering is a usage error, exit 1; it combines with `--json` and `--dry-run`.

Clean check:

- R-BOSSUPDATE-21: `harness check clean --target` lists and fails only on paths outside the tolerated set of §Boundaries; without `--target` it behaves as today.
- R-BOSSUPDATE-22: a story target tolerates its story, brainstorm, design and the fix document of its owner; an epic target tolerates the epic, bulk, fix, story, brainstorm and design documents under its folder.
- R-BOSSUPDATE-23: an unmerged path is always refused.
- R-BOSSUPDATE-24: a target that is not a story file, an epic file or an epic folder is exit 5, one stderr line, nothing on stdout.

Boss:

- R-BOSSUPDATE-41: every run of boss, rloq, atw and pmf, runs the update chain after `harness write` and before Pick and any other agent; pmf runs it once per run, on the picked epic, before step 1.
- R-BOSSUPDATE-42: Phase 1 step 2 runs `harness check clean --target` on the target paths, after Target; its exits keep today's messages.
- R-BOSSUPDATE-43: the chain runs the steps of §Boundaries in order and launches only the integrators whose documents carry a filled Resolution; a story target runs no bulker.
- R-BOSSUPDATE-44: the commit holds every Compound document of the target that differs from HEAD at the end of the chain, answer or not: a hand-edited document with no filled Resolution is committed with no agent launched; "nothing to integrate" means no filled Resolution and no such document. Before the commit: `harness check clean --target` again, exit 0 required; `harness check doc` on each story and design an agent wrote; staged by explicit path, deletion of the bulk included; `docs(<epic>): integrate answers`, `docs(<story>): integrate answers` for a story target.
- R-BOSSUPDATE-45: a step that fails (bulker exit other than 0, an agent BLOCKED or NEEDS_CONTEXT, `harness check doc` exit 1, `harness check clean` exit 1 before the commit) stops the run: no commit, no relaunch, changes left in the tree, the cause in the report.
- R-BOSSUPDATE-46: the update sorts and signs no entry; entries born in its folds wait for the phases of their story.
- R-BOSSUPDATE-47: in atw, the prompts of the update's storyman and designman carry `Mode: atw` on line 1; a `Concerns:` key they return is decided when its story advances, not in the update.
- R-BOSSUPDATE-48: pmf launches `rbc:storyman` and `rbc:designman` in its update only; the rest of pmf keeps epicman and tddman.
- R-BOSSUPDATE-49: `boss update <target>` runs Phase 1, Target, the chain and its commit, then reports; no `harness write`, no push, no story phase, in any mode.
- R-BOSSUPDATE-50: a bulk answer of a story target is counted by the next run on its epic; the story target never copies it.

Retired rules:

- R-BOSSUPDATE-61: `agents/boss.md` drops the sentence that boss never runs bulkman nor bulker, the sentence that a bulk answer counts after the user's resolve, and `rbc:bulkman` from the agents boss names without launching; §Input gains `boss update`.
- R-BOSSUPDATE-62: `skills/compound-routine/SKILL.md` drops the sentence that boss never runs bulkman and says boss resolves the bulk at the start of every run.

## Acceptance Criteria

- AC-BOSSUPDATE-1 : Given un bulk dont des Resolutions sont remplies, When `boss <epic>` démarre, en rloq, en atw ou en pmf (pmf : pour chaque épique choisie, avant ses stories), Then la chaîne update tourne avant tout autre travail : réponses copiées dans les stories, brainstorms, designs et l'épique, intégrées dans les stories (brainstorms compris), les designs concernés et l'épique, puis un commit `docs(<epic>): ...`.
- AC-BOSSUPDATE-2 : Given une épique sans bulk, When la chaîne update tourne, Then `bulker resolve --if-exists` sort 0 sans rien écrire ni créer de bulk, et le reste de la chaîne traite les réponses écrites directement dans les documents.
- AC-BOSSUPDATE-3 : Given des documents Compound de la cible modifiés et non commités (story, brainstorm, design, fix pour une cible story ; ceux de l'épique, bulk et épique compris, pour une cible épique), When boss démarre, Then `harness check clean` ne les refuse pas et le commit update les inclut tous, même celui qui ne contient aucune réponse ; tout autre chemin modifié reste refusé, et seul lui est nommé.
- AC-BOSSUPDATE-4 : Given `boss update <epic>` seul, When il tourne, Then seule la chaîne update et son commit s'exécutent, aucune story n'est lancée.
- AC-BOSSUPDATE-5 : Given un run rloq arrêté sur une question, When l'utilisateur répond dans le bulk puis relance la même requête, Then la réponse est comptée dès ce run, sans `rbc:bulkman resolve` lancé par l'utilisateur.
- AC-BOSSUPDATE-6 : Given le plugin, When on lit `agents/boss.md` et `skills/compound-routine/SKILL.md`, Then ils ne disent plus que boss ne lance ni bulkman ni bulker, qu'une réponse du bulk compte après le resolve de l'utilisateur, ni que bulkman est un agent que boss nomme sans lancer.
- AC-BOSSUPDATE-7 : Given les cas limites, When ils sont rejoués, Then rien à intégrer : aucun agent lancé, pas de commit, et un second run juste après ne change rien ; un bulk où seules certaines Resolutions sont remplies copie celles-ci et laisse les autres en attente ; une Resolution remplie à la fois dans le bulk et dans le document, avec deux textes, garde celle du document et abandonne l'entrée du bulk ; une entrée du bulk dont la question a disparu de sa source quitte le bulk sans rien copier ; un bulk illisible (sortie 3) arrête boss avec la cause, rien d'intégré ensuite ; une étape de la chaîne en échec : pas de commit, cause rapportée, changements laissés dans l'arbre ; en pmf sur plusieurs épiques, chacune a son update et son commit avant ses stories.

Edge cases to test:

- Nothing filled, tree clean: no agent, no commit; a second run right after writes nothing.
- A first run that folded answers, then a second run: nothing written, the bulk already resynced.
- A bulk partly filled: the filled entries copied, the others pending in the bulk.
- The same entry answered in the bulk and in its document with two texts: the document's kept, the bulk entry dropped.
- A bulk entry whose question left its source: it leaves the bulk, nothing copied.
- An unreadable bulk, exit 3: boss stops with the cause, no integrator launched.
- designman BLOCKED after storyman wrote: no commit, the story's changes left in the tree, the cause reported.
- A dirty story, a dirty brainstorm and one dirty source file: refused, only the source file named.
- A dirty Compound document of another epic: refused.
- An unmerged story of the target: refused.
- A hand-edited story with no answer: committed by the update, no agent launched.
- A story target whose answer sits in the epic's bulk: not copied; counted by the next run on the epic.
- pmf over two epics in two runs: each run has its own update and commit before step 1.

## Dependencies

- Blocks: boss-prepare, which runs `boss update` and extends `harness check clean --target` with a class per path.

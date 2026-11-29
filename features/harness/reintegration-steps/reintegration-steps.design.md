---
lastUpdate: '2026-11-28'
feature: reintegration-steps
infix: REINTEGRATION
status: IMPLEMENTED
statusDate: '2026-11-28'
commit: '9e1b409'
sources: '[story](./reintegration-steps.story.md), [brainstorm](./reintegration-steps.brainstorm.md), [epic](../harness.epic.md), [decision log](../decisions-and-questions.md)'
---
# Design: reintegrating a brainstorm is a marked pipeline step

Status note: validated by boss atw

## Goal

`rb-compound:storyman update <story> with brainstorm` ends by writing `reintegration: '<today>'` in the story's frontmatter, and names the answers the epic must carry; the Boss launches epicman for them in the same step, and never launches designman while the key is absent or older than the brainstorm. The Go package `frontmatter` learns the key as an optional `.story` key, always single-quoted. Why: [story](./reintegration-steps.story.md).

## Boundaries

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: the skills of the plugin and the package of module `go`.
  The dotted arrow is future (B7, other epic).

  skill `boss-method`
  [modified: SKILL.md Phases 2, 4, 5; references/atw.md]
      │                         │
      │ library (prompt,        │ library (prompt,
      │ report line)            │ event)
      ↓                         ↓
  skill `storyman-method`     skill `epicman-method`
  [modified: with brainstorm] [modified: Mode 2]
      │
      │ writes the key, read back by the Boss
      ↓
  `.story` frontmatter, key `reintegration`  [modified]
      ↑
      │ library (Parse, Stringify, Check)
      │
  package `internal/frontmatter` in module `go`  [modified]
      ·
      · library (Meta.Get)
      ·
  reintegration-check (B7, harness-mechanics)  [future]
```

No arrow from storyman or epicman to `boss-method`: they read no file of it. storyman also calls the unchanged CLI `rb-compound frontmatter migrate` on a story with no frontmatter block. `skills/compound-routine/references/frontmatter.md` and `story.template.md` describe the key, they are not client code. Which answers the Boss may sign in ATW stays in `atw.md` §Decision protocol (rloq-atw); this story carries every answer storyman folds, whoever signed it.

### file API of the `.story` frontmatter — modified

Client code: storyman (writer), the Boss (Phase 2, Phase 5), package `internal/frontmatter`, B7.

```
reintegration: 'YYYY-MM-DD'   # optional, any status; absent = step not done
```

Invariants:

- Written by storyman only, at the end of an update `with brainstorm` (integration-only form included) where `<feature>.brainstorm.md` exists; never written without a brainstorm.
- Value: the date of the run, even when nothing was folded. A rerun changes nothing but the date.
- Not a status key: a status change (`compound-routine` §Frontmatter, `done`, `submit`) removes `statusDate`, `commit` and `branch`, never `reintegration`.
- Writing order: after `branch`, the status keys staying contiguous: `…, status, statusDate, commit, branch, reintegration, version, …`. No bold marker maps to it: a `**Réintégration :**` line stays body text.
- A story with no frontmatter block: storyman first runs `rb-compound frontmatter migrate <feature directory>`, then writes the key; a migration conflict (exit 3) ends the run BLOCKED. No story is exempt from the gate.

### library API of skill `boss-method` — modified

Client code: the Boss, in normal, rloq and ATW runs.

```ts
type IsoDate // 'YYYY-MM-DD', compared as text
type Key     // `Gap-<INFIX>-<n>` | `OQ-<INFIX>-<n>`
type StoryMeta = { status: string; reintegration?: IsoDate }  // …
type BrainstormMeta = { lastUpdate?: IsoDate }  // key, or the `**Date :**` marker

interface ReintegrationGate {
  /** true without a brainstorm; otherwise reintegration present and >= brainstorm.lastUpdate;
   *  a brainstorm with no readable date: reintegration present */
  done(story: StoryMeta, brainstorm?: BrainstormMeta): boolean;
}
```

Changes to `SKILL.md`, read with the routine's Read rule (key, else marker):

- Phase 2, Where each story stands: a row right after the SUBMITTED row, `brainstorm present and the gate not done → Phase 4, storyman update step`. The later row `brainstorm present → Phase 4, storyman update step` becomes `→ Phase 5`. The sentence « compares no date » becomes « compares one pair of dates, the gate ».
- Phase 4 step 3: the step runs with no question in every mode. When storyman's `epicman update:` line names keys, the Boss runs `rb-compound:epicman update <epic> : reintegration <story>: <key>, <key>` before step 4 and before Phase 5. A story outside any epic launches no epicman.
- Phase 5, before step 1 and before any `designman update`: the gate. Not done → back to Phase 4 step 3, one more storyman call; still not done, the story is treated as an agent BLOCKED (rloq stop; ATW motive 7 under the relaunch rule of D10).
- `references/atw.md` §Mandatory updates: the line « The reintegration step, as the reintegration-steps story defines it » points to Phase 4 step 3 and the Phase 5 gate of `SKILL.md`.
- Untouched: §Sorting Open Questions and `atw.md` §Decision protocol (rloq-atw).

Client code, the Boss resuming a story:

```ts
const story = readMeta(storyPath);           // routine §Frontmatter Read
const bs = exists(bsPath) ? readMeta(bsPath) : undefined;
if (story.status !== "SUBMITTED" && bs && !gate.done(story, bs)) {
  return phase4Step3(storyPath);             // storyman update with brainstorm
}
```

### library API of skill `storyman-method` — modified

Client code: the Boss (Phase 4 step 3), `storyman update <epic> with brainstorms`.

Final message of an update `with brainstorm`, one more line in every mode (after `Status:` and `Concerns:` in ATW):

```
epicman update: none | <key>, <key>
```

Integration-only output, the same field appended:

```
integrated: <keys> | pending: <keys> | designman update: none | <feature> — <why> | epicman update: none | <keys>
```

Invariants:

- A key is listed when its folded answer changes a block of the story's `## Boundaries`, or contradicts a line of the epic's `## Décisions structurantes` / `## Structuring decisions`. Any other answer: not listed.
- The folded answer is rewritten into the AC, context and Boundaries it touches; the brainstorm's text is never pasted. An answer contrary to an AC corrects that AC. The folded entry leaves the brainstorm, a pending entry stays.
- The key is written last, once the story is written; a failed run leaves the key as it was.
- A story with no frontmatter block is migrated first (`rb-compound frontmatter migrate <feature directory>`); a conflict ends the run BLOCKED, key not written.
- `update <epic> [Bn] with brainstorms` relays each story's `epicman update:` field in its report and launches no epicman (its rule stands).

### library API of skill `epicman-method` — modified

Client code: the Boss, Phase 4 step 3.

```
rb-compound:epicman update <epic> : reintegration <story>: <key>, <key>
```

Invariants:

- Mode 2 takes this event: per key, one dated structuring decision ending `Réf : <key>` / `Ref: <key>`; the `## Boundaries` sketch is updated when the epic draws the boundary the answer moved. Nothing moves between To do and Done.
- The refusal « awaiting user validation — nothing logged » applies to implementation events only; a reintegration event carries a decision, not an implementation.
- Writes `lastUpdate`, nothing else outside these lines.

### library API of package `internal/frontmatter` in module `go` — modified

Client code: `internal/frontmattercmd` (`check`, `migrate`), `internal/bulker`; later B7. Signatures unchanged; the schema data changes.

```go
Keys() []string                                    // 15 keys, "reintegration" after "branch"
KeyPresence("story", "reintegration", anyStatus)   // Optional, every status, "" included
KeyPresence(otherKind, "reintegration", s)         // Unknown: epic, design, brainstorm, fix
Validate(kind, "reintegration", v)                 // ok on a real YYYY-MM-DD, else BadValue
Stringify(doc)                                     // writes reintegration: 'YYYY-MM-DD'
```

Client code, B7 (sketch):

```go
import "github.com/robusta-build/rb-compound/go/internal/frontmatter"

doc, _, err := frontmatter.Parse(storyText)
date, marked := doc.Meta.Get("reintegration")
```

Invariants:

- Same date grammar as `statusDate`; same always-quoted rule as `statusDate`: an unquoted `reintegration: 2026-11-28` is written back quoted.
- Not in `carriedBy`: its presence never depends on `status`.
- No bold marker in `ReadMarker`; `Migrate` neither creates nor removes the key.
- An `unknown-key` `Raw` line written before this change reads as known and is rewritten in the canonical form.

## Technical Constraints

- Go 1.23 toolchain, standard library and the existing `go.yaml.in/yaml/v3` only; no new dependency.
- The skills are prompts in English; the date comparison is a text comparison of two `YYYY-MM-DD` values, no clock or git date.
- `bulker resolve` does not touch a source's `lastUpdate`: an answer it copies after the key is routed by the existing Phase 2 rule « an answer found in one of its documents goes to its owner », not by the gate.

## Requirements

Prompt:

- R-REINTEGRATION-01: Phase 4 step 3 runs `storyman update <story> with brainstorm` with no question to the human, in normal, rloq and ATW runs.
- R-REINTEGRATION-02: storyman ends every update `with brainstorm` on an existing brainstorm by writing `reintegration: '<today>'`, pending entries or not, migrating a story with no frontmatter block first; never without a brainstorm.
- R-REINTEGRATION-03: storyman rewrites the AC, context and Boundaries an answer touches, corrects an AC the answer contradicts, and deletes the folded entry from the brainstorm.
- R-REINTEGRATION-04: storyman's final message carries `epicman update: none | <keys>`, listing the answers that change a story Boundaries block or contradict an epic structuring decision.
- R-REINTEGRATION-05: the Boss runs `epicman update <epic> : reintegration <story>: <keys>` in the same step, before design, when that line names keys; never otherwise.
- R-REINTEGRATION-06: epicman Mode 2 logs each key of a reintegration event as a dated structuring decision ending `Réf : <key>`, updates the sketch it draws, and does not refuse it as an unvalidated implementation.
- R-REINTEGRATION-07: the gate is done without a brainstorm, or when `reintegration` is on or after the brainstorm's `lastUpdate`; a brainstorm with no readable date needs only the key's presence (`frontmatter check` reports the missing `lastUpdate`).
- R-REINTEGRATION-08: the Boss reads the gate in Phase 2 routing and before every designman call; not done, it goes back to Phase 4 step 3; still not done after one more storyman call, the story is an agent BLOCKED.
- R-REINTEGRATION-09: `atw.md` §Mandatory updates cites Phase 4 step 3 and the Phase 5 gate instead of this story.

Go:

- R-REINTEGRATION-21: `reintegration` is the fifteenth known key, written after `branch`.
- R-REINTEGRATION-22: optional on a `.story` at every status, unknown on every other kind.
- R-REINTEGRATION-23: its value follows the `statusDate` grammar; another value is `bad-value`.
- R-REINTEGRATION-24: `Stringify` always writes it between single quotes.

## Acceptance Criteria

- AC-REINTEGRATION-1 : Given un brainstorm contenant des réponses, When le Boss avance, Then la réintégration dans la story est une étape du pipeline, lancée sans question à Nicolas, en mode normal, rloq comme en ATW ; seul le design s'arrête sur une RLOQ en attente
- AC-REINTEGRATION-2 : Given une story réintégrée, When on la relit, Then ses critères d'acceptance, son contexte et ses boundaries sont cohérents avec les réponses, réécrits et non recopiés du brainstorm, et l'entrée intégrée a disparu du brainstorm
- AC-REINTEGRATION-3 : Given l'étape terminée, When on ouvre la story, Then la clé `reintegration` de son frontmatter porte la date de la réintégration ; l'étape est faite quand cette date est égale ou postérieure à celle du brainstorm, un brainstorm du même jour que la clé comptant comme réintégré
- AC-REINTEGRATION-4 : Given une réponse de story qui change un bloc `## Boundaries` de la story ou contredit une ligne de `## Décisions structurantes` de l'épique, When la story est réintégrée, Then storyman nomme cette réponse dans son rapport, le Boss lance epicman dans la même étape, avant le design, et la décision cite sa clé `Réf : <clé>` ; une autre réponse ne relance pas epicman
- AC-REINTEGRATION-5 : Given un brainstorm dont la réintégration n'est pas marquée faite (clé absente ou antérieure au brainstorm), When le Boss atteint la phase design, Then il ne lance pas designman et revient à l'étape de réintégration
- AC-REINTEGRATION-6 : Given les cas limites, When ils sont rejoués, Then un brainstorm sans réponse, ou dont toutes les entrées sont en attente, laisse la story intacte, les entrées restent dans le brainstorm et la clé marque l'étape faite ; une réponse contraire à un critère corrige ce critère ; une story déjà SUBMITTED rouverte renvoie son design à DRAFT ; un nouveau brainstorm écrit après la date de la clé remet l'étape à faire ; une story sans brainstorm, avec des réponses dans ses propres questions, ne porte pas la clé et ne bloque pas designman ; une RLOQ encore vide reste en attente et ne bloque pas l'étape
- AC-REINTEGRATION-7 : Given une `.story` dont le frontmatter porte `reintegration: 'AAAA-MM-JJ'`, When le paquet Go `frontmatter` la lit, la vérifie ou la réécrit, Then la clé est connue, sans avertissement de clé inconnue, et sa date est conservée entre guillemets simples

Edge cases to test:

- A story in flight before this change, with a brainstorm, an APPROVED design and no key: one storyman pass writes the key, then Phase 6; a `designman update:` field sends the design back to DRAFT first.
- A brainstorm rewritten the same day as the key: counts as reintegrated (AC-REINTEGRATION-3).
- A brainstorm entry signed `lgtm (boss)` on a later day bumps the brainstorm's `lastUpdate`: the step is to do again.
- A rerun on a reintegrated story with nothing new: only the date of the key changes.
- A DONE story carrying the key: `Stringify` keeps it, quoted, after `branch`; a status change keeps it.

## Dependencies

- Depends on: atw-instructions (B3, submitted), for `atw.md` §Mandatory updates and the `Status:` line of the final message.
- Shares `skills/boss-method/SKILL.md` with rloq-atw (B4): this story writes Phases 2, 4, 5 and `atw.md` §Mandatory updates; rloq-atw writes §Sorting Open Questions and `atw.md` §Decision protocol.
- Blocks: reintegration-check (B7, `harness-mechanics`), which reads the key and adds the check only.

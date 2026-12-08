---
lastUpdate: '2026-12-08'
feature: lean-epic
infix: LEANEPIC
status: IMPLEMENTED
statusDate: '2026-12-08'
commit: 'fe33672'
sources: '[story](lean-epic.story.md), [brainstorm](lean-epic.brainstorm.md), [epic](../agent-iteration-2.epic.md)'
---

# Design: Short epic file

Status note: validated by boss atw

## Goal

The epic becomes an index: `## Fait` / `## Done` and `## À faire` / `## To do` carry one line per story, its status derived from the story; delivery history and hand-offs move into the stories, and `## Stories de l'epic` disappears. boss stops reading `decisions-and-questions.md` in routine and keeps appending to it. Prose only: `agents/`, `references/`, `skills/compound-routine/`, `README.md`; no Go change. Why: [story](lean-epic.story.md).

## Boundaries

```
  Arrow = reads, from client code to the API it uses.
  Zoom: the packages of app rbc. No loop.

  agent boss ─────┐
  agent storyman ─┼──reads <epic>.epic.md──→ agent epicman [modified]
  agent donebot ──┘                                │
                                                   │ library
  package `agents` [modified] ──library──→ package `compound-routine`
                                           [modified] (headers.md)

  module `go` (harness) ──reads──→ decisions-and-questions.md (unchanged)
```

The register keeps its format: `harness.ReadRegister` (`go/internal/harness/register.go`) parses it with one regex and flags duplicate numbers and duplicate `atw <key>` lines. No Go code parses the epic sections; only bulker testdata carries the old headings, and it stays.

### CLI API of agent `epicman` in package `agents` — modified

Invocations unchanged: `rbc:epicman <epic>`, `rbc:epicman update <epic> : <event>`, `rbc:epicman done <epic>`. What changes is the document they write.

Types:

```ts
type LineStatus = 'not-ready' | 'ready' | 'brainstorm' | 'design-file' | 'submitted' | 'done';

type StoryLine = {
  slug: string;        // head of the line, the link text when linked
  link?: string;       // relative path of the story; `__done/<slug>/…` once archived; absent for a story to write
  goal: string;        // 20 words at most
  status: LineStatus;  // derived from the story, which is authoritative
  details?: string[];  // indented sub-bullets, only on a line without story file, outside the 20 words
};

type EpicIndex = {
  done: StoryLine[];   // `## Fait` | `## Done`: status submitted or done, in delivery order
  todo: StoryLine[];   // `## À faire` | `## To do`: the four other statuses, in run order
};
```

Line grammar, the same in both series; the status words are never translated:

```
- [<slug>](<path>) — <goal, 20 words at most> — <status>
- <slug> — <goal, 20 words at most> — not-ready
  - <hand-off or pmf detail, outside the 20 words>
```

Writes, per mode:

```
every mode   old-format epic: migration first (R-LEANEPIC-21), then the mode
             each line status that differs from its story is rewritten (R-LEANEPIC-26)
mode 1       the whole index; facts and hand-offs → story `## Décisions` / `## Decisions`
mode 2       submit event: the line moves to the end of Fait, status submitted
             reintegration event: structuring decision, unchanged
mode 3       status word `done` on each line whose story passes; nothing else
stdout       report unchanged, plus one line per fact or hand-off left in the epic
```

Client code, boss Pick (`agents/boss.md` §Phase 2):

```ts
const todo = epicIndex(epicPath).todo;               // À faire lines, in order
for (const line of todo) {
  const story = line.link ?? `${epicDir}/${line.slug}/${line.slug}.story.md`;
  if (!exists(story)) launch(`rbc:storyman ${line.slug} : ${textOf(line)}`);  // line + sub-bullets
  else run(story);                                   // status read in the story file, never in the line
}
```

### library API of package `compound-routine` in app `rbc` — modified

`references/headers.md`, read by every agent that reads or writes an epic.

```ts
type EpicMarkers = 'epicLastUpdate' | 'contextArchitecture' | 'done' | 'todo'
                 | 'structuringDecisions' | 'todoWord' | 'outOfScope' | 'dependsBlock'; // …
type LegacyEpicMarkers = 'storiesOfEpic' | 'storyStates' | 'storyToWrite' | 'storyWritten'
                       | 'storyWrittenNotStarted' | 'implementedAwaiting' | 'blockedBy' | 'blockedByX';
type SharedLineStatus = LineStatus;  // §Shared, identical in both series
```

Legacy markers are read (migration, boss Pick on an old epic), never written.

## Technical Constraints

- `decisions-and-questions.md`: format frozen, read by `harness.ReadRegister` for the merge gate (`gate.go`) and the replay report (`replay_report.go`). A D number reused or an `atw <key> — <file>` line written twice is a register problem the gate reports.
- Epics of other projects stay in the old format until the next epicman write; every reader accepts both formats until then.
- `headers.md`: a French form is copied byte for byte; a marker moved to the legacy list keeps its key and its text.
- The Go suite is not touched: `go test ./...` from `go/` stays green.

## Requirements

Epic format:

- R-LEANEPIC-01: `## Fait` / `## Done` and `## À faire` / `## To do` carry one line per story, `[<slug>](<path>) — <goal> — <status>`, the goal 20 words at most; a story to write is `<slug> — <goal> — not-ready`, without link.
- R-LEANEPIC-02: The status is one of `not-ready`, `ready`, `brainstorm`, `design-file`, `submitted`, `done`; Fait holds `submitted` and `done`, À faire the four others. `landed` and the old states (`en cours / prête / …`) are never written.
- R-LEANEPIC-03: The status derives from the story, first match wins: no story file → `not-ready`; under `__done/` or DONE → `done`; SUBMITTED or LANDED → `submitted`; a pending RLOQ (`- Rloq: true`, empty Resolution) in the story, its brainstorm or its design → `not-ready`; a design file → `design-file`; a brainstorm → `brainstorm`; otherwise `ready`. A line without story file moved to Fait by a pmf run reads `submitted`.
- R-LEANEPIC-04: The epic carries no delivery history: no dated Done bullet, no « Faits établis le … » or « Faits vérifiés le … » block, no `## Stories de l'epic` / `## Stories of the epic`. Date and commit live in the story's `statusDate` and `commit`; `submitted with fix <key>` lives in the story's Decisions only.
- R-LEANEPIC-05: A story archived in `__done/` keeps its line, linked `__done/<slug>/<slug>.story.md`; a story in `__future/` has no line, and an existing line pointing there is removed.
- R-LEANEPIC-06: À faire keeps its run order; a line entering Fait goes to its end; a reopened story (SUBMITTED back to ACTIVE) returns to the end of À faire.
- R-LEANEPIC-07: The detail of a line without story file that exceeds 20 words (a hand-off, a pmf item spec) sits in indented sub-bullets under the line, outside the count.

epicman, `agents/epicman.md` and `references/epicman/epic.template.md`:

- R-LEANEPIC-21: Any write on an epic in the old format starts with the migration: Fait and À faire rewritten as lines, the links and goals of `## Stories de l'epic` merged into them, that section deleted, the non-story À faire items moved per R-LEANEPIC-22.
- R-LEANEPIC-22: Each history fact and each hand-off that names a written story outside `__done/` becomes a line `- YYYY-MM-DD — <fact>. Why: <reason, or moved from the epic>.` appended to that story's `## Décisions` / `## Decisions`, created in template order when absent; epicman writes nothing else in the story. A fact of an archived story stays in the epic and the report names it. A fact naming no story is condensed into the Context when still true, deleted when stale.
- R-LEANEPIC-23: A line over 20 words is cut; the cut detail goes to the story per R-LEANEPIC-22, or to sub-bullets per R-LEANEPIC-07 when no story file exists.
- R-LEANEPIC-24: Mode 2, submit event: the story's line moves to the end of Fait with `submitted`, no date, no commit. A line already in Fait gets its status resynced only: the call is idempotent. New work found along the way becomes a `not-ready` line without link, or a Decisions line of the story it concerns.
- R-LEANEPIC-25: Mode 3 writes `done` on the line of each story that passes, nothing else of the epic.
- R-LEANEPIC-26: Every epicman write rewrites a line status that differs from its story, and nothing else of that line.
- R-LEANEPIC-27: The golden rules allow the writes of R-LEANEPIC-22 besides the `.epic.md`, the status keys and `dependsOn`; nothing under `__done/` is written.
- R-LEANEPIC-28: `epic.template.md` loses `## Stories of the epic`; Done and To do state the line grammar, the statuses and three example lines, one without link.

storyman and donebot:

- R-LEANEPIC-41: `storyman submit` step 4: a line linking the feature in Fait means the step already ran; success is that line with `submitted`. The sentence on a second bullet is removed.
- R-LEANEPIC-42: A story created from a line without link takes the line text and its sub-bullets as context; epicman removes the sub-bullets at its next pass once the story file exists.
- R-LEANEPIC-61: donebot, archiving a story, rewrites the link of its epic line to `__done/…` and its status to `done` in the same edit.
- R-LEANEPIC-62: donebot criterion `epic`: a line in Fait links the feature, status `submitted` or `done`. §3 unchanged: the epic is archived when every story is under `__done/` and À faire is empty.

boss, `agents/boss.md`:

- R-LEANEPIC-81: Pick: the stories of an epic are the À faire lines in order; a link gives the story path, a line without link gives the slug at its head, a legacy `story to write` line too. Phase 3 launches `rbc:storyman <slug> : <line text and its sub-bullets>`.
- R-LEANEPIC-82: pmf step 3: the À faire line, its sub-bullets and the epic's Boundaries are the spec.
- R-LEANEPIC-83: In routine, boss never reads `decisions-and-questions.md`: no Read, no `cat`, no excerpt. A NEEDS_CONTEXT is answered from the story, the epic or the code.
- R-LEANEPIC-84: Appending a `D<n>` line uses two grep lookups whose output is a number, never a decision text: the highest `D` number, and the count of `— atw <key> — <file> —` lines (a count above 0 means decided).
- R-LEANEPIC-85: boss reads the register in three cases only: a contested decision (Nicolas names a decided key or a `D<n>` line, or a sub-agent contests a signed entry), a stop on a motive (the stop report), a replay (§Replay of an epic).
- R-LEANEPIC-86: The append itself is unchanged: Golden Rule 3, §Decision register template, cost, confidence and rules.

Routine and README:

- R-LEANEPIC-101: `headers.md` §Epic: `storiesOfEpic`, `storyStates`, `storyToWrite`, `storyWritten`, `storyWrittenNotStarted`, `implementedAwaiting`, `blockedBy`, `blockedByX` move to a legacy list, read only; the six statuses enter §Shared.
- R-LEANEPIC-102: `skills/compound-routine/SKILL.md` §Epic and `README.md` state the line format and the statuses; no `landed` for an epic line. The story statuses (`LANDED` reads `SUBMITTED`) are unchanged.
- R-LEANEPIC-103: No file under `go/` changes, testdata included.

## Acceptance Criteria

- AC-LEANEPIC-1 : Given une epic, When epicman l'écrit ou la met à jour, Then Fait et À faire portent une ligne par story avec lien, 20 mots au plus et un statut parmi `not-ready`, `ready`, `brainstorm`, `design-file`, `submitted`, `done`, , la story à écrire s'écrit `<slug> — <but> — not-ready` sans lien, et la section `## Stories de l'epic` n'existe plus.
- AC-LEANEPIC-2 : Given `decisions-and-questions.md`, When boss tourne en routine, Then il ne le lit pas ; il ne le lit que pour une décision contestée, un arrêt ou un rejeu ; il y ajoute toujours ses décisions.
- AC-LEANEPIC-3 : Given les cas limites, When ils sont rejoués, Then un historique de livraison (« Faits établis le … » à trois faits) se retrouve dans les stories concernées et plus dans l'epic ; un hand-off d'une story sans fichier attend dans la ligne de cette story ; une story `submitted` reste dans Fait, puis passe à `done` sans que l'epic grossisse d'un historique ; une story archivée est liée dans `__done/`, une story en `__future/` n'a pas de ligne ; un statut de ligne qui diffère de la story est réécrit d'après la story ; une ligne de plus de 20 mots est coupée, le détail perdu reste dans la story ; aucun test n'est modifié et la suite reste verte.

Edge cases to test:

- An old epic with « Faits établis le … » (three facts) and `## Stories de l'epic`, mode 1: each fact is a dated Decisions line of its story, none in the epic, the section is gone.
- An old epic updated by mode 2 only: the migration runs first, then the event.
- A hand-off for a story with no file: a sub-bullet under its `not-ready` line; gone from the epic once storyman wrote the story and epicman passed.
- A story SUBMITTED: line in Fait with `submitted`; after `epicman done` or donebot, the same line reads `done`, no line added.
- `epicman update` called twice for one submit: one line in Fait.
- A story archived in `__done/`: linked there, `done`; a story moved to `__future/`: its line removed.
- A line says `ready`, the story has a design file: the line is rewritten `design-file`.
- A story reopened from SUBMITTED to ACTIVE: its line returns to À faire.
- A 30-word line of a written story: cut to 20 words, the rest in the story's Decisions.
- An atw run that decides two RLOQs: two `D<n>` lines with consecutive numbers, no Read of the register; a resumed run finds an existing `atw <key>` line by count and writes no second one.

## Dependencies

- Blocks: lean-reading (both rewrite `agents/boss.md`, never in parallel; epic Structuring decisions).

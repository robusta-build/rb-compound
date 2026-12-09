---
lastUpdate: '2026-12-09'
feature: answer-resolve
infix: ANSWERRESOLVE
status: IMPLEMENTED
statusDate: '2026-12-09'
commit: '25a5955'
sources: '[story](answer-resolve.story.md), [brainstorm](answer-resolve.brainstorm.md), [epic](../agent-iteration-2.epic.md)'
---

# Design: Answer and one resolve verb

Status note: validated by boss atw

## Goal

The answer line of an Open Questions & Gaps entry becomes `Answer:` in the bulker grammar, its tests and the whole plugin prose. `resolve` gets one definition and one mode per owner agent; `boss resolve <target>` replaces `boss update <target>` and also answers the empty entries. Why: [story](answer-resolve.story.md).

## Boundaries

```likec4
specification {
  element package
  element external
  tag modified
}
model {
  bulkman = external 'agent bulkman'
  boss = external 'agent boss'
  bulker = package 'internal/bulker' {
    #modified
  }
  bulkman -> bulker 'CLI'
  boss -> bulker 'CLI'
}
```

- CLI API of package `internal/bulker` in module `go` — modified

Client code: agents `bulkman` and `boss`, through `rbc bulker`.

Invocation and exit codes, unchanged:

```
rbc bulker <target> [--json] [--dry-run]                         gather the Open Questions & Gaps into <epic>.bulk.md
rbc bulker resolve <target> [--json] [--dry-run] [--if-exists]   copy filled Answers into their sources, then rebuild the bulk
exit 0 done | 1 usage | 2 target outside the project | 3 preflight failed (resolve), nothing written | 4 write failure
```

Entry grammar, read in the sources and the bulk, written in the bulk:

```
field-line   := "- " ("Proposition" | "Rationale" | "Rloq" | "Route" | "Answer" | "Note") sep [text]
render order := Proposition, Rationale, Rloq, Route, Answer      -- Note: read as an empty Answer, never rendered
any other "- <Word>:" line inside an entry, `- Resolution:` included → the document is unparsable
```

Report, JSON `version: 2`, field names and shape unchanged; only these values change:

```
skipped[].reason  "empty-answer" (label "Answer still empty") | "not-in-source" | "answered-in-source"
followUps[]       "epicman resolve <slug> — <n> entries answered in <path>"
                  "storyman resolve <slug> — <n> entries answered in <path>"
                  "designman resolve <slug> — <n> entries answered in <path>"
                  "storyman update <slug> avec brainstorm — <n> entries answered in <path>"
unparsable[]      { path, line, reason: "unrecognised field line `- Resolution:` inside an entry block" }
```

Bulk summary line: `<n> filled Answer(s) ready for \`bulker resolve\`, <m> pending.`

Guarantees, unchanged: the source documents are the truth; `resolve` writes only into an empty source `Answer:` line, or appends one as the last field line of an entry that has none; a filled source `Answer:` is never overwritten (`answered-in-source`); every other byte, CRLF and BOM included, stays.

The `resolve` modes of the agents are prose invocations with no API kind; their grammar is R-ANSWERRESOLVE-41 to R-ANSWERRESOLVE-64.

## Technical Constraints

- Module `go`: Go 1.23, no cgo, no new dependency.
- `go/bin/` holds committed binaries: after the source change, `go run ./cmd/build build` from `go/`, then `go run ./cmd/build check` exits 0. The old binaries contain the word `Resolution`.
- The harness tests read the sections `Stop list` and `Decision register` of `agents/boss.md` by title: those titles stay. Renaming `## Update` to `## Resolve` is safe.
- The word checks are case-sensitive, whole word, plural included (`Resolutions?`). Lowercase Go identifiers (`resolution`, `resolutionCopy`, `integrator()`) are internal code and follow the rename.
- The four tracked bulks under `features/` (harness, harness-delivery, harness-mechanics, harness-tuning) carry `- Resolution:` lines: once the bulker is renamed, `bulker resolve` on those epics exits 3 until their lines are renamed by hand, outside this story.

## Requirements

Bulker format and its tests:

- R-ANSWERRESOLVE-01: The bulker reads and writes the field `Answer` where it read and wrote `Resolution`, in the sources and in the bulk, with the render order Proposition, Rationale, Rloq, Route, Answer.
- R-ANSWERRESOLVE-02: A `- Resolution:` line inside an entry is an unrecognised field: its document is reported unparsable at that line; gathering skips the document and exits 0, `resolve` aborts with exit 3 and writes nothing. No compatibility reading: an old pending entry is renamed by hand before `bulker resolve`.
- R-ANSWERRESOLVE-03: The legacy `Note:` label keeps its behaviour: read as an empty Answer, never rendered.
- R-ANSWERRESOLVE-04: The report values change per §Boundaries: skip reason `empty-answer`, summary line, help line, follow-up verbs; JSON version, field names and exit codes stay.
- R-ANSWERRESOLVE-05: Every Go test and fixture of `internal/bulker` and `internal/harness` writes `Answer:`; the goldens are regenerated. One fixture file under `internal/bulker/testdata/` keeps the old format, and its test proves both outcomes of R-ANSWERRESOLVE-02 without the word `Resolution` in any `.go` file.
- R-ANSWERRESOLVE-06: The homonyms are reworded so the word check stays exact: the test `TestTargetResolutionRefusals` (target lookup, not an entry field) and `Resolution of an item` in `agents/epicman.md`.
- R-ANSWERRESOLVE-07: The binaries of `go/bin/` and `fingerprint.txt` are rebuilt from the renamed sources.

Vocabulary:

- R-ANSWERRESOLVE-21: `skills/open-question/SKILL.md` defines once the field `Answer`, its three writers, and the cycle of an entry: pending (`Answer:` empty), answered (`Answer:` filled), resolved (the answer carried into the body, the entry deleted). The other files cite it.
- R-ANSWERRESOLVE-22: `ubiquitous-language.md` lists `Answer` among the fields of an entry and `resolve` under Workflow verbs with the single definition of R-ANSWERRESOLVE-41; the entries `fold` and `integrator` are removed.
- R-ANSWERRESOLVE-23: Outside `features/` and the fixture of R-ANSWERRESOLVE-05, no tracked file contains `Resolution` or `Resolutions`: agents, skills, references, `README.md`, `rb-compound.archi.md`, `go/go.archi.md`, `go/internal/bulker/README.md`, Go sources, tests and testdata.
- R-ANSWERRESOLVE-24: The Markdown prose of the plugin, outside `features/` and Go testdata, no longer uses `fold`, `folds`, `folded`, `folding`, `integrator`, `integrators`, nor "resolved entries" / « entrées résolues » for filled entries. The poker action `fold` in `skills/schematic/references/patterns.md` is another word and stays.

Owner agents:

- R-ANSWERRESOLVE-41: To resolve a document: carry each answered entry where it goes, then delete it from the document. Pending entries stay. A document with no answered entry is not written. An `Answer: lgtm (<agent>)` resolves like a human answer.
- R-ANSWERRESOLVE-42: Every run of an owner agent (create, update, resolve) resolves the answered entries of its own document first. `update` names only an entry coming from outside the document: an event, a delivery, a brainstorm.
- R-ANSWERRESOLVE-43: `storyman resolve <story> [epic entries: <key>, …]` resolves the story's answered entries and writes the passed epic answers into its body; it takes the place of the integration-only form and keeps its one-line output (`integrated | pending | designman resolve | epicman resolve`). It writes no `reintegration` key.
- R-ANSWERRESOLVE-44: `storyman resolve <epic>` takes the place of `storyman update <epic> [with brainstorms]`: per ACTIVE story of the epic folder, one call, `storyman update <story> with brainstorm` when its brainstorm carries an answered entry, else `storyman resolve <story>` when the story carries one or an answered epic entry names it. Candidate rules, exclusions and the return without Agent tool are those of the replaced form.
- R-ANSWERRESOLVE-45: `designman resolve <feature>` and `epicman resolve <epic>` resolve their document: a design whose resolved answer changes a contract goes back to DRAFT; an epic answer becomes a dated structuring decision. They replace `update … : fold the resolved entries`.
- R-ANSWERRESOLVE-46: `bulkman resolve <epic>` keeps its mechanics; its epic line proposes `storyman resolve <epic>`, and it passes the follow-ups of R-ANSWERRESOLVE-04 as `rbc:<agent> resolve …`.

Boss:

- R-ANSWERRESOLVE-61: `boss resolve <epic> [on <branch>]` takes the place of `boss update <target>`: same branch, clean-tree, commit and report rules as the replaced §Update, its section renamed `## Resolve`.
- R-ANSWERRESOLVE-62: Source of the Answers: a bulk on disk → `rbc bulker resolve <epic folder> --json` first, an exit other than 0 stops the run; no bulk → the Answers in place. The report names the source.
- R-ANSWERRESOLVE-63: Empty entries of the epic and of its stories' story, brainstorm and design documents are answered per boss §Decision protocol, the atw scope filter aside: `Rloq: true` gets `lgtm (boss atw)[ : <option>]` in atw and stays empty outside atw, listed in the report's RLOQs block; any other empty entry gets `Answer: lgtm (boss)`.
- R-ANSWERRESOLVE-64: Then the chain: `storyman resolve <epic>` (epic answers passed to the stories they name), `designman resolve <story>` per design carrying an answered entry, `epicman resolve <epic>` last, `rbc bulker <epic folder>` when a bulk exists. Boss writes no body itself.
- R-ANSWERRESOLVE-65: `boss resolve <story>` runs R-ANSWERRESOLVE-63 and R-ANSWERRESOLVE-64 on that story's documents only, with no bulker; an Answer left in the bulk is counted by the next `boss resolve <epic>`.
- R-ANSWERRESOLVE-66: The step every boss run takes before Pick runs the chain of R-ANSWERRESOLVE-62 and R-ANSWERRESOLVE-64 and answers no empty entry: empty entries stay with the phases' §Decision protocol and its atw scope filter.
- R-ANSWERRESOLVE-67: The removed forms are gone from the plugin: `storyman update <epic>`, the integration-only form, `designman update <feature> : fold the resolved entries`, `epicman update <epic> : fold the resolved entries`, `boss update <target>`; `boss refused: update takes a target…` becomes `boss refused: resolve takes a target and on <branch> only.`

Checks:

- R-ANSWERRESOLVE-81: From `go/`, `go test ./...` passes and `go run ./cmd/build check` exits 0; the greps of R-ANSWERRESOLVE-23, R-ANSWERRESOLVE-24 and R-ANSWERRESOLVE-67 return nothing outside their exceptions.

## Acceptance Criteria

- AC-ANSWERRESOLVE-1 : Given une entrée d'Open Questions & Gaps, When un agent l'écrit ou le bulker la lit, Then la ligne s'appelle `Answer:` et `Resolution:` n'existe plus dans le plugin (agents, skills, references, README, Go, tests), et `Answer` figure dans le langage commun comme mot-clé. Seules exceptions: les documents sous `features/`, qui gardent leur historique, et la fixture de test d'ancien format qui prouve qu'une ligne `Resolution:` n'est pas une réponse (AC-ANSWERRESOLVE-7).
- AC-ANSWERRESOLVE-2 : Given une entrée, When elle passe de pending à answered à resolved, Then « answered » veut dire `Answer:` remplie, « resolved » veut dire réponse portée et entrée retirée, et `fold`, `integrator` et « entrées résolues » au sens de « remplies » ont disparu de la prose du plugin.
- AC-ANSWERRESOLVE-3 : Given un bulk avec des Answers, When `bulkman resolve <epic>` tourne, Then chaque Answer est copiée verbatim dans l'entrée source, le bulk est reconstruit sans elle, et une `Answer:` déjà remplie dans le document gagne sur le bulk.
- AC-ANSWERRESOLVE-4 : Given un document avec des entrées answered, When `storyman resolve`, `designman resolve` ou `epicman resolve` tourne, Then chaque réponse est réécrite dans le corps puis l'entrée est supprimée, et les entrées pending restent.
- AC-ANSWERRESOLVE-5 : Given une epic avec ou sans bulk, When `boss resolve <epic>` tourne, Then chaque question answered de l'epic et de ses stories est intégrée dans le bon document rbc, chaque question vide reçoit une réponse de boss puis est intégrée, sauf une RLOQ vide hors atw, laissée à l'ingénieur; les Answers du bulk sont prises s'il existe, sinon boss lit les Answers en place et le dit dans son rapport; `boss resolve <story>` ne traite que cette story.
- AC-ANSWERRESOLVE-6 : Given les anciennes formes, When on lit le plugin, Then `storyman update <epic>`, l'intégration seule de `storyman update`, `designman`/`epicman update : fold the resolved entries` et `boss update <target>` n'existent plus, et `update` ne désigne que l'entrée venue de l'extérieur du document.
- AC-ANSWERRESOLVE-7 : Given les cas limites, When ils sont rejoués, Then une story sans entrée answered ne change pas ; un document ancien portant `Resolution:` n'est pas lu comme une réponse ; une entrée `decide` signée `Answer: lgtm (<agent>)` se résout comme une réponse humaine ; une epic sans story answered résout seulement son propre document ; les tests Go du bulker et du harnais restent verts.

Edge cases to test:

- A story with no answered entry: `storyman resolve` leaves the file byte for byte.
- An epic document still carrying `- Resolution: oui`: gathering lists it unparsable at that line and gathers nothing from it; `bulker resolve` exits 3 and writes nothing; the answer typed on the old line is not lost.
- A legacy `- Note: lgtm` line: the entry counts as pending.
- A story whose filled `Answer:` differs from the bulk's: the bulk value is skipped as `answered-in-source`, the story keeps its own, under `bulkman resolve` and `boss resolve <epic>` alike.
- A `decide` entry signed `Answer: lgtm (designman)`: `designman resolve` carries it and deletes it like a human answer.
- An epic with no answered story entry: `boss resolve <epic>` runs only `epicman resolve`, and the report says so.
- An Answer the body cannot absorb (it contradicts an AC or another decision of the body): the entry stays, the agent's report names it, nothing is deleted.
- A free-text Answer that redirects the work instead of answering: nothing is written into the body, the entry stays, the report names it.
- `boss resolve <epic>` outside atw on an empty `Rloq: true` entry: the entry stays empty and appears in the report's RLOQs block; an empty entry without `Rloq: true` gets `Answer: lgtm (boss)` and is resolved in the same run.
- `boss resolve <story>` while the bulk holds an Answer for that story: no bulker runs, the bulk Answer waits for `boss resolve <epic>`.

## Dependencies

- Replaces the `boss update <target>` delivered by [boss-update](../../agent-iteration/boss-update/boss-update.story.md).

## Open Questions & Gaps

- OQ-ANSWERRESOLVE-1: reviewbot holds an objection on agents/boss.md:167 (the atw branch of `boss resolve` step 2 cannot run, since `boss resolve` refuses every mode word and §pmf has no `boss resolve` form): keep the code as written or change it as asked?
- Proposition: keep the code: the prose follows R-ANSWERRESOLVE-63 and R-ANSWERRESOLVE-67 as written, designman reconciles them.
- Rationale: reviewbot: the atw branch is dead as long as `boss resolve` takes no `atw`; tddman: the contradiction sits between two requirements of the approved design, not in the prose.
- Rloq: true
- Answer: lgtm (boss atw) : `boss resolve` accepts the mode word right after `boss` (`boss atw resolve <target>`, `boss all the way resolve <target>`) so its atw branch runs; `until`, `deliver` and `new story` stay refused; R-ANSWERRESOLVE-67's refusal line follows

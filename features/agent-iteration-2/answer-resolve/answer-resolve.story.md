---
lastUpdate: '2026-12-09'
feature: answer-resolve
infix: ANSWERRESOLVE
status: SUBMITTED
statusDate: '2026-12-09'
commit: '25a5955'
reintegration: '2026-12-09'
---
# Story : Answer et resolve, un seul verbe

## Story

En tant que Nicolas, je veux que la ligne `Resolution:` devienne `Answer:` et qu'un seul verbe `resolve` vaille pour bulkman, storyman, designman, epicman et boss, afin de ne plus enchaîner `bulkman resolve` puis `boss update` pour traiter les questions d'une epic.

## Context & goal

`Answer` remplace `Resolution:` dans le bulker, ses tests et toute la prose du plugin. Une entrée passe de pending (`Answer:` vide) à answered (`Answer:` remplie) puis resolved (réponse portée, entrée retirée); `resolve` est le seul verbe, `fold` et `integrator` disparaissent. `boss resolve <target>` remplace `boss update <target>` et répond aussi aux entrées vides.

## Delivered

### Requirements

- R-ANSWERRESOLVE-01: The bulker reads and writes the field `Answer` where it read and wrote `Resolution`, in the sources and in the bulk, with the render order Proposition, Rationale, Rloq, Route, Answer.
- R-ANSWERRESOLVE-02: A `- Resolution:` line inside an entry is an unrecognised field: its document is reported unparsable at that line; gathering skips the document and exits 0, `resolve` aborts with exit 3 and writes nothing. No compatibility reading: an old pending entry is renamed by hand before `bulker resolve`.
- R-ANSWERRESOLVE-03: The legacy `Note:` label keeps its behaviour: read as an empty Answer, never rendered.
- R-ANSWERRESOLVE-04: The report values change per §Boundaries: skip reason `empty-answer`, summary line, help line, follow-up verbs; JSON version, field names and exit codes stay.
- R-ANSWERRESOLVE-05: Every Go test and fixture of `internal/bulker` and `internal/harness` writes `Answer:`; the goldens are regenerated. One fixture file under `internal/bulker/testdata/` keeps the old format, and its test proves both outcomes of R-ANSWERRESOLVE-02 without the word `Resolution` in any `.go` file.
- R-ANSWERRESOLVE-06: The homonyms are reworded so the word check stays exact: the test `TestTargetResolutionRefusals` (target lookup, not an entry field) and `Resolution of an item` in `agents/epicman.md`.
- R-ANSWERRESOLVE-07: The binaries of `go/bin/` and `fingerprint.txt` are rebuilt from the renamed sources.
- R-ANSWERRESOLVE-21: `skills/open-question/SKILL.md` defines once the field `Answer`, its three writers, and the cycle of an entry: pending (`Answer:` empty), answered (`Answer:` filled), resolved (the answer carried into the body, the entry deleted). The other files cite it.
- R-ANSWERRESOLVE-22: `ubiquitous-language.md` lists `Answer` among the fields of an entry and `resolve` under Workflow verbs with the single definition of R-ANSWERRESOLVE-41; the entries `fold` and `integrator` are removed.
- R-ANSWERRESOLVE-23: Outside `features/` and the fixture of R-ANSWERRESOLVE-05, no tracked file contains `Resolution` or `Resolutions`: agents, skills, references, `README.md`, `rb-compound.archi.md`, `go/go.archi.md`, `go/internal/bulker/README.md`, Go sources, tests and testdata.
- R-ANSWERRESOLVE-24: The Markdown prose of the plugin, outside `features/` and Go testdata, no longer uses `fold`, `folds`, `folded`, `folding`, `integrator`, `integrators`, nor "resolved entries" / « entrées résolues » for filled entries. The poker action `fold` in `skills/schematic/references/patterns.md` is another word and stays.
- R-ANSWERRESOLVE-41: To resolve a document: carry each answered entry where it goes, then delete it from the document. Pending entries stay. A document with no answered entry is not written. An `Answer: lgtm (<agent>)` resolves like a human answer.
- R-ANSWERRESOLVE-42: Every run of an owner agent (create, update, resolve) resolves the answered entries of its own document first. `update` names only an entry coming from outside the document: an event, a delivery, a brainstorm.
- R-ANSWERRESOLVE-43: `storyman resolve <story> [epic entries: <key>, …]` resolves the story's answered entries and writes the passed epic answers into its body; it takes the place of the integration-only form and keeps its one-line output (`integrated | pending | designman resolve | epicman resolve`). It writes no `reintegration` key.
- R-ANSWERRESOLVE-44: `storyman resolve <epic>` takes the place of `storyman update <epic> [with brainstorms]`: per ACTIVE story of the epic folder, one call, `storyman update <story> with brainstorm` when its brainstorm carries an answered entry, else `storyman resolve <story>` when the story carries one or an answered epic entry names it. Candidate rules, exclusions and the return without Agent tool are those of the replaced form.
- R-ANSWERRESOLVE-45: `designman resolve <feature>` and `epicman resolve <epic>` resolve their document: a design whose resolved answer changes a contract goes back to DRAFT; an epic answer becomes a dated structuring decision. They replace `update … : fold the resolved entries`.
- R-ANSWERRESOLVE-46: `bulkman resolve <epic>` keeps its mechanics; its epic line proposes `storyman resolve <epic>`, and it passes the follow-ups of R-ANSWERRESOLVE-04 as `rbc:<agent> resolve …`.
- R-ANSWERRESOLVE-61: `boss resolve <epic> [on <branch>]` takes the place of `boss update <target>`: same branch, clean-tree, commit and report rules as the replaced §Update, its section renamed `## Resolve`.
- R-ANSWERRESOLVE-62: Source of the Answers: a bulk on disk → `rbc bulker resolve <epic folder> --json` first, an exit other than 0 stops the run; no bulk → the Answers in place. The report names the source.
- R-ANSWERRESOLVE-63: Empty entries of the epic and of its stories' story, brainstorm and design documents are answered per boss §Decision protocol, the atw scope filter aside: `Rloq: true` gets `lgtm (boss atw)[ : <option>]` in atw and stays empty outside atw, listed in the report's RLOQs block; any other empty entry gets `Answer: lgtm (boss)`.
- R-ANSWERRESOLVE-64: Then the chain: `storyman resolve <epic>` (epic answers passed to the stories they name), `designman resolve <story>` per design carrying an answered entry, `epicman resolve <epic>` last, `rbc bulker <epic folder>` when a bulk exists. Boss writes no body itself.
- R-ANSWERRESOLVE-65: `boss resolve <story>` runs R-ANSWERRESOLVE-63 and R-ANSWERRESOLVE-64 on that story's documents only, with no bulker; an Answer left in the bulk is counted by the next `boss resolve <epic>`.
- R-ANSWERRESOLVE-66: The step every boss run takes before Pick runs the chain of R-ANSWERRESOLVE-62 and R-ANSWERRESOLVE-64 and answers no empty entry: empty entries stay with the phases' §Decision protocol and its atw scope filter.
- R-ANSWERRESOLVE-67: The removed forms are gone from the plugin: `storyman update <epic>`, the integration-only form, `designman update <feature> : fold the resolved entries`, `epicman update <epic> : fold the resolved entries`, `boss update <target>`; `boss refused: update takes a target…` becomes `boss refused: resolve takes a target and on <branch> only.`
- R-ANSWERRESOLVE-81: From `go/`, `go test ./...` passes and `go run ./cmd/build check` exits 0; the greps of R-ANSWERRESOLVE-23, R-ANSWERRESOLVE-24 and R-ANSWERRESOLVE-67 return nothing outside their exceptions.

### Acceptance Criteria

- AC-ANSWERRESOLVE-1 : Given une entrée d'Open Questions & Gaps, When un agent l'écrit ou le bulker la lit, Then la ligne s'appelle `Answer:` et `Resolution:` n'existe plus dans le plugin (agents, skills, references, README, Go, tests), et `Answer` figure dans le langage commun comme mot-clé. Seules exceptions: les documents sous `features/`, qui gardent leur historique, et la fixture de test d'ancien format qui prouve qu'une ligne `Resolution:` n'est pas une réponse (AC-ANSWERRESOLVE-7).
- AC-ANSWERRESOLVE-2 : Given une entrée, When elle passe de pending à answered à resolved, Then « answered » veut dire `Answer:` remplie, « resolved » veut dire réponse portée et entrée retirée, et `fold`, `integrator` et « entrées résolues » au sens de « remplies » ont disparu de la prose du plugin.
- AC-ANSWERRESOLVE-3 : Given un bulk avec des Answers, When `bulkman resolve <epic>` tourne, Then chaque Answer est copiée verbatim dans l'entrée source, le bulk est reconstruit sans elle, et une `Answer:` déjà remplie dans le document gagne sur le bulk.
- AC-ANSWERRESOLVE-4 : Given un document avec des entrées answered, When `storyman resolve`, `designman resolve` ou `epicman resolve` tourne, Then chaque réponse est réécrite dans le corps puis l'entrée est supprimée, et les entrées pending restent.
- AC-ANSWERRESOLVE-5 : Given une epic avec ou sans bulk, When `boss resolve <epic>` tourne, Then chaque question answered de l'epic et de ses stories est intégrée dans le bon document rbc, chaque question vide reçoit une réponse de boss puis est intégrée, sauf une RLOQ vide hors atw, laissée à l'ingénieur; les Answers du bulk sont prises s'il existe, sinon boss lit les Answers en place et le dit dans son rapport; `boss resolve <story>` ne traite que cette story.
- AC-ANSWERRESOLVE-6 : Given les anciennes formes, When on lit le plugin, Then `storyman update <epic>`, l'intégration seule de `storyman update`, `designman`/`epicman update : fold the resolved entries` et `boss update <target>` n'existent plus, et `update` ne désigne que l'entrée venue de l'extérieur du document.
- AC-ANSWERRESOLVE-7 : Given les cas limites, When ils sont rejoués, Then une story sans entrée answered ne change pas ; un document ancien portant `Resolution:` n'est pas lu comme une réponse ; une entrée `decide` signée `Answer: lgtm (<agent>)` se résout comme une réponse humaine ; une epic sans story answered résout seulement son propre document ; les tests Go du bulker et du harnais restent verts.

## Boundaries

### CLI API of package `internal/bulker` (module `go`) — modified

Client code: `bulkman`, `boss`.

- `rbc bulker resolve <epic>`: signature et codes de sortie inchangés; la forme de la sortie reste la même et son texte suit le renommage (`filled Answer`).
- Le format qu'il lit et écrit change: la ligne d'une entrée est `Answer:` au lieu de `Resolution:`.
- L'ancien label `Note:` reste lu par le bulker, sans changement.

Le reste du plugin (agents, skills, references) est de la prose, sans API.

## Decisions

- 2026-12-09 — `boss resolve` accepte le mot de mode juste après `boss` (`boss atw resolve <target>`); `until`, `deliver` et `new story` restent refusés. Why: sans cela sa branche atw ne pouvait pas tourner (OQ-ANSWERRESOLVE-1, réponse `lgtm (boss atw)`).

## Documentation updates

- changed `Resolution` en `Answer`, le cycle pending / answered / resolved et le verbe `resolve` in `skills/open-question/SKILL.md`, `skills/relevant-oq/SKILL.md`, `skills/compound-routine/SKILL.md`
- changed `Answer` (mot-clé) et `resolve`, retiré `fold` / `integrator` in `skills/compound-routine/references/ubiquitous-language.md`
- changed les modes `resolve` et les formes remplacées in `agents/storyman.md`, `agents/designman.md`, `agents/epicman.md`, `agents/bulkman.md`, `agents/boss.md`
- changed `README.md` (commandes) et `go/internal/bulker/README.md`; le cycle des entrées vit dans `skills/open-question/SKILL.md`, pas dans le README
- changed `Resolution` et `fold` in `references/designman/bulk.md`, `references/storyman/story.template.md`, `references/epicman/epic.template.md`, `skills/brainstorm/SKILL.md`, `skills/compound-routine/references/frontmatter.md`, `agents/bsman.md`, `agents/donebot.md`, `agents/fixman.md`, `agents/tddman.md`
- change `Resolution` et `fold` dans `go/go.archi.md` et `rb-compound.archi.md` — why: notes d'architecture jamais relues par docman, wording non vérifié

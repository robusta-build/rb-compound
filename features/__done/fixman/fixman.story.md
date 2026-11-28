---
lastUpdate: '2026-08-09'
feature: fixman
infix: FIXMAN
status: LANDED
statusDate: '2026-08-09'
---
# Story : fixman — the bugfix counterpart of storyman

Status note: commit en attente — la story, le design doc et `agents/fixman.md` attendent dans l'arbre de travail, rien de commité depuis cb228d5

## Story

As the maintainer of the Compound repo, I want an agent that owns bugfix documents — one that captures a bug's useful context the moment it surfaces, and groups small fixes into a single document handled in one pass — so that a defect stops living in a conversation that scrolls away.

## Contexte & objectif

Compound had an owning agent for every stage of a feature and none for a bug, so a defect surfaced mid-conversation, got fixed on the spot or forgotten. `agents/fixman.md` is delivered — 91 lines, two modes, routable — and it owns the fix document: the reproduction, the trace, the suspect commit and the ruled-out hypotheses are recorded while they are still free. One document type covers the batch of small glitches and the single complex bug, told apart by the `**Grain :**` header field.

## Livré

### Requirements

- R-FIXMAN-01: `agents/fixman.md` exists with the family frontmatter — routing `description` carrying `<example>` blocks, `model: opus`, a colour free of the family's, `tools: Read, Write, Glob, Grep, Bash`.
- R-FIXMAN-02: the agent is autonomous — no dialogue, no question — and never calls another agent.
- R-FIXMAN-03: it exposes exactly two modes, `capture` (default) and `close`.
- R-FIXMAN-04: the agent definition carries the fix document template verbatim: the five header lines, `**Grain :**` fifth with its two values, and the entry shape with its P0 to P5 priority.
- R-FIXMAN-05: a run writes at most one `*.fix.md` and nothing else — never a story, design doc, epic, brainstorm, bulk, registry, glossary or roadmap, and never a commit.
- R-FIXMAN-21: the header holds five lines in order — date, Owner, Infix, Status, Grain.
- R-FIXMAN-22: Grain is always written, BATCH included; no value is ever implied by an absent field.
- R-FIXMAN-23: Status is OPEN or CLOSED, on its own header line, so `nxt` greps it without opening the file.
- R-FIXMAN-24: an entry carries the key `FIX-<INFIX>-n`, a one-line title, a priority from P0 to P5, and the four fields Broken, Observed, Context, Fixed.
- R-FIXMAN-25: entry numbers are monotone within their document, never reused and never renumbered.
- R-FIXMAN-26: the Infix is inherited verbatim from the owner document; fixman never mints one.
- R-FIXMAN-27: an entry is open while its Fixed field is empty; the document reads CLOSED when no entry is open, and returns to OPEN when a capture appends one.
- R-FIXMAN-28: a fix document carries no `## Open Questions & Gaps` section, so no fix entry ever reaches a bulk.
- R-FIXMAN-41: the owner is the epic when the target belongs to one, the feature otherwise.
- R-FIXMAN-42: the document sits next to its owner document and reuses that file's stem, never the directory name.
- R-FIXMAN-43: at most one BATCH document per owner, updated in place; a second batch reuses it rather than creating a second file.
- R-FIXMAN-44: a SINGLE document is named after its bug, in the owner's directory.
- R-FIXMAN-45: no owner resolves → nothing is written, no directory created, no catch-all document, and the report names the missing owner and the path it would have used.
- R-FIXMAN-46: fixman never changes the Grain of an existing document.
- R-FIXMAN-61: a SINGLE document is accepted as input by bsman and designman; a BATCH document goes straight to implementation.
- R-FIXMAN-62: a capture naming an existing entry key enriches that entry's Context and leaves the others byte-identical; a capture naming no key appends a new entry and reports it.
- R-FIXMAN-63: a closed fix on a feature whose story is LANDED is reported as a ready-to-run `storyman fix` follow-up, never executed.
- R-FIXMAN-64: a correction that changes a contract is reported as a storyman refine, not captured as a fix.

### Acceptance Criteria

- AC-FIXMAN-01: Given Moka mid-conversation on a defect in a feature whose story carries an Infix and which owns no fix document, when she runs `fixman`, then the document is created next to the story with its five header lines, Grain BATCH, Status OPEN and one entry keyed `FIX-<INFIX>-1`, and nothing else on disk changed.
- AC-FIXMAN-02: Given a fix document holding three open entries, when Ristretto captures a fourth bug, then the entry is appended with the next free number and the three existing entries are byte-identical.
- AC-FIXMAN-03: Given an entry whose Context already lists two ruled-out hypotheses, when Moka captures a third one on that key, then the entry gains the line and loses nothing.
- AC-FIXMAN-04: Given the epic whose directory reads `design-pipeline-epic` while its file reads `design-pipeline.epic.md`, when a bug of that epic is captured, then the document written is `design-pipeline.fix.md` in that directory.
- AC-FIXMAN-05: Given a bug in `hooks/compound-session-name.sh`, which belongs to no feature and no epic, when Lungo runs `fixman`, then no file is written and the report names the missing owner and the path it would have used.
- AC-FIXMAN-06: Given a document whose last open entry has just shipped, when Ristretto runs `fixman close` with the commit, then that entry's Fixed field carries the date and the commit and the header Status reads CLOSED.
- AC-FIXMAN-07: Given that closed document and a new unrelated bug on the same owner, when Moka captures it, then the same file gains an entry and returns to OPEN, and no second document is created.
- AC-FIXMAN-08: Given a fix closed on a feature whose story is LANDED, when the run ends, then the report carries the exact `storyman fix` line to run and the story file is untouched.
- AC-FIXMAN-09: Given a complex bug Moka wants to take through brainstorm and design, when she captures it with Grain SINGLE, then a `<bug-slug>.fix.md` is created in the owner's directory and the owner's BATCH document is untouched.
- AC-FIXMAN-10: Given a defect whose repair would change a delivered contract, when Lungo runs `fixman`, then no entry is captured and the report routes the work to a storyman refine.

## Décisions

- 2026-08-09 — le fix document appartient à un propriétaire, pas à une story : l'échelle est l'epic sinon la feature, et rien en dessous. Aucun propriétaire résolu fait échouer le run avant le premier octet, sans créer ni fichier ni dossier. Pourquoi : fail loud, arbitrage humain, qui écarte le repli `features/harness/harness.fix.md` initialement proposé.
- 2026-08-09 — le document se pose à côté du document de son propriétaire et reprend le stem de ce fichier, jamais le nom du dossier. Pourquoi : `features/design-pipeline-epic/` possède `design-pipeline.epic.md`, donc `design-pipeline.fix.md`.
- 2026-08-09 — tous les bugs sont suivis dans le fix document, et la story ne reçoit qu'un one-liner `storyman fix` quand la bonne est identifiée. Pourquoi : un bug se rattache rarement à une seule story.
- 2026-08-09 — la frontière avec `storyman fix` se coupe par le temps, pas par le sujet : fixman possède le bug avant le correctif et le tampon de fermeture, `storyman fix` la ligne de journal après coup dans une story LANDED. fixman nomme le follow-up dans son rapport et ne l'exécute jamais.
- 2026-08-09 — `**Grain :** BATCH | SINGLE` en cinquième ligne d'en-tête, toujours écrit explicitement, enum et non booléen. Pourquoi : arbitrage de l'agent `naming`. Écartés : `Scope` (déjà pris par les axes de brainstorm, le planner et docman), `Kind` (réservé à une future catégorie de correctif), `Fixes: MANY|ONE` (invite un décompte qui dérive) ; et comme valeurs `BULK` (collision avec `<epic>.bulk.md`) et `SERIES` (illisible à côté de `SINGLE`).
- 2026-08-09 — un BATCH réutilise indéfiniment le même document pour un propriétaire donné, un SINGLE est nommé d'après son bug. Pourquoi : un second bug complexe ne doit pas chasser le premier.
- 2026-08-09 — chaque entrée porte une priorité P0 à P5. Pourquoi : exigence ajoutée par l'utilisateur en cours de route.

## Documentation updates

- change `README.md` — why: the specialist agents tour lists every member of the family and the shape of the doubt mechanism; fixman and the fix document are missing from it.
- change `<claude-config>/CLAUDE.md`, §Code Routine and §nxt behavior — why: a fix document is a new pipeline entry point and a new `nxt` signal, and an open fix nobody surfaces is exactly the failure this feature exists to fix.
- change the `fix` and `entry` entries in `<claude-config>/ubiquitous-language.md` — why: `fix` still reads epic-only where the owner ladder has two rungs, and `entry` there names only an Open Questions & Gaps entry while a fix document calls each of its bugs an entry, priority included. One word, two meanings, in the registry whose job is to forbid exactly that. Registrar work: epicman writes it.

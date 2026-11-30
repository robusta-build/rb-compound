---
lastUpdate: '2026-08-11'
feature: fix-entry-shape
infix: FIXENTRY
status: IMPLEMENTED
statusDate: '2026-08-11'
commit: '8d3c93e'
sources: '[story](fix-entry-shape.story.md), [design-pipeline epic](../design-pipeline-epic/design-pipeline.epic.md), [agents/fixman.md](../../agents/fixman.md), [commands/archi.md](../../commands/archi.md), [ubiquitous-language.md](../../ubiquitous-language.md), reference document `<client-repo>\features\open-api-epic\open-api-epic.fix.md`. No brainstorm — the story goes straight to design.'
---
# Design: fix entry shape — five named blocks


## Goal

Replace the entry template of the "The fix document" section of `agents/fixman.md` — four glued bullets `Broken / Observed / Context / Fixed` — with five named blocks that give the investigation material a place to land. What changes is a shape contract: an entry is written by `fixman`, read by humans and by greps, and its blocks now have a name, a fixed position, a budget and a condition of appearance. Why the old shape produced a 3947-character wall is in the [story](fix-entry-shape.story.md).

This supersedes the four-field shape named by `R-FIXMAN-24` of the archived `features/__done/fixman/fixman.story.md`. That story is not reopened and keeps its history untouched; the shape lives here from now on.

## Ubiquitous Language

Used as `ubiquitous-language.md` defines them, with no local variant: fix, Grain, Status, entry key, edit, write, step, fold, refine.

Two words this document needs and the glossary does not yet carry: fix entry (one bug inside a fix document, keyed `FIX-<INFIX>-n`) and block (one named section of a fix entry). The glossary's `entry key` names an Open Questions & Gaps entry alone, so this document writes "fix entry" in full wherever the two could be confused. No Gap is raised: the story's Documentation updates already plans the `fix` glossary entry for the glossary pass and names the block shape as the second thing missing there.

## Interfaces

### The entry template — `agents/fixman.md`, section "The fix document", lines 51-58

The replacement contract, exactly as it goes into the agent:

```markdown
## FIX-<INFIX>-1 — <the defect in 10 words at most, not its consequence> (P2)

### Problem

<what is expected, then what happens — two sentences at most>

### Context

<the reproduction, the trace or the failing assertion, verbatim when short — an ASCII diagram instead of prose when the chain runs three hops or more; then what was checked and what does not catch the defect>

### Intended fix

<the direction in one or two sentences, no file, class or plugin name>

### Resolution proposal

- <the retained path, and what it costs>
- <a discarded path — its reason in a subordinate clause>
- <a constraint that survives whichever path wins>

- Fixed:
```

Five blocks: the head line, then the four `###` sections. `- Fixed:` is the terminator line, not a block — it stays the lone bullet it is today. Positions are fixed: an omitted block does not let the ones after it move up a rank, and no block is ever reordered.

Block by block — position, condition of appearance, budget:

- head line — position 1, always. Grammar `^## FIX-<INFIX>-<n> — <title> \(P[0-5]\)$`; the key and the priority suffix are unchanged. The title names the defect and not its consequence, 10 words at most, and the whole line holds 120 characters at most. The reference entry's head line is 22 words and 154 characters, which is the defect this ceiling names.
- `### Problem` — position 2, always. What is expected, then what happens. Two sentences at most, 400 characters.
- `### Context` — position 3, written when the entry carries a reproduction, a trace, a failing assertion or a verification, and omitted otherwise. Verbatim material first, prose after. Absorbs the old `Observed`. Prose 400 characters; verbatim material, diagram included, 12 lines at most and 100 columns at most, in one or two blocks.
- `### Intended fix` — position 4, written when a direction is known, and omitted otherwise. Barely technical: readable by someone who does not know the code, so no file name, no class name, no plugin name. Two sentences at most, 250 characters.
- `### Resolution proposal` — position 5, written when at least two paths have been instructed or when a constraint survives whichever path wins, and omitted otherwise. One-line bullets, ordered retained first, then discarded with their reason, then the constraints. Five bullets at most, 200 characters each, 700 characters total.
- `- Fixed:` — last line, always, byte-identical, no trailing space. `- Fixed:$` stays the grep for the open state and the field `close` fills.

An entry totals 2000 characters at most, verbatim material excluded — half the reference. The arithmetic holds without the total ever being the binding ceiling: the five block ceilings sum to 1870, the four headings and `- Fixed:` add about 70 more, so an entry that respects every block respects the total by construction. The total exists for the case the blocks cannot catch, prose that splits itself across blocks to stay under each one.

The character ceilings are the audit numbers, not the steering ones. An agent writing an entry steers by the countable units — two sentences, five bullets, 12 lines — and a human or a script checks the characters after the fact.

Measured reference points, both computed on the real files: the entry that triggered this story is 3947 characters over six bullets, three of them a consecutive `- Context:`, with no verbatim material at all; the canonical entry below is 1419 characters plus a 7-line diagram of 464.

### The canonical entry

The target shape, at its maximum: five blocks, a four-hop chain, a P0. Labels in English, body in the project's language, here French. This is the entry as it was shown and accepted, with only its four labels translated per `R-FIXENTRY-02` — which is also the measure of what reverting `OQ-FIXENTRY-1` costs.

```markdown
## FIX-OPENAPIACME-1 — La version du contrat est saisie à deux endroits (P0)

### Problem

La version du contrat doit être une seule valeur, partagée entre le module `acme-facturation-spec` et l'`info.version` du `.json` qu'il embarque. Elle est saisie deux fois à la main, et rien ne vérifie qu'elles coïncident : le jar publié peut annoncer une version que son contrat contredit.

### Context

    acme-facturation-service/pom.xml:35   <acme.spec.version>1.0.0</…>      ← saisie 1
            │
            ▼  server/pom.xml:161        -Dacme.spec.version=…
            ▼  OpenApiConfig.java:38     @Value("${acme.spec.version}")
            ▼  springdoc                 → acme-facturation.json : info.version

    acme-facturation-spec/pom.xml:24      <version>1.0.0</version>         ← saisie 2
            └── liée à la première par un commentaire, rien d'autre

Le défaut est silencieux, et c'est ce qui fonde le P0 : openapi-diff ne compare pas le bloc `info` (vérifié dans `openapi-diff-core-2.1.7`, ni `ChangedInfo` ni `InfoDiff`). Aggravant : l'arbitrage du 2026-08-11 a rendu le bump manuel, au moment même où plus rien ne le rattrape.

### Intended fix

Une seule source pour la version : le module qui porte le contrat porte aussi son estampille, au lieu de la recevoir d'un frère au démarrage.

### Resolution proposal

- Retenue — le module `spec` pose `info.version` au packaging ; la propriété racine et l'argument JVM disparaissent. Touche au dump, donc relève de spec-artefact-maven.
- Écartée — `<version>${acme.spec.version}</version>` : Maven refuse une version non constante et impose `flatten-maven-plugin`.
- Écartée — déplacer `acme.spec.version` dans `server/pom.xml` : déplace la duplication sans la supprimer.
- Contrainte quelle que soit la voie : les propriétés Maven descendent de parent à enfant, jamais entre frères — `spec` et `server` sont frères.

- Fixed:
```

Its measurements against the ceilings, which is how the budgets were calibrated: head line 75 characters and 9 words, `Problem` 289, `Context` 278 of prose and a diagram of 7 lines at 84 columns, `Intended fix` 141, `Resolution proposal` 4 bullets and 548 characters. Every block sits at roughly three quarters of its ceiling, so the numbers describe a reachable entry rather than an aspiration.

The floor shape, for a cosmetic P4, is three units of structure and nothing else:

```markdown
## FIX-STATUSLINE-4 — Le badge de dépassement est aligné à droite au lieu du centre (P4)

### Problem

Le badge doit être centré dans sa cellule comme les trois autres. Il est collé au bord droit depuis le passage à la grille flex.

- Fixed:
```

### The ASCII diagram

A diagram is required when the defect crosses three hops or more, and it lives inside `Context`, before the prose. The reference entry crosses four.

- A hop is one handoff of a value or of control between two distinct named artefacts — files, modules, processes, services, persistence stores. Count the arrows, not the boxes: five nodes in a linear chain make four hops. Two symbols inside one file are not a hop, and neither is a rename of the same value inside one process.
- Below three hops a diagram is allowed only when it replaces prose and comes out shorter than what it replaces. It is never an illustration of prose already written.
- Style follows `commands/archi.md`: ASCII art, never Mermaid (`archi.md:143`), the box-and-arrow set of its style block (`archi.md:146-160`), and a diagram that follows the paragraph it belongs to instead of standing in for it (`archi.md:142-144`). "ASCII" is meant as `archi.md` means it — drawn with characters, including the box-drawing glyphs `┌ ─ ┐ │ └ ┘ ► ▼` its own examples use.
- The lighter arrow-and-branch flow of the canonical entry above is the right form for a linear chain; boxes are for components that fan out.
- The diagram is an indented block, four spaces, never a fenced one. A fence cannot be nested inside the fenced template of `agents/fixman.md`, and an entry whose diagram is fenced cannot be quoted whole in any document that shows it.
- `archi.md:143` also points at a `schematic` skill that is not on this machine. The pointer is treated as valid and left exactly as it is; the three style lines above are cited directly, so nothing here waits on that skill landing in Compound.

### Enrichment routing — `agents/fixman.md:21`

Today: a capture naming an existing key "appends to that entry's `Context`". With four blocks that sentence no longer decides. The replacement routes by the nature of the material, `Context` staying the default:

- new evidence — a reproduction, a trace, a check performed, a hypothesis ruled out — appends to `Context`.
- a newly instructed path, a discarded one, a constraint discovered — appends to `Resolution proposal`, as a bullet inserted at the end of its band so that retained, discarded and constraints never interleave.
- a block that was omitted may be created by a later capture, at its fixed position. Creating an absent block is an append, not a rewrite.
- the head line, `Problem` and `Intended fix`, once written, are never rewritten by a capture — golden rule 3 of the agent already forbids reformulating words that are someone else's. A capture that contradicts them names the contradiction in the report and leaves the entry alone.
- `- Fixed:` is never touched by a capture. Only `close` fills it.
- an enrichment follows the shape of the entry it lands in. A legacy entry written with `- Broken:` / `- Observed:` / `- Context:` bullets receives another `- Context:` bullet, never a `###` block: no entry is ever left half-migrated.
- the budgets govern what one write adds, so successive enrichments may carry an entry past 2000 characters. That overflow is reported, never repaired by rewriting: an entry that outgrows the shape is a bug that has earned its own document or a brainstorm, and the agent names that follow-up instead of trimming someone else's words. No Grain flips on its own.

### Edit sites

Four places in `agents/fixman.md` change, and every other byte of the file stays as it is. The line numbers are as of this writing; the quoted text is the anchor.

- lines 51-58, the template — replaced by the block above.
- lines 60-64, the satellite bullets — the three that carry the key identity, the priority suffix, and `Fixed` / Status / no Open Questions section are kept as they are. Added: the block set with its positions and conditions of appearance, the omission rule, the budgets, the diagram threshold.
- line 21, the enrichment sentence "appends to that entry's `Context`" — replaced by the routing above.
- line 3, the frontmatter `description` — its enumeration clause still reads "what is broken, what was observed, the resolution material gathered so far, a priority from P0 to P5", which is the old four-field shape in prose. It names the new blocks instead. The rest of the frontmatter, `name`, `model`, `color`, `tools` and the `<example>` blocks, is byte-identical.

Untouched by this design: the document header (lines 37-45), the `close` mode, the Grain, the owner ladder, the boundary with `storyman fix`, and the golden rules.

## Technical Constraints

- `- Fixed:$` is an anchored grep, run over `*.fix.md` and not over the repo — `agents/fixman.md` and this design doc both show the template, so a repo-wide run has always had false positives. The template line carries no trailing space, and no block may produce another line matching it.
- The entry owns `##` and the blocks own `###`, so a fix document uses no other heading level below its `#` title. This does not collide with the standing ban on an `## Open Questions & Gaps` section in a fix document.
- Machine consumers, verified by grep over `<claude-config>`: none. No `.sh`, `.ts`, `.js` or `.json` reads a `*.fix.md`, and `- Broken:` / `- Observed:` appear nowhere outside `agents/fixman.md`, the archived fixman story and design, and this feature's own documents. The shape is held by convention and by human greps, so renaming two labels breaks nothing — and so nothing but the agent enforces the budgets.
- The global CLAUDE.md forbids wrapping source lines at 100 characters, so a prose block is one long line and the character budgets count source characters. The 100-column ceiling applies to verbatim material only, where the wrapping is the author's.
- Same source: no bold opening a bullet, no table inside an entry. `### Problem` as a heading is exactly what replaces the `- **Problème :**` the ban would otherwise invite.
- Fix documents are UTF-8 and already carry accented prose; the box-drawing glyphs cost nothing extra.
- Existing entries are frozen. `open-api-epic.fix.md` is not migrated, no entry is renumbered, and the new shape applies to entries written from the day the agent changes.

## Requirements

- R-FIXENTRY-01: a fix entry is a head line, then the blocks `### Problem`, `### Context`, `### Intended fix`, `### Resolution proposal` in this order, then `- Fixed:` as its last line.
- R-FIXENTRY-02: block labels are written in English on every project; the body of a block is written in the project's language.
- R-FIXENTRY-03: the head line matches `^## FIX-<INFIX>-<n> — <title> \(P[0-5]\)$` and holds 120 characters at most; the title names the defect and not its consequence, in 10 words at most.
- R-FIXENTRY-04: `- Fixed:` keeps its exact current form, stays a lone bullet rather than a block, and `- Fixed:$` still greps every open entry.
- R-FIXENTRY-05: the five header lines of the fix document are unchanged, in order and in wording.
- R-FIXENTRY-06: no bullet inside an entry opens with bold, and an entry contains no table.
- R-FIXENTRY-07: entries already written are neither renumbered nor reformulated, and `open-api-epic.fix.md` is not migrated.
- R-FIXENTRY-08: the change touches four places in `agents/fixman.md` — the template, the satellite bullets, the enrichment sentence, the `description` enumeration clause — and nothing else in the file.
- R-FIXENTRY-21: an entry totals 2000 characters at most, verbatim material excluded — half the 3947-character reference entry.
- R-FIXENTRY-22: `Problem` holds two sentences and 400 characters at most.
- R-FIXENTRY-23: `Context` holds 400 characters of prose at most, plus at most 12 lines of verbatim material at 100 columns.
- R-FIXENTRY-24: `Intended fix` holds two sentences and 250 characters at most, and names no file, class or plugin.
- R-FIXENTRY-25: `Resolution proposal` holds five one-line bullets at most, 200 characters each and 700 in total, ordered retained, then discarded, then constraints.
- R-FIXENTRY-26: the budgets and the omission rule are written in the agent as rules, not implied by the template, so an entry is not padded to fill five sections.
- R-FIXENTRY-41: the head line, `Problem` and `- Fixed:` are always written; they are the whole of a cosmetic entry.
- R-FIXENTRY-42: `Context` is written when the entry carries a reproduction, a trace, a failing assertion or a verification, and omitted otherwise.
- R-FIXENTRY-43: `Intended fix` is written when a direction is known, and omitted otherwise.
- R-FIXENTRY-44: `Resolution proposal` is written when at least two paths have been instructed or a constraint survives whichever path wins, and omitted otherwise.
- R-FIXENTRY-45: an omitted block leaves no trace — no empty heading, no placeholder, no filler sentence — and the blocks that remain keep their order.
- R-FIXENTRY-61: an ASCII diagram is written inside `Context`, before the prose, when the defect crosses three hops or more.
- R-FIXENTRY-62: a hop is one handoff between two distinct named artefacts, counted on the arrows and not on the boxes; two symbols in one file are not a hop.
- R-FIXENTRY-63: a diagram is ASCII art in the sense of `commands/archi.md`, never Mermaid, and follows its style block.
- R-FIXENTRY-64: below three hops a diagram is written only when it replaces prose and is shorter than it.
- R-FIXENTRY-65: a diagram is an indented block of four spaces, never a fenced one.
- R-FIXENTRY-81: an enrichment routes by the nature of its material — evidence to `Context`, a path or a constraint to `Resolution proposal` — with `Context` as the default.
- R-FIXENTRY-82: an enrichment may create a block that was omitted, at its fixed position, and never rewrites a line already written.
- R-FIXENTRY-83: the head line, `Problem` and `Intended fix` are never rewritten by a capture; a contradiction is reported instead.
- R-FIXENTRY-84: an enrichment follows the shape of the entry it lands in, so a legacy entry keeps its bullets.
- R-FIXENTRY-85: an entry carried past its total budget by successive enrichments is reported as such, never trimmed, and the report names the follow-up.

## Acceptance Criteria

- AC-FIXENTRY-01: Given Moka capturing the OpenAPI version defect, whose chain runs four hops, when fixman writes the entry, then it carries the head line, the four `###` blocks in order and `- Fixed:`, holds the diagram inside `Context` as an indented block, and stays under 2000 characters excluding that diagram.
- AC-FIXENTRY-02: Given Lungo capturing a cosmetic P4 misalignment with no reproduction and no known direction, when fixman writes the entry, then the entry is a head line, a `### Problem` of two sentences at most and `- Fixed:`, and no other heading appears.
- AC-FIXENTRY-03: Given a defect that crosses two hops, when the entry is written, then no diagram is required and `Context` stays prose.
- AC-FIXENTRY-04: Given an entry that already carries `### Context`, when Ristretto captures new evidence naming its key, then the evidence appends to `Context` and every other line of the entry is byte-identical.
- AC-FIXENTRY-05: Given that same entry with no `### Resolution proposal`, when Ristretto brings a discarded path with its reason, then the block is created between `Intended fix` and `- Fixed:` and nothing already written changes.
- AC-FIXENTRY-06: Given a French-language project, when an entry is written, then the labels read `Problem`, `Context`, `Intended fix` and `Resolution proposal` in English while the prose is French.
- AC-FIXENTRY-07: Given `open-api-epic.fix.md` and its legacy `FIX-OPENAPIACME-1`, when a new bug of that epic is captured, then the new entry uses the blocks and `FIX-OPENAPIACME-1` is untouched; and when that legacy entry is enriched instead, then it receives another `- Context:` bullet rather than a `###` block.
- AC-FIXENTRY-08: Given Doppio running `fixman close` on an entry written in the new shape, when the run ends, then `- Fixed:` carries the date and the commit and `- Fixed:$` no longer matches that entry.

## Dependencies

- Depends on: nothing blocking. The diagram rules are cited from `commands/archi.md` directly, so the absent `schematic` skill blocks nothing.
- Blocks: nothing. The glossary pass the story plans can land before or after this change.

## Open Questions & Gaps

- OQ-FIXENTRY-1: the block labels are English inside a document whose header and body are in the project's language — is that the wanted mix, or should the labels follow the body?
- Proposition: English labels, on every project, with the body in the project's language.
- Rationale: `Broken`, `Observed` and `Fixed` are already English inside the French reference document, so English labels change nothing about the mix; `- Fixed:` is a frozen English invariant that a French label set would strand; the template lives in `agents/fixman.md`, whose markdown ships as product and is English by the global CLAUDE.md; and one label set means `^### Context$` greps the same across a French and an English project. Reverting costs four label words in the template and the canonical entry, nothing else.
- Resolution: 2026-08-11 — lgtm, Proposition retenue telle quelle. lgtm

- OQ-FIXENTRY-2: with four blocks instead of one `Context`, where does an enrichment land? The story did not see the question, and `agents/fixman.md:21` still answers it with a single destination.
- Proposition: route by the nature of the material — evidence to `Context`, a path or a constraint to `Resolution proposal`, `Context` as the default — and let an enrichment create a block that was omitted, at its fixed position, while never rewriting a line already written.
- Rationale: keeping the single `Context` destination would refill the block this story is emptying, and a routing rule costs one sentence in the agent; the alternative, letting the agent rewrite the block it judges stale, would break golden rule 3, which is what keeps enrichment cheap and auditable.
- Resolution: 2026-08-11 — lgtm, Proposition retenue telle quelle. Le mot « enrichment » lui-même reste discutable — il n'est glosé nulle part et n'a pas parlé au propriétaire du pipeline — mais le renommer est un chantier distinct, hors périmètre de cette story. lgtm

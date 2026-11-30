---
lastUpdate: '2026-10-31'
feature: relevant-oq
infix: RELEVANTOQ
status: IMPLEMENTED
statusDate: '2026-10-31'
commit: 'a8249a1'
sources: '[relevant-oq.story.md](relevant-oq.story.md), [relevant-oq.brainstorm.md](relevant-oq.brainstorm.md), [relevant-oq.analysis.md](relevant-oq.analysis.md), [open-question.epic.md](../../open-question.epic.md)'
---
# Design: sort a doubt before it becomes an Open Question or a Gap


## Goal

Create `skills/relevant-oq/SKILL.md`, the procedure that storyman, bsman, the `brainstorm` skill, designman and epicman run on each doubt before writing it, and that boss runs on the entries it reads. A doubt is asked, decided and signed `lgtm (<agent>)`, or not written. Every passage that still says on its own when to open an entry, or that only the human fills a Resolution, goes. boss gains the `rloq` batch run: each story up to its design DRAFT, the relevant entries gathered in the epic bulk. The why is in the [story](relevant-oq.story.md), the evidence in the [analysis](relevant-oq.analysis.md).

No code ships. The contracts are sections of markdown prompts; this document fixes what each section must say, not its prose.

## Boundaries

```
  Arrow = depends on, labelled by how: skill load, Task call. The dotted
  arrow cites without loading. No loop: `relevant-oq` names no other skill.

  OQ writers [modified]                        agent `boss` [modified]
  storyman, bsman, designman,                    │             │
  epicman, skill `brainstorm`                    │ load,       │ Task: resolve
      │                                          │ to sort     │ at the start,
      ├─ load ───────────────┐                   │             │ gather at the
      │                      ↓                   ↓             │ end of rloq
      │                  skill `relevant-oq` [new]             ↓
      │                      ↑                           agent `bulkman`
      │                      · cites
      ├─ load ──→ skill `open-question` [modified]
      │
      └─ load, when a bulk exists ──→ skill `bulk` [modified]
```

### skill `relevant-oq` — new

File `skills/relevant-oq/SKILL.md`, in English, about 100 lines, frontmatter `name: relevant-oq`. Its `description` is the routing surface: the three outcomes and the loaders (writers before their Open Questions & Gaps section, boss to sort).

```
input:  one doubt an agent is about to write as an OQ or a Gap,
        read against the document's sources and language
order:  1. split a doubt carrying two decisions; sort each part
        2. nothing  if verifiable, dependent, or an agent action;
                    a contradiction found while verifying is asked, as a Gap
        3. ask      if any of the four criteria holds
        4. decide   otherwise
output: ask     → OQ or Gap, Resolution empty, Proposition on the defaults
        decide  → OQ, Proposition on the defaults, motive in the Rationale,
                  Resolution `lgtm (<agent>)`; folded by the next update,
                  never in the bulk
        nothing → no entry; fact asserted, root key cited, or the
                  agent's action named in its report
scope:  a doubt before it is written; a pending entry is neither
        removed nor reclassified
```

A `decide` entry, as designman writes it:

```
- OQ-FOO-4: Which formatter runs on the repo: Prettier, already configured, or oxfmt?
- Proposition: Prettier, configured in package.json and maintained.
- Rationale: interchangeable tools; the one in place wins while maintained.
- Resolution: lgtm (designman)
```

Parts, in this order; the skill rewrites the story's §Trier un doute in English and does not copy it: outcomes and order (R-RELEVANTOQ-01 to 09), the four `ask` criteria with their two look-alike exceptions, defaults and sources (21 to 24), writing an entry (41 to 43), examples one line each taken from the AC (Rust or TypeScript, Prettier or oxfmt, Terraform, days before data goes stale). The corpus is not copied.

Guarantees:

- It names no other skill, and neither the BR registry nor a BR: the registry is not a source.
- It adds no field, key, marker or section: `lgtm (<agent>)` is a Resolution value, and `bulker` parses entries unchanged.
- To arbitrate (French « trancher », UL §Writing in French) stays the human's act. French passages name the outcomes `ask`, `decide` and `nothing` in backticks.

### skill `open-question` — modified

§Rules only: R-RELEVANTOQ-61. The description and §Gap vs Open Question keep the autonomous call, which is now the `decide` outcome. §Format, §The key and §Lifecycle are unchanged.

### skill `bulk` — modified

§Authority rule, line « born empty in the bulk too — nothing is ever prefilled »: R-RELEVANTOQ-66. No other section, no `bulker` code.

### OQ writers — modified

Each writer loads `open-question` and `relevant-oq` before writing its Open Questions & Gaps section and signs its `decide` entries with its own name. Sections touched (R-RELEVANTOQ-62, 63):

- `agents/storyman.md` (French), §Open Questions: the first paragraph (« vrais arbitrages… Reste sélectif ») becomes the load of `relevant-oq`; the « seul l'humain la remplit » sentence of « Format imposé » gains the signed exception. « Update systématique » and the closing line are unchanged.
- `agents/bsman.md`: Golden Rule 5, Step 1 (story without AC), template subsection "Open Questions & Gaps" (trigger, "you never fill it", "one Gap line" for a blocking upstream doubt).
- `skills/brainstorm/SKILL.md`: §Acceptance Criteria challenge last line, template subsection "Open Questions & Gaps" (trigger, "never prefill it"). Questions asked during an interactive session are dialogue, outside the skill; an answer given in session is `nothing`.
- `agents/designman.md` (French): the intro sentence « Tout arbitrage nécessaire devient une entrée Open Questions & Gaps » becomes « tout doute passe par `relevant-oq` ; seuls `ask` et `decide` deviennent une entrée ». Objective 3 (« exposer le Gap ») stays: a boundary that cannot be drawn is `ask`. §Skills à charger: the `open-question` bullet (« la Resolution naît vide, seul l'humain la remplit », « un doute amont qui te bloque devient un Gap qui le référence ») and a new `relevant-oq` bullet. §Le scope du design doc, « Lieux de documentation ». §Identifiants, AC and Infix lines.
- `agents/epicman.md` (French), §Règles d'or: new rule 5. Rules 1 to 4 are untouched; epicman loads neither skill today.

Out of scope, left to business-rules-out: the BR passages (storyman « une BR nécessaire mais absente du registre devient une Open Question », bsman Step 1 BR paragraph, `brainstorm` §Business Rules and its §Final Output bullet, `skills/business-rule/SKILL.md`). This story neither edits them nor adds any BR behaviour.

### agent `boss` — modified

File `agents/boss.md`. Sections touched: the `rloq` paragraph of the intro, Pipeline Overview step 4, Phase 2 (stop line, human answers), §Sorting Open Questions, §Phase 8.

```
boss <stories> [until <stage>] rloq
  start:     epic bulk with filled Resolutions → bulkman resolve <epic>, then the usual folding
  per story: relevant OQ pending → story, brainstorm, design DRAFT on the Propositions, stop before code
  end:       bulkman <epic>; the report points to <epic>.bulk.md
```

Errors: `bulkman resolve` exit 3 (drift, unparsable or keyless entry) leaves every story where it stands; the report names the keys and the reason. Exit 2 and 4 are reported the same way, never worked around.

### Glossary and README — modified

`ubiquitous-language.md`, §Doubt and arbitration, terms Open Question and Resolution; `README.md`, §`open-question` and `bulk`, first paragraph: R-RELEVANTOQ-65.

## Technical Constraints

- Markdown prompts read by LLMs. No hook, schema or CI runs the sort, and agents will apply it unevenly; the replay of the brainstorm's Axis 6 measures that once, at implementation.
- Loading: designman has the `Skill` tool; boss and bsman have no `tools:` allowlist; storyman and epicman have no `Skill`, so they read `<claude-config>/skills/relevant-oq/SKILL.md`, and their load line gives that path.
- Context: five writers and boss load the skill, which keeps it to about 100 lines.
- `bulker` already keeps signed entries out: `planRefresh` (`code/bulker/src/plan-refresh.ts`) drops every source entry whose Resolution is filled, and `resolve` applies only entries whose source Resolution is empty. The bulk skill line documents that behaviour; no code change.
- boss calls bulkman through Task, reads its JSON report and exit code (`agents/bulkman.md` §Exit codes).
- Checking an installed tool: `command -v` on Linux and macOS, `Get-Command` on Windows.

## Requirements

### Sorting a doubt

All in `skills/relevant-oq/SKILL.md`.

- R-RELEVANTOQ-01: the skill sorts one doubt, before it is written, into exactly one of `ask`, `decide`, `nothing`. It never removes or reclassifies a pending entry.
- R-RELEVANTOQ-02: order: a doubt carrying two decisions is split and each part sorted; then `nothing` is checked, then `ask`; `decide` applies otherwise.
- R-RELEVANTOQ-03: `nothing` applies when the answer is readable in the code, git, the epic or the UL; when the human already gave it in the session or the agent's prompt; when the doubt follows from an open entry; or when it is an agent's action (fold a story, complete a doc plan, `storyman update`, measure after delivery).
- R-RELEVANTOQ-04: a contradiction found while verifying (the code or a document against the story) is never a verified answer: it is `ask`, as a Gap, never settled in favour of the code.
- R-RELEVANTOQ-05: `ask` applies when one criterion holds: costly to undo (persisted data to migrate, a consumer outside the module broken, several modules rewritten); it moves a boundary or a location between apps, modules or packages, a public contract or a format another program reads; it depends on what only the human knows (budget, risk appetite, priority between sub-projects, human effort, state outside the repo); it changes what the end user sees or what the feature delivers.
- R-RELEVANTOQ-06: `decide` covers interchangeable options (tool, library, internal name or format, schedule), a number adjustable by config, and a doubt meeting no criterion. A tool choice that also fixes a boundary, or a number that encodes a business tolerance or a cost, meets an `ask` criterion first.
- R-RELEVANTOQ-07: `ask` writes one OQ or Gap with an empty Resolution and a Proposition built on the defaults of R-RELEVANTOQ-21 and 22.
- R-RELEVANTOQ-08: `nothing` writes no entry: a fact is asserted where it applies; a dependent doubt follows the root entry's Proposition in the body and cites its key; an agent action is named in the agent's report (a brainstorm's Next Steps).
- R-RELEVANTOQ-09: `decide` writes one OQ: the choice as Proposition, built on the defaults; the motive in a one-sentence Rationale; `Resolution: lgtm (<agent>)`, `<agent>` being the writer (`storyman`, `bsman`, `brainstorm`, `designman`, `epicman`, `boss`). The writer never folds it in the same run: the next update of the document folds it like a human answer. The human contests it by replacing the Resolution before that update, or after the fold by `storyman update <feature> : <event>`.
- R-RELEVANTOQ-11: frontmatter `name: relevant-oq` and a `description` naming the outcomes and the loaders; in English, about 100 lines, naming no other skill, neither the BR registry nor a BR.

### Defaults and sources

All in `skills/relevant-oq/SKILL.md`.

- R-RELEVANTOQ-21: the default tool is the one already in place, as long as its maintainers keep it alive; otherwise the most modern standard the industry accepts.
- R-RELEVANTOQ-22: the other defaults: the lightest option without added rigour (branch protection, proof, snapshot), and no UL term that neither the code nor a contract uses. These defaults also make the Proposition of an `ask` entry.
- R-RELEVANTOQ-23: "in place" is read from the project's manifests and CLAUDE.md, then the global CLAUDE.md, then the machine (installed tool). Other repos are not browsed.
- R-RELEVANTOQ-24: a protection or a proof is imposed only when a manifest, a CLAUDE.md, the README or an upstream document requires it; one that a client project's CLAUDE.md requires is applied without a question.

### Writing an entry

All in `skills/relevant-oq/SKILL.md`; applies to `ask` and `decide` entries alike.

- R-RELEVANTOQ-41: the head line ends with the question the human decides and a `?`, fits in about 150 characters, carries one decision, names the options by their consequence.
- R-RELEVANTOQ-42: the head line uses UL or plain words only, in the document's language: no term coined in the document, no key other than the entry's own (`R-`, `AC-`, `BR-`, another entry's), no `file:line`.
- R-RELEVANTOQ-43: a Gap head line names what is missing or contradictory, then the decision expected; a Gap with no decision for the human is an agent action, so `nothing`. Final test: the entry reads in the bulk without its source.

### Wiring the writers

- R-RELEVANTOQ-61: `skills/open-question/SKILL.md` §Rules: Be selective names `relevant-oq` for opening and wording an entry; « Resolution is born EMPTY » gains one exception, a `decide` choice signed `lgtm (<agent>)` by the agent that made it, `lgtm (boss)` being one case; in Ownership, the "blocked on" Gap line becomes R-RELEVANTOQ-08's citation in the body.
- R-RELEVANTOQ-62: storyman, bsman, the `brainstorm` skill, designman and epicman load `open-question` and `relevant-oq` before writing their Open Questions & Gaps section, through whichever mechanism their tools allow.
- R-RELEVANTOQ-63: no writer passage says on its own when to open an entry, nor that only the human fills a Resolution, BR passages excepted (business-rules-out). A story without AC or without Infix and a missing doc place become a line of the report naming the `storyman update` to run, no Gap; without an Infix designman writes nothing, an R- needs one.
- R-RELEVANTOQ-64: a modified passage in a French agent stays in French and names the outcomes in backticks; « trancher » is never used for the agent's choice.
- R-RELEVANTOQ-65: the implementation edits `ubiquitous-language.md` and `README.md` itself, since docman never writes the glossary (`agents/docman.md` §UL and BR proposals); at submit docman finds these plan lines done. Open Question: a real choice the human must arbitrate, or a call made autonomously and signed `lgtm (<agent>)`. Resolution: born empty and only the human fills it, the signature `lgtm (<agent>)` of a `decide` choice being the only exception. README: one sentence saying a doubt is sorted before it is written.
- R-RELEVANTOQ-66: `skills/bulk/SKILL.md` §Authority rule, the born-empty line: an entry signed `lgtm (<agent>)` in its source never enters the bulk.

### boss

All in `agents/boss.md`.

- R-RELEVANTOQ-71: §Sorting Open Questions loads `relevant-oq` and keeps no criterion of its own. `ask` stays pending; an entry with an empty Resolution that the skill classes `decide` or `nothing` gets `Resolution: lgtm (boss)`; an entry already signed `lgtm (<agent>)` is left as is. The criterion bullets and the "every prompt carries the criterion" paragraph go; the "one exception" sentence points to `open-question` §Rules.
- R-RELEVANTOQ-72: the intro `rloq` paragraph: an `rloq` run takes each story up to its design DRAFT and gathers the relevant entries of the batch in the epic bulk. The two examples stay; "Choose the best practice and state of the art choice" points to the skill's defaults.
- R-RELEVANTOQ-74: Pipeline Overview step 4 and the Phase 2 stop line: with `rloq`, a story carrying a pending `ask` entry in its story, brainstorm or design goes on to the design DRAFT, the next agents assuming the Propositions, and stops before code, never past the request's `until`. A story with none continues as without `rloq`.
- R-RELEVANTOQ-75: Phase 2 human answers: in an `rloq` run whose epic bulk carries filled Resolutions, `bulkman resolve <epic>` runs before any story moves, then the existing routing to the owners. A refused resolve advances no story and the report says why. The routing reads `lgtm (<agent>)` like `lgtm (boss)`: not a human answer.
- R-RELEVANTOQ-76: with `rloq`, the prompts to bsman and designman name the pending entries to assume by key; a design doubt that contradicts one of them becomes a Gap of the design, both entries stay pending and the design stays DRAFT.
- R-RELEVANTOQ-77: §Phase 8: an `rloq` run on an epic runs `bulkman <epic>` after the last document stage, and the bulk joins that stage's commit. The report's relevant OQs block becomes one line pointing to `<epic>.bulk.md` with the pending count; a story outside an epic has no bulk, and the report lists its relevant entries with key, file and Proposition. The count line counts `lgtm (<agent>)` entries, `lgtm (boss)` included.

## Acceptance Criteria

- AC-RELEVANTOQ-1 : Given un doute qui engage la suite (le langage d'une librairie, qui décide qui pourra la consommer ; l'emplacement d'un module ; un budget ; un effort demandé à Nicolas ; ce que voit l'utilisateur final), When un agent écrit son document, Then le doute devient une OQ ou un Gap à Resolution vide, dont la Proposition suit les mêmes choix par défaut qu'un doute que l'agent décide seul.
- AC-RELEVANTOQ-2 : Given un choix entre outils qui rendent le même service (Prettier ou oxfmt), ou un nombre ajustable par config, When un agent écrit son document, Then il écrit une OQ dont la Proposition est l'outil déjà en place chez Nicolas, sinon le standard moderne accepté, ou la valeur retenue, et signe sa Resolution `lgtm (<agent>)` ; l'entrée n'apparaît jamais dans le bulk, l'update suivant du document l'intègre comme une réponse de Nicolas, et Nicolas la conteste en remplaçant la Resolution avant cet update.
- AC-RELEVANTOQ-3 : Given une réponse lisible dans le code, git, l'epic ou l'UL, ou déjà donnée par Nicolas dans la session ou le prompt de l'agent, un doute qui découle d'une question encore ouverte, ou une action qui revient à un agent, When un agent écrit son document, Then il n'ouvre aucune entrée : il affirme la réponse, renvoie à la question racine, ou nomme l'action dans son compte-rendu.
- AC-RELEVANTOQ-4 : Given une protection, une preuve ou un terme d'UL qu'aucune source n'impose (manifestes et CLAUDE.md du projet, CLAUDE.md global, README, documents amont), When un agent écrit son document, Then il ne le propose ni ne le demande ; une protection ou une preuve que le CLAUDE.md d'un projet client exige est appliquée sans question.
- AC-RELEVANTOQ-5 : Given une entrée, OQ ou Gap, écrite par un agent, When Nicolas la lit dans le bulk sans ouvrir sa source, Then sa ligne de tête finit par la question qu'il doit trancher et un « ? », tient en environ 150 caractères, porte une seule décision, nomme les options par leur conséquence, n'emploie que des termes de l'UL ou du langage courant, sans clé ni `fichier:ligne`, dans la langue du document.
- AC-RELEVANTOQ-8 : Given un run boss `rloq` sur plusieurs stories d'une epic, When il se termine, Then chaque story qui porte une OQ pertinente est passée par story, brainstorm et design, laissé DRAFT sur les Propositions, et s'est arrêtée avant le code, sans dépasser le `until` de la demande ; une story sans OQ pertinente a continué comme avant ; le bulk de l'epic porte les entrées pertinentes en attente de toutes les stories, brainstorms et designs du batch, et le compte-rendu y renvoie. Relancée après les réponses de Nicolas dans le bulk, la même demande les recopie dans leurs documents et les intègre avant de faire avancer une story.
- AC-RELEVANTOQ-7 : Given les cas limites métier, When on les rejoue, Then un choix d'outil qui fixe aussi une frontière (un script de test par module ou un seul à la racine) est posé ; un nombre qui encode une tolérance métier ou un coût (au bout de combien de jours une donnée est périmée) est posé ; une contradiction entre le code ou un document et la story est posée en Gap, jamais décidée en faveur du code ; un outil installé partout chez Nicolas l'emporte sur un plus moderne (Terraform face à OpenTofu), sauf si ses mainteneurs l'ont abandonné ; un doute à deux décisions est scindé et chaque part triée ; une entrée en attente n'est ni retirée ni reclassée ; un même doute reçoit la même issue chez storyman, bsman, la skill `brainstorm`, designman, epicman et boss ; une story hors epic, dans un run `rloq`, n'a pas de bulk et le compte-rendu liste ses entrées pertinentes avec leur fichier ; un bulk déjà présent est reconstruit sans perdre une réponse, et un resolve refusé (question modifiée dans sa source) n'avance aucune story, le compte-rendu dit pourquoi ; un doute du design qui contredit une Proposition du brainstorm supposée plus tôt devient un Gap du design, les deux entrées arrivent dans le bulk et le design reste DRAFT.

Edge cases to test:

- The human already settled a doubt in the session (interactive brainstorm) or in the agent's prompt (a boss instruction): the answer is asserted, no entry.
- The tool in place is abandoned by its maintainers: the signed OQ proposes the modern standard.
- bsman or designman meets a story without AC, or a doc place missing from the plan: no Gap; the report names the `storyman update`.
- A doubt follows from a pending upstream entry: no entry, no "blocked on" line; the body follows the root's Proposition and cites its key.
- A client project's CLAUDE.md requires branch protection: applied without asking. Without that line, not proposed.
- A signed `lgtm (designman)` entry: absent from the bulk; the human replaces its Resolution before the next update, which folds his answer instead.
- boss reads a formatter entry with an empty Resolution and signs `lgtm (boss)`; an entry on a library's language stays pending.
- `rloq` on three stories of an epic, one with a relevant brainstorm OQ: that story stops at design DRAFT, the two others reach submit, the bulk carries the pending entries of the batch, the report points to it.
- `rloq ... until brainstorm`: every story stops at brainstorm, the bulk is still gathered.
- Rerun after answers in the bulk: resolve copies them, the owners fold them, the story advances. A drifted question refuses the resolve: no story advances, the report names the keys.
- A story outside an epic under `rloq`: no bulk, the report lists its relevant entries with their file.
- A design doubt contradicts a brainstorm Proposition assumed earlier: a design Gap, both entries in the bulk, the design stays DRAFT.

## Dependencies

- Depends on: nothing. bulk-oq-flow and bulk-resolve-copy are SUBMITTED.
- business-rules-out (epic compound-plugins) edits the same writers, boss, `open-question` and `bulk` afterwards, and owns the BR removal listed in §OQ writers. Each story edits its own sections.

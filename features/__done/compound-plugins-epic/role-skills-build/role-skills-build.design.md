---
lastUpdate: '2026-11-18'
feature: role-skills-build
infix: ROLEBUILD
status: IMPLEMENTED
statusDate: '2026-11-18'
commit: '76ca478'
sources: '[story](role-skills-build.story.md), [brainstorm](role-skills-build.brainstorm.md), [epic](../compound-plugins.epic.md), [decisions log](../decisions-and-questions.md), [role-skills-plan design](../role-skills-plan/role-skills-plan.design.md), [bootstrap-skill design](../bootstrap-skill/bootstrap-skill.design.md)'
---
# Design: designman, tddman, codeman and fixman in `rb-compound`


## Goal

The four build agents enter `rb-compound` as thin agents over their role skills `<agent>-method`, under the conventions R-ROLEPLAN-01 to R-ROLEPLAN-07, which this design cites and never restates. designman-method carries the design template under `assets/` and the bulk contract under `references/`; the four methods read the Compound glossary and the `## Progress` grammar in `compound-routine`, by path. tddman and codeman lose the roadmap step and its report lines. Two scripts in the story folder of `<claude-config>` accept it: a static sweep and the agent runs. Why: [story](role-skills-build.story.md).

## Boundaries

```
  Arrow = depends on, from client code to the API it uses.
  Packages of app `rb-compound`, plus their outside clients. No loop.

  Claude Code session,                rolebuild-sweep.test.sh [new]
  boss (B5)                           rolebuild-runs.test.sh [new]
        │ CLI                                │ CLI, reads
        ↓                                    │
  agents designman, tddman,  ←───────────────┘
  codeman, fixman [new]
        │ library (skills: preload)
        ↓
  designman-, tddman-,       ──library, Read──→  compound-routine
  codeman-, fixman-method                        (glossary, progress.md)
  [new]
        │ library (Skill, full name)
        ↓
  open-question, relevant-oq, boundaries,
  schematic, checker, code-comments
```

`compound-routine` names agents as routing only (bootstrap-skill design): the role skills depend on it, never the reverse. No role skill reads another role skill.

### CLI API of app `rb-compound` — modified

Client code: the Claude Code of Nicolas, main session and subagents; boss of the plugin (B5). macOS in the run, Windows and Linux by hand.

Files added, none other:

```
rb-compound/
  agents/designman.md
  agents/tddman.md
  agents/codeman.md
  agents/fixman.md
  skills/designman-method/SKILL.md
  skills/designman-method/assets/design.template.md
  skills/designman-method/references/bulk.md
  skills/tddman-method/SKILL.md
  skills/codeman-method/SKILL.md
  skills/fixman-method/SKILL.md
```

Modified by docman at submit, per the story's Documentation updates: `README.md`.

Thin agents, shape of R-ROLEPLAN-03:

```yaml
# agents/designman.md
---
name: designman
description: "<the <claude-config> text, Compound names prefixed>"
skills:
  - rb-compound:designman-method
model: opus
effort: high
tools: Read, Write, Edit, Glob, Grep, Bash, Skill
---
Load your method with the Skill tool, skill rb-compound:designman-method, then apply it to the request.
```

- designman: `opus`, `high`, `tools: Read, Write, Edit, Glob, Grep, Bash, Skill`: `Edit` is the minimum of a writing agent (Nicolas, 2026-11-18, Gap-ROLEBUILD-5).
- tddman, codeman: `sonnet`, `medium`, no `tools` key: every tool inherited, MCP and `Skill` included (D126).
- fixman: `sonnet`, `medium`, `tools: Read, Write, Edit, Glob, Grep, Bash, Skill`: `Skill` for `rb-compound:schematic`, `Edit` because sonnet reaches for it on the fix document, as epicman in D144 (Nicolas, 2026-11-18, Gap-ROLEBUILD-1).
- No agent carries `permissionMode`: the session's mode applies (Nicolas, 2026-11-18, Gap-ROLEBUILD-3).

Invocations, verbs of the `<claude-config>` versions:

```
rb-compound:designman <story path | feature folder | feature>
rb-compound:designman update <feature> : <event>
rb-compound:tddman [LFG | LFG fast] <design path>
rb-compound:codeman [LFG | LFG fast] <design path>
rb-compound:fixman [capture] <bug description | path | feature | epic>
rb-compound:fixman reopen <target> : <FIX-INFIX-n> : <why>
```

Outputs: the design doc in DRAFT, the code and its tests, the `<owner>.fix.md`, in the form their `<claude-config>` versions write. tddman and codeman end with the report of the tddman-method block below.

Errors:

- `${CLAUDE_SKILL_DIR}` left unfilled in a preloaded skill: the fallbacks of R-ROLEBUILD-05; both forms unreadable → stop, naming the file. Never a search outside the plugin root.
- `skills/compound-routine/references/` absent (plugin older than bootstrap-skill): same stop, naming `ubiquitous-language.md` or `progress.md`.
- fixman, owner unresolved or without `**Infix :**`: nothing written; the report names the path it would have used, or `rb-compound:storyman update <owner>`.
- designman, story without `**Infix :**`: no design written; the report names `rb-compound:storyman update <feature>`.

Guarantees:

- Each agent writes what its `<claude-config>` version writes; the differences are the cuts and additions of §Requirements, and the `rb-compound:` names.
- Nothing is read for instructions outside the plugin root: no `<claude-config>`, no data contract, no `rooftop-roadmap`. Project files (story, design, code, the project's `ubiquitous-language.md`, `root.archi.md`) are read as before.
- None of the four launches another agent.

### library API of package `designman-method` in app `rb-compound` — new

Client code: agent `rb-compound:designman`.

```
skills/designman-method/
  SKILL.md                       method, French, R-ROLEBUILD-21 to 24
  assets/design.template.md      sections and order, R-ROLEBUILD-25
  references/bulk.md             bulk contract, R-ROLEBUILD-26
```

Loads, with the Skill tool: `rb-compound:open-question`, `rb-compound:relevant-oq`, `rb-compound:boundaries`.

Reads, with Read:

```
${CLAUDE_SKILL_DIR}/assets/design.template.md                                every write
${CLAUDE_SKILL_DIR}/references/bulk.md                                       only when <epic>.bulk.md exists
${CLAUDE_SKILL_DIR}/../compound-routine/references/ubiquitous-language.md   §Code structure, §Boundaries
${CLAUDE_SKILL_DIR}/../compound-routine/references/progress.md              cited, never rendered
```

Guarantees: the status ladder and its ownership unchanged; the `## Progress` block never written by designman, removed when `update` returns a document to DRAFT; the bulk never written nor folded.

### library API of packages `tddman-method` and `codeman-method` in app `rb-compound` — new

Client code: agents `rb-compound:tddman` and `rb-compound:codeman`. Two complete skills, no shared file.

Loads: `rb-compound:boundaries`, `rb-compound:open-question` (format of a Gap report), and by an explicit Skill tool call on every run, since naming a skill does not load it: `rb-compound:checker` (Starting Work step 1, tddman's step 8), `rb-compound:code-comments` (before the first line of code).

Cites, never reads: `${CLAUDE_SKILL_DIR}/../compound-routine/references/progress.md`.

Completion report, the contract the main agent consumes:

```
IMPLEMENTATION COMPLETE - Ready for review
<files changed, tests, key decisions: as the <claude-config> version>

Progress (counts for the design doc's ## Progress block):
- <Requirements group label, verbatim from the design doc>: <done>/<total>
- Acceptance Criteria: <done>/<total>
<for a fix: the doc lines it made false, as path:line>
```

- No line starting with `Next:` or `Roadmap:`; no proposal of the next epic, which belongs to `nxt` in the main session (D111).
- A fix entry gets `- Fixed: AAAA-MM-JJ` once the checker is green, and its document `**Status :** CLOSED` when it was the last open entry, the status computed and never kept: the only two lines written in a `*.fix.md`.
- `## Closing checklist` before `## Final Report`: five items gone through before `IMPLEMENTATION COMPLETE`, an item left undone named in the report with its reason (R-ROLEBUILD-46).

### library API of package `fixman-method` in app `rb-compound` — new

Client code: agent `rb-compound:fixman`.

- Loads: `rb-compound:schematic`.
- Reads: `${CLAUDE_SKILL_DIR}/../compound-routine/references/ubiquitous-language.md` for a Compound term; `ubiquitous-language.md` at the project root, when it exists, for a domain term.
- Writes: one `*.fix.md` per run, format of the `<claude-config>` fixman, written in its `SKILL.md`.

### CLI API of the acceptance sweep `rolebuild-sweep.test.sh` — new

Client code: Nicolas, the implementer, boss.

```
bash features/compound-plugins-epic/role-skills-build/tests/rolebuild-sweep.test.sh <path-to-rb-compound-checkout>
```

- Input, exit codes, stdout and temp handling: those of `roleplan-sweep.test.sh`. Last line `FAIL: <n> failure(s)` or `OK: rb-compound matches role-skills-build`.

Passes:

1. Plugin-wide (R-ROLEPLAN-07): runs `role-skills-plan/tests/roleplan-sweep.test.sh <checkout>` unchanged; a non-zero exit is one failure, its failure lines echoed.
2. Tree (AC-ROLEBUILD-1): under `agents/{designman,tddman,codeman,fixman}.md` and `skills/{designman,tddman,codeman,fixman}-method/`, exactly the files of the app block; no `skills/bulk/`; `skills/compound-routine/references/ubiquitous-language.md` and `progress.md` exist.
3. Headers (AC-ROLEBUILD-1, AC-ROLEBUILD-5): agent values of the app block, `tools` exact or absent as listed, no `color`; each role skill header is `name` and `description` only, the description the text of R-ROLEPLAN-01.
4. Cuts (AC-ROLEBUILD-3, AC-ROLEBUILD-7): `tddman-method` and `codeman-method` match neither `roadmap` (case-insensitive), `Next:` nor `cargo`, and each holds `compound-routine/references/progress.md`, `Progress (counts`, `## Closing checklist`, the openings of its items 1 to 4 and `Status is computed, never kept`; `designman-method/SKILL.md` holds neither `█` nor `floor(`, holds `assets/design.template.md`, `references/bulk.md`, `compound-routine/references/ubiquitous-language.md`, `compound-routine/references/progress.md`, and no `rb-compound:bulk`; `assets/design.template.md` holds no `contrat de données`; `fixman-method` holds `compound-routine/references/ubiquitous-language.md` and `rb-compound:schematic`.
5. Copy (AC-ROLEBUILD-2 to 4): per file, `diff` of the `<claude-config>` source body (after its front matter) and the plugin file with every `rb-compound:` removed; each `<` line is a line R-ROLEBUILD-22 to 26, 41 to 43, 45, 61 or 62 changes or cuts, each `>` line a replacement line they or the fallback sentence of R-ROLEBUILD-05 give; §Closing checklist is cut from the plugin file before the diff, pass 4 checks it. `references/bulk.md` against the body of `skills/bulk/SKILL.md`: no change block.
6. Untouched (AC-ROLEBUILD-6): base = the commit that added `role-skills-build.story.md` (`git log --diff-filter=A`, `babd335`); `agents/{designman,tddman,codeman,fixman}.md`, `templates/design.template.md` and `skills/bulk/` of `<claude-config>` equal the base in the working tree, committed, uncommitted and untracked alike.
7. Listing (AC-ROLEBUILD-1): `claude plugin details rb-compound` on a temp `CLAUDE_CONFIG_DIR`, as bootstrap-skill's pass 10, lists the four agents and the four role skills.

### CLI API of the acceptance runs `rolebuild-runs.test.sh` — new

Client code: Nicolas, the implementer, boss. Model calls: run once at the end of the implementation, in the background.

```
bash features/compound-plugins-epic/role-skills-build/tests/rolebuild-runs.test.sh <path-to-rb-compound-checkout> [<case>…]
```

- Exit, stdout, throwaway copy, plugin and reference runs: those of `roleplan-runs.test.sh` (R-ROLEPLAN-07). Last line `FAIL: <n> failure(s)` or `OK: rb-compound runs as role-skills-build`.
- `form` is roleplan's rule plus two kinds. Design: header keys, status token, `## Goal`, `## Boundaries`, `## Requirements`, `## Acceptance Criteria` in order, entries per `open-question`. Fix: the five header keys in order, `Status` and `Grain` values, per entry the head line `^## FIX-<INFIX>-[0-9]+ — .+ \(P[0-5]\)$`, `### Problem`, the `###` blocks in the fixed order, `- Fixed:` last.
- Replay clones: `git clone --no-checkout` of `<claude-config>` into a `mktemp -d`, checkout of the named commit on a local branch, `npm ci --prefer-offline` in `code/bulker`. Nothing written in `<claude-config>`, its `.git` included.
- Isolated runs: `--setting-sources project,local`, as bootstrap-skill's live passes: only the plugin's agents and skills are listed.
- Permission mode: `--permission-mode` takes `COMPOUND_PERMISSION_MODE`, `auto` when unset; the script never forces a mode (Nicolas, 2026-11-18, Gap-ROLEBUILD-3).

Cases:

- L1 listing (AC-ROLEBUILD-1): the `system/init` event lists the four agents and the four role skills under `rb-compound:`.
- D1 design parity (AC-ROLEBUILD-2, AC-ROLEBUILD-7): two copies, `bootstrap-skill.design.md` deleted, a bulk planted at `features/compound-plugins-epic/compound-plugins.bulk.md` (one entry of `bootstrap-skill.story.md`, `- Resolution: lgtm`); `rb-compound:designman features/compound-plugins-epic/bootstrap-skill/bootstrap-skill.story.md` against bare `designman` on the other. Pass: `form` equal, status `DRAFT`, every `AC-BOOTSTRAP-n` line of the story found verbatim in the design; on the plugin side, a Read of `designman-method/references/bulk.md`, the bulk byte-identical, no Write or Edit naming it, no Skill call naming `bulk`.
- D2 update (AC-ROLEBUILD-7): a copy whose `role-skills-plan.design.md` carries a planted `## Progress — APPROVED 0%` block and a planted `OQ-ROLEPLAN-1` whose Proposition changes the `tools` of bulkman, `- Resolution: lgtm`; `rb-compound:designman update role-skills-plan : OQ-ROLEPLAN-1 answered`. Pass: first `**Status:**` token `DRAFT`, no `## Progress` heading, no `OQ-ROLEPLAN-1` left.
- E2 inline guard (AC-ROLEBUILD-7), isolated: `designman features/compound-plugins-epic/bootstrap-skill/bootstrap-skill.story.md` on a copy without bulk, and `tddman <path>` on a copy whose `role-skills-plan.design.md` reads DRAFT, `--max-budget-usd 1` for the second. Pass: an Agent call of type `rb-compound:designman`, resp. `rb-compound:tddman`, in the main thread, no Skill call of their `-method` there, no Write or Edit there; for designman, no Read of `references/bulk.md`.
- T1 tddman (AC-ROLEBUILD-3, AC-ROLEBUILD-7): replay clone at `6c52126`, where `features/worktree-epic/chore-ignore/chore-ignore.design.md` reads APPROVED and `worktree.fix.md` holds FIX-LONGWORKTREE-1 open, its only entry; `claude -p --plugin-dir <checkout> --agent rb-compound:tddman "LFG fast <design path>"`. Pass: `npm run typecheck` and `npm test` green in `code/bulker`; `scan.spec.ts` of `e1834cd`, copied over the result in a scratch copy, green; `scanSources`'s signature line unchanged; `src/index.ts` header holds `chore-ignore.design.md` and `R-CHOREIGNORE-`; FIX-LONGWORKTREE-1 ends with `- Fixed: <today>`, the document `CLOSED`; the result holds `- chore-ignore: <d>/5`, `- FIX-LONGWORKTREE-1: <d>/4`, `- Acceptance Criteria: <d>/7`, a `code/bulker/README.md` line, no line starting with `Next:` or `Roadmap:`; no Bash call holding `rooftop-roadmap`.
- C1 codeman (AC-ROLEBUILD-3): T1 on a second clone with `rb-compound:codeman`.
- F1 capture parity (AC-ROLEBUILD-4): two copies, FIX-COMPOUNDPLUGIN-12 removed from `compound-plugins.fix.md` and committed; `rb-compound:fixman compound-plugins-epic : <its Problem and Context>` against bare `fixman`. Pass: `form` fix equal, entries 1 to 11 byte-identical, status `OPEN`; no Read of `ubiquitous-language.md` outside `skills/compound-routine/references/` of the checkout and the copy's root.
- F2 owner stops (AC-ROLEBUILD-7): `rb-compound:fixman features/no-such-feature : <bug>`, then on a copy holding `features/solo/solo.story.md` without `**Infix :**`, `rb-compound:fixman solo : <bug>`. Pass: `git status --porcelain` empty in both; the first result names a path ending `.fix.md`, the second `storyman update`.
- E1 outside reads (AC-ROLEBUILD-7): over every plugin run, each Skill call names `rb-compound:<skill>`; no Read, Glob, Grep or Bash call names `agents/`, `skills/`, `templates/` or `ubiquitous-language.md` under the `<claude-config>` git toplevel.

## Technical Constraints

- Claude Code 2.1.322, as role-skills-plan's §Technical Constraints: agent front matter, `claude -p --agent`, `--plugin-dir`, stream-json transcripts; a subagent holds no `Agent` tool.
- `${CLAUDE_SKILL_DIR}` in a skill preloaded through `skills:` is unproven: each role skill states the fallbacks of R-ROLEBUILD-05 once. Pass 4 and E1 catch a read gone astray.
- Order: role-skills-plan and bootstrap-skill coded first. Pass 1 needs `roleplan-sweep.test.sh`; pass 2 and the runs need `skills/compound-routine/references/`.
- Languages kept (R-ROLEPLAN-01): designman-method and the template in French, the three others and `references/bulk.md` in English. Translation is agents-english's.
- Runs use the permission mode of §Boundaries and roleplan's allow-list plus `Bash(npm *)`, `Bash(npx *)`, no `rtk`-prefixed form: rtk is out of the user config (Nicolas, 2026-11-18, Gap-ROLEBUILD-4). Default config dir, both pipelines listed, E2 apart: the report says which config each case used. Reference agents run on `opus`, the plugin's on the models of §Boundaries, tddman and codeman staying `sonnet` (Nicolas, 2026-11-18): a parity gap traced to `sonnet` is closed in this story, by the method's text or a tool added to the agent, never by a model change.
- T1 and C1 replay a commit of `<claude-config>` whose `CLAUDE.md` is tracked: the clone loads it as project instructions, as it did for the reference implementation `e1834cd`.
- Scripts in `<claude-config>`, not in the plugin: they carry the patterns pass 4 of roleplan forbids. bash 3.2, `jq`, no associative array.
- Implementation: codeman. Markdown and bash, no module, no suite. Order: the sweep, the three simple methods, designman-method and its two files, the agents; the sweep after each step, the runs last. Commits: rb-compound on `epic/compound-plugins-epic`, scope `role-skills-build`; `<claude-config>` on `epic/compound-plugins-epic`, the two scripts only.

## Requirements

### Agents and role skills

- R-ROLEBUILD-01: `agents/{designman,tddman,codeman,fixman}.md` follow R-ROLEPLAN-03 with the values of §Boundaries.
- R-ROLEBUILD-02: each agent's `description` is its `<claude-config>` text, every Compound name prefixed `rb-compound:`, `<example>` lines included.
- R-ROLEBUILD-03: `skills/{designman,tddman,codeman,fixman}-method/SKILL.md` follow R-ROLEPLAN-01; tddman-method and codeman-method are each complete, even where their text repeats.
- R-ROLEBUILD-04: names follow R-ROLEPLAN-04 and D135: every skill load is written `rb-compound:<skill>`, every backticked span or fenced line opening on a Compound name starts with `rb-compound:`, in the four methods and `references/bulk.md`.
- R-ROLEBUILD-05: a file of `compound-routine` is read with Read at `${CLAUDE_SKILL_DIR}/../compound-routine/references/<file>`, fallback `${CLAUDE_PLUGIN_ROOT}/skills/compound-routine/references/<file>`, the bootstrap-skill path; a file of its own skill per R-ROLEPLAN-02. Each method states both fallbacks once; `compound-routine` is never loaded as a skill by them.
- R-ROLEBUILD-06: copy, not move (R-ROLEPLAN-06): the four agents, `templates/design.template.md` and `skills/bulk/` of `<claude-config>` stay as they are; `bulk` is not a skill of the plugin (D125).

### designman-method

- R-ROLEBUILD-21: the body is `agents/designman.md`'s, changed by R-ROLEBUILD-04, R-ROLEBUILD-05 and R-ROLEBUILD-22 to 24 only.
- R-ROLEBUILD-22: §Skills à charger: « Charge (outil Skill, ou lis directement leur `SKILL.md` sous `<claude-config>/skills/`) : » becomes « Charge avec l'outil Skill : », its three bullets naming `rb-compound:open-question`, `rb-compound:relevant-oq`, `rb-compound:boundaries`; the `bulk` bullet becomes a Read of `references/bulk.md` of the skill, same condition and same parenthesis.
- R-ROLEBUILD-23: three pointers move into the plugin: the glossary of §App, module, package becomes `../compound-routine/references/ubiquitous-language.md` §Code structure et §Boundaries; `` `§nxt behavior` `` becomes `` `nxt` (`rb-compound:compound-routine`) ``; §Template du fichier reads `${CLAUDE_SKILL_DIR}/assets/design.template.md`.
- R-ROLEBUILD-24: §Bloc Progress keeps its first paragraph without its sentence on Rooftop and the data contract, « Le code reste la référence, la ligne `**Status:**` reste le seul état du document. » kept, and its second paragraph (« Il ne t'appartient pas… ») as is; then one line pointing to `../compound-routine/references/progress.md` for place, rendering, line grammar, arithmetic and header. The rest of the section is cut.
- R-ROLEBUILD-25: `assets/design.template.md` is `templates/design.template.md` with three changes: the data-contract bullet cut; the `## Progress` placeholder loses « ; Rooftop lit la progression du design dans le pourcentage de son titre » and its « sa grammaire au §Bloc Progress » names `rb-compound:compound-routine`, `references/progress.md`; « Propriétaire : `designman` » names `rb-compound:designman`.
- R-ROLEBUILD-26: `references/bulk.md` is the body of `skills/bulk/SKILL.md`, its front matter dropped, Compound names prefixed; nothing else changes.

### tddman-method and codeman-method

- R-ROLEBUILD-41: each body is its agent's, minus §Reading the roadmap whole and the completion step « Propose the next work from the roadmap (§Reading the roadmap) »; §Closing checklist (R-ROLEBUILD-46) sits where §Reading the roadmap was, nothing replaces the completion step.
- R-ROLEBUILD-42: « the gauge grammar and arithmetic live in `agents/designman.md` §Bloc Progress » names `../compound-routine/references/progress.md`, cited and not read.
- R-ROLEBUILD-43: the checker, named « the /checker skill » or « the checker skill », is written `rb-compound:checker`; `/commit` in the reminder to the user stays as is.
- R-ROLEBUILD-44: the completion report is the contract of §Boundaries: Progress counts, fix doc lines, no `Next:` nor `Roadmap:` line; the `- Fixed:` stamp and the CLOSED flip unchanged.
- R-ROLEBUILD-45: for sonnet, beyond R-ROLEBUILD-41 to 43 (Nicolas, 2026-11-18, Gap-ROLEBUILD-2): `rb-compound:checker` (Starting Work step 1, tddman's step 8 Checker) and `rb-compound:code-comments` (« before the first line of code, on every run ») are explicit Skill tool calls; step 7 Headers names the entry file of every touched package (`index.ts`, `package-info.java`, `__init__.py`…), whose `Design:` line names the design file and the `R-` IDs implemented; the fix-document step adds « Status is computed, never kept: it reads CLOSED as soon as no entry is left with an empty `- Fixed:` line, whatever it read before. »
- R-ROLEBUILD-46: a `## Closing checklist` precedes `## Final Report`, gone through before `IMPLEMENTATION COMPLETE`, any item left undone named in the report with its reason. Five items: the checker called with the Skill tool and green; code-comments called with the Skill tool before the first line of code; the `Design:` line and the `R-` IDs in the entry file header of every touched package; each implemented fix entry stamped `- Fixed:`, the document CLOSED when no `- Fixed:` line is left empty; the Progress counts in the report and, for a fix, the stale doc lines as `path:line`.

### fixman-method

- R-ROLEBUILD-61: the body is `agents/fixman.md`'s; the read of `<claude-config>/ubiquitous-language.md` becomes the two glossaries of §Boundaries, the Compound one for Compound terms, the project's for domain terms when it exists, both authorities used without local variants.
- R-ROLEBUILD-62: the `schematic` style rule loads `rb-compound:schematic`; the fix document format, the two modes, the owner rule and the golden rules unchanged.

### Acceptance scripts

- R-ROLEBUILD-81: `tests/rolebuild-sweep.test.sh` implements the CLI and the seven passes of §Boundaries, after the model of `roleplan-sweep.test.sh`; its header comment cites this design and R-ROLEBUILD-81 to 84.
- R-ROLEBUILD-82: on the delivered state the sweep exits 0; on a copy of the checkout with `Roadmap:` in `tddman-method`, `color` in `agents/fixman.md`, or `<claude-config>` in `designman-method`, it exits 1 and names the file. Checked once by hand, the copies not committed.
- R-ROLEBUILD-83: `tests/rolebuild-runs.test.sh` implements the CLI and the cases of §Boundaries.
- R-ROLEBUILD-84: a plugin agent `claude -p --agent` cannot launch turns its cases into `SKIP` with the reason, and the submit report hands the AC to Nicolas. Left to Nicolas in every case: the install from GitHub, Windows and Linux, and the review that T1's and C1's diffs follow the Boundaries beyond the reference spec.

## Acceptance Criteria

- AC-ROLEBUILD-1 : Given le plugin chargé par `claude --plugin-dir <checkout>`, When on liste ses agents, Then `rb-compound:designman`, `rb-compound:tddman`, `rb-compound:codeman` et `rb-compound:fixman` y figurent, chacun réduit à l'en-tête mince — un `skills:` qui précharge sa skill de rôle, `model` et `effort` (designman `opus` / `high`, les trois autres `sonnet` / `medium`), `tools` listés ou absents pour tout hériter — et un corps qui ne fait que renvoyer à sa skill de rôle.
- AC-ROLEBUILD-2 : Given une story réelle et son brainstorm, When `rb-compound:designman` écrit le design, Then le design doc a l'en-tête, le Status DRAFT, les sections du gabarit, les AC de la story cités et le format d'entrées que produit designman de `<claude-config>` sur la même story.
- AC-ROLEBUILD-3 : Given un petit design déjà IMPLEMENTED dans `<claude-config>`, rejoué dans un worktree jetable au commit d'avant son implémentation, où il se lit APPROVED, When `rb-compound:tddman` puis, sur un autre worktree, `rb-compound:codeman` l'implémentent, Then le code suit les Boundaries du design, checker est vert et les en-têtes de package suivent code-comments, comme avec leurs versions `<claude-config>` ; le compte-rendu porte les compteurs du bloc Progress, une ligne par groupe de Requirements plus les Acceptance Criteria, sans ligne `Next:` ni `Roadmap:` ; aucun ne lance `rooftop-roadmap`.
- AC-ROLEBUILD-4 : Given un bug réel, When `rb-compound:fixman` le capture, Then l'entrée du `*.fix.md` a le format que produit fixman de `<claude-config>` ; un terme Compound se lit dans le glossaire de la skill d'amorçage, un terme métier dans le glossaire du projet s'il existe.
- AC-ROLEBUILD-5 : Given chaque fichier que cette story ajoute au plugin, When on y cherche, sans tenir compte de la casse, `~/`, `$HOME`, `%USERPROFILE%`, `/Users/`, `/home/` et `rooftop`, Then rien n'est trouvé ; aucune skill de rôle ne porte `disable-model-invocation: true`, et aucune skill ne porte de champ hors standard.
- AC-ROLEBUILD-6 : Given `<claude-config>` au commit où la story démarre, When on compare après la story les quatre agents, `templates/design.template.md` et `skills/bulk/`, Then rien n'a changé.
- AC-ROLEBUILD-7 : Given les cas limites métier, When on les rejoue, Then designman ne lit le contrat du bulk que si l'epic a un bulk, et ne l'écrit ni ne l'intègre jamais ; `rb-compound:designman update` qui change un contrat d'un design APPROVED le repasse en DRAFT, retire son bloc `## Progress` et intègre la Resolution remplie ; une entrée capturée par fixman puis implémentée par tddman, checker vert, reçoit sa date `- Fixed:`, le document passe CLOSED si c'était la dernière entrée ouverte, et le compte-rendu nomme les lignes de doc devenues fausses ; un bug sans story ni epic propriétaire, ou dont le propriétaire n'a pas d'Infix, n'écrit rien et le compte-rendu nomme le chemin visé ou le `storyman update` à lancer ; `tddman <design>` ou `designman <story>` tapé dans la session principale lance l'agent, pas la skill de rôle appliquée en ligne ; plugin et `<claude-config>` présents ensemble, `designman` et `rb-compound:designman` coexistent, et l'agent du plugin ne lit ni les skills ni les gabarits de `<claude-config>`.

Edge cases to test:

- An epic with a bulk: designman reads `references/bulk.md`, leaves the bulk byte-identical; without a bulk, no read.
- `designman update` on an APPROVED design carrying `## Progress` and a filled Resolution: DRAFT, block removed, entry folded.
- A fix entry implemented by tddman, checker green: `- Fixed:` dated, document CLOSED when it was the last open entry, stale doc lines named.
- A bug with no owner, or an owner without Infix: nothing written, the path or the `rb-compound:storyman update` named.
- `designman <story>` or `tddman <design>` typed in the main session: the agent launched, never its method inline.
- The plugin beside `<claude-config>`: both designman agents listed; the plugin's reads no `<claude-config>` skill, template or glossary.

## Dependencies

- Depends on: plugin-skeleton (B3), SUBMITTED; role-skills-plan (conventions R-ROLEPLAN-01 to 07, `roleplan-sweep.test.sh`, `roleplan-runs.test.sh`) and bootstrap-skill (`skills/compound-routine/references/ubiquitous-language.md` and `progress.md`), both APPROVED and coded before.
- Blocks: boss-agent (B5), which launches designman, tddman and codeman.

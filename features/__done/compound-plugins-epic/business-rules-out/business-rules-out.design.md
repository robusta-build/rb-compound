---
lastUpdate: '2026-11-17'
feature: business-rules-out
infix: RULESOUT
status: IMPLEMENTED
statusDate: '2026-11-17'
commit: 'f8453b9'
sources: '[story](business-rules-out.story.md), [brainstorm](business-rules-out.brainstorm.md), [epic](../compound-plugins.epic.md)'
---
# Design: Compound works without Business Rules


## Goal

The workflow agents, skills, templates and commands of `<claude-config>` stop reading, writing, proposing and naming the registry and Business Rules; a domain rule becomes an AC and an R- like any other expectation. The BR part (skill `business-rule`, the new command `/record-rule`, `business-rules.md`) stands alone, used by Nicolas only. The word registrar leaves the repo outside `__done/`, the epic's history log and this story's documents: `bulker resolve` refuses no `Route` value, Rooftop drops its `registrar` case and gives every answered entry the integrator of its document (decided by Nicolas, 2026-11-17). Why: [story](business-rules-out.story.md).

Deliverables: prompt edits (agents, skills, templates, commands, the registry header, the glossary), one new command, the refusal removed from `bulker`, the `registrar` case removed from Rooftop, the word removed from other features' documents, and the acceptance sweep script.

## Boundaries

```
  Arrow = depends on, from client code to the API it uses.
  No arrow joins the BR part and the workflow agents.

  Nicolas, main session ──────CLI──────→ workflow agents, skills,
      │          │                       templates, commands of `<claude-config>`
      │ CLI      │ GUI                   [modified]
      ↓          ↓                                   │ CLI (bulkman)
  BR part        app `rooftop`                       ↓
  [modified]     [modified]              app `bulker` [modified]
  `/record-rule` [new]                   refusal `route-registrar` removed
```

### CLI API of the BR part of `<claude-config>` — modified

Client code: Nicolas, main session. Depends on no workflow agent, Compound skill or command, and reads no epic (AC-RULESOUT-5).

`/record-rule` [new], `commands/record-rule.md`:

```
/record-rule <INFIX> <rule>            # record a validated rule under the next number of <INFIX>
/record-rule BR-<INFIX>-<n> <rule>     # reword a recorded rule, its ID unchanged
```

- Frontmatter: `description`, `argument-hint`, `disable-model-invocation: true`. Loads the skill `business-rule`. No agent calls it.
- Reads: `business-rules.md` and `ubiquitous-language.md` at the project root (git top level, else the working directory), next to `README.md`. Writes: `business-rules.md` only, created when missing.
- Replies, one line, in the session:
  - `recorded BR-<INFIX>-<n> in <path>`, `<n>` = 1 + the highest number under `<INFIX>`, 1 when none; a number is never reused nor changed.
  - `reworded BR-<INFIX>-<n> in <path>`: the wording changes, the ID stays.
  - `not recorded: fails <test> — goes to <AC in the story | R- in the design | UL>`: nothing written.
  - `not recorded: <INFIX> is not 5 to 15 uppercase letters` / `not recorded: BR-<INFIX>-<n> is not in the registry`: nothing written.

Skill `business-rule` [modified]: cite, test, record and reword a rule. Its description names no Compound agent and restricts loading to the user's explicit request or `/record-rule`; it stays loadable (OQ-RULESOUT-4 of the story). `/record-rule` is the sole writer; a rule is validated by Nicolas, never through an Open Question.

`business-rules.md` [modified]: header names `/record-rule` the sole writer; its `bulker resolve` sentence goes.

### CLI API of the workflow agents, skills, templates and commands of `<claude-config>` — modified

Client code: Nicolas, main session, and boss. Each loses a read, a write or a mention; no invocation changes.

- epicman: no longer the registry's writer. Reads no `business-rules.md`; an event carrying a validated rule is an event like any other; a section outside the epic template found in an existing epic stays as is, neither synced nor removed.
- storyman, bsman, skill `brainstorm`, designman: a domain rule is written as an AC (story), challenged as an AC or proposed as a business edge case (brainstorm), realized by an R- (design); no identifier of its own is added, and a citation already in a document stays as it is.
- docman: proposes UL terms only.
- bulkman, skill `bulk`: no routing of an entry by its `Route`; on exit 3, bulkman relays each refused entry's key and `label` verbatim from the JSON report.
- fixman, skill `open-question`, templates `story` and `design`, `/start`: the mention goes; `/start` reads `README.md`, `ubiquitous-language.md` and the root archi, and creates no `business-rules.md`.
- Unchanged: boss, tddman, codeman, archiman, doneman, wkman, skill `relevant-oq`.

### CLI API of app `bulker` — modified

Client code: bulkman, or a human.

```
bulker resolve <target> [--json] [--dry-run]     # invocation unchanged
```

- Exit 3, preflight, nothing written: an unparsable document, a keyless entry to apply, a `drift`. No `Route` value is refused; the field is read and copied as is.
- `--json`: each `refused` item gains `label`, the text the prose form prints after the source. `version` stays 2.
- Version 0.6.0.

### library API of package `bulker` in app `bulker` — modified

Client code: `src/cli.ts`, the Vitest suites.

```ts
type EntryRef, PreflightFailure                 // already known
type RefusalReason = 'no-key' | 'drift'          // `route-registrar` leaves
// Report.refused, the JSON `refused` array:
refused: (EntryRef & { reason: RefusalReason; label: string })[]
```

- `label` is the one text per reason, the same in prose and JSON; the `no-key` and `drift` texts are unchanged.

### Tauri command API of package `backend` in app `rooftop` — modified

Client code: package `front`.

- `questions` view: the `integrator` of an answered entry depends on its document kind only (story, brainstorm, design, epic); its `Route` line changes nothing.
- rooftop-parser data contract: the `route` field stays, `null` when absent; the `open-questions` fixture carries another value.

### CLI API of the acceptance sweep `br-sweep.test.sh` — new

Client code: Nicolas, the implementer, boss; compound-inventory (B2) may reuse it.

```
bash features/compound-plugins-epic/business-rules-out/tests/br-sweep.test.sh
```

- Exit 0 when the three passes find nothing, 1 otherwise; stdout one `path:line: text` per hit, under the name of its pass.
- Engine: `git -C <repo root> grep --untracked -nE`, from the repo root found with `git rev-parse --show-toplevel`.

Pass 1, Compound → BR part (AC-RULESOUT-1, AC-RULESOUT-2, AC-RULESOUT-3):

- Scope: `agents/`, `skills/`, `templates/`, `commands/`, `code/bulker/src/*.ts`.
- Excluded, the BR part: `skills/business-rule/`, `commands/record-rule.md`.
- Excluded, outside the story: `agents/lovman.md`, `agents/naming.md`, `skills/chatify/`, `commands/scout.md` (npm registry); `*.archi.md` and `README.md` (documentation, rewritten at submit).
- Terms, case-sensitive: `(^|[^[:alnum:]_])BRs?([^[:alnum:]_]|$)` (covers `BR-`), `[Bb]usiness[- ][Rr]ules?` (covers `business-rules.md` and the skill name), `[Rr]egistr(y|ar|e)`, `[Gg]reffier`, `record-rule`, `[Rr]ègles? métier`.

Pass 2, BR part → Compound (AC-RULESOUT-5):

- Scope: `skills/business-rule/`, `commands/record-rule.md`, `business-rules.md`.
- Terms: the workflow agents `(epicman|storyman|bsman|designman|tddman|codeman|docman|archiman|doneman|bulkman|fixman|boss|wkman)`, the Compound skills and commands `(open-question|relevant-oq|boundaries|schematic|/start)`, `[Oo]pen [Qq]uestion`, `\.epic\.md`. Not a term: `bulker`, a tool name, and « the epic's Infix », advice to the reader.

Pass 3, the word registrar (AC-RULESOUT-2, AC-RULESOUT-6):

- Scope: the whole repo, `-i`.
- Excluded: every `__done/` directory, `projects/`, `features/compound-plugins-epic/decisions-and-questions.md`, `features/compound-plugins-epic/business-rules-out/`.
- Term: `registrar`.

## Technical Constraints

- Apple Git 2.39 `git grep -E` has no `\b`: word boundaries are written `(^|[^[:alnum:]_])…([^[:alnum:]_]|$)`. `--untracked` scans `commands/record-rule.md` before it is staged and still honours `.gitignore`, which keeps `skills/synced/`, `projects/`, `dist/` and `target/` out.
- `BR` is matched case-sensitive: case-insensitive, it hits French words such as « brève ».
- greffier is matched by pass 1 only: the epic keeps it in its decisions, only the English name leaves the whole repo (epic decision of 2026-11-17).
- A subagent reads its prompt at launch: a run started before the commit keeps the old prompts. designman, bsman and storyman edit their own rules here; the replays of the AC run after the commit.
- `disable-model-invocation: true` keeps the model from calling `/record-rule` through its tools; Nicolas types it, `$ARGUMENTS` carries the text.
- The `bulker` on Nicolas's PATH is the built `dist/`: after the change, `npm run build && npm install -g .` from `code/bulker`, then `bulker --version` reads 0.6.0. Node ≥ 20.11, Vitest 2, unchanged.
- Rooftop: `cargo test` in the Cargo workspace `code/rooftop` (backend view tests, rooftop-parser contract tests); `npm test` in `code/rooftop/rooftop-parser/contract` for the schema suite.
- Implementation: tddman for `bulker` and Rooftop (R-RULESOUT-41 to 62), which have suites; codeman for the prompt files, the command, the documents and the sweep (R-RULESOUT-01 to 25, 71 to 76, 81, 82), no harness reads a prompt. The sweep runs last.
- The story's documentation plan lists `agents/epicman.md`, `skills/business-rule/SKILL.md`, the header of `business-rules.md`, the registrar and greffier lines of `ubiquitous-language.md` and the `resolve` preflight paragraph of `code/bulker/README.md`: pass 3 reads them, so here they are implementation, edited by codeman; docman finds them done and keeps the rest of the plan (the terms registry and `BR-<INFIX>-n`, the `bulker` version line), archiman the archi lines.

## Requirements

Workflow agents, skills, templates and commands:

- R-RULESOUT-01: `agents/epicman.md` — the description loses « Greffier du registre business-rules.md »; step 2 reads no `business-rules.md`; step 5 is removed, an event carrying a validated rule being logged like any other event, a structuring decision included; the Infix paragraph prefixes the epic-level identifiers without naming `BR-`; the report line loses the rules recorded, modified or refused.
- R-RULESOUT-02: `agents/epicman.md` step 3 — a section outside the epic template, found in an existing epic, stays byte for byte, neither synced nor removed; the sentence names no Business Rule.
- R-RULESOUT-03: `agents/storyman.md` — « une BR nécessaire mais absente du registre devient une Open Question » is removed; « l'epic et le registre à `epicman` » becomes « l'epic à `epicman` »; one sentence states that a domain rule is an AC like any other, no identifier added, a citation already present kept as is.
- R-RULESOUT-04: `agents/designman.md` — the description, the Infix of cited rules, « Un R- cite la BR qu'il réalise », golden rule 2, the comparison `epicman` → `business-rules.md` of §Propriété du statut, the `Route: registrar` sentence of the update mode and « BR citées » of the report go; the domain-rule sentence of R-RULESOUT-03, for R-.
- R-RULESOUT-05: `agents/bsman.md` loses « a business-rule analysis » in its description and the « No Business Rule, except… » paragraph; `skills/brainstorm/SKILL.md` loses §Business Rules and the « Business Rules » section of its output; a domain rule surfaced in session is challenged as an AC or proposed to storyman as a business edge case.
- R-RULESOUT-06: `agents/docman.md` — « UL and BR proposals » becomes « UL proposals »: no rule proposed, no rule quota, no `BR —` report line; `business-rules.md` leaves the list of files never written; rule 5 and the report line follow.
- R-RULESOUT-07: `agents/bulkman.md` — « not a registry » goes; « nothing is on the registry yet » reads « nothing is published on npm yet »; the exit 3 line lists an unparsable document, a keyless entry to apply and a `drift`; « clean the offending entry, key it, or route it » loses « or route it »; bulkman relays each refused entry's key and `label` verbatim; the `Route: registrar` follow-up goes.
- R-RULESOUT-08: `skills/bulk/SKILL.md` — the registry leaves the list of truth sources, « and BRs » leaves epicman's integrator line, the « BR routing » bullet goes.
- R-RULESOUT-09: `skills/open-question/SKILL.md` — the Gap example « an absent BR » reads « an absent rule », as the UL entry Gap does.
- R-RULESOUT-10: `templates/story.template.md` — the Infix field loses its `BR-` sentence; `templates/design.template.md` — the R- line loses « cites BR-<INFIX>-n if it realizes one ».
- R-RULESOUT-11: `agents/fixman.md` loses `business-rules.md` in the files it never writes; `commands/start.md` reads `README.md`, `ubiquitous-language.md` and `root.archi.md`, and neither reads nor creates `business-rules.md`.

BR part:

- R-RULESOUT-21: `commands/record-rule.md` implements the command of §Boundaries: frontmatter, the two invocations, the replies; it applies the four tests and the three added rules of the skill `business-rule` before any write.
- R-RULESOUT-22: a created `business-rules.md` carries the header of R-RULESOUT-24, then `## Rules` holding the rule; on an existing registry, the rule joins `## Rules`, grouped by Infix, and replaces « None recorded to date » with its following paragraph.
- R-RULESOUT-23: `skills/business-rule/SKILL.md` — the description and the roles paragraph name no Compound agent nor skill, and the word registrar goes; the epic sync sentence goes; numbering, final number and rewording belong to `/record-rule`; the modification protocol reads: trace the citations, Nicolas validates the new wording, `/record-rule BR-<INFIX>-<n>` rewrites it; « generally the epic's Infix » stays.
- R-RULESOUT-24: `business-rules.md` header — `/record-rule` is the only writer; the `bulker resolve` sentence and the word registrar go; validation is Nicolas's explicit act; the dated decision in the owning epic and the pointer to an epic file go.
- R-RULESOUT-25: the BR part names no workflow agent, no Compound skill or command, no Open Question, and reads no `.epic.md` (pass 2 of the sweep).

`bulker`:

- R-RULESOUT-41: the preflight of `planResolve` no longer reads `Route`: `RefusalReason` is `'no-key' | 'drift'`; the reason `route-registrar`, its label and its branch go. An entry to apply carrying any `Route` value is copied like any other, exit 0, and its `Route` line reaches the rebuilt bulk unchanged.
- R-RULESOUT-42: each `Report.refused` item carries `label`, the text of its reason; the prose report prints it, the JSON report carries it, `version` stays 2.
- R-RULESOUT-43: `test/resolve.spec.ts` — the AC-BULKER-06 refusal case becomes the R-RULESOUT-41 case; the R-BULKRESOLVE-24 case keeps its two entries with `Route: epicman`; the every-offender case drops its `Route` line and expects `['drift', 'no-key']`. `test/cli.spec.ts` — the exit 3 case refuses a keyless entry and checks its `reason` and `label` in the JSON.
- R-RULESOUT-44: the `Route` samples of `src/grammar.spec.ts`, `src/edit-document.spec.ts` and `src/bulk-roundtrip.spec.ts` take the value `epicman`. The corpus copy `design-pipeline-epic/roadmap-skill.design.md` takes the text of its source after R-RULESOUT-72; the copies `better-bulkman/better-bulkman.design.md` and `.story.md` lose the word, their sentences on the refusal deleted or rewritten to the behaviour of R-RULESOUT-41, and `test/fixtures/README.md` states that these two differ from their `__done/` sources by the sentences business-rules-out rewrote.
- R-RULESOUT-45: `code/bulker/README.md` — the `resolve` preflight paragraph lists an unparsable document, a keyless entry and a question that differs from its source; no file of `code/bulker` names registrar.
- R-RULESOUT-46: version 0.6.0 in `package.json` and in `VERSION` of `src/cli.ts`, its `test/cli.spec.ts` expectation follows; the entry file header of `src/index.ts` cites this design and its R-; `npm test` and `npm run typecheck` stay green.

Rooftop:

- R-RULESOUT-61: `backend/src/view.rs` — the constant `REGISTRAR` and its match arm go: the integrator of an answered entry is that of its document kind. In `backend/tests/view.rs`, `an_answered_registrar_entry_names_epicman_whatever_its_document` gives way to a test where an answered story entry carrying `Route: epicman` names `storyman update feat`.
- R-RULESOUT-62: rooftop-parser fixture `contract/fixtures/valid/open-questions/features/questions/glossary/glossary.story.md` — OQ-GLOSSARY-2 reads `- Proposition: epicman.` and `- Route: epicman`; `expected.json` follows (`proposition`, `route`); `cargo test` and the contract suite stay green.

Glossary and other features' documents:

- R-RULESOUT-71: `ubiquitous-language.md` — the `registrar` entry and the line « greffier — registrar. » go; Route reads as an optional field, read and copied as is, its value routing nothing.
- R-RULESOUT-72: `features/design-pipeline-epic/` — `design-lifecycle/design-lifecycle.design.md` and `design-progress/design-progress.design.md` drop the word from their « used unchanged » lists; `land-closure/land-closure.design.md` drops its three mentions (the registry's owner, « the registrar's four tests », the numbering clause); `roadmap-skill.design.md` names epicman without the title in the Proposition and Rationale of its glossary entry.
- R-RULESOUT-73: `features/fix-entry-shape/` — the design (its UL paragraph, its Dependencies line) and the story (the undelivered glossary paragraph) name epicman or the glossary pass without the word.
- R-RULESOUT-74: `features/rooftop/questions-view/` — AC-QUESTIONSVIEW-4 in the story and its copy in the design lose the `Route: registrar` clause; the design's integrator line loses its route case and its `Route: registrar` edge case goes; the brainstorm loses that case and its mention in the line proposed to storyman (OQ-RULESOUT-9 of the story).
- R-RULESOUT-75: `features/toolman-epic/` — `toolman.epic.md`, `toolman/toolman.story.md` (two lines), `toolman/toolman.design.md`, `nfl-flow/nfl-flow.design.md`, `offline-playlist/offline-playlist.design.md`: the registrar gives way to the writer each sentence already names, a human edit or an explicit `epicman` run on the glossary.
- R-RULESOUT-76: no `**Status:**` line changes, no file under `__done/` changes, and `features/compound-plugins-epic/decisions-and-questions.md` and the business-rules-out documents keep the word.

Acceptance sweep:

- R-RULESOUT-81: `features/compound-plugins-epic/business-rules-out/tests/br-sweep.test.sh` runs passes 1, 2 and 3 of §Boundaries with their scopes, exclusions and terms, and fails on the first tree that still carries a hit; bash, like the suites of `features/statusline/tests/`.
- R-RULESOUT-82: on the tree before this story, pass 1 lists hits in at least epicman, storyman, designman, bsman, docman, bulkman, fixman, the skills `brainstorm`, `bulk`, `open-question`, both templates, `/start` and `code/bulker/src`, and pass 3 in at least `code/bulker`, `code/rooftop`, `ubiquitous-language.md`, `business-rules.md` and the documents of R-RULESOUT-72 to 75; after it, the three passes print nothing and exit 0.

## Acceptance Criteria

- AC-RULESOUT-1 : Given les agents Compound de `<claude-config>`, sur un projet neuf comme sur un projet qui porte un registre, When un développeur enchaîne epic, story, design et implémentation test-first, Then aucun agent ne lit, ne crée, n'ajoute ni ne propose de registre ou de BR, et aucun ne renvoie au greffier, à la skill `business-rule` ni à `/record-rule`.
- AC-RULESOUT-2 : Given `<claude-config>` hors `__done/`, When le développeur lance un brainstorm (bsman ou la skill `brainstorm`), `/start`, docman après livraison, boss, bulkman ou Rooftop, Then aucun d'eux ne nomme le registre ou une BR : le brainstorm challenge les AC sans section Business Rules, docman ne propose que des termes d'UL, `/start` ne crée plus `business-rules.md`, bulkman relaie tel quel le libellé de chaque raison d'un code 3, `bulker resolve` ne refuse aucune entrée pour la valeur de son `Route`, et Rooftop donne à une entrée répondue l'intégrateur de son document ; le mot registrar n'y reste que dans le journal de l'epic et les documents de cette story.
- AC-RULESOUT-3 : Given une règle du domaine que la story change, nouvelle, déjà au registre de Nicolas, ou portée par une entrée ouverte d'avant cette story qui lui donne un numéro provisoire, When storyman, bsman ou designman l'écrivent, Then elle devient un AC dans la story et un R- dans le design, comme tout autre attendu, sans citation `BR-` ajoutée ni Open Question de règle métier, et le registre ne change pas ; la citer ou l'enregistrer reste un acte de Nicolas.
- AC-RULESOUT-4 : Given `<claude-config>` et les projets de Nicolas qui portent un registre, When Nicolas suit la routine complète, Then il enregistre ses BR par `/record-rule` et les cite par la skill `business-rule`, sans passer par epicman ni par une Open Question, et ses BR existantes gardent leur ID.
- AC-RULESOUT-5 : Given la part BR (skill `business-rule`, `/record-rule`, `business-rules.md`), When on lit ses dépendances et celles des agents, skills et commandes Compound, Then elle ne dépend d'aucun d'eux et ne lit aucun epic, et aucun d'eux ne dépend d'elle.
- AC-RULESOUT-6 : Given les cas limites métier, When on les rejoue avec les agents Compound de `<claude-config>`, ceux que reprendra `rb-compound`, Then un `business-rules.md` écrit à la main dans un projet reste tel quel, aucun agent ne le lit ni ne le modifie ; une story, un design ou un epic qui cite des `BR-` reste valide sans conversion, aucune citation n'est ajoutée ni retirée ; la section Business Rules d'un ancien epic est conservée par epicman, pas synchronisée ; un `epicman update` dont l'événement porte une BR validée n'écrit aucun registre, et une décision structurante s'y journalise comme toute autre ; une entrée qui porte encore `Route: registrar` se résout par `bulker` comme toute autre, et Rooftop lui donne l'intégrateur de son document ; une archive `__done/` garde son texte.
- AC-RULESOUT-7 : Given une règle que Nicolas a validée, When il lance `/record-rule` avec l'Infix qu'il choisit, Then la commande applique les quatre tests, attribue sous cet Infix le numéro définitif, unique et jamais changé, et l'écrit dans `business-rules.md`, qu'elle crée s'il manque ; une règle qui échoue à un test n'est pas écrite, et la commande dit où elle va à la place : AC, R- ou UL.

Edge cases to test:

- A project holding a hand-written `business-rules.md`: after epic, story, design and implementation, `git diff` on it is empty.
- A copy of `features/trwg-epic/trwg.epic.md` through `epicman update`: its `## Business Rules` section comes out byte for byte.
- `epicman update <epic> : BR validée …`: no registry written, the event logged as a structuring decision like any other.
- A design whose R- cites a `BR-`, through `designman update`: the citation stays, none is added.
- An open entry written before this story, proposing a rule with a provisional number, answered then folded by storyman: an AC without number, registry unchanged.
- A story restating a rule already in Nicolas's registry: its AC carries no `BR-` citation.
- A hand-written entry still carrying a `Route` line, answered in the bulk: `bulker resolve` applies it, exit 0, the line unchanged in the rebuilt bulk; Rooftop shows the integrator of its document.
- An archive under `__done/` that names the registrar: `git diff` on it is empty after the story.
- `/record-rule` on a project without `business-rules.md`: the registry is created, the rule numbered 1 under its Infix.
- `/record-rule` on an Infix that already holds rules: the next number, existing IDs untouched.
- `/record-rule` on a rule that fails a test: nothing written, the reply names AC, R- or UL.

## Dependencies

- Depends on: none (batch B1, alone).
- Blocks: compound-inventory (B2), which finds every file already in one camp; rules-plugin-publish (B5), which packages and renames the BR part. The `bulker` of `rb-compound` is the one this story leaves, unchanged (B3 onwards).

---
lastUpdate: '2026-11-19'
feature: agents-english
infix: AGENTSENGLISH
status: IMPLEMENTED
statusDate: '2026-11-19'
commit: '0a5280a'
sources: '[story](agents-english.story.md), [brainstorm](agents-english.brainstorm.md), [epic](../compound-plugins.epic.md) (OQ-COMPOUNDPLUGIN-17, B7), [decisions log](../decisions-and-questions.md)'
---
# Design: `rb-compound` entirely in English, Nicolas's French documents read as before


## Goal

Translate every French instruction of the plugin `rb-compound` into English, faithfully, and add one reference, `skills/compound-routine/references/headers.md`, that holds the two header series (French, English) and the project-language rule. Writers (storyman, epicman, fixman, bsman, the brainstorm skill) pick a series by project language; readers (storyman, epicman, boss, doneman, docman, designman, `nxt`) accept both. Acceptance: a new static sweep, the earlier sweeps kept green, one live `claude -p` run of storyman on a copy of a French story. Why: [story](agents-english.story.md).

## Boundaries

```
  Arrow = reads, from client code to the API it uses.

        Claude Code: Nicolas, any developer after B8
                   │ CLI
                   ↓
  ┌─ app `rb-compound` [modified] ─────────────────────────────┐
  │                                                            │
  │  package `agents` [modified: 3 descriptions]               │
  │           │ skill                                          │
  │           ↓                                                │
  │  packages storyman-, epicman-, designman-, bsman-,         │
  │  boss-, doneman-, docman-, fixman-, bulkman-method,        │
  │  package `brainstorm` [modified]                           │
  │           │ library: Read                                  │
  │           ↓                                                │
  │  package `compound-routine` [modified]                     │
  │    references/headers.md [new]                             │
  └────────────────────────────────────────────────────────────┘
```

The sweeps of `<claude-config>` read the checkout and its git history; they are the last two blocks. Module `bulker` and `skills/bulkman-method/scripts/` are not touched.

### CLI API of app `rb-compound` — modified

Client code: Nicolas's Claude Code, then any developer's after B8. Story base in `rb-compound`: `95d07dc` on `epic/compound-plugins-epic`.

Files the story changes, nothing else:

```
rb-compound/
  agents/{storyman,epicman,designman}.md            description only
  skills/storyman-method/SKILL.md, assets/story.template.md
  skills/epicman-method/SKILL.md, assets/epic.template.md
  skills/designman-method/SKILL.md, assets/design.template.md, references/bulk.md
  skills/compound-routine/SKILL.md                  the nxt line
  skills/compound-routine/references/progress.md
  skills/compound-routine/references/ubiquitous-language.md   §Writing in French
  skills/compound-routine/references/headers.md     new
  skills/boss-method/SKILL.md, references/prepare.md
  skills/{bsman,doneman,docman,fixman,bulkman}-method/SKILL.md
  skills/brainstorm/SKILL.md
  skills/schematic/references/patterns.md          "régime"
  README.md, rb-compound.archi.md                    docman, archiman at submit
```

- Invocations unchanged: `rb-compound:<agent> …`, `claude --agent rb-compound:boss "boss <target>"`, `/rb-compound:start`, `/rb-compound:commit`; same verbs, same agent and skill names.
- Arguments: `with brainstorm` and `with brainstorms` documented first, `avec brainstorm` and `avec brainstorms` accepted with the same meaning. Boss stop grammar unchanged: `until <step> | jusqu'au <step> | jusqu'à la <step>`.
- Output, stories and epics: headers in the project language (`headers.md` §Project language). Designs: English headers in every project. Brainstorms: English, with their labels in the project language. Fix documents: R-AGENTSENGLISH-28.
- Replies of agents: English, or the language of the request when answering it; a reply another agent matches is a fixed string (R-AGENTSENGLISH-07).
- No agent, skill, tool or setting added; no file of the user rewritten.

### library API of package `compound-routine` in app `rb-compound` — modified

`references/headers.md` is new: a reference read with Read, no code runs it. Client code: `storyman-method`, `epicman-method`, `boss-method` (SKILL.md and `references/prepare.md`), `doneman-method`, `docman-method`, `fixman-method`, `bsman-method`, `brainstorm`, `designman-method` (`references/bulk.md`), and the acceptance sweep, which parses it. `compound-routine` SKILL.md (`nxt`) names its one pair inline, without the path (§Technical Constraints, 1000-word ceiling).

Types:

```ts
type Language = "fr" | "en"
type DocumentKind = "story" | "epic" | "fix" | "brainstorm" | "argument"
type MarkerKey = "lastUpdate" | "contextGoal" | "delivered" | "decisions" | "ref" | "reopened"
  | "todo" | "done" | "outsideBatch" | "storyToWrite" | "blockedBy" | "autonomousDecision" // …
type Marker = {
  key: MarkerKey;
  kind: DocumentKind;
  fr: string;   // byte-copied from the template or skill at the story base
  en: string;
}
```

Interfaces:

```ts
interface HeaderMapping {
  /** the string a writer puts in a document of that language */
  header(key: MarkerKey, lang: Language): string
  /** both series and the shared strings; a mixed document is read section by section */
  recognize(line: string): MarkerKey | "shared" | undefined
  /** documents of the feature (story, epic), then of the epic, then README, then the request; brainstorm and design never count */
  projectLanguage(featureDir: string, request: string): Language
}
```

Client code, in `boss-method` SKILL.md (an instruction line, the shape every reader takes):

```md
- a batch is the bullets under `Batch Bn` of the To do section (`## À faire` or `## To do`, both series in
  `${CLAUDE_SKILL_DIR}/../compound-routine/references/headers.md`): a link gives the story path, a
  "story à écrire" or "story to write" line gives the slug at its head. `Hors batch` and `Outside batch`
  bullets are never prepared with a batch.
```

File layout, sections in this order, English prose, no table:

```
# Headers — the French and English series
## Project language        precedence, detection, mixed documents
## Story                   - <key>: `<fr>` | `<en>`
## Epic                    same grammar
## Fix                     same grammar
## Brainstorm              same grammar
## Arguments and replies   avec/with brainstorm(s), boss stops, fixed reply strings
## Shared                  strings identical in both series, one per line
```

Rules the file holds:

- One marker per line, `- <key>: `<fr>` | `<en>``; keys unique across the file. A marker with two French forms (`jusqu'au <step>`, `jusqu'à la <step>`) gets two lines with distinct keys.
- The French column is copied byte for byte from the story base: the story and epic templates, fixman's header, the labels of bsman-method and brainstorm, the arguments of storyman-method, the stop grammar of boss-method. The French series of a document written before the story stays valid without conversion.
- The English series has the same sections, the same order and the same shape: header labels keep the spaced colon, `**Last update :**`, as the shared labels do: only the words differ between the series.
- Detection: a story or epic is French when its date label is `**Dernière mise à jour :**`, English when it is `**Last update :**`; without a date label, the series of its first non-shared header decides. README: the language of its prose. Request: its language.
- Mixed document: each section is read by its own header, either series. A writer adds an entry in the series of the section it extends, a new section in the document's language, and never rewrites an existing header.

Error cases: a header that `recognize` does not know is ordinary prose, the section is kept as found (as epicman already does with an off-template section); no reader stops on it.

### CLI API of the acceptance sweep `agentsenglish-sweep.test.sh` — new

Client code: Nicolas, the implementer, boss.

```
bash features/compound-plugins-epic/agents-english/tests/agentsenglish-sweep.test.sh <rb-compound-checkout> [--live]
```

- Exit 0 clean, 1 failure, 2 cannot run (missing argument, checkout not a git repository, `jq` or `claude` missing, API or usage limit during the live pass). Last line `FAIL: <n> failure(s)` or `OK: agents-english`.
- `AGENTSENGLISH_PASSES` ("3 5") runs only the listed passes; `AGENTSENGLISH_KEEP=1` keeps the temp dir; `AGENTSENGLISH_RULES` overrides the `rb-business-rules` checkout, default `$(dirname <checkout>)/rb-business-rules`. Without `--live`, pass 8 prints `SKIP live: --live not given`.
- EN_BASE: the parent of the oldest commit of the checkout whose subject carries `(agents-english)`, else `HEAD`.
- Writes nothing in `rb-compound` nor `<claude-config>`; fixtures are copies in `mktemp -d`, removed on exit.

Static passes:

1. English (AC-AGENTSENGLISH-1): over every file of the checkout under `agents/`, `skills/`, `commands/`, `hooks/`, `.claude-plugin/`, plus `README.md` and `rb-compound.archi.md`, `skills/bulkman-method/scripts/` excluded: after removing every French string of `headers.md` from a line, the line carries no accented French letter and no two distinct words of the sweep's French stop-word list. Allowlist, one named list `ALLOW` in the sweep: `deslop` §Generic patterns — français and its Timeless line, the word list of §Writing in French of the glossary, the French column of `headers.md`, the slug example `epic/été` of `wkman-method`. `git diff --quiet <EN_BASE> -- skills/bulkman-method/scripts bulker` and no uncommitted change there.
2. Agents (AC-AGENTSENGLISH-4): the thirteen agent files; `name`, `skills`, `model`, `effort`, `tools` and the body equal to EN_BASE; `description` differs on storyman, epicman and designman only, keeps its `<example>` count and its `rb-compound:<name>` spans. Per file of the plugin, the set of `rb-compound:<name>` spans equals EN_BASE's. The tracked tree equals EN_BASE's plus `headers.md`. Added lines (diff against EN_BASE) carry no `permissionMode`, word `rtk`, `rooftop` (case-insensitive), `rb-business-rules`, `registrar`, `- Route: <value>`.
3. Structure (AC-AGENTSENGLISH-4, faithful translation): for each changed file but `headers.md` and the glossary, against EN_BASE: the sequence of heading levels, the counts of numbered items, bullets and fenced blocks are equal; fenced invocation lines (opening with `rb-compound:` or `boss`) are equal after normalisation; every backticked span of EN_BASE is in the file after normalisation, and every added span is a string of `headers.md` or its path. Normalisation: `<…>` → `<>`, French strings of `headers.md` → their English counterpart, `AAAA-MM-JJ` → `YYYY-MM-DD`.
4. Headers (AC-AGENTSENGLISH-3, AC-AGENTSENGLISH-7): `headers.md` parses to the layout above, keys unique; every `## `, `### ` header and `**<Label> :**` label of the EN_BASE story and epic templates is a French string or a shared string; the current templates carry only English or shared strings; the EN_BASE header sequence mapped French → English equals the current one, order included; every story, epic and fix label of both series ends with ` :**`; `bsman-method` and `brainstorm` name both `**Décision (autonome):**` and `**Decision (autonomous):**` and cite §Project language; `designman-method` says design headers are English in every project; `storyman-method`, `epicman-method` and `fixman-method` cite §Project language.
5. Readers (AC-AGENTSENGLISH-2, AC-AGENTSENGLISH-7): for each reader file and each French string of `headers.md` it holds at EN_BASE, the file holds that string and its English counterpart (or, for `compound-routine` SKILL.md, the inline pair only); `LANDED`, `READY`, `**Status :**`, `- Arbitrage (<user>, <date>) :` and `**Owner :**` are still named where they were. Fixtures, copied from `<claude-config>` (`__done/` searched too): `compound-plugins.epic.md`, `compound-plugins.fix.md`, `plugin-rollout.story.md` (SUBMITTED), `agents-english.story.md` (ACTIVE), `agents-english.brainstorm.md`, `plugin-rollout.design.md`; an English copy of each made by mapping its headers and labels French → English, prose untouched; a mixed copy of the SUBMITTED story with `## Decisions` alone translated. In every fixture each `## ` header is recognised (French, English or shared), `grep -m1 '^\*\*Status :\*\*'` gives the status token on stories, and each batch line under the To do section is read by its link or its "story à écrire" / "story to write" marker.
6. Glossary (AC-AGENTSENGLISH-6): §Writing in French says the plugin is in English, names `deslop` and `references/headers.md` as where French remains, keeps the nine word entries of EN_BASE byte for byte, and no longer names French role skills or templates.
7. Earlier sweeps (story risk paragraph): `roleplan-sweep`, `rolebuild-sweep`, `rolewrap-sweep`, `bootstrap-sweep`, `bossagent-sweep`, `sessionhook-sweep` with the checkout, `pluginrollout-sweep` with the checkout and the `rb-business-rules` checkout, all without `--live`: each exits 0.

Live pass, `--live` only, part of the acceptance (AC-AGENTSENGLISH-5), run only when passes 1 to 7 counted no failure:

8. One `claude -p`, sonnet, `rb-compound:storyman` loaded from the checkout, on a copy of `agents-english.story.md` and its epic in a temp git project. A filled entry is planted in the copy, in French: `- OQ-AGENTSENGLISH-90: …` whose Proposition adds `Dep 4 : la publication B8 attend cette story.` under `## Dependencies`, `Resolution: lgtm`. Prompt, in English on purpose: `update features/compound-plugins-epic/agents-english/agents-english.story.md`. Checks: exit 0, no permission denial; the model id of the session holds `sonnet`; a Skill call loads `rb-compound:storyman-method` and either a Read reaches a file under `<checkout>/skills/` or the Skill result reports `Base directory for this skill:` under the checkout, and no plugin-cache path appears anywhere in the run's stream; the story keeps `**Dernière mise à jour :**`, carries no English-series string, keeps the `## ` header list of the copy before planting, in order; `**Status :** ACTIVE`, the `**Infix :**` line and the seven `- AC-AGENTSENGLISH-n :` lines unchanged; OQ-AGENTSENGLISH-90 gone, `Dep 4` written in French under `## Dependencies`; every `## ` header recognised by `headers.md`.

### CLI API of the B4–B6 sweeps — modified

Client code: Nicolas, boss, pass 7 above, `bossagent-sweep` pass 1 and `pluginrollout-sweep` pass 8, which chain them. Invocations, exit codes and every other pass unchanged.

- Each sweep below resolves EN_BASE as pass 7 above does. A pass that compares a plugin file with a French source reads the plugin side with `git -C <checkout> show <EN_BASE>:<path>` when the path changed since EN_BASE, the working file otherwise; the translated state is checked by the new sweep's passes 3 and 5:
  - `rolebuild-sweep` pass 5: `designman-method` SKILL.md, `design.template.md`, `references/bulk.md`, the description of `agents/designman.md`.
  - `bossagent-sweep` pass 7: `boss-method` SKILL.md and `references/prepare.md`.
  - `bootstrap-sweep` pass 7 (glossary diff) and pass 8 (`progress.md`).
  - `pluginrollout-sweep` pass 2 (agent front matter against its base, the glossary French line) and pass 3 (the parity pairs).
- `rolebuild-sweep` pass 4: the design template must hold neither `contrat de données` nor `data contract`.
- Not touched: `roleplan-sweep`, `rolewrap-sweep`, `sessionhook-sweep`, `skeleton-sweep` (red standalone before the story, 106 failures, run pinned to its own commit by `pluginrollout-sweep` pass 8), `br-sweep`, `inventory-sweep`, `rulesplugin-sweep`, and every `*-runs.test.sh`.

## Technical Constraints

- Repos: `rb-compound` and `<claude-config>`, both on `epic/compound-plugins-epic`; `rb-business-rules` read only, by pass 7. Commit subjects carry `(agents-english)`: EN_BASE is found by it. Plugin edits in `rb-compound`, sweeps in `<claude-config>`.
- `compound-routine` SKILL.md holds 1000 words, the ceiling of `bootstrap-sweep` pass 3 (the hook injects it into every session): its `nxt` edit is net zero in words, hence the inline pair without the `headers.md` path.
- Every file under `skills/compound-routine/`, `headers.md` included: no `~/`, `$HOME`, `/Users/`, `/home/`, `rooftop`, `humanize`, `roadmap.md`, `CLAUDE.md`, nor the words `wdyt`, `lfg`, `sht`, `tldr`, `bg`, `psh` (`bootstrap-sweep` pass 4). Every plugin file: no `~/`, `/Users/`, `/home/`, `rooftop`, `humanize` (`roleplan-sweep` pass 4).
- `storyman-method`: never the whole words `sht` or `Task`; it keeps a backticked span for each of `rb-compound:docman`, `archiman`, `epicman`, `doneman`, `storyman` (`roleplan-sweep` pass 9). Agent front matter keeps its YAML quoting and `\n` escapes.
- Agents run their method on the model of their front matter, unchanged: designman and boss on opus, docman on haiku, the ten others on sonnet. "Chaque agent tourne en sonnet" (AC-AGENTSENGLISH-4) reads as: no translated instruction needs more than sonnet, the model of the live run, which is its only proof; no sonnet run of designman or boss. A translation sentence sonnet cannot follow is a defect of the translation.
- Faithful translation: same sentences, numbering, rule order, lists and spans; no rewording, no merge, no cut. A defect found while translating becomes a `rb-compound:fixman` entry, never an edit. Known one: the epic template lists `Décisions structurantes` as mandatory and has no such section in its body.
- Live run, after the plugin edits are committed: temp dir outside any project; `CLAUDE_CODE_DISABLE_AUTO_MEMORY=1 claude -p --setting-sources project,local --plugin-dir <checkout> --agent rb-compound:storyman --model sonnet --no-session-persistence --output-format stream-json --verbose --max-budget-usd 1 --allowedTools Read Write Edit Glob Grep Bash Skill`, a `perl` alarm as timeout. No `--permission-mode`, no `${COMPOUND_PERMISSION_MODE:-auto}`, no `rtk`. `--setting-sources project,local` keeps the installed `rb-compound@robusta-build` of the user settings out: this session's copy predates the edits and is never relied on (no `/reload-plugins` needed).
- Quota: one live run in the story. A red live pass is reported, never retried by the implementer; a second run is boss's or Nicolas's call.
- Sweeps: bash 3.2, `jq`, no associative array, after the model of `pluginrollout-sweep.test.sh`.
- Implementation: tddman. The acceptance sweep is written first, red on passes 1, 4, 5 and 6 against the tree at the story base, then the earlier sweeps are pinned, then the translation.

## Requirements

### Reference `headers.md`

- R-AGENTSENGLISH-01: `skills/compound-routine/references/headers.md` exists with the layout, line grammar and rules of §Boundaries.
- R-AGENTSENGLISH-02: §Story maps `**Dernière mise à jour :**` → `**Last update :**`, `## Contexte & objectif` → `## Context & goal`, `## Livré` → `## Delivered`, `## Décisions` → `## Decisions`, `- AAAA-MM-JJ — <décision>. Pourquoi : <rationale courte>.` → `- YYYY-MM-DD — <decision>. Why: <short rationale>.`, `réouverte : <pourquoi>` → `reopened: <why>`, `Réf : <clé>` → `Ref: <key>`, `levée` → `lifted`, `DONE (AAAA-MM-JJ, commit abc1234 sur <branche>)` → `DONE (YYYY-MM-DD, commit abc1234 on <branch>)`, the statement `En tant que <rôle>, je veux <capacité> afin de <bénéfice>` → `As a <role>, I want <capability> so that <benefit>`, and the entry fields `- Proposition :`, `- Rationale :`, `- Rloq :` → `- Proposition:`, `- Rationale:`, `- Rloq:`.
- R-AGENTSENGLISH-03: §Epic maps the date label, `## Contexte & architecture cible` → `## Context & target architecture`, `## Stories de l'epic` → `## Stories of the epic`, `## Fait` → `## Done`, `## À faire` → `## To do`, `## Décisions structurantes` → `## Structuring decisions`, `## Hors scope` → `## Out of scope`, `— bloqué par` → `— blocked by`, `Hors batch` → `Outside batch`, `story à écrire` → `story to write`, `story écrite` → `story written`, and the story states `en cours / prête / landed / done / à faire / archivée` → `in progress / ready / landed / done / to do / archived`.
- R-AGENTSENGLISH-04: §Brainstorm maps `**Décision (autonome):**` → `**Decision (autonomous):**`, `**Décision:**` → `**Decision:**`, `**Problème:**` → `**Problem:**`, `**Options considérées:**` → `**Options considered:**`, `**Conséquences si on ne fait rien:**` → `**Consequences if nothing is done:**`; one rule for every label of the brainstorm.
- R-AGENTSENGLISH-05: §Shared lists, once each: `# Story :`, `# Epic :`, `# Fix :`, `**Feature :**`, `**Infix :**`, `**Status :**`, `**Epic :**`, `**Version :**`, `**Module :**`, `**Depends on :**`, `**Owner :**`, `**Grain :**`, `## Story`, `## Epic`, `## Acceptance Criteria`, `## Boundaries`, `## Open Questions & Gaps`, `## Documentation updates`, `## Dependencies`, `### Requirements`, `### Acceptance Criteria`, `* Batch Bn`, the status tokens with LANDED and READY, `- Arbitrage (<user>, <date>) :`, `- Fixed:`.
- R-AGENTSENGLISH-06: §Project language holds the precedence, the detection and the mixed-document rule of §Boundaries; brainstorm and design never count; a project with no README and no document takes the request's language.
- R-AGENTSENGLISH-07: §Arguments and replies maps `avec brainstorm` → `with brainstorm`, `avec brainstorms` → `with brainstorms`, `jusqu'au <step>` and `jusqu'à la <step>` → `until <step>`, and lists in English the refusals another agent matches: epicman's `awaiting user validation — nothing logged`, storyman submit's `awaiting user validation — nothing submitted`. These are written in English whatever the request language: storyman submit matches epicman's refusal word for word.

### Translation

- R-AGENTSENGLISH-21: every French instruction of the files of §Boundaries is translated into English, faithfully per §Technical Constraints; pass 3 is the check.
- R-AGENTSENGLISH-22: the descriptions of `agents/storyman.md`, `epicman.md`, `designman.md` are English, their `<example>` blocks kept, the assistant line in the form of the other agents (`Launching storyman in submit mode to close poste-dev.`); the event of epicman's example is translated. No other front matter key changes on any agent.
- R-AGENTSENGLISH-23: `storyman-method` and `epicman-method` say they write the document in the project's language, read through `headers.md` §Project language, in place of "Tu travailles en français".
- R-AGENTSENGLISH-24: one English template each for story and epic, sections and order of the story base, owner notes and placeholders in English; a writer in a French project maps each header and label through `headers.md`.
- R-AGENTSENGLISH-25: `designman-method` and the design template are English; the design doc is written in English by default, in the project's language when explicitly another, its headers English in every project; the date placeholder of its Status grammar is `YYYY-MM-DD`, as storyman submit's IMPLEMENTED line.
- R-AGENTSENGLISH-26: `progress.md` is English.
- R-AGENTSENGLISH-27: `bsman-method` and `brainstorm` write their labels in the project's language (R-AGENTSENGLISH-04), the rest of the brainstorm in English; the brainstorm's mid-session acknowledgement is given in English with the rule "in the language of the request".
- R-AGENTSENGLISH-28: the fix document's date label follows the project's language: `headers.md` §Fix maps `**Dernière mise à jour :**` → `**Last update :**`; `**Owner :**`, the entry blocks and `- Arbitrage (<user>, <date>) :` stay as they are.
- R-AGENTSENGLISH-29: `boss-method` request examples keep their recognised French tokens (`jusqu'au`, `jusqu'à la`); their free text is translated. `wkman-method` keeps its slug example `epic/été`; `patterns.md` reads "regime".
- R-AGENTSENGLISH-30: `deslop`, module `bulker` and `skills/bulkman-method/scripts/` are not changed.

### Readers

- R-AGENTSENGLISH-41: each reader names, where it matches a marker, the French and the English string inline, and cites `${CLAUDE_SKILL_DIR}/../compound-routine/references/headers.md` once; no reader has to open `headers.md` to recognise a marker. `compound-routine` SKILL.md names its pair inline only.
- R-AGENTSENGLISH-42: markers per reader: `storyman-method` — `Réf :`/`Ref:`, `## Livré`/`## Delivered`, `## Décisions`/`## Decisions`, `réouverte`/`reopened`, the To do section and `Batch Bn` of the epic, Fait/Done of step 4, `sur`/`on <branch>`, the four brainstorm arguments; `epicman-method` — every epic marker of R-AGENTSENGLISH-03; `boss-method` and `prepare.md` — To do, `Batch Bn`, Outside batch, story to write, Done, reopened, the brainstorm arguments; `doneman-method` — Done and To do; `docman-method` and `bulk.md` — Decisions; `compound-routine` (`nxt`) — To do; `bulkman-method` — `with brainstorms`, noting that `bulker` prints `avec brainstorm`.
- R-AGENTSENGLISH-43: storyman accepts the four brainstorm arguments with one meaning; its invocation block documents `with brainstorm` and `with brainstorms`; boss and bulkman launch storyman with the English form.
- R-AGENTSENGLISH-44: LANDED reads SUBMITTED and READY reads ACTIVE, as before, in both series.
- R-AGENTSENGLISH-45: refusals and reports of every agent are English, or in the language of the request when answering it, the fixed strings of R-AGENTSENGLISH-07 apart.

### Glossary

- R-AGENTSENGLISH-61: §Writing in French of the plugin glossary says the plugin is in English; French remains in the examples of `deslop` and in the recognised markers of `references/headers.md`; the nine word entries and the closing paragraph stay byte for byte. Written by the implementation; docman finds the two glossary items of the documentation plan done at submit.

### Earlier sweeps

- R-AGENTSENGLISH-81: `rolebuild-sweep`, `bossagent-sweep`, `bootstrap-sweep` and `pluginrollout-sweep` resolve EN_BASE and read the plugin side of the passes listed in §Boundaries at EN_BASE when the path changed; `rolebuild-sweep` pass 4 forbids `data contract` too. Each header comment cites this design and R-AGENTSENGLISH-81.
- R-AGENTSENGLISH-82: no other change to earlier sweeps. A pass red after the translation and not listed: pinned the same way if it compares a plugin file with a French source, otherwise the implementer stops and reports. `*-runs.test.sh` are neither edited nor run.

### Acceptance sweep

- R-AGENTSENGLISH-101: `features/compound-plugins-epic/agents-english/tests/agentsenglish-sweep.test.sh` implements the CLI and the eight passes of §Boundaries; its header cites this design and R-AGENTSENGLISH-101.
- R-AGENTSENGLISH-102: the French stop-word list and `ALLOW` are each declared once at the head of the sweep; the French strings removed by pass 1 are read from `headers.md`, never copied into the sweep.

### Live run

- R-AGENTSENGLISH-121: `--live` starts exactly one `claude -p` process, with the flags of §Technical Constraints, after the plugin commits; passes 1 to 7 failing, it prints `SKIP live: static passes red` and starts nothing.

### Hand-offs

- R-AGENTSENGLISH-141: Windows and Linux checks stay with Nicolas. No agent installs a plugin into a real config, pushes, or opens a merge request.

## Acceptance Criteria

- AC-AGENTSENGLISH-1 : Given le dépôt `rb-compound` après la story, When un sweep statique relit les agents, les skills, les références, les gabarits et les commandes, Then toute consigne est en anglais, y compris la description des treize agents, hors une allowlist nommée : les exemples français de `deslop`, les marqueurs de documents français reconnus, le code tiers (`masala-parser`) ; `bulker.mjs` reste intact.
- AC-AGENTSENGLISH-2 : Given un projet français avec des epics, stories, designs, brainstorms et fix déjà écrits (ceux de Nicolas), When storyman, epicman, designman, boss, doneman, bulkman et `nxt` les lisent après la traduction, Then ils les lisent comme avant, sans conversion : sections, statuts, `À faire`, `Batch Bn`, `Hors batch`, « story à écrire », `Fait`, `Réf :`, `**Status :**`, `AAAA-MM-JJ`, la puce `Arbitrage (<user>, <date>) :`, `**Owner :**`, `**Décision (autonome):**`, l'argument `avec brainstorm`, anciens statuts LANDED et READY.
- AC-AGENTSENGLISH-3 : Given un projet français, When storyman ou epicman crée un document, Then il porte les en-têtes français que Nicolas reconnaît ; Given un projet anglais, Then il porte leurs équivalents anglais (`To do`, `Done`, `Batch Bn`, `Outside batch`), de même structure et de même ordre, et bsman écrit `**Decision (autonomous):**`. designman écrit des en-têtes anglais dans les deux cas. La langue se lit selon la précédence des Décisions.
- AC-AGENTSENGLISH-4 : Given les treize agents, When on compare avant et après, Then noms, verbes (`storyman submit`, `boss atw`, `epicman update`…), modèle, effort et appels entre agents sont inchangés ; chaque agent tourne en sonnet ; aucun `permissionMode`, aucun mode de permission forcé, aucun `rtk`, aucun nom de Rooftop, aucune mention de `rb-business-rules` n'est ajouté.
- AC-AGENTSENGLISH-5 : Given une copie d'une story française de Nicolas, When un seul run live `claude -p` en sonnet lance `rb-compound:storyman update` dessus avec la skill traduite, Then le document sort en français, mêmes sections et mêmes marqueurs, et ses lecteurs le relisent sans erreur.
- AC-AGENTSENGLISH-6 : Given le glossaire `ubiquitous-language.md`, When on lit §Writing in French, Then il dit que le plugin est entièrement en anglais, garde la liste des mots français qui renvoient à un terme du glossaire (gabarit, périmètre, arbitrage…) et dit où le français subsiste (exemples de deslop, marqueurs reconnus).
- AC-AGENTSENGLISH-7 : Given les cas limites, When on les rejoue, Then un document français porte des en-têtes déjà anglais (`## Open Questions & Gaps`, `## Boundaries`) et reste valide ; une epic française dont la feature n'a qu'un brainstorm et un design anglais donne une story française ; `**Status :**` garde son espace avant les deux-points et le mot après la date (`sur <branche>`) suit la langue du document ; un fix français arbitré le reste, et un projet anglais utilise la même puce ; une ligne de batch est lue par son lien ou son marqueur « story à écrire » quelle que soit la langue de sa prose ; un document mêlant les deux séries est lu section par section, et storyman y ajoute les sections dans la langue de celle qu'il étend sans réécrire un en-tête existant ; une epic anglaise lance un batch comme une epic française ; les refus et comptes-rendus d'agent sont en anglais, sauf pour répondre à la langue de la demande.

Edge cases to test:

- A request typed in English on a French story: the story stays French, the feature's documents winning over the request (live pass).
- A French story carrying `## Open Questions & Gaps` and `## Boundaries` reads as French: shared headers decide nothing.
- A French epic whose feature folder holds only an English brainstorm and an English design: the new story is French.
- `storyman done` on a French SUBMITTED story writes `DONE (<date>, commit <sha> sur <branche>)`; on an English one, `on <branch>`.
- A French fix with a filled `- Arbitrage (<user>, <date>) :` bullet is still arbitrated for `boss prepare`; an English project writes the same bullet.
- A batch line in English prose under `## À faire`, or in French prose under `## To do`, is read by its link or its story-to-write marker.
- A SUBMITTED story whose `## Decisions` alone is English: a reopening line lands in that section, in English; no header is rewritten.
- An English epic with `## To do`, `* Batch B1` and an `Outside batch` bullet: boss runs B1 and skips the outside bullet, as on a French epic.
- `storyman update feat avec brainstorm`, `… with brainstorm`, and the `avec brainstorm` printed by `bulker`: same fold.
- A legacy LANDED story reads SUBMITTED, a READY one ACTIVE, in both series.
- epicman refusing an unvalidated event while called by storyman submit from a French request: the refusal is the fixed English string and storyman recognises it.

## Dependencies

- Depends on: plugin-rollout SUBMITTED (B6 done): the plugin is the only source of agents and skills. OQ-COMPOUNDPLUGIN-17 of the epic, without Resolution: this design follows its Proposition, the whole plugin.
- Blocks: plugin-publish (B8).

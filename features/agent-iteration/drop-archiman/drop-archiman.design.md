---
lastUpdate: '2026-12-01'
feature: drop-archiman
infix: DROPARCHIMAN
status: IMPLEMENTED
statusDate: '2026-12-01'
commit: '68c86a4'
sources: '[story](drop-archiman.story.md), [brainstorm](drop-archiman.brainstorm.md), [epic](../agent-iteration.epic.md)'
---

# Design: Drop the archiman agent, `*.archi.md` files without a maintainer

Status note: validated by boss atw

## Goal

Delete `agents/archiman.md` and every mention of it outside `features/` and the `*.archi.md` files: the submit sequence delegates documentation to docman alone, the fix documentation pass too, boss can no longer launch it. tddman, codebot and `/start` stop reading `*.archi.md`; the glossary keeps a reworded "archi file" entry that names no maintainer. No Go change, no `*.archi.md` touched. Why: [story](drop-archiman.story.md).

## Boundaries

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: the packages of the plugin. No loop.

  package `agents`  [modified]  ──library──→  package `skills`  [modified]
                                                    ↑
  package `commands`  [modified]  ──library─────────┘
```

The story's box `references` is the glossary `skills/compound-routine/references/ubiquitous-language.md`, inside package `skills`; the root package `references/` is unchanged. `README.md` sits at the project root, outside any package, and is written by docman at submit.

### library API of package `agents` — modified

An agent's API is its name, its `tools` line, its prompt and its final message. Claude Code resolves `rbc:<name>` from the `name:` key of `agents/<name>.md`; there is no alias mechanism.

Types:

```ts
type Level = 'boss' | 'man' | 'bot';                // unchanged, read from the name
type AgentFile;                                     // unchanged: name, tools, body
type SubmitStep = 'docman' | 'design IMPLEMENTED' | 'story SUBMITTED' | 'epicman update' | 'commit proposal';
type StepOutcome = 'done' | 'already done' | 'not applicable' | 'stopped' | 'not done';
type SubmitReport = {
  head: string;                                     // `submit <feature> — stopped at step <n> of 5`
  steps: { step: SubmitStep; outcome: StepOutcome; detail: string }[];   // five lines, in order
  commitMessage: string;                            // last line, never executed
};
```

Interfaces:

```ts
interface Roster {
  /** 14 files: boss; 8 *man: bsman, bulkman, designman, docman, epicman, fixman, storyman, tddman;
      5 *bot: checkbot, codebot, donebot, reviewbot, wkbot.
      `rbc:archiman` -> unknown agent type, nothing redirects */
  list(): AgentFile[];
}

interface StoryMan {
  /** five steps, numbers unchanged: 1 docman, 2 design IMPLEMENTED, 3 story SUBMITTED, 4 epicman, 5 commit proposal.
      step 1 launches `rbc:docman <story>` only; docman absent -> `stopped: rbc:docman absent`, steps 2-5 `not done`.
      a story already SUBMITTED or LANDED is not rewritten */
  submit(feature: string): SubmitReport;
}

interface Boss {
  /** tools: Agent(rbc:storyman, rbc:bsman, rbc:designman, rbc:tddman, rbc:codebot, rbc:checkbot,
      rbc:epicman, rbc:docman, rbc:fixman, rbc:reviewbot). Never launches archiman */
  launch(agent: string, prompt: string): string;
}

interface DocMan {
  /** a plan bullet naming a `*.archi.md` is skipped and listed in the report; the reason names no agent.
      check mode: `*.archi.md` out of scope, no owner named */
  document(storyOrFeature: string): string;
}

interface Implementer {                              // tddman and codebot
  /** context gathering: the design file, then the story; no `*.archi.md` read, `root.archi.md` included.
      minor decisions and the return-early example cite the design file only.
      final report: documentation and the epic belong to `rbc:storyman submit` (docman, epicman);
      on a fix, the stale doc lines go to the main agent, which runs docman alone */
  implement(designOrTask: string): string;
}
```

Client code, in `agents/storyman.md` §submit, step 1:

```ts
const doc = launch('rbc:docman', `${path}/${feature}.story.md`);   // no prompt beyond the path
report.steps.push({ step: 'docman', outcome: doc.outcome, detail: doc.summary });
// no archiman call, no `archiman check`; step 2 follows
```

Client code, the main agent closing a fix (`agents/fixman.md` §The fix cycle step 3, routine fix cycle):

```ts
const stale = tddman.report.staleDocLines;   // `path:line`
launch('rbc:docman', stale.join('\n'));      // docman alone
proposeCommit(['code', 'fix document', 'docs']);
```

### library API of package `skills` — modified

A skill's API is its `description` (what triggers a load) and the text it loads.

```ts
type GlossaryEntry = { term: string; definition: string };

// compound-routine/SKILL.md
//   description: archiman leaves the list of agent names that trigger the load
//   §Routine step 6 (submit): docman on the plan, IMPLEMENTED, SUBMITTED, epicman, commit proposal
//   fix cycle: the main agent runs `rbc:docman` on the stale doc lines
//   §Agents: *man = epicman, storyman, bsman, designman, tddman, docman, fixman, bulkman
//   pmf: skips bsman, the brainstorm, designman, design docs and docman
// compound-routine/references/ubiquitous-language.md
const archiFile: GlossaryEntry = {
  term: 'archi file',
  definition: '`*.archi.md`, a curated summary next to the code it describes; no agent maintains it',
};
//   paperwork: "calling docman", no archiman; `*man`: the 8 names above
// boundaries/SKILL.md §In Compound: loaded by epicman, storyman and designman
// deslop/SKILL.md §In Compound: loaded by docman
// code-comments/SKILL.md §In Compound: tddman and codebot update headers as they write;
//   a change without code refreshes no header (the safety-net sentence is removed)
// commit/SKILL.md: `docs` example lists story, design doc, Readme; no "archi"
```

### CLI API of package `commands` — modified

`/rbc:start`, no argument.

- Reads, at the root of the working directory, one Read call per file: `README.md`, `ubiquitous-language.md`. No `*.archi.md`, `root.archi.md` included.
- Prints the purpose (3 lines max), one `<file>: absent` line per missing file of those two, then the `nxt` output. A missing `root.archi.md` prints nothing.
- Its header gains `Design: drop-archiman` and the `R-DROPARCHIMAN-` it implements (`rbc:code-comments`).

## Technical Constraints

- Claude Code has no agent alias: once the file is deleted and the plugin reinstalled, `rbc:archiman` is an unknown agent type everywhere.
- The installed plugin (`~/code/robusta/rb-compound`, develop) is a copy and still carries archiman: the storyman that submits this story would run archiman at its step 1 and may rewrite `*.archi.md`, breaking AC-DROPARCHIMAN-5. The submit prompt of this story tells storyman to skip archiman; any `*.archi.md` change the submit still makes is reverted (`git checkout -- '*.archi.md'`) before the closing commit. Reinstall is Nicolas's hand-off (story Dep 3).
- No Go file changes: no `.go` file names archiman or reads a `*.archi.md` (the `archi` hits in `go/` are "architecture" and "archive"); `go/internal/harness` tests read section titles of `agents/boss.md`, which stay. `go run ./cmd/build check` is not triggered at submit.
- The `AC-DROPARCHIMAN-3` search holds after submit: `README.md` is written by docman from the plan, the other files by the implementation.

## Requirements

Roster:

- R-DROPARCHIMAN-01: `agents/archiman.md` is deleted with `git rm`; no file, `name:` key, routine word or redirect maps `archiman` to another agent.
- R-DROPARCHIMAN-02: `agents/` holds 14 files: boss, 8 *man, 5 *bot, as in §Boundaries `Roster`.

Submit and fix documentation pass:

- R-DROPARCHIMAN-21: `agents/storyman.md` §submit keeps five numbered steps; step 1 reads "Documentation — delegated to `rbc:docman`", its subsection launches docman only, the archiman call and `archiman check` paragraph are removed; the intro says it delegates two steps, documentation to docman and the epic to epicman. No renumbering: archiman never was a step of its own, and the report head stays `stopped at step <n> of 5`.
- R-DROPARCHIMAN-22: the storyman report example reads `1. docman  done (…)`; the `description` lists docman, design IMPLEMENTED, story SUBMITTED, epicman; golden rule 2 says `submit` calls `rbc:docman` and `rbc:epicman`.
- R-DROPARCHIMAN-23: `agents/boss.md`: `rbc:archiman` leaves the `tools` line; the submit sentence lists docman, the design IMPLEMENTED, the story SUBMITTED and epicman; the `Mode: atw` exclusion list reads codebot, epicman, docman.
- R-DROPARCHIMAN-24: the fix documentation pass runs docman alone: `agents/fixman.md` §The fix cycle step 3, `agents/tddman.md` fix report line, and the fix cycle of `skills/compound-routine/SKILL.md`.
- R-DROPARCHIMAN-25: `skills/compound-routine/SKILL.md` §Routine step 6 describes submit without archiman; the pmf paragraph skips docman, not archiman.

No owner for `*.archi.md`:

- R-DROPARCHIMAN-41: the glossary entry "archi file" reads as `archiFile` in §Boundaries; the `*man` line lists 8 agents; the "paperwork" line drops archiman.
- R-DROPARCHIMAN-42: `agents/tddman.md` and `agents/codebot.md` drop the "Read architecture files" step and the sentence that follows it; "Minor decisions" and the return-early example cite the design file only (no `Archi:` line); the final report lines say documentation and the epic belong to `rbc:storyman submit` (docman, epicman).
- R-DROPARCHIMAN-43: `commands/start.md` reads `README.md` and `ubiquitous-language.md` only, per §Boundaries; `README.md` §start says the same (docman, from the plan).
- R-DROPARCHIMAN-44: `agents/docman.md`: `*.archi.md` stays in "What you never write", with "no agent maintains them" in place of the owner; a plan bullet naming one is skipped and reported; check mode keeps archi files out of scope without naming an agent.
- R-DROPARCHIMAN-45: `skills/code-comments/SKILL.md` §In Compound drops the safety-net sentence and states that a change without code refreshes no header.

Skills and README:

- R-DROPARCHIMAN-61: `skills/boundaries/SKILL.md` and `skills/deslop/SKILL.md` drop archiman from their loaders; `skills/commit/SKILL.md` drops "archi" from the `docs` example.
- R-DROPARCHIMAN-62: `skills/compound-routine/SKILL.md`: archiman leaves the `description` and the §Agents `*man` list.
- R-DROPARCHIMAN-63: `README.md` (docman, from the plan): "Fourteen agents"; archiman leaves the `*man` list, its bullet goes, boss's launch list loses it; §start per R-DROPARCHIMAN-43.
- R-DROPARCHIMAN-64: after submit, `git grep -il archiman -- . ':!features' ':!*.archi.md'` prints nothing.

Unchanged:

- R-DROPARCHIMAN-81: every `*.archi.md` (`rb-compound.archi.md`, `go/`, `hooks/`, `features/`), every document of `features/` and every file of `go/` is unchanged; `go test ./...` from `go/` stays green without a Go edit.
- R-DROPARCHIMAN-82: `agents/donebot.md` keeps rewriting relative links in `*.archi.md` when it archives a feature: fixing a moved path is not maintaining the content, `agents/donebot.md` is unchanged.

## Acceptance Criteria

- AC-DROPARCHIMAN-1 : Given le dossier `agents/`, When on le liste, Then `archiman.md` n'existe plus : quatorze agents, huit *man, cinq *bot, boss ; `rbc:archiman` tapé est un agent inconnu, sans alias.
- AC-DROPARCHIMAN-2 : Given `storyman submit` sur une feature validée, When la séquence tourne, Then la documentation est déléguée à docman seul, sans appel archiman ni contrôle `archiman check` ; le rapport de submit ne cite plus d'étape archiman, et une story déjà soumise n'est pas réécrite. Même règle pour la passe de documentation d'un fix livré par fixman : docman seul.
- AC-DROPARCHIMAN-3 : Given les fichiers suivis par git, hors `features/` et hors les `*.archi.md`, When on cherche `archiman` sans tenir compte de la casse (`git grep -il archiman -- . ':!features' ':!*.archi.md'`), Then il ne reste aucune occurrence : liste des agents du boss, `storyman`, `docman`, `fixman`, `tddman`, `codebot`, skills (`boundaries`, `deslop`, `code-comments`, `compound-routine`), glossaire, README. Les artefacts `.harness-*` non suivis ne comptent pas.
- AC-DROPARCHIMAN-4 : Given un développeur qui lit la routine ou le glossaire, When il cherche qui tient les `*.archi.md`, Then l'entrée du glossaire lui dit qu'aucun agent ne les maintient ; tddman, codebot et `/start` ne les lisent plus comme entrée obligatoire, y compris `root.archi.md`, et le mot "archi" quitte l'exemple du type `docs` de `skills/commit`.
- AC-DROPARCHIMAN-5 : Given les cas limites, When ils sont rejoués, Then les `*.archi.md` existants, les documents de `features/` et les fixtures Go sont inchangés ; un `*.archi.md` cité par un document ou une story passée n'est ni supprimé ni corrigé ; un projet qui garde ses propres `*.archi.md` les voit restés en place, non lus par `/start` ; une ligne du plan de documentation qui nomme un `*.archi.md` est toujours ignorée et signalée par docman ; `go test ./...` reste vert ; `agents/boss.md` ne liste plus archiman, un run du boss ne le lance jamais.

Edge cases to test:

- `rbc:archiman` typed by habit: unknown agent type, nothing redirects.
- A story already SUBMITTED whose submit report cites archiman: not rewritten.
- A fix delivered by fixman: the documentation pass on its stale lines runs docman alone.
- A plan bullet naming a `*.archi.md`: docman skips and reports it, the reason names no agent.
- A project with its own `root.archi.md`: `/start` leaves it unread and in place; a project without one gets no `root.archi.md: absent` line.
- A change without code: no package header is refreshed.

## Dependencies

- Depends on: agent-levels, SUBMITTED (story Dep 1).
- Blocks: tdd-review-loop, which edits the same agents (B9).

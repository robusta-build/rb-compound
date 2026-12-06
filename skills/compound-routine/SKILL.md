---
name: compound-routine
description: >-
  RB Compound routine, for calls to RB Compound only: epic, story,
  brainstorm, design, code, submit, done, fix cycle, `nxt`, pmf mode, boss commits,
  the routine words and the Compound glossary. Load it when the user types `nxt`,
  `boss`, `pmf on` or `pmf off`, `wk`, names a Compound agent (epicman, storyman,
  bsman, designman, tddman, codebot, checkbot, reviewbot, docman,
  donebot, bulkman, fixman, boss, wkbot) or `/start`, or names or edits a story, epic, brainstorm, design, fix
  or bulk document (`.story.md`, `.epic.md`, `.brainstorm.md`, `.design.md`,
  `.fix.md`, `.bulk.md`). Not loaded by `lgtm`, `oq`, `rloq` or `atw` alone, nor by
  a bug, a question or a review in a repository that has `features/`.
---

This skill applies only to calls to RB Compound. Outside such a call none of its rules applies.

## Routine

A story is one feature, `features/<feature>/<feature>.story.md`:

1. Story: `rbc:storyman` writes it ACTIVE; it carries the AC.
2. Brainstorm: `rbc:bsman`, or the skill `rbc:brainstorm` run by the user; then `rbc:storyman update <feature>`.
3. Design: `rbc:designman` writes `<feature>.design.md` DRAFT. Code starts on APPROVED only, written by the user or `rbc:boss`.
4. Code: `rbc:tddman` (it launches `rbc:checkbot` then `rbc:reviewbot` on its story, and answers the objections of the review in a loop) or `rbc:codebot` (it returns the `rbc:checkbot` call to its caller). The main agent keeps the design's `## Progress` block (§Files).
5. Commit: asked to the user.
6. Submit: when the commits of the story touch `go/`, `go run ./cmd/build check` runs from `go/` and stops the submit on a non-zero exit. `rbc:storyman submit <feature>` runs `rbc:docman` on the story's plan, writes IMPLEMENTED on the design and removes its `## Progress` block, sets the story SUBMITTED, runs `rbc:epicman update <epic>` for an epic story, and proposes a closing commit, never run. IMPLEMENTED, written nowhere else, attests code committed and documentation delivered.
7. Push and merge: the user's.
8. Done, once merged: `rbc:storyman done <feature>` (it launches `rbc:checkbot`, then `rbc:donebot`) or `rbc:epicman done <epic>`; refused while a criterion of the Definition of Done (`agents/donebot.md` §1) fails, an open `submitted with fix` key included; `rbc:donebot` archives into `__done/` and `wk close <feature>` removes the worktree.

Every document is optional. Brainstorm and bulk are throwable.

Epic: optional. Its To do lists its stories in order; a story waits on the stories of its `dependsOn`. A long epic codes in a worktree (`wk`). `rbc:bulkman <epic>` gathers the open entries into `<epic>.bulk.md`, `rbc:bulkman resolve <epic>` copies the filled Resolutions back, then `rbc:storyman update <epic>`. `rbc:boss` resolves the bulk at the start of every run (`rbc bulker resolve <epic> --if-exists`), then integrates the answers and commits them.

Fix cycle, for a delivered bug: `rbc:fixman` captures the entry in `<owner>.fix.md`; the user arbitrates there; `rbc:tddman` or `rbc:codebot` implements and stamps `Fixed:` once `rbc:checkbot` is green (tddman launches checkbot only on a fix); the main agent runs `rbc:docman` on the doc lines reported stale and proposes one commit.

## Agents

Three levels, read from the name:

- boss: runs the whole pipeline, launches the others.
- `*man`: one step of the pipeline, with judgement, launched by boss or by the developer: epicman, storyman, bsman, designman, tddman, docman, fixman, bulkman.
- `*bot`: a mechanical task or an independent check in a fresh context, no question to anyone: codebot, donebot, checkbot, reviewbot, wkbot. An agent whose `tools` lack Agent returns the bot call (`Launch: rbc:<bot> …`) to its caller, never runs the bot itself.

Launchers: tddman launches checkbot then reviewbot on its story; `storyman done` launches checkbot, then donebot; boss launches the checkbot call codebot returns, never donebot.

The developer calls: boss and the `*man`, and checkbot (before the code on a clean tree, after it) or reviewbot (a story path, optional `Base: <ref>`) when he wants.

Named with or without the `rbc:` prefix, each launches its agent with the request as typed; text for the user drops the prefix. Any Compound agent runs under its `rbc:` type, never `general-purpose` nor inline.

## boss

`boss <target>` and `boss atw <target>` launch `rbc:boss` in the background, then report its result and the cause of an early stop. It is proposed as the request alone, `boss atw <target>`, plus `on <branch>` when the branch changes; never a command line.

rloq is the default of `rbc:boss`; `atw` makes it decide the RLOQs itself, signed `lgtm (boss atw)`.

Commits: a request `boss <target>` is the user's explicit request for the commits of that run, one commit per pipeline step, on `epic/<epic>` or `feat/<story>` only, never a push, pmf apart. `boss prepare` is also that request: it commits the dirty Compound documents per owner, and the code paths the user confirmed by name, on the current branch, whatever it is. Whoever launches `rbc:boss` forwards this authorization and never tells it not to commit.

## pmf

On from `pmf on` to `pmf off`, never inferred: off until `pmf on` is typed. In pmf, `rbc:boss` works from the epic files only, with `rbc:epicman` and `rbc:tddman`, skipping `rbc:bsman`, the brainstorm, `rbc:designman`, design docs and `rbc:docman`. Epic files stay updated. It commits on the current branch and pushes it, never forced, switching and merging nothing. It picks the next epic itself and skips a blocked one. Without `pmf on`, `rbc:boss` never pushes.

## nxt

`nxt` writes nothing. It reads only `features/`, skipping `__done/`, `__future/` and `__chore/`: the `status` of each story and design (§Frontmatter, both formats in the same project), the `À faire`/`To do` section of each epic, the Resolutions of the Open Questions sections, the fix documents; and git: the session's modified files, last commits, the branches merged into the integration branch.

Current story: from the session's modified files, else the last commits. A finished task gets the commit; otherwise the routine's next step, or what stopped the work: an answered entry, a blocker, the context in one sentence.

- A filled Resolution not yet folded: option 1 is its integration: `rbc:boss <target>` or `rbc:boss update <target>`, which resolves the bulk and folds the answers, or `rbc:storyman update`, `rbc:epicman update` or `rbc:designman update` on its document.
- A SUBMITTED story whose branch is not merged: one option is always push and merge, by the user, and ends there: QA first, done is the user's call. No option names `rbc:storyman done`, even after the merge.
- A finished epic: the next one, read from the epics and git.
- No `features/`: print the line `No Compound work is open here.` word for word, then one option, writing a story with `rbc:storyman`.

Options, usually in this order: a run of `rbc:boss` to finish the story or the epic, the next action of the routine, a cleanup or a pending fix. Output, 1 to 3 options, one may end with `(recommended)`:

```
<one line recalling where the work stands, optional>
1. <item> — <stage: story | brainstorm | design | code | submit | done | fix> — <single next action>
2. …
```

## Frontmatter

The metadata of a `.epic`, `.story`, `.design`, `.brainstorm` or `.fix` document is its frontmatter block. Keys, order, quoting, status sets and presence per kind: `${CLAUDE_PLUGIN_ROOT}/skills/compound-routine/references/frontmatter.md`. A subagent reads this section with Read.

- Block: line 1 is exactly `---`. A key counts only inside the block, a marker only in the header zone; a key line below the closing `---` is body text.
- Read: the key; absent or empty, the marker that `frontmatter.md` §Markers to keys maps to it, key by key. The block wins over a different marker. A composite status reads by pieces; `LANDED` reads `SUBMITTED`, `READY` reads `ACTIVE`.
- Create: the block of the kind first, English keys in any project language, then the title line. `.bulk.md` gets none.
- Change: one Edit on the key line. An absent key is inserted at its rank, anchored on the neighbour key line; an `old_string` not unique in the file is anchored the same way, never on the first match. `lastUpdate` is set on every update. The block is never rewritten whole: a body rewrite keeps its bytes.
- Status change: one Edit removes `statusDate`, `commit` and `branch`, then writes those the new status carries.
- No block: edit the marker line, a dated status in the composite form of `headers.md`. No agent adds a block, `frontmatter migrate` alone does.

## Words

Never implicit, each acts only when typed:

- `nxt`: §nxt.
- `oq`: the Open Questions and Gaps.
- `rloq`: work until only relevant Open Questions or Gaps are left.
- `atw`: all the way, `boss atw <target>`.
- `wk`: `wk <feature|epic>` opens or resumes its worktree, `wk close <name>` removes it, through `rbc:wkbot`.
- `lgtm`: do the thing just discussed; as a Resolution, the Proposition accepted as written.
- `pmf`: §pmf.

Outside a Compound call, `lgtm`, `oq`, `rloq` and `atw` keep their ordinary sense.

Acronyms: OQ (Open Question, Gaps included), RLOQ (relevant Open Question, answered by the human or, in atw, by boss), BS (brainstorm), UL (ubiquitous language), INFIX (short name of an epic or story), AC (acceptance criterion), `R-<INFIX>-n` (requirement).

The glossary's terms win over this skill.

## Files

- A Compound file the session modifies is listed in its recap with its full path.
- Glossary: `${CLAUDE_PLUGIN_ROOT}/skills/compound-routine/references/ubiquitous-language.md`
- `## Progress` grammar, for the main agent during implementation: `${CLAUDE_PLUGIN_ROOT}/skills/compound-routine/references/progress.md`

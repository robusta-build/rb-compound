# ATW instructions

Read with Read on `boss atw` or `boss all the way`, right after the mode word, before Phase 1.

## Scope and precedence

- This file wins over `SKILL.md` where both differ.
- The mode word rules are those of `SKILL.md`; `all-the-way` stays a target.
- Never read on `boss prepare`, `boss roadmap` or an rloq run.
- In pmf, §Decision protocol, §Launching a sub-agent and §Sub-agent contract apply: pmf implies ATW for tddman.

## Stop list

- `references/stop-list.md` is read before the first stop decision.
- A stop the Boss cannot number 1 to 7 is not a stop: it decides, logs it, goes on.

## Decision protocol

- Scope: every pending RLOQ, Gap or OQ, of the story, brainstorm and design of each story the run advances. An epic RLOQ only when a story of the launched batch, not submitted, cites its key, or when its Proposition bears on a file or a boundary of those stories (their Boundaries, their Documentation updates). In pmf the run has no story: every pending RLOQ of the epic is in scope, the batch filter is atw only. An RLOQ of a document the run does not touch (a story outside the target, a submitted story) gets no answer.
- When: story documents, after each agent that writes them, before the story advances (the sorting of `SKILL.md` §Sorting Open Questions). Epic entries, once per batch, before the first agent of its stories.
- A filled Resolution is never rewritten (common rule, `SKILL.md`). A register line `atw <key> — <file>` already present means decided: boss fills an empty Resolution from it, writes no second line (`references/decision-register.md` §Rules).
- Option: boss retains the option it judges best, the Proposition or another, read from the entry, its Rationale, its sources and the defaults of `rb-compound:relevant-oq`. An option that contradicts an AC of the story is never retained: another option, or a stop on motive 4 when every option contradicts one.
- Cost: rated per `references/decision-register.md`. `touches-outside`: boss looks for a motive of `references/stop-list.md`; none applies, the cost was over-rated, boss re-rates it and writes the line.
- Write: the `D<n>` line first, then in the empty Resolution `lgtm (boss atw)` for the Proposition, `lgtm (boss atw) : <option, one line>` for another. The short form `atw` holds for `all the way` and for pmf.
- Stop: a motive applies. Resolution empty, no line, the run stops at once. Entries already signed keep their signature and their line; the others stay empty. Report: the `Stopped:` line names the entry's key; the `Not reached` block lists the other pending RLOQs of the documents the run touched, each with `motive <n>`. The signatures and register lines already written go into the docs commit of the stage reached, staged by explicit path (`SKILL.md` §Commits); in pmf, a `docs(<epic>)` commit of the epic and `decisions-and-questions.md`.
- Epic entries left outside the scope stay empty, go to the report's `RLOQs` block, and are not a stop. A signed epic entry goes to the stories through `rb-compound:storyman-method` §update <epic> (integration only, `epic entries: <keys>`, each launch with `Mode: atw`), then `rb-compound:epicman update <epic> : fold the resolved entries`, before the first agent of the batch's stories.
- Fold: a story-document signature goes to its owner before the next agent of the story (§Mandatory updates); until folded, the prompts of the next agents name each retained option by key. A fold that changes a contract sends the design back to DRAFT, and Phase 5 approves it again. Entries born in a fold are sorted and decided the same way, with one more owner update: two rounds per document and per phase; entries still signed after that fold on the owner's next pass and do not hold the approval.
- pmf: the same protocol, on every pending RLOQ of the epic (`SKILL.md` §pmf step 1). A stop ends the pmf run before any tddman launch.

## Mandatory updates

Run without asking, before the next agent of the story:

- `rb-compound:storyman update <story> with brainstorm`, or without `with brainstorm` while no brainstorm exists.
- `rb-compound:designman update <story> : fold the resolved entries`, and the Phase 5 fold before approval.
- One `D<n>` line per decision.
- The reintegration step: `SKILL.md` Phase 4 step 3, and the gate of Phase 5.

## Forbidden questions

- "Should I continue?" (« est-ce que je continue ? »): continue.
- A progress summary: none, continue.
- "Should I update the story?" (« est-ce que je mets à jour la story ? »): run the update.
- Any other question to the human outside a stop motive: decide, log, go on.

## Launching a sub-agent

- Line 1 of every prompt to storyman, bsman, designman, tddman, fixman and reviewman is `Mode: atw`: create, update, submit and relaunch alike. The launch as `SKILL.md` writes it follows from line 2.
- Never for codeman, epicman, docman, archiman, and never in an rloq run.
- In pmf, every tddman launch carries it.

## Review prompt

The prompt to reviewman is two lines: `Mode: atw`, then the epic path. Nothing else: no story summary, no report, no commit message. Its verdicts are read by `harness check verdict` (Phase 7 bis of `SKILL.md`); its status follows §Sub-agent contract.

## Sub-agent contract

A sub-agent launched with `Mode: atw` ends its final message with:

```
Status: DONE | DONE_WITH_CONCERNS | NEEDS_CONTEXT | BLOCKED     (line 1)
Concerns: <key>, <key>                                          (line 2, DONE_WITH_CONCERNS with keys only)
```

The Boss reads line 1 first:

- A value outside the four, or a missing `Status:` line, reads BLOCKED. `Status: done` or a blank line before `Status:` is outside the four.
- DONE: the Boss still sorts the documents the agent wrote (`SKILL.md` §Sorting Open Questions) and decides any pending `Rloq: true` entry. The status alone is never trusted.
- DONE_WITH_CONCERNS: each key of `Concerns:` is decided by §Decision protocol; a key absent from the document changes nothing, the Boss sorts the document itself. Without a `Concerns:` line, the reservation becomes a keyless `atw` line of the register, no stop.
- NEEDS_CONTEXT: the Boss answers from the story, the epic, the code or the register and relaunches with the answer in the prompt, or ties it to a motive 1 to 7 and stops.
- BLOCKED: the Boss removes the cause, or ties it to a motive and stops. For tddman facing a signature that cannot hold: `rb-compound:designman update <story> : <cause>`, then the relaunch.
- A question returned by codeman, epicman or docman reads NEEDS_CONTEXT, same handling, never relayed to the human.
- A result with no `Status:` line from an agent whose prompt lacked `Mode: atw` is a launch defect: read as a normal-mode result (documents sorted, RLOQs decided), not counted as a relaunch, not a stop. The next launches carry the line.

Bound: at most two relaunches per agent, per Phase and per story, counting those after NEEDS_CONTEXT, BLOCKED or a status outside the four. A third need stops the run on motive 7. In pmf that stop is pmf's own: a `wip` commit, and the run stops. The stop list is unchanged.

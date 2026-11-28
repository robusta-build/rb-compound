# ATW instructions

Read with Read on `boss atw` or `boss all the way`, right after the mode word, before Phase 1.

## Scope and precedence

- This file wins over `SKILL.md` where both differ.
- The mode word rules are those of `SKILL.md`; `all-the-way` stays a target.
- Never read on `boss prepare`, `boss roadmap` or an rloq run.
- In pmf, only §Launching a sub-agent and §Sub-agent contract apply: pmf implies ATW for tddman.

## Stop list

- `references/stop-list.md` is read before the first stop decision.
- A stop the Boss cannot number 1 to 7 is not a stop: it decides, logs it, goes on.

## Decision protocol

- An RLOQ entry: the `RLOQ, atw` line of `SKILL.md` §Sorting Open Questions.
- Each decision: the `D<n>` line of `references/decision-register.md`, written before the Resolution, with its three costs.
- A `touches-outside` cost goes to §Stop list.

## Mandatory updates

Run without asking, before the next agent of the story:

- `rb-compound:storyman update <story> with brainstorm`, or without `with brainstorm` while no brainstorm exists.
- `rb-compound:designman update <story> : fold the resolved entries`, and the Phase 5 fold before approval.
- One `D<n>` line per decision.
- The reintegration step, as the reintegration-steps story defines it.

## Forbidden questions

- "Should I continue?" (« est-ce que je continue ? »): continue.
- A progress summary: none, continue.
- "Should I update the story?" (« est-ce que je mets à jour la story ? »): run the update.
- Any other question to the human outside a stop motive: decide, log, go on.

## Launching a sub-agent

- Line 1 of every prompt to storyman, bsman, designman and tddman is `Mode: atw`: create, update, submit and relaunch alike. The launch as `SKILL.md` writes it follows from line 2.
- Never for codeman, epicman, docman, archiman, and never in an rloq run.
- In pmf, every tddman launch carries it.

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

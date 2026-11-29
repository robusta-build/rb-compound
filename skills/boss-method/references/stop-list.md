# Stop list

Governs ATW, and the RLOQ stops of pmf (`references/atw.md` §Decision protocol). rloq keeps the stops of `SKILL.md` §Pipeline Overview; pmf keeps its own flow, §pmf. Read before the first stop decision of an ATW run.

## Motives

1. Irreversible or destructive operation — deleting data, a migration with no way back
2. Security-sensitive action — a secret, a permission, authentication; a `harness forge` command refused by the auto mode classifier
3. Side effect outside the worktree, not delegated — publishing a package or a release; in a delivery, a failed `harness check forge`, its lines in the detail; in a delivery, the gate's `registry: touches-outside` line, named in the stop's detail, arbitrated by a later `user` line of the same key and file, whatever its cost
4. Plan so broken that any next step is a guess — a story that contradicts its epic
5. Unplanned epic boundary that breaks — a fix that requires changing another epic's code; in a delivery, the gate's `boundaries:` line
6. Unmet dependency on another epic — the expected epic is not delivered yet
7. Escalation budget exhausted — the retries are used up and the story is still red

## Rules

- One number per stop. A situation that fits two motives carries the smallest.
- A motive that touches one story stops the whole run.
- The stop is reported on the line below the header of the Phase 8 report: `Stopped: motive <n> — <story> — <what happened, one line>`.
- The list is closed: an eighth number does not exist.
- Motive 7 covers, in ATW: the nicolas rung of the fix loop (`fixman-method` `references/fix-loop.md`), an agent BLOCKED, the design check still failing after its one update, a submit that stops, and, in an epic without a `Mode :` line, red tests after the two retries of Phase 6, a failed `check report` (outside its `boundaries:` lines) and a `fail` verdict of the review, and a refused or rolled-back `harness tidy run`, a refused `harness tidy push`, a refused `harness forge open-pr`, a refused `harness forge auto-merge` (`mergeable now` included) or `--cancel`, a gate exit 1 on `ci: unreadable`, `ci: no run for` or a malformed register line (`registry: malformed`, `duplicate-number`, `duplicate-key`), a pending CI after the 3 relaunches of the gate, and, in an epic without a `Mode :` line, `ci: failed` and `reviewer: fail`. Each of them stops the run. In an epic carrying a `Mode :` line, red tests after those retries, a failed `check report` and a `fail` verdict enter the fix loop, and stop on motive 7 only once its budget is exhausted.

## Not a stop

The Boss decides, then logs it as `references/atw.md` §Decision protocol says.

- An RLOQ: decide and sign it.
- A bug inside the epic's scope: fix it in the run, through the fix loop.
- "Should I continue?" and a progress summary: continue.
- Red tests, an agent BLOCKED, a failing design check or a submit that stops while retries remain: retry.
- The merge of the epic into develop: delegated.
- The release to main: the Boss never starts it.
- A bug outside the epic's scope when no remaining story depends on it: a Fixman ticket, the other stories go on. When the rest depends on it, motive 5.

## Ends of run, not motives

- `until <step>` reached.
- The lock between batches.

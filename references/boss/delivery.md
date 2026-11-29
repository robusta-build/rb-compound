Delivery of an ATW run, read by `rbc:boss` once every story is SUBMITTED and committed and `harness read` shows `delivery.branch`. Each step reads its setting, never the mode name:

- `settings.pullRequest`: `true`, `tidy push`, `check forge`, `forge open-pr`, the merge gate and `forge auto-merge`; `false`, none of them.
- `settings.review`: `full`, Phase 7 bis whole; `light`, no reviewman, no verdict, no `check report`.
- `delivery.tidy`: `true`, `harness tidy run` before the review; `false`, no `tidy run`.

## Phase 7 bis: Review

Under `settings.review` `full`, after `forge open-pr` and before the gate.

1. `harness check report --epic <epic path>`. Exit 1: the `boundaries:` lines stop the run, `harness stop --motive 5 --detail "<the boundaries: lines>"`, never the fix loop; any other line is a review failure, one fix entry per line. Both kinds printed: motive 5, no fix entry.
2. Launch `rbc:reviewman` with the two-line prompt `Mode: atw` then `<epic path>`, nothing else.
3. `harness check verdict`. Exit 0: the delivery goes on. `missing`: relaunch reviewman (step 2). `stale`: back to step 1. `fail`: a review failure, one fix entry per gap line.

A review failure follows the rule of red tests after the Phase 6 retries: with a `Mode :` line in the epic, the fix loop of `${CLAUDE_PLUGIN_ROOT}/skills/compound-routine/references/fix-loop.md`, then back to step 1, a full review; the budget exhausted is motive 7. Without one, motive 7 with the failure lines.

Boss never runs `harness verdict write`, never edits or deletes `.harness-verdict.json`.

## Delivery

Order: `harness tidy run`, `harness tidy push`, `harness check forge` (once), `harness forge open-pr --epic <epic path>`, Phase 7 bis, `harness check gate --epic <epic path> --wait 540`, `harness forge auto-merge`. Then Phase 8.

- `tidy run` exit 1, `tidy push` exit 1, `forge open-pr` exit 1: `harness stop --motive 7 --detail "<stdout lines>"`.
- Boss pushes only through `harness tidy push`, never `git push`.
- A correction after a CI or review rejection is `git commit --fixup <sha of the story's feat commit>`, the reason in its body, one fixup per story; then back to `tidy run` and a full Phase 7 bis.

### Pull request and auto-merge

- `harness check forge` exit 1 or 5: `harness stop --motive 3`; no pull request.
- `forge open-pr` runs after every `tidy push`; the second time it answers `reused`.
- Gate exit 0 or 2: `harness forge auto-merge`. After a gate exit 0 the delivery ends, Phase 8 names the request line, the Boss never merges. After a gate exit 2: relaunch the gate as §Merge gate says.
- A request `refused: mergeable now`: motive 7, detail `mergeable now`. Any other refusal: motive 7 with the line.
- Gate exit 1 `ci: unreadable no open pull request (MERGED #<n>)` after a request: the forge merged; Phase 8 says `merged by the forge #<n>`.
- Before every correction push: `harness forge auto-merge --cancel`; exit 1 is motive 7.
- A forge command refused by the auto mode classifier: `harness stop --motive 2 --detail "classifier refused: <command>"`.
- Never `gh` or `glab` directly, never `gh pr merge` without `--auto`, never `glab mr merge`.

### Merge gate

After Phase 7 bis: `harness check gate --epic <epic path> --wait 540`, Bash timeout 600000 ms. The gate writes nothing.

- Exit 0: `harness forge auto-merge`, then Phase 8.
- Exit 2 (`ci: pending`): `harness forge auto-merge`, then relaunch the gate, at most 3 relaunches, then motive 7 with `ci: pending`. Never Fixman.
- Exit 1, the first rule that applies:
  1. A stop line stops the run, every gate line in the detail, the smallest motive when several apply: `registry: touches-outside` 3; `boundaries:` 5; `registry: malformed`, `duplicate-number`, `duplicate-key`, `ci: unreadable` and `ci: no run for` 7. A `ci: no run for` line is never relaunched.
  2. `ci: failed` or `reviewer: fail`: with a `Mode :` line, the fix loop, one fix entry per job or gap; each correction is a fixup, then `forge auto-merge --cancel`, `tidy run`, `tidy push`, a full Phase 7 bis and the gate on the new head; the budget exhausted is motive 7. Without: motive 7 with the lines.
  3. `reviewer: missing` or `reviewer: stale`: back to Phase 7 bis step 1.
  4. `ci: stale` alone: `forge auto-merge --cancel`, `tidy push`, relaunch the gate.
- Boss never edits `decisions-and-questions.md` to pass the gate. A `user` line of Nicolas arbitrates a `touches-outside` stop.

Motive 7 also covers, in an epic without a `Mode :` line, a failed `check report` outside its `boundaries:` lines, a `fail` verdict, `ci: failed` and `reviewer: fail`; in any epic, a refused `tidy run`, `tidy push`, `forge open-pr`, `forge auto-merge` or `--cancel`, and the gate lines of rule 1.

Delivery of an ATW run, read by `rbc:boss` once every story is SUBMITTED and committed and `harness read` shows `delivery.branch`. Each step reads its setting, never the mode name:

- `settings.pullRequest`: `true`, `tidy push`, `check forge`, `forge open-pr`, the merge gate and `forge auto-merge`; `false`, none of them.
- `delivery.tidy`: `true`, `harness tidy run`; `false`, no `tidy run`.

## Delivery

Order: `harness tidy run`, `harness tidy push`, `harness check forge` (once), `harness forge open-pr --epic <epic path>`, `harness check gate --epic <epic path> --wait 540`, `harness forge auto-merge`. Then Phase 8.

- `tidy run` exit 1, `tidy push` exit 1, `forge open-pr` exit 1: `harness stop --motive 7 --detail "<stdout lines>"`.
- Boss pushes only through `harness tidy push`, never `git push`.
- A correction after a CI rejection is `git commit --fixup <sha of the story's feat commit>`, the reason in its body, one fixup per story; then back to `tidy run`.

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

After `forge open-pr`: `harness check gate --epic <epic path> --wait 540`, Bash timeout 600000 ms. The gate writes nothing.

- Exit 0: `harness forge auto-merge`, then Phase 8.
- Exit 2 (`ci: pending`): `harness forge auto-merge`, then relaunch the gate, at most 3 relaunches, then motive 7 with `ci: pending`. Never Fixman.
- Exit 1, the first rule that applies:
  1. A stop line stops the run, every gate line in the detail, the smallest motive when several apply: `registry: touches-outside` 3; `registry: malformed`, `duplicate-number`, `duplicate-key`, `ci: unreadable` and `ci: no run for` 7. A `ci: no run for` line is never relaunched. A `fix` line is never a stop line; rules 1 to 3 are read first.
  2. `ci: failed`: the fix loop, one fix entry per job; each correction is a fixup, then `forge auto-merge --cancel`, `tidy run`, `tidy push` and the gate on the new head; the budget exhausted is motive 7.
  3. `ci: stale` alone: `forge auto-merge --cancel`, `tidy push`, relaunch the gate.
  4. `fix: open <keys>`, alone or with `ci: pending` / `ci: no run for`: `forge auto-merge --cancel`, no `forge auto-merge`, no stop, `harness finish`; Phase 8 names the pull request as waiting for Nicolas's merge.
- Boss never edits `decisions-and-questions.md` to pass the gate. A `user` line of Nicolas arbitrates a `touches-outside` stop.

Motive 7 also covers a refused `tidy run`, `tidy push`, `forge open-pr`, `forge auto-merge` or `--cancel`, and the gate lines of rule 1.

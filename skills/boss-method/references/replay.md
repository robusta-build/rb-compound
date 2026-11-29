# Replay of an epic

Design: `features/harness-tuning/harness-replay/harness-replay.design.md`. Read when Nicolas hands one report, or two, named `<epic>.replay-<date>.json`. Nothing is written, nothing applied: Nicolas reads and applies.

## Procedure

- Run: `rb-compound harness replay run --epic <path> --ref <git ref> [--budget <usd>]` prepares a disposable clone at the ref and prints its command. Nothing is launched.
- Launch: Nicolas runs the printed `command`. Never the Boss.
- Report: Nicolas runs the printed `report` line; the JSON lands next to the real epic.
- Compare: `rb-compound harness replay compare <before.json> <after.json>`. Exit 1 on a rise of out-of-list questions or an incomplete report; exit 5 on two epics.
- Remove: Nicolas runs the printed `remove` line.

Given one report, read it. Given two, run `replay compare` first.

## Measures

- questions: every `asked` entry, counted once.
- outOfList: the entries of motive 0, outside the stop list.
- overturnedRulings: `atw` rulings that the real register overturns with a later `user` line of the same key and file.

The share `outOfList / questions` is shown, never a failure alone.

## Noise and limits

- One model run is noisy: rerun before acting on a single rise.
- A key the replay does not reproduce counts as not overturned.
- An end-of-turn question ends a headless turn, bounded by `hookRelaunches`.
- An incomplete report (budget spent, session cut) measures nothing: say so, propose nothing from its figures.

## Proposals

One proposal per `asked` entry of motive 0, in the reply, as `{ at, kind, where, text }`:

- rule: a consigne line, and the boss-method file it goes in.
- check: a harness command to add, named `rb-compound harness ...`.

Cite `at` and the wording. Apply none.

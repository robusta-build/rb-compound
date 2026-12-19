# Optimization

The data and the method behind the token cost of Compound: the numbers, how they are computed, and the changes they follow.

The indicator is the cost of one submitted story: the API-price cost of the sessions that launched at least one Compound agent, divided by the stories that moved to SUBMITTED in the same window. See [method.md](method.md).

## Where it stands

- Baseline, 2026-12-03 → 2026-12-16: 131 stories, 3,123 $, 23.84 $ per story. 411 Reviews, 273 refused; 30 fix entries opened; 1 story reopened. The epic [agent-cost](../../features/agent-cost/agent-cost.epic.md) aims at −30 % per story with the quality guard stable.
- From 14.86 $ to 17.88 $ per story before 2026-12-12, 48.15 $ after: see [history.md](history.md).

## Files

- [method.md](method.md): the unit, the cost, the stories, the quality guard, the limits.
- [history.md](history.md): the changes made to cut the cost, dated, and the windows measured between them.
- [measure.py](measure.py): computes the windows, `python3 measure.py <start> <end> [--step <days>] --out <dir> [--rows <file.csv.gz>]`.
- `data/`: one folder per measure, each with `windows.csv` (one line per window) and `agents.csv` (runs and cost per agent and window).
  - `weekly/`: weeks from 2026-11-16 to 2026-12-16.
  - `by-change/`: windows cut on the changes of [history.md](history.md).
  - `baseline-2026-12-03/`: the baseline of the epic agent-cost.

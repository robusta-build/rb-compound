# Method

Back to [optimization](README.md).

## Unit of work

The unit is a submitted story: what the user gets. A number of agent runs or actions is no unit: one `epicman resolve` can do the work of fifteen storyman runs.

The indicator is the cost per submitted story over a window: the cost of the window divided by the stories submitted in it. The total spent depends on how much one works; the cost per story does not.

## Cost

- Source: the Claude Code transcripts of the machine, `~/.claude/projects/*/*.jsonl` for the main sessions and `~/.claude/projects/*/*/subagents/agent-*.jsonl` for the sub-agents. Claude Code deletes them after 30 days (`cleanupPeriodDays`).
- Scope: every billed message, main session and sub-agents, of the sessions that launched at least one Compound agent in the window. A Compound agent is an `attributionAgent` prefixed `rbc:` or `rb-compound:`, or one of the bare names the plugin used before its prefix (`boss`, `tddman`, `codeman`, `checker`…).
- A message counts once. The transcript writes it again for each content block, with the same usage: rows are deduplicated by message id. Counting lines instead overstates the cost about three times.
- A message belongs to the window of its timestamp.
- Price: the public list price per million tokens, applied to the five counters of the usage block: input, cache write 5 min, cache write 1 h, cache read, output.
  - Opus 5.5: 4, 5, 8, 0.20, 20.
  - Sonnet 5.5: 2, 2.5, 4, 0.10, 10.
  - Haiku 5.5: 0.10, 0.125, 0.20, 0.01, 0.50 (prompts under 100k tokens).
  - Fable 5.2: 8, 10, 16, 0.20, 40.
- The cost is an API-price equivalent. On a subscription it measures quota, not money.

## Submitted stories

- Source: the git history of every repository a counted session worked in (its `cwd`), all branches.
- A story is submitted on the first commit that turns the status line of its `.story.md` from a status not yet submitted (`ACTIVE`, `READY`…) to `SUBMITTED`. Both the frontmatter key `status` and the older bold marker count, and `LANDED` reads `SUBMITTED`.
- A story counts once per repository, in the window of that commit. A frontmatter migration (the old marker already said SUBMITTED) or a story created SUBMITTED does not count. An epic line without a story file, as pmf writes them, does not count.

## Quality guard

A lower cost only counts when quality holds. Per window:

- `reviewbotRuns`: Reviews returned by reviewbot, read from its hand-back. `reviewsRefused`: those with at least one `fail` judgement.
- `fixEntriesOpened`: `## FIX-` headings added to a `.fix.md`.
- `storiesReopened`: a `reopened:` or `réouverte :` line added to a story.

Fix rounds per story are not measured yet.

## Columns of windows.csv

- `start`, `end`: the window, local dates, `end` excluded.
- `sessions`: sessions with at least one Compound agent and one message in the window.
- `costUSD`, `storiesSubmitted`, `costPerStoryUSD`.
- `compoundAgentsUSD`, `mainUSD`, `otherAgentsUSD`: the cost split between the Compound agents, the main sessions and the other sub-agents (Explore, general-purpose…).
- `opusShare`: the share of the cost billed on Opus 5.5.
- `outputTokensPerStory`, `cacheWriteTokensPerStory`, `cacheReadTokensPerStory`.
- `agentRuns`: Compound agent runs (distinct agent ids).
- `reviewbotRuns`, `reviewsRefused`, `fixEntriesOpened`, `storiesReopened`: the quality guard.

`agents.csv` gives, per window and agent, the runs and the cost; `main` and `other` carry no run count.

## Limits

- A story's work spreads over several windows: a story designed one week and submitted the next is paid in the first and counted in the second. Windows shorter than a week, or with few stories, are noisy.
- Stories differ in size. An epic of heavy stories raises the cost per story with no change to Compound. Compare windows of several projects, or the same project across windows.
- A main session that launched a Compound agent counts whole, including its unrelated exchanges.
- A cost row keeps its `cwd`. A deleted worktree breaks the link to its repository: per-project figures are then incomplete, while the global figures are not.

## Reproduce

```
python3 docs/optimization/measure.py 2026-11-16 2026-12-17 --step 7 --out docs/optimization/data/weekly
python3 docs/optimization/measure.py 2026-12-03 2026-12-17 --out docs/optimization/data/baseline-2026-12-03
```

`--rows <file.csv.gz>` also writes one line per billed message: the raw data, kept outside the repository because its `cwd` names the projects. The rows from 2026-11-16 to 2026-12-16 are saved in `~/code/robusta/rbc-cost/` on the measuring machine.

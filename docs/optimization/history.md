# History

Back to [optimization](README.md). The changes made to Compound to cut its cost, then the windows measured between them. Until 2026-12-17 no change was measured: the numbers below were computed afterwards, from the transcripts still on disk, which go back to 2026-11-16.

## Changes

- 2026-11-18 — role-skills-build (53c0f46) and role-skills-wrap (93864d5): thin agents, each with its model and effort in its frontmatter. boss, designman and reviewbot on Opus high; docman on Haiku low; the others on Sonnet medium.
- 2026-11-18 — session-hook (fe3e6b3): the routine is injected into every main session at start, clear and compact.
- 2026-11-30 — boss-reduction (952e8af): `agents/boss.md` drops what the Go already guarantees, from 7,574 words down.
- 2026-11-30 — methods-into-agents (dfcf4d2): the fourteen method skills become the agents' bodies; their annexes are read on demand.
- 2026-12-01 — drop-archiman (e8fa065) and drop-batches (71e4acd): one agent less, and stories start as soon as their dependencies are submitted.
- 2026-12-01 — tdd-review-loop (da41eb6): reviewbot reviews each story inside the tddman loop. A cost added for quality.
- 2026-12-08 — lean-epic (939d438): the epic is one line per story, so agents stop re-reading up to 2.6 MB of epic each turn.
- 2026-12-08 — lean-reading (80a2fe3): agents read by grep or line range, give orders of magnitude, and boss trusts a green checkbot.
- 2026-12-08 — boundaries-likec4 (f35a1ea): the boundaries skill is pruned.
- 2026-12-12 — project-config (b971fe6): the agent levels move to `rbc.yaml` and every agent becomes `model: inherit`, with no effort. No project has an `rbc.yaml`: from then on every agent runs on the session's model and effort, Opus 5.5 high on the measuring machine.
- 2026-12-12 — review-security (e6cfc68) and grave-objections (47c341d): reviewbot gives four judgements instead of two.

## Measured windows

Windows cut on the changes, in `data/by-change/`:

- 2026-11-16 → 2026-11-29: 78 stories, 1,395 $, 17.88 $ per story. Opus 79 % of the cost. No reviewbot yet.
- 2026-11-30 → 2026-12-07, after boss-reduction, methods-into-agents, drop-batches and the review loop: 109 stories, 1,620 $, 14.86 $ per story. Opus 72 %. 277 Reviews, 182 refused.
- 2026-12-08 → 2026-12-11, after the lean stories: 11 stories, 377 $, 34.25 $ per story. Too few stories to read.
- 2026-12-12 → 2026-12-16, after project-config: 35 stories, 1,685 $, 48.15 $ per story. Opus 92 %. Per story, 726k output tokens instead of 252k, 4.6M cache writes instead of 1.75M.

The week by week series is in `data/weekly/`.

## Reading

- The cost per story fell by 17 % between the first two windows, while reviewbot was added.
- The lean stories of 2026-12-08 show no measurable effect: the window that follows them has 11 stories, and the next one mixes them with project-config.
- From 2026-12-12 the cost per story triples. The largest client project goes from 13 $ per story (2026-11-30 → 2026-12-07) to 45 $ (2026-12-08 → 2026-12-16): the rise is not limited to Compound's own heavy stories. It coincides with every agent switching to Opus high, and with reviewbot's four judgements; the measure does not separate the two.

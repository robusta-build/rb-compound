# Decision register

Governs the lines the Boss writes in `decisions-and-questions.md` in ATW. Read before the first decision line of a run. A Go reader, `harness.ReadRegister`, parses them: the format below is read with one regex.

## Template

One line per decision, em dash U+2014 between the head fields:

```
- D<n> — <origin> — <file> — decided: <text>. Why: <text>. Cost-if-wrong: <cost>. Confidence: <confidence>.
```

- `<origin>`: `atw <key>` for an entry decided in atw, `atw` alone for a decision no entry asks (a branch choice); `user <key>` or `user` for a user's decision that overrides a Boss line, same fields.
- `<key>`: `Gap-<INFIX>-<n>` or `OQ-<INFIX>-<n>`.
- `<file>`: base name of the document holding the entry, no whitespace. A keyless decision names the document it concerns most, the epic file for a run decision.
- `decided`: what is retained, never the text `. Why: `.
- `Why`: the motive, the options set aside inside it. Any text, labels and em dashes included.

## Cost

The level is what must be redone to undo the decision.

- `reversible-in-story` — the files of the story only
- `reversible-in-epic` — other stories or shared files of the epic
- `touches-outside` — anything beyond the epic or the worktree

## Confidence

The Boss's doubt; the cost is the stake: `high`, `medium`, `low`.

## Rules

- A line holding `decided:` or `Cost-if-wrong:` is of this format and must match whole; any other line is legacy and stays as written. The register header and the outcome lines of Golden Rule 3 never carry these two labels.
- `decided` and `Why` hold at least one non-space character.
- `<n>` is the highest `D` number of the file plus one, legacy lines included; a number is never reused.
- The line is written before the entry's `Resolution:` line. On resume, a line `atw <key> — <file>` already present means decided: no second line, the Boss fills an empty Resolution from it.
- A cost hesitating between two levels takes the higher one.
- A decision that would cost `touches-outside`: no line, the Resolution stays empty, the Boss stops on a motive of `references/stop-list.md`; its report carries the motive number and the detail. No motive applies: the cost was over-rated, the Boss re-rates it and writes the line.
- A written line is never edited nor deleted. A user override is a new `user` line.

## Examples

```
- D12 — atw Gap-DEMO-2 — demo.story.md — decided: the Proposition, a map keyed by id. Why: one lookup per call; a slice scan was set aside. Cost-if-wrong: reversible-in-story. Confidence: high.
- D13 — atw — harness.epic.md — decided: run on branch epic/harness. Why: the expected branch, already checked out. Cost-if-wrong: reversible-in-epic. Confidence: medium.
```

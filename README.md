# RB Compound

Enterprise grade agents suite for Claude Code. RB Compound writes the documents, the code and the decisions into your repository, each in its place: the next agent starts from them, and so do you.

The longer you build, the better your agents get.

RB Compound is not open source. Its code is public under PolyForm Noncommercial 1.0.0: free for noncommercial use, €20 once per developer for commercial use, see [Price](#price).

Documentation: [the agents](docs/agents.md), [boss](docs/boss.md).

## Install

In a Claude Code session:

```
/plugin marketplace add robusta-build/rb-compound
/plugin install rbc@robusta-build
```

The plugin is `rbc`, its marketplace `robusta-build`. Its executable `rbc` ships built for macOS (Intel, ARM), Windows (x64, ARM) and Linux x64: nothing else to install.

One session without installing:

```
claude --plugin-dir <path-to-checkout>
```

From a local checkout, read in place: an edit, committed or not, loads at the next session.

```
claude plugin marketplace add <path-to-checkout>
claude plugin install rbc@robusta-build
```

## Six agents, from the epic to the docs

![epicman, storyman, bsman, designman, tddman and docman, from the epic to the docs](assets/agents.png)

Each agent does one job and leaves a file under `features/`: the next agent starts from it.

- `epicman <epic>` cuts the project into stories: `<epic>.epic.md`.
- `storyman <feature>` writes what the feature must do, with its acceptance criteria: `<feature>.story.md`.
- `bsman <feature>` challenges the story before any code: `<feature>.brainstorm.md`. `storyman update <feature> with brainstorm` brings the result back into the story.
- `designman <feature>` works out how the feature meets the existing code: `<feature>.design.md`, in DRAFT. You approve it by setting its `status` key to `APPROVED`.
- `tddman <feature> LFG` writes the tests, sees them fail, then writes the code. checkbot runs the build, lint and tests; reviewbot reviews the diff against the story.
- `storyman submit <feature>` runs docman, which rewrites the docs to what shipped, and sets the story SUBMITTED. The docs are the source of the next stories.

Every step is optional.

An epic that compares todo-list algorithms, one of its stories:

```
epicman benchmark : compare todo-list algorithms   # benchmark.epic.md, its stories in To do
storyman insert-speed                              # insert-speed.story.md
bsman insert-speed                                 # insert-speed.brainstorm.md
storyman update insert-speed with brainstorm       # the challenged criteria enter the story
designman insert-speed                             # insert-speed.design.md, DRAFT: you approve it
tddman insert-speed LFG                            # the tests, then the code
storyman submit insert-speed                       # the docs updated, the story SUBMITTED
```

Every agent and its commands: [docs/agents.md](docs/agents.md).

## Open questions

An agent never decides in silence. It writes its doubt at the end of its document, with one Proposition and its Rationale, and you answer on the `Answer:` line.

The fast path:

```
- OQ-BENCH-2: How many items does the benchmark measure?
- Proposition: 1,000, 10,000 and 100,000 items.
- Rationale: three orders of magnitude show the curve of each algorithm.
- Rloq: false
- Answer: lgtm
```

The steering wheel:

```
- OQ-BENCH-3: Which algorithms go into the first comparison?
- Proposition: an array, a linked list and a balanced tree.
- Rationale: the three classic costs of an insertion.
- Rloq: true
- Answer: Keep the array and the list, add a skip list instead of the tree.
```

`lgtm` takes the Proposition as written; any other answer is yours, in one line. An RLOQ, a relevant open question, would change the direction of the feature: boss leaves it to you, unless you run it all the way. The next run of the document's agent carries the answer into the body and deletes the entry.

`bulkman <epic>` gathers the open entries of an epic into one file, `<epic>.bulk.md`, to answer them in one place; `bulkman resolve <epic>` copies the answers back.

## Boss: one command, the whole pipeline

![boss: one pipeline, three ways to run it](assets/boss.png)

boss runs the agents in your place. It answers the questions a Proposition settles, signs each answer, leaves you the rest, and commits after each step on `epic/<epic>` or `feat/<story>`. It never pushes, pmf apart.

- Until the first RLOQ: `boss benchmark`, the default. Each story goes up to its design, assuming the Propositions, and stops before the code while an RLOQ is pending. Answer it, then run the same command again.
- Up to your stop: `boss benchmark until design`. The steps are story, brainstorm, design, code and submit.
- All the way: `boss atw benchmark`. boss decides the RLOQs too, signs them `lgtm (boss atw)` and logs each decision with its cost if wrong. Each story runs to SUBMITTED; boss stops only on one of seven motives, such as an irreversible operation or an exhausted retry budget.

The same epic, two commands instead of seven per story:

```
epicman benchmark : compare todo-list algorithms
boss atw benchmark
```

The merge and `storyman done` stay yours. boss ships with RB Compound, same version, same license. Modes, stops, commits and report: [docs/boss.md](docs/boss.md).

## pmf: programming, motherfucker

Tired of Agile stuff? Skip the pull requests, the meetings and the docs: push your branch and keep the code good.

```
claude --agent rbc:boss "pmf on"
```

- boss runs the epics with epicman and tddman only: no story, brainstorm, design or docman. The epic files stay up to date.
- It answers every open question itself, RLOQs included, and picks the next unblocked epic.
- It commits on your current branch and pushes it, never by force. No branch created, switched or merged, no pull, no rebase, no pull request.
- The local tag `pmf/<epic>/avant` marks the rollback point of each epic.
- pmf never turns on by itself, and lasts until `pmf off` or the end of the session.
- No promise: the work at the end is yours.

The original [PMF Manifesto](https://programming-motherfucker.com/).

## Two ways to use it

- Agent by agent: the six agents and the open questions at the end of each document. You call each agent, seven commands per story.
- With boss: the six agents plus boss, two commands per epic. boss answers the questions a Proposition settles, signs them, stops where you tell it and logs every decision.

Same plugin, same version, same license.

## Price

Try it first, then €20, once.

- Noncommercial use is free, with no time limit, no signup and no card.
- Commercial use: €20 per developer, one payment, no subscription. Checkout by Stripe, invoice by email, on [robusta.build](https://www.robusta.build/rb-compound).

## Versions

Releases are git tags, listed on the [tags page](https://github.com/robusta-build/rb-compound/tags). To pin one, add the marketplace with its tag:

```
/plugin marketplace add robusta-build/rb-compound#v0.1.0-rc.3
```

Without a tag, the plugin follows the commits of `main`, fetched by `/plugin marketplace update robusta-build`. To change tag, run `/plugin marketplace remove robusta-build`, which also uninstalls the plugin and its license number, then add the marketplace with the new tag and install the plugin again. The new content loads at the next session.

## License

rbc is source-available under PolyForm Noncommercial 1.0.0: free for noncommercial use, paid for commercial use. Commercial license: https://robusta.build

The full text is in `LICENSE`.

The Go executables compile in `go.yaml.in/yaml/v3` v3.0.6, licensed under MIT and Apache 2.0; the module ships its `LICENSE` and `NOTICE`.

Set the license number in a session with `/plugin configure rbc@robusta-build` (masked input), or from a shell with `claude plugin configure rbc@robusta-build --values-stdin` and `{"license_number": "<number>"}` on stdin. A value applies from the next session.

- The `/plugin install` dialog shows the `license_number` field, optional: leave it empty for noncommercial use.
- Form: `RBC-XXXXX-XXXXX-XXXXX-C`. Case, spaces and dashes are ignored.
- A number never expires. The hook reads it locally, with no network and no server.
- Without a valid number, about one session in 40 shows a one-line reminder at startup, never in `claude -p` or CI. Nothing is blocked.

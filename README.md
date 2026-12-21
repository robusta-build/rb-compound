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

The plugin is `rbc`, its marketplace `robusta-build`. Its harness `rbc` ships built for macOS (Intel, ARM), Windows (x64, ARM) and Linux x64: nothing else to install.

## RBC Documents

By default, the epic is the unit of work for humans, the story the unit of work for agents.

```
features/          <-- folder for rbc features
  benchmark/       <-- first level: epics
    benchmark.epic.md
    insert-speed/      <-- second level: stories 
      insert-speed.story.md
      insert-speed.brainstorm.md
      insert-speed.design.md
```

Every epic and story has an INFIX, an uppercase tag found in the keys of its documents, such as `BENCH` in `OQ-BENCH-2`.

## Six agents, from the epic to the docs

![epicman, storyman, bsman, designman, tddman and docman, from the epic to the docs](assets/agents.png)

Each agent does one job and leaves a file under `features/`: the next agent starts from it.

- `epicman create <epic> : context + feature` writes the main goal of the feature and tracks the progress of its stories: `<epic>.epic.md`.
- `storyman create <story>` writes in more detail what the feature must do, with its acceptance criteria: `<story>.story.md`.
- `bsman <feature>` challenges the story before any code: `<story>.brainstorm.md`. `storyman resolve` brings the result back into the story.
- `designman <story>` works out how the feature meets the existing code. It's recommended to keep a light version of the design file in the project documentation. All `R-<INFIX>-n` of the design files are concrete requirements, and the code or tools can track these requirements.
- `tddman <story>` writes the tests, sees them fail, then writes the code. checkbot runs the build, lint and tests; reviewbot reviews the diff against the story.
- `storyman submit <story>` runs docman, which rewrites the docs to what shipped, and sets the story SUBMITTED.

Every step is optional.

Each agent runs on the model and effort of the main session. A `rbc.yaml` at the project root sets them per agent, and the harness defaults (budgets, settings, delivery, replay). `stories.ticketRequired: true` makes a ticket key mandatory to submit a story (epics stay optional). `rbc config init` writes the template, opening with the `rbc` version key and the proposed levels as comments; `rbc config check` validates it. The harness defaults live in `defaults()` in `go/internal/harness/state.go`.

An epic that compares todo-list algorithms, one of its stories:

```
epicman create benchmark : compare todo-list algorithms   # benchmark.epic.md, its stories in To do
storyman create insert-speed                              # insert-speed.story.md
bsman insert-speed                                 # insert-speed.brainstorm.md
storyman resolve insert-speed          # the challenged criteria enter the story
designman insert-speed                             # insert-speed.design.md, DRAFT: you approve it
tddman insert-speed                                 # the tests, then the code
storyman submit insert-speed                       # the docs updated, the story SUBMITTED
```

Every agent and its commands: [docs/agents.md](docs/agents.md).

Each agent file declares the documents it owns, edits and reads (`## Document access`) and what resolve does on them (`## Resolve policy`). A project CLAUDE.md may redefine either section of an agent by its exact title, such as `storyman §Resolve policy`: the rules are in [document-access.md](skills/compound-routine/references/document-access.md).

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

`lgtm` or `ok` takes the Proposition as written; any other answer is yours, in one line.

An `RLOQ`, a **R**e**L**evant **O**pen **Q**uestion, would change the direction of the feature: you need to be more careful with it.

The `resolve` action on a document integrates the Answer into the appropriate document and deletes the entry.

`bulkman <epic>` gathers the open entries of an epic into one file, `<epic>.bulk.md`, to answer them in one place; `bulkman resolve <epic>` copies the answers back, then `storyman resolve <epic>` carries them into the stories.

## Boss: one command, the whole pipeline

![boss: one pipeline, three ways to run it](assets/boss.png)

boss runs the agents in your place. It answers the questions a Proposition settles, signs each answer, leaves you the rest, and commits after each step on the current branch. RBC imposes no Git flow and integrates nothing back. It never pushes, pmf apart.

- Until the first RLOQ: `boss benchmark`, the default. Each story goes up to its design, assuming the Propositions, and stops before the code while an RLOQ is pending. Answer it, then run the same command again.
- Up to your stop: `boss benchmark until design`. The steps are story, brainstorm, design, code and submit.
- All the way: `boss atw benchmark`. boss decides the RLOQs too, signs them `lgtm (boss atw)` and logs each decision with its cost if wrong. Each story runs to SUBMITTED; boss stops only on one of seven motives, such as an irreversible operation or an exhausted retry budget.

The same epic, two commands instead of seven per story:

```
epicman benchmark : compare todo-list algorithms
boss atw benchmark
```

`boss resolve <integration-source>` integrates answers, and any other content, from an epic, a story or a source the main agent read (a tool server, a URL, a document path) into the current epic: answers land in their entry, the rest goes to the owner of its landing document.

The merge, `storyman done`, `storyman cancel`, `epicman done` and `epicman cancel` stay yours. boss ships with RB Compound, same version, same license. Modes, stops, commits and report: [docs/boss.md](docs/boss.md).

## pmf: programming, motherfucker

Tired of Agile stuff? Skip the pull requests, the meetings and the docs: push your branch and keep the code good.

In a Claude Code session:

```
pmf on
boss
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

## Audit journal

Off by default. An `audit: true` key in the `rbc.yaml` of a project makes the hook append one JSON line per action or interruption to `${CLAUDE_PLUGIN_DATA}/rbc-audit/<YYYY-MM>.jsonl`, created at the first line. One journal serves all projects: filter on the `project` key. No prompt, command, commit message or question text is written. Fields and the fourteen `kind` values: [go/internal/audit](go/internal/audit/audit.go).

The kinds `agent`, `decision`, `running`, `shell` and `test` trace a `boss` run: `run` holds its run id, `agentId` the sub-agent concerned. A shell line carries the SHA-256 of the command, never its text.

## External clients

The external client is a tool outside Claude Code that reads the open entries of an epic and answers them. From the root of the project:

```
rbc bulker show <epic folder>
```

`rbc` is the harness in `go/bin/` of the plugin. The YAML bulk comes out on stdout, the JSON report on stderr, and no file is written. To answer, the external client fills the `Answer:` line of the entry in its source document.

The bulk as a file, `<epic>.bulk.yaml`, comes from `rbc:bulkman <epic> yaml` in a session, or from `rbc bulker <epic folder> --yaml` in a shell. The external client fills the `answer` fields; `bulkman resolve <epic>` copies them into their documents. Once on disk, the file is rebuilt by every run of bulker but `show`, the resync of boss included.

Format: [BULK-FORMAT.md](go/internal/bulker/BULK-FORMAT.md). Reading the two outputs: [Output of `show`](go/internal/bulker/README.md#output-of-show).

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

To release: tag the commit locally, rebuild `go/bin`, commit it, move the tag onto that commit, then push the tag.

## License

rbc is source-available under PolyForm Noncommercial 1.0.0: free for noncommercial use, paid for commercial use. Commercial license: https://robusta.build

The full text is in `LICENSE`.

The Go executables compile in `go.yaml.in/yaml/v3` v3.0.6, licensed under MIT and Apache 2.0; the module ships its `LICENSE` and `NOTICE`.

Set the license number in a session with `/plugin configure rbc@robusta-build` (masked input), or from a shell with `claude plugin configure rbc@robusta-build --values-stdin` and `{"license_number": "<number>"}` on stdin. A value applies from the next session.

- The `/plugin install` dialog shows the `license_number` field, optional: leave it empty for noncommercial use.
- Form: `RBC-XXXXX-XXXXX-XXXXX-C`. Case, spaces and dashes are ignored.
- A number never expires. The hook reads it locally, with no network and no server.
- Without a valid number, about one session in 40 shows a one-line reminder at startup, never in `claude -p` or CI. Nothing is blocked.

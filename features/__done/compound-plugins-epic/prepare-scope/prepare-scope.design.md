---
lastUpdate: '2026-11-04'
feature: prepare-scope
infix: PREPARESCOPE
status: IMPLEMENTED
statusDate: '2026-11-04'
commit: '833d119'
sources: '[story](prepare-scope.story.md), [brainstorm](prepare-scope.brainstorm.md), [epic](../compound-plugins.epic.md), [previous contract](../__done/boss-prepare/boss-prepare.design.md)'
---
# Design: boss prepare does the housekeeping before a run, and writes no document


## Goal

`boss prepare <feature> | <epic> [batch <Bn>]` runs the small steps Nicolas does by hand between his arbitration and the boss run: fold the filled Resolutions through their owners, sign the empty entries that need no human, approve the designs that pass the check, apply the fixes he arbitrated, commit, including the documents of its scope already modified. Started from `main`, `master` or `develop`, it ends back there, so the target's branch is free for a clean worktree. It never creates a story, a brainstorm or a design: a missing document is named in the report, with the boss run that will write it. Why: [story](prepare-scope.story.md).

The deliverable is a prompt change, `agents/boss.md`. This design replaces the prepare part of the [boss-prepare design](../__done/boss-prepare/boss-prepare.design.md) (its "story, brainstorm, design approved by boss" invocation and `prepare` as a stop point); its other requirements stay in force.

## Boundaries

Dependencies go one way: boss calls the agents, none calls boss.

### CLI API of agent `boss` — modified

Client code: Nicolas, or the main agent, from the project checkout.

```
boss prepare <feature> | <epic> [batch <Bn>]        # own section, outside phases 3 to 8
```

Scope of a run:

- `<feature>`: its story, brainstorm and design, and the open entries of the `*.fix.md` whose `**Owner :**` is that story.
- `<epic> [batch <Bn>]`: the epic itself, the stories of the current batch or of `Bn` as Phase 2 Batches reads them (`Hors batch` excluded), their brainstorms and designs, and the open entries of the `*.fix.md` whose Owner is the epic or one of those stories. Other batches are not read.

Read before the switch, nothing written:

- The expected branch exists and is not the current one: the target and the read-only pass read it (`git show <expected branch>:<path>`, `git ls-tree -r --name-only <expected branch> -- features/`), and take the checkout's file for a document already modified. `<epic>.bulk.md` is read from the checkout when the tree read lists it, otherwise from the expected branch; it stays in the `Not committed` set, read for the stop only. No switch. Otherwise they read the checkout (Gap-PREPARESCOPE-15).
- A name absent from the checkout is looked up on the local `feat/<name>` and `epic/*` branches, with the patterns of Phase 2 Target. The path found gives the expected branch by the rule of Phase 1; the same path on several branches is one target. Two different paths: the existing reply, `boss refused: <name> is <path> and <path>, pass a path.`
- The tree state is read once, `git status --porcelain --untracked-files=all`, and splits every listed path in two:
  - document already modified: a story, brainstorm, design or `*.fix.md` of the scope, or the epic of an epic target;
  - the `Not committed` set: everything else, such as code, the bulk, the epic of a story target, the documents of another batch.

Refused, nothing written, no branch switched:

- `boss atw prepare <x>`, `boss all the way prepare <x>`: `boss refused: atw does not apply to prepare, run boss prepare <x> or boss atw <x>.` (unchanged)
- `boss prepare <x> until <step>`, `jusqu'au <step>`, `jusqu'à la <step>`: `boss refused: prepare takes no stop, run boss <x> until <step>.`
- `boss prepare new story <name>`, an unknown story, epic or batch: unchanged. A clean story of the checkout absent from the existing expected branch counts as unknown: `boss refused: <name> is not on <expected branch>.`

Stopped before any write, in this order, no branch switched, every message in English like boss's other replies:

- a Resolution filled in `<epic>.bulk.md` and empty in its source entry, the source being a document of the run's scope: `boss stopped: run bulkman resolve <epic> first.` The whole target stops, not only that document (AC-PREPARESCOPE-6).
- nothing to fold, sign, approve or fix, and no document already modified: `nothing to prepare`, no commit. When the expected branch is checked out in a linked worktree, the reply adds `; <expected branch> is checked out in <path>, its uncommitted documents are not read from here.`
- the `git switch` of Phase 1 refused, with git's reason:
  - `boss stopped: <files> differ on <expected branch>: <git's reason>`, for a modified or untracked file;
  - `boss stopped: <expected branch> is checked out in <path>, run boss prepare <x> from there: <git's reason>`.

Calls, APIs unchanged, in this order:

```
storyman update <story> avec brainstorm         # story with a brainstorm and no design
storyman update <story> [avec brainstorm]       # story target carrying a filled Resolution
storyman update <epic> [Bn] avec brainstorms    # epic target
designman update <story> : fold the resolved entries   # design carrying a filled Resolution, or named by storyman's output
epicman update <epic>                           # epic target, last fold, once storyman has passed the epic entries
tddman | codeman <fix entry>, then docman, archiman    # one arbitrated fix after the other
```

The fix prompt of §boss prepare step 5 gains one line:

```
Not committed, do not touch: <files>. A fix that needs one: stop before writing, leave Fixed: empty, name the file.
```

Never called: storyman to create a story, bsman, designman to create a design, bulkman, `bulker`, `storyman submit`, `storyman done`.

Reads: the scope's documents and their `## Open Questions & Gaps`; the `*.fix.md` of the scope by their `**Owner :**`; `<epic>.bulk.md`, for the stop above only; the tree state.

- A fix entry is open when its `- Fixed:` line is empty, arbitrated when it carries a `- Arbitrage (Nicolas, <date>) :` bullet anywhere in the entry. The fix format of fixman does not change.

Writes, and only these:

- `Resolution: lgtm (boss)` in an empty entry sorted `decide` or `nothing`, in the story, the brainstorm, the design and the epic; in the epic, that signature only, and in prepare only (Gap-PREPARESCOPE-11);
- the Status line of a design: `**Status:** APPROVED (<YYYY-MM-DD> — validated by boss)`;
- one outcome line in `decisions-and-questions.md` (Golden Rule 3);
- the commits: one `docs(<scope>)` for the folds, signatures, approvals, documents already modified and that line, then one `fix(<scope>)` per fix, or `wip(<scope>)` for a fix still red. Never a push.

The paths of a commit are the tree at that moment less the `Not committed` set; a path of that set is never committed, even when already staged, and stays staged.

Never written: a story, a brainstorm, a design body, the bulk, a human answer, an `ask` Resolution.

Branch at the end of the run:

- started from `main`, `master` or `develop` and switched: `git switch <start branch>` is the last git command, after a `wip` or with no commit too. A branch created for a run that ends with no commit stays;
- started from the expected branch: it stays there;
- the switch back fails: the run stays on the expected branch and the report gives git's reason;
- `wk <expected branch>` is named, never run. Any other start branch is still refused by Phase 1.

Reply, the last message of the run, here started from `main`:

```
boss prepare compound-plugins-epic — batch B2 — epic/compound-plugins-epic
    - seo: folded OQ-SEO-2, Gap-SEO-4; design APPROVED
    - landing-page: design DRAFT, design check: AC-LANDING-3
    - deploy: committed as found: deploy.story.md; design DRAFT, 1 ask
    - pricing: no design, written by boss compound-plugins-epic batch B2
    - billing: story to write, written by boss compound-plugins-epic batch B2
    - FIX-COMPOUNDPLUGIN-12: fixed, commit 7c1d0e2
    - FIX-COMPOUNDPLUGIN-14: open, needs agents/foo.md, Not committed
    - commits: 4f2a9c1 (docs), 7c1d0e2 (fix)

Against the story
    - OQ-SEO-1 — seo.design.md — lgtm (designman) contradicts AC-SEO-2: <the point>

Hand-offs
    - FIX-COMPOUNDPLUGIN-12 — global CLAUDE.md: <text proposed by docman>.

Not arbitrated
    - FIX-COMPOUNDPLUGIN-13 — compound-plugins.fix.md — <head line>

For fixman
    - <defect seen during the run, one line>

Not committed
    - agents/foo.md
    - features/compound-plugins-epic/compound-plugins.bulk.md

Ask entries, most impactful first
    - OQ-DEPLOY-3 — deploy.design.md — <head line>
      Proposition: <one line>

Back on main, epic/compound-plugins-epic free for a worktree.
Next: wk epic/compound-plugins-epic, then boss compound-plugins-epic batch B2
```

- One line per story and per fix: folded keys, documents committed as found, design state with its reason, the missing document and the run that writes it. A story reopened over an IMPLEMENTED design reads `design IMPLEMENTED, story reopened: boss <feature>`.
- `Next:` is `boss <feature>` for a story target, `boss <epic> batch <Bn>` for an epic target, preceded by `wk <expected branch>, then` after a return. A fix still red takes its place: `Blocking: FIX-<INFIX>-n, tests red after two retries, wip <sha>`.
- The `Back on` line appears after a return only; a failed switch back replaces it with `Still on <expected branch>: <git's reason>`.
- A run that switched and wrote nothing replies `nothing to prepare`, then its `Not committed` block, `Back on` and `Next:`. A stop or a refusal carries none of them.
- Each block is omitted when empty. Against the story, Hand-offs and Ask entries follow §Sorting Open Questions and §Phase 8 unchanged.

`boss <feature>` and `boss <epic> [batch <Bn>]`, in rloq or atw, do not change: they read the checkout and stay on the expected branch.

## Technical Constraints

- boss is a subagent: it sees its prompt and the files, nothing of the session. It reads `agents/boss.md` at launch, so the boss run implementing this story keeps the old prepare until it ends.
- No harness reads a prompt: implement with codeman; the check is a reading of `agents/boss.md` against the R- below.
- Only `agents/boss.md` is implemented: Phase 1 step 2, the prepare clause of Phase 2 Target, and §boss prepare. `README.md` and the epic decision follow the story's Documentation updates at submit (docman, epicman); the line of the global `CLAUDE.md` is a hand-off for Nicolas, never written by the implementing agent.
- The fixes are code on the target's branch: they run one after the other, never in parallel (boss CRITICAL rule on linear coding).
- A prepare commit is `git add -- <paths>`, then `git commit -m <message> -- <paths>`. A plain `git commit` would take the whole index; `git commit -- <paths>` alone refuses an untracked file.
- `--untracked-files=all` is required: the default collapses a new directory into one line, which hides the documents of a new `features/<x>/`.
- `decisions-and-questions.md` stays out of the commit when ignored, since `git add` refuses an ignored path. Already modified at the tree read, it belongs to the `Not committed` set, its new line included.
- `wkman` takes `wk feat/<x>` and `wk epic/<x>` verbatim, checks out an existing branch, and refuses a branch active in the main checkout. It also refuses `<claude-config>`: no special case, its refusal answers a `Next:` written there.
- From another checkout, a branch read sees commits only, never the uncommitted files of a linked worktree.

## Requirements

Command and pipeline:

- R-PREPARESCOPE-01: the frontmatter `description` and §Input describe `boss prepare <feature> | <epic> [batch <Bn>]` as the housekeeping before a boss run (fold, sign, approve, fix, commit) on an existing target, without `<stop>`, writing no story, brainstorm or design; the examples "story, brainstorm, design approved by boss" and "a story à écrire line is written by storyman first" are removed.
- R-PREPARESCOPE-02: §Input and §Phase 2 refuse `boss prepare <x> until <step>` with `boss refused: prepare takes no stop, run boss <x> until <step>.`, nothing written, no branch switched; the atw, `new story` and unknown-target refusals stay as they are.
- R-PREPARESCOPE-03: prepare leaves the pipeline: §Pipeline Overview loses "`prepare` stops here" and "or the `prepare` command after the design approval", the stop sentence of §Phase 2 reads `<stop>`, `submit` by default, and §Phase 5 ends without "Stop here on `prepare`". Phase 1 and the Target and Batches rules of Phase 2 apply to prepare; the rest of prepare lives in a new section `## boss prepare`, placed after §Phase 8.

The `## boss prepare` section:

- R-PREPARESCOPE-21: the scope of a run is the one of §Boundaries; for a story target, only the `*.fix.md` whose Owner is the story are read, so an epic's fix document is taken by an epic target only.
- R-PREPARESCOPE-22: a read-only pass runs before Phase 1's branch switch: a bulk answer empty in its source stops the whole target with `boss stopped: run bulkman resolve <epic> first.`; a scope with no filled Resolution, no empty entry to sign, no story with a brainstorm and no design, no design DRAFT, no open arbitrated fix and no document already modified (R-PREPARESCOPE-28) gives `nothing to prepare`. Both write nothing. A run whose calls then write nothing and that found no such document also ends with `nothing to prepare` and no commit (OQ-PREPARESCOPE-14). The Phase 2 refusals come first: a target whose stories are all submitted stays `nothing to prepare`, already modified documents included. When the expected branch exists, the target and this pass read that branch plus the checkout's already modified documents, with no switch (Gap-PREPARESCOPE-15).
- R-PREPARESCOPE-23: boss sorts every empty entry of the scope's story, brainstorm, design and epic with `relevant-oq`, as §Sorting Open Questions does in rloq: `decide` or `nothing` gets `Resolution: lgtm (boss)` before the owner's update, which folds it in the same run; an `ask` entry stays empty and goes into the report. An entry born in a fold is sorted and signed the same way, folds on the owner's next pass and does not hold the approval.
- R-PREPARESCOPE-24: every filled Resolution goes to its owner through the calls of §Boundaries, in their order; a story with a brainstorm and no design gets `storyman update <story> avec brainstorm` on every prepare, as Phase 2 does for a full run, since no file records a brainstorm fold (OQ-PREPARESCOPE-14); a missing story, brainstorm or design is named in the report with the boss run that writes it, never written. An owner reporting BLOCKED leaves its document as is, is named in the report, and the other documents go on.
- R-PREPARESCOPE-25: after the folds, a design DRAFT, including one a fold sent back to DRAFT, is approved when no `ask` entry is pending in its story, brainstorm or design and the check of §Phase 5 step 3 passes; otherwise it stays DRAFT with no `designman update` retry, and the report gives the reason (AC keys, Boundaries, `<n> ask`). A design IMPLEMENTED under a reopened story is not touched: its story and brainstorm answers fold, and the report names `boss <feature>`.
- R-PREPARESCOPE-26: each open arbitrated fix of the scope runs the fix cycle of `agents/fixman.md`, one after the other: tddman, or codeman when no test runner covers the fixed files, implements it and stamps `Fixed:`; docman and archiman take the doc lines it reports stale; one commit holds code, fix document and docs. Tests still red after two retries give a `wip` commit, `Fixed:` stays empty, the remaining arbitrated fixes are not run, left untouched and named in the report (OQ-PREPARESCOPE-12). An open fix without arbitration is named, never implemented; a defect prepare notices itself is named for fixman, never corrected.
- R-PREPARESCOPE-27: §Sorting Open Questions keeps "Boss never writes `<epic>.epic.md` nor its entries, atw included" for the full runs, with one exception for prepare: `Resolution: lgtm (boss)` in an empty epic entry sorted `decide` or `nothing`, nothing else in the epic, folded by `epicman update <epic>` in the same run (Gap-PREPARESCOPE-11).
- R-PREPARESCOPE-28: before the switch, prepare reads the tree state, modified and untracked files alike. A document already modified is a story, brainstorm, design or `*.fix.md` of the scope of R-PREPARESCOPE-21, or the epic of an epic target, even written before the run; R-PREPARESCOPE-41 commits it even when the run writes nothing else. Everything else stays in the tree and is named in the report's `Not committed` block: code, the bulk, the epic of a story target, the documents of another batch. Never a stash.

Commits, report and branch:

- R-PREPARESCOPE-41: a run that wrote something, or that found a document already modified, folds, then approves, then fixes; it commits on the target's branch per §Commits: one `docs(<scope>)` commit for the folds, signatures, approvals, documents already modified and its `decisions-and-questions.md` line, before the fix commits; never a push.
- R-PREPARESCOPE-42: the report follows the reply of §Boundaries: one line per story and per fix, then Against the story, Hand-offs, Not arbitrated, For fixman, Not committed, Ask entries, then `Next:` or, for a fix still red, `Blocking:`.
- R-PREPARESCOPE-43: every prepare commit holds its explicit paths only: a file Nicolas already staged outside them stays out of the commit and in the index. A fix that needs a file named in `Not committed` leaves it alone and stays open, `Fixed:` empty, named in the report with that file; the next fixes go on.
- R-PREPARESCOPE-44: a run started from `main`, `master` or `develop` that switched ends back on that branch, a `wip` or a run with no commit included, which frees the expected branch for a worktree; started from the expected branch, it stays there. A switch back that fails leaves the run on the expected branch and the report gives git's reason. After a return, the report reads `Back on <start branch>, <expected branch> free for a worktree.` and `Next:` starts with `wk <expected branch>`, the branch written verbatim: `wk <story>` on a story of an epic opens `feat/<story>`, which boss refuses. Full runs keep staying on the expected branch.
- R-PREPARESCOPE-45: a switch to the expected branch that fails stops the run before any write, nothing committed, with git's reason in the report: a modified file that differs on that branch is named; a branch already checked out in a worktree is named with its path, to run prepare from there.

## Acceptance Criteria

- AC-PREPARESCOPE-1 : Given une story, ou un epic dont seuls le prochain batch (ou le batch nommé) et l'epic lui-même sont pris, avec des Resolutions remplies dans l'epic, une story, un brainstorm ou un design, When Nicolas lance `boss prepare <cible>`, Then chaque réponse est intégrée par le propriétaire du document et son entrée disparaît ; une entrée vide qui ne demande pas d'humain (`decide` ou `nothing`) est signée `lgtm (boss)` et intégrée dans le même run ; une entrée `ask` vide reste telle quelle, sans réponse de prepare.
- AC-PREPARESCOPE-2 : Given une story sans brainstorm ni design, une story avec brainstorm mais sans design, ou une ligne « story à écrire » dans le batch, When prepare passe dessus, Then aucune story, aucun brainstorm et aucun design n'est créé ; un brainstorm existant est intégré à sa story (`storyman update <story> avec brainstorm`) ; le rapport nomme le document manquant et le run boss qui l'écrira.
- AC-PREPARESCOPE-3 : Given un design DRAFT sans entrée `ask` en attente dans la story, le brainstorm ou le design, When prepare a intégré les réponses, Then le design passe APPROVED s'il cite chaque AC de la story sans le réécrire et trace ses Boundaries ; sinon il reste DRAFT, sans nouvel essai de designman, et le rapport dit pourquoi. Un design APPROVED qu'une réponse intégrée fait changer de contrat repasse DRAFT puis suit la même règle. Un design absent est signalé, jamais écrit ; une story réouverte sur un design IMPLEMENTED est laissée à `boss <feature>`, que le rapport nomme.
- AC-PREPARESCOPE-4 : Given un fix ouvert, sans `Fixed:`, d'un `*.fix.md` dont l'`**Owner :**` est la story cible (pour un epic ou un batch : l'epic et les stories du batch), arbitré par Nicolas, When prepare passe, Then le fix suit le cycle de fix avant de passer à la suite : tddman ou codeman l'implémente et le teste, docman et archiman reprennent les lignes de doc périmées, un commit par fix. Un fix sans arbitrage est nommé au rapport, jamais implémenté ; un défaut que prepare repère lui-même n'est jamais corrigé : il est nommé au rapport, pour fixman.
- AC-PREPARESCOPE-5 : Given un prepare qui a écrit quelque chose ou trouvé des documents du périmètre déjà modifiés, When il se termine, Then il a intégré, puis approuvé, puis corrigé, dans cet ordre ; ses écritures et ces documents sont commités sur la branche de la cible (un commit `docs(<scope>)` pour les intégrations, les approbations et les documents déjà modifiés, un par fix), sans push ; le rapport donne ce qui a été intégré, approuvé ou corrigé, les entrées `ask` en attente, puis la commande à lancer ensuite (`boss <feature>` ou `boss <epic> batch <Bn>`).
- AC-PREPARESCOPE-6 : Given les cas limites, When Nicolas lance prepare, Then une cible sans réponse à intégrer, sans design à approuver, sans fix arbitré ni document du périmètre déjà modifié donne « rien à préparer » et aucun commit ; une réponse remplie dans le bulk mais vide dans sa source arrête toute la cible avant la moindre écriture, avec « lance `bulkman resolve <epic>` d'abord », prepare ne lançant jamais bulkman ; une branche de la cible déjà extraite dans un worktree, ou un fichier modifié qui diverge sur cette branche, arrête prepare avant la moindre écriture, et le rapport nomme le worktree ou le fichier ; un fix qui doit toucher un fichier modifié hors périmètre reste ouvert et nommé au rapport ; un fix dont les tests restent rouges après deux essais donne un commit `wip`, `Fixed:` reste vide, et le rapport nomme ce fix comme bloquant à la place de la commande suivante.
- AC-PREPARESCOPE-7 : Given un arbre où des documents du périmètre (story, brainstorm, design, epic, fix), même écrits avant le run et jamais commités, côtoient d'autres fichiers modifiés, When prepare se termine, Then ces documents sont commités sur la branche de la cible, même si le run n'a rien écrit d'autre ; les autres fichiers sont seulement nommés au rapport, jamais commités, même déjà indexés ; lancé depuis `main`, `master` ou `develop`, prepare revient sur sa branche de départ, ce qui laisse la branche de la cible libre pour un worktree propre, et le rapport donne `wk <branche>` avant la commande boss ; lancé depuis la branche de la cible, il y reste.

Edge cases to test:

- A story carrying one human Resolution, one empty `decide` and one empty `ask`: the first two fold in the run, the `ask` stays empty, the design stays DRAFT with `1 ask`.
- An APPROVED design whose folded answer changes a contract goes back to DRAFT and is approved again in the same run when the check passes.
- A design missing one AC stays DRAFT, no `designman update` retry, the report names the AC.
- A batch holding a "story à écrire" line and a bare story: no new file under `features/`, the report names `boss <epic> batch <Bn>` for both.
- An epic whose À faire holds several batches: only the current batch, or the named one, and the epic are prepared.
- An epic fix document with one arbitrated and one non-arbitrated open entry: only the first is implemented, stamped and committed.
- A story of an epic targeted alone: the epic's fix document is not read, and a modified epic lands in `Not committed`.
- A bulk answer still empty in its source: nothing written for any story of the target, no branch switched.
- A bulk answer uncommitted in the checkout, the expected branch existing and not current, still empty in its source: the same stop, whatever the bulk holds on that branch.
- A story reopened over an IMPLEMENTED design: the design file is unchanged, the report names `boss <feature>`.
- A never committed story next to modified code, nothing else to do, started from `main`: one `docs` commit on the expected branch, the code in `Not committed`, back on `main`, `Next:` starts with `wk`.
- A code file already staged by Nicolas: absent from the prepare commit, still staged after it.
- A second prepare from `main`, the story being on the expected branch only: the target is found, and with nothing pending the reply is `nothing to prepare`, not a refusal.
- A modified file that differs on the expected branch, or that branch open in a linked worktree: the file or the worktree path is named, no write, the run stays on the start branch.
- An arbitrated fix that needs a file of `Not committed`, followed by another: the first stays open and named, the second is committed.
- A fix still red, started from `main`: `wip` on the expected branch, back on `main`, `Blocking:` instead of `Next:`.
- Started from the expected branch: no return, no `Back on` line, `Next:` without `wk`.
- A target whose stories are all submitted, with a modified document: `nothing to prepare`, no commit.

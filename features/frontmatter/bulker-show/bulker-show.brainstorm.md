---
feature: bulker-show
infix: BULKER_SHOW
---
# Brainstorm: `rbc bulker show` gives the YAML bulk of an epic and writes nothing

Participants: bsman (autonomous)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Décision (autonome):** for review.

Source: `features/frontmatter/bulker-show/bulker-show.story.md` (ACTIVE), epic `features/frontmatter/frontmatter.epic.md`, code `go/internal/bulker`, `go/cmd/rbc`.

The contract is settled by the story and is not discussed here. "Observed" below means replayed on a scratch project, with the committed executable or a throwaway `show` built on the existing functions. Nothing was run on Windows.

---

## Acceptance Criteria challenge

Verdict per AC of the story:

- AC-BULKER_SHOW-1: testable, sufficient. The byte equality holds when at least one question enters the bulk; with none, `--yaml` writes no file and AC-BULKER_SHOW-2 applies.
- AC-BULKER_SHOW-2: testable, sufficient. The header holds only the keys that have a value (edge case 4).
- AC-BULKER_SHOW-3: testable. Silent on the epic's own document (edge case 1), and false today for a document in a subfolder that cannot be opened (Gap-BULKER_SHOW-1).
- AC-BULKER_SHOW-4: testable, sufficient.
- AC-BULKER_SHOW-5: testable. "Toute option" also covers `-h`, `--version` and `-V`. Today `--help` and `--version` win over any subcommand and exit 0 (`bulker resolve --help`), so `show` needs its own refusal. Silent on a stdout that fails (OQ-BULKER_SHOW-2).
- AC-BULKER_SHOW-6: testable. Its first case has a twin, the question that is not UTF-8 (edge case 2).
- AC-BULKER_SHOW-7: half delivery checklist. "Les autres formes se comportent comme avant" has one exception, a target written `show` (edge case 3).

Business edge cases the AC miss, proposed to storyman:

1. Proposed to storyman: Given an epic whose own document has a malformed questions section, When `show` runs, Then the header keeps `epic`, `infix`, `title`, `featureStatement` and `context`, and only that document's questions are missing; Given an epic document that cannot be opened at all, Then the header holds `rbc` alone. In both cases the document is in `unparsable`, the other documents' questions are in the bulk and the code is 0. (Observed; `context` read in the code.)
2. Proposed to storyman: Given a question with a key whose text is not UTF-8, When `show` runs, Then it is absent from the bulk and stays in `pending` with its key and its current warning. (Observed.)
3. Proposed to storyman: Given an epic folder named `show` in the working directory, When it is the target, Then `rbc bulker show show` shows it and `rbc bulker ./show --yaml` gathers it, while `rbc bulker show --yaml`, a gathering until now, is refused with code 1 and writes nothing.
4. Proposed to storyman: Given a feature folder with no epic, When `show` runs, Then the header holds `rbc` and the `infix` of its story; Given a folder with no Compound document, Then stdout is `rbc` then `questions: []`, code 0. (Observed.)
5. Proposed to storyman: Given a target written `<epic>.bulk.yaml` or `<epic>.bulk.md`, When that file is absent from disk, Then the code is 1 with `target not found`; When it is there but unreadable, Then `show` answers as for the epic folder. (Observed.)
6. Proposed to storyman: Given sources in CRLF, When `show` runs, on Windows included, Then stdout holds LF only. (Observed on macOS; the Go code writes the same bytes on every platform.)

---

## 1. Product Role

**Décision (autonome):** `show` is a read-only view of the pending questions, computed from the sources at each call. It is not a cache, not a third form of the bulk, and not the way answers come back: the client writes the `Answer:` line of the source document.

**Rationale:** the sources are the truth and the bulk is disposable; a view with no file cannot go stale.

---

## 2. Target Audience

**Décision (autonome):** one consumer, a program outside Claude Code that runs `rbc` on each epic of several projects. No agent calls it, and a human reads the Markdown form.

**Rationale:** it explains the absence of options and of a prose report.

---

## 3. Core Problem

**Problème:** reading the questions of an epic leaves a file in its project, and an epic without a pending question gives no bulk, so the client cannot tell "nothing to answer" from "no answer from the tool".

**Décision (autonome):** `show` always gives a bulk when it exits 0, `questions: []` included.

**Rationale:** the client then has one path to parse and the exit code to trust.

---

## 4. Unique Value Proposition

**Options considérées:**

- `show`: one call, no file.
- `--yaml`, then read and delete the file: it writes in a project the client does not own, and rewrites the Markdown form when it is on disk.
- The client parses the documents itself: the entry grammar written twice.

**Décision (autonome):** `show`.

**Rationale:** the only one that keeps a single grammar and leaves the project untouched.

---

## 5. Functional Scope

**Décision (autonome):**

- In: the subcommand, its usage text and the documentation named by the story.
- Out: any option, any reading of a bulk on disk, any change to the scan or to the report of the other commands.
- Out: the audit journal of the hooks. It reads `rbc bulker show <epic>` as a gathering of a target named `show`, as it already misreads `convert`. It only sees commands run inside a Claude Code session, where nothing calls `show`.

**Rationale:** the client waits for this command alone.

---

## 6. Core Features

### Feature: The bulk on stdout

**Capability:** the YAML 0.2 bulk of the epic, from the sources alone, with the version of the executable in `rbc`.

**Acceptance Criteria:** AC-BULKER_SHOW-1, AC-BULKER_SHOW-2, AC-BULKER_SHOW-4, AC-BULKER_SHOW-6 (from the story)
- Proposed to storyman: edge cases 1, 2, 4 and 6

**Test Approach:** byte comparison with the file of `--yaml` on the same epic; the project tree compared before and after, with no bulk, one form, both forms, a corrupt form; the built executable for the cases AC-BULKER_SHOW-7 names.

---

### Feature: The report on stderr

**Capability:** the report `--yaml --json` gives when it has nothing to write, with the pending questions, the unreadable documents and the warnings.

**Décision (autonome):** `bulk` and `bulkYaml` are both present, each with its path and `action: "none"`, whatever is on disk; `phase` stays `refresh`.

**Rationale:** `none` is already what a `--yaml` run reports when it writes nothing (observed on an epic with no question); `written`, which `--dry-run` reports, would be false here, and a value that followed the disk would break AC-BULKER_SHOW-6.

**Acceptance Criteria:** AC-BULKER_SHOW-1, AC-BULKER_SHOW-3, AC-BULKER_SHOW-6 (from the story)
- Proposed to storyman: edge cases 1 and 2

**Test Approach:** automated tests on the JSON, keys and types included.

---

### Feature: The refusals

**Capability:** an empty stdout, the cause on the first line of stderr, the code of a gathering.

**Acceptance Criteria:** AC-BULKER_SHOW-5 (from the story)
- Proposed to storyman: edge cases 3 and 5

**Test Approach:** one automated test per refusal, each option of `bulker` tried before and after `show`.

---

## 7. Critical Edge Cases

**Décision (autonome):** the six cases proposed above. All but the third are the behaviour `show` gets by reusing the gathering; the third is the cost of the name, the same one `resolve` and `convert` already have.

**Rationale:** they go into the AC so that tests hold them, since the client depends on them.

---

## 8. Non-Functional Constraints

**Décision (autonome):**

- Several `show` can run at once, on the same epic too: no file is written, not even a temporary one.
- `unparsable[].path` is absolute, with the separators of the platform; `pending[].source` and `source` in the bulk are relative to the epic folder, with forward slashes. Both stay as they are.
- `pending` can hold more questions than the bulk: the ones without a key and the ones that are not UTF-8. The client counts on `questions` for what it can answer.

**Rationale:** these are facts of the current report that the contract does not spell out and that the README has to.

---

## 9. External Dependencies

**Décision (autonome):** none added. The client depends on the version of the plugin it runs: an executable without `show` answers `bulker takes exactly one target, got 2`, code 1, stdout empty, nothing written (observed on the committed one).

**Rationale:** a client launched before the update fails cleanly, with no version check to write.

---

## 10. Major Risks

- A client that reads stdout to its end before touching stderr can block: the report grows with the number of questions, and a full stderr pipe stops `rbc` before it exits.
- A failing stdout goes unnoticed: every command ignores the write error today and exits 0 (observed). See OQ-BULKER_SHOW-2.
- A false `questions: []`: an existing folder that is not an epic (edge case 4), or a subfolder that cannot be opened (Gap-BULKER_SHOW-1).

**Décision (autonome):** the bulk is written before the report, so that a failure of stdout can still be told on stderr; the README tells the client to read both streams at the same time, and to read `unparsable` before trusting an empty bulk.

**Rationale:** two sentences of documentation cover what the code cannot prevent.

---

## 11. Boundaries

```likec4
specification {
  element package
  element external
  tag modified
}
model {
  cmdRbc = package 'cmd/rbc' {
    #modified
  }
  bulker = package 'internal/bulker'
  clientTool = external 'client externe'
  clientTool -> cmdRbc 'CLI'
  cmdRbc -> bulker 'library'
}
```

- CLI API of package `cmd/rbc`, subcommand `bulker` — modified

Client code: the external client.

```
rbc bulker show <target>                      new
rbc bulker <target> | resolve | convert       unchanged
```

**Décision (autonome):** `show` stays internal code of `internal/bulker`, behind `bulker.Command`; no function joins `Gather`, `Resolve` and `Convert` among the exported ones.

**Rationale:** `cmd/rbc` calls only `Command`, and its `main.go` does not change.

---

## Open Questions & Gaps

## Questions reportées

- Gap-BULKER_SHOW-1 — Questions in a subfolder that cannot be opened vanish without a word in the report: keep this limit, or report the folder? → story
- OQ-BULKER_SHOW-2 — When stdout fails while the bulk is written (a full disk), does `show` exit 4 with the cause, or 0 like the other commands today? → story

---

## Next Steps

- `rbc:storyman update features/frontmatter/bulker-show with brainstorm`: the six edge cases, the exception in AC-BULKER_SHOW-7, the two entries above.
- Documentation updates to add to the story: `rb-compound.archi.md`, `go/go.archi.md` and `go/cmd/rbc/rbc.archi.md` list the `rbc bulker` invocations; the README of bulker takes the facts of axes 8 and 10.
- `rbc:epicman`: the epic has no line for this story, and its CLI block does not list `show`.
- After delivery: update the plugin the client runs.

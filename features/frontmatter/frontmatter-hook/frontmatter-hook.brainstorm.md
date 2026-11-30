---
lastUpdate: '2026-11-28'
infix: FRONTHOOK
---
# Brainstorm : Le hook SessionStart réécrit en Go

**Participants :** bsman (autonomous)
**Story :** features/frontmatter/frontmatter-hook/frontmatter-hook.story.md

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Décision (autonome):** for review.

---

## Acceptance Criteria challenge

Verdict per AC of the story.

- AC-FRONTHOOK-1 : testable, with a precision. « le contexte de session est celui que produisait la version Node » is checked by comparing the parsed JSON of both outputs, not the bytes (Go escapes `<`, `>`, `&` as `<` by default, Node does not). Business language, but the comparison rule is missing. Sufficient for the launch; the Windows entry is not covered (see Gap-FRONTHOOK-2).
- AC-FRONTHOOK-2 : testable. The count of 10000 « caractères » is ambiguous for accents and emoji (Node counts UTF-16 units). Sufficient otherwise.
- AC-FRONTHOOK-3 : testable but dense: five conditions and two texts in one criterion. It does not name the source of the licence number (the plugin option), nor the four refusal reasons, nor the « interactive » rule (SDK entry point, `CI`). Sufficient only if the Node tests are carried over as cases.
- AC-FRONTHOOK-4 : testable, the richest criterion. It misses the cases below.
- AC-FRONTHOOK-5 : testable by search. « aucune documentation ne les cite » collides with documents that are history by design (designs `session-hook` and `license-key`, delivered stories, brainstorms); see OQ-FRONTHOOK-5.

Business edge cases proposed to storyman, in Given/When/Then:

- Proposed to storyman (AC-FRONTHOOK-3) : Given a licence number typed in lowercase, with spaces or a Unicode dash (en dash, non-breaking space, BOM), When the reminder is decided, Then it is read like the Node version: normalised, valid, no reminder. Go `unicode.IsSpace` and JavaScript `\s` do not cover the same characters.
- Proposed to storyman (AC-FRONTHOOK-3) : Given a refused licence, When the draw succeeds, Then the text names the reason among the four (prefix, length, character, check), one case per reason.
- Proposed to storyman (AC-FRONTHOOK-3) : Given a start by `startup` in a non-interactive session (SDK entry point, `CI` set to anything but `0` or `false`), When the draw would succeed, Then no reminder.
- Proposed to storyman (AC-FRONTHOOK-4) : Given the hook launched by hand in a terminal with no piped stdin, When it runs, Then it does not wait for input and prints the context.
- Proposed to storyman (AC-FRONTHOOK-4) : Given a `SKILL.md` that starts with a BOM or whose first line is `--- ` with a trailing space, When the header is removed, Then the behaviour is the one of the Node version (header kept, not removed), written as a case so that the port does not silently « fix » it.
- Proposed to storyman (AC-FRONTHOOK-1) : Given a Windows PC with no Node and no shell on the path, When Claude Code starts a session, Then the context is loaded and the output carries accents and no BOM, with a LF line end.
- Proposed to storyman (AC-FRONTHOOK-1) : Given the committed binaries older than the Go sources, When the story is submitted, Then `go run ./cmd/build check` fails (exit 3) and the story is not submitted.
- Proposed to storyman (AC-FRONTHOOK-4) : Given `CLAUDE_PLUGIN_ROOT` set and different from the executable's place, When the context is built, Then `${CLAUDE_PLUGIN_ROOT}` is replaced by the variable, and the file is read under that root.

---

## 1. Product Role

**Problem:** the plugin must start a session on machines with no Node.

**Decision (autonomous):** the hook is a subcommand `hook` of the existing executable: first living handler of the Go foundation. It is not a new tool, not an extension point, not a place for new behaviour.

**Rationale:** the story states « le comportement ne change pas, seul le langage change ».

---

## 2. Target Audience

**Decision (autonomous):** developers using the plugin on Windows (x64, ARM), macOS and Linux with no Node; Nicolas as maintainer. No end-user persona beyond them: the hook is invisible except for the free-version reminder.

**Rationale:** the epic names Windows developer PCs as the blocker.

---

## 3. Core Problem

**Problem:** `hooks.json` runs `node`; without Node, every session starts with a failing hook and no `compound-routine` in context, so the routine silently stops working.

**Decision (autonomous):** the problem is the runtime dependency, not the hook's logic.

**Rationale:** a pure port keeps the risk of regression to the translation, not to a redesign.

---

## 4. Unique Value Proposition

**Options considered:**
- Keep Node and require it: zero work, rejected by the epic.
- Rewrite the hook as a shell or PowerShell script: no binary to rebuild, but two scripts to keep and the same logic twice.
- Subcommand of the Go executable: one source, one test suite, already built and launched on every OS.

**Decision (autonomous):** the Go subcommand.

**Rationale:** the foundation exists and the launch problem is solved there.

---

## 5. Functional Scope

In:
- the context (header line, body of `SKILL.md` without its header, `${CLAUDE_PLUGIN_ROOT}` replaced, cap of 10000 characters);
- the JSON output `hookSpecificOutput` and `systemMessage`;
- the licence reading and the 1-in-40 reminder, a port of `license.mjs`;
- the exit code 1 and the message on stderr;
- the removal of `session-start.mjs`, `license.mjs`, their Node tests and their citations in the living documents.

Out:
- any use of `go/internal/frontmatter` (OQ-FRONTHOOK-1 in the story, signed lgtm);
- any new behaviour: other hooks, other events, a log, a config file;
- `bulker`, which stays on Node until `frontmatter-bulker`.

**Decision (autonomous):** scope as above.

**Rationale:** the story's own list.

---

## 6. Core Features

### Feature: Launch without Node

**Capability:** `hooks.json` starts `go/bin/rb-compound hook` in exec form for `startup|clear|compact`.

**Acceptance Criteria:** AC-FRONTHOOK-1 (from the story), verdict above.
- Proposed to storyman: Given a Windows PC with no Node, When a session starts, Then the context is loaded (see the AC challenge).

**Test Approach:** Go unit test of the subcommand with in-memory stdin and stdout; one run of the committed binary on macOS, checked against a Node output captured before deletion; Windows is not tested here (epic: only macOS is tested), the risk is carried by Gap-FRONTHOOK-2.

---

### Feature: Session context

**Capability:** header line plus body of `compound-routine`, root replaced, cap enforced.

**Acceptance Criteria:** AC-FRONTHOOK-2, AC-FRONTHOOK-4.
- Proposed to storyman: Given a `SKILL.md` with CRLF line ends, When the context is built, Then it equals the LF one (already in AC-4, keep it as a test).

**Test Approach:** unit tests on a temp plugin directory: header closed, never closed, absent, CRLF, spaces and accents in the path, 10000 and 10001 characters; the real `SKILL.md` is read in an integration test and must stay under the cap.

---

### Feature: Licence reminder

**Capability:** state of the licence number (absent, refused with a reason, valid) and the reminder drawn at 1 in 40.

**Acceptance Criteria:** AC-FRONTHOOK-3, AC-FRONTHOOK-4.
- Proposed to storyman: the three licence edge cases above.

**Test Approach:** table-driven unit tests ported from the Node tests before they are deleted, with the draw injected (a function, never the global random source). The check character is verified against known valid and refused numbers.

---

### Feature: Failure behaviour

**Capability:** unreadable or unclosed `SKILL.md`, context too long: message on stderr, exit 1, nothing on stdout; the reminder never fails the context.

**Acceptance Criteria:** AC-FRONTHOOK-4.

**Test Approach:** unit tests on exit code, stderr text naming the file, empty stdout.

---

### Feature: Node removal

**Capability:** the two scripts, their tests and their mentions leave the repository.

**Acceptance Criteria:** AC-FRONTHOOK-5, with OQ-FRONTHOOK-5.

**Test Approach:** a search over the repository at submit; no automated test.

---

## 7. Critical Edge Cases

Listed in the AC challenge. The ones that change the code the most: the licence normalisation (Unicode classes), the character count of the cap, the JSON escaping, the missing stdin.

**Decision (autonomous):** each becomes a test case of the port; none is a new feature.

**Rationale:** parity with the Node version is the acceptance bar.

---

## 8. Non-Functional Constraints

- Performance: the hook has a 10 s timeout; two processes start (launcher, then target). Far below the limit.
- Security: the hook reads one file under the plugin root and `CLAUDE_PLUGIN_ROOT`; it writes nothing, runs no command. The licence number is never printed, only the refusal reason.
- Compliance: the free-version reminder wording is business text; copied byte for byte.
- Portability: no shell, no Node; paths with spaces and accents; output in UTF-8 without BOM.

**Decision (autonomous):** nothing beyond the Node version's constraints.

**Rationale:** same behaviour.

---

## 9. External Dependencies

- `frontmatter-go` (landed): executable, launchers, binaries per OS, `build check`.
- Claude Code: the `SessionStart` hook contract (stdin JSON with `source`, stdout JSON), `${CLAUDE_PLUGIN_ROOT}` in `hooks.json`.
- Plugin option `license number` exposed as `CLAUDE_PLUGIN_OPTION_LICENSE_NUMBER`.
- No Go third-party library: standard library only.

**Decision (autonomous):** standard library only.

**Rationale:** the logic is string work and JSON.

---

## 10. Major Risks

- Windows resolution of the command in `hooks.json` (Gap-FRONTHOOK-2), untestable here.
- Binaries not rebuilt after a change of the sources: the hook runs the old logic. Mitigation: `build check` at submit, already in the epic.
- Silent loss of context: if the launcher or binary is missing the hook fails and the session starts without the routine. Accepted: same as a missing Node today; the error reaches the user through Claude Code.
- Drift between the Node tests deleted and the Go tests written: carry the cases over before deleting.

**Decision (autonomous):** the risks are carried by the Gap and the test approach above.

**Rationale:** no further mitigation is proportionate.

---

## 11. Boundaries

Zoom: the packages of module `go`, and the hook configuration.

```
  Arrow = depends on, from client code to the API it uses.

  hooks/hooks.json ──CLI──→ executable `rb-compound`    [modified]
                            │ subcommand `hook`         [new]
                            │
                            │ library
                            ↓
                       package `hook` in module `go`    [new]
                            │
                            │ library
                            ↓
                       package `cli` in module `go`
                       (Command, Stdio)
```

Existing names, read in `go/internal/cli/cli.go` and `go/cmd/rb-compound/main.go`: `cli.Command` (`Name`, `Run`), `cli.Stdio` (`In`, `Out`, `Err`), `cli.Dispatch`; `main.go` registers `versionCommand` and `frontmatterCommand`. New: the command `hook` registered next to them, and package `hook`. Dependencies go one way: `main` to `hook` to `cli` is not needed, `hook` only reads from `Stdio` values the command gives it, and the command is the only client.

### CLI API of module `go`, subcommand `hook` — new

Client code: `hooks/hooks.json`.

- Invocation: `${CLAUDE_PLUGIN_ROOT}/go/bin/rb-compound hook` (Windows entry: Gap-FRONTHOOK-2); stdin the hook JSON; no argument.
- stdout: one JSON line `hookSpecificOutput` plus `systemMessage` when drawn.
- Exit codes: 0, 1 with the message on stderr and nothing on stdout.

### library API of package `hook` in module `go` — new

Client code: the subcommand `hook` in `go/cmd/rb-compound`.

```ts
type SessionOutput, LicenseState

interface SessionHook {
  /** builds the context; fails when SKILL.md is unreadable, unclosed or too long */
  context(pluginRoot): string;
  /** the reminder text, or none; never fails */
  reminder(stdin, env, draw): string | none;
}
```

Direction: `hooks.json` to the executable to package `hook`. Nothing depends on the hook. The `draw` function is a parameter so that the 1-in-40 chance is testable.

**Decision (autonomous):** one package `hook` holds context and reminder; the licence logic is not exposed as its own API (OQ-FRONTHOOK-3).

**Rationale:** the story names `internal/hook` as the only new package.

---

## Open Questions & Gaps

---

## Next Steps

- `rb-compound:storyman update frontmatter-hook avec brainstorm` : fold the proposed edge cases into the AC (licence normalisation, refusal reasons, non-interactive start, stdin without pipe, BOM header, committed binaries out of date), the comparison rule of AC-FRONTHOOK-1, and the scope of AC-FRONTHOOK-5.
- Capture a Node output of the hook and carry the Node test cases over before deleting them (tddman).
- `rb-compound:designman frontmatter-hook` once Gap-FRONTHOOK-2 has an answer or a Windows check is planned.

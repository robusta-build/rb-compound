---
lastUpdate: '2026-11-28'
feature: frontmatter-go
infix: GOFOUNDATION
---
# Brainstorm : La fondation Go du plugin

**Participants :** bsman (autonomous)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Decision (autonomous):** for review.

---

## Acceptance Criteria challenge

Verdict per AC of `frontmatter-go.story.md`.

- AC-GOFOUNDATION-1 : testable (five files exist, each of the right format for its OS and architecture). Sufficient only if "autonome" is read as statically linked, no cgo. In business language, apart from "autonome". Verdict: keep, storyman may add "sans cgo".
- AC-GOFOUNDATION-2 : testable by a fresh clone on a machine with no Go, Node or Python. Gap: "un autre poste" is never run here (only macOS), so the check is a fresh clone on the same Mac with `go`, `node` and `python` removed from the `PATH`. Verdict: keep, name that substitute in the story.
- AC-GOFOUNDATION-3 : testable on macOS only. Four platforms stay unexecuted, which is accepted by the story. The "choice by OS" half is testable on all five as a pure selection (OS + architecture in, file path out) without running the file. Verdict: split in two, selection tested for five platforms, execution on macOS only.
- AC-GOFOUNDATION-4 : testable. The Mac of the author is Intel (`darwin/amd64`), so the macOS ARM binary is built but not run. Verdict: say "macOS Intel" or "the platform of the machine" instead of "macOS".
- AC-GOFOUNDATION-5 : testable, but "when we check the repo" has no actor: by hand, at submit, at commit? Verdict: keep the behaviour, fix the moment (see OQ-GOFOUNDATION-3).
- AC-GOFOUNDATION-6 : not one AC but four scenarios in one sentence, hard to mark pass or fail. Verdict: split in four ACs.

Business edge cases proposed to storyman:

- Proposed to storyman: Given a plugin installed by a copy that drops the executable permission (Linux or macOS), When a hook launches the program, Then the failure names the file and the missing permission, and the session starts.
- Proposed to storyman: Given the sources changed and the binaries rebuilt but not committed, When the check runs, Then the gap is reported as for stale binaries (the fingerprint is read from the committed files, not the working tree).
- Proposed to storyman: Given two developers rebuilding the same sources on two machines, When both commit the binaries, Then the binaries are byte-identical or the check does not depend on their bytes (otherwise every rebuild is a merge conflict on five binary files).
- Proposed to storyman: Given a corporate Windows PC that blocks unsigned executables, When the hook launches the program, Then the session starts, one non-blocking notice names the block, and no skill silently loses its program.
- Proposed to storyman: Given the plugin is updated while a session is running, When the program file is replaced, Then the running session is not broken (Windows locks a running `.exe`).
- Proposed to storyman: Given an ARM Windows PC running x64 emulation, When the OS reports `amd64`, Then the program of the reported architecture is chosen and runs.

---

## 1. Product Role

**Problem:** the plugin needs programs (hook, bulker, frontmatter) on machines with no Node or Python.

**Decision (autonomous):** the story is plumbing: a Go module, a build, a launch rule, one smoke subcommand. It is not the parser, not the hook port, not bulker, no business logic.

**Rationale:** the story says so itself, and it keeps the B2 batch small and unblocking.

---

## 2. Target Audience

**Problem:** who suffers today.

**Decision (autonomous):** Nicolas (author, rebuilds), his developers on Windows without Node (consumers of a `git pull`), and the downstream stories of the epic (clients of the foundation). End users never see it except through a hook that must not fail loudly.

**Rationale:** consumers are not maintainers: they never compile, so every cost lands on the maintainer.

---

## 3. Core Problem

**Problem:** hook and bulker need Node 20.11+; developers do not have it, so the plugin degrades silently on their machines.

**Options considered:**
- Option A: Go, one static binary per platform, committed — no runtime, but binaries in git.
- Option B: Node single-executable or Bun compile — keeps TypeScript, but the epic has already chosen Go.
- Option C: download the binary at first launch — small repo, but needs network and breaks AC-GOFOUNDATION-2.

**Decision (autonomous):** option A, as the epic decided.

**Rationale:** only A satisfies "git pull suffices"; the cost is repo weight (OQ-GOFOUNDATION-1).

---

## 4. Unique Value Proposition

**Decision (autonomous):** one plugin directory that works after a pull on any of five platforms, with no installation step.

**Rationale:** zero-install is the only property the alternatives (npm, pip, download) cannot give.

---

## 5. Functional Scope

In:
- Go module and its layout.
- Build command for five platforms from macOS.
- Fingerprint check (sources versus committed binaries).
- Launch choice by OS and architecture, without a shell.
- One smoke subcommand, exit code 0.
- Documentation updates listed in the story.

Out:
- Parser, migration, hook port, bulker port.
- Signing and notarisation of binaries.
- CI that builds on release.
- Running on four of the five platforms.

**Decision (autonomous):** as listed.

**Rationale:** signing and CI are real needs but each is a decision of its own, not a precondition of the proof chain.

---

## 6. Core Features

### Feature: Cross build

**Capability:** one command builds the five executables from one source, static, no cgo, stripped, with reproducible flags.

**Acceptance Criteria:** AC-GOFOUNDATION-1 (sufficient once "no cgo" is named)

**Test Approach:** run the build, check the five files by their header (`file`), check that two builds give identical bytes.

---

### Feature: Source fingerprint check

**Capability:** a build writes a hash of the sources next to the binaries; a check command recomputes it and fails on a difference.

**Acceptance Criteria:** AC-GOFOUNDATION-5
- Proposed to storyman: Given binaries rebuilt but not committed, When the check runs, Then the gap is reported (see edge cases above).

**Test Approach:** automated test: modify a source file without building, expect failure; build, expect success.

---

### Feature: Launch by OS and architecture

**Capability:** the hook and the skills reach the right executable of the five, without a shell, from the plugin folder.

**Acceptance Criteria:** AC-GOFOUNDATION-3, AC-GOFOUNDATION-6 (to split)
- Proposed to storyman: Given a platform with no executable, When the launch runs, Then the message names OS and architecture and the session starts.

**Test Approach:** selection logic tested for the five platform names as a table; real execution on the host platform; path with spaces and accents tested on the host.

---

### Feature: Smoke subcommand

**Capability:** a subcommand of the single executable, run through the exact path of a hook, answers success and exits 0.

**Acceptance Criteria:** AC-GOFOUNDATION-4

**Test Approach:** integration test that runs the command as `hooks.json` declares it, on the host platform.

---

## 7. Critical Edge Cases

Listed in the Acceptance Criteria challenge above: lost executable permission, uncommitted rebuild, non-reproducible bytes, blocked unsigned `.exe`, locked `.exe` during an update, x64 emulation on Windows ARM.

**Decision (autonomous):** the first three are handled by the foundation (message, fingerprint on sources, reproducible flags). The blocked `.exe` and the locked `.exe` are documented and not solved here.

**Rationale:** the foundation controls its build and its messages, not the corporate policy of a machine.

---

## 8. Non-Functional Constraints

- Security: binaries in git are opaque to review. The fingerprint and reproducible builds let anyone rebuild and compare. No signing now.
- Cost: repo weight. Five stripped Go binaries weigh several MB each; each rebuild commit adds all five.
- Performance: a hook runs on every session start with a 10 s timeout; a Go binary starts in milliseconds, better than `node`.
- Compliance: the licence hook (`hooks/license.mjs`) is ported by `frontmatter-hook`, not here.

**Decision (autonomous):** rebuild and commit binaries only when the sources change, never on a cosmetic commit; strip symbols (`-s -w`, `-trimpath`).

**Rationale:** it bounds the history growth without any tool beyond the build command.

---

## 9. External Dependencies

- Go toolchain: present on the author machine (`go1.23.2 darwin/amd64`), needed only by the maintainer.
- The hooks mechanism of Claude Code: `hooks.json` currently runs `"command": "node"` with `args`, no shell. Whether a hook can choose a command by OS or expand an OS and architecture variable in `args` is not known here (Dep 2 of the story, for designman, from the hooks documentation).
- Go standard library only for this story; the YAML library arrives with `frontmatter-parser`.

**Decision (autonomous):** no third-party Go dependency in this story.

**Rationale:** nothing here needs one, and the foundation stays trivially auditable.

---

## 10. Major Risks

- Launch mechanism: if Claude Code offers neither an OS-specific command nor a variable for OS and architecture, a no-shell launch of the right file is impossible without a launcher. Mitigation: designman verifies first; fallback is a small launcher per OS that the hook can name. Biggest risk of the story.
- Repo weight growth (OQ-GOFOUNDATION-1).
- Windows policy blocking unsigned executables (OQ-GOFOUNDATION-2).
- Four platforms never executed: a bug on Windows ARM appears first on a user machine. Accepted by the story; the pure selection test narrows it.
- Intel host: the macOS ARM binary cannot be run on the author machine, so "macOS" in AC-4 means Intel here.

**Decision (autonomous):** accept the unexecuted platforms for this story; the first Windows run is the migration on the work PC, which doubles as the real test.

**Rationale:** the epic already states that only macOS is tested here.

---

## 11. Boundaries

The story draws one CLI block. The brainstorm adds the two seams around it: the launch rule and the build and check commands, all at sketch zoom. No Go code exists yet (no `go.mod`); `hooks/hooks.json` and `hooks/session-start.mjs` exist and are replaced by later stories.

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: the packages of the plugin.

  hooks.json (SessionStart)        skills *-method
  [modified: frontmatter-go]       [modified: later stories]
         │                              │
         │ CLI                          │ CLI
         ↓                              ↓
  executable `rb-compound` (Go), one per platform  [new]
         ↑
         │ CLI (build, check; maintainer only)
  build tooling [new]
```

### CLI API of the Go foundation executable — new

Client code: `hooks.json`, the `*-method` skills; later the subcommands `hook`, `bulker`, `frontmatter`.

- Invocation: `<executable> <subcommand> [args]`, launched from the plugin folder.
- Subcommands of this story: one smoke subcommand, name fixed by designman.
- Exit codes: 0 success; the rest fixed by designman on the model of `bulker`.
- Stdout: one line on success.

### CLI API of the build tooling — new

Client code: Nicolas, the maintainer, at submit time; nothing at runtime.

- `build`: produces the five executables and writes the source fingerprint next to them. Exit 0 on success.
- `check`: recomputes the fingerprint and compares it with the recorded one. Exit 0 equal, non-zero different.

### Launch rule — new

Not an API: a rule of `hooks.json` and the skills choosing the file by OS and architecture. Undrawable until Dep 2 is settled: see Gap-GOFOUNDATION-4.

Dependencies go one way: hooks and skills to the executable; the build tooling is not called by anything at runtime; nothing depends on an app.

---

## Open Questions & Gaps

### Gaps

### Open Questions

---

## Next Steps

- Run `rb-compound:storyman update frontmatter-go with brainstorm`: split AC-GOFOUNDATION-6 in four, add the proposed edge cases, say "macOS Intel" in AC-4, name the clean-clone substitute in AC-2.
- designman verifies Dep 2 in the hooks documentation before anything else (Gap-GOFOUNDATION-4).
- Nicolas arbitrates OQ-GOFOUNDATION-1 and OQ-GOFOUNDATION-2 before the design is submitted.

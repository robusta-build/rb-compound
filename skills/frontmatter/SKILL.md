---
name: frontmatter
description: "Migrates the bold markers of the Compound documents (`.epic`, `.story`, `.design`, `.brainstorm`, `.fix`) into their YAML frontmatter, and checks a project against the schema. Use when the user asks to migrate or check the frontmatter of a project, a feature or an epic. Runs the Go executable `rb-compound frontmatter`."
allowed-tools: Bash(${CLAUDE_PLUGIN_ROOT}/go/bin/rb-compound frontmatter *), PowerShell(& ${CLAUDE_PLUGIN_ROOT}/go/bin/rb-compound.exe frontmatter *)
---

The schema is `rb-compound:compound-routine`, `references/frontmatter.md`. No agent: you run the command yourself and read its report.

## Launch

The entry file is named directly, no script chooses the binary. `<args>` is `migrate <target> [--dry-run] [--json]` or `check <target> [--json]`.

- macOS and Linux, with the Bash tool:

```
"${CLAUDE_PLUGIN_ROOT}/go/bin/rb-compound" frontmatter <args>
```

- Windows, with the PowerShell tool:

```
& "${CLAUDE_PLUGIN_ROOT}/go/bin/rb-compound.exe" frontmatter <args>
```

`${CLAUDE_PLUGIN_ROOT}` unfilled: stop, naming the file you could not reach. Never search outside the plugin root.

## Usage

- `migrate <target>`: moves the bold markers of the header zone (the lines before the first `## `) into the frontmatter of each document under `<target>`. An existing frontmatter wins: a marker of the same value is removed, an absent key is added, a different value is a conflict and the file stays intact. A missing required key is not invented.
- `check <target>`: writes nothing, reports each finding as `<file>:<line>: <severity>: <reason> <key>`.
- `<target>` is a directory inside the Claude project (the nearest ancestor holding `CLAUDE.md` or `.claude`). Archives under `__done/` and `__future/` are included; `_done/`, `__chore/`, `node_modules/`, `dist/`, dot entries and symlinks are skipped.
- `--dry-run` (`migrate` only): writes nothing, lists the files a real run would write, exits as the real run.
- `--json`: one object on stdout. Read it rather than the prose.

Exit codes:

- 0: done; for `check`, no error finding (warnings included).
- 1: usage error.
- 2: no Claude project, or target outside it. Nothing was read.
- 3: `migrate`: a conflict, or an unreadable document (nothing written then). `check`: at least one error finding or an unreadable file.
- 4: a write failed. The report names the failed file and those already replaced; a second `migrate` finishes the job.

## Order

1. `git status` is clean on the target. The program never reads git: the diff is the way back.
2. `check <target>`: the state before.
3. `migrate <target> --dry-run`: read the conflicts and the unreadable documents.
4. `migrate <target>`.
5. `check <target>`: the state after. Errors left are the keys the documents never had.

Report the counts and each conflict to the user. Never resolve a conflict by editing a file yourself.

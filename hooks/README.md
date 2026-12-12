# hooks

**Last updated:** 2026-12-12

`hooks.json` runs `go/bin/rbc hook` on the events listed in the Hooks section of `docs/boss.md`. `permissions.template.json` is the permission model of the plugin. Claude Code reads permissions only from the settings files, so Nicolas copies the template into his settings by hand.

## Audit

`rbc hook --audit` is registered `async` on `UserPromptSubmit`, `PostToolUse`, `PostToolUseFailure` (`Bash|PowerShell`), `Notification` (`permission_prompt`) and on a second `Stop` entry; the harness `Stop` entry stays synchronous. Without `audit: true` in the `rbc.yaml` of the project, it returns at once with exit 0.

The synchronous `rbc hook` entries also trace the run, after their stdout is written:

- `Stop`: a `running` line, and a `decision` line when a guard blocks the end of turn.
- `SubagentStart`: an `agent` start line.
- `SubagentStop`: a `running` line, then an `agent` end line, or the `decision` line alone when a guard blocks.
- `PreToolUse` on `Agent|SendMessage`: records the launch, no line.
- `PreToolUse` on `SubagentHandback`: a `running` line, and a `decision` line when the report is refused.
- `PreToolUse` on `Bash|PowerShell`: records the start of a shell call, no line.
- `PostToolUse` and `PostToolUseFailure` on `Bash|PowerShell`: a `shell` or `test` line.

## Permissions

- Merge the `permissions.allow` and `permissions.deny` lists of `permissions.template.json` into `~/.claude/settings.json`.
- Run `rbc harness check permissions` from the project. Exit 0: conforming. Exit 1: one line per missing rule or extra allow, each naming its rule and, for an extra allow, its settings file.

The allow list covers read-only git commands and `git add` and `git commit`, for `Bash` and `PowerShell`. The deny list refuses a push to develop, main or master by name, a deletion of those branches, `--all` and `--mirror`, for `Bash` and `PowerShell`. No rule allows `git push`.

A prefix rule does not stop `git -C <dir> push`: the push guard of the hook does.

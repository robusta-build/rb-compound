# hooks

**Last updated:** 2026-12-12

`hooks.json` runs `go/bin/rbc hook` on the events listed in the Hooks section of `docs/boss.md`. `permissions.template.json` is the permission model of the plugin. Claude Code reads permissions only from the settings files, so Nicolas copies the template into his settings by hand.

## Audit

`rbc hook --audit` is registered `async` on `UserPromptSubmit`, `PostToolUse`, `Notification` (`permission_prompt`) and on a second `Stop` entry; the harness `Stop` entry stays synchronous. Without `audit: true` in the `rbc.yaml` of the project, it returns at once with exit 0.

## Permissions

- Merge the `permissions.allow` and `permissions.deny` lists of `permissions.template.json` into `~/.claude/settings.json`.
- Run `rbc harness check permissions` from the project. Exit 0: conforming. Exit 1: one line per missing rule or extra allow, each naming its rule and, for an extra allow, its settings file.

The allow list covers read-only git commands and `git add` and `git commit`, for `Bash` and `PowerShell`. The deny list refuses a push to develop, main or master by name, a deletion of those branches, `--all` and `--mirror`, for `Bash` and `PowerShell`. No rule allows `git push`.

A prefix rule does not stop `git -C <dir> push`: the push guard of the hook does.

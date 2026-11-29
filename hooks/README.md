# hooks

**Last updated:** 2026-11-29

`hooks.json` runs `go/bin/rb-compound hook` on the events listed in the Hook section of the root `README.md`. `permissions.template.json` is the permission model of the plugin. Claude Code reads permissions only from the settings files, so Nicolas copies the template into his settings by hand.

## Permissions

- Merge the `permissions.allow` and `permissions.deny` lists of `permissions.template.json` into `~/.claude/settings.json`.
- Run `rb-compound harness check permissions` from the project. Exit 0: conforming. Exit 1: one line per missing rule or extra allow, each naming its rule and, for an extra allow, its settings file.

The allow list covers read-only git commands and `git add` and `git commit`, for `Bash` and `PowerShell`. The deny list refuses a push to develop, main or master by name, a deletion of those branches, `--all` and `--mirror`, for `Bash` and `PowerShell`. No rule allows `git push`.

A prefix rule does not stop `git -C <dir> push`: the push guard of the hook does.

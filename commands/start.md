---
description: Load the purpose of this project and the Compound routine.
---

<!--
Package start — the command /rbc:start: the project's purpose and the Compound routine.

Design: bootstrap-skill
Requirements: R-BOOTSTRAP-05, R-BOOTSTRAP-81
Design: plugin-rollout
Requirements: R-PLUGINROLLOUT-01
Requirements: R-DROPNXT-21, R-DROPNXT-22, R-DROPNXT-23
-->

Load the context of this project without reading too much. Write nothing, and read no file outside this project and the rbc plugin.

1. Read, with the Read tool, one call per file, at the root of the working directory: `README.md` and `ubiquitous-language.md`. No `*.archi.md`, nothing in `features/`.
2. Load the skill `rbc:compound-routine` with the Skill tool, once, only when the context does not hold the line `rbc:compound-routine is loaded below; do not load it again with the Skill tool.`

Print, in this order:

- the purpose of the project, in at most 3 lines, drawn from the files read; none when both are absent;
- one line `<file>: absent` per missing file of step 1, never created.

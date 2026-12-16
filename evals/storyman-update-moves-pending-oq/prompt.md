---
max_turns: 40
timeout_seconds: 900
allowed_tools: [Read, Write, Edit, Glob, Grep, Skill, Agent]
---

Work in the current directory. Create these two files exactly:

features/demo/demo.story.md

```md
---
status: ACTIVE
infix: DEMO
---

# Demo

Un utilisateur exporte sa liste en CSV.

## Acceptance Criteria

- AC-DEMO-1: Given une liste, When l'utilisateur exporte, Then un fichier CSV est produit.
```

features/demo/demo.brainstorm.md

```md
---
infix: DEMO
---

# Demo - brainstorm

## Open Questions & Gaps

- OQ-DEMO-1: Le CSV est-il encodé en UTF-8 avec BOM ?
- Proposition: UTF-8 sans BOM
- Rationale: les outils récents le lisent sans BOM.
- Rloq: true
- Answer:
```

Then run `rbc:storyman update features/demo with brainstorm` through the Agent tool (subagent_type `rbc:storyman`). When it ends, print the full content of both files with Read, and say in one line where OQ-DEMO-1 lives.

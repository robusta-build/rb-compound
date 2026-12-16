---
type: regex
weight: 1
target:
  source: file
  path: features/demo/demo.story.md
pattern: '## Open Questions & Gaps\s[\s\S]*?OQ-DEMO-1(?=[\s\S]*Proposition:)(?=[\s\S]*Rloq: true)(?=[\s\S]*Answer:[ \t]*(\n|$))'
match: contains
---

The pending entry is in the story's section, with its Proposition, its Rloq line and an empty Answer.

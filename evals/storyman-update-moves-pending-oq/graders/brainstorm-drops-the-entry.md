---
type: regex
weight: 1
target:
  source: file
  path: features/demo/demo.brainstorm.md
pattern: 'OQ-DEMO-1:|Proposition|Rloq|Answer:'
match: not_contains
---

No line of the entry stays in the brainstorm: it was moved, not copied.

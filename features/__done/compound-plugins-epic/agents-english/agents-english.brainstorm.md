---
lastUpdate: '2026-11-19'
infix: AGENTSENGLISH
---
# Brainstorm : agents-english (plugin rb-compound entièrement en anglais)

**Participants :** bsman (autonomous)
**Source :** features/compound-plugins-epic/agents-english/agents-english.story.md

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Décision (autonome):** for review.

Facts read in `<checkout>` before deciding:

- French text remains in 22 files. Heavy: `storyman-method/SKILL.md` (276 lines), `epicman-method/SKILL.md` (112), `designman-method/SKILL.md` (115), `compound-routine/references/progress.md`, the two templates `story` and `epic`, `design.template.md` (partly). Light: `boss-method/SKILL.md` (19 hits), `prepare.md`, `brainstorm`, `bsman-method`, `deslop` (volontary), the descriptions of `storyman`, `epicman`, `designman`.
- The real corpus is not uniformly French. Stories and epics are French. Designs and brainstorms of the epic are English: `## Goal`, `## Boundaries`, `## 1. Product Role`, and the French marker `**Décision (autonome):**` (10 to 11 occurrences per brainstorm).
- Readers of French markers, beyond those the story lists: `compound-routine` (`nxt` reads the À faire section), `boss-method/prepare.md` (`- Arbitrage (<user>, <date>) :` bullet in fix entries, `**Owner :**`), the verb arguments `avec brainstorm` and `avec brainstorms` in `storyman update`, the placeholder `AAAA-MM-JJ` in Status lines. `bulker` matches `## Open Questions & Gaps` only (its spec fixtures carry `## Décisions`, which it ignores).
- Earlier sweeps exist: `features/compound-plugins-epic/<story>/tests/*.test.sh` for bootstrap-skill, boss-agent, compound-inventory, plugin-rollout, plugin-skeleton, role-skills-plan, role-skills-build, role-skills-wrap, rules-plugin-publish, session-hook, business-rules-out. The `<claude-config>/tests` folder is gone. Several sweeps assert French strings (rolebuild: Progress wording; plugin-rollout: the French glossary line; bootstrap: a diff that filters French words) and will fail after the translation.

---

## Acceptance Criteria challenge

- AC-AGENTSENGLISH-1 : testable by a static sweep (accented characters and French stop-words outside an allowlist). Insufficient as written: "toute consigne" is not greppable, the allowlist must be one named list (deslop examples, recognized markers). Verdict: keep, add the allowlist to the AC wording at design time.
- AC-AGENTSENGLISH-2 : the strongest AC, testable by fixtures (copies of real stories, epics, fix files) read by each reader. Insufficient: the list of recognized markers omits the `Arbitrage (<user>, <date>) :` bullet, `**Owner :**`, the `avec brainstorm` argument and the `À faire` section read by `nxt`. Verdict: keep, extend the list.
- AC-AGENTSENGLISH-3 : testable on a template, but it contradicts the corpus for designman: Nicolas's designs are English with English headers today (Gap-AGENTSENGLISH-3). Also silent on bsman, whose brainstorms are English with a French marker.
- AC-AGENTSENGLISH-4 : testable by a frontmatter diff before and after (name, model, effort, tools) and by greps for `permissionMode`, `rtk`, `Rooftop`, `rb-business-rules`. Sufficient.
- AC-AGENTSENGLISH-5 : testable, one live run. Sufficient for the French side; the English side of AC-3 has no live proof (OQ-AGENTSENGLISH-6).
- AC-AGENTSENGLISH-6 : testable by reading the glossary section and its word list. Sufficient. Note: the plugin-rollout sweep asserts the old French line and must be updated.
- AC-AGENTSENGLISH-7 : testable by fixtures. Sufficient; the mixed document case needs a precise rule (below).

Business edge cases proposed to storyman:

- Given a French epic whose feature directory holds only an English brainstorm and an English design, When storyman creates the story, Then the language is read from the epic, because brainstorms and designs are English by their own rules and do not count as evidence of the project language.
- Given a French story that reached SUBMITTED before the translation, When `storyman done` writes `**Status :** DONE (YYYY-MM-DD, commit …, branche)` from the English skill, Then the word after the date (`sur <branche>` today) follows the document language and the Status token stays the same.
- Given a French fix file with a filled `- Arbitrage (<user>, <date>) :` bullet, When `boss prepare` reads it after the translation, Then the entry is still seen as arbitrated; an English fix file written by an English project uses the same bullet, because the fix format of fixman does not change.
- Given a French epic with `Batch Bn` in À faire and one English-language story line, When boss reads the batch, Then the line is read by its link or its "story à écrire" marker regardless of its prose language.
- Given a French project where Nicolas types `storyman update feat avec brainstorm`, When the English skill documents `with brainstorm` as the primary form, Then the French form keeps working (OQ-AGENTSENGLISH-5).
- Given a document that mixes both series (a French story with an `## Boundaries` header, a reopened story with an English `Decisions` line), When storyman updates it, Then it adds sections in the language of the section it extends and never rewrites an existing header.

---

## 1. Product Role

**Problème:** the plugin becomes public in B8 and half of its role skills are French.

**Décision (autonome):** this story is a translation plus a language rule for generated documents. It is not a localisation framework, not a setting, not a converter of existing documents.

**Rationale:** the story already bans any setting and any edit of user files; the smallest thing that satisfies the audience is English instructions and two header series.

---

## 2. Target Audience

**Problème:** two audiences read the same files: a developer who does not read French, and Nicolas, whose corpus is French.

**Décision (autonome):** the English-speaking developer is the reader of the instructions; Nicolas is the reader of the generated documents. A French-speaking team is a third audience served by the same rule (French headers in a French project).

**Rationale:** instructions are read once at install and adapted; documents are read daily.

---

## 3. Core Problem

**Problème:** translating a template changes the headers that readers match. The risk is a silent break of boss, nxt, storyman, doneman or an external tool, not the translation itself.

**Décision (autonome):** treat the recognized markers as an API: one list, English and French series side by side, read by every reader, tested by fixtures.

**Rationale:** the story's own risk paragraph is about readers; a single list makes the compatibility checkable.

---

## 4. Unique Value Proposition

**Décision (autonome):** after B8 a developer installs one plugin and reads everything in English, while the plugin still produces and understands French documents. Few tools of this kind follow the project language without a setting.

**Rationale:** it removes the reason a French-only plugin would be unreadable, without a configuration step.

---

## 5. Functional Scope

In:

- English text for all instructions: 13 agent descriptions, role skills, shared skills, references, templates, commands, the bootstrap skill, README and archi file where French.
- Header series: templates written in the project language, readers accept both.
- A project-language rule (documents of the feature or epic, then README, then the request).
- Glossary §Writing in French and README language line.

Out:

- Converting any existing document, a language setting, new agent or skill names, translating `deslop` French examples, translating the markers listed as recognized, translating bundled third-party files (`masala-parser`), translating `bulker` code.
- Windows and Linux checks (hand-offs).

**Décision (autonome):** the scope above, with the one addition that `bulker.mjs` keeps its code and messages untouched unless a French sentence is found in its output.

**Rationale:** deterministic code has its own tests and is not an instruction.

---

## 6. Core Features

### Feature: English instructions

**Capability:** every instruction file of the plugin reads in English; behaviour is unchanged.

**Acceptance Criteria:** AC-AGENTSENGLISH-1, AC-AGENTSENGLISH-4 (verdict above)
- Proposed to storyman: Given the translated storyman skill, When it is diffed in structure against the French one (section list, numbered steps, verbs), Then no step, verb or file reference is lost.

**Test Approach:** static sweep (accent and stop-word grep against an allowlist; frontmatter diff; greps for the banned words). Zero quota.

---

### Feature: two header series

**Capability:** a template exists once per role skill; the language of a created document is chosen by the project-language rule; readers recognize both series.

**Acceptance Criteria:** AC-AGENTSENGLISH-2, AC-AGENTSENGLISH-3, AC-AGENTSENGLISH-7
- Proposed to storyman: Given an English project, When epicman creates an epic, Then À faire is `To do`, Fait is `Done`, Hors batch is `Outside batch`, the "story à écrire" line is its English equivalent, and boss reads it the same way.

**Test Approach:** fixtures of real French documents (copies, never the originals) and generated English documents, read by a grep-level check of each reader's marker list; no live run.

---

### Feature: French corpus validated live

**Capability:** one `claude -p` run of `storyman update` on a copy of a French story with the translated skill.

**Acceptance Criteria:** AC-AGENTSENGLISH-5

**Test Approach:** one run, sonnet, the comparison of section list and marker list between input and output done by script. Anything beyond is a hand-off.

---

### Feature: glossary and documentation

**Capability:** §Writing in French, the glossary French-word list, README language line, archi file.

**Acceptance Criteria:** AC-AGENTSENGLISH-6

**Test Approach:** read the section; the plugin-rollout sweep line on it is updated.

---

## 7. Critical Edge Cases

See "Acceptance Criteria challenge" for the Given/When/Then proposals. Additional product-level cases:

- A French project with no README and no document yet: the request language decides; a request in English in a French team creates English headers and the readers still work.
- A document renamed by a human to the other series in the middle: section-by-section reading covers it.

**Décision (autonome):** the precedence is documents of the feature, then documents of the epic, then README, then request; brainstorm and design never count.

**Rationale:** their language is fixed by their own skills (English).

---

## 8. Non-Functional Constraints

- Quota: one live run in total (AC-5); everything else is static.
- No `permissionMode`, no forced permission mode, no `rtk`, no Rooftop, no `rb-business-rules` in any translated file; they are asserted by the existing plugin-rollout greps.
- Sonnet must follow the translated skills: a skill rewritten shorter or looser risks behaviour drift. Keep sentences, numbering and rule order; do not "improve" text during translation.
- Windows and Linux: hand-offs.

**Décision (autonome):** translation is faithful, not editorial; any improvement found goes to a fix entry.

**Rationale:** the AC says behaviour is unchanged; a rewrite would make the live run prove nothing.

---

## 9. External Dependencies

- Claude Code plugin loader (frontmatter of agents: name, model, tools).
- `bulker` reads `## Open Questions & Gaps` only; no dependency on French.
- External tools that read document headers (named in the story, not identified): the readers list is the only contract.

**Décision (autonome):** no new dependency.

**Rationale:** the story adds nothing to install.

---

## 10. Major Risks

- A reader loses a French marker (translated by accident inside a reader instruction, e.g. `À faire` in boss-method). Mitigation: the recognized-markers list and the fixtures.
- Earlier sweeps fail after the translation because they assert French strings. Mitigation: update them in the same story (Next Steps).
- Sonnet behaves differently on the English storyman skill. Mitigation: the live run, plus faithful translation.
- Drift between the two header series if kept in two templates. Mitigation: one template plus one mapping (OQ-AGENTSENGLISH-7).
- Public readers see a French marker in an English brainstorm (OQ-AGENTSENGLISH-4).

**Décision (autonome):** all five are handled by the features above; none justifies extra scope.

**Rationale:** each has a static check.

---

## 11. Boundaries

One zoom: packages inside the app `rb-compound`.

```
 Nicolas / developer
        |  CLI
        v
  +-----------------------------+
  | rb-compound [modified]      |
  |                             |
  |  agents ------> role skills |
  |                    |        |
  |                    v        |
  |      compound-routine       |
  |      references/headers.md  |
  |      [new]                  |
  |        ^          ^         |
  |        |          |         |
  |  boss-method    templates   |
  |  (readers)      [modified]  |
  +-----------------------------+
```

The arrows go from the callers to the new reference: role skills and boss-method read it, nothing in it depends on them. The pattern already exists: designman reads `compound-routine/references/ubiquitous-language.md` the same way.

### CLI API of app `rb-compound` — modified

Client code: the user's Claude Code.

- Invocations unchanged: `rb-compound:<agent>`, `storyman submit`, `epicman update`, `boss atw`.
- Arguments accepted in both languages: `avec brainstorm` and its English form (OQ-AGENTSENGLISH-5).
- Output: documents of `features/`, headers in the project language.

### library API of package `compound-routine` in app `rb-compound` — new

A reference read by agents, sketched as the contract it carries (no code runs it).

```ts
type Language = "fr" | "en"
type MarkerKey = "todo" | "done" | "outsideBatch" | "storyToWrite" | "status" | "ref" | "arbitration" | "owner" // …

interface DocumentLanguage {
  /** feature docs, then epic, then README, then request */
  ofProject(featurePath: string): Language
  header(key: MarkerKey, lang: Language): string
  /** both series, so a mixed document is read section by section */
  recognize(text: string): MarkerKey | undefined
}
```

Client code: `storyman-method`, `epicman-method`, `designman-method` (if OQ-3 keeps it), `boss-method`, `doneman-method`, `compound-routine` (`nxt`). Names are new; no equivalent in the code today (`grep` found none).

---

## Next Steps

- `rb-compound:storyman update agents-english avec brainstorm`: fold the edge cases above and the answers to Gap-3, OQ-4 to OQ-6; widen the marker list in AC-2 (Arbitrage bullet, Owner, `avec brainstorm`, nxt reading À faire); give AC-1 its allowlist; correct AC-3 for designman.
- Agent action for design and implementation: update the earlier sweeps that assert French strings (rolebuild, plugin-rollout glossary line, bootstrap diff filter, bossagent) and add one static sweep for AC-1, AC-2, AC-4, AC-7 plus the single live run for AC-5.
- `rb-compound:designman agents-english` once the story is folded.

---
feature: no-slang
infix: NOSLANG
---
# Brainstorm : RB Compound ne porte aucun slang

Participants: bsman (autonomous)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Décision (autonome):** for review.

## Acceptance Criteria challenge

- AC-NOSLANG-1: testable by grep (`Never implicit`, `ordinary sense`, `slang`, §Words) over skills, agents, hooks and README. Business language, sufficient. The grep must also cover the sentence of `agents/boss.md` saying `rloq` "is accepted anywhere and changes nothing": it is a leftover word.
- AC-NOSLANG-2: testable by a run in a clean session. Sufficient only if the run goes through `boss`, `wk` and `pmf on` without any word of the removed list.
- AC-NOSLANG-3: testable by reading `agents/boss.md`, `agents/wkbot.md` and §pmf. Sufficient.
- AC-NOSLANG-4: testable on an `Answer:` `lgtm` and `ok`; depends on lgtm-ok. Sufficient.
- AC-NOSLANG-5: it bundles four checks (hook, description, user shortcuts, word "slang"). Testable but dense; each can be checked separately. The "user shortcuts not contradicted" part is verified by absence of any definition, not by a run.

Business edge cases proposed to storyman:

- Given a user whose own `CLAUDE.md` defines `lgtm` as "do what we just discussed", When an agent writes `Answer: lgtm (storyman)` in an entry, Then the entry resolves as the Proposition accepted, and the user's own meaning stays untouched in conversation.
- Given a session where the user types `atw` alone, When no `boss` precedes it, Then Compound does nothing and `compound-routine` does not load.
- Given `boss rloq <target>` typed out of habit, When `agents/boss.md` no longer accepts `rloq` as a word, Then the run goes on in the default mode (the word is free text).
- Given a project that already has `oq` or `lgtm` in its `CLAUDE.md`, When the SessionStart hook injects the routine, Then the injected text defines none of them.

---

## 1. Product Role

Problem: the plugin defines conversational words that belong to the user's own habits.

Décision (autonome): the plugin is a set of commands and agents; shortcuts are the user's business.

Rationale: Nicolas decided it on 2026-12-11 (OQ-COMPOUNDPLUGIN-12).

---

## 2. Target Audience

Décision (autonome): every plugin user, in particular those without Nicolas's `CLAUDE.md` shortcuts; Nicolas keeps his own in his global file.

Rationale: the plugin must work without any personal setup.

---

## 3. Core Problem

Problem: `compound-routine` §Words, its description, the README and the SessionStart injection push six words into every session, redefining or contradicting the user's own.

Décision (autonome): remove the list and the sentence on ordinary sense; keep the command grammar where its command lives.

Rationale: slang removal and grammar keep are two different things; only the first goes.

---

## 4. Unique Value Proposition

Décision (autonome): a plugin that does not impose vocabulary and fits an existing `CLAUDE.md`.

Rationale: less to learn, no collision.

---

## 5. Functional Scope

Décision (autonome):

- In: §Words of `skills/compound-routine/SKILL.md` (rename to Acronyms, keep the acronym line), its description, `agents/wkbot.md` description, `agents/boss.md` mode paragraph, README, `ubiquitous-language.md` lines 62 and any `lgtm` line copied from §Words.
- Out: Go code (the hook detects `boss atw` by command, not by word list), `open-question` §Rules, which lgtm-ok owns.

Rationale: prose only, as the story says.

---

## 6. Core Features

### Feature: remove the word list

Capability: no §Words list, no "never implicit", no "ordinary sense" sentence; the description loads on `boss`, `pmf on|off`, `wk`, agent names.

Acceptance Criteria: AC-NOSLANG-1, AC-NOSLANG-5 (verdict above).

Test Approach: grep of the forbidden phrases over skills, agents, hooks, README; a read of the hook's injected text.

---

### Feature: grammar documented at its command

Capability: `boss atw` and the default mode in `agents/boss.md` and README; `pmf on|off` in §pmf; `wk <feature|epic>` in `agents/wkbot.md`; `oq` stays an acronym in the glossary.

Acceptance Criteria: AC-NOSLANG-3. Proposed to storyman: the sentence "`rloq` is accepted anywhere and changes nothing" of `agents/boss.md` goes, since `rloq` is no longer a word.

Test Approach: reading review; a `boss atw` and a `boss` dry run reading the mode from the agent file only.

---

### Feature: lgtm only as an Answer value

Capability: `lgtm` and `ok` as Answer values, no conversational sense.

Acceptance Criteria: AC-NOSLANG-4.

Test Approach: resolve an entry answered `lgtm` and one answered `ok`; same result.

---

## 7. Critical Edge Cases

Décision (autonome): the four cases of the AC challenge go to storyman.

Rationale: they are domain situations the AC do not cover.

---

## 8. Non-Functional Constraints

Décision (autonome): none beyond language: documents of the plugin stay in English.

Rationale: prose change only.

---

## 9. External Dependencies

Décision (autonome): story lgtm-ok, which rewrites the `lgtm` line of §Words before this story removes the section.

Rationale: declared in the story (`dependsOn: lgtm-ok`).

---

## 10. Major Risks

- A skill or agent elsewhere cites §Words: grep found no citation outside `compound-routine`; low.
- The description loses a trigger: the new description keeps `boss`, `pmf on`, `wk` and agent names; low.
- A user relying on the old words loses them silently: accepted, it is the decision.

Décision (autonome): accept the risks; no migration note beyond the commit message.

Rationale: no data, no code.

---

## 11. Boundaries

Aucune API touchée : prose de skills, d'agents et de README, aucun code Go ne change.

---

## Next Steps

- `rbc:storyman update no-slang with brainstorm`: take the four edge cases and OQ-NOSLANG-1.
- `rbc:designman no-slang` after lgtm-ok is delivered.

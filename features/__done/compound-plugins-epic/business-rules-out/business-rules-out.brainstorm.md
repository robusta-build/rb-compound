---
lastUpdate: '2026-11-17'
infix: RULESOUT
---
# Brainstorm: Compound works without Business Rules

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Décision (autonome):** for review.

**Participants :** bsman (autonomous)
**Source :** [business-rules-out.story.md](business-rules-out.story.md), epic [compound-plugins.epic.md](../compound-plugins.epic.md), branch `epic/compound-plugins-epic` at `3d4a52c`

Entry keys start at 4: OQ-RULESOUT-1 to 3 belonged to the story, and 2 and 3 are still cited by the epic.

## Acceptance Criteria challenge

State checked in the code before the verdicts:

- No live document under `features/` (outside `__done/`) cites a `BR-<INFIX>-n`, and none carries `Route: registrar`. The registry `business-rules.md` of `<claude-config>` holds no rule.
- `features/trwg-epic/trwg.epic.md` carries a `## Business Rules` section in prose: the real fixture for the old-epic case of AC-RULESOUT-6.
- `agents/boss.md` no longer mentions BR: the relay of « UL and BR proposals » left it in `da1c6a2`. The story's Boundaries line on boss is stale.
- Files that name BR and the story's Boundaries do not list: `skills/business-rule/SKILL.md` (« epicman records »), the header of `business-rules.md` (« `epicman` is the registrar »), `skills/brainstorm/brainstorm.archi.md` (depends on `business-rule` and the registry), and the label of the `route-registrar` refusal in `code/bulker/src/report.ts` (« stays with epicman »), which stays active in `<claude-config>`.

Verdicts:

- AC-RULESOUT-1 — testable by a sweep of agents, skills, templates and commands, plus a replay. Business language. The replay on a new project has no registry to read, so it proves nothing on « ne lit » : the proof is the replay of AC-RULESOUT-6 on a project with a registry. « ne cite » collides with AC-RULESOUT-6, where an agent that rewrites a document keeps its citations: proposed wording « ne lit, ne crée, n'ajoute ni ne propose de BR ».
- AC-RULESOUT-2 — testable by the same sweep. Its bulker part is testable only if the design gives a way to run `bulker` without the refusal in B1, since `rb-compound` does not exist yet. The boss part already holds.
- AC-RULESOUT-3 — testable, business language, sufficient for a new rule. It misses the rule that restates a BR already in Nicolas's registry (E2 below).
- AC-RULESOUT-4 — testable on a fixture registry. The recording command is born here and no AC says what it does: the registrar's contract (validated rules only, the 4 tests, final number at recording, unique, never changed) moves to it unwritten (E4, E5 below).
- AC-RULESOUT-5 — its dependency half is testable by a two-way grep. Its inventory half (« compound-inventory range chacun de ses éléments ») is not testable in B1: it is an acceptance of compound-inventory, already carried by the epic's B2 line. Proposed: keep the dependency half only.
- AC-RULESOUT-6 — testable, business language, but four cases in one AC: proposed split into one AC per case so a failed replay names its case. « sous `rb-compound` » reads, in B1, « with the agents of `<claude-config>` », the plugin being built later.

Business edge cases the AC miss, proposed to storyman:

- E1 — Given an `epicman update` whose event carries a validated BR, out of habit, When epicman runs, Then it writes no registry and syncs no Business Rules section; a structuring decision, if the event carries one, is logged like any other.
- E2 — Given a project whose registry holds a BR, When storyman or designman writes an AC or an R- that restates it, Then the AC or R- carries no `BR-` citation and the registry is unchanged; Nicolas adds the citation through the skill `business-rule` if he wants it.
- E3 — Given an open entry, written before this story, that proposes a new BR with a provisional number, When Nicolas answers it and storyman folds it, Then the rule becomes an AC without number and nothing reaches the registry; recording it is Nicolas's own act through the recording command.
- E4 — Given a project without `business-rules.md`, When Nicolas records a first validated rule through the recording command, Then the command creates the registry with that rule, under its final number.
- E5 — Given a candidate rule that fails one of the four tests, When Nicolas runs the recording command on it, Then nothing is written to the registry and the command says where the rule goes instead: AC, R- or the UL.

---

## 1. Product Role

Context: Compound's agents carry a BR circuit (registry, registrar, citations, `Route: registrar`) that a client of `rb-compound` will not have.

**Décision (autonome):** The story is a subtraction on `<claude-config>`: Compound agents stop touching BR, and the BR part (skill, new recording command, registry, bulker refusal) stands alone, still used by Nicolas. It is not the packaging of `rb-business-rules` (B5) nor any rename (OQ-RULESOUT-3 of the story, decided in the epic).

**Rationale:** B1 leaves `rb-compound` nothing to remove at B3, and keeps Nicolas's BR circuit working meanwhile.

---

## 2. Target Audience

- Nicolas, daily user of `<claude-config>`: keeps his BR, through the skill and the command, without epicman.
- The future `rb-compound` client: never meets a registry, a `BR-` or a « greffier ».
- The agents themselves (bsman, storyman, designman, docman…), whose prompts lose a whole section.

**Décision (autonome):** Nicolas is the only audience tested in B1; the client is served by construction, checked by the sweep.

**Rationale:** no client installs anything before B8; the sweep is the only proof available now.

---

## 3. Core Problem

Problem: BR knowledge is spread across 10 agents, skills, templates and a CLI. A plugin built from that state would ship references to a registry its user lacks, and `/start` would create one.

**Décision (autonome):** Solve it at the source, in `<claude-config>`, before compound-inventory, so the inventory finds each file already in one camp.

**Rationale:** removing BR while copying into the plugin would mix two changes in one diff and lose the reference behaviour.

---

## 4. Unique Value Proposition

Options considered:

- Remove BR from the plugin copy only — `<claude-config>` keeps epicman as registrar; two behaviours diverge.
- Remove BR everywhere, BR part standalone — chosen.

**Décision (autonome):** Remove everywhere; a domain rule survives as an AC and an R- (AC-RULESOUT-3), the number and the registrar leave.

**Rationale:** one behaviour for Nicolas and for the client, already decided on 2026-10-31.

---

## 5. Functional Scope

In:

- The BR mentions of epicman, storyman, designman, bsman, docman, bulkman, fixman, the skills `brainstorm`, `bulk`, `open-question`, the story and design templates, `/start`.
- The recording command, new.
- The text of the skill `business-rule` and the header of `business-rules.md`: the registrar becomes the recording command, the agents are no longer named.
- `skills/brainstorm/brainstorm.archi.md`, through archiman at submit.
- `bulker`: the `route-registrar` refusal isolated; its label no longer names epicman.
- `ubiquitous-language.md`: registry, registrar, greffier and `BR-<INFIX>-n` redefined without epicman, words unchanged.

Out:

- Any rename (rule catalog, rule curator, `Route: curator`): rules-plugin-publish, B5.
- Packaging `rb-business-rules`, its repository, its marketplace listing.
- Converting existing `BR-` citations or old epic Business Rules sections.
- `chatify`, `lovman`, `naming`: outside the thirteen agents; their generic mention of business rules is left to compound-inventory.
- The global `CLAUDE.md` glossary line « BR: Business Rules »: personal file, Nicolas keeps using BR.

**Décision (autonome):** Scope as listed; boss is dropped from the modified list, already clean.

**Rationale:** each item either names BR today or must stop naming epicman as registrar for AC-RULESOUT-4 to hold.

---

## 6. Core Features

### Feature: Compound writers without registry

**Capability:** epicman, storyman, designman and bsman write epic, story, brainstorm and design without reading, creating, adding or proposing a BR; a domain rule goes to AC and R-.

**Acceptance Criteria:** AC-RULESOUT-1, AC-RULESOUT-3 (from the story)
- Proposed to storyman: E1, E2, E3.

**Test Approach:** a sweep script over `agents/`, `skills/`, `templates/`, `commands/` with the BR terms, allowlisting the BR part; then a replay epic → story → design on a fixture project holding a registry with one rule.

---

### Feature: Surrounding tools without BR

**Capability:** the skill `brainstorm` challenges AC with no Business Rules section, docman proposes UL terms only, `/start` neither reads nor creates `business-rules.md`, bulkman and the skill `bulk` no longer route to epicman.

**Acceptance Criteria:** AC-RULESOUT-2 (from the story)

**Test Approach:** the same sweep; one `/start` on a fixture project without registry, checking no file is created; one docman run on a shipped feature whose code enforces a rule.

---

### Feature: Standalone BR part and recording command

**Capability:** Nicolas records a validated rule through a user-only command and cites rules through the skill `business-rule`; neither names a Compound agent, and no Compound agent names them.

**Acceptance Criteria:** AC-RULESOUT-4, AC-RULESOUT-5 (from the story)
- Proposed to storyman: E4, E5.

**Test Approach:** a two-way grep (BR part → Compound names, Compound → BR part names); a manual run of the command on a fixture project without registry, then with a failing rule.

---

### Feature: `bulker` refusal isolated

**Capability:** in `<claude-config>`, `bulker resolve` still refuses a `Route: registrar` entry (exit 3); without the refusal, such an entry applies like any other.

**Acceptance Criteria:** AC-RULESOUT-2 (bulker part), AC-RULESOUT-4, AC-RULESOUT-6 (hand-written entry at a client)

**Test Approach:** automated vitest tests of `code/bulker`, run on both variants: the existing `route-registrar` cases of `resolve.spec.ts` and `cli.spec.ts` with the refusal, and the same fixture applied without it.

---

### Feature: Legacy documents untouched

**Capability:** a hand-written registry at a client stays unread; existing `BR-` citations stay as they are; an old epic's Business Rules section is kept by epicman, not synced.

**Acceptance Criteria:** AC-RULESOUT-6 (from the story)

**Test Approach:** `epicman update` on a copy of `features/trwg-epic/trwg.epic.md`, diffing its Business Rules section; `designman update` on a fixture design whose R- cites a BR, diffing the citation.

---

## 7. Critical Edge Cases

The business edge cases are E1 to E5, in the AC challenge above. The riskiest is E1: the habit « epicman update : BR validée » survives the prompt change, and with no registrar left in Compound the rule silently stays out of the registry.

**Décision (autonome):** epicman treats such an event like any other decision and names nothing of the BR part.

**Rationale:** pointing to the recording command from epicman would recreate the dependency AC-RULESOUT-5 forbids.

---

## 8. Non-Functional Constraints

- No cost, performance or security stake: Markdown prompts and one TypeScript CLI.
- Prompt weight drops: the BR sections of bsman, the skill `brainstorm`, docman and epicman go.
- Traceability: every removed paragraph is a Compound behaviour change, recorded by the story's Documentation updates, not by the brainstorm.

**Décision (autonome):** No non-functional requirement beyond « the `bulker` test suite stays green on both variants ».

**Rationale:** nothing else here can regress measurably.

---

## 9. External Dependencies

- Claude Code slash commands (`commands/*.md`), already used by `/start`: the recording command uses the same mechanism (OQ-RULESOUT-4).
- `bulker`, built from `code/bulker` and installed globally on Nicolas's machine: the variant Nicolas runs must keep the refusal.

**Décision (autonome):** No new dependency.

**Rationale:** both mechanisms are in place.

---

## 10. Major Risks

- The registry falls silent: no agent surfaces a rule candidate any more (docman, bsman, storyman). Accepted by the decision of 2026-10-31: BR are « très optionnel ».
- Sweep false positives and negatives: « business rules » in `naming.md` or `lovman.md` is generic; `chatify` names the registry negatively. The allowlist must be explicit.
- Two `bulker` behaviours from one codebase: the variant without refusal is untested by Nicolas's daily use. Mitigated by the double test run.
- Self-modification: bsman and the skill `brainstorm` lose their BR rule in this story; this brainstorm was written under the old prompt.
- Story drift: the story's Boundaries miss four files (see the AC challenge) and list boss as modified.

**Décision (autonome):** Mitigate by the sweep script, kept as the story's test, and by a `storyman update` that completes the Boundaries.

**Rationale:** the sweep is the only check that covers every file at once.

---

## 11. Boundaries

```
  Arrow = depends on, from client code to the API it uses.
  No arrow joins the BR part and the Compound agents.

  Nicolas, main session ──────CLI──────→ Compound agents of `<claude-config>`
      │                                  [modified: business-rules-out]
      │ CLI                                         │
      ↓                                             │ CLI (bulkman)
  BR part of `<claude-config>`                            ↓
  [modified: business-rules-out]         app `bulker`
  skill `business-rule`,                 [modified: business-rules-out]
  command `/record-rule` [new],          refusal `route-registrar`
  `business-rules.md`                    isolated, Nicolas only
```

### CLI API of the BR part of `<claude-config>` — modified

Client code: Nicolas, main session. Depends on no Compound agent, skill or command.

- `/record-rule` [new] — records one rule a human validated: applies the four tests, assigns the final number under the Infix Nicolas gives, writes `business-rules.md`, creates it when missing (OQ-RULESOUT-4, OQ-RULESOUT-6).
- skill `business-rule` [modified] — cite, test and modify a rule; the registrar becomes `/record-rule`; no Compound agent named.
- `business-rules.md` [modified] — header names `/record-rule` as sole writer.
- refusal `route-registrar` of `bulker` — belongs to this part, lives in `bulker` (block below).

### CLI API of the Compound agents of `<claude-config>` — modified

Client code: Nicolas, main session, and boss.

- epicman — no registrar role: description, step 2 (registry read), step 5, report line on BR, Infix « en premier lieu les BR » go; an old Business Rules section is kept as is.
- storyman — no « BR absente du registre → Open Question ».
- designman — R- without BR, no Infix of cited BR, golden rule 2 and the « `epicman` → `business-rules.md` » pattern go, no BR in the report; existing citations kept.
- bsman, skill `brainstorm` — no Business Rules step or section; `brainstorm.archi.md` follows.
- docman — « UL proposals » only; `business-rules.md` leaves its list of other owners' files.
- bulkman, skill `bulk` — no BR routing; on exit 3, bulkman relays the report's reason labels verbatim (OQ-RULESOUT-5).
- fixman — `business-rules.md` leaves its never-write list.
- skill `open-question` — Gap examples and « Be selective » without BR.
- templates `story`, `design` — Infix and R- lines without `BR-`.
- `/start` — reads README, UL and root archi; neither reads nor creates `business-rules.md`.
- boss, tddman — unchanged.

### CLI API of app `bulker` — modified

Client code: bulkman.

- `bulker resolve <target>`, exit 3 (preflight): reasons `no-key`, `drift`, and `route-registrar` in Nicolas's variant only.
- Refusal label: names `/record-rule`, no longer epicman (OQ-RULESOUT-5).
- Without the refusal: a `Route: registrar` entry applies like any other; the `Route` field is still read and copied as is.
- How the refusal is isolated (flag, build, module): design.

---

## Open Questions & Gaps

## Next Steps

- `storyman update business-rules-out avec brainstorm`: fold the three signed entries; take E1 to E5 as AC; reword AC-RULESOUT-1 (« n'ajoute ») and split AC-RULESOUT-6; trim the inventory half of AC-RULESOUT-5; add to Boundaries the skill `business-rule` text, the `business-rules.md` header, `brainstorm.archi.md` and the refusal label; drop boss from the modified list; add `skills/business-rule/SKILL.md`, `business-rules.md` and `skills/brainstorm/brainstorm.archi.md` to Documentation updates.
- designman: choose how `bulker` isolates the refusal and how the variant without it is tested; name the sweep's term list and allowlist.
- Keep the sweep script as the story's acceptance test; compound-inventory (B2) can reuse it.

---
feature: no-slang
infix: NOSLANG
status: IMPLEMENTED
statusDate: '2026-12-12'
commit: '3faed4c'
sources: '[story](no-slang.story.md), [brainstorm](no-slang.brainstorm.md), [epic](../agent-iteration-3.epic.md)'
---
# Design: RB Compound defines no slang

Status note: validated by boss atw

## Goal

Delete the word list of `skills/compound-routine/SKILL.md` and every sentence that gives a typed word a conversational meaning, while each command keeps its grammar in the file of its command: `boss` modes in `agents/boss.md` and §boss, `pmf on|off` in §pmf, `wk` in `agents/wkbot.md`. The why is in the [story](no-slang.story.md).

## Boundaries

One API modified: the request grammar of boss, the only place where a removed word (`rloq`) still reaches a parser. Everything else is prose read by the main session or an agent, no signature moves:

- `rbc hook` (CLI API of module `go`) is unchanged: it prints the body of `skills/compound-routine/SKILL.md` as it finds it, so deleting §Words removes the words from the injected context without a Go change.
- The wkbot invocation (`agents/wkbot.md` §Invocation) is unchanged; only its description wording moves.
- The load triggers of `compound-routine` (its `description`) keep the same positive list.

```likec4
specification {
  element package
  element external
  tag new
  tag modified
  tag deleted
}
model {
  user = external 'user or main session'
  agents = package {
    #modified
  }
  user -> agents 'CLI'
}
```

- CLI API of package `agents`, request of `boss` — modified

```
boss [atw | all the way | rloq] <target> [on <branch>] [deliver] [until <step>]
boss [atw | all the way | rloq] resolve <target> [on <branch>]
boss prepare [<target>] [with <path>, <path>]
```

- Mode slot, read only right after `boss`: `atw` or the three words `all the way` select atw; `rloq`, the name of the default mode, selects rloq, as an empty slot does. The Target refusal of an unknown name stays.
- Anywhere else `atw`, `all the way` and `rloq` are free text.
- Errors unchanged: `boss prepare` still refuses any mode word with `boss refused: prepare takes [<target>] [with <path>, <path>] only.`; Target refusals unchanged.
- Guarantee: no word outside the mode slot changes the mode; the sentence "`rloq` is accepted anywhere and changes nothing" no longer exists.
- `deliver` belongs to no-git-flow, which may remove it; this story does not touch it.

## Technical Constraints

- The injected context (header line plus SKILL.md body) stays under 10000 characters, `contextCap` of `go/internal/hook/hook.go`; above it the hook errors and the routine loads by its description only. Today the file is 8819 characters; this story only shortens it.
- The `description` of `skills/compound-routine/SKILL.md` is a YAML folded scalar (`>-`); the frontmatter stays closed and valid.
- The `description` of `agents/wkbot.md` is one YAML double-quoted string with `\n` escapes and two `<example>` blocks; the edit keeps it one valid line, examples unchanged.
- Plugin files stay in English.

## Requirements

### compound-routine

- R-NOSLANG-01: `## Words` of `skills/compound-routine/SKILL.md` is deleted: the line "Never implicit, each acts only when typed:", the six bullets (`oq`, `rloq`, `atw`, `wk`, `lgtm`, `pmf`) and the sentence "Outside a Compound call, `lgtm`, `oq`, `rloq` and `atw` keep their ordinary sense."
- R-NOSLANG-02: In its place, `## Acronyms` holds the current Acronyms line (OQ, RLOQ, BS, UL, INFIX, AC, `R-<INFIX>-n`) and "The glossary's terms win over this skill.", unchanged.
- R-NOSLANG-03: The `description` of the skill drops "the routine words" from its scope list and the clause "Not loaded by `lgtm`, `oq`, `rloq` or `atw` alone"; it keeps every positive trigger (`boss`, `pmf on`, `pmf off`, `wk`, the agent names, `/start`, the document kinds) and ends "Not loaded by a bug, a question or a review in a repository that has `features/`." `atw` appears nowhere as a trigger.
- R-NOSLANG-04: §Agents gains one line: "`wk <name>`, `wk open <name>` and `wk close <name>` launch `rbc:wkbot`; the grammar is in the agent.", same pattern as §boss for `boss <target>`.
- R-NOSLANG-05: §boss and §pmf keep their text: §boss already names rloq as the default mode of `rbc:boss` and `atw` as its mode word, §pmf already describes `pmf on` and `pmf off` as a command.

### Glossary

- R-NOSLANG-21: The `prepare` line of `skills/compound-routine/references/ubiquitous-language.md` loses the sentence "Not the roadmap `prepare` removed by drop-roadmap-prepare."
- R-NOSLANG-22: No other glossary line changes here: the glossary carries no copy of the §Words `lgtm` line; its `Answer` field definition is lgtm-ok's.

### Agents

- R-NOSLANG-41: The `description` of `agents/wkbot.md` reads "Called by `wk`." in place of "Called by the slang `wk`."; the rest of the string is unchanged.
- R-NOSLANG-42: `agents/boss.md` §Input carries the mode slot `[atw | all the way | rloq]` of §Boundaries in its two mode-bearing lines.
- R-NOSLANG-43: The mode bullet of `agents/boss.md` (CRITICAL: two modes) reads: the mode is read only right after `boss`, `atw` or `all the way` select atw, `rloq` selects the default; anywhere else these words are free text. The sentence "`rloq` is accepted anywhere and changes nothing." is deleted.

### Chain

- R-NOSLANG-61: After the change, `grep -rniE "slang|never implicit|ordinary sense|^## Words" skills agents hooks commands go README.md` returns nothing.
- R-NOSLANG-62: No Go file changes; `go test ./...` in `go/` stays green with the shortened SKILL.md.

## Acceptance Criteria

- AC-NOSLANG-1 : Given le plugin installé, When on lit les skills, agents, hooks et le README, Then aucun mot de slang conversationnel n'y est défini : plus de section §Words qui déclare des mots « jamais implicites », et plus de phrase sur leur sens hors appel Compound, ni la phrase de `agents/boss.md` qui dit `rloq` accepté partout.
- AC-NOSLANG-2 : Given une session sans aucun raccourci dans le `CLAUDE.md` de l'utilisateur, When il pilote Compound par les commandes (`boss`, `rbc:storyman`, `wk`, `pmf on`…), Then tout le flux fonctionne.
- AC-NOSLANG-3 : Given les mots qui sont de la grammaire de commande, When on lit leur agent ou §pmf, Then chacun y est décrit comme argument ou mode de sa commande, pas comme mot de routine.
- AC-NOSLANG-4 : Given `lgtm` écrit dans une `Answer:`, When l'entrée est resolve, Then la Proposition est portée comme avant, `ok` valant `lgtm`; seul le sens conversationnel « fais ce dont on vient de parler » disparaît du plugin.
- AC-NOSLANG-5 : Given les cas limites, When ils sont rejoués, Then le hook injecte une routine sans §Words; la description de `compound-routine` charge toujours sur `boss`, `pmf on`, `wk` et les noms d'agents; un utilisateur qui a ses propres raccourcis dans son `CLAUDE.md` ne les voit ni redéfinis ni contredits par le plugin; le mot « slang » ne subsiste ni dans `agents/wkbot.md` ni ailleurs dans le plugin; un utilisateur dont le `CLAUDE.md` définit `lgtm` autrement voit `Answer: lgtm (storyman)` résolue comme Proposition acceptée, son sens à lui intact en conversation; `atw` tapé seul ne déclenche rien et ne charge pas `compound-routine`; `boss rloq <cible>` tapé par habitude lance le mode par défaut, `rloq` étant du texte libre; un projet qui a déjà `oq` ou `lgtm` dans son `CLAUDE.md` reçoit une routine injectée qui n'en définit aucun.

Edge cases to test:

- The SessionStart hook output contains no `## Words`, no "never implicit", no "ordinary sense".
- A user `CLAUDE.md` defining `lgtm` as "do what we just discussed": `Answer: lgtm (storyman)` resolves as the Proposition accepted; the plugin says nothing about `lgtm` in conversation.
- `atw` typed alone: nothing launches, `compound-routine` is not loaded by its description.
- `boss rloq landing-page`: the run takes the default mode, no Target refusal on `rloq`.
- `boss landing-page rloq`: `rloq` is free text, default mode.
- `wk vocal-sessions` in a session with no user shortcut: wkbot launches.
- A project `CLAUDE.md` defining `oq`: the injected routine defines no `oq`, only the acronym OQ.

## Dependencies

- Depends on: lgtm-ok (ACTIVE). AC-NOSLANG-4 rests on its single definition of the Answer value in `open-question` §Rules, `ok` included. Its edit of the §Words `lgtm` line becomes moot: that line goes with R-NOSLANG-01.
- Shares `agents/boss.md` §Input with no-git-flow, which removes `deliver`: whichever lands second rebases the two Input lines.

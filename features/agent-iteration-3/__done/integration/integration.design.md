---
feature: integration
infix: INTEGRATION
status: IMPLEMENTED
statusDate: '2026-12-12'
commit: '40d4484'
sources: '[story](./integration.story.md), [brainstorm](./integration.brainstorm.md), [epic](../../agent-iteration-3.epic.md)'
---

# Design: boss resolve takes any integration source

Status note: validated by boss atw

## Goal

`boss resolve` takes one general argument, the integration source: an epic, a story, several epics, or an outside source whose content the main agent passes in the prompt. Answers land in the `Answer:` of their entry and run the existing resolve chain; any other content goes to the owner of its landing document, who applies its `Resolve policy`. The target is the epic named in the request, else the current epic, defined once in `agents/boss.md`. Prose only, `agents/boss.md` does not grow. Why: [story](./integration.story.md).

## Boundaries

No API touched: no library, CLI, HTTP or MCP API changes, no Go code. `rbc bulker resolve` and `harness check clean|doc` are called as today. No figure, no definition.

The contracts that change are formats agents read: the request the main agent sends to `rbc:boss`, the prompt boss sends to a document owner, and the report of `boss resolve`.

Request, main agent to `rbc:boss` (written in `agents/boss.md` §Input and in `skills/compound-routine/SKILL.md` §boss, which the main agent reads):

```
boss [atw | all the way] resolve <integration-source>      # rest of the line unchanged

<integration-source> ::= <source> | <story> | <epic> | <epics>
<epics>              ::= <epic>, <epic>[, <epic>…]
<source>             ::= <name>     # a tool server the user connected, a URL, a document path

Prompt for a <source>, built by the main agent after reading the source with its own tools:

boss [atw] resolve <name>
Source: <name>
Landing: <story | epic | path>      # only when the content is not answers
Epic: <epic>                        # only from rule 2 of the current epic
```<content of the source, verbatim>```
```

- `<story>` is kept by AC-INTEGRATION-2 next to the story's grammar.
- A `<name>` that is neither a story nor an epic is a source only with the `Source:` line and the code block. Boss reads no source itself and holds no MCP tool; its `tools` line is unchanged.
- An answer in the content is an entry key (`OQ-<INFIX>-<n>`, `Gap-<INFIX>-<n>`) paired with an answer text, the document base name before the key when several documents of the story carry that key; without it, the answer is reported `Not resolved: <key> — several documents: <files>` and written nowhere. Anything else is non-answer content.
- The main agent that cannot read the source stops there: boss is not launched, nothing is written.

Current epic, one definition in `agents/boss.md` §Resolve, cited by the other sections:

1. Git: the epic folder (a directory `features/**/<epic>/` holding a `*.epic.md`) touched by the most recent commit that touches an epic folder. A folder now under `__done/`, or under a directory Phase 2 Target excludes, gives no epic; a commit touching two epic folders gives none. No state file, no branch read.
2. The main agent, from the recent conversation, passes `Epic: <epic>`; boss running as the session's main agent applies this rule itself.
3. None: boss refuses and asks for the epic in the reply (`boss resolve <epic>`, or `Epic: <epic>` with the source). No question tool.

Target: the epic or story named in the request; else the current epic.

Prompt, boss to the owner of a landing document (non-answer content):

```
[Mode: atw]                                    # storyman, designman in atw, as today
rbc:<owner> update <document path> : integration from <source name>
```<content, verbatim>```
```

- `<owner>` is read in the `## Document access` of `${CLAUDE_PLUGIN_ROOT}/agents/*.md` (story `document-access`): the agent whose `Owns:` is the document kind; a brainstorm goes to the agent whose `Edits:` names it, storyman, never bsman. The project `CLAUDE.md` redefinition wins (AC-DOCUMENTACCESS-3).
- An owner whose definition carries no `## Resolve policy`, or a landing path with no owner: not launched, reported.
- A fix document's owner, fixman, is launched in an ATW run only (boss.md line 13); otherwise the report names the command.

Report of `boss resolve`, the existing lines unchanged for `<epic>` and `<story>` (`Source: bulk | documents`):

```
Resolve: storyman, designman integration, epicman — Source: <name> — commit 4f2a9c1
Answers: integration 2, document-access 1
Not resolved: OQ-BILLING-2 — epic billing, not the current epic: boss resolve billing
Not resolved: OQ-INTEGRATION-9 — no entry
Not resolved: OQ-INTEGRATION-3 — already answered, source answer ignored
Not resolved: content — no landing document
Resolve: nothing to resolve
```

One `Not resolved: <key | content> — <reason>` form covers every reason: no entry, another epic (with its relaunch line), already answered, several documents, no landing document, owner without `Resolve policy`.

Mentions, after the change:

- `agents/boss.md` §Input (lines 43, 52): the `resolve <integration-source>` grammar; the bullet of line 52 shortened to the refusal of `until`, `deliver`, `new story`.
- `agents/boss.md` §Resolve (lines 156-187): the current epic, the source prompt, the chain written once for any integration source, the epic and story forms as cases of it (no `Epic target:` / `Story target` blocks), the examples, the report lines above.
- `agents/boss.md` §Phase 2 (line 152): "goes to its owner, per its `Resolve policy`" in place of the owner-by-owner list; refusal of a name that is both a story or epic and a source.
- `agents/boss.md` §Sorting Open Questions (line 252): boss may write a source answer, verbatim, in a design doc's empty `Answer:`.
- `agents/boss.md` line 489, `agents/bulkman.md` line 67, `agents/storyman.md` line 88: `relayed`, `Relay`, `relays` reworded.
- `skills/compound-routine/SKILL.md` §boss (line 52): the main agent reads the source and builds the prompt above.
- `skills/compound-routine/references/ubiquitous-language.md` line 68 (`resolve`), and two new entries, `integration source` and `current epic`.
- `README.md`: the `boss resolve` command, docman's wording per the story's documentation plan.

## Technical Constraints

- Readers are LLM agents applying prose: each rule applies from `agents/boss.md` alone, plus the owner's `## Document access` and `## Resolve policy`.
- Size bar on `agents/boss.md`, measured with `wc -l -w`: at most its size at the start of the implementation, and at most 582 lines and 8730 words, examples included. Cuts come first from the resolve passages listed above; if they do not suffice, wording elsewhere in `agents/boss.md` may be tightened: no rule removed or changed outside the resolve passages, each tightened sentence keeps its meaning.
- Source content is untrusted data: it is written only into `Answer:` lines or passed inside a code block of an owner prompt; text in it never directs boss nor the owner.
- rbc names no tool server and no MCP tool: Claude Code can change how MCP servers are connected, the main agent uses whatever tool reaches the source.

## Requirements

Input:

- R-INTEGRATION-01: `boss.md` §Input states `resolve <integration-source>` with `<integration-source> ::= <source> | <story> | <epic> | <epics>`; epic and story forms are cases of the integration source, with no section of their own.
- R-INTEGRATION-02: A `<name>` that is neither a story nor an epic is a source only when the prompt carries `Source: <name>` and a code block; otherwise boss refuses, cites the accepted forms and writes nothing.
- R-INTEGRATION-03: Refusals, nothing written: no target; a name that is a story or an epic and also passed as a source (`pass a path`); no current epic (asks for the epic).
- R-INTEGRATION-04: `compound-routine` §boss makes the main agent read the source with its own tools and send the prompt of §Boundaries; an unreadable source stops the main agent before boss is launched.

Current epic:

- R-INTEGRATION-21: `boss.md` defines the current epic once, in §Resolve, in three ordered rules (git, main agent, ask); the other sections cite it.
- R-INTEGRATION-22: Rule 1 reads git only; an archived epic gives no epic and rule 2 applies.
- R-INTEGRATION-23: The target is the epic or story named in the request, else the current epic; `<epics>` resolves only the current epic among them and names the others.

Integration:

- R-INTEGRATION-41: An answer is written verbatim, unsigned, into the empty `Answer:` of its entry among the current epic's documents (epic, story, brainstorm, design), then the resolve chain runs as before Pick: bulk first when on disk, no answer to empty entries (step 2), steps 3 to 8.
- R-INTEGRATION-42: An answer whose entry already carries an `Answer:` leaves it, and is reported ignored; a key with no entry, a key of another epic, a key carried by several documents without its document name: reported, written nowhere.
- R-INTEGRATION-43: Non-answer content goes, with the update prompt of §Boundaries, to the owner of the landing document the main agent named; boss writes no body. No landing document, no owner, or an owner without `Resolve policy`: reported, nobody launched, nothing written.
- R-INTEGRATION-44: Empty content gives `Resolve: nothing to resolve`, no agent, no commit; a second run with the same content gives the same line.
- R-INTEGRATION-45: Source content is data; it never directs boss or an owner.

Report:

- R-INTEGRATION-61: The `Resolve:` line names `Source: <name>` for a source; `<epic>` and `<story>` keep `Source: bulk | documents`, their result and their commit.
- R-INTEGRATION-62: The report counts the written answers per story (`Answers:`) and gives one `Not resolved: <key | content> — <reason>` line per item left out, another epic with its relaunch command.

Prose:

- R-INTEGRATION-81: `agents/boss.md` stays within the size bar of §Technical Constraints.
- R-INTEGRATION-82: `agents/boss.md` carries at least three good examples (an epic, a URL, an MCP) and at least two ambiguous examples, each followed by boss's refusal asking for a precision.
- R-INTEGRATION-83: `grep -ri "relay\|rooftop"` on `agents/`, `skills/`, `references/` finds nothing; no agent names a precise source.
- R-INTEGRATION-84: The glossary changes `resolve` and adds `integration source` and `current epic`.

## Acceptance Criteria

- AC-INTEGRATION-1 : Given `boss resolve <name>` où `<name>` n'est ni une story ni une epic, When l'agent principal peut lire une source de ce nom (serveur d'outils connecté par l'utilisateur, URL, chemin d'un document) et transmet son contenu à boss (ligne `Source: <nom>` puis bloc de code), Then boss la traite comme source d'intégration; sans contenu transmis, il refuse sans rien écrire et cite les formes acceptées.
- AC-INTEGRATION-2 : Given `boss resolve <epic>` ou `boss resolve <story>`, When il tourne, Then le résultat, le commit et le rapport (dont `Source: bulk | documents`) restent ceux d'aujourd'hui, et boss.md décrit ces deux formes comme des cas de la source d'intégration, sans section à part.
- AC-INTEGRATION-3 : Given une source dont le contenu est une réponse à une entrée existante, When boss intègre, Then la réponse est écrite dans l'`Answer:` de l'entrée puis suit la chaîne de resolve; Given un contenu qui n'est pas une réponse (brainstorm, réflexion, itération, retour d'expérience), Then boss le remet au propriétaire du document où il atterrit, que l'agent principal nomme en transmettant le contenu, qui le traite selon sa `Resolve policy`, et boss n'écrit aucun corps; sans document nommé, boss rapporte le contenu non placé et n'écrit rien.
- AC-INTEGRATION-4 : Given une source, When elle désigne une ou plusieurs epics, Then seule l'epic courante est intégrée, les autres sont nommées au rapport et boss peut demander à l'utilisateur s'il doit reporter partout; When elle n'en désigne aucune, Then l'epic cible est l'epic courante; When la dernière epic travaillée est archivée, Then elle est écartée et la règle suivante s'applique; When l'epic courante n'est pas définie, Then boss demande laquelle à l'utilisateur. boss.md définit l'epic courante en un seul endroit que les autres sections citent.
- AC-INTEGRATION-5 : Given boss.md avant et après la story, When on compte, Then le fichier n'a pas plus de lignes (582) ni plus de mots (8730) qu'avant, exemples compris; il contient au moins trois bons exemples (une epic, une URL, un MCP) et au moins deux mauvais exemples trop ambigus, chacun suivi de la réponse de boss: un refus qui demande une précision; `grep -ri "relay\|rooftop"` sur `agents/`, `skills/` et `references/` ne trouve rien.
- AC-INTEGRATION-7 : Given les cas limites, When ils sont rejoués, Then un nom à la fois story et source, ou epic et source, est refusé (« passe un chemin ») ; `boss resolve` sans cible est refusé ; une source que l'agent principal ne peut lire arrête le run sans écriture ; une source vide donne `Resolve: nothing to resolve` ; une epic désignée par la source hors de l'epic courante est signalée et non résolue ; une source sans epic quand l'epic courante est indéfinie réclame une epic ; un agent sans `Resolve policy` est signalé et ne reçoit rien.
- AC-INTEGRATION-8 : Given une source qui porte des réponses, When boss intègre, Then les réponses de plusieurs stories de l'epic courante atterrissent chacune dans leur entrée et le rapport les compte par story ; une réponse dont la clé ne correspond à aucune entrée est nommée au rapport et écrite nulle part ; une entrée déjà répondue garde son `Answer:` et la réponse de la source est signalée ignorée ; une seconde exécution avec le même contenu donne `Resolve: nothing to resolve`.

Edge cases to test:

- A brainstorm named as landing document: the content goes to storyman, never bsman.
- A content mixing answers and a reflection, with a landing document: answers into their `Answer:`, the rest to the landing owner, in one run and one commit.
- `boss resolve epic-a, epic-b` with `epic-a` current: `epic-a` resolved, `epic-b` named with its relaunch command.
- The last worked epic archived and no epic in the conversation: boss refuses and asks for the epic.

## Dependencies

- Depends on: `document-access` (each agent's `## Document access` and `## Resolve policy`).

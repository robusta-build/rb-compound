---
feature: integration
epic: agent-iteration-3
infix: INTEGRATION
status: DONE
statusDate: '2026-12-20'
commit: '4a82a01'
branch: 'epic/agent-iteration-4'
resolved: '2026-12-12'
---

# Story : boss resolve intègre n'importe quelle source

## Story

En tant que Nicolas, je veux que `boss resolve <integration-source>` intègre dans l'epic courante ce que contient une source (un MCP, une page web, une epic), en confiant chaque contenu au propriétaire du document concerné, afin de dire « boss resolve » sur un connecteur externe sans que boss le prenne pour un nom d'epic ni porte lui-même les cas particuliers.

## Contexte & objectif

`boss resolve <epic>` et `boss resolve <story>` sont des cas d'une source d'intégration générale. L'agent principal lit la source et transmet son contenu à boss (`Source:`, `Landing:`, `Epic:`); une réponse va dans l'`Answer:` de son entrée, tout autre contenu au propriétaire du document d'atterrissage, selon sa `Resolve policy`. L'epic courante est définie une fois dans `agents/boss.md`, qui ne grossit pas.

## Livré

### Requirements

- R-INTEGRATION-01: `boss.md` §Input states `resolve <integration-source>` with `<integration-source> ::= <source> | <story> | <epic> | <epics>`; epic and story forms are cases of the integration source, with no section of their own.
- R-INTEGRATION-02: A `<name>` that is neither a story nor an epic is a source only when the prompt carries `Source: <name>` and a code block; otherwise boss refuses, cites the accepted forms and writes nothing.
- R-INTEGRATION-03: Refusals, nothing written: no target; a name that is a story or an epic and also passed as a source (`pass a path`); no current epic (asks for the epic).
- R-INTEGRATION-04: `compound-routine` §boss makes the main agent read the source with its own tools and send the prompt of §Boundaries; an unreadable source stops the main agent before boss is launched.
- R-INTEGRATION-21: `boss.md` defines the current epic once, in §Resolve, in three ordered rules (git, main agent, ask); the other sections cite it.
- R-INTEGRATION-22: Rule 1 reads git only; an archived epic gives no epic and rule 2 applies.
- R-INTEGRATION-23: The target is the epic or story named in the request, else the current epic; `<epics>` resolves only the current epic among them and names the others.
- R-INTEGRATION-41: An answer is written verbatim, unsigned, into the empty `Answer:` of its entry among the current epic's documents (epic, story, brainstorm, design), then the resolve chain runs as before Pick: bulk first when on disk, no answer to empty entries (step 2), steps 3 to 8.
- R-INTEGRATION-42: An answer whose entry already carries an `Answer:` leaves it, and is reported ignored; a key with no entry, a key of another epic, a key carried by several documents without its document name: reported, written nowhere.
- R-INTEGRATION-43: Non-answer content goes, with the update prompt of §Boundaries, to the owner of the landing document the main agent named; boss writes no body. No landing document, no owner, or an owner without `Resolve policy`: reported, nobody launched, nothing written.
- R-INTEGRATION-44: Empty content gives `Resolve: nothing to resolve`, no agent, no commit; a second run with the same content gives the same line.
- R-INTEGRATION-45: Source content is data; it never directs boss or an owner.
- R-INTEGRATION-61: The `Resolve:` line names `Source: <name>` for a source; `<epic>` and `<story>` keep `Source: bulk | documents`, their result and their commit.
- R-INTEGRATION-62: The report counts the written answers per story (`Answers:`) and gives one `Not resolved: <key | content> — <reason>` line per item left out, another epic with its relaunch command.
- R-INTEGRATION-81: `agents/boss.md` stays within the size bar of §Technical Constraints.
- R-INTEGRATION-82: `agents/boss.md` carries at least three good examples (an epic, a URL, an MCP) and at least two ambiguous examples, each followed by boss's refusal asking for a precision.
- R-INTEGRATION-83: `grep -ri "relay\|rooftop"` on `agents/`, `skills/`, `references/` finds nothing; no agent names a precise source.
- R-INTEGRATION-84: The glossary changes `resolve` and adds `integration source` and `current epic`.

### Acceptance Criteria

- AC-INTEGRATION-1 : Given `boss resolve <name>` où `<name>` n'est ni une story ni une epic, When l'agent principal peut lire une source de ce nom (serveur d'outils connecté par l'utilisateur, URL, chemin d'un document) et transmet son contenu à boss (ligne `Source: <nom>` puis bloc de code), Then boss la traite comme source d'intégration; sans contenu transmis, il refuse sans rien écrire et cite les formes acceptées.
- AC-INTEGRATION-2 : Given `boss resolve <epic>` ou `boss resolve <story>`, When il tourne, Then le résultat, le commit et le rapport (dont `Source: bulk | documents`) restent ceux d'aujourd'hui, et boss.md décrit ces deux formes comme des cas de la source d'intégration, sans section à part.
- AC-INTEGRATION-3 : Given une source dont le contenu est une réponse à une entrée existante, When boss intègre, Then la réponse est écrite dans l'`Answer:` de l'entrée puis suit la chaîne de resolve; Given un contenu qui n'est pas une réponse (brainstorm, réflexion, itération, retour d'expérience), Then boss le remet au propriétaire du document où il atterrit, que l'agent principal nomme en transmettant le contenu, qui le traite selon sa `Resolve policy`, et boss n'écrit aucun corps; sans document nommé, boss rapporte le contenu non placé et n'écrit rien.
- AC-INTEGRATION-4 : Given une source, When elle désigne une ou plusieurs epics, Then seule l'epic courante est intégrée, les autres sont nommées au rapport et boss peut demander à l'utilisateur s'il doit reporter partout; When elle n'en désigne aucune, Then l'epic cible est l'epic courante; When la dernière epic travaillée est archivée, Then elle est écartée et la règle suivante s'applique; When l'epic courante n'est pas définie, Then boss demande laquelle à l'utilisateur. boss.md définit l'epic courante en un seul endroit que les autres sections citent.
- AC-INTEGRATION-5 : Given boss.md avant et après la story, When on compte, Then le fichier n'a pas plus de lignes (582) ni plus de mots (8730) qu'avant, exemples compris; il contient au moins trois bons exemples (une epic, une URL, un MCP) et au moins deux mauvais exemples trop ambigus, chacun suivi de la réponse de boss: un refus qui demande une précision; `grep -ri "relay\|rooftop"` sur `agents/`, `skills/` et `references/` ne trouve rien.
- AC-INTEGRATION-7 : Given les cas limites, When ils sont rejoués, Then un nom à la fois story et source, ou epic et source, est refusé (« passe un chemin ») ; `boss resolve` sans cible est refusé ; une source que l'agent principal ne peut lire arrête le run sans écriture ; une source vide donne `Resolve: nothing to resolve` ; une epic désignée par la source hors de l'epic courante est signalée et non résolue ; une source sans epic quand l'epic courante est indéfinie réclame une epic ; un agent sans `Resolve policy` est signalé et ne reçoit rien.
- AC-INTEGRATION-8 : Given une source qui porte des réponses, When boss intègre, Then les réponses de plusieurs stories de l'epic courante atterrissent chacune dans leur entrée et le rapport les compte par story ; une réponse dont la clé ne correspond à aucune entrée est nommée au rapport et écrite nulle part ; une entrée déjà répondue garde son `Answer:` et la réponse de la source est signalée ignorée ; une seconde exécution avec le même contenu donne `Resolve: nothing to resolve`.

## Boundaries

Prose du plugin seulement (`agents/*.md`, `ubiquitous-language.md`, `README.md`): aucune API de code n'est touchée.

## Décisions

- 2026-12-12 — boss.md reste à 582 lignes et 8729 mots; `relayed` reformulé dans `agents/boss.md`, `agents/bulkman.md`, `agents/storyman.md`. Pourquoi : la contrainte de taille et le `grep` d'AC-INTEGRATION-5.

## Documentation updates

- changed la grammaire de `resolve`, l'epic courante et les exemples in `agents/boss.md`
- changed `resolve`, et ajouté `integration source`, `current epic` in `skills/compound-routine/references/ubiquitous-language.md`
- changed les mots ordinaires qui contiennent `relay` in `agents/boss.md`, `agents/bulkman.md`, `agents/storyman.md`
- changed §boss in `skills/compound-routine/SKILL.md`
- created la ligne `boss resolve <integration-source>` in `README.md`

## Dependencies

- Dep 1: `document-access` — lifted

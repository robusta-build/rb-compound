---
lastUpdate: '2026-12-02'
feature: epic-story-deps
infix: EPICSTORYDEPS
status: IMPLEMENTED
statusDate: '2026-12-02'
commit: '843782d'
sources: '[story](epic-story-deps.story.md), [brainstorm](epic-story-deps.brainstorm.md), [epic](../agent-iteration.epic.md)'
---

# Design: the dependsOn of an epic accepts story slugs

Status note: validated by boss atw

## Goal

An item of an epic `dependsOn` is an epic id or a story slug. `agents/epicman.md` §Dependencies states how an item resolves and the 2-item writing rule; `agents/boss.md` §pmf Pick applies that resolution to unblock an epic and names the unsatisfied items. These two agent texts are the implementation; no Go changes. Why: [story](epic-story-deps.story.md).

## Boundaries

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: the packages of the plugin. No loop.

  package `agents` [modified: boss §pmf Pick]
      │ read (resolution rule)
      ↓
  package `agents` [modified: epicman §Dependencies]
      │ read (§Frontmatter: status words, key grammar)
      ↓
  package `skills` [modified: compound-routine references]
```

An agent's API is its prompt and its final message. The types below are reading rules in prose, not code. Module `go` is unchanged: `slugListPattern` in `go/internal/frontmatter/schema.go` already accepts any item without space or comma on an `.epic`, and `go/internal/harness` never reads an epic `dependsOn`; its `storyIndex.find` and `delivered` are the model the text copies.

### library API of package `agents` (epicman §Dependencies) — modified

Client code: `rbc:boss` §pmf Pick, and epicman itself when it writes the key or a dependency Proposition. boss reads epicman's rule, never the reverse.

Types:

```ts
type Item = string;  // an epic id or a feature slug, as written in `dependsOn`
type ItemState = "satisfied" | "waiting" | "not found" | "ambiguous";
type ResolvedItem = {
  item: Item;
  kind?: "epic" | "story";  // absent when not found or ambiguous
  state: ItemState;
  epic?: string;            // story kind: the epic holding the story, for cycles
};
```

Interfaces:

```ts
interface DependencyResolver {
  /** epic lookup first, then story lookup; never fails, a miss is a state */
  resolve(item: Item): ResolvedItem;
}

interface DependencyWriter {
  /** the waits the epic names, reduced to one item per other epic; more than 2 only when more than 2 other epics remain */
  write(waits: Item[]): Item[];
}
```

Resolution rule, stated once in epicman §Dependencies:

- Epic lookup, unchanged: `features/**/<item>/*.epic.md`, `__done/` included for this glob only, the `epic` value confirmed. A match reads as the epic, even when a story carries the same slug. Satisfied when the epic is done (under `__done/`, or its To do lists no item), else waiting.
- Story lookup, only without an epic match: `features/**/<item>/<item>.story.md`, `__done/` and `__future/` included, `__chore/` excluded. One file outside `__done/`: that file decides. Several outside `__done/`: ambiguous. None outside, one or more under `__done/`: archived. None: not found.
- A story item is satisfied when archived, or when its status, read per `skills/compound-routine/SKILL.md` §Frontmatter, is SUBMITTED, LANDED or DONE; any other status is waiting. The To do order of the other epic is not checked.
- The epic of a story is the nearest folder above the story's folder that holds an `*.epic.md`. A story item adds the edge `<this epic> → <that epic>` to the `dependsOn` graph; a story under no epic adds none.

Writing rule, same in the key and in the Proposition of an Open Question on a dependency:

- First, one item per other epic. B needs a chain of stories of A: the last story needed in the order of A's To do, never the list. B needs A whole: the epic id, never its stories.
- An item already implied by another is not written: the id of A next to a story of A, or a story of A next to a later story of A.
- At most 2 items once reduced. When more than 2 other epics remain, epicman writes them all, never cuts a real wait, and reports it.

Report: the `Dependencies:` block of the final message gains four lines, written when the lookup or the reduction meets them at write time:

```
- expected story not written yet: <slug>
- ambiguous story, several files outside __done: <slug>
- dependency on an archived story, satisfied: <slug>
- more than 2 dependencies: <items>
```

### CLI API of package `agents` (boss §pmf Pick) — modified

Client code: Nicolas, who reads the refusal and the blocked line; README `boss` alone describes it.

```
boss            runs the epic that Pick gives
boss <epic>     runs that epic, refused when blocked
  stdout  boss refused: <epic> waits for <items>.
          pmf: no unblocked epic — <epic> waits for <items>[; …]
          pmf: no epic left.                                   (unchanged)
  <items> the unsatisfied items, in `dependsOn` order, joined by ", ";
          each `<item>`, `<item> (not found)` or `<item> (ambiguous)`
```

Pick rule:

- Each item resolves as epicman §Dependencies says.
- An epic is unblocked when it is not done, lies on no `dependsOn` cycle, and every item is satisfied: an epic id and a story of the same epic must both hold.
- A cycle runs through epic items and through the edges of story items; B waiting for a story of B is a cycle on B alone.
- Pick reads the files once, at the start of a run. A story reopened after an epic started does not stop that epic; the next Pick reads it waiting.

Pseudo client code, Pick in boss:

```ts
const resolved = epic.dependsOn.map(item => resolver.resolve(item));
const waits = resolved.filter(r => r.state !== "satisfied");
const unblocked = !done(epic) && !onCycle(epic, resolved) && waits.length === 0;
if (!unblocked) print(`${epic.id} waits for ${waits.map(label).join(", ")}`);
```

## Technical Constraints

- Pick and the writing rule are agent prose: no executable resolves an epic `dependsOn`. The only tool check is `rbc frontmatter check`, which validates the list grammar, never the kinds nor the 2-item limit.
- The story lookup copies `storyIndex.find` (`go/internal/harness/stories.go`) and its folders, so a slug resolves the same way in an epic and in a story `dependsOn`.

## Requirements

Resolution (epicman §Dependencies):

- R-EPICSTORYDEPS-01: An item of an epic `dependsOn` is an epic id or a story slug; the epic lookup runs first, and a match reads as the epic.
- R-EPICSTORYDEPS-02: Without an epic match, the story lookup covers `features/`, `__done/` and `__future/`; one file outside `__done/` decides, several outside `__done/` read ambiguous, files only under `__done/` read archived, none reads not found.
- R-EPICSTORYDEPS-03: A story item is satisfied when archived or SUBMITTED, LANDED or DONE; otherwise waiting; the To do order of the other epic is never checked.
- R-EPICSTORYDEPS-04: A story item adds an edge to the epic whose folder holds the story, for cycle detection; a story under no epic adds none.
- R-EPICSTORYDEPS-05: epicman's `Dependencies:` report names a story not written yet, an ambiguous story, an archived story and a `dependsOn` of more than 2 items, one line each.

Pick (boss §pmf):

- R-EPICSTORYDEPS-21: An epic is unblocked when it is not done, on no cycle, and every item, epic or story, is satisfied.
- R-EPICSTORYDEPS-22: `boss refused:` and `pmf: no unblocked epic` name the unsatisfied items in `dependsOn` order, suffixed `(not found)` or `(ambiguous)` when so.
- R-EPICSTORYDEPS-23: Pick reads once per run; a reopened story never stops an epic already running.

Writing rule (epicman):

- R-EPICSTORYDEPS-41: In an epic `dependsOn` and in the Proposition of an Open Question on a dependency, epicman writes one item per other epic: its last needed story in that epic's To do order, or the epic id. At most 2 items; more only when more than 2 other epics remain, all written and reported.
- R-EPICSTORYDEPS-42: The 2-item limit is a writing rule: `rbc frontmatter check` keeps accepting any list of items without space or comma, mixed kinds and more than 2 items included.

Plugin:

- R-EPICSTORYDEPS-61: Module `go` is unchanged; the only Go addition is a `schema_test.go` case pinning an epic `dependsOn` of 3 mixed items as valid.

## Acceptance Criteria

- AC-EPICSTORYDEPS-1 : Given une epic B dont le `dependsOn` nomme une story de l'epic A, When Pick cherche l'epic suivante, Then B est débloquée dès que cette story est SUBMITTED, LANDED ou DONE, même si A compte encore des items À faire.
- AC-EPICSTORYDEPS-2 : Given une epic B qui attend une story de A encore ACTIVE, ou rouverte après avoir été SUBMITTED, When Pick cherche l'epic suivante, Then B est bloquée et le message nomme la story attendue ; une B déjà lancée n'est pas arrêtée.
- AC-EPICSTORYDEPS-3 : Given une story attendue introuvable dans le dépôt, ou dont le slug est porté par deux fichiers story hors `__done`, When Pick la résout, Then B se lit bloquée, et le message nomme l'ambiguïté dans le second cas.
- AC-EPICSTORYDEPS-4 : Given un `dependsOn` d'epic mêlant ids d'epic et slugs de story, When `rbc frontmatter check` le lit, Then il est valide, y compris au-delà de 2 items.
- AC-EPICSTORYDEPS-5 : Given epicman écrit le `dependsOn` d'une epic, ou la Proposition d'une OQ sur une dépendance, When B n'a besoin que d'une chaîne de stories de A, Then il écrit au plus 2 items et nomme la dernière story nécessaire, dans l'ordre de À faire de A.
- AC-EPICSTORYDEPS-6 : Given un item qui est à la fois un id d'epic et un slug de story, When il est résolu, Then il se lit comme l'epic ; un item sans id d'epic correspondant et avec un slug de story se lit comme cette story.
- AC-EPICSTORYDEPS-7 : Given les cas limites, When ils sont rejoués, Then une story de A livrée dans le désordre débloque B sans contrôle de l'ordre ; une story attendue archivée sous `__done` ou rangée sous `__future` est résolue par son statut ; un `dependsOn` qui mêle l'id de A et une story de A reste bloqué tant que A n'est pas faite (les deux items doivent tenir) ; un cycle entre epics via des stories, y compris B qui attend une story de B, se lit comme un cycle `dependsOn`.

Edge cases to test:

- B waits for the third story of A, SUBMITTED while the second is still ACTIVE: B is unblocked.
- B waits for a story archived under `__done/`: satisfied; a story under `__future/` ACTIVE: waiting.
- B lists `A` and a SUBMITTED story of A while A's To do still lists an item: blocked, the message names `A` only.
- B waits for a story of B: cycle on B alone; A waits for a story of B and B for a story of A: cycle on both.
- A story of A goes back from SUBMITTED to ACTIVE: the next Pick reads B blocked; a run already on B goes on.
- One slug in two story files outside `__done/`: `<slug> (ambiguous)`; one outside and one under `__done/`: the outside file decides.
- An epic id that is also a story slug: resolved as the epic, the story's status ignored.
- The writing rule (AC-EPICSTORYDEPS-5) is checked by reading `agents/epicman.md`, and by replaying the seven-story Proposition of 2026-12-02: one item, the last story.
- B needs stories of 3 other epics: 3 items, one per epic, and the `- more than 2 dependencies:` report line.

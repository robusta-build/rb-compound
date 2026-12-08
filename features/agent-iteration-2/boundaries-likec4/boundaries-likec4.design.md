---
lastUpdate: '2026-12-08'
feature: boundaries-likec4
infix: BOUNDARYMAP
status: IMPLEMENTED
statusDate: '2026-12-08'
commit: 'e9579d6'
sources: '[story](boundaries-likec4.story.md), [brainstorm](boundaries-likec4.brainstorm.md), [epic](../agent-iteration-2.epic.md)'
---

# Design: Boundaries as a LikeC4 figure and a definitions list

Status note: validated by boss atw

## Goal

The `## Boundaries` section of a story, a design and an epic opens with a fenced `likec4` block instead of an ASCII figure, followed by one definition per boundary created, modified or deleted, each keeping its TypeScript block. The notation lives in skill `boundaries` with one canonical sample; skill `schematic` loses pattern I; the three templates point to the new format. Prose only: no Go change, no test, no `.c4` file, no tool. Why: [story](boundaries-likec4.story.md).

## Boundaries

```likec4
specification {
  element package
  tag modified
}
model {
  agents = package
  references = package {
    #modified
  }
  boundaries = package {
    #modified
  }
  schematic = package {
    #modified
  }
  agents -> references 'library'
  agents -> boundaries 'library'
  agents -> schematic 'library'
  references -> boundaries 'library'
}
```

Zoom: the packages of app `rbc`. A skill's API is its `description` (what triggers a load) and the body it loads; a template's API is the placeholder text an agent follows. Package `agents` is unchanged: storyman, designman, bsman and epicman write the section, tddman and codebot implement from it. The arrows `boundaries -> schematic` (pattern I) and `references -> schematic` (epic template) disappear.

- library API of package `boundaries` in app `rbc` — modified

Types, the format the skill imposes on a `## Boundaries` section:

```ts
type ElementKind = 'app' | 'module' | 'package' | 'external';
type Change = 'new' | 'modified' | 'deleted';        // a LikeC4 tag; no tag = unchanged, drawn only to read an arrow
type ApiKind = 'library' | 'CLI' | 'HTTP' | 'MCP';   // the title of every arrow
type Definition = {
  kind: ApiKind;
  owner: string;     // `module billing`, `package invoices in module billing`
  change: Change;
  body: string;      // TS blocks at sketch or full zoom; CLI/HTTP/MCP signature; for `deleted`, the reason only
};
type BoundariesSection =
  | { noApi: string }                                    // one line, no figure, no definition
  | { figure?: LikeC4Block; definitions: Definition[] }; // figure absent when no arrow is left to draw
```

Interfaces:

```ts
interface BoundariesSkill {
  /** adds: opened by a LikeC4 overview figure, then one definition per boundary created, modified or deleted */
  description(): string;
  /** sections, in order: Vocabulary, No fixed structure, Overview figure (LikeC4, canonical sample),
      Definitions (replaces The block), Two zooms, PseudoCode, Sketch limitation, Types, Interfaces,
      Client code, Other kinds, Guardrails, In Compound */
  body(): string;
}
```

Canonical sample, the one the skill carries, checked with the `likec4` CLI (§Technical Constraints):

```likec4
specification {
  element app
  element module
  element package
  element external
  tag new
  tag modified
  tag deleted
}
model {
  cli = app {
    #modified
  }
  web = app
  race-history = module {
    #new
  }
  core = module {
    #modified
  }
  legacy-stats = module {
    #deleted
  }
  fia = external 'FIA results API'
  cli -> race-history 'library'
  cli -> legacy-stats 'library'
  web -> core 'library'
  race-history -> core 'library'
  core -> fia 'HTTP'
}
```

In an epic, a tagged element names the stories that change it in its description, on the line after its tag: `description 'race-results, last-race-run'`.

Client code, a story section written by storyman after the change:

````md
- library API of module `legacy-stats` — deleted: last-race-run replaces it
- HTTP API of module `core` — modified

```
GET /races/{id}/results   200 RaceResult[] | 404
```
````

- library API of package `schematic` in app `rbc` — modified

```ts
interface SchematicSkill {
  /** "a dependency map between apps, modules and packages" leaves the list of figures */
  description(): string;
  /** Repertoire: eight patterns, A to H; one line redirects a dependency map to the LikeC4 figure of skill `boundaries`.
      references/patterns.md: section `I — A dependency map` deleted */
  body(): string;
}
```

- library API of package `references` in app `rbc` — modified

```ts
interface Templates {
  /** story.template.md, ACTIVE and SUBMITTED: the LikeC4 figure and the definitions of skill `boundaries`,
      full zoom by default; no API touched → one line */
  storyBoundaries(): string;
  /** design.template.md: same, created, modified or deleted contracts with errors and invariants */
  designBoundaries(): string;
  /** epic.template.md: same figure, sketch zoom by default, tagged boxes naming their stories;
      the citation of skill `schematic`, pattern I, leaves */
  epicBoundaries(): string;
}
```

## Technical Constraints

- LikeC4 syntax checked at design time with the CLI `likec4` 1.61.1 (`validate`, `export json`) on the samples above, outside the repo. Observed: an id may contain `-`; the title defaults to the id; a block without `views` gets a generated `index` view; an undeclared tag or an unknown element fails validation. The plugin ships no LikeC4 tool and no script.
- The rules of skill `schematic` (80 columns, fence with no language) do not apply to a `likec4` block.
- `go/internal/harness/doc.go` checks only that a `## Boundaries` title exists in a story and a design; a definition opened by a bullet instead of a `###` title breaks no check. `go test ./...` in `go/` stays green, no test file changes.

## Requirements

Skill `boundaries`:

- R-BOUNDARYMAP-01: The overview figure of a `## Boundaries` section is one fenced `likec4` block inside the document, never ASCII, never a `.c4` file; the section `## Overview figure` of `skills/boundaries/SKILL.md` carries the canonical sample of §Boundaries and no `views` block.
- R-BOUNDARYMAP-02: Elements are of kind `app`, `module`, `package`, or `external` for a client or an API outside the project (a human at a CLI, a third-party HTTP API), always untagged, its title the real name; a changed element carries the tag `#new`, `#modified` or `#deleted`; an untagged element is unchanged, drawn only to read an arrow.
- R-BOUNDARYMAP-03: An element's id is its real name in the code; when that name is not a LikeC4 identifier (dots, slashes), the id is camelCase and the title carries the real name.
- R-BOUNDARYMAP-04: An arrow goes from client code to the API it uses, titled with the API kind: `library`, `CLI`, `HTTP` or `MCP`. One zoom per figure, no loop, nothing points into an app.
- R-BOUNDARYMAP-05: The figure opens the section when at least one arrow reaches a changed element; otherwise the section is the definitions alone.
- R-BOUNDARYMAP-06: Section `## Definitions` replaces `## The block`: one bullet per boundary created, modified or deleted, head line `- <kind> API of <app|module|package> `<name>` — new | modified | deleted`, its fences unindented below it at the zoom chosen. A read-only boundary is never a definition.
- R-BOUNDARYMAP-07: A deleted boundary is drawn tagged `#deleted`; its definition ends its head line with `: <reason>` and carries no TS block.
- R-BOUNDARYMAP-08: A CLI, HTTP or MCP definition carries its signature (invocation, exit codes, stdout; method, path, body, statuses; tool, input, output), its arrow carries the kind.
- R-BOUNDARYMAP-09: A section whose document touches no API is one line saying so, with no figure and no definition.
- R-BOUNDARYMAP-10: A boundary LikeC4 cannot express is a Gap in the `open-question` format, and the figure omits it. A function of one package with no relation to draw is a definition the figure omits, not a Gap.
- R-BOUNDARYMAP-11: In an epic, the figure is the same LikeC4 block; each tagged element names the stories that change it in its `description`.
- R-BOUNDARYMAP-12: A document written before this story keeps its ASCII figure until a run changes its `## Boundaries` section; that run rewrites the figure in LikeC4.
- R-BOUNDARYMAP-13: The skill's `description` names the LikeC4 overview figure and the definitions; the term "overview figure" stays, so `agents/epicman.md` and `rb-compound.archi.md` remain true.

Templates:

- R-BOUNDARYMAP-21: `references/storyman/story.template.md`, ACTIVE and SUBMITTED: the Boundaries placeholder names the LikeC4 figure and the definitions of skill `boundaries`, full zoom by default, the one-line case kept.
- R-BOUNDARYMAP-22: `references/designman/design.template.md`: the Boundaries placeholder names the LikeC4 figure and the definitions, created, modified or deleted contracts, with errors and invariants.
- R-BOUNDARYMAP-23: `references/epicman/epic.template.md`: the Boundaries placeholder names the LikeC4 figure of skill `boundaries`, sketch zoom, tagged elements naming their stories; the citation of `rbc:schematic` pattern I leaves. The edit applies to the file as lean-epic left it.

Skill `schematic`:

- R-BOUNDARYMAP-41: Pattern I leaves `skills/schematic/SKILL.md` (repertoire of eight, description without "dependency map") and `skills/schematic/references/patterns.md`; one line of the repertoire sends a dependency map between apps, modules and packages to the LikeC4 figure of skill `boundaries`.

Scope:

- R-BOUNDARYMAP-61: No Go file, no test, no `.c4` file, no dependency changes; existing documents are not migrated.

## Acceptance Criteria

- AC-BOUNDARYMAP-1 : Given une story, un design ou un epic avec une frontière créée, modifiée ou supprimée, When on lit sa section Boundaries, Then le schéma est un bloc de code ```likec4 dans le document (pas de fichier `.c4` à côté), et non de l'ASCII, suivi d'une liste de définitions des frontières créées, modifiées ou supprimées ; chaque définition garde le bloc TypeScript de sa frontière (types, interfaces, signatures) ; une frontière en lecture seule peut être dessinée comme inchangée pour lire les flèches, jamais listée.
- AC-BOUNDARYMAP-2 : Given les cas limites suivants, When ils sont rejoués, Then chacun donne le résultat attendu, aucun test n'est modifié et la suite reste verte :
  - une story qui ne touche aucune API : la section tient en une ligne qui le dit, sans schéma ni liste ;
  - une frontière supprimée : la boîte est dessinée, marquée supprimée, et la liste la nomme avec la raison ;
  - une frontière en lecture seule (code client d'une API inchangée) : absente de la liste ;
  - une frontière de type CLI, HTTP ou MCP : la flèche porte le type, la liste porte la signature (invocation, route, outil) ;
  - une frontière que le LikeC4 ne sait pas dessiner : elle devient un Gap et le schéma l'omet ;
  - une fonction isolée d'un package, sans relation à dessiner : une entrée de liste, le schéma l'omet, ce n'est pas un Gap ;
  - un document écrit avant cette story avec une figure ASCII : la figure n'est remplacée que si sa section Boundaries change.
- AC-BOUNDARYMAP-3 : Given un epic, When on lit sa section Boundaries, Then la figure d'ensemble est le même schéma LikeC4, les boîtes touchées nommant leurs stories, et le skill ne garde pas deux formats.

Edge cases to test:

- A CLI used by a human, or a third-party HTTP API: drawn as an `external` element, untagged.
- A Java package or a TypeScript folder whose real name holds dots or slashes: camelCase id, real name as title.
- A section whose only change is a deleted boundary: the figure is drawn, the element tagged `#deleted`.

## Dependencies

- Depends on: lean-epic, which rewrites `references/epicman/epic.template.md` (Done and To do); R-BOUNDARYMAP-23 edits the Boundaries placeholder of the file it leaves.

---
feature: boundaries-likec4
infix: BOUNDARYMAP
status: DONE
statusDate: '2026-12-10'
commit: '6e517a1'
branch: 'epic/agent-iteration'
reintegration: '2026-12-08'
---
# Story : Boundaries en LikeC4

## Story

En tant que Nicolas, je veux que la section Boundaries d'une story, d'un design ou d'un epic soit un schéma LikeC4 suivi d'une liste de définitions, afin de lire moins de texte et d'avoir un schéma qui se rend.

## Contexte & objectif

Les designs pèsent de 40 à 45 Ko et sont relus à chaque tour ; l'ASCII des Boundaries y tient une bonne part. Le schéma LikeC4 est un bloc de code dans le document, suivi d'une liste de définitions qui ne garde que ce que la story change. Périmètre : un format de section dans des fichiers de prose du plugin, sans rendu, CLI, fichier `.c4` ni script de validation.

## Livré

### Requirements

- R-BOUNDARYMAP-01 : The overview figure of a `## Boundaries` section is one fenced `likec4` block inside the document, never ASCII, never a `.c4` file; the section `## Overview figure` of `skills/boundaries/SKILL.md` carries the canonical sample of §Boundaries and no `views` block.
- R-BOUNDARYMAP-02 : Elements are of kind `app`, `module`, `package`, or `external` for a client or an API outside the project (a human at a CLI, a third-party HTTP API), always untagged, its title the real name; a changed element carries the tag `#new`, `#modified` or `#deleted`; an untagged element is unchanged, drawn only to read an arrow.
- R-BOUNDARYMAP-03 : An element's id is its real name in the code; when that name is not a LikeC4 identifier (dots, slashes), the id is camelCase and the title carries the real name.
- R-BOUNDARYMAP-04 : An arrow goes from client code to the API it uses, titled with the API kind: `library`, `CLI`, `HTTP` or `MCP`. One zoom per figure, no loop, nothing points into an app.
- R-BOUNDARYMAP-05 : The figure opens the section when at least one arrow reaches a changed element; otherwise the section is the definitions alone.
- R-BOUNDARYMAP-06 : Section `## Definitions` replaces `## The block`: one bullet per boundary created, modified or deleted, head line `- <kind> API of <app|module|package> `<name>` — new | modified | deleted`, its fences unindented below it at the zoom chosen. A read-only boundary is never a definition.
- R-BOUNDARYMAP-07 : A deleted boundary is drawn tagged `#deleted`; its definition ends its head line with `: <reason>` and carries no TS block.
- R-BOUNDARYMAP-08 : A CLI, HTTP or MCP definition carries its signature (invocation, exit codes, stdout; method, path, body, statuses; tool, input, output), its arrow carries the kind.
- R-BOUNDARYMAP-09 : A section whose document touches no API is one line saying so, with no figure and no definition.
- R-BOUNDARYMAP-10 : A boundary LikeC4 cannot express is a Gap in the `open-question` format, and the figure omits it. A function of one package with no relation to draw is a definition the figure omits, not a Gap.
- R-BOUNDARYMAP-11 : In an epic, the figure is the same LikeC4 block; each tagged element names the stories that change it in its `description`.
- R-BOUNDARYMAP-12 : A document written before this story keeps its ASCII figure until a run changes its `## Boundaries` section; that run rewrites the figure in LikeC4.
- R-BOUNDARYMAP-13 : The skill's `description` names the LikeC4 overview figure and the definitions; the term "overview figure" stays, so `agents/epicman.md` and `rb-compound.archi.md` remain true.
- R-BOUNDARYMAP-21 : `references/storyman/story.template.md`, ACTIVE and SUBMITTED: the Boundaries placeholder names the LikeC4 figure and the definitions of skill `boundaries`, full zoom by default, the one-line case kept.
- R-BOUNDARYMAP-22 : `references/designman/design.template.md`: the Boundaries placeholder names the LikeC4 figure and the definitions, created, modified or deleted contracts, with errors and invariants.
- R-BOUNDARYMAP-23 : `references/epicman/epic.template.md`: the Boundaries placeholder names the LikeC4 figure of skill `boundaries`, sketch zoom, tagged elements naming their stories; the citation of `rbc:schematic` pattern I leaves. The edit applies to the file as lean-epic left it.
- R-BOUNDARYMAP-41 : Pattern I leaves `skills/schematic/SKILL.md` (repertoire of eight, description without "dependency map") and `skills/schematic/references/patterns.md`; one line of the repertoire sends a dependency map between apps, modules and packages to the LikeC4 figure of skill `boundaries`.
- R-BOUNDARYMAP-61 : No Go file, no test, no `.c4` file, no dependency changes; existing documents are not migrated.

### Acceptance Criteria

- AC-BOUNDARYMAP-1 : Given une story, un design ou un epic avec une frontière créée, modifiée ou supprimée, When on lit sa section Boundaries, Then le schéma est un bloc de code ```likec4 dans le document (pas de fichier `.c4` à côté), et non de l'ASCII, suivi d'une liste de définitions des frontières créées, modifiées ou supprimées ; chaque définition garde le bloc TypeScript de sa frontière (types, interfaces, signatures) ; une frontière en lecture seule peut être dessinée comme inchangée pour lire les flèches, jamais listée.
- AC-BOUNDARYMAP-2 : Given les cas limites suivants, When ils sont rejoués, Then chacun donne le résultat attendu, aucun test n'est modifié et la suite reste verte :
- AC-BOUNDARYMAP-3 : Given un epic, When on lit sa section Boundaries, Then la figure d'ensemble est le même schéma LikeC4, les boîtes touchées nommant leurs stories, et le skill ne garde pas deux formats.

## Boundaries

Aucune API touchée : des fichiers de prose du plugin (skills, gabarits) et le format de la section Boundaries.

## Décisions

- 2026-12-08 — Syntaxe fixée par un exemple canonique dans `skills/boundaries/SKILL.md`, sans outil. Why: le périmètre exclut rendu, CLI et validation.

## Documentation updates

- changed la section Boundaries dans `skills/boundaries/SKILL.md` et `skills/schematic/SKILL.md`
- changed les gabarits `references/storyman/story.template.md` et `references/designman/design.template.md`
- changed le gabarit `references/epicman/epic.template.md`

# Story : fix entry shape — five named blocks instead of a wall of prose

**Dernière mise à jour :** 2026-08-11
**Feature :** fix-entry-shape
**Infix :** FIXENTRY
**Status :** LANDED (2026-08-11, commit 8d3c93e)

## Story

As the maintainer of the Compound repo, I want a fix entry to hold the solution it has already worked out, in named blocks, so that a captured bug reads in ten seconds instead of being a wall of prose nobody re-reads.

## Contexte & objectif

Le template `Broken / Observed / Context / Fixed` n'offrait aucune place à la solution, si bien que tout le matériau d'investigation s'entassait dans `Context` — l'entrée de référence faisait 3947 caractères sur six bullets, dont trois `- Context:` consécutifs. Cinq blocs nommés, avec position fixe, condition d'apparition et budget, donnent à chaque nature de matériau un endroit où atterrir. Livré dans `agents/fixman.md`, +43 / -6, quatre sites d'édition et rien d'autre dans le fichier.

## Livré

### Requirements

- R-FIXENTRY-01 : a fix entry is a head line, then the blocks `### Problem`, `### Context`, `### Intended fix`, `### Resolution proposal` in this order, then `- Fixed:` as its last line.
- R-FIXENTRY-02 : block labels are written in English on every project; the body of a block is written in the project's language.
- R-FIXENTRY-03 : the head line matches `^## FIX-<INFIX>-<n> — <title> \(P[0-5]\)$` and holds 120 characters at most; the title names the defect and not its consequence, in 10 words at most.
- R-FIXENTRY-04 : `- Fixed:` keeps its exact current form, stays a lone bullet rather than a block, and `- Fixed:$` still greps every open entry.
- R-FIXENTRY-05 : the five header lines of the fix document are unchanged, in order and in wording.
- R-FIXENTRY-06 : no bullet inside an entry opens with bold, and an entry contains no table.
- R-FIXENTRY-07 : entries already written are neither renumbered nor reformulated, and `open-api-epic.fix.md` is not migrated.
- R-FIXENTRY-08 : the change touches four places in `agents/fixman.md` — the template, the satellite bullets, the enrichment sentence, the `description` enumeration clause — and nothing else in the file.
- R-FIXENTRY-21 : an entry totals 2000 characters at most, verbatim material excluded — half the 3947-character reference entry.
- R-FIXENTRY-22 : `Problem` holds two sentences and 400 characters at most.
- R-FIXENTRY-23 : `Context` holds 400 characters of prose at most, plus at most 12 lines of verbatim material at 100 columns.
- R-FIXENTRY-24 : `Intended fix` holds two sentences and 250 characters at most, and names no file, class or plugin.
- R-FIXENTRY-25 : `Resolution proposal` holds five one-line bullets at most, 200 characters each and 700 in total, ordered retained, then discarded, then constraints.
- R-FIXENTRY-26 : the budgets and the omission rule are written in the agent as rules, not implied by the template, so an entry is not padded to fill five sections.
- R-FIXENTRY-41 : the head line, `Problem` and `- Fixed:` are always written; they are the whole of a cosmetic entry.
- R-FIXENTRY-42 : `Context` is written when the entry carries a reproduction, a trace, a failing assertion or a verification, and omitted otherwise.
- R-FIXENTRY-43 : `Intended fix` is written when a direction is known, and omitted otherwise.
- R-FIXENTRY-44 : `Resolution proposal` is written when at least two paths have been instructed or a constraint survives whichever path wins, and omitted otherwise.
- R-FIXENTRY-45 : an omitted block leaves no trace — no empty heading, no placeholder, no filler sentence — and the blocks that remain keep their order.
- R-FIXENTRY-61 : an ASCII diagram is written inside `Context`, before the prose, when the defect crosses three hops or more.
- R-FIXENTRY-62 : a hop is one handoff between two distinct named artefacts, counted on the arrows and not on the boxes; two symbols in one file are not a hop.
- R-FIXENTRY-63 : a diagram is ASCII art in the sense of `commands/archi.md`, never Mermaid, and follows its style block.
- R-FIXENTRY-64 : below three hops a diagram is written only when it replaces prose and is shorter than it.
- R-FIXENTRY-65 : a diagram is an indented block of four spaces, never a fenced one.
- R-FIXENTRY-81 : an enrichment routes by the nature of its material — evidence to `Context`, a path or a constraint to `Resolution proposal` — with `Context` as the default.
- R-FIXENTRY-82 : an enrichment may create a block that was omitted, at its fixed position, and never rewrites a line already written.
- R-FIXENTRY-83 : the head line, `Problem` and `Intended fix` are never rewritten by a capture; a contradiction is reported instead.
- R-FIXENTRY-84 : an enrichment follows the shape of the entry it lands in, so a legacy entry keeps its bullets.
- R-FIXENTRY-85 : an entry carried past its total budget by successive enrichments is reported as such, never trimmed, and the report names the follow-up.

### Acceptance Criteria

- AC-FIXENTRY-01 : Given Moka capturing the OpenAPI version defect, whose chain runs four hops, when fixman writes the entry, then it carries the head line, the four `###` blocks in order and `- Fixed:`, holds the diagram inside `Context` as an indented block, and stays under 2000 characters excluding that diagram.
- AC-FIXENTRY-02 : Given Lungo capturing a cosmetic P4 misalignment with no reproduction and no known direction, when fixman writes the entry, then the entry is a head line, a `### Problem` of two sentences at most and `- Fixed:`, and no other heading appears.
- AC-FIXENTRY-03 : Given a defect that crosses two hops, when the entry is written, then no diagram is required and `Context` stays prose.
- AC-FIXENTRY-04 : Given an entry that already carries `### Context`, when Ristretto captures new evidence naming its key, then the evidence appends to `Context` and every other line of the entry is byte-identical.
- AC-FIXENTRY-05 : Given that same entry with no `### Resolution proposal`, when Ristretto brings a discarded path with its reason, then the block is created between `Intended fix` and `- Fixed:` and nothing already written changes.
- AC-FIXENTRY-06 : Given a French-language project, when an entry is written, then the labels read `Problem`, `Context`, `Intended fix` and `Resolution proposal` in English while the prose is French.
- AC-FIXENTRY-08 : Given Doppio running `fixman close` on an entry written in the new shape, when the run ends, then `- Fixed:` carries the date and the commit and `- Fixed:$` no longer matches that entry.

AC-FIXENTRY-01 et AC-FIXENTRY-06 sont démontrés par une entrée réelle, les cinq autres par les règles gravées dans l'agent. AC-FIXENTRY-07 n'est pas livré, voir Décisions.

## Décisions

- 2026-08-11 — les libellés de blocs sont en anglais sur tous les projets, le corps du bloc dans la langue du projet (OQ-FIXENTRY-1 du design doc). Pourquoi : `- Fixed:` est un invariant anglais gelé qu'un jeu de libellés français isolerait, et le markdown des agents part comme produit.
- 2026-08-11 — un routage par nature du matériau remplace la destination unique `Context` : preuve vers `Context`, voie ou contrainte vers `Resolution proposal`, `Context` en défaut. Une capture ne réécrit jamais une ligne déjà écrite, et une entrée legacy garde ses bullets (OQ-FIXENTRY-2 du design doc).
- 2026-08-11 — `R-FIXENTRY-07` disait « `open-api-epic.fix.md` is not migrated ». Honoré à l'implémentation, puis renversé le même jour sur demande explicite de l'auteur : `<client-repo>\features\open-api-epic\open-api-epic.fix.md`, entrée `FIX-OPENAPIACME-1`, a été repris à la nouvelle forme comme démonstration — 4049 → 1883 caractères, clé et priorité conservées, `- Fixed:` toujours vide, document toujours OPEN. L'exception vaut pour cette entrée seule et ne se généralise pas : la règle d'or 3 de fixman reste entière.
- 2026-08-11 — `AC-FIXENTRY-07` est devenu intestable par conséquence de ce renversement. Il vérifiait qu'une entrée legacy enrichie reçoit un `- Context:` de plus plutôt qu'un bloc `###` ; il ne reste plus d'entrée legacy dans ce document. La règle correspondante, `R-FIXENTRY-84`, reste dans l'agent et a perdu son cas de test — d'où 7 AC sur 8.
- 2026-08-11 — Gap-FIXENTRY-1, la « schematic skill » morte de `commands/archi.md:143` : le design cite directement les règles ASCII d'`archi.md` et le pointeur est laissé intact. Rien n'attend cette skill.
- 2026-08-11 — `R-FIXMAN-24` de la story archivée `features/__done/fixman/` est superseded en place. La story archivée n'est pas rouverte et garde son historique.

## Documentation updates

- change the `fix` entry in `ubiquitous-language.md` — why: it describes the document (path, Grain) and says nothing of what one entry holds, while `entry` there names an Open Questions & Gaps entry alone.

Non livré, et bloqué sur un conflit de contrats : le glossaire route ses ajouts à `epicman` (`ubiquitous-language.md:5`), mais `agents/epicman.md` limite epicman à `<epic>.epic.md`, et `ubiquitous-language` n'apparaît nulle part dans son fichier. Le contrat d'epicman doit être élargi, ou l'ajout réattribué. Matière relevée par docman, à conserver pour celui qui écrira : l'entrée actuelle décrit le document et pas ce que contient une entrée, elle écrit `<epic>.fix.md` alors que l'agent accepte les deux barreaux de l'échelle, et le glossaire ne porte ni « fix entry » ni « block ».

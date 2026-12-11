---
feature: resolved-key
epic: agent-iteration-2
infix: RESOLVEDKEY
status: DONE
statusDate: '2026-12-10'
commit: '6e517a1'
branch: 'epic/agent-iteration'
reintegration: '2026-12-10'
---
# Story : La clé `resolved`, date du dernier resolve

## Story

En tant que Nicolas, je veux que la clé de frontmatter `reintegration: '<date>'` devienne `resolved: '<date>'`, la date du dernier resolve de la story, afin que le nom suive le verbe unique `resolve` posé par answer-resolve et que chaque source de réponses compte, pas seulement le brainstorm.

## Context & goal

La clé `reintegration` devient `resolved`, la date du dernier resolve de la story, quelle que soit la source des réponses; `reintegration` reste lue comme son nom ancien. La porte du harnais devient `rbc harness check resolved` et date le brainstorm depuis git.
`lastUpdate` quitte le schéma, les agents et les documents de rb-compound; les autres projets la gardent comme clé inconnue, lue sans erreur et conservée octet pour octet.

## Delivered

### Requirements

- R-RESOLVEDKEY-01: The known keys are the 12 of `Keys()`; `lastUpdate` leaves the key list, the required keys of every kind, the always-quoted keys and the date grammar. Required keys: epic `epic`, `infix`, `version`; story and design `feature`, `infix`, `status`; brainstorm `infix`; fix `owner`, `infix`, `status`.
- R-RESOLVEDKEY-02: `resolved` is optional on a story with any status, a calendar date always single-quoted, written after `branch`; on an epic, a design, a brainstorm or a fix it is an unknown key.
- R-RESOLVEDKEY-03: `reintegration` is the legacy name of `resolved`: on a story, `KeyPresence`, `Validate` and `Meta.Lookup("resolved")` read it as `resolved`; when both are present `resolved` wins. `reintegration` appears in Go only in the legacy table behind `Aliases` and in its test fixture.
- R-RESOLVEDKEY-04: An unknown key, a `lastUpdate` of another project or a third-party key, is read without error, reported by `Check` as `unknown-key` (warning, exit code unchanged) and kept byte for byte by `Stringify`.
- R-RESOLVEDKEY-05: The header markers `Dernière mise à jour`, `Last update` and `Date` of a brainstorm map to no key: `Migrate` removes their line and writes no key, they never raise a conflict, `Check` reports one left beside a block as `bold-marker`.
- R-RESOLVEDKEY-21: `CheckResolved` replaces `CheckReintegration`, file `resolved.go` (and `resolved_test.go`) replacing `reintegration.go`. Facts and order: the key fact (`no resolved key`, `unreadable resolved key` for an unparsable block or an invalid date, `resolved older than brainstorm`), then `no git history`, then `story unchanged since brainstorm`. No brainstorm: pass.
- R-RESOLVEDKEY-22: The brainstorm date is today when `git status --porcelain -- <brainstorm>` lists the file (modified, staged or untracked), else the output of `git log -1 --format=%cs -- <brainstorm>`, else today (no commit touches it).
- R-RESOLVEDKEY-23: When `git status` fails (no repository, git missing), the fact `no git history` is reported and replaces the date comparison and the unchanged fact; nothing falls back on the brainstorm frontmatter. An absent or invalid key is still reported first.
- R-RESOLVEDKEY-24: "Older" is strict: `resolved < brainstorm date` on the `YYYY-MM-DD` text; a resolve on the day of the brainstorm commit passes.
- R-RESOLVEDKEY-25: The unchanged fact compares the story with its version at the last brainstorm commit, without the block lines of every name of `Aliases("resolved")`, on git proof only, every git doubt abstaining, as today.
- R-RESOLVEDKEY-26: `rbc harness check resolved` keeps the output line, the exit codes 0, 1, 5 and the relative path handling of the former command; the usage line names `resolved`; `reintegration` is an unknown check (exit 5).
- R-RESOLVEDKEY-41: storyman writes `resolved: '<today>'` last, once the story is written: at the end of every `update … with brainstorm`, even when nothing was carried; at the end of any other run (`resolve <story>`, each story of `resolve <epic>`, the resolve pass of an update without brainstorm) that carried at least one answered entry into the story, whatever its source. No answered entry: the key is not touched, and a `resolve` leaves the story byte for byte.
- R-RESOLVEDKEY-42: The key is written by one Edit: the `reintegration` line, when present, becomes the `resolved` line; else the `resolved` line is updated, or inserted after `branch` anchored on its neighbour key line; a story carrying both loses its `reintegration` line in the same write. A failed run leaves the key as it was; a story without block is migrated first, and a conflict (exit 3) ends BLOCKED with no key. A status change keeps `resolved`. No SUBMITTED, LANDED or DONE story is rewritten only to rename its key.
- R-RESOLVEDKEY-43: boss runs `harness check resolved` as the gate and the event `rbc:epicman update <epic> : resolved <story>: <key>, <key>`; epicman names that event.
- R-RESOLVEDKEY-44: No agent, skill, template or reference writes `lastUpdate`: `skills/compound-routine/SKILL.md` §Frontmatter, `references/headers.md` (its three `lastUpdate` marker lines), `references/frontmatter.md`, `skills/brainstorm/SKILL.md`, the agents (`bsman`, `epicman`, `fixman`, `tddman`), the story, epic and design templates. `frontmatter.md` states the legacy reading of `reintegration` and the unknown-key guarantee (warning, kept byte for byte, exit 0).
- R-RESOLVEDKEY-45: The Go prose names `resolved`, `CheckResolved` and the git date: `go.archi.md`, `cmd/rbc/rbc.archi.md`, `internal/harness/harness.archi.md` and `README.md`, `internal/frontmatter/frontmatter.archi.md`, the package comment of `internal/harness` (`stopmotive.go`). A `Design:` header citing a path under `features/` keeps its path and its `R-REINTEGRATION-*` keys.
- R-RESOLVEDKEY-61: Delivery order, `go test ./...` green after each step: (1) package `internal/frontmatter` and its tests; (2) packages `internal/harness` and `cmd/rbc`, their tests, `go/bin/` rebuilt; (3) the prose of R-RESOLVEDKEY-41 to 45; (4) last, the removal of `lastUpdate` from the documents, in its own commit `chore(resolved-key): drop lastUpdate from the documents`.
- R-RESOLVEDKEY-62: Step 4 deletes only the `lastUpdate:` line inside the frontmatter block of each `.epic`, `.story`, `.design`, `.brainstorm` and `.fix` document of rb-compound, `__done/` and `__future/` included; a `lastUpdate` in a body, a code fence, a Go test string or a `testdata` fixture stays. The deletion is line-based and idempotent, never a rewrite of the block.
- R-RESOLVEDKEY-63: Control of step 4: `rbc frontmatter check features` saved before and after; the after list equals the before list minus its `unknown-key lastUpdate` warnings; `git diff --numstat` of the commit shows 0 added and 1 deleted line per file; no block line starts with `lastUpdate:`. The control runs again after the IMPLEMENTED flip; a document that regained the key (an agent of the previous installed plugin) is cleaned by a second run of the same deletion.

### Acceptance Criteria

- AC-RESOLVEDKEY-1 : Given un `update … with brainstorm` sur une story avec brainstorm, When il se termine, Then `resolved: '<aujourd'hui>'` est écrite après `branch`, même quand rien n'a été porté (la porte avant le design a besoin de la clé), et `reintegration` n'est plus jamais écrite.
- AC-RESOLVEDKEY-2 : Given un resolve autre que `update … with brainstorm` (`resolve <story>`, `resolve <epic>`, ou la passe d'un `update` sans brainstorm) qui porte au moins une entrée answered, quelle que soit sa source (brainstorm, bulk, relay, `Answer:` en place), When la story est écrite, Then `resolved` vaut aujourd'hui; Given aucune entrée answered, Then la story reste identique octet pour octet, clé comprise.
- AC-RESOLVEDKEY-3 : Given une story qui porte `reintegration`, When le frontmatter, la porte ou un agent la lit, Then la clé se lit comme `resolved` (valeur validée comme une date); au prochain resolve qui l'écrit, `reintegration` disparaît au profit de `resolved`; une story qui porte les deux garde `resolved`; les stories SUBMITTED, LANDED et DONE ne sont pas réécrites.
- AC-RESOLVEDKEY-4 : Given une story avec brainstorm, When la porte avant le design tourne, Then elle vérifie les mêmes faits qu'aujourd'hui (clé absente, illisible, plus ancienne que le brainstorm, story inchangée depuis le brainstorm) sur `resolved`, la date du brainstorm étant celle de son dernier commit git (un brainstorm modifié, ou jamais commité, compte pour aujourd'hui) et non sa `lastUpdate`; sa sortie nomme `resolved`; Given un repo sans historique git, Then elle échoue sur le fait nommé `no git history` (exit 1), sans repli sur le frontmatter.
- AC-RESOLVEDKEY-5 : Given le plugin, When on le lit, Then `agents/storyman.md`, `agents/boss.md`, `agents/epicman.md` (événement `resolved <story>: <key>`), `frontmatter.md`, le template de story, la prose Go (`go.archi.md`, `rbc.archi.md`, `harness.archi.md`, README) et les tests écrivent `resolved`; `reintegration` ne reste que dans la lecture de l'ancienne clé, sa fixture de test, et les documents sous `features/` qui gardent leur historique.
- AC-RESOLVEDKEY-6 : Given les cas limites, When ils sont rejoués, Then une story sans bloc frontmatter est migrée avant l'écriture et un conflit (exit 3) termine BLOCKED sans clé; un changement de status garde `resolved`; une date invalide, `reintegration` comprise, est illisible et le prochain resolve écrit `resolved`; un resolve le même jour que le commit du brainstorm passe la porte (comparaison stricte « plus ancienne »); une epic, un design ou un brainstorm qui porte `resolved` la lit comme clé inconnue; un resolve de story qui échoue laisse la clé comme elle était; une clé inconnue (la `lastUpdate` d'un autre projet, la clé d'un outil tiers) est lue sans erreur, conservée octet pour octet par tout écrivain et signalée par `rbc frontmatter check` en avertissement, exit 0; les tests Go restent verts.
- AC-RESOLVEDKEY-7 : Given le plugin et le code de rbc, When on les lit, Then `lastUpdate` n'est plus requise par le schéma ni écrite par les agents et par `rbc`, et aucun code ne la lit; les documents du projet rb-compound ne la portent plus comme clé de frontmatter, archives comprises; les autres projets gardent la leur sans erreur.

## Boundaries

### CLI API of module `go` (`rbc`) — modified

Client code: `boss`.

- `rbc harness check resolved <story path>` remplace `rbc harness check reintegration <story path>`: mêmes codes de sortie (0 passe, 1 un fait échoue, 5 usage invalide), même forme de sortie, `resolved` dans les raisons (`no resolved key`, `resolved older than brainstorm`…). L'ancien nom n'est plus documenté.
- Le schéma de frontmatter ne connaît plus `lastUpdate`, ni requise ni optionnelle; elle devient une clé inconnue comme une autre. `rbc frontmatter check` signale toute clé inconnue en avertissement sans changer le code de sortie, et les écrivains la gardent octet pour octet: c'est la garantie donnée aux outils tiers.
- `rbc harness check resolved` lit la date du brainstorm dans git (`git log -1 --format=%cs`), pas dans son frontmatter; sans historique git, le fait `no git history` échoue (exit 1), sans repli.
- Le frontmatter d'une story accepte `resolved` (optionnelle, avec tout status, date entre guillemets simples, après `branch`) et lit `reintegration` comme son synonyme ancien.

Le reste du plugin (agents, skills, references) est de la prose, sans API.

## Decisions

- 2026-12-10 — le schéma de frontmatter et la porte `resolved` du module `go` changent dans cette story. Why: AC-4, AC-6 et AC-7 ne tiennent pas sans le changement Go (Réf : Gap-RESOLVEDKEY-1).

## Documentation updates

- changed `reintegration` en `resolved`, lecture de l'ancienne clé, tolérance des clés inconnues in `skills/compound-routine/references/frontmatter.md`
- changed la clé, la porte et l'événement in `agents/storyman.md`, `agents/boss.md`, `agents/epicman.md`
- changed la clé optionnelle in `references/storyman/story.template.md`
- changed la commande et la clé in `go/go.archi.md`, `go/cmd/rbc/rbc.archi.md`, `go/internal/harness/harness.archi.md`, `go/internal/harness/README.md`, `go/internal/frontmatter/frontmatter.archi.md`
- removed `lastUpdate` in `skills/compound-routine/SKILL.md`, `references/headers.md`, `skills/brainstorm/SKILL.md` et les templates

## Dependencies

- Dep 1: answer-resolve (SUBMITTED): le verbe unique `resolve` dont la clé reprend le nom.

---
lastUpdate: '2026-12-01'
feature: submit-with-fix
infix: SUBMITFIX
status: SUBMITTED
statusDate: '2026-12-01'
commit: 'b0a987d'
reintegration: '2026-12-01'
---

# Story : Soumettre une story bloquée en ouvrant un fix, au lieu d'arrêter le run

## Story

En tant que Nicolas, je veux qu'une story qui rencontre un blocage sérieux puisse être soumise avec un fix ouvert, afin que le run aille plus loin au lieu de s'arrêter, sans que la story passe DONE tant que le fix reste ouvert.

## Contexte & objectif

En atw, un blocage sur une story arrêtait tout le run (motif 7, échelon `nicolas`). Un troisième état existe entre l'arrêt et le succès : la story est SUBMITTED, son problème vit dans une entrée de `<epic>.fix.md` (`- Fixed:` vide), et le run continue.

SUBMITTED ne veut plus dire « rien à reprendre » : DONE attend que le fix soit fermé. La règle « An open fix does not block » de `storyman done`, `epicman done` et `donebot` est renversée. Atw seulement.

## Livré

### Requirements

- R-SUBMITFIX-01: In atw, at the nicolas rung of a story bug whose story has an implementation commit, boss launches `rbc:checkbot after <paths>` on the tree; green, submit with fix; red, a bug of no story (gate `ci: failed`) or no implementation commit, `harness stop --motive 7` as today.
- R-SUBMITFIX-02: Submit with fix: one `fix(<story>): <key> left open` commit of the tree, the code of the failed attempts and the fix document, whose sha the submit cites; then Phase 7 with the `Open fix: <key>` line; no `harness stop`; the next story starts. The attempts are never discarded back to the implementation commit: the green checkbot rules out a regression, and a worktree restore is close to motive 1.
- R-SUBMITFIX-03: The fixman capture of the loop's Entry carries `Story: <slug>` for a story bug; fixman writes it in `### Context`, its other rules unchanged.
- R-SUBMITFIX-04: No test is skipped, deleted or marked as an expected failure to reach the green checkbot of R-SUBMITFIX-01; the next stories' checkbot runs as today.
- R-SUBMITFIX-05: A story that depends on a story submitted with fix (its `## Dependencies` names it, or the epic marks it blocked by it) is not skipped; it starts under the lock of the epic, a SUBMITTED story counting as submitted (Phase 2).
- R-SUBMITFIX-06: Unchanged: motives 1 to 6, a red checkbot at the nicolas rung, an agent BLOCKED before any implementation commit, the design check still failing, a `ci: failed` bug at the nicolas rung, a submit that stops (motive 7), an unruled review RLOQ (`wip`, no motive). rloq and pmf are unchanged.
- R-SUBMITFIX-07: Phase 8 story lines `submitted with fix <key>` and `inherits <key> from <story>` come from `harness check fixes` run at Phase 8, never from the conversation; §Stop list §Rules names the nicolas rung as motive 7 only when no submit with fix applies.
- R-SUBMITFIX-21: storyman submit, on an `Open fix: <key>` line: step 3 appends the Decisions line, step 4 sends the `submitted with fix <key>` event.
- R-SUBMITFIX-22: epicman update keeps `submitted with fix <key>` in the dated Done bullet.
- R-SUBMITFIX-23: storyman done: an `openFixes` result fails the check, keys named; the story stays SUBMITTED or LANDED, donebot is not launched. "An open fix does not block" is replaced; the forced DONE sentence names the open keys.
- R-SUBMITFIX-24: epicman done applies R-SUBMITFIX-23 through storyman's list, unchanged mechanism; its output names the keys of each refused story.
- R-SUBMITFIX-25: donebot adds the same check for a SUBMITTED or LANDED story, refusal `open fix <key>`; "An open fix never refuses" is replaced; rule 4 on fix documents is unchanged.
- R-SUBMITFIX-26: fixman §The fix cycle: an open entry blocks `rbc:storyman done` and the archiving only through a `submitted with fix` line of a SUBMITTED or LANDED story.
- R-SUBMITFIX-41: `check gate` evaluates `fix` after `registry`, as in §Boundaries; `GateFail` when a `fix` line exists.
- R-SUBMITFIX-42: `delivery.md` rule 4: no `forge auto-merge` and no stop on `fix: open`; Phase 8 names the pull request as waiting for Nicolas's merge, with the keys.
- R-SUBMITFIX-43: A hand merge with an open fix leaves the stories SUBMITTED; `done` refuses afterwards (R-SUBMITFIX-23).
- R-SUBMITFIX-61: `rbc harness check fixes <path>` as in §Boundaries; recomputed at each call from the stories' Decisions lines and the fix document, nothing added to `.harness-state.json`: the documents are the state of the run, and a stored count would never be read at resume (AC-SUBMITFIX-7).
- R-SUBMITFIX-62: `go/internal/harness/README.md` (Commands, Exit codes, Merge gate) and `harness.archi.md` describe `fix` and `check fixes`.
- R-SUBMITFIX-81: `ubiquitous-language.md` gains `submitted with fix`: a SUBMITTED story whose Decisions name an open entry of its owner's fix document; DONE waits for that entry's `- Fixed:`.
- R-SUBMITFIX-82: `SKILL.md` step 8 Done says an open `submitted with fix` key refuses DONE.

### Acceptance Criteria

- AC-SUBMITFIX-1 : Given un run atw et une story qui a un commit d'implémentation, When le boss atteint l'échelon `nicolas` d'un bug dont les tests sont verts (point de revue, écart que la boucle n'a pas su fermer) et qu'il reste une entrée de fix ouverte, Then la story est soumise SUBMITTED avec cette entrée, le run passe à la story suivante, sans `harness stop`.
- AC-SUBMITFIX-2 : Given un blocage des motifs 1 à 6 (irréversible, sécurité, effet hors du worktree, plan cassé, frontière d'une autre épique, épique non livrée), un échelon `nicolas` atteint avec checkbot rouge, un agent BLOCKED avant tout commit d'implémentation, un design check en échec, ou un bug qui n'appartient à aucune story (porte de merge en `ci: failed`), When il survient, Then le run s'arrête sur son motif comme aujourd'hui, et aucun fix n'est ouvert à sa place. Une revue RLOQ non tranchée garde son comportement : la story reste sur un commit `wip`, sans motif.
- AC-SUBMITFIX-3 : Given une story soumise avec fix, When on lit la story, l'épique et le rapport du run, Then chacun nomme la clé du fix : une ligne dans les `## Décisions` de la story, la puce de `## Fait` de l'épique, et une ligne `submitted with fix <clé>` dans le rapport du boss. L'entrée de fix nomme la story par son slug dans son bloc `### Context` ; le test de fix ouvert lit la ligne Décisions de la story et la ligne `- Fixed:` de cette clé.
- AC-SUBMITFIX-4 : Given une story SUBMITTED dont la clé de fix a `- Fixed:` vide, When `rbc:storyman done`, `rbc:epicman done` ou `rbc:donebot` passent sur elle, Then la story reste SUBMITTED, rien n'est archivé, et la sortie nomme la clé du fix ouvert ; une fois `- Fixed:` daté et les autres critères tenus, `rbc:storyman done` relancé écrit DONE et donebot archive la story. Le fichier de fix d'épique reste en place jusqu'au déplacement de l'épique ; celui d'une feature part avec elle.
- AC-SUBMITFIX-5 : Given une story soumise avec fix, When les stories suivantes tournent, Then checkbot reste vert pour elles, aucun test n'étant marqué en échec attendu, et une story qui en dépend part sous le verrou de lot de l'épique (drop-batches n'est pas livrée, elle le remplacera) ; le rapport du run la nomme à côté de la clé du fix dont elle hérite.
- AC-SUBMITFIX-6 : Given une épique qui porte une entrée de fix ouverte, When la porte de merge s'évalue, Then elle écrit `fix: open <clé>`, le boss ne lance pas `forge auto-merge`, aucun motif d'arrêt n'est posé, et la Phase 8 nomme la pull request comme attendant le merge à la main de Nicolas.
- AC-SUBMITFIX-7 : Given les cas limites, When ils sont rejoués, Then un `rbc:storyman submit` qui s'arrête lui-même reste le motif 7, jamais un fix ; un DONE forcé à la demande de Nicolas reste possible et nomme le fix ouvert ; `fixman reopen` sur une entrée fermée d'une story déjà DONE laisse la story DONE ; un fix fermé par tddman pendant un autre run ne rend pas la story DONE, il faut `rbc:storyman done` ; un merge à la main avec fix ouvert laisse les stories SUBMITTED, et `done` refuse ensuite ; à la reprise d'un run, le décompte des stories soumises avec fix est recalculé, jamais cru.

## Boundaries

Zoom : les packages du plugin. Les agents sont des fichiers de prose ; leur API est leur prompt et leur message final.

```
  Arrow = depends on, from client code to the API it uses.

  package `agents` [modified]
      │ read
      ├──────────→ package `skills` [modified]   (fix-loop.md)
      │ read
      ├──────────→ package `references` [modified]   (boss/delivery.md)
      │ CLI
      └──────────→ package `go` [modified]       (harness)
```

### library API of package `agents` — modified

Boss (Stop list, Phase 6, Phase 8), storyman (`done`), epicman (`done`), donebot, fixman (format d'entrée inchangé).

```ts
type SubmitOutcome = "submitted" | "submitted-with-fix" | "stopped"
type OpenFix = { key: string; fixPath: string; feature: string }   // `- Fixed:` empty

interface DoneCheck {
  /** a SUBMITTED story naming an open fix fails, its keys listed */
  openFixes(feature: string): OpenFix[];
}
```

### library API of package `skills` — modified

`skills/compound-routine/references/fix-loop.md` : l'échelon `nicolas` d'un blocage admis devient une soumission avec fix au lieu du motif 7.

### library API of package `references` — modified

`references/boss/delivery.md` §Merge gate : une ligne `fix: open <clé>` s'ajoute à `ci` et `registry` tant qu'une entrée de fix de l'épique a `- Fixed:` vide ; pas de `forge auto-merge`, Nicolas peut merger à la main.

### CLI API of package `go` — modified

```
rbc harness check gate --epic <path>   // new stop line: fix: open <key>
rbc harness stop --motive <n>          // unchanged; not called on a submit with fix
```

Le harnais compte les stories soumises avec fix dans son état de run ; le nom de la commande est fixé par le design.

## Décisions

- 2026-12-01 — Le nom de la commande du harnais est `rbc harness check fixes <path>` ; le décompte est recalculé à chaque appel depuis les Décisions des stories et le document de fix, rien n'est stocké dans `.harness-state.json`. Why: un décompte stocké ne serait jamais lu à la reprise (AC-SUBMITFIX-7).

## Documentation updates

- changed la phrase « An open fix does not block » en critère bloquant dans `agents/storyman.md` §done
- changed le refus sur un fix ouvert dans `agents/donebot.md` et les critères d'`agents/epicman.md` §done
- changed §Stop list et les puces de Phase 8 dans `agents/boss.md`, et l'échelon `nicolas` dans `skills/compound-routine/references/fix-loop.md`
- changed §Merge gate dans `references/boss/delivery.md`
- created l'entrée « soumise avec fix » dans `skills/compound-routine/references/ubiquitous-language.md`
- changed l'étape Done de la routine dans `skills/compound-routine/SKILL.md`
- changed `agents/storyman.md` §submit
- changed `agents/fixman.md` (§The fix cycle et la ligne `Story:`)
- changed `go/internal/harness/README.md`

## Dependencies

- Dep 1 : drop-batches (ACTIVE, lot B12) : non bloquante ; le verrou de lot de l'épique gouverne tant qu'elle n'est pas livrée.
- Dep 2 : tdd-review-loop (SUBMITTED) : lifted

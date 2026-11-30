---
lastUpdate: '2026-12-01'
feature: submit-with-fix
infix: SUBMITFIX
status: ACTIVE
reintegration: '2026-12-01'
---

# Story : Soumettre une story bloquée en ouvrant un fix, au lieu d'arrêter le run

## Story

En tant que Nicolas, je veux qu'une story qui rencontre un blocage sérieux puisse être soumise avec un fix ouvert, afin que le run aille plus loin au lieu de s'arrêter, sans que la story passe DONE tant que le fix reste ouvert.

## Contexte & objectif

Aujourd'hui, en atw, un blocage sur une story arrête tout le run : « A motive that touches one story stops the whole run » (`agents/boss.md` §Stop list). Le dernier échelon de l'échelle de correction (`nicolas`, `fix-loop.md`) est le motif 7. La boucle de correction tourne dans tout run atw ; seul un bug hors du périmètre de l'épique, dont aucune story restante ne dépend, laisse les autres stories continuer, par un ticket Fixman.

Cette story ajoute un troisième état entre l'arrêt et le succès : la story est SUBMITTED, son problème vit dans une entrée de `<epic>.fix.md` (`- Fixed:` vide), et le run continue. SUBMITTED ne veut plus dire « rien à reprendre » : DONE attend que le fix soit fermé.

Elle renverse une règle en place : `rbc:storyman done` (« An open fix does not block … the DONE is written all the same »), `rbc:epicman done` qui applique les mêmes critères, et `rbc:donebot` (« An open fix never refuses »). Boss ne lance jamais `done` : le lecteur du refus est Nicolas, après sa QA.

Atw seulement : sans boucle de correction, il n'y a pas d'entrée avec laquelle soumettre.

## Acceptance Criteria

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

## Documentation updates

- change la phrase « An open fix does not block » en critère bloquant dans `agents/storyman.md` §done — why : DONE attend la fermeture du fix
- change le refus sur un fix ouvert dans `agents/donebot.md` et les critères d'`agents/epicman.md` §done — why : même critère
- change §Stop list et les puces de Phase 8 dans `agents/boss.md`, et l'échelon `nicolas` dans `skills/compound-routine/references/fix-loop.md` — why : nouvelle issue d'un blocage
- change §Merge gate dans `references/boss/delivery.md` — why : ligne `fix: open`
- create l'entrée « soumise avec fix » dans `skills/compound-routine/references/ubiquitous-language.md` — why : nouveau terme
- change l'étape Done de la routine dans `skills/compound-routine/SKILL.md` — why : un fix ouvert bloque DONE
- change `agents/storyman.md` §submit — why : la story soumise avec fix écrit la ligne Décisions portant la clé du fix
- change `agents/fixman.md` (§The fix cycle et la ligne `Story:`) — why : l'entrée de fix nomme la story par son slug, le test de fix ouvert la lit
- change `go/internal/harness/README.md` — why : ligne `fix: open <clé>` de la porte de merge et décompte des stories soumises avec fix

## Dependencies

- Dep 1 : drop-batches (ACTIVE, lot B12, implémentée en dernier) : non bloquante. Tant qu'elle n'est pas livrée, le verrou de lot de l'épique gouverne, et le dépendant d'une story soumise avec fix part sous ce verrou (AC-SUBMITFIX-5). Une fois livrée, une story part quand les stories de son `dependsOn` sont SUBMITTED ou DONE, y compris soumise avec fix. À vérifier au design.
- Dep 2 : tdd-review-loop (SUBMITTED) : revue par story dans tddman, la RLOQ de revue non tranchée garde son arrêt `wip` (AC-SUBMITFIX-2).

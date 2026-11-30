---
lastUpdate: '2026-11-30'
feature: submit-with-fix
infix: SUBMITFIX
status: ACTIVE
---

# Story : Soumettre une story bloquée en ouvrant un fix, au lieu d'arrêter le run

## Story

En tant que Nicolas, je veux qu'une story qui rencontre un blocage sérieux puisse être soumise avec un fix ouvert, afin que le run aille plus loin au lieu de s'arrêter, sans que la story passe DONE tant que le fix reste ouvert.

## Contexte & objectif

Aujourd'hui, en atw, un blocage sur une story arrête tout le run : « A motive that touches one story stops the whole run » (`agents/boss.md` §Stop list). Le dernier échelon de l'échelle de correction (`nicolas`, `fix-loop.md`) est le motif 7, comme les tests rouges après deux relances sans ligne `Mode :` (Phase 6 étape 5, commit `wip`). Seul un bug hors du périmètre de l'épique, dont aucune story restante ne dépend, laisse les autres stories continuer, par un ticket Fixman.

Cette story ajoute un troisième état entre l'arrêt et le succès : la story est SUBMITTED, son problème vit dans une entrée de `<epic>.fix.md` (`- Fixed:` vide), et le run continue. SUBMITTED ne veut plus dire « rien à reprendre » : DONE attend que le fix soit fermé.

Elle renverse une règle en place : `rbc:storyman done` (« An open fix does not block … the DONE is written all the same »), `rbc:epicman done` qui applique les mêmes critères, et `rbc:doneman` (« An open fix never refuses »).

## Acceptance Criteria

- AC-SUBMITFIX-1 : Given un run atw et une story arrêtée par le motif 7 (échelle de correction épuisée, agent BLOCKED, design check en échec après sa mise à jour) avec un checker vert, When le boss a épuisé les relances ou l'échelle de correction, Then Fixman ouvre une entrée dans le fichier de fix de l'épique, la story est soumise SUBMITTED et le run passe à la story suivante, sans `harness stop`.
- AC-SUBMITFIX-2 : Given un blocage des motifs 1 à 6 (irréversible, sécurité, effet hors du worktree, plan cassé, frontière d'une autre épique, épique non livrée), ou un motif 7 qui laisse le checker rouge, When il survient, Then le run s'arrête sur son motif comme aujourd'hui, et aucun fix n'est ouvert à sa place.
- AC-SUBMITFIX-3 : Given une story soumise avec fix, When on lit la story, l'épique et le rapport du run, Then chacun nomme la clé du fix : une ligne dans les `## Décisions` de la story, la puce de `## Fait` de l'épique, et une ligne `submitted with fix <clé>` dans le rapport du boss.
- AC-SUBMITFIX-4 : Given une story SUBMITTED dont une entrée de fix qui la nomme a `- Fixed:` vide, When `rbc:storyman done`, `rbc:epicman done` ou `rbc:doneman` passent sur elle, Then la story reste SUBMITTED, rien n'est archivé, et la sortie nomme la clé du fix ouvert.
- AC-SUBMITFIX-5 : Given le fix fermé (`- Fixed:` daté) et les autres critères tenus, When `rbc:storyman done` est relancé, Then la story passe DONE et doneman l'archive avec son fichier de fix.
- AC-SUBMITFIX-6 : Given les cas limites, When ils sont rejoués, Then une story soumise avec fix laisse le checker vert pour les stories suivantes, aucun test n'étant marqué en échec attendu ; une story qui dépend d'elle part, et le rapport du run la nomme à côté de la clé du fix dont elle hérite ; un `deliver` sur une épique qui porte un fix ouvert ne soumet pas l'épique et ne merge pas la pull request, sauf merge manuel de Nicolas ; un `rbc:storyman submit` qui s'arrête lui-même reste le motif 7, jamais un fix ; un DONE forcé à la demande de Nicolas reste possible.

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

Boss (Stop list, Phase 6, rapport), storyman (`submit`, `done`), epicman (`done`), doneman, fixman.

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

`references/boss/delivery.md` : la porte de merge refuse le merge et la soumission de l'épique tant qu'une entrée de fix de l'épique a `- Fixed:` vide ; Nicolas peut merger à la main.

### CLI API of package `go` — modified

```
rbc harness stop --motive <n>   // unchanged; not called on a submit with fix
```

Le harnais compte les stories soumises avec fix dans son état de run ; le nom de la commande est fixé par le design.

## Documentation updates

- change la phrase « An open fix does not block » en critère bloquant dans `agents/storyman.md` §done — why : DONE attend la fermeture du fix
- change le refus de doneman sur un fix ouvert dans `agents/doneman.md` — why : même critère
- change §Stop list et le rapport de Phase 8 dans `agents/boss.md`, et l'échelon `nicolas` dans `skills/compound-routine/references/fix-loop.md` — why : nouvelle issue d'un blocage
- create l'entrée « soumise avec fix » dans `skills/compound-routine/references/ubiquitous-language.md` — why : nouveau terme
- change l'étape Done de la routine dans `skills/compound-routine/SKILL.md` — why : un fix ouvert bloque DONE

## Dependencies

- Dep 1 : drop-batches, écrite en parallèle : une story part quand les stories de son `dependsOn` sont SUBMITTED ; une story qui dépend d'une story soumise avec fix part (AC-SUBMITFIX-6).
- Dep 2 : tdd-review-loop (ACTIVE) touche aussi la Phase 6 et le motif d'arrêt par story ; les deux designs s'accordent sur le sort d'une story bloquée.

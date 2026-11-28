---
lastUpdate: '2026-10-31'
feature: bulk-resolve-copy
infix: BULKRESOLVE
status: DONE
statusDate: '2026-10-31'
commit: '49f8158'
branch: 'main'
---
# Story : bulker resolve copie la Resolution, le propriétaire intègre


## Story

**En tant que** mainteneur d'un projet Compound, **je veux** que `bulker resolve` se contente de recopier mes arbitrages dans les documents sources, et que le bulk ne garde que ce qui attend encore une réponse, **afin que** l'agent propriétaire de chaque document les intègre en lisant la question, la Proposition et ma réponse ensemble, sans que le bulk grossisse d'entrées déjà tranchées.

## Contexte & objectif

`bulker resolve` supprimait l'entrée et ajoutait une ligne de décision datée, illisible sans sa question ; le bulk gardait les entrées déjà recopiées. Désormais `bulker` transporte la réponse verbatim dans la `Resolution:` vide de la source, le propriétaire du document l'intègre quand l'humain le lance, et une entrée dont la source porte une Resolution quitte le bulk. Amende le contrat de `features/__done/better-bulkman/` (R-BULKER-62 à 65). Code : commits `2b0089e` et `67a56ea`, `@robusta/bulker` 0.4.0.

## Livré

### Requirements

- R-BULKRESOLVE-01: on a source document, `bulker resolve` writes Resolution copies only; the bulk is written by the rebuild of R-BULKFLOW-03 alone.
- R-BULKRESOLVE-02: per applied entry, the one edit is the source `Resolution:` line receiving the bulk Resolution verbatim, continuations included, with the source's separator; an entry without a `Resolution:` line receives one as its last field line.
- R-BULKRESOLVE-03: `lgtm` is copied as `lgtm`, never replaced by the Proposition.
- R-BULKRESOLVE-04: every document kind, brainstorm included, receives the same edit; no decision line is written anywhere.
- R-BULKRESOLVE-21: a bulk entry whose source entry already carries a filled Resolution is never copied, whatever the bulk answer; `planResolve` reports nothing for it.
- R-BULKRESOLVE-22: an entry whose key or document is absent from the sources is skipped as `not-in-source`.
- R-BULKRESOLVE-23: an entry to apply whose source question differs from the bulk question is refused at preflight with reason `drift`, exit 3, zero writes.
- R-BULKRESOLVE-24: the preflight refusals apply to entries to apply only: Resolution filled in the bulk, no filled Resolution in the source entry found by key.
- R-BULKRESOLVE-41: `followUps` carries one line per written source document naming its integrator, its slug, its entry count and its path, in bulk document order, worded as R-BULKFLOW-09.
- R-BULKRESOLVE-42: `Report.version` is `2`; its field names are unchanged.
- R-BULKRESOLVE-43: `decisionLineOf`, `decisionSectionFor` and `decisionTextOf` are absent from the library API.
- R-BULKRESOLVE-44: `@robusta/bulker` is 0.4.0.
- R-BULKRESOLVE-61: integrators fold only the Resolutions filled in their own document; the bulk is never an integration input.
- R-BULKRESOLVE-81: `planRefresh` drops from the bulk every source entry whose Resolution is filled (trimmed), equal to the bulk's or not, and deletes the bulk when no entry remains; `resolve` inherits the rule through its rebuild.
- R-BULKRESOLVE-82: an entry dropped while its bulk Resolution was filled and different (trimmed) from the source's is listed in `RefreshPlan.answeredInSource`, and the run's report names it once in `skipped` with reason `answered-in-source`, refresh and resolve alike.
- R-BULKRESOLVE-83: CONFLICT leaves the code: no `CONFLICT` field label, no `Entry.conflict`, no `conflict` skip reason, no `RefreshPlan.conflicts`, no rendering in the bulk, its synthesis or the report.

### Acceptance Criteria

- AC-BULKRESOLVE-1 : Given un bulk où j'ai répondu en texte libre à une question d'une story, When je lance `bulker resolve`, Then l'entrée de la story garde sa question, sa Proposition et son Rationale, et sa ligne `Resolution:` porte ma réponse mot pour mot ; aucune ligne de décision n'est ajoutée ailleurs dans la story.
- AC-BULKRESOLVE-2 : Given une entrée arbitrée par `lgtm`, When je lance `bulker resolve`, Then la source porte `Resolution: lgtm`, pas le texte de la Proposition.
- AC-BULKRESOLVE-3 : Given une story dont une entrée a reçu sa Resolution, When je lance `storyman update` sur cette story, Then la décision est écrite dans le corps de la story, lisible sans la question, et l'entrée quitte Open Questions & Gaps ; il en va de même pour designman sur un design doc et epicman sur un epic.
- AC-BULKRESOLVE-4 : Given un resolve qui a touché trois documents, When bulkman rend son compte-rendu, Then il nomme chaque document à intégrer et l'agent à lancer, par exemple « 3 entrées résolues dans la story X → storyman update X ».
- AC-BULKRESOLVE-5 : Given une entrée dont la source porte la même Resolution que le bulk, pas encore intégrée par son propriétaire, When je lance `bulker resolve` ou `bulker refresh`, Then l'entrée quitte le bulk et la source garde question, Proposition et Resolution ; juste après un resolve, le bulk ne montre plus que les entrées à Resolution vide ; le bulk devenu vide est supprimé.
- AC-BULKRESOLVE-6 : Given les cas limites métier, When on les rejoue, Then une entrée de brainstorm reçoit sa Resolution et quitte le bulk comme toute source, et n'est intégrée à la story que par `storyman update <feature> avec brainstorm` ; une source dont la `Resolution:` est déjà remplie d'une autre réponse n'est pas écrasée, la source l'emporte, l'entrée quitte le bulk et le compte-rendu la nomme une fois ; aucun bulk ne porte plus de marque CONFLICT ; un second resolve sur des entrées déjà recopiées ne réécrit aucune source ; une entrée déjà intégrée par son propriétaire, donc absente de sa source, est ignorée sans bloquer le run ; une entrée dont la question diffère de sa source bloque tout le resolve sans aucune écriture.

## Boundaries

### CLI API of app `bulker` — modified

- `bulker resolve <target> [--json] [--dry-run]` : même invocation, mêmes codes de sortie (0 à 4), même preflight, plus un refus : une question qui diffère de sa source (`drift`, exit 3, rien d'écrit).
- Écriture sur une source : une seule, la ligne `Resolution:` vide de l'entrée reçoit la Resolution du bulk verbatim, brainstorm compris. Ni suppression d'entrée, ni ligne de décision.
- Bulk : `bulker <target>` et `resolve` en retirent une entrée quand sa question a disparu de sa source, ou quand sa source porte une Resolution remplie, identique ou non. Le champ `CONFLICT` a quitté le format du bulk.
- Rapport (`--json` et prose) : `followUps` nomme par document l'intégrateur — `storyman update`, `storyman update … avec brainstorm`, `designman update`, `epicman update` ; une source qui portait une autre réponse est nommée une fois, raison `answered-in-source`.

### library API of module `bulker` — modified

- `RefreshPlan.answeredInSource` remplace `conflicts` ; `SkipReason` : `empty-resolution`, `not-in-source`, `answered-in-source`.
- Le label `CONFLICT`, `Entry.conflict` et la raison `conflict` ont quitté le code ; `decisionLineOf`, `decisionSectionFor`, `decisionTextOf` ne sont plus exportés.

## Décisions

- 2026-10-31 — La source l'emporte sur le bulk : une Resolution déjà dans la source n'est jamais écrasée et l'entrée quitte le bulk ; le marquage CONFLICT disparaît. Pourquoi : la source porte la question et la réponse, le bulk ne fait que transporter.
- 2026-10-31 — Une question qui diffère de sa source refuse tout le resolve (exit 3), au lieu d'être sautée. Pourquoi : recopier une réponse sous une autre question la falsifie.
- 2026-10-31 — La règle de retrait vit dans `planRefresh` seul ; `resolve` en hérite par le rebâtissage de bulk-oq-flow. Pourquoi : une seule règle, un seul propriétaire.
- 2026-10-31 — Au submit, les AC citent `storyman update` à la place de `storyman refine`, alias caché. Pourquoi : c'est la commande que `followUps` propose.

## Documentation updates

- changed the Authority rule, the resolve contract and the Lifecycle paragraph of `skills/bulk/SKILL.md`.
- changed nothing in the `bulk` entry of `ubiquitous-language.md`, already true.
- changed the `edit` and `integrator` entries of `ubiquitous-language.md`, by `epicman` as registrar.
- changed the `resolve`, `refresh`, Exit codes and « What you can rely on » sections of `code/bulker/README.md`.
- changed `code/bulker/bulker.archi.md` (archiman).
- changed the report and skip reasons of `agents/bulkman.md`.
- changed the `bulker` paragraph of the tour in `README.md`.
- changed the bulk integration passages of `agents/designman.md` ; `agents/storyman.md` and `agents/epicman.md` were already true.
- changed the Lifecycle paragraph of `skills/open-question/SKILL.md`.

## Dependencies

- bulk-oq-flow (commit `57508be`), dont `runResolve` rebâtit le bulk par `planRefresh` — levée.

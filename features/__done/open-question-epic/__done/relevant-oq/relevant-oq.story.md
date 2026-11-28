---
lastUpdate: '2026-10-31'
feature: relevant-oq
infix: RELEVANTOQ
status: DONE
statusDate: '2026-10-31'
commit: '54702f6'
branch: 'main'
---
# Story : ne poser à l'humain que les doutes qui engagent la suite


## Story

**En tant que** mainteneur Compound qui vérifie la direction de l'IA par les Open Questions et les Gaps, **je veux** que les agents ne me posent que les doutes qui engagent la suite, chacun lisible sans sa source, qu'ils signent ce qu'ils décident seuls, et qu'un run boss `rloq` me rende dans un seul bulk les doutes pertinents de tout un batch, **afin de** garder la main sur les choix structurants sans trier des questions mineures ni relancer boss étape par étape.

## Contexte & objectif

Sur 328 entrées relues (`relevant-oq.analysis.md`), environ 50 changeaient la direction. La skill `relevant-oq` trie chaque doute avant qu'il devienne une entrée : `ask` (Resolution vide), `decide` (OQ signée `lgtm (<agent>)`, intégrée par l'update suivant, jamais dans le bulk) ou `nothing`. Un run boss `rloq` pousse chaque story jusqu'au design DRAFT et rassemble les doutes pertinents du batch dans le bulk de l'epic.

## Trier un doute

- `ask` : se tromper coûte cher à défaire ; le choix déplace une frontière ou un emplacement entre paquets ; la réponse tient à ce que seul Nicolas sait (budget, risque, priorité, effort humain, état hors du repo) ; ou le choix change ce que voit l'utilisateur final ou ce que livre la feature.
- `decide` : options interchangeables, nombre ajustable par config, ou doute sans critère. Choix par défaut : l'outil déjà en place tant qu'il est maintenu, sinon le standard moderne accepté ; l'option la plus légère ; aucun terme d'UL que ni le code ni un contrat n'emploie. Ces défauts font aussi la Proposition d'une entrée `ask`.
- `nothing` : réponse vérifiable (code, git, epic, UL) ou déjà donnée, doute qui découle d'une question ouverte, ou action d'agent.
- Ordre : scinder, puis `nothing`, puis `ask`, sinon `decide`. Une contradiction trouvée en vérifiant est demandée, en Gap.

## Livré

### Requirements

- R-RELEVANTOQ-01: the skill sorts one doubt, before it is written, into exactly one of `ask`, `decide`, `nothing`. It never removes or reclassifies a pending entry.
- R-RELEVANTOQ-02: order: a doubt carrying two decisions is split and each part sorted; then `nothing` is checked, then `ask`; `decide` applies otherwise.
- R-RELEVANTOQ-03: `nothing` applies when the answer is readable in the code, git, the epic or the UL; when the human already gave it in the session or the agent's prompt; when the doubt follows from an open entry; or when it is an agent's action (fold a story, complete a doc plan, `storyman update`, measure after delivery).
- R-RELEVANTOQ-04: a contradiction found while verifying (the code or a document against the story) is never a verified answer: it is `ask`, as a Gap, never settled in favour of the code.
- R-RELEVANTOQ-05: `ask` applies when one criterion holds: costly to undo (persisted data to migrate, a consumer outside the module broken, several modules rewritten); it moves a boundary or a location between apps, modules or packages, a public contract or a format another program reads; it depends on what only the human knows (budget, risk appetite, priority between sub-projects, human effort, state outside the repo); it changes what the end user sees or what the feature delivers.
- R-RELEVANTOQ-06: `decide` covers interchangeable options (tool, library, internal name or format, schedule), a number adjustable by config, and a doubt meeting no criterion. A tool choice that also fixes a boundary, or a number that encodes a business tolerance or a cost, meets an `ask` criterion first.
- R-RELEVANTOQ-07: `ask` writes one OQ or Gap with an empty Resolution and a Proposition built on the defaults of R-RELEVANTOQ-21 and 22.
- R-RELEVANTOQ-08: `nothing` writes no entry: a fact is asserted where it applies; a dependent doubt follows the root entry's Proposition in the body and cites its key; an agent action is named in the agent's report (a brainstorm's Next Steps).
- R-RELEVANTOQ-09: `decide` writes one OQ: the choice as Proposition, built on the defaults; the motive in a one-sentence Rationale; `Resolution: lgtm (<agent>)`, `<agent>` being the writer (`storyman`, `bsman`, `brainstorm`, `designman`, `epicman`, `boss`). The writer never folds it in the same run: the next update of the document folds it like a human answer. The human contests it by replacing the Resolution before that update, or after the fold by `storyman update <feature> : <event>`.
- R-RELEVANTOQ-11: frontmatter `name: relevant-oq` and a `description` naming the outcomes and the loaders; in English, about 100 lines, naming no other skill, neither the BR registry nor a BR.
- R-RELEVANTOQ-21: the default tool is the one already in place, as long as its maintainers keep it alive; otherwise the most modern standard the industry accepts.
- R-RELEVANTOQ-22: the other defaults: the lightest option without added rigour (branch protection, proof, snapshot), and no UL term that neither the code nor a contract uses. These defaults also make the Proposition of an `ask` entry.
- R-RELEVANTOQ-23: "in place" is read from the project's manifests and CLAUDE.md, then the global CLAUDE.md, then the machine (installed tool). Other repos are not browsed.
- R-RELEVANTOQ-24: a protection or a proof is imposed only when a manifest, a CLAUDE.md, the README or an upstream document requires it; one that a client project's CLAUDE.md requires is applied without a question.
- R-RELEVANTOQ-41: the head line ends with the question the human decides and a `?`, fits in about 150 characters, carries one decision, names the options by their consequence.
- R-RELEVANTOQ-42: the head line uses UL or plain words only, in the document's language: no term coined in the document, no key other than the entry's own (`R-`, `AC-`, `BR-`, another entry's), no `file:line`.
- R-RELEVANTOQ-43: a Gap head line names what is missing or contradictory, then the decision expected; a Gap with no decision for the human is an agent action, so `nothing`. Final test: the entry reads in the bulk without its source.
- R-RELEVANTOQ-61: `skills/open-question/SKILL.md` §Rules: Be selective names `relevant-oq` for opening and wording an entry; « Resolution is born EMPTY » gains one exception, a `decide` choice signed `lgtm (<agent>)` by the agent that made it, `lgtm (boss)` being one case; in Ownership, the "blocked on" Gap line becomes R-RELEVANTOQ-08's citation in the body.
- R-RELEVANTOQ-62: storyman, bsman, the `brainstorm` skill, designman and epicman load `open-question` and `relevant-oq` before writing their Open Questions & Gaps section, through whichever mechanism their tools allow.
- R-RELEVANTOQ-63: no writer passage says on its own when to open an entry, nor that only the human fills a Resolution, BR passages excepted (business-rules-out). A story without AC or without Infix and a missing doc place become a line of the report naming the `storyman update` to run, no Gap; without an Infix designman writes nothing, an R- needs one.
- R-RELEVANTOQ-64: a modified passage in a French agent stays in French and names the outcomes in backticks; « trancher » is never used for the agent's choice.
- R-RELEVANTOQ-65: the implementation edits `ubiquitous-language.md` and `README.md` itself, since docman never writes the glossary (`agents/docman.md` §UL and BR proposals); at submit docman finds these plan lines done. Open Question: a real choice the human must arbitrate, or a call made autonomously and signed `lgtm (<agent>)`. Resolution: born empty and only the human fills it, the signature `lgtm (<agent>)` of a `decide` choice being the only exception. README: one sentence saying a doubt is sorted before it is written.
- R-RELEVANTOQ-66: `skills/bulk/SKILL.md` §Authority rule, the born-empty line: an entry signed `lgtm (<agent>)` in its source never enters the bulk.
- R-RELEVANTOQ-71: §Sorting Open Questions loads `relevant-oq` and keeps no criterion of its own. `ask` stays pending; an entry with an empty Resolution that the skill classes `decide` or `nothing` gets `Resolution: lgtm (boss)`; an entry already signed `lgtm (<agent>)` is left as is. The criterion bullets and the "every prompt carries the criterion" paragraph go; the "one exception" sentence points to `open-question` §Rules.
- R-RELEVANTOQ-72: the intro `rloq` paragraph: an `rloq` run takes each story up to its design DRAFT and gathers the relevant entries of the batch in the epic bulk. The two examples stay; "Choose the best practice and state of the art choice" points to the skill's defaults.
- R-RELEVANTOQ-74: Pipeline Overview step 4 and the Phase 2 stop line: with `rloq`, a story carrying a pending `ask` entry in its story, brainstorm or design goes on to the design DRAFT, the next agents assuming the Propositions, and stops before code, never past the request's `until`. A story with none continues as without `rloq`.
- R-RELEVANTOQ-75: Phase 2 human answers: in an `rloq` run whose epic bulk carries filled Resolutions, `bulkman resolve <epic>` runs before any story moves, then the existing routing to the owners. A refused resolve advances no story and the report says why. The routing reads `lgtm (<agent>)` like `lgtm (boss)`: not a human answer.
- R-RELEVANTOQ-76: with `rloq`, the prompts to bsman and designman name the pending entries to assume by key; a design doubt that contradicts one of them becomes a Gap of the design, both entries stay pending and the design stays DRAFT.
- R-RELEVANTOQ-77: §Phase 8: an `rloq` run on an epic runs `bulkman <epic>` after the last document stage, and the bulk joins that stage's commit. The report's relevant OQs block becomes one line pointing to `<epic>.bulk.md` with the pending count; a story outside an epic has no bulk, and the report lists its relevant entries with key, file and Proposition. The count line counts `lgtm (<agent>)` entries, `lgtm (boss)` included.

### Acceptance Criteria

- AC-RELEVANTOQ-1 : Given un doute qui engage la suite (le langage d'une librairie, qui décide qui pourra la consommer ; l'emplacement d'un module ; un budget ; un effort demandé à Nicolas ; ce que voit l'utilisateur final), When un agent écrit son document, Then le doute devient une OQ ou un Gap à Resolution vide, dont la Proposition suit les mêmes choix par défaut qu'un doute que l'agent décide seul.
- AC-RELEVANTOQ-2 : Given un choix entre outils qui rendent le même service (Prettier ou oxfmt), ou un nombre ajustable par config, When un agent écrit son document, Then il écrit une OQ dont la Proposition est l'outil déjà en place chez Nicolas, sinon le standard moderne accepté, ou la valeur retenue, et signe sa Resolution `lgtm (<agent>)` ; l'entrée n'apparaît jamais dans le bulk, l'update suivant du document l'intègre comme une réponse de Nicolas, et Nicolas la conteste en remplaçant la Resolution avant cet update.
- AC-RELEVANTOQ-3 : Given une réponse lisible dans le code, git, l'epic ou l'UL, ou déjà donnée par Nicolas dans la session ou le prompt de l'agent, un doute qui découle d'une question encore ouverte, ou une action qui revient à un agent, When un agent écrit son document, Then il n'ouvre aucune entrée : il affirme la réponse, renvoie à la question racine, ou nomme l'action dans son compte-rendu.
- AC-RELEVANTOQ-4 : Given une protection, une preuve ou un terme d'UL qu'aucune source n'impose (manifestes et CLAUDE.md du projet, CLAUDE.md global, README, documents amont), When un agent écrit son document, Then il ne le propose ni ne le demande ; une protection ou une preuve que le CLAUDE.md d'un projet client exige est appliquée sans question.
- AC-RELEVANTOQ-5 : Given une entrée, OQ ou Gap, écrite par un agent, When Nicolas la lit dans le bulk sans ouvrir sa source, Then sa ligne de tête finit par la question qu'il doit trancher et un « ? », tient en environ 150 caractères, porte une seule décision, nomme les options par leur conséquence, n'emploie que des termes de l'UL ou du langage courant, sans clé ni `fichier:ligne`, dans la langue du document.
- AC-RELEVANTOQ-8 : Given un run boss `rloq` sur plusieurs stories d'une epic, When il se termine, Then chaque story qui porte une OQ pertinente est passée par story, brainstorm et design, laissé DRAFT sur les Propositions, et s'est arrêtée avant le code, sans dépasser le `until` de la demande ; une story sans OQ pertinente a continué comme avant ; le bulk de l'epic porte les entrées pertinentes en attente de toutes les stories, brainstorms et designs du batch, et le compte-rendu y renvoie. Relancée après les réponses de Nicolas dans le bulk, la même demande les recopie dans leurs documents et les intègre avant de faire avancer une story.
- AC-RELEVANTOQ-7 : Given les cas limites métier, When on les rejoue, Then un choix d'outil qui fixe aussi une frontière (un script de test par module ou un seul à la racine) est posé ; un nombre qui encode une tolérance métier ou un coût (au bout de combien de jours une donnée est périmée) est posé ; une contradiction entre le code ou un document et la story est posée en Gap, jamais décidée en faveur du code ; un outil installé partout chez Nicolas l'emporte sur un plus moderne (Terraform face à OpenTofu), sauf si ses mainteneurs l'ont abandonné ; un doute à deux décisions est scindé et chaque part triée ; une entrée en attente n'est ni retirée ni reclassée ; un même doute reçoit la même issue chez storyman, bsman, la skill `brainstorm`, designman, epicman et boss ; une story hors epic, dans un run `rloq`, n'a pas de bulk et le compte-rendu liste ses entrées pertinentes avec leur fichier ; un bulk déjà présent est reconstruit sans perdre une réponse, et un resolve refusé (question modifiée dans sa source) n'avance aucune story, le compte-rendu dit pourquoi ; un doute du design qui contredit une Proposition du brainstorm supposée plus tôt devient un Gap du design, les deux entrées arrivent dans le bulk et le design reste DRAFT.

## Boundaries

```
  Arrow = depends on, labelled by how: skill load, Task call.
  The dotted arrow cites without loading. No loop: `relevant-oq`
  names no other skill.

  OQ writers [modified]                          agent `boss` [modified]
  storyman, bsman, designman, epicman,               │            │
  skill `brainstorm`                                 │ load,      │ Task: resolve at the
      │                                              │ to sort    │ start, gather at the
      ├─ load ─────────────────┐                     │            │ end of an rloq run
      ↓                        ↓                     ↓            ↓
  skill `open-question` ··→ skill `relevant-oq` ←────┘      agent `bulkman`
  [modified]                [new]
```

### skill `relevant-oq` — new (`skills/relevant-oq/SKILL.md`)

```
input:  a doubt an agent is about to write as an OQ or a Gap
output: ask     → OQ or Gap, Resolution empty, Proposition on the defaults,
                  question line readable in the bulk
        decide  → OQ, Proposition on the defaults, motive in the Rationale,
                  Resolution `lgtm (<agent>)`; folded by the next update,
                  never in the bulk
        nothing → no entry; verified fact asserted, root question cited,
                  or the agent's action named in its report
```

### skill `open-question` et skill `bulk` — modified

- « Be selective » renvoie à `relevant-oq` ; « Resolution is born EMPTY » a une seule exception, un choix `decide` signé `lgtm (<agent>)`. Une entrée signée n'entre jamais dans le bulk (§Authority rule de `bulk`).

### OQ writers — modified

- Chacun charge `open-question` et `relevant-oq` avant d'écrire sa section Open Questions & Gaps. Une story sans AC ou un lieu de doc manquant part au compte-rendu, avec le `storyman update` à lancer.

### agent `boss` — modified

```
boss <stories> [until <stage>] rloq
  start:     epic bulk with filled Resolutions → bulkman resolve <epic>, then the usual folding
  per story: relevant OQ pending → story, brainstorm, design DRAFT on the Propositions, stop before code
  end:       bulkman <epic>; the report points to <epic>.bulk.md
```

## Décisions

- 2026-10-31 — Un choix `decide` est une OQ ordinaire signée `lgtm (<agent>)`, pas une décision affirmée dans le corps. Pourquoi : l'humain peut la contester avant l'update suivant, et le bulk l'ignore déjà (`planRefresh` retire toute entrée dont la source porte une Resolution).
- 2026-10-31 — Les règles métier sortent du périmètre : aucun agent Compound n'en propose ; l'alignement de la skill `business-rule` et des passages BR revient à business-rules-out (epic compound-plugins). Pourquoi : elles vivent dans le plugin `rb-business-rules`.
- 2026-10-31 — L'implémentation écrit elle-même `ubiquitous-language.md` et `README.md` (R-RELEVANTOQ-65). Pourquoi : docman n'écrit jamais le glossaire.
- 2026-10-31 — Un run boss `rloq` pousse chaque story jusqu'au design DRAFT et rassemble ses doutes dans le bulk de l'epic, au lieu de s'arrêter à la première OQ pertinente. Pourquoi : Nicolas tranche un batch en un passage.

## Documentation updates

- created `skills/relevant-oq/SKILL.md` : critères, ordre, trois issues, choix par défaut, sources et règles d'écriture d'une question.
- changed « Be selective », « Resolution is born EMPTY » and Ownership in §Rules of `skills/open-question/SKILL.md` : renvoi à `relevant-oq`, exception `lgtm (<agent>)`, citation de l'entrée racine dans le corps.
- changed the born-empty line of §Authority rule in `skills/bulk/SKILL.md` : une entrée signée n'entre jamais dans le bulk.
- changed the terms Open Question and Resolution in `ubiquitous-language.md`.
- changed the Open Questions passages of `agents/storyman.md`, `agents/bsman.md`, `skills/brainstorm/SKILL.md`, `agents/designman.md` and `agents/epicman.md` : chargement de `open-question` et `relevant-oq`, signature d'un choix `decide`, story sans AC ou lieu de doc manquant au compte-rendu.
- changed the `rloq` intro, Pipeline Overview, Phase 2, §Sorting Open Questions and §Phase 8 in `agents/boss.md` : run `rloq` jusqu'au design DRAFT, resolve en début, bulk en fin.
- changed the `open-question` and `bulk` section of `README.md` : tri avant écriture, citation d'une entrée amont dans le corps.
- changed `skills/brainstorm/brainstorm.archi.md` : section Open Questions & Gaps triée par `relevant-oq`, dépendance ajoutée.

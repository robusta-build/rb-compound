# Story : Compound fonctionne sans Business Rules

**Dernière mise à jour :** 2026-11-17
**Feature :** business-rules-out
**Infix :** RULESOUT
**Status :** SUBMITTED (2026-11-17, commit f8453b9)

## Story

**En tant que** Nicolas, qui construit `rb-compound`, **je veux** que le registre `business-rules.md` et les Business Rules sortent des agents Compound de `<claude-config>` avant la construction du plugin, **afin que** chaque agent tourne sans registre, que `rb-compound` en hérite sans rien retirer, et que les BR deviennent `rb-business-rules`, un plugin indépendant et très optionnel.

## Contexte & objectif

Batch B1 de compound-plugins, seul, appliqué à `<claude-config>` avant l'inventaire et la construction du plugin (OQ-COMPOUNDPLUGIN-11). Les agents Compound ne lisent, n'écrivent ni ne citent plus de registre ; une règle du domaine s'écrit en AC et en R- comme tout autre attendu. La part BR (skill `business-rule`, `/record-rule`, `business-rules.md`) reste à Nicolas seul, et le mot registrar a quitté le dépôt hors `__done/`.

## Livré

### Requirements

- R-RULESOUT-01: `agents/epicman.md` — the description loses « Greffier du registre business-rules.md »; step 2 reads no `business-rules.md`; step 5 is removed, an event carrying a validated rule being logged like any other event, a structuring decision included; the Infix paragraph prefixes the epic-level identifiers without naming `BR-`; the report line loses the rules recorded, modified or refused.
- R-RULESOUT-02: `agents/epicman.md` step 3 — a section outside the epic template, found in an existing epic, stays byte for byte, neither synced nor removed; the sentence names no Business Rule.
- R-RULESOUT-03: `agents/storyman.md` — « une BR nécessaire mais absente du registre devient une Open Question » is removed; « l'epic et le registre à `epicman` » becomes « l'epic à `epicman` »; one sentence states that a domain rule is an AC like any other, no identifier added, a citation already present kept as is.
- R-RULESOUT-04: `agents/designman.md` — the description, the Infix of cited rules, « Un R- cite la BR qu'il réalise », golden rule 2, the comparison `epicman` → `business-rules.md` of §Propriété du statut, the `Route: registrar` sentence of the update mode and « BR citées » of the report go; the domain-rule sentence of R-RULESOUT-03, for R-.
- R-RULESOUT-05: `agents/bsman.md` loses « a business-rule analysis » in its description and the « No Business Rule, except… » paragraph; `skills/brainstorm/SKILL.md` loses §Business Rules and the « Business Rules » section of its output; a domain rule surfaced in session is challenged as an AC or proposed to storyman as a business edge case.
- R-RULESOUT-06: `agents/docman.md` — « UL and BR proposals » becomes « UL proposals »: no rule proposed, no rule quota, no `BR —` report line; `business-rules.md` leaves the list of files never written; rule 5 and the report line follow.
- R-RULESOUT-07: `agents/bulkman.md` — « not a registry » goes; « nothing is on the registry yet » reads « nothing is published on npm yet »; the exit 3 line lists an unparsable document, a keyless entry to apply and a `drift`; « clean the offending entry, key it, or route it » loses « or route it »; bulkman relays each refused entry's key and `label` verbatim; the `Route: registrar` follow-up goes.
- R-RULESOUT-08: `skills/bulk/SKILL.md` — the registry leaves the list of truth sources, « and BRs » leaves epicman's integrator line, the « BR routing » bullet goes.
- R-RULESOUT-09: `skills/open-question/SKILL.md` — the Gap example « an absent BR » reads « an absent rule », as the UL entry Gap does.
- R-RULESOUT-10: `templates/story.template.md` — the Infix field loses its `BR-` sentence; `templates/design.template.md` — the R- line loses « cites BR-<INFIX>-n if it realizes one ».
- R-RULESOUT-11: `agents/fixman.md` loses `business-rules.md` in the files it never writes; `commands/start.md` reads `README.md`, `ubiquitous-language.md` and `root.archi.md`, and neither reads nor creates `business-rules.md`.
- R-RULESOUT-21: `commands/record-rule.md` implements the command of §Boundaries: frontmatter, the two invocations, the replies; it applies the four tests and the three added rules of the skill `business-rule` before any write.
- R-RULESOUT-22: a created `business-rules.md` carries the header of R-RULESOUT-24, then `## Rules` holding the rule; on an existing registry, the rule joins `## Rules`, grouped by Infix, and replaces « None recorded to date » with its following paragraph.
- R-RULESOUT-23: `skills/business-rule/SKILL.md` — the description and the roles paragraph name no Compound agent nor skill, and the word registrar goes; the epic sync sentence goes; numbering, final number and rewording belong to `/record-rule`; the modification protocol reads: trace the citations, Nicolas validates the new wording, `/record-rule BR-<INFIX>-<n>` rewrites it; « generally the epic's Infix » stays.
- R-RULESOUT-24: `business-rules.md` header — `/record-rule` is the only writer; the `bulker resolve` sentence and the word registrar go; validation is Nicolas's explicit act; the dated decision in the owning epic and the pointer to an epic file go.
- R-RULESOUT-25: the BR part names no workflow agent, no Compound skill or command, no Open Question, and reads no `.epic.md` (pass 2 of the sweep).
- R-RULESOUT-41: the preflight of `planResolve` no longer reads `Route`: `RefusalReason` is `'no-key' | 'drift'`; the reason `route-registrar`, its label and its branch go. An entry to apply carrying any `Route` value is copied like any other, exit 0, and its `Route` line reaches the rebuilt bulk unchanged.
- R-RULESOUT-42: each `Report.refused` item carries `label`, the text of its reason; the prose report prints it, the JSON report carries it, `version` stays 2.
- R-RULESOUT-43: `test/resolve.spec.ts` — the AC-BULKER-06 refusal case becomes the R-RULESOUT-41 case; the R-BULKRESOLVE-24 case keeps its two entries with `Route: epicman`; the every-offender case drops its `Route` line and expects `['drift', 'no-key']`. `test/cli.spec.ts` — the exit 3 case refuses a keyless entry and checks its `reason` and `label` in the JSON.
- R-RULESOUT-44: the `Route` samples of `src/grammar.spec.ts`, `src/edit-document.spec.ts` and `src/bulk-roundtrip.spec.ts` take the value `epicman`. The corpus copy `design-pipeline-epic/roadmap-skill.design.md` takes the text of its source after R-RULESOUT-72; the copies `better-bulkman/better-bulkman.design.md` and `.story.md` lose the word, their sentences on the refusal deleted or rewritten to the behaviour of R-RULESOUT-41, and `test/fixtures/README.md` states that these two differ from their `__done/` sources by the sentences business-rules-out rewrote.
- R-RULESOUT-45: `code/bulker/README.md` — the `resolve` preflight paragraph lists an unparsable document, a keyless entry and a question that differs from its source; no file of `code/bulker` names registrar.
- R-RULESOUT-46: version 0.6.0 in `package.json` and in `VERSION` of `src/cli.ts`, its `test/cli.spec.ts` expectation follows; the entry file header of `src/index.ts` cites this design and its R-; `npm test` and `npm run typecheck` stay green.
- R-RULESOUT-61: `backend/src/view.rs` — the constant `REGISTRAR` and its match arm go: the integrator of an answered entry is that of its document kind. In `backend/tests/view.rs`, `an_answered_registrar_entry_names_epicman_whatever_its_document` gives way to a test where an answered story entry carrying `Route: epicman` names `storyman update feat`.
- R-RULESOUT-62: rooftop-parser fixture `contract/fixtures/valid/open-questions/features/questions/glossary/glossary.story.md` — OQ-GLOSSARY-2 reads `- Proposition: epicman.` and `- Route: epicman`; `expected.json` follows (`proposition`, `route`); `cargo test` and the contract suite stay green.
- R-RULESOUT-71: `ubiquitous-language.md` — the `registrar` entry and the line « greffier — registrar. » go; Route reads as an optional field, read and copied as is, its value routing nothing.
- R-RULESOUT-72: `features/design-pipeline-epic/` — `design-lifecycle/design-lifecycle.design.md` and `design-progress/design-progress.design.md` drop the word from their « used unchanged » lists; `land-closure/land-closure.design.md` drops its three mentions (the registry's owner, « the registrar's four tests », the numbering clause); `roadmap-skill.design.md` names epicman without the title in the Proposition and Rationale of its glossary entry.
- R-RULESOUT-73: `features/fix-entry-shape/` — the design (its UL paragraph, its Dependencies line) and the story (the undelivered glossary paragraph) name epicman or the glossary pass without the word.
- R-RULESOUT-74: `features/rooftop/questions-view/` — AC-QUESTIONSVIEW-4 in the story and its copy in the design lose the `Route: registrar` clause; the design's integrator line loses its route case and its `Route: registrar` edge case goes; the brainstorm loses that case and its mention in the line proposed to storyman (OQ-RULESOUT-9 of the story).
- R-RULESOUT-75: `features/toolman-epic/` — `toolman.epic.md`, `toolman/toolman.story.md` (two lines), `toolman/toolman.design.md`, `nfl-flow/nfl-flow.design.md`, `offline-playlist/offline-playlist.design.md`: the registrar gives way to the writer each sentence already names, a human edit or an explicit `epicman` run on the glossary.
- R-RULESOUT-76: no `**Status:**` line changes, no file under `__done/` changes, and `features/compound-plugins-epic/decisions-and-questions.md` and the business-rules-out documents keep the word.
- R-RULESOUT-81: `features/compound-plugins-epic/business-rules-out/tests/br-sweep.test.sh` runs passes 1, 2 and 3 of §Boundaries with their scopes, exclusions and terms, and fails on the first tree that still carries a hit; bash, like the suites of `features/statusline/tests/`.
- R-RULESOUT-82: on the tree before this story, pass 1 lists hits in at least epicman, storyman, designman, bsman, docman, bulkman, fixman, the skills `brainstorm`, `bulk`, `open-question`, both templates, `/start` and `code/bulker/src`, and pass 3 in at least `code/bulker`, `code/rooftop`, `ubiquitous-language.md`, `business-rules.md` and the documents of R-RULESOUT-72 to 75; after it, the three passes print nothing and exit 0.

### Acceptance Criteria

- AC-RULESOUT-1 : Given les agents Compound de `<claude-config>`, sur un projet neuf comme sur un projet qui porte un registre, When un développeur enchaîne epic, story, design et implémentation test-first, Then aucun agent ne lit, ne crée, n'ajoute ni ne propose de registre ou de BR, et aucun ne renvoie au greffier, à la skill `business-rule` ni à `/record-rule`.
- AC-RULESOUT-2 : Given `<claude-config>` hors `__done/`, When le développeur lance un brainstorm (bsman ou la skill `brainstorm`), `/start`, docman après livraison, boss, bulkman ou Rooftop, Then aucun d'eux ne nomme le registre ou une BR : le brainstorm challenge les AC sans section Business Rules, docman ne propose que des termes d'UL, `/start` ne crée plus `business-rules.md`, bulkman relaie tel quel le libellé de chaque raison d'un code 3, `bulker resolve` ne refuse aucune entrée pour la valeur de son `Route`, et Rooftop donne à une entrée répondue l'intégrateur de son document ; le mot registrar n'y reste que dans le journal de l'epic et les documents de cette story.
- AC-RULESOUT-3 : Given une règle du domaine que la story change, nouvelle, déjà au registre de Nicolas, ou portée par une entrée ouverte d'avant cette story qui lui donne un numéro provisoire, When storyman, bsman ou designman l'écrivent, Then elle devient un AC dans la story et un R- dans le design, comme tout autre attendu, sans citation `BR-` ajoutée ni Open Question de règle métier, et le registre ne change pas ; la citer ou l'enregistrer reste un acte de Nicolas.
- AC-RULESOUT-4 : Given `<claude-config>` et les projets de Nicolas qui portent un registre, When Nicolas suit la routine complète, Then il enregistre ses BR par `/record-rule` et les cite par la skill `business-rule`, sans passer par epicman ni par une Open Question, et ses BR existantes gardent leur ID.
- AC-RULESOUT-5 : Given la part BR (skill `business-rule`, `/record-rule`, `business-rules.md`), When on lit ses dépendances et celles des agents, skills et commandes Compound, Then elle ne dépend d'aucun d'eux et ne lit aucun epic, et aucun d'eux ne dépend d'elle.
- AC-RULESOUT-6 : Given les cas limites métier, When on les rejoue avec les agents Compound de `<claude-config>`, ceux que reprendra `rb-compound`, Then un `business-rules.md` écrit à la main dans un projet reste tel quel, aucun agent ne le lit ni ne le modifie ; une story, un design ou un epic qui cite des `BR-` reste valide sans conversion, aucune citation n'est ajoutée ni retirée ; la section Business Rules d'un ancien epic est conservée par epicman, pas synchronisée ; un `epicman update` dont l'événement porte une BR validée n'écrit aucun registre, et une décision structurante s'y journalise comme toute autre ; une entrée qui porte encore `Route: registrar` se résout par `bulker` comme toute autre, et Rooftop lui donne l'intégrateur de son document ; une archive `__done/` garde son texte.
- AC-RULESOUT-7 : Given une règle que Nicolas a validée, When il lance `/record-rule` avec l'Infix qu'il choisit, Then la commande applique les quatre tests, attribue sous cet Infix le numéro définitif, unique et jamais changé, et l'écrit dans `business-rules.md`, qu'elle crée s'il manque ; une règle qui échoue à un test n'est pas écrite, et la commande dit où elle va à la place : AC, R- ou UL.

## Boundaries

```
  Arrow = depends on, from client code to the API it uses.
  No arrow joins the BR part and the Compound agents.

  Nicolas, main session ──────CLI──────→ Compound agents of `<claude-config>`
      │            │                     [modified]
      │ CLI        │ GUI                            │
      ↓            ↓                                │ CLI (bulkman)
  BR part       app `rooftop`                       ↓
  [modified]    [modified]               app `bulker` 0.6.0 [modified]
  `/record-rule` [new]                   refusal `route-registrar` removed
```

### CLI API of the BR part of `<claude-config>` — modified

Client code : Nicolas, session principale. Ne dépend d'aucun agent, skill ou commande Compound ; rules-plugin-publish (B5) l'empaquette en `rb-business-rules` et la renomme.

- `/record-rule` [new] (`commands/record-rule.md`) : enregistre une règle validée par Nicolas, sous l'Infix qu'il donne ; aucun agent ne l'appelle.
- skill `business-rule` : citer, tester et modifier une règle ; ne nomme plus aucun agent Compound.
- `business-rules.md` : son en-tête nomme `/record-rule` seul écrivain.

### Compound agents, skills, commands and templates of `<claude-config>` — modified

Client code : Nicolas, session principale, et boss.

- epicman n'est plus greffier ; storyman, designman, bsman, docman, bulkman, fixman, les skills `brainstorm`, `bulk` et `open-question`, les gabarits story et design et `/start` ne lisent, ne créent ni ne citent plus de registre ni de BR. Une ancienne section Business Rules d'epic reste telle quelle.
- boss et tddman : inchangés.

### CLI API of app `bulker` — modified

Client code : bulkman.

- `bulker resolve <target>`, code 3 : un document illisible, une entrée sans clé, un `drift` ; chaque entrée refusée porte `reason` et `label`. Le champ `Route` est lu et recopié tel quel, aucune valeur n'est refusée.

```ts
type RefusalReason = 'no-key' | 'drift'
```

### Tauri command API of package `backend` in app `rooftop` — modified

Client code : package `front`.

- vue `questions` : l'intégrateur d'une entrée répondue ne dépend que de son document. Les fixtures du contrat de rooftop-parser ne portent plus `Route: registrar` ; le champ `route` reste au contrat.

## Décisions

- 2026-10-31 — epicman perd son rôle de greffier, dans `<claude-config>` comme chez un client. Pourquoi : les BR sont une préoccupation séparée, un plugin indépendant de `rb-compound` (OQ-COMPOUNDPLUGIN-3).
- 2026-11-17 — Les BR sortent d'abord, en batch B1 seul, avant l'inventaire et la construction du plugin. Pourquoi : `rb-compound` en hérite sans rien retirer (OQ-COMPOUNDPLUGIN-11).
- 2026-11-17 — `/record-rule` enregistre une règle, réservée à Nicolas, et charge la skill `business-rule`, qui reste chargeable pour citer et tester ; Nicolas lui passe l'Infix, elle ne lit aucun epic. Pourquoi : la part BR ne dépend d'aucun agent Compound (OQ-RULESOUT-4, OQ-RULESOUT-6).
- 2026-11-17 — Le mot registrar disparaît hors `__done/`, du journal de l'epic et des documents de cette story ; rien ne le remplace côté Compound. `bulker resolve` ne refuse plus aucune valeur de `Route`, chez Nicolas aussi, et bulkman relaie tel quel le libellé de chaque raison d'un code 3 ; Rooftop supprime son cas `registrar` sans redirection. Remplace OQ-RULESOUT-2. Pourquoi : il n'y a plus d'entrée BR à router (Gap-RULESOUT-7, Nicolas ; OQ-RULESOUT-5).
- 2026-11-17 — Une story SUBMITTED ou LANDED hors `__done/` dont le texte perd le mot registrar, comme questions-view, garde son Status. Pourquoi : le retrait suit le code que cette story change, il n'élargit le périmètre d'aucune autre story (OQ-RULESOUT-9, lgtm storyman).
- 2026-11-17 — Le renommage de la part BR (rule catalog, rule curator, `Route: curator`) revient à rules-plugin-publish (B5), dans ce plugin seul. chatify, lovman, naming et la ligne BR du CLAUDE.md global restent hors périmètre (compound-inventory, fichier personnel).

## Documentation updates

- changed the terms registry and `BR-<INFIX>-n` in ubiquitous-language.md: `/record-rule` writes the registry and numbers rules under the Infix it is given; registrar and greffier removed in `f8453b9`.
- changed the `resolve` preflight paragraph of code/bulker/README.md: no `Route` refusal (`48e4a42`), each refused entry carries its reason and label.
- changed code/bulker/bulker.archi.md (archiman): 0.6.0, exit 3 causes, `RefusedEntry` and `label`.
- changed skills/brainstorm/brainstorm.archi.md (archiman): no Business Rules stage, no dependency on the skill `business-rule` nor on the registry.
- changed code/rooftop/backend/backend.archi.md and code/rooftop/rooftop-parser/rooftop-parser.archi.md (archiman): integrator by document kind, client code brought up to date.

## Dependencies

- Bloquait compound-inventory (B2) et rules-plugin-publish (B5), levée à la livraison. Réf : OQ-COMPOUNDPLUGIN-11

# Epic : Open Questions — ne poser que ce qui compte, et fermer la boucle des réponses

**Dernière mise à jour :** 2026-10-31
**Epic :** open-question-epic
**Infix :** OPENQUESTION
**Version :** MVP

## Epic

En tant que mainteneur Compound qui pilote l'IA par les Open Questions et les Gaps, je veux qu'on ne me pose que les questions qui engagent la suite, chacune lisible sans ouvrir d'autre document, et que mes réponses soient intégrées par batch, afin de garder la main sur la direction sans trier des questions mineures ni relancer chaque story.

## Contexte & architecture cible

Les OQ et les Gaps sont le point de contrôle humain de Compound : Nicolas bloque l'IA par une question pour vérifier la direction avant qu'elle n'aille trop loin. Constats d'usage :

- Trop d'entrées par epic, de poids très inégal : un outillage interchangeable (Prettier vs oxfmt) côtoie un choix qui décide qui pourra consommer une librairie (Rust vs TypeScript). Certaines sont incompréhensibles faute de contexte. Les Gaps sont en général plus critiques que les OQ.
- Le bulk mélange répondu et non répondu ; rien ne dit si une réponse a été traitée.
- `bulker refresh` brouille le vocabulaire du LLM ; en pratique on lance `bulkman`, puis `bulkman resolve`.
- Intégrer les réponses demande un `storyman refine` par story.
- `epicman ready` et `epicman done` ne servent pas ; les batches, si.
- Le vocabulaire des verbes a dérivé : `refine` et `update` disent la même chose selon l'agent, `storyman ready` n'apporte rien, doneman s'appelle à la main, et LANDED se lit « mergé » alors que rien n'est poussé.

Boucle cible :

```
  writers: storyman, bsman, brainstorm, designman, epicman, boss
      │ relevant-oq: ask     → OQ or Gap for the human
      │              decide  → OQ signed lgtm (<agent>), never in the bulk
      │              nothing → no entry
      ↓
  bulkman <epic>              → <epic>.bulk.md, pending entries only
      │ human fills Resolution
      ↓
  bulkman resolve <epic>      → Resolution copied to its source,
      │                         handled entries leave the bulk
      ↓
  storyman update <epic> [Bn] → one storyman update per story
                                carrying a filled Resolution
```

Grammaire cible : `<agent> <cible>` crée, `<agent> update <cible> [: événement]` itère ; une story passe ACTIVE → SUBMITTED → DONE.

## Stories de l'epic

- [relevant-oq](__done/relevant-oq/relevant-oq.story.md) — la skill qui trie un doute : posé à l'humain, ou tranché par l'IA selon l'état de l'art. Statut : SUBMITTED (commit `a8249a1`, design IMPLEMENTED).
- [bulk-oq-flow](__done/bulk-oq-flow/bulk-oq-flow.story.md) — les verbes Compound : `update` pour itérer, `submit` pour clôturer, bulk à deux verbes, `storyman update <epic> [Bn]` qui intègre un batch, sans READY ni doneman à la main. Statut : SUBMITTED (commit `c976675`, design IMPLEMENTED).
- Hors dossier : [bulk-resolve-copy](../bulk-resolve-copy/bulk-resolve-copy.story.md) — resolve recopie la Resolution dans la source, la source l'emporte sur le bulk. Statut : SUBMITTED (commits `2b0089e`, `67a56ea` et `b7e5b33`).

## Boundaries

```
  Arrow = depends on, labelled by how: Task call, CLI run, skill load.
  Drawn per agent mode, so no loop: storyman update <epic> launches
  storyman update <feature>, which launches nothing. Nothing points
  into an app.

  agent `storyman` update <epic>     agent `bulkman`
  [new: bulk-oq-flow]                [modified: bulk-oq-flow]
      │                                  │
      │ Task                             │ CLI
      ↓                                  ↓
  agent `storyman` update <feature>  app `bulker`
  [modified: bulk-oq-flow]           [modified: bulk-resolve-copy,
                                      bulk-oq-flow]

  agent `storyman` done              agent `storyman` submit
  [modified: bulk-oq-flow]           [modified: bulk-oq-flow]
      │                                  │
      │ Task                             │ load
      ↓                                  ↓
  agent `doneman`                    skill `roadmap`
  [modified: bulk-oq-flow]           [modified: bulk-oq-flow]

  agent `epicman`
  [modified: bulk-oq-flow]

  OQ writers: storyman, bsman, designman, epicman, skill `brainstorm`
  [modified: relevant-oq]
      │                       │                       │
      │ load                  │ load                  │ load, integrators only
      ↓                       ↓                       ↓
  skill `open-question`   skill `relevant-oq`     skill `bulk`
  [modified: relevant-oq] [new: relevant-oq]      [modified: bulk-resolve-copy,
                                                   bulk-oq-flow, relevant-oq]

  agent `boss` rloq
  [modified: relevant-oq]
      │                                  │
      │ load, to sort                    │ Task: resolve at the start,
      ↓                                  ↓ gather at the end
  skill `relevant-oq`                agent `bulkman`
```

### invocation of agent `bulkman` — modified

Story : bulk-oq-flow.

```
bulkman <epic>          # gather pending entries into <epic>.bulk.md
bulkman resolve <epic>  # copy filled Resolutions, drop handled entries, resync
```

`refresh` quitte le vocabulaire des agents et des skills, et reste un alias caché. Le compte-rendu de resolve propose `storyman update <epic>`.

### invocation of agent `storyman` — modified

Story : bulk-oq-flow.

```
storyman update <feature | chemin> [: événement]  # iterate on one story; refine stays a hidden alias
storyman update <epic> [Bn] [avec brainstorms]    # one update per story carrying a filled Resolution
storyman submit <feature>                         # closing sequence, Status SUBMITTED; land stays a hidden alias
storyman done <feature>                           # Definition of Done, then doneman archives
```

`storyman ready` disparaît. `update <epic>` n'écrit ni l'epic ni un design, et n'appelle pas epicman.

### invocation of agent `epicman` — modified

Story : bulk-oq-flow.

`epicman ready <epic>` disparaît. `epicman <epic>` et `epicman update` ne changent pas ; update est appelé par `storyman submit`. epicman n'écrit dans aucune story et ne gagne pas Task. `epicman done` reste (OQ-OPENQUESTION-2).

### invocation of agent `doneman` — modified

Story : bulk-oq-flow.

Appelé par `storyman done`, plus par l'humain ; accepte une story SUBMITTED, LANDED ou DONE.

### CLI API of app `bulker` — modified

Stories : bulk-resolve-copy, hors dossier, pour la recopie et le retrait ; bulk-oq-flow pour le rassemblement sans verbe et la resynchronisation.

```
bulker <target> [--json] [--dry-run]           # gather; refresh stays a hidden alias
bulker resolve <target> [--json] [--dry-run]   # exit codes 0..4 unchanged
```

- Livré par bulk-resolve-copy (bulker 0.4.0) : une seule écriture par entrée, la `Resolution:` vide recopiée mot pour mot dans la source, sans ligne de décision. Dans `planRefresh`, une entrée dont la source porte une Resolution remplie, identique ou non, quitte le bulk ; CONFLICT quitte le format. Une question qui diffère de sa source refuse tout le resolve (exit 3).
- Livré par bulk-oq-flow (`57508be`, bulker 0.3.0) : `bulker <target>` rassemble sans verbe ; le même run de resolve rebâtit le bulk en appelant `planRefresh` sur les sources recopiées.

### skill `bulk` — modified

Stories : bulk-resolve-copy pour le contrat de resolve, bulk-oq-flow pour le vocabulaire à deux verbes, relevant-oq pour l'entrée signée `lgtm (<agent>)`, qui n'entre jamais dans le bulk.

### skill `open-question` — modified

Story : relevant-oq. « Be selective » renvoie à `relevant-oq` ; « Resolution is born EMPTY » a une seule exception, un choix `decide` signé `lgtm (<agent>)`.

### skill `roadmap` — modified

Story : bulk-oq-flow. Livré se lit story SUBMITTED ou LANDED ; `storyman submit` possède le retrait d'un item livré.

### skill `relevant-oq` — new

Story : relevant-oq, livrée (`a8249a1`).

```
input:  a doubt an agent is about to write as an OQ or a Gap
output: ask     → OQ or Gap, Resolution empty, Proposition on the defaults
        decide  → OQ, Resolution `lgtm (<agent>)`; folded by the next
                  update, never in the bulk
        nothing → no entry; fact asserted, root entry cited, or action
                  named in the report
```

Chargée par storyman, bsman, la skill brainstorm, designman, epicman et boss.

### agent `boss` — modified

Story : relevant-oq.

```
boss <stories> [until <stage>] rloq
  start:     epic bulk with filled Resolutions → bulkman resolve <epic>
  per story: pending ask entry → up to design DRAFT on the Propositions, stop before code
  end:       bulkman <epic>; the report points to <epic>.bulk.md
```

## Fait

- 2026-10-31 — [bulk-oq-flow](__done/bulk-oq-flow/bulk-oq-flow.story.md) : les verbes Compound. `update` pour itérer, `submit` pour clôturer (LANDED lu SUBMITTED), `storyman update <epic> [Bn]`, `storyman done` qui appelle doneman, READY retiré ; bulk à deux verbes, `bulker <target>` sans verbe et resolve qui rebâtit le bulk (bulker 0.3.0). Commits `57508be` et `c976675`. Livrée en B2 avant bulk-resolve-copy (B1), sur instruction de l'opérateur : la composition avec le retrait d'AC-BULKRESOLVE-5 reste à livrer par bulk-resolve-copy.
- 2026-10-31 — [bulk-resolve-copy](../bulk-resolve-copy/bulk-resolve-copy.story.md), hors dossier, B1 : `bulker resolve` recopie la Resolution verbatim dans la `Resolution:` vide de la source, sans ligne de décision. La source l'emporte : `planRefresh` retire toute entrée dont la source porte une Resolution, le resolve en hérite ; CONFLICT quitte le format et le code ; une question divergente refuse tout le resolve (exit 3). L'`it.todo` de composition est livré. `@robusta/bulker` 0.4.0. Commits `2b0089e`, `67a56ea`, `b7e5b33`.
- 2026-10-31 — [relevant-oq](__done/relevant-oq/relevant-oq.story.md), B1 : la skill `relevant-oq` trie chaque doute avant écriture en `ask` (Resolution vide), `decide` (OQ signée `lgtm (<agent>)`, hors bulk) ou `nothing`. Chargée par storyman, bsman, la skill brainstorm, designman, epicman et boss ; `open-question`, `bulk`, le glossaire et le README alignés. boss gagne le run `rloq` : chaque story jusqu'au design DRAFT, resolve en début, bulk de l'epic en fin. Commit `a8249a1`.

## À faire

Rien : les trois stories sont SUBMITTED sur `epic/open-question-epic`, en attente du merge puis du passage à DONE.

## Décisions structurantes

- 2026-10-10 — Les OQ et les Gaps restent le point de contrôle humain ; l'epic réduit ce qui est posé, pas le mécanisme. Pourquoi : c'est par elles que Nicolas vérifie la direction avant que l'IA n'aille trop loin.
- 2026-10-10 — Un doute sans conséquence durable (outillage interchangeable) est tranché par l'IA : le plus moderne parmi les standards acceptés. Un doute qui engage la suite (le langage d'une librairie, donc ses consommateurs) reste posé. Réf : relevant-oq.
- 2026-10-10 — Le bulk n'a que deux verbes, `bulkman <epic>` et `bulkman resolve <epic>` ; `refresh` sort du vocabulaire des agents et des skills. Pourquoi : c'est l'usage réel, et refresh brouille le vocabulaire du LLM. Réf : bulk-oq-flow.
- 2026-10-10 — Les réponses s'intègrent par epic ou par batch : `epicman refine` délègue un `storyman refine` par story concernée et reçoit l'outil Task. Pourquoi : le refine story par story est le goulet observé, et le batch est l'unité de travail utile d'une epic. Réf : bulk-oq-flow. Remplacée le 2026-10-30 par `storyman update <epic> [Bn]`.
- 2026-10-30 — Un seul verbe d'itération, `update` : `<agent> <cible>` crée, `<agent> update <cible> [: événement]` itère. `storyman update` remplace `storyman refine`, qui reste un alias caché ; `designman update` et `epicman update` ne changent pas. Pourquoi : `refine` et `update` disaient la même chose selon l'agent. Réf : bulk-oq-flow.
- 2026-10-30 — `storyman update <epic> [Bn]` remplace `epicman refine` : un update par story de l'epic ou du batch qui porte une Resolution remplie. epicman n'écrit dans aucune story et ne gagne pas Task ; `epicman update` garde un seul sens. Une Resolution remplie de l'epic qui nomme une story relance cette story (OQ-BULKFLOW-4, lgtm le 2026-10-31). Pourquoi : ce sont des stories qu'on met à jour. Réf : bulk-oq-flow.
- 2026-10-30 — bulkman garde `resolve` ; `bulkman <epic>`, sans verbe, rassemble, et `refresh` reste un alias caché. Pourquoi : les documents livrés le citent encore. Réf : bulk-oq-flow.
- 2026-10-30 — READY sort de l'échelle, `storyman ready` et `epicman ready` disparaissent : « prête à coder » se lit ACTIVE avec un design APPROVED. DONE et `storyman done` restent. Tranche OQ-OPENQUESTION-3, et OQ-OPENQUESTION-2 pour `epicman ready`. Pourquoi : `storyman ready` est lourd et n'apporte rien. Réf : bulk-oq-flow.
- 2026-10-31 — LANDED devient SUBMITTED et `storyman land` devient `storyman submit`, `land` restant un alias caché : une story passe ACTIVE → SUBMITTED → DONE. Le push et la MR restent à l'humain. Une story déjà LANDED se lit SUBMITTED, sans réécriture. Pourquoi : en équipe, « landed » veut dire mergé, ce que ce statut ne doit pas suggérer. Réf : bulk-oq-flow.
- 2026-10-31 — L'humain n'invoque plus doneman : `storyman done` écrit DONE, puis lui délègue l'archivage dans `__done/` (OQ-BULKFLOW-5, lgtm). Pourquoi : un agent de moins à appeler à la main. Réf : bulk-oq-flow.
- 2026-10-31 — bulk-oq-flow devient la story des verbes Compound, slug inchangé. À son submit, epicman, en greffier, écrit la section « Workflow verbs » de `ubiquitous-language.md`. Réf : bulk-oq-flow.
- 2026-10-31 — bulk-resolve-copy possède la règle de retrait des entrées recopiées, dans `planRefresh` seul ; `runResolve` rebâtit le bulk en appelant `planRefresh` sur les sources recopiées, sans règle propre. Tranche Gap-OPENQUESTION-1 (lgtm Nicolas, 2026-10-31) : bulk-oq-flow ne porte que les verbes, la resynchronisation et `storyman update <epic>`. Pourquoi : une seule règle, un seul propriétaire. Réf : bulk-oq-flow.
- 2026-10-31 — bulk-oq-flow est livrée avant bulk-resolve-copy, sur instruction de l'opérateur : le blocage de B2 est levé. Le test de composition reste un `it.todo` jusqu'au retrait. Réf : bulk-oq-flow.
- 2026-10-31 — `CLAUDE.md` n'est écrit par aucun agent : sa part d'un plan de doc est un hand-off à l'humain. Réf : bulk-oq-flow.
- 2026-10-31 — La source l'emporte sur le bulk : une Resolution déjà dans la source n'est jamais écrasée, l'entrée quitte le bulk, CONFLICT disparaît du format et du code. Une question qui diffère de sa source refuse tout le resolve (exit 3). Pourquoi : la source porte la question et la réponse, le bulk ne fait que transporter ; recopier une réponse sous une autre question la falsifie. Réf : bulk-resolve-copy.
- 2026-10-31 — `epicman done` reste : epicman garde créer, update et done. Tranche OQ-OPENQUESTION-2 (« Non, garder `epicman done` », Nicolas), contre sa Proposition. Réf : bulk-oq-flow.
- 2026-10-31 — Un choix `decide` est une OQ ordinaire signée `lgtm (<agent>)`, pas une décision affirmée dans le corps ; elle n'entre jamais dans le bulk et l'update suivant l'intègre comme une réponse humaine. Remplace, pour le « comment », la décision du 2026-10-10 sur le doute sans conséquence durable. Pourquoi : l'humain peut la contester avant l'update. Réf : relevant-oq.
- 2026-10-31 — Les règles métier sortent du périmètre de relevant-oq : aucun agent Compound n'en propose ; l'alignement de la skill `business-rule` et des passages BR revient à business-rules-out (epic compound-plugins). Pourquoi : elles vivent dans le plugin `rb-business-rules`. Réf : relevant-oq.
- 2026-10-31 — Un run boss `rloq` pousse chaque story jusqu'au design DRAFT et rassemble les doutes pertinents du batch dans le bulk de l'epic, au lieu de s'arrêter à la première OQ pertinente. Pourquoi : Nicolas tranche un batch en un passage. Réf : relevant-oq.
- 2026-10-31 — L'implémentation d'une story écrit elle-même `ubiquitous-language.md` et `README.md` quand son plan de doc les vise : docman n'écrit jamais le glossaire. Réf : relevant-oq.

## Hors scope

- Le format d'une entrée (clé, Proposition, Rationale, Resolution) : inchangé.
- Le registre des BR et la route `registrar` : inchangés.

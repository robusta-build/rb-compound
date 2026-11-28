# Story : boss prépare une feature ou un epic jusqu'au code, sans interrompre Nicolas

**Dernière mise à jour :** 2026-11-03
**Feature :** boss-prepare
**Epic :** [compound-plugins-epic](../../compound-plugins.epic.md)
**Infix :** BOSSPREPARE
**Status :** DONE (2026-11-03, commit c414efe sur main)

## Story

**En tant que** Nicolas, qui pilote Compound au quotidien, **je veux** lancer `boss prepare <feature|epic>` pour que boss amène seul la story, le brainstorm et le design jusqu'au point où il peut coder, **afin de** ne répondre qu'une fois, aux seules questions qui engagent la feature, au lieu d'être relancé quinze fois pour des banalités.

## Contexte & objectif

Entre la story et le code, Nicolas enchaînait à la main updates, approbation du design et commits. `boss prepare` fait cette paperasse et ne lui remonte que les entrées `ask` triées par `relevant-oq`, en un passage d'arbitrage par batch ; `bulkman` et `bulkman resolve` restent des actions de Nicolas. Remplace batch-preparation ; mesure du succès par `action-audit summary`, affinée par audit-coverage.

## Livré

### Requirements

- R-BOSSPREPARE-01: §Input and the frontmatter `description` list `boss prepare <feature>`, `boss prepare <epic> [batch <Bn>]` and `boss <epic> batch <Bn>`; `prepare` needs an existing target (a story, an epic, an epic's batch) and accepts no `new story <name>`; an unknown name is refused, nothing written.
- R-BOSSPREPARE-02: `prepare` is a stop point between Phase 5 and Phase 6 in the "where to stop" list of §Input and in §Pipeline Overview; boss.md carries no second pipeline.
- R-BOSSPREPARE-03: rloq is the default: the CRITICAL `rloq` paragraph, the stop rule of §Phase 2 and step 3 of §Phase 5 no longer depend on the word, and no word reverts it; an `ask` entry blocks coding until its Resolution is filled, `lgtm` taking the Proposition.
- R-BOSSPREPARE-04: the target and the batches are read before the branch switch of Phase 1: a refusal or a `nothing to prepare` switches no branch and writes no file.
- R-BOSSPREPARE-21: on a story created or resumed, boss sorts every pending entry of the story before Phase 4, not only the new ones; the prompts to bsman and designman name the `ask` keys to assume.
- R-BOSSPREPARE-22: signing is unchanged: `lgtm (boss)` only in an empty Resolution of an entry sorted `decide` or `nothing`; an entry signed by its writer is left as is.
- R-BOSSPREPARE-23: Phase 5 approves only when no `ask` entry is pending in the story, the brainstorm or the design, every AC of the story appears in the design with its ID and its story text unchanged, and the design has a non-empty `## Boundaries`.
- R-BOSSPREPARE-24: a design failing the AC or Boundaries check gets one `designman update <story> : <AC keys> missing or rewritten, cite them verbatim or raise an ask Gap`; still failing, it stays DRAFT and the report names it.
- R-BOSSPREPARE-25: boss runs neither `bulkman` nor `bulker`, in any run; it reads the answers in the documents' `Resolution:` lines and those named by key in its prompt, and sends them to the owner's update as its event; an answer written in the bulk reaches boss only once Nicolas has run `bulkman resolve <epic>`; boss writes no Resolution for them.
- R-BOSSPREPARE-26: Phase 6 codes, one after the other in À faire order and on `epic/<epic>`, only the stories of the batch with no pending `ask` entry; the others stay at design DRAFT.
- R-BOSSPREPARE-41: boss reads the batches as `storyman update <epic> [Bn]` does: the bullets under `Batch Bn` of À faire, a link giving the story path, a "story à écrire" line giving the slug at its head; `Hors batch` bullets are never prepared.
- R-BOSSPREPARE-42: the current batch is the first `Batch Bn` of À faire holding a story not SUBMITTED; SUBMITTED, LANDED and DONE count as submitted, as does a story already moved to Fait.
- R-BOSSPREPARE-43: a "story à écrire" line becomes `storyman <slug> : <line text>`, written in the epic directory, then prepared as any story.
- R-BOSSPREPARE-44: `Bn` is coded only when every story of the batches above it is SUBMITTED; otherwise it is prepared, not coded, even when named by `batch <Bn>`. A pending hand-off never blocks.
- R-BOSSPREPARE-45: `boss <epic>` with all of `Bn` SUBMITTED prepares `Bn+1`, codes it when no `ask` entry is pending, otherwise stops; a story of `Bn` left on a `wip` commit stops the chaining.
- R-BOSSPREPARE-46: retired on 2026-11-03, boss runs no bulkman (number not reused).
- R-BOSSPREPARE-61: §Phase 8 replaces its two formats with the one of §Boundaries: story lines, hand-offs, then the run's `ask` entries (key, file, Proposition) most impactful first.
- R-BOSSPREPARE-62: a hand-off is an action left to Nicolas, on a file outside the agents' reach (global `CLAUDE.md`, `settings.json`), read from the reports of the agents called in the run (storyman submit, tddman, codeman); older stories and the epic are not scanned.
- R-BOSSPREPARE-63: the French TODO line of §Phase 2 on `epic <epic>` is replaced by R-BOSSPREPARE-41 to 45.

### Acceptance Criteria

- AC-BOSSPREPARE-1 : Given une feature dont la story existe, When Nicolas lance `boss prepare <feature>`, Then son brainstorm et son design existent, aucun code n'est écrit, un doute trié `nothing` n'a laissé aucune entrée, chaque entrée `decide` est signée par l'agent qui l'a écrite et boss ne signe que celles que leur auteur a laissées vides, et le design est APPROVED par boss quand aucune entrée `ask` n'est en attente.
- AC-BOSSPREPARE-2 : Given une story créée ou reprise par prepare, When elle porte une entrée `ask`, Then cette entrée est triée avant le brainstorm, le brainstorm et le design partent de sa Proposition, et la story s'arrête au design DRAFT.
- AC-BOSSPREPARE-3 : Given la fin d'un `boss prepare`, When Nicolas lit le rapport, Then il y trouve les entrées `ask` du run (clé, fichier, Proposition), les plus impactantes d'abord ; boss n'a ni rassemblé ni résolu le bulk, `bulkman` et `bulkman resolve` restant des actions de Nicolas ; aucune autre étape ne reste à faire avant de trancher.
- AC-BOSSPREPARE-4 : Given des Resolutions remplies par Nicolas dans les documents, directement ou recopiées depuis le bulk par son propre `bulkman resolve`, When il relance boss sur la même cible, Then chaque réponse est intégrée par le propriétaire du document, un design dont le contrat change repasse par le design, et aucune question déjà tranchée n'est reposée, y compris une réponse donnée dans la session ou dans le prompt de boss ; si seule une partie des entrées `ask` de Bn est tranchée, les stories sans entrée `ask` en attente sont codées l'une après l'autre, les autres restent au design DRAFT, et Bn+1 ne part pas.
- AC-BOSSPREPARE-5 : Given un epic dont epicman a défini les batches, When boss a lancé le batch Bn, ses stories codées l'une après l'autre, et que toutes sont SUBMITTED, Then boss prépare Bn+1 et le lance sans Nicolas s'il n'a aucune entrée `ask` en attente, sinon il s'arrête sur un seul passage d'arbitrage ; un hand-off laissé à Nicolas par une story de Bn (`CLAUDE.md` global, `settings.json`) ne bloque pas Bn+1 et le rapport le nomme en premier ; une story de Bn non SUBMITTED (tests rouges, commit wip) empêche Bn+1 d'être codé, même nommé par `boss <epic> batch Bn+1` qui le prépare quand même, et le rapport nomme les stories inachevées.
- AC-BOSSPREPARE-6 : Given un design écrit pendant prepare, When boss s'apprête à l'approuver, Then il ne l'approuve que s'il cite chaque AC de la story sans le réécrire et trace ses Boundaries ; un AC abandonné ou réécrit devient une entrée `ask` et le design reste DRAFT.
- AC-BOSSPREPARE-7 : Given les cas limites de lecture des batches, When Nicolas lance `boss prepare <epic>`, Then un epic sans aucun « Batch Bn » dans À faire ne donne aucune écriture et un renvoi à `epicman <epic>` ; une cible dont toutes les stories sont SUBMITTED donne « rien à préparer » ; une story « Hors batch » n'est jamais préparée ; une ligne « story à écrire » sans fichier fait créer la story par storyman dans le dossier de l'epic, puis préparer comme en AC-BOSSPREPARE-1.

## Boundaries

### CLI API of agent `boss` — modified

Client code : Nicolas, ou l'agent principal, depuis le checkout du projet.

- Invocations nouvelles : `boss prepare <feature>`, `boss prepare <epic> [batch <Bn>]`, `boss <epic> batch <Bn>`. `prepare` exige une cible existante : une story, un epic (son batch courant) ou un batch d'epic ; un nom inconnu est refusé, rien n'est écrit.
- Invocations existantes : `boss <feature>`, `boss new story <name>` (run complet, inchangé), `boss <epic>`, `until <étape>` ; rloq est le défaut, aucun mot ne le révoque.
- Arrêt : `prepare` s'arrête après l'approbation du design, avant le code.
- Sortie : le rapport de fin de run, une ligne par story (étape atteinte, commit), puis les hand-offs en attente, puis les entrées `ask` du run (clé, fichier, Proposition), les plus impactantes d'abord.
- Agents appelés, API inchangées : storyman, bsman, designman, epicman, tddman, codeman. boss n'appelle jamais bulkman ni `bulker`.
- boss lit les batches dans le `.epic.md` et ne l'écrit jamais : leur contenu appartient à epicman.

## Décisions

- 2026-11-03 — réouverte : boss n'utilise plus le bulk (Gap-BOSSPREPARE-1) et `prepare` exige une cible existante (Gap-BOSSPREPARE-5) ; R-BOSSPREPARE-01, 25, 45, 61 et AC-BOSSPREPARE-1, 3, 4 changent, R-BOSSPREPARE-46 est retirée, le design repasse par designman.
- 2026-11-03 — boss ne lance jamais `bulkman` ni `bulkman resolve`, dans aucun run : ce sont des actions de Nicolas. Le rapport porte les entrées `ask` du run, les plus impactantes d'abord. Pourquoi : réponse de Nicolas à Gap-BOSSPREPARE-1.
- 2026-11-03 — `boss prepare` exige une story, un epic (il travaille alors sur le batch courant) ou un batch d'epic existants ; pas de `boss prepare new story <name>`. Une ligne « story à écrire » d'un batch reste préparée : la cible est le batch, et la ligne est la source de la story. `boss new story <name>` hors prepare est inchangé. Pourquoi : réponse de Nicolas à Gap-BOSSPREPARE-5.

## Documentation updates

- changed §Input, §Pipeline Overview, §Phase 2, §Commits et §Phase 8 in `agents/boss.md` (commits da1c6a2, c414efe)
- changed la section `boss` in `README.md` : verbe prepare sur une cible existante, passage d'arbitrage unique, reprise par `boss <feature>` ou `boss <epic>`, enchaînement des batches ; boss ne lance pas bulkman, une réponse du bulk compte après `bulkman resolve <epic>`
- changed les entrées `bulkman <epic>` et resolve in `ubiquitous-language.md` : « run by the human »
- handed off la Code Routine et l'exception boss de §Git Commits in `CLAUDE.md` (global) : texte rendu par docman au submit du 2026-11-03, à coller par Nicolas

## Dependencies

- routine-split (B1) : levée côté code ; le texte de la Code Routine en hand-off se colle avant que routine-split ne la déplace.

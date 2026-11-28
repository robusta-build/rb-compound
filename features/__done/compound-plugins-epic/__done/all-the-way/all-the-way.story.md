# Story : boss va jusqu'au bout par défaut, et sans aucun arrêt avec atw

**Dernière mise à jour :** 2026-11-03
**Feature :** all-the-way
**Epic :** [compound-plugins-epic](../../compound-plugins.epic.md)
**Infix :** ALLTHEWAY
**Status :** DONE (2026-11-03, commit 82f9646 sur main)

## Story

**En tant que** Nicolas, **je veux** que `boss <feature|epic|batch>` aille du story au submit en ne s'arrêtant que sur les questions qui engagent la feature, et que `boss all the way <cible>` (`atw`) aille au bout sans s'arrêter du tout, **afin de** ne plus relancer boss après un arrêt que je n'ai pas demandé.

## Contexte & objectif

`boss <x>` va au submit en rloq : seule une entrée `ask` en attente arrête une story à son design DRAFT. `boss atw <x>` tranche lui-même les entrées `ask`, signe, trace et va au bout ; les artefacts cassés et le verrou entre batches arrêtent encore dans les deux modes. Une epic se lance par `boss <epic> [batch <Bn>]`, et `boss prepare` reste une commande à part, lancée avant boss.

## Livré

### Requirements

- R-ALLTHEWAY-01: §Input and the frontmatter `description` follow the grammar of §Boundaries: `boss <feature>`, `boss <epic> [batch <Bn>]` and `boss new story <name>`, each with the `atw` / `all the way` prefix and the `<stop>` suffix; `boss prepare` is presented as a separate command run before boss, not as the nominal path.
- R-ALLTHEWAY-02: §Phase 2 Target resolves a name to `features/**/<name>/<name>.story.md`, or to an epic: a directory `features/**/<name>/` holding a `*.epic.md`, as `storyman update <epic>` reads it; `__done/`, `__future/` and `__chore/` excluded; a path is read as is.
- R-ALLTHEWAY-03: the four new refusals of §Boundaries join the refusal list of §Phase 2 and the REJECT lines of §Input, with their reply.
- R-ALLTHEWAY-04: the mode is read only right after `boss`; `rloq` is ignored wherever it stands. The wording « takes the story all the way » of §Input is rewritten (« to submit »), so that no example of the prompt reads as atw.
- R-ALLTHEWAY-05: the "where to stop" list of §Input holds story, brainstorm, design, code and submit; `prepare` leaves it and stays a command whose stop combines with `<stop>`, the earlier wins. `jusqu'au <step>` and `jusqu'à la <step>` read as `until <step>`. The ACCEPT examples that deduce a stop from free text (« donne moi les OQs pertinentes du brainstorm ») are rewritten with an explicit `<stop>`.
- R-ALLTHEWAY-21: the CRITICAL rloq paragraph states both modes: rloq by default, a pending `ask` entry stops its story at design DRAFT; atw stops on no `ask` entry. « No word reverts it » is removed.
- R-ALLTHEWAY-22: the common stops of §Boundaries are listed once, in §Pipeline Overview, as a closed list valid in both modes; the CRITICAL paragraph on running to submit points to it.
- R-ALLTHEWAY-23: the stop rule of §Phase 2 and step 4 of §Phase 5 apply the pending-`ask` stop in rloq only; the failed Phase 5 check stops in both modes; in atw, step 5 approves with `validated by boss atw`.
- R-ALLTHEWAY-24: §Phase 7: a `storyman submit` that stops leaves its story there; the batch goes on with its other stories, and the lock holds the next batch.
- R-ALLTHEWAY-25: §Phase 2 Batches, `boss <epic>`: once every story of `Bn` is submitted, `Bn+1` runs like `Bn`; the run ends on the lock, on an empty À faire, or after `Bn` with `batch <Bn>`.
- R-ALLTHEWAY-41: §Sorting Open Questions, in atw: each entry sorted `ask` with an empty Resolution gets the option boss judges best, the Proposition or another, read from the entry, its Rationale, its sources and the defaults of `relevant-oq`; signed `lgtm (boss atw)` or `lgtm (boss atw) : <option>`. `decide` and `nothing` keep `lgtm (boss)`.
- R-ALLTHEWAY-42: on a story created or resumed in atw, every pending `ask` entry of its story, brainstorm and design is decided before the story advances, not only the new ones.
- R-ALLTHEWAY-43: an atw signature goes to its owner before the next agent of the story starts: story and brainstorm through `storyman update <story> avec brainstorm`, design through `designman update <story> : fold the resolved entries`. Until folded, the prompts of the next agents name each retained option by key. A fold that changes a contract sends the design back to DRAFT, and Phase 5 approves it again.
- R-ALLTHEWAY-44: the routing rule of §Phase 2 (« a filled Resolution other than an agent signature ») counts an atw signature as an answer, in every run, atw or not: a later `boss <feature>` routes an unfolded atw signature to its owner and never stops on it.
- R-ALLTHEWAY-45: the entries born in a fold update are sorted and decided the same way, with one more owner update: two rounds per document and per phase, then the entries left signed fold on the owner's next pass and do not hold the approval (OQ-ALLTHEWAY-10).
- R-ALLTHEWAY-46: each decided entry gets its line in `decisions-and-questions.md`, in the format of §Boundaries, confidence on the high / medium / low scale the log already uses.
- R-ALLTHEWAY-47: the guarantee of §Sorting Open Questions on design-doc writes adds the atw signature; boss never writes a filled Resolution nor `<epic>.epic.md`.
- R-ALLTHEWAY-61: §Phase 2 "Where each story stands" gets a row before the brainstorm rows: story ACTIVE with its design IMPLEMENTED (a story reopened by `storyman update`) → `designman update <story> : story reopened: <reason of its « réouverte » Décisions line>`, then Phase 5. boss reads the statuses only and compares no date.
- R-ALLTHEWAY-62: §Phase 8 adds the `Decided by boss atw` block of §Boundaries after Hand-offs, most impactful first, one line per entry: key, file, retained option, the Proposition when set aside; the header names the mode.
- R-ALLTHEWAY-63: §Phase 8 story lines name the common stop that ended a story, in the forms of §Boundaries.

### Acceptance Criteria

- AC-ALLTHEWAY-1 : Given une story existante sans entrée `ask` en attente, When Nicolas lance `boss <feature>` sans autre mot, Then boss enchaîne brainstorm, design approuvé, code, documentation et submit, sans s'arrêter avant le code.
- AC-ALLTHEWAY-2 : Given une story qui porte une entrée `ask` en attente, When Nicolas lance `boss <feature>`, Then la story va jusqu'à son design DRAFT en supposant la Proposition, ne passe pas au code, et le rapport liste l'entrée (clé, fichier, Proposition).
- AC-ALLTHEWAY-3 : Given un epic découpé en batches, When Nicolas lance `boss <epic>`, Then boss part du batch courant et enchaîne les batches, une story codée après l'autre, sous le verrou actuel entre batches ; `boss <epic> batch <Bn>` s'arrête après Bn.
- AC-ALLTHEWAY-4 : Given des entrées `ask` en attente dans la cible, When Nicolas lance `boss all the way <cible>` ou `boss atw <cible>`, Then boss retient pour chacune l'option qu'il juge la meilleure, la Proposition ou une autre, signe `lgtm (boss atw)` quand il retient la Proposition et `lgtm (boss atw) : <option retenue>` sinon, les agents suivants partent de l'option retenue, puis boss approuve le design, code et soumet sans s'arrêter, et pour un epic enchaîne les batches.
- AC-ALLTHEWAY-5 : Given un run atw terminé, When Nicolas relit, Then chaque entrée tranchée par boss a sa ligne dans `decisions-and-questions.md` (clé, fichier, option retenue, confiance), le rapport les liste à part, les plus impactantes d'abord ; un `storyman update <feature> : <événement>` qui conteste un choix rouvre la story en ACTIVE, même SUBMITTED, et le prochain `boss <feature>` reprend de là.
- AC-ALLTHEWAY-6 : Given une demande avec `until <step>` ou « jusqu'à / jusqu'au <step> », avec ou sans atw, When boss l'exécute, Then il s'arrête à cette étape et à aucune autre ; sans ces formes, aucun arrêt n'est déduit du texte de la demande.
- AC-ALLTHEWAY-7 : Given les cas limites, When on les rejoue, Then sans le mot `atw` ou `all the way` dans la demande, boss ne tranche jamais une entrée `ask`, et une entrée signée `lgtm (boss atw)` par un run précédent compte comme répondue ; une Resolution déjà remplie par Nicolas n'est jamais réécrite ; `rloq` à côté de `atw` ne change rien ; atw ne contourne que les entrées `ask` : des tests rouges après deux reprises, un agent BLOCKED ou un design qui ne cite pas tous les AC ou n'a pas de Boundaries après une reprise arrêtent encore la story avant le code ou sur un commit `wip`, un `storyman submit` arrêté laisse sa story où il l'a laissée sans arrêter les autres stories du batch, et le verrou entre batches tient ; `boss prepare <x>` s'arrête toujours au design approuvé, sans code.

## Boundaries

### CLI API of agent `boss` — modified

Client code : Nicolas, ou l'agent principal, depuis le checkout du projet.

- Invocations : `boss [atw | all the way] <cible> [until <step> | jusqu'au <step> | jusqu'à la <step>]`, la cible étant `<feature>`, `<story path>`, `<epic> [batch <Bn>]` (un dossier qui porte un `*.epic.md`) ou `new story <name>` ; `<step>` parmi story, brainstorm, design, code, submit. Le mode n'est lu que juste après `boss`.
- Inchangées : `boss prepare <feature>`, `boss prepare <epic> [batch <Bn>]`, commande à part et non alias d'`until`.
- Refusées, rien écrit, aucune branche changée, avec la forme acceptée : `prepare` avec `atw` ou `all the way` ; un nom à la fois story et dossier d'epic ; un `<step>` inconnu.
- Modes : rloq par défaut, une entrée `ask` en attente arrête sa story au design DRAFT ; atw ne s'arrête sur aucune entrée `ask`. Arrêts communs, liste fermée : `<stop>`, tests rouges après deux reprises (commit `wip`), agent BLOCKED, contrôle de design de la Phase 5 encore en échec après un `designman update`, verrou entre batches.
- Écritures nouvelles en atw : la Resolution vide d'une entrée `ask` de la story, du brainstorm ou du design, `lgtm (boss atw)` ou `lgtm (boss atw) : <option>` ; une ligne `D<n> — atw <key> — <file> — retained: … Set aside: … Confidence: …` dans `decisions-and-questions.md` ; l'approbation `validated by boss atw`. Le `*.epic.md` n'est jamais écrit par boss.
- Sortie : le rapport actuel ; l'en-tête nomme le mode, chaque story arrêtée nomme son arrêt, et un bloc `Decided by boss atw` suit les Hand-offs.
- Agents appelés, API inchangées : storyman, bsman, designman, tddman, codeman ; jamais bulkman ni `bulker`, qui lit déjà toute Resolution non vide comme remplie.

## Décisions

- 2026-11-03 — `boss <x>` va au submit en rloq ; `boss all the way <x>` (`atw`) tranche les entrées `ask` ; `boss prepare` reste une commande à part (OQ-ALLTHEWAY-1, 2 et 3, Nicolas). Pourquoi : chaque arrêt non demandé coûte une relance.
- 2026-11-03 — atw signe `lgtm (boss atw)` pour la Proposition, `lgtm (boss atw) : <option retenue>` sinon (OQ-ALLTHEWAY-4, Nicolas). Pourquoi : sans l'option écrite, l'intégrateur plierait la Proposition.
- 2026-11-03 — Le contrôle de design de la Phase 5 arrête encore la story dans les deux modes (Gap-ALLTHEWAY-5, lgtm (boss)). Pourquoi : un design sans tous ses AC est un artefact cassé, comme un test rouge.
- 2026-11-03 — « jusqu'à / jusqu'au <step> » se lit `until <step>` ; aucune autre formulation n'arrête (Gap-ALLTHEWAY-6, lgtm (boss)).
- 2026-11-03 — `open-question` et `relevant-oq`, qui partent dans le plugin gratuit, énoncent la règle générique `lgtm (<agent> <mode>)[ : <option>]` sans nommer boss ni atw (OQ-ALLTHEWAY-7).
- 2026-11-03 — Un `until` à étape inconnue est refusé (OQ-ALLTHEWAY-9) ; en atw, deux tours de fold par document et par phase, les restes se plient au passage suivant (OQ-ALLTHEWAY-10). Les deux lgtm (designman).

## Documentation updates

- changed the frontmatter, §Input, the CRITICAL rloq paragraph, §Pipeline Overview, §Phase 2, §Sorting Open Questions, §Phase 5, §Phase 7 and §Phase 8 in `agents/boss.md` (commit 82f9646)
- changed the `boss` section in `README.md` : run complet par défaut, atw, `boss <epic> [batch <Bn>]`, prepare présentée comme une commande à part, avant le run
- changed §Rules in `skills/open-question/SKILL.md` and the « an agent decides » sentence in `skills/relevant-oq/SKILL.md` : règle générique `lgtm (<agent> <mode>)[ : <option>]`, sans nommer boss ni atw
- changed §Authority rule in `skills/bulk/SKILL.md` : la forme `lgtm (<agent> <mode>)[ : <option>]` ne rentre pas dans le bulk
- changed the Proposition, Rationale, Resolution entry in `ubiquitous-language.md` : deux signatures d'agent
- changed the epic invocation of the Boundaries to `boss <epic> batch <Bn>` in `features/compound-plugins-epic/compound-plugins.epic.md` (epicman)
- changed §Slang Reference in `CLAUDE.md` (global) : `atw` à côté de `rloq` (hand-off de Nicolas, commit a1d03cc)
- changed the step 5 approval exception of the Code Routine in `CLAUDE.md` (global) : en atw, boss tranche les entrées `ask` et approuve, `validated by boss atw` (hand-off de Nicolas, commit a1d03cc)
- changed the boss exception of §Git Commits in `CLAUDE.md` (global) : forme générique « a `boss` request », écrite par Nicolas (commit a1d03cc)

## Dependencies

- routine-split (B1) déplace la Code Routine et le slang hors de `CLAUDE.md` : les trois puces `CLAUDE.md` vont là où le texte vit quand Nicolas les colle.
- boss-prepare, SUBMITTED sur `epic/compound-plugins-epic` et non mergée : amendée sur la même branche, levée.

---
feature: rloq-atw
infix: RLOQATW
status: DONE
statusDate: '2026-12-20'
commit: '4a82a01'
branch: 'epic/agent-iteration-4'
---
# Story : En ATW, le Boss répond à toute RLOQ

## Story

En tant que Nicolas, je veux que le Boss en mode ATW réponde lui-même à chaque RLOQ, afin de n'être sollicité que sur les sept motifs d'arrêt de la liste fermée.

## Contexte & objectif

Batch B4 de l'épique `harness`, action 4, texte seul. En ATW et en PMF le Boss répond à chaque RLOQ (`lgtm (boss atw)`, ligne `D<n>` au registre avec le pourquoi et le coût) et ne s'arrête que sur un motif de la liste ; la règle vit une fois dans `skills/boss-method/references/atw.md`, et les phrases « seul l'humain remplit » des skills sont devenues mode-neutres.

## Livré

### Requirements

- R-RLOQATW-01: §Decision protocol holds the protocol of §Boundaries, in its order: scope, when, filled Resolution and resume, option, cost, write, stop, epic entries, fold, pmf.
- R-RLOQATW-02: an RLOQ is answered with a `D<n>` line written before `lgtm (boss atw)[ : <option>]`, cost among the three levels.
- R-RLOQATW-03: an RLOQ under a motive stays empty, writes no line, stops the run; the stop names the motive number and the entry's key; the signatures and lines already written are committed in the docs commit of the stage reached.
- R-RLOQATW-04: a `touches-outside` cost without a motive is re-rated and written, never a stop.
- R-RLOQATW-05: in atw, an epic RLOQ is answered only under the scope rule; otherwise it stays empty, goes to the report, is not a stop. In pmf, every pending epic RLOQ is answered.
- R-RLOQATW-06: §Scope and precedence makes §Decision protocol apply in pmf.
- R-RLOQATW-21: §Sorting Open Questions keeps the common rules and the rloq path, and points to `atw.md` §Decision protocol for `RLOQ, atw or pmf`; no atw answer rule remains in it.
- R-RLOQATW-22: the `atw` bullet of the mode list points to `atw.md` §Decision protocol.
- R-RLOQATW-23: the epic exception of §Sorting Open Questions allows the atw epic signatures, nothing else.
- R-RLOQATW-24: Phase 8 carries, in atw, the `RLOQs` block of the epic entries outside the scope and the `Not reached` block; rloq blocks unchanged.
- R-RLOQATW-25: §pmf step 1 applies `atw.md` §Decision protocol; the pmf report carries the `Stopped:` line on a step 1 stop.
- R-RLOQATW-26: `stop-list.md` covers the RLOQ stops of pmf in its first sentence, and §Not a stop points to `atw.md` §Decision protocol.
- R-RLOQATW-27: the README's pmf bullet says boss answers every pending RLOQ of the epic, the batch filter being atw only.
- R-RLOQATW-41: `open-question` §Rules names the human, boss in atw or pmf, and the entry's writer as the three writers of a Resolution, at the same level.
- R-RLOQATW-42: `open-question` and `relevant-oq` carry none of the phrases of §Boundaries in their old form; the signature grammar is unchanged.
- R-RLOQATW-43: the glossary entries Open Question, RLOQ and Resolution, and the RLOQ acronym of `compound-routine/SKILL.md`, name the same writers as `open-question` §Rules; "for the human to arbitrate" no longer appears.
- R-RLOQATW-61: storyman, bsman, designman and epicman methods, the epic template and the `brainstorm` skill carry the mode-neutral sentence in place of the phrases of §Boundaries.
- R-RLOQATW-62: no sub-agent receives the mode for this sentence; the `## ATW mode` sections are unchanged.
- R-RLOQATW-81: in the files of the plan, `designman-method/references/bulk.md` excluded, none of these remain: "only the human fills", "filled by the human alone", "the human has not arbitrated", "the human fills", "a human arbitration", "the human must arbitrate", "the human arbitrates", "the human's act", "the question the human decides", "decision for the human".

### Acceptance Criteria

- AC-RLOQATW-1 : Given une RLOQ pendante en ATW ou en PMF (story, brainstorm, design, ou épique selon AC-RLOQATW-8, Gap ou OQ) qu'aucun motif de la liste ne concerne, When le Boss la traite, Then sa Resolution porte `lgtm (boss atw)` (ou `lgtm (boss atw) : <option>`) et le registre de décisions contient une ligne avec la décision, le pourquoi et le coût parmi les trois niveaux imposés.
- AC-RLOQATW-2 : Given une RLOQ en ATW, When un motif de la liste s'applique (par exemple une opération irréversible), Then la Resolution reste vide, l'arrêt est consigné avec le numéro du motif et Nicolas reçoit cette seule question ; When aucun motif ne s'applique, y compris pour un coût évalué « touche l'extérieur », Then le Boss réévalue le coût et écrit la ligne au lieu de s'arrêter.
- AC-RLOQATW-4 : Given les fichiers nommés dans Documentation updates, `references/bulk.md` de designman exclu, When on cherche les phrases « only the human fills », « filled by the human alone », « the human has not arbitrated », « the human fills », « a human arbitration », « the human must arbitrate », « the human arbitrates », « the human's act », « the question the human decides », « decision for the human » (R-RLOQATW-81 du design), Then aucune ne reste, et les phrases réécrites se lisent pareil en rloq et en ATW.
- AC-RLOQATW-5 : Given le mode rloq (défaut), When le Boss traite une RLOQ, Then rien ne change : Resolution vide, Proposition supposée, entrée au rapport.
- AC-RLOQATW-6 : Given une épique ATW terminée, When on relit les stories, brainstorms, designs du batch et son registre, Then aucune RLOQ du batch ne reste en attente hors motif d'arrêt, et chaque réponse du Boss a sa ligne au registre.
- AC-RLOQATW-7 : Given les cas limites, When ils sont rejoués, Then une Resolution déjà remplie (humain ou autre agent) n'est jamais réécrite ; la ligne `- Rloq:` de l'auteur n'est jamais modifiée par la réponse ; un `lgtm (<agent>)` qui contredit un AC reste signalé en tête du rapport au lieu d'être écrasé ; une entrée née pendant le repli d'une réponse est décidée au tour suivant ; une Proposition qui contredit un AC de la story n'est pas retenue (autre option, ou arrêt sur le motif 4), jamais une signature qui défait l'AC ; un arrêt sur une entrée laisse les entrées déjà signées avec leur signature et leur ligne de registre, et les entrées non décidées vides, listées au rapport avec le numéro du motif ; un Boss repris entre l'écriture de la ligne `D<n>` et celle de la Resolution remplit la Resolution d'après la ligne existante sans écrire de seconde ligne ; une RLOQ d'un document que le run n'a pas touché reçoit aucune réponse.
- AC-RLOQATW-8 : Given une RLOQ de l'épique en ATW, When une story du batch lancé la cite par sa clé ou que sa Proposition porte sur un fichier ou une boundary de ces stories, Then le Boss y répond comme à toute RLOQ ; sinon elle reste vide, va au rapport et ne compte pas comme un arrêt. En PMF, le filtre ne s'applique pas : le Boss répond à toute RLOQ pendante de l'épique ; Réf : Gap-RLOQATW-8.

## Boundaries

Aucune API de code touchée : la story modifie des consignes (skills). Les boundaries entre packages restent celles de l'épique : `boss-method` modifié (`rloq-atw`, dont `references/atw.md`), `*-method` des sous-agents et `relevant-oq`, `open-question` en prose seule. Les sections de `skills/boss-method/SKILL.md` que reintegration-steps touche ne sont pas réécrites ici. Le mode `boss prepare` n'est pas retiré par cette story : sa suppression est une story de l'épique `harness`, après atw-instructions (B3) ; Réf : OQ-RLOQATW-3.

## Documentation updates

- changé la règle « seul l'humain remplit une RLOQ » dans `skills/open-question/SKILL.md` et `skills/relevant-oq/SKILL.md` — why: l'exception ATW y devient une règle au même niveau, pas une phrase à part
- changé `skills/boss-method/references/atw.md` — why: la règle de réponse du Boss en ATW y vit une seule fois (pourquoi, coût, motif d'arrêt, entrées d'épique)
- changé §Sorting Open Questions dans `skills/boss-method/SKILL.md` — why: garde le chemin rloq et les règles communes, renvoie à `atw.md` pour la ligne `RLOQ, atw`
- changé les phrases équivalentes dans `skills/storyman-method/`, `skills/bsman-method/`, `skills/designman-method/`, `skills/epicman-method/` — why: phrase mode-neutre, le chemin ATW ne renvoie plus à l'humain
- changé les entrées Open Question, RLOQ et Resolution de `skills/compound-routine/references/ubiquitous-language.md` — why: elles écrivent encore « the human must arbitrate », « for the human to arbitrate » et « only the human fills it »
- changé l'acronyme RLOQ dans `skills/compound-routine/SKILL.md` — why: « the human arbitrates » devient une formule qui vaut en rloq et en ATW
- changé la section Open Questions de `skills/brainstorm/SKILL.md` — why: « an empty `Resolution:` the human fills » devient la phrase mode-neutre
- changé la puce pmf de `README.md` — why: dire qu'en pmf le Boss répond à toute RLOQ pendante de l'épique, le filtre du batch ne valant que pour atw ; Réf : Gap-RLOQATW-8
- changé la puce atw de `README.md` (« a decision that would touch outside the epic stops the run ») — why: un coût « touche l'extérieur » est réévalué sans motif d'arrêt (AC-RLOQATW-2) ; la puce doit citer la liste d'arrêts, non cette phrase

## Dependencies

- Dep 1: atw-instructions (B3) — lifted
- Dep 2: stop-list et decision-register (B2) — lifted

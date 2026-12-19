---
feature: rloqbot
infix: RLOQBOT
status: ACTIVE
dependsOn: cost-baseline
---

# Story : rloqbot, au plus une RLOQ sur cinq entrées

## Story

En tant que Nicolas, je veux qu'un bot sur Haiku relise chaque entrée triée RLOQ par un agent, et que le taux de RLOQ se lise chaque semaine, afin de n'arbitrer qu'une entrée sur cinq au plus sans perdre de vraie RLOQ.

## Contexte & objectif

Trop d'entrées partent à l'arbitrage. Mesure grossière du 2026-12-19 sur les historiques git des projets Compound de la machine, depuis le 2026-11-16 : 619 lignes `Rloq: true` ajoutées pour 202 `Rloq: false`, environ 75 % de RLOQ. Une entrée réécrite ou recopiée dans un bulk y compte plusieurs fois ; l'issue `nothing` de `relevant-oq` n'écrit rien et n'y entre pas. Objectif : au plus une entrée sur cinq (20 %). Garde-fou : ne pas perdre de vraies RLOQ ; une entrée décidée par un agent alors que Nicolas aurait voulu l'arbitrer est un faux négatif, compté à côté du taux. Le garde-fou prime : si les étiquettes de Nicolas montrent plus de 20 % de vraies RLOQ, l'analyse le dit et l'objectif se relit.

Le tri vit dans le skill `rbc:relevant-oq`, chargé par storyman, bsman, le skill brainstorm, designman et epicman avant d'écrire une entrée, et par boss qui retrie les nouvelles entrées après chaque agent. rloqbot relit chaque nouvelle entrée triée RLOQ. Aucun agent écrivain ne le lance : chacun rend `Launch: rbc:rloqbot <document>` à son appelant, boss ou la session principale (bsman, designman et epicman n'ont pas l'outil Agent, storyman ne lance pas d'agent en update).

Ordre : l'analyse d'abord, avant tout changement ; puis la recherche du prompt engineer et l'étiquetage ; puis le design, le bot et son éval. Analyse, recherche et étiquetage se font en session principale avec Nicolas : aucun agent Compound n'a la recherche web, et l'étiquetage revient à Nicolas. La story est livrée quand rloqbot tient ses seuils d'éval et que la mesure tourne ; l'objectif se suit ensuite semaine après semaine. Les critères de `relevant-oq` ne changent pas ici : une cause que l'analyse attribue au skill devient une itération suivante.

## Acceptance Criteria

- AC-RLOQBOT-1 : Given un échantillon d'entrées réelles des projets Compound de la machine, tous agents écrivains, When l'analyse est rendue, avant tout changement d'agent ou de skill, Then chaque cause d'un classement en RLOQ y figure avec sa part de l'échantillon, le critère de `relevant-oq` invoqué et un exemple, et la part de vraies RLOQ selon les étiquettes de Nicolas y est comparée à l'objectif de 20 %.
- AC-RLOQBOT-2 : Given les historiques git des projets Compound, When Nicolas lit les KPI de la semaine, Then il y lit le taux de RLOQ, entrées laissées à l'arbitrage sur entrées écrites, global et par agent écrivain, et le nombre de faux négatifs à côté ; les semaines depuis le 2026-11-16 y sont, base d'avant rloqbot (OQ-RLOQBOT-5).
- AC-RLOQBOT-3 : Given une entrée triée à décider et signée par un agent ou par rloqbot, When Nicolas remplace sa réponse signée, Then elle compte un faux négatif dans la semaine, pour le signataire.
- AC-RLOQBOT-4 : Given le prompt engineer, en session principale, When il rend sa recherche, avant le design, Then une note du dossier de la feature liste les techniques de classifieur par LLM retenues et écartées, chacune avec une source datée de moins de 3 mois à la date de la recherche, et le prompt de rloqbot applique les techniques retenues.
- AC-RLOQBOT-5 : Given le jeu d'entrées réelles étiquetées par Nicolas, dont une part jamais montrée pendant la construction du bot (OQ-RLOQBOT-2), When la suite d'evals de rloqbot tourne sur Haiku, Then elle rend pour chaque entrée le verdict du bot et l'étiquette de Nicolas, et rloqbot n'est livré qu'aux seuils de OQ-RLOQBOT-4 ; toute nouvelle version de son prompt rejoue la suite avant d'être livrée.
- AC-RLOQBOT-6 : Given un agent qui vient d'écrire des entrées triées RLOQ, When son appelant lance rloqbot sur le document, Then rloqbot rend un verdict par entrée, sur Haiku quel que soit le modèle de la session (OQ-RLOQBOT-6) ; une entrée qu'il juge à décider ne part plus à l'arbitrage et porte sa signature (OQ-RLOQBOT-1).
- AC-RLOQBOT-7 : Given les cas limites, When ils sont rejoués, Then une entrée recopiée dans un bulk, déplacée du brainstorm vers la story ou réécrite compte une seule fois dans le taux ; rloqbot ne touche ni une entrée déjà répondue ni une entrée triée à décider, et ne supprime aucune entrée ; rloqbot absent ou en échec laisse l'entrée RLOQ ; une RLOQ tranchée par boss en atw reste une RLOQ dans le taux.

## Boundaries

Les noms de fichiers et de commandes sont des esquisses, fixés par designman.

```likec4
specification {
  element app
  element module
  element external
  tag modified
}
model {
  nicolas = external 'Nicolas (terminal)'
  rbc = app {
    #modified
  }
  go = module 'go (rbc)' {
    #modified
  }
  nicolas -> go 'CLI'
}
```

- CLI API of module `go` (`rbc`) — modified

Client code : Nicolas au terminal.

```
rbc cost, KPI of the week (cost-baseline)   + RLOQ rate, overall and per writing agent; + false negatives (OQ-RLOQBOT-5)
                                            reads the git history of the Compound documents
```

- library API of package `agents` in app `rbc` — modified

Client code : boss et la session principale, qui lancent rloqbot ; Claude Code, qui lit son frontmatter.

```
agents/rloqbot.md                     new, model: haiku (OQ-RLOQBOT-6)
                                      in: a document path; reads its new entries with Rloq: true and an empty Answer
                                      out: RLOQ | decide per entry; decide writes Answer: lgtm (rloqbot), Rloq line kept (OQ-RLOQBOT-1)
storyman, bsman, designman, epicman   final message + Launch: rbc:rloqbot <document> when they wrote an entry sorted RLOQ
boss                                  launches it after each writing agent
```

- library API of package `open-question` in app `rbc` — modified : `lgtm (rloqbot)` rejoint les signataires d'une réponse (OQ-RLOQBOT-1).
- library API of package `relevant-oq` in app `rbc` — modified : les entrées triées RLOQ passent ensuite par rloqbot ; les quatre critères ne changent pas.
- library API of package `brainstorm` in app `rbc` — modified : la session principale qui le joue lance rloqbot après avoir écrit ses entrées.
- library API of package `compound-routine` in app `rbc` — modified : rloqbot parmi les bots, lancé sans le modèle de la session (OQ-RLOQBOT-6).
- library API of package `evals` in app `rbc` — modified

Client code : `claude plugin eval`.

```
evals/rloqbot/   new suite: one case per held-out labelled entry, a grader compares the verdict with Nicolas's label
```

## Open Questions & Gaps

- OQ-RLOQBOT-1: Quand le bot de tri juge à décider une entrée que son auteur a triée RLOQ, signe-t-il sa réponse en gardant la ligne Rloq, ou réécrit-il cette ligne ?
- Proposition : il signe `Answer: lgtm (rloqbot)` et garde `Rloq: true`, comme boss signe `lgtm (boss)` aujourd'hui une entrée qu'il trie à décider ; `open-question` compte rloqbot parmi les signataires.
- Rationale : la ligne Rloq reste écrite une fois, par l'auteur ; l'écart entre l'auteur et le bot reste lisible pour l'analyse, et Nicolas conteste la signature du bot comme celle d'un agent.
- Rloq : true
- Answer:

- OQ-RLOQBOT-2: Combien d'entrées réelles Nicolas étiquette-t-il, RLOQ ou à décider, pour construire puis évaluer le bot de tri ?
- Proposition : 80 entrées de rb-compound triées RLOQ par leur auteur, réparties entre agents écrivains : 40 pour construire le bot, 40 jamais montrées pendant sa construction pour l'évaluer.
- Rationale : environ une heure d'étiquetage ; le bot ne relit que des entrées triées RLOQ, et la moitié réservée le note sur des entrées qu'il n'a pas vues.
- Rloq : true
- Answer:

- OQ-RLOQBOT-3: Quelles entrées entrent dans le jeu d'évaluation commité dans ce dépôt public : celles de rb-compound seules, ou celles de tous les projets Compound ?
- Proposition : celles de rb-compound seules ; les entrées des autres projets servent à l'analyse sur la machine et ne sont jamais commitées.
- Rationale : le code du plugin est public, une entrée d'un projet client y exposerait son métier ; rb-compound a des entrées de chaque agent écrivain.
- Rloq : false
- Answer: lgtm (storyman)

- OQ-RLOQBOT-4: Quels seuils sur les entrées réservées valent livraison du bot de tri : combien de vraies RLOQ manquées, combien d'entrées à décider gardées RLOQ ?
- Proposition : au plus une vraie RLOQ manquée sur dix, et au plus une entrée à décider sur dix gardée RLOQ.
- Rationale : le garde-fou d'abord ; à ces seuils, le taux passe sous 20 % tant que les vraies RLOQ restent sous 15 % des entrées écrites.
- Rloq : true
- Answer:

- OQ-RLOQBOT-5: Le taux de RLOQ et les faux négatifs sont-ils des lignes des KPI hebdomadaires du coût par story, ou une mesure à part ?
- Proposition : des lignes des KPI de la semaine de cost-baseline (mercredi 07:00 → mercredi 07:00), ajoutées par cette story une fois cost-baseline livrée ; d'où `dependsOn: cost-baseline`.
- Rationale : un seul rapport et une seule semaine ; l'historique git rend la base d'avant rloqbot calculable après coup.
- Rloq : false
- Answer: lgtm (storyman)

- OQ-RLOQBOT-6: Le bot de tri tourne-t-il sur Haiku par son propre frontmatter dès sa livraison, ou attend-il la story agent-levels qui rend son modèle à chaque agent ?
- Proposition : `model: haiku` dans son frontmatter dès sa livraison, et ses lanceurs ne lui passent pas le modèle de la session ; agent-levels généralise ensuite la règle.
- Rationale : Nicolas a fixé ce sens dans l'epic agent-cost le 2026-12-17 ; attendre agent-levels retarderait le bot pour une règle qu'agent-levels réécrit.
- Rloq : false
- Answer: lgtm (storyman)

## Documentation updates

- create la fiche de rloqbot dans `docs/agents.md` — why: nouveau bot, lancé par boss et la session principale
- change le tri des entrées dans `docs/boss.md` — why: boss lance rloqbot après chaque agent écrivain
- change l'entrée RLOQ et create les termes taux de RLOQ et faux négatif dans `skills/compound-routine/references/ubiquitous-language.md` — why: la signature de rloqbot et la mesure
- change la doc des KPI de la semaine livrée par cost-baseline — why: deux lignes de plus et leur méthode

## Dependencies

- Dep 1: cost-baseline (epic agent-cost) — les KPI de la semaine où s'ajoutent le taux de RLOQ et les faux négatifs (OQ-RLOQBOT-5)

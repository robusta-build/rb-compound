---
epic: agent-cost
infix: AGENT_COST
version: MVP
---
# Epic : Coût des agents par story soumise

## Feature Statement

En tant que Nicolas, je veux que les agents Compound travaillent en séquence dans leur propre contexte, sur un modèle et un effort à la mesure de leur rôle, afin de baisser de 30 % le coût par story soumise sans perdre en qualité.

## Context

Énoncé validé par Nicolas le 2026-12-17.

Mesures du 2026-12-17, du 17/11 au 17/12, tous projets :

- agents Compound ≈ 3 000 $ en équivalent prix API, sessions principales ≈ 1 100 $ (messages dédoublonnés par id) ;
- l'écriture de cache fait 33 à 63 % du coût d'un agent ;
- pour boss, 81 % des écritures de cache sont des réécritures complètes, la moitié après une attente de plus de 5 minutes.

Chaque agent lancé repaie 25 à 43k tokens de départ et relit l'epic, la routine et les skills ; le parallélisme ne fait pas gagner de temps qui compte. Trois leviers : moins de départs (linear-epicman), un modèle et un effort par rôle (agent-levels), un cache qui survit aux attentes de boss (cache-ttl). cost-baseline mesure avant et après.

## Boundaries

Les noms de commandes, de fichiers et de types sont des esquisses, fixés par designman.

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
    description 'linear-epicman, agent-levels, cache-ttl'
  }
  go = module 'go (rbc)' {
    #modified
    description 'cost-baseline, agent-levels'
  }
  nicolas -> go 'CLI'
  rbc -> go 'CLI'
}
```

- CLI API of module `go` (`rbc`) — modified

Client code : Nicolas au terminal, la session principale, les agents de l'app `rbc`.

```
rbc cost --from <YYYY-MM-DD> --to <YYYY-MM-DD>   exit 0, stdout: cost per submitted story over the period (cost-baseline)
    reads the Claude Code transcripts and the status of the stories
rbc config show | init                           an agent without a line in rbc.yaml shows its frontmatter level, no longer `session` (agent-levels)
```

cost-baseline ajoute un package au module `go` ; agent-levels touche `go/internal/config` (table `agents` des niveaux proposés, source `session`).

- library API of package `agents` in app `rbc` — modified

Client code : Claude Code, qui lit le frontmatter d'un agent au lancement ; boss et epicman, qui lancent les agents.

```
agents/<agent>.md frontmatter   model: opus | sonnet | haiku, effort: low | medium | high   (agent-levels; today model: inherit, no effort)
epicman <epic>[, <epic>…]       writes and resolves the stories in sequence, may launch storyman (linear-epicman)
storyman resolve <epic>         no longer launches one agent per story (linear-epicman)
boss                            launches one epicman per batch (linear-epicman)
boss, tddman                    1-hour cache, kept only if the probe confirms it (cache-ttl)
```

- library API of package `compound-routine` in app `rbc` — modified

Client code : storyman et epicman.

```
references/story-rules.md            new: frontmatter, Open Questions, `resolved` key of a story (linear-epicman)
SKILL.md, launch rule                an agent absent from the rbc.yaml table runs on its frontmatter model and effort (agent-levels)
references/ubiquitous-language.md    `rbc.yaml` entry rewritten the same way (agent-levels)
```

## Fait

## À faire

- cost-baseline — commande `rbc` qui calcule le coût par story soumise sur une période, depuis les transcripts et le statut des stories — not-ready
  - Hand-off : la base 2026-12-03 → 2026-12-17 est le fichier posé dans le dossier de l'epic par la session principale.
- linear-epicman — epicman crée et résout en séquence les stories d'une ou plusieurs epics ; boss lance un seul epicman par lot — not-ready
  - Les règles d'écriture d'une story (frontmatter, OQ, clé `resolved`) passent dans une référence commune, chargée par storyman et epicman.
  - `storyman resolve <epic>` ne lance plus un agent par story.
  - La hiérarchie des agents (boss → epicman → storyman → bsman, tddman, docman, reviewbot) y est écrite.
- agent-levels — modèle et effort par défaut dans le frontmatter de chaque agent ; `rbc.yaml` ne porte plus que les surcharges par projet — not-ready
  - Niveaux : boss et designman Opus medium ; reviewbot Opus high ; tddman et codebot Sonnet high ; storyman, epicman, bsman et fixman Sonnet medium ; docman et donebot Haiku medium ; checkbot, bulkman et wkbot Haiku low.
  - La règle « un agent absent de la table prend le modèle de la session » est réécrite : `skills/compound-routine/SKILL.md`, entrée `rbc.yaml` de `ubiquitous-language.md`, table `agents` de `go/internal/config`.
- cache-ttl — cache d'une heure pour boss puis tddman, pour ne plus le réécrire pendant les attentes de sous-agents — not-ready
  - D'abord une sonde sur un run ; retenu seulement si la mesure le confirme.

## Décisions structurantes

- 2026-12-17 — Par défaut, un agent travaille en séquence dans son propre contexte, sans lancer d'agents en parallèle.
- 2026-12-17 — epicman écrit et résout lui-même les stories, l'une après l'autre, au lieu de lancer un storyman par story : même résultat, un seul départ, le cache se réutilise d'une story à l'autre. boss lance un seul epicman par lot (plusieurs stories, voire plusieurs epics). Lancer storyman reste un droit d'epicman, pas un passage obligé : commander n'oblige pas à déléguer. Hiérarchie : boss → epicman → storyman → bsman, tddman, docman, reviewbot.
- 2026-12-17 — Les règles d'écriture d'une story (frontmatter, OQ, clé `resolved`) ont une seule source : une référence que storyman et epicman chargent tous les deux.
- 2026-12-17 — Mesure : l'unité de travail est une story soumise. Indicateur : coût par story soumise, en équivalent prix API lu dans les transcripts, soit le coût des sessions qui ont lancé au moins un agent Compound divisé par le nombre de stories passées SUBMITTED sur la période. Comparaison 2 semaines avant / 2 semaines après ; le volume total ne compte pas. Garde-fou qualité : objections de reviewbot par story, tours de fix, stories rouvertes, fix ouverts dans les 2 semaines.
- 2026-12-17 — Base de référence : 2026-12-03 → 2026-12-17, calculée et sauvegardée le 2026-12-17 dans [docs/optimization](../../docs/optimization/README.md) : 131 stories soumises, 23,84 $ par story ; méthode, historique et données y vivent.
- 2026-12-17 — Objectif : −30 % sur le coût par story soumise, garde-fou qualité stable. L'epic est finie quand la comparaison sur 2 semaines d'usage réel est écrite dans ces décisions ; ce n'est pas un test.
- 2026-12-17 — Ordre : cost-baseline d'abord, rien d'autre ne démarre avant ; puis linear-epicman, agent-levels, cache-ttl. Les stories linear-epicman, agent-levels et cache-ttl portent `dependsOn: cost-baseline`.
- 2026-12-17 — agent-levels remplace la décision OQ-PROJECTCONFIG-6 de l'epic agent-iteration-3 (`model: inherit` sans `effort` dans le frontmatter des agents) : chaque agent porte son niveau par défaut, `rbc.yaml` ne porte que les surcharges par projet.

## Open Questions & Gaps

- Gap-AGENT_COST-1: Le Done compare aussi la qualité (objections de revue, tours de fix, stories rouvertes), qu'aucune story ne mesure : cost-baseline la mesure-t-elle aussi ?
- Proposition : cost-baseline sort, sur la même période, les quatre compteurs du garde-fou qualité à côté du coût par story soumise.
- Rationale : la comparaison avant/après se refait alors par une seule commande ; comptés à la main, les compteurs ne se reproduisent pas sur la seconde période.
- Rloq : true
- Answer:

- OQ-AGENT_COST-2: Quel chiffre sert de base : celui du fichier sauvegardé le 2026-12-17, ou le même intervalle recalculé par la nouvelle commande de coût ?
- Proposition : la commande de cost-baseline recalcule 2026-12-03 → 2026-12-17 et ce chiffre sert de base ; le fichier sauvegardé sert de contrôle, un écart est noté dans les décisions de l'epic.
- Rationale : avant et après mesurés par le même outil ; deux méthodes de calcul fausseraient l'écart de −30 %.
- Rloq : false
- Answer: lgtm (epicman)

- OQ-AGENT_COST-3: Quand s'ouvre la fenêtre « après » de 2 semaines : quand la dernière story de l'epic est close, ou dès le premier changement d'agent livré ?
- Proposition : le lendemain du jour où la dernière story de l'epic passe SUBMITTED ou `cancelled`, pour 14 jours.
- Rationale : une fenêtre ouverte plus tôt mêle des sessions d'avant et d'après les changements.
- Rloq : false
- Answer: lgtm (epicman)

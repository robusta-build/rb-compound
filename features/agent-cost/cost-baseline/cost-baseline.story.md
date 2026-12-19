---
feature: cost-baseline
infix: COST_BASELINE
status: ACTIVE
---

# Story : Coût par story soumise, semaine par semaine

## Story

En tant que Nicolas, je veux que `rbc cost` me donne chaque semaine le coût par story soumise, le garde-fou qualité et la part de chaque man dans le coût de chaque epic, afin de mesurer l'epic agent-cost avant et après, et de voir quel agent coûte cher.

## Contexte & objectif

L'epic agent-cost vise −30 % sur le coût par story soumise, garde-fou qualité stable ; cette story fournit la mesure. La méthode et son implémentation de référence sont [method.md](../../../docs/optimization/method.md) et [measure.py](../../../docs/optimization/measure.py) : prix publics, un message compte une fois (dédoublonné par son id), une story est soumise au premier commit qui passe son statut à SUBMITTED. La base 2026-12-03 → 2026-12-17 (131 stories, 23,84 $ par story) est sauvegardée dans [docs/optimization/data](../../../docs/optimization/data/) ; `rbc cost` la recalcule et ce chiffre sert de base, le fichier sauvegardé de contrôle (OQ-AGENT_COST-2 de l'epic).

Nicolas soupçonne reviewbot de coûter cher. Sur la base : 325 $ sur 3 123 $, soit 10,4 % du coût total, 12,4 % du coût des agents et 35 % de la boucle tddman (tddman, reviewbot, checkbot) ; par fenêtre, 45 % de la boucle du 30/11 au 07/12, 40 % du 08/12 au 11/12, 27 % du 12/12 au 16/12.

Claude Code purge les transcripts après 30 jours : ceux de la base disparaissent vers le 2027-01-02, et une semaine jamais sauvegardée ne se recalcule plus. Le journal d'audit n'existe sur aucun projet (aucun rbc.yaml) ; le transcript de chaque agent porte son type et l'agent qui l'a lancé. Le rappel hebdomadaire et le rappel d'absence de rbc.yaml sont la story start-reminders.

## Semaine, KPI et rattachement

- Semaine : du mercredi 07:00 au mercredi suivant 07:00, heure locale, fin exclue. La limite hebdomadaire de Claude se réinitialise le mercredi à 05:00.
- Périmètre : tous les projets de la machine, comme method.md.
- KPI : stories soumises, coût total, coût par story soumise, part Opus.
- Garde-fou qualité, demandé par Nicolas le 2026-12-19 dans le sens de la Proposition de Gap-AGENT_COST-1 de l'epic : objections de reviewbot par story soumise, tours de fix (les tours de correction que compte `rbc harness attempt`, donc sous boss seulement), stories rouvertes, fix ouverts.
- Mans : boss, epicman, storyman, bsman, designman, tddman, docman, fixman, bulkman. Un bot ou un agent hors Compound compte dans le man le plus proche qui l'a lancé, sinon dans la session principale.
- Epic d'un coût, lue dans les transcripts : un agent prend l'epic de la feature que nomme son prompt de lancement, un bot celle de son man ; la session principale se répartit entre les epics de ses agents au prorata de leur coût ; sans epic lisible, la ligne « hors epic » (OQ-COST_BASELINE-2).

## Acceptance Criteria

- AC-COST_BASELINE-1 : Given une semaine finie, When Nicolas lance `rbc cost`, Then il lit pour cette semaine les stories soumises, le coût total, le coût par story soumise et la part Opus.
- AC-COST_BASELINE-2 : Given la même semaine, When elle s'affiche, Then le garde-fou qualité est à côté du coût : objections de reviewbot par story soumise, tours de fix, stories rouvertes, fix ouverts.
- AC-COST_BASELINE-3 : Given une epic travaillée dans la semaine, When son détail s'affiche, Then chaque man et la session principale ont leur part du coût de l'epic, et chaque bot apparaît dans le man qui l'a lancé avec sa propre part, reviewbot et checkbot dans tddman.
- AC-COST_BASELINE-4 : Given des semaines finies jamais calculées dont les transcripts existent encore, When Nicolas lance `rbc cost`, Then chacune est calculée et sauvegardée ; la semaine en cours s'affiche marquée en cours, sans être sauvegardée.
- AC-COST_BASELINE-5 : Given une semaine sauvegardée dont les transcripts ont été purgés, When Nicolas lance `rbc cost`, Then elle s'affiche depuis sa sauvegarde avec les mêmes chiffres ; une semaine sauvegardée n'est jamais recalculée.
- AC-COST_BASELINE-6 : Given une période libre, la base ou la fenêtre « après » de l'epic, When Nicolas lance `rbc cost --from --to`, Then il lit les mêmes chiffres sur cette période sans rien sauvegarder, et les stories soumises, le coût total et la part Opus égalent ceux de measure.py sur les mêmes dates et les mêmes transcripts.
- AC-COST_BASELINE-7 : Given les cas limites, When ils sont rejoués, Then une semaine sans story soumise affiche son coût et un coût par story sans objet ; un bot lancé par la session principale compte dans la session principale ; un coût sans epic lisible va dans « hors epic » ; une semaine ou une période dont une partie des transcripts est purgée est marquée incomplète, et une telle semaine n'est pas sauvegardée.

## Boundaries

```likec4
specification {
  element module
  element external
  tag modified
}
model {
  nicolas = external 'Nicolas (terminal)'
  go = module 'go (rbc)' {
    #modified
  }
  nicolas -> go 'CLI'
}
```

- CLI API of module `go` (`rbc`) — modified

Client code : Nicolas au terminal, plus tard le rappel hebdomadaire de start-reminders. Les noms et le format de stdout sont fixés par designman.

```
rbc cost                                        exit 0, stdout: KPI, quality guard and per-epic split of each saved week, then the ongoing week marked ongoing
    first computes and saves each finished week not yet saved whose transcripts are still there
rbc cost --from <YYYY-MM-DD> --to <YYYY-MM-DD>  exit 0, stdout: the same figures over the period, <to> excluded; saves nothing
    exit non-zero: a date unreadable, or <from> not before <to>
reads:  the Claude Code transcripts of the machine, the git history of the repositories they worked in
writes: one result per finished week, in the plugin data folder (OQ-COST_BASELINE-1)
```

## Open Questions & Gaps

- OQ-COST_BASELINE-1: Où vit l'historique des semaines : dans le dossier de données du plugin, hors dépôt, ou versionné dans docs/optimization/data ?
- Proposition : dans le dossier de données du plugin sur la machine, à côté du journal d'audit ; docs/optimization/data garde les mesures recopiées à la main (base, comparaison avant/après).
- Rationale : la commande tourne dans tout projet où le plugin est installé, et les lignes par epic nomment des projets clients ; en contrepartie, l'historique ne vit que sur cette machine.
- Rloq : true
- Answer:

- OQ-COST_BASELINE-2: L'epic d'un coût se lit-elle dans les transcripts, ou exige-t-on le journal d'audit, sans détail par epic avant son activation ?
- Proposition : les transcripts, selon la règle de rattachement ci-dessus ; le journal n'est pas une condition.
- Rationale : aucun journal n'existe sur la machine ; exigé, il laisserait sans détail par epic la base et toutes les semaines avant son activation.
- Rloq : false
- Answer: lgtm (storyman)

## Documentation updates

- change §Cost, §Quality guard et §Reproduce in `docs/optimization/method.md` — why: `rbc cost` remplace measure.py ; semaine du mercredi 07:00, tours de fix et rattachement bot → man → epic définis
- change §Files in `docs/optimization/README.md` — why: l'historique hebdomadaire sauvegardé et son emplacement
- change §Sources in `go/README.md` and §Boundaries in `go/cmd/rbc/rbc.archi.md` — why: la sous-commande `cost` et son package

# Story : Porte des boundaries d'épique

**Dernière mise à jour :** 2026-11-28
**Feature :** boundaries-gate
**Infix :** BOUNDARIESGATE
**Status :** ACTIVE

## Story

En tant que Nicolas, je veux que le diff d'une épique soit comparé mécaniquement aux boundaries que l'épique déclare, afin qu'un agent ne « répare » jamais en modifiant l'autre côté d'un contrat sans que le Boss s'arrête.

## Contexte & objectif

Action 7 du plan, batch B8 de l'épique `harness-mechanics`. Un agent sous pression modifie volontiers le module voisin pour faire passer son test. Aujourd'hui seul le jugement du Boss l'en empêche. Ici, une donnée (le mode de chaque boundary) et un contrôle sur le diff le font sans lui.

Répartition, selon le principe de l'épique :

- Code : le mode par boundary, lisible par un script ; la correspondance module vers chemins par `roadmap.yaml` ; `node harness/check.mjs boundaries` ; son code de sortie et ses lignes d'échec.
- Prompt : le Boss tranche seul les boundaries internes (design file, story, tant que celles de l'épique tiennent), les consigne au registre et met à jour le design file ; il lance la porte, et sur un échec écrit l'arrêt motif 5 (`node harness/state.mjs stop --motive 5`). Les skills `boundaries` et `epicman-method` apprennent à écrire le mode.

## Règle de la porte

- Boundary d'épique `modifiable-by-this-epic` : le Boss avance, c'est le travail prévu.
- Boundary d'épique `read-only` : un module touché par le diff fait échouer la porte.
- Module touché et déclaré par aucune boundary de l'épique : la porte échoue, sans jugement du Boss.
- Un échec n'est jamais décidé par le Boss : il écrit le motif 5 dans le fichier d'état et s'arrête.

## Acceptance Criteria

- AC-BOUNDARIESGATE-1 : Given une épique dont les boundaries portent chacune un mode, When le diff de la branche ne touche que des modules `modifiable-by-this-epic`, Then `node harness/check.mjs boundaries` sort en 0 sans sortie
- AC-BOUNDARIESGATE-2 : Given un diff qui modifie un module `read-only`, When la porte tourne, Then elle sort en 1 et nomme sur une ligne le module et ses fichiers touchés
- AC-BOUNDARIESGATE-3 : Given un diff qui touche un module présent dans `roadmap.yaml` mais déclaré par aucune boundary de l'épique, When la porte tourne, Then elle sort en 1 sans que le Boss ait à en juger, et le Boss écrit l'arrêt motif 5
- AC-BOUNDARIESGATE-4 : Given une boundary de design file ou de story qui change alors que celles de l'épique tiennent, When le Boss la rencontre, Then il la tranche, la consigne au registre de décisions avec son coût et met à jour le design file, sans question
- AC-BOUNDARIESGATE-5 : Given une boundary d'épique sans mode, ou un module déclaré absent de `roadmap.yaml`, When la porte tourne, Then elle échoue en nommant la donnée manquante, jamais un passage par défaut
- AC-BOUNDARIESGATE-6 : Given les cas limites, When ils sont rejoués, Then un fichier hors de tout module ne compte pas ; un module à la fois déclaré et touché par une seule ligne de test compte comme touché ; un module renommé ou déplacé dans le diff est résolu par son ancien et son nouveau chemin ; sans fichier d'état, le hook qui appelle la porte ne fait rien

## Boundaries

Zoom : les packages du module `rb-compound`. Esquisse, noms fixés par designman.

```
  Arrow = depends on, from client code to the API it uses.

  skill `boss-method`  ──CLI──→  package `harness` [modified: boundaries-gate]
  [modified: boundaries-gate]        │ reads
                                     ↓
                            `roadmap.yaml`, epic boundaries

  Prose only, no arrow: skills `boundaries`, `epicman-method`
```

### CLI API of package `harness` — modified

Client code: `boss-method` (le Boss lance la porte), `merge-gate` plus tard.

```
node harness/check.mjs boundaries [--epic <path>] [--base <ref>]
    exit 0 pass, no stdout
    exit 1 fail; stdout: one line per failed check
        <module> read-only touched: <files>
        <module> touched, declared by no boundary
        <boundary> has no mode
        <module> unknown in roadmap.yaml
```

### library API of skill `boundaries` — modified

Chaque boundary d'épique porte un mode.

```ts
type Mode = "read-only" | "modifiable-by-this-epic"
type EpicBoundary = { module: string; mode: Mode }
```

## Open Questions & Gaps

### Gaps

- Gap-BOUNDARIESGATE-1: L'épique `harness` n'a aucun `roadmap.yaml` et ses boundaries sont au zoom package : la porte résout-elle des packages, ou seulement des modules ?
- Proposition: la porte résout des modules par `roadmap.yaml` ; une boundary au zoom package porte le chemin du package, et sans `roadmap.yaml` la porte échoue (AC-BOUNDARIESGATE-5).
- Rationale: suit OQ-HARNESS-10 de l'épique ; un passage silencieux sans module déclaré ferait de la porte un décor.
- Rloq: true
- Resolution:

### Open Questions

- OQ-BOUNDARIESGATE-2: Où s'écrit le mode d'une boundary dans l'épique, puisque le script le lit : une ligne `Mode :` sous chaque bloc, ou un champ dans le titre du bloc ?
- Proposition: une ligne `Mode : read-only` ou `Mode : modifiable-by-this-epic` sous le titre du bloc.
- Rationale: format qu'un autre programme lit ; une ligne se lit par regex et ne change pas le titre déjà utilisé par `boundaries`.
- Rloq: true
- Resolution:

- OQ-BOUNDARIESGATE-3: Comment le script lit-il `roadmap.yaml` sans dépendance, alors que les hooks n'ont pas de lecteur YAML ?
- Proposition: lecteur minimal du sous-ensemble que `boss roadmap` écrit (JSON compatible), les clés `id` et `path` seulement.
- Rationale: outils interchangeables ; la contrainte « pas de dépendance » de l'épique l'impose.
- Rloq: false
- Resolution: lgtm (storyman)

## Documentation updates

- change la notation du mode par boundary dans `skills/boundaries/SKILL.md` — why: l'épique l'écrit, la porte le lit
- change la rédaction des boundaries d'épique dans `skills/epicman-method/SKILL.md` — why: epicman pose le mode à la création
- change la correspondance module vers chemins dans `skills/boss-method/references/roadmap.md` — why: la porte en dépend
- change le chemin ATW de `skills/boss-method/SKILL.md` — why: tranche les boundaries internes, lance la porte, écrit le motif 5
- create la section `boundaries` du README du package `harness` — why: le contrôle est appelé par le Boss et par merge-gate

## Dependencies

- Dep 1: atw-stop-hook (B7), sur le fichier d'état et `state.mjs stop --motive 5` que la porte alimente
- Dep 2: atw-state-file (B6), package `harness/` et son schéma
- Dep 3: merge-review et merge-gate (B9, B11) appellent la porte ; ils attendent cette story, non l'inverse

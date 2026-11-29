---
lastUpdate: '2026-11-29'
feature: boundaries-gate
infix: BOUNDARIESGATE
status: ACTIVE
---
# Story : Porte des boundaries d'épique


## Story

En tant que Nicolas, je veux que le diff d'une épique soit comparé mécaniquement aux boundaries que l'épique déclare, afin qu'un agent ne « répare » jamais en modifiant l'autre côté d'un contrat sans que le Boss s'arrête.

## Contexte & objectif

Action 7 du plan, batch B8 de l'épique `harness-mechanics`. Un agent sous pression modifie volontiers le module voisin pour faire passer son test. Aujourd'hui seul le jugement du Boss l'en empêche. Ici, une donnée (le mode de chaque boundary) et un contrôle sur le diff le font sans lui.

Répartition, selon le principe de l'épique :

- Code : le mode par boundary, lisible par un programme ; la correspondance module vers chemins par `roadmap.yaml` ; `rb-compound harness check boundaries` ; son code de sortie et ses lignes d'échec. Programme Go du package `go/internal/harness`, comme `harness check reintegration` (décision structurante de l'épique `harness`, 2026-11-28).
- Prompt : le Boss tranche seul les boundaries internes (design file, story, tant que celles de l'épique tiennent), les consigne au registre et met à jour le design file ; il lance la porte, et sur un échec écrit l'arrêt motif 5 (`rb-compound harness stop --motive 5`). Les skills `boundaries` et `epicman-method` apprennent à écrire le mode.

## Règle de la porte

- La porte lit les seules boundaries de l'épique (`## Boundaries` du fichier d'épique). Toute boundary d'une story ou d'un design file est interne : le Boss la tranche.
- Boundary d'épique `modifiable-by-this-epic` : le Boss avance, c'est le travail prévu.
- Boundary d'épique `read-only` : un module touché par le diff fait échouer la porte.
- Fichier touché et couvert par aucune boundary de l'épique : la porte échoue, sans jugement du Boss. La porte travaille au zoom le plus fin que l'épique déclare : un fichier d'un module déclaré, hors des packages déclarés, échoue.
- Un échec n'est jamais décidé par le Boss : il écrit le motif 5 dans le fichier d'état et s'arrête. Sans fichier d'état, il n'écrit aucun arrêt et rapporte l'échec. Aucun hook n'appelle la porte : le Boss la lance.
- Le mode s'écrit dans l'épique par une ligne `Mode : read-only` ou `Mode : modifiable-by-this-epic` sous le titre du bloc de la boundary. Une boundary au zoom package porte aussi une ligne `Path : <dir>` ; au zoom module, le chemin vient de `roadmap.yaml`.
- Un bloc qui ne fait que déclarer une boundary `read-only` sur une API inchangée porte le suffixe de titre `— unchanged` (seule exception de `boundaries` à « seulement ce qui est nouveau ou modifié »).
- La porte résout des modules par `roadmap.yaml`. Sans `roadmap.yaml`, elle échoue (AC-BOUNDARIESGATE-5) : Nicolas lance `boss roadmap` avant le premier usage, ce dépôt n'en a pas encore.
- `roadmap.yaml` est lu avec la bibliothèque YAML du module Go (`go.yaml.in/yaml/v3`, déjà employée par `internal/frontmatter`), clés `id` et `path` seulement.
- Défauts : `--base` est le merge-base de HEAD avec `develop`, sinon `main` ; `--epic` est l'épique de la branche `epic/<nom>`, code 5 si aucune ou plusieurs. Le diff couvre les fichiers commités, indexés, modifiés et non suivis.

## Acceptance Criteria

- AC-BOUNDARIESGATE-1 : Given une épique dont les boundaries portent chacune un mode, When le diff de la branche ne touche que des modules `modifiable-by-this-epic` ou des fichiers hors de tout module (features/, skills/, docs), Then `rb-compound harness check boundaries` sort en 0 sans sortie
- AC-BOUNDARIESGATE-2 : Given un diff, commité ou non, qui modifie, supprime ou ajoute un fichier d'un module `read-only`, When la porte tourne, Then elle sort en 1 et nomme sur une ligne le module et ses fichiers touchés
- AC-BOUNDARIESGATE-3 : Given un diff qui touche un fichier d'un module de `roadmap.yaml` couvert par aucune boundary de l'épique (module non déclaré, ou hors des packages déclarés), When la porte tourne, Then elle sort en 1 sans que le Boss ait à en juger
- AC-BOUNDARIESGATE-4 : Given une boundary de design file ou de story qui change alors que celles de l'épique tiennent, When le Boss la rencontre, Then il la tranche, la consigne au registre de décisions avec son coût et met à jour le design file, sans question
- AC-BOUNDARIESGATE-5 : Given une boundary d'épique sans mode ou avec un mode inconnu, une boundary package sans `Path`, un module absent de `roadmap.yaml`, un `roadmap.yaml` absent, une épique sans boundary, ou deux modes contradictoires sur un même module, When la porte tourne, Then elle échoue en nommant la donnée manquante ou en conflit, jamais un passage par défaut
- AC-BOUNDARIESGATE-6 : Given les cas limites, When ils sont rejoués, Then un fichier hors de tout module ne compte pas ; un module à la fois déclaré et touché par une seule ligne de test compte comme touché ; un module renommé ou déplacé dans le diff est résolu par son ancien et son nouveau chemin ; deux chemins imbriqués donnent le fichier au plus profond ; un module créé dans le diff, absent de `roadmap.yaml`, fait échouer la porte
- AC-BOUNDARIESGATE-7 : Given un échec de la porte, When le Boss s'arrête, Then il écrit le motif 5 avec les lignes de la porte telles quelles ; sans fichier d'état il n'écrit aucun arrêt et rapporte l'échec ; après correction, la porte repart de zéro, sans mémoire de l'échec

## Boundaries

Zoom : les packages du module `rb-compound`. Esquisse, noms fixés par designman.

```
  Arrow = depends on, from client code to the API it uses.

  skill `boss-method`  ──CLI──→  command `harness` [modified: boundaries-gate]
  [modified: boundaries-gate]    package `go/internal/harness`
                                     │ reads
                                     ↓
                            `roadmap.yaml`, epic boundaries

  Prose only, no arrow: skills `boundaries`, `epicman-method`
```

### CLI API of command `harness` — modified

Client code: `boss-method` (le Boss lance la porte, sans hook), `merge-gate` plus tard.

```
rb-compound harness check boundaries [--epic <path>] [--base <ref>]
    exit 0 pass, no stdout
    exit 1 failed check; stdout: one line per failed check, sorted by module then file
        <module> read-only touched: <files>
        <module> touched, declared by no boundary
        <boundary> has no mode
        <boundary> has an unknown mode: <value>
        <boundary> has no path
        <module> has conflicting modes
        <module> unknown in roadmap.yaml
        roadmap.yaml missing
    exit 5 invalid use (no epic or several for the branch); stderr: one line
```

Les autres sous-commandes et leurs codes de sortie ne changent pas.

### library API of skill `boundaries` — modified

Chaque boundary d'épique porte un mode.

```ts
type Mode = "read-only" | "modifiable-by-this-epic"
type EpicBoundary = { module: string; mode: Mode; path?: string }  // path: package zoom
```

Le suffixe de titre `— unchanged` s'ajoute à `— new | modified`, pour un bloc `read-only` seulement.

## Documentation updates

- change la notation `Mode :`, `Path :` et du suffixe `— unchanged` dans `skills/boundaries/SKILL.md` — why: l'épique les écrit, la porte les lit
- change la rédaction des boundaries d'épique dans `skills/epicman-method/SKILL.md` — why: epicman pose le mode à la création
- change la correspondance module vers chemins dans `skills/boss-method/references/roadmap.md` — why: la porte en dépend
- change le chemin ATW de `skills/boss-method/SKILL.md` — why: tranche les boundaries internes, lance la porte, écrit le motif 5
- change `go/internal/harness/README.md` — why: commande `check boundaries`, codes de sortie 0, 1 et 5, appelée par le Boss et par merge-gate

## Dependencies

- Dep 1: atw-stop-hook (B7), sur le fichier d'état et `harness stop --motive 5` que la porte alimente
- Dep 2: atw-state-file (B6), package `go/internal/harness` et son schéma
- Dep 3: merge-review et merge-gate (B9, B11) appellent la porte ; ils attendent cette story, non l'inverse

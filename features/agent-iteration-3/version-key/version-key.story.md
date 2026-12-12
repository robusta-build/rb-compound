---
feature: version-key
epic: agent-iteration-3
infix: VERSIONKEY
status: ACTIVE
resolved: '2026-12-12'
---

# Story : la clé `rbc`, version de RB Compound en tête des documents YAML

## Story

En tant que Nicolas, je veux que tout document YAML écrit par RB Compound porte en tête une clé `rbc` avec la version qui l'a écrit, afin qu'un outil comme Rooftop sache lire un document ancien et le migrer, sans que le plugin vérifie quoi que ce soit.

## Contexte & objectif

Le 2026-12-11, Gap-BULKERYAML-3 (story `bulker-yaml`, résolue dans ses Décisions) a tranché: pas de clé `bulkFormat`; tout document YAML de RB Compound, bulk compris, porte en tête une clé `rbc`, en minuscules, avec la version de RB Compound qui l'a écrit, `0.1-rc3` à titre indicatif. Un projet mélange sans problème des documents de versions différentes; ni les agents ni le harness ne vérifient la version pour l'instant; une migration automatique viendra si besoin; un outil comme Rooftop peut être plus strict. Le même jour, OQ-AUDITJOURNAL-4 (story `audit-journal`) a fixé que la version du format suit celle de RB Compound, actuellement `0.1-rc3`.

`bulker-yaml` ne couvre que le bulk. Cette story généralise la règle: une seule clé, une seule source de version, pour les autres documents YAML. L'état des lieux: `.claude-plugin/plugin.json` n'a pas de champ `version`; les versions existent comme tags git `v0.1.0-rc.1` à `v0.1.0-rc.3`; `rbc version` affiche le système, l'architecture et un préfixe de hash des sources, pas une version de release. Il n'y a donc aujourd'hui aucune source de version pour le Go à écrire.

Décisions:

- La clé `rbc` entre aussi dans le frontmatter des documents Markdown, en plus des fichiers YAML entiers: c'est là qu'elle est la plus utile. Les documents existants restent sans clé, sans migration.
- La version s'écrit en semver, `0.1.0-rc.3`: le tag git sans le `v`.
- Source unique: le dernier tag git, injecté à la construction par `cmd/build` dans l'exécutable; `rbc version` l'affiche et le Go l'écrit. `plugin.json` et le code n'ont rien à synchroniser.
- Le Go écrit la clé `rbc`, dans les fichiers YAML entiers (bulk, `rbc.yaml`) comme dans le frontmatter des documents Markdown; un agent ne l'écrit ni ne la recopie.
- La clé n'est garantie que sur les documents que le Go écrit ou réécrit (bulk, `rbc.yaml`, passes de `rbc frontmatter`): un document créé par un agent n'en a pas tant que le Go ne l'a pas touché. Réf : Gap-VERSIONKEY-1
- Hors tag git, la version est `0.0.0-dev`, un semver valide qui se trie avant toute release. Réf : OQ-VERSIONKEY-2
- `rbc version` garde le préfixe de hash des sources, après la version. Réf : OQ-VERSIONKEY-3
- Après le dernier tag, la version reste celle du tag, `0.1.0-rc.3`, sans suffixe de commit. Réf : OQ-VERSIONKEY-4

Les lignes du journal d'audit (`rbc-audit/`) sont du JSON, pas du YAML: leur champ `v` reprend la même version, sans clé `rbc`.

## Les documents concernés

- le bulk YAML (story `bulker-yaml`)
- `rbc.yaml` (story `project-config`)
- les blocs frontmatter `.epic`, `.story`, `.design`, `.brainstorm`, `.fix`: les documents existants restent sans clé, sans migration
- hors sujet: le journal d'audit (JSON), les documents Markdown sans bloc

## Acceptance Criteria

- AC-VERSIONKEY-1 : Given un fichier YAML entier, ou le frontmatter d'un document Markdown créé ou réécrit, écrit par le Go de l'exécutable `rbc`, When il est écrit, Then sa première clé est `rbc`, en minuscules, avec la version de RB Compound qui l'écrit, au format `0.1.0-rc.3`.
- AC-VERSIONKEY-2 : Given `rbc version`, When la commande tourne sur un exécutable construit par `go run ./cmd/build build`, Then elle affiche `rbc <os>/<arch> <version> <hash des sources>`, la version étant celle de la clé `rbc`.
- AC-VERSIONKEY-3 : Given un projet qui mélange des documents sans clé `rbc` (les documents existants, jamais migrés) et des documents de versions différentes, When les agents et le harness les lisent, Then aucun ne refuse, ne corrige ni ne signale la version; `rbc config check` accepte un `rbc.yaml` sans la clé.
- AC-VERSIONKEY-4 : Given un document YAML déjà écrit, When RB Compound le réécrit, Then la clé `rbc` porte la version du réécrivant et le reste du document n'est pas modifié.
- AC-VERSIONKEY-5 : Given les cas limites, When ils sont rejoués, Then une clé `rbc` écrite à la main ailleurs qu'en tête passe en première position, une seule fois, sans autre changement; une valeur de clé que l'outil ne comprend pas est conservée telle quelle; un document réécrit par une version plus ancienne reçoit la version du réécrivant, sans garde contre le recul; un document créé par un agent n'a pas de clé tant que le Go ne l'a pas touché; le journal d'audit garde son champ `v` sans clé `rbc`; aucune clé `bulkFormat` n'est écrite.
- AC-VERSIONKEY-6 : Given un exécutable construit hors d'un tag git (clone sans tags compris), When il écrit un document, Then la version est `0.0.0-dev`, jamais une chaîne vide; construit après le tag `0.1.0-rc.3` avec des commits en plus, il écrit `0.1.0-rc.3`, sans suffixe.

## Boundaries

```likec4
specification {
  element module
  element external
  tag modified
}
model {
  user = external 'Nicolas, Rooftop'
  go = module 'go (rbc)' {
    #modified
    description 'version-key'
  }
  user -> go 'CLI'
}
```

- CLI API of module `go` (`rbc version`) — modified

```
rbc version   exit 0   stdout: rbc <os>/<arch> <version de RB Compound> <préfixe de hash des sources>
```

Les documents YAML et les frontmatters Markdown écrits par le Go sont un format que d'autres programmes lisent: la clé `rbc` en première position en est le contrat.

## Documentation updates

- change la règle du fichier YAML dans `skills/compound-routine/references/frontmatter.md` — why: nomme la clé `rbc` et dit qu'aucun outil ne la vérifie
- change `rbc version` dans `go/cmd/rbc/rbc.archi.md` — why: la commande affiche la version de RB Compound
- change le schéma du frontmatter dans `skills/compound-routine/references/frontmatter.md` — why: la clé `rbc` est admise en première position
- create le terme `rbc` (clé de version) dans `skills/compound-routine/references/ubiquitous-language.md` — why: un seul mot pour tous les documents YAML
- change `README.md` §Releases — why: l'ordre d'une release, tagger en local, reconstruire `go/bin`, committer, déplacer le tag, pousser le tag (Réf : Gap-VERSIONKEY-6)
- change `go/internal/frontmatter/frontmatter.archi.md` — why: 13 clés et la nouvelle signature de `Migrate`
- change `go/go.archi.md` — why: le nouveau package `internal/rbcversion`

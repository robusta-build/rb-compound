---
lastUpdate: '2026-12-10'
feature: rbc-standard
epic: frontmatter
infix: RBCSTANDARD
status: ACTIVE
dependsOn: resolved-key
---
# Story : RBC, standard de base que les outils tiers étendent par leurs clés

## Story

En tant que Nicolas, je veux que RB Compound garantisse aux outils tiers (Rooftop, les autres IDE agentiques) que leurs clés de frontmatter ne sont jamais refusées, retirées ni réordonnées, afin que RBC soit un standard de base sur lequel on ajoute des choses sans jamais le modifier.

## Contexte & objectif

RBC devient le standard des IDE agentiques. Rooftop, payant, et d'autres outils lisent la structure RBC et posent leurs propres clés dans les frontmatters (`module` sur les epics; `rbc`, `projectInfix`, `moduleInfix`, `epicInfix`, `storyInfix` pour la story `structure` de Rooftop). RBC ne connaît aucun de ces outils, et aucun ne doit lui demander de changement.

Aujourd'hui la tolérance existe dans le code (`Raw` conserve la ligne d'une clé inconnue, `unknown-key` est un avertissement) mais elle n'est écrite nulle part comme un contrat, et rien ne prouve que chaque écrivain la tient. Réponse de Nicolas, OQ-STDCREATION-2 de l'epic `standard-creation` de Rooftop: la story vit ici, là où le schéma est défini.

Frontière avec `resolved-key` (epic `agent-iteration-2`, qui passe avant): elle retire `lastUpdate` du schéma, la transforme en clé inconnue, et énonce en une phrase que `check` avertit sans changer le code de sortie et que les écrivains gardent la clé. `rbc-standard` ne refait pas ce travail. Il reste à cette story: le contrat écrit pour les tiers, les écrivains autres que le package `frontmatter` (`bulker`, `harness`, agents), et les tests de non-régression qui tiennent la garantie sur chaque type de document.

## Acceptance Criteria

- AC-RBCSTANDARD-1 : Given un document de chaque type (epic, story, design, brainstorm, fix) qui porte des clés inconnues, dont celles de Rooftop et une clé de RBC hors de sa place (`status` dans une epic), When `rbc frontmatter check` tourne, Then chaque clé est un avertissement `unknown-key`, la sortie JSON aussi, et le code de sortie est 0; avec une vraie erreur dans le document il reste 3.
- AC-RBCSTANDARD-2 : Given un document avec des clés inconnues, When `rbc frontmatter migrate` l'écrit, y compris sur un changement de status, Then chaque ligne inconnue est conservée octet pour octet, après les clés connues et dans l'ordre de lecture, avec la fin de ligne et le BOM du fichier.
- AC-RBCSTANDARD-3 : Given une story ou une epic avec clés inconnues, When `rbc bulker resolve` copie une réponse dans le document ou que `harness` et `donebot` réécrivent le fichier, Then le bloc frontmatter ressort identique octet pour octet.
- AC-RBCSTANDARD-4 : Given les agents qui écrivent un frontmatter (storyman, epicman, designman, bsman, fixman, boss, donebot) et les templates, When on les lit, Then chacun dit de ne jamais retirer, réordonner ni reformuler une clé inconnue, et les templates ne listent que les clés de RBC.
- AC-RBCSTANDARD-5 : Given `skills/compound-routine/references/frontmatter.md`, When on le lit, Then une section décrit le contrat pour les outils tiers: RBC ignore ce qu'il ne connaît pas, n'en fait jamais une erreur, ne le retire ni ne le réordonne; il ne connaît aucun outil; une clé tierce est une ligne `clé: valeur` à valeur simple; RBC ne préfixe pas ses clés et ne gère pas les collisions; un outil tiers qui veut éviter le risque préfixe les siennes.
- AC-RBCSTANDARD-6 : Given les cas limites, When ils sont rejoués, Then une clé tierce à valeur structurée (liste, objet, `|`) reste refusée avec son numéro de ligne, c'est la limite du contrat; une ligne inconnue qui demande une réparation (espace manquant après `:`) est réparée et signalée comme aujourd'hui; un document sans clé inconnue ressort inchangé; une clé inconnue répétée garde la première valeur; un frontmatter de Rooftop complet (`module`, `rbc`, `projectInfix`, `moduleInfix`, `epicInfix`, `storyInfix`) passe les AC 1 à 3.
- AC-RBCSTANDARD-7 : Given les tests Go, When ils tournent, Then une fixture par type de document avec clés tierces couvre `check`, `migrate`, `bulker` et `harness`, nommée comme un test de non-régression du contrat, et `go test ./...` est vert.

## Boundaries

```likec4
specification {
  element module
  element package
  element external
  tag modified
}
model {
  third = external 'outil tiers (Rooftop)'
  frontmattercmd = package {
    #modified
  }
  bulker = package {
    #modified
  }
  harness = package {
    #modified
  }
  frontmatter = package {
    #modified
  }
  third -> frontmattercmd 'CLI'
  frontmattercmd -> frontmatter 'library'
  bulker -> frontmatter 'library'
  harness -> frontmatter 'library'
}
```

### CLI API of module `go` (`rbc`) — modified

Client code: outils tiers, `boss` et les agents.

- `rbc frontmatter check` / `migrate`: une clé inconnue est un avertissement, sortie 0 sans autre erreur; migrate la conserve octet pour octet. Aucune signature ne change, la garantie est testée sur chaque type de document.
- `rbc bulker resolve` et les commandes `harness` qui réécrivent un document gardent le bloc frontmatter inconnu octet pour octet.

### library API of package `frontmatter` in module `go` — modified

Le contrat de tolérance est celui que lisent `bulker` et `harness`; aucun type ni fonction ne change. La partie écrite par `resolved-key` (clé `lastUpdate` devenue inconnue) reste à elle.

## Décisions

- 2026-12-10 — RBC ne préfixe pas ses clés et ne gère pas les collisions; un outil tiers qui veut éviter le risque préfixe les siennes. Réf : OQ-RBCSTANDARD-1

## Documentation updates

- change la section « contrat pour les outils tiers » in `skills/compound-routine/references/frontmatter.md` — why: le contrat n'est écrit nulle part; la phrase de `resolved-key` y est reprise, pas dupliquée
- change la règle « une clé inconnue reste telle quelle » in `agents/storyman.md`, `agents/epicman.md`, `agents/designman.md`, `agents/bsman.md`, `agents/fixman.md`, `agents/boss.md`, `agents/donebot.md` — why: les agents réécrivent des frontmatters
- change les clés listées in `references/storyman/story.template.md` — why: dire que les templates ne portent que les clés de RBC
- change la garantie in `go/internal/frontmatter/frontmatter.archi.md`, `go/internal/bulker/` et `go/internal/harness/harness.archi.md` — why: les packages qui écrivent ou lisent un document tiennent le contrat
- change la phrase d'intention in `README.md` — why: RBC y est présenté comme un standard que des outils étendent

## Dependencies

- Dep 1: resolved-key (epic `agent-iteration-2`, ACTIVE): `lastUpdate` devient une clé inconnue et la phrase de garantie y est posée; `rbc-standard` s'appuie dessus et touche le même fichier `frontmatter.md`.

---
feature: infix-grammar
epic: agent-iteration-3
infix: INFIXGRAMMAR
status: ACTIVE
resolved: '2026-12-12'
---

# Story : Une seule règle pour écrire un INFIX, liée au slug

## Story

En tant que Nicolas, je veux que la règle d'écriture d'un INFIX soit définie une seule fois, avec 18 caractères au plus, des underscores pour séparer les mots et une relation directe avec le slug des fichiers du document, afin que les noms longs restent lisibles, qu'une clé mène au bon fichier sans table de correspondance et que le code, les agents et les modèles disent tous la même chose.

## Contexte & objectif

La règle « 5 à 15 lettres, jamais des initiales » est recopiée à six endroits, et le code la lit en trois grammaires différentes. Un nom comme `AGENT_LEVELS` ou `OPEN_QUESTION_FLOW` ne passe aucune d'elles.

Copies de la règle: `agents/epicman.md` (§The Infix of the epic), `skills/compound-routine/references/ubiquitous-language.md` (Identifiers), `references/storyman/story.template.md` (règles dures), `go/internal/bulker/document.go` (`infixGrammar`), `go/internal/bulker/README.md` (§Infix), et les deux messages d'erreur qui disent « 5 to 15 ».

Lecteurs des identifiants construits sur l'infix, qu'un underscore casse aujourd'hui: `acKey` (`harness check doc`), `fixHead` et `submittedFix` (`harness check fixes`), `entryHead` (rapport de replay), `keySource`, `epicInfixRe` et `boldInfixRe` (bulker). Une seule règle, un seul texte de référence, et chaque copie la cite ou l'applique.

Règle nouvelle, demandée le 2026-12-11: il y a une relation directe et bijective entre l'infix et le slug des fichiers du document. Le slug est l'infix en minuscules, `_` devenu `-`; l'infix est le slug en majuscules, `-` devenu `_`. Exemple: `SKYSCRAPER_WATCH` et `skyscraper-watch`, d'où `skyscraper-watch.story.md`, `.design.md`, `.brainstorm.md`, `.bulk.md`, `.fix.md` et `.epic.md`.

- Règle visée: 5 lettres au moins, 18 caractères au plus underscores compris, sans limite sur le nombre d'underscores, majuscules seulement, jamais des initiales.
- Un underscore sépare deux mots: ni en tête, ni en queue, ni doublé. Côté slug: 5 lettres au moins (tirets non comptés), 18 caractères au plus tirets compris, sans limite sur le nombre de tirets, ni en tête, ni en queue, ni doublés, minuscules et lettres seules, sans chiffre. Ainsi `a-b-c` (3 lettres) est refusé des deux côtés.
- Chaque document porte l'infix de son propre slug, jamais celui d'un voisin dont l'infix n'est pas celui de son slug: un epic et ses stories, qui partagent une hiérarchie de dossiers, ont chacun le leur. Un brainstorm, un design, un bulk et un fix reprennent celui de leur propriétaire.
- La relation vaut pour les nouveaux documents. Les existants gardent leur `infix` de frontmatter: la majorité n'est pas bijective (`agent-iteration-2` porte AGENTLEAN, `resolved-key` RESOLVEDKEY, cette story INFIXGRAMMAR), et leurs lecteurs continuent de lire la clé, pas le slug.
- Les infixes existants (lettres seules, 5 à 15) restent valides: la nouvelle grammaire les contient.
- La clé `infix` reste dans le frontmatter: l'agent l'écrit à la création avec la valeur dérivée du slug.
- La bijection d'un nouveau document n'est énoncée que dans la prose des agents: aucun contrôle n'est ajouté au CLI (autre story).
- À la création, storyman et epicman imposent un slug que la grammaire porte; l'agent raccourcit un nom trop long ou en retire le chiffre. Les slugs existants restent tels quels. Les alphabets non latins ne sont pas traités.

## Acceptance Criteria

- AC-INFIXGRAMMAR-1 : Given la règle d'écriture d'un INFIX, When on lit `agents/epicman.md`, `agents/storyman.md`, `ubiquitous-language.md`, `story.template.md` et `bulker/README.md`, Then chacun énonce la même règle (5 lettres au moins, 18 caractères au plus underscores compris, sans limite sur les underscores entre deux mots, jamais des initiales, infix et slug en relation bijective), et `grep "5 to 15\|5 à 15"` ne trouve plus rien dans `agents/`, `skills/`, `references/` et `go/`.
- AC-INFIXGRAMMAR-2 : Given un `infix` de frontmatter, When bulker le lit, Then `REGPROVISION`, `AGENT_LEVELS`, `A_B_C_D_EFGHI` et un nom de 18 caractères à deux underscores sont acceptés, et sont refusés (avertissement, lecture de l'infix depuis le corps) `ABCD` (4 lettres), `_AGENTLEVELS`, `AGENTLEVELS_`, `AGENT__LEVELS`, `agent_levels`, `A_B_C_D` (4 lettres) et un nom de 19 caractères.
- AC-INFIXGRAMMAR-3 : Given un infix refusé, When bulker avertit, Then le message énonce la nouvelle règle (5 lettres au moins, 18 caractères au plus, underscores entre les mots) et ne contient plus « 15 ».
- AC-INFIXGRAMMAR-4 : Given un infix `AGENT_LEVELS`, When on lit `AC-AGENT_LEVELS-1`, `OQ-AGENT_LEVELS-2`, `Gap-AGENT_LEVELS-3`, `FIX-AGENT_LEVELS-1` et `R-AGENT_LEVELS-01`, Then `harness check doc`, `harness check fixes`, le rapport de replay et bulker les reconnaissent comme ils reconnaissent `AC-AGENTLEVELS-1`, et un test de table le prouve pour chaque lecteur.
- AC-INFIXGRAMMAR-5 : Given les infixes existants du dépôt, When `rbc harness check doc` et `bulker` tournent sur `features/`, Then les résultats sont identiques à ceux d'avant la story, y compris pour les documents de `__done/` et ceux dont l'infix n'est pas bijectif.
- AC-INFIXGRAMMAR-6 : Given les cas limites, When ils sont rejoués, Then un infix de 5 lettres sans underscore, un de 16 lettres à deux underscores (18 caractères), un de 17 caractères à un underscore, un de 5 lettres à plusieurs underscores passent; le tiret reste le séparateur des clés (`OQ-AGENT_LEVELS-2` se découpe en trois champs, jamais plus); un infix de frontmatter hors règle ne bloque pas le run; un infix `A_B_C` (3 lettres) est refusé; deux documents de dossiers différents dont les slugs donnent le même infix gardent chacun leurs clés distinctes par document; un document de `__done/` au slug à chiffre est lu tel quel; un slug qui ne porte aucun infix (`remove-boundaries-gate`, 22 caractères; `agent-iteration-2`, un chiffre) est raccourci par l'agent à la création d'un nouveau document, et un document existant à ce slug reste lu tel quel.
- AC-INFIXGRAMMAR-7 : Given le slug `skyscraper-watch`, When on dérive son infix, Then on obtient `SKYSCRAPER_WATCH`, et la dérivation inverse de `SKYSCRAPER_WATCH` redonne `skyscraper-watch`; Then pour tout slug conforme l'aller-retour redonne le slug de départ, `skyscraper-watch.bulk.md` est le bulk de l'epic d'infix `SKYSCRAPER_WATCH`, et un test de table prouve les deux sens, dont les refus `agent-iteration-2`, `a-b-c` (3 lettres) et un slug de 19 caractères.

## Boundaries

Le module `go` change la grammaire qu'il accepte et sait passer du slug à l'infix et inversement, sans autre changement de signature; les agents et références sont de la prose.

```likec4
specification {
  element app
  element module
  element external
  tag modified
}
model {
  author = external 'Nicolas, documents Compound'
  rbc = app {
    #modified
  }
  author -> rbc 'CLI'
}
```

- CLI API of app `rbc` — modified: `harness check doc`, `harness check fixes` et `bulker` acceptent les underscores dans un infix, mêmes entrées, mêmes codes de sortie; l'infix d'un document existant reste celui de son frontmatter

## Documentation updates

- change la règle de l'infix in `agents/epicman.md` (§The Infix of the epic) — why: 5 à 15 lettres devient 18 caractères avec underscores, et l'infix se dérive du slug de l'epic
- change la règle de l'infix et du slug in `agents/storyman.md` — why: le slug d'une nouvelle story porte l'infix, même relation
- change la définition d'Infix in `skills/compound-routine/references/ubiquitous-language.md` — why: même règle, un seul énoncé, avec la relation au slug
- change la règle dure de l'infix in `references/storyman/story.template.md` — why: même règle, exemple avec underscore et slug correspondant
- change §Infix in `go/internal/bulker/README.md` — why: la grammaire lue change, et le bulk `<slug>.bulk.md` se retrouve depuis l'infix
- change la liste des packages in `go/go.archi.md` — why: le nouveau package `internal/infix` (grammaire de l'infix, passage slug et infix) y est décrit, fixé par le design

---
feature: infix-grammar
epic: agent-iteration-3
infix: INFIXGRAMMAR
status: SUBMITTED
statusDate: '2026-12-12'
commit: 'eb41a1c'
resolved: '2026-12-12'
---

# Story : Une seule règle pour écrire un INFIX, liée au slug

## Story

En tant que Nicolas, je veux que la règle d'écriture d'un INFIX soit définie une seule fois, avec 18 caractères au plus, des underscores pour séparer les mots et une relation directe avec le slug des fichiers du document, afin que les noms longs restent lisibles, qu'une clé mène au bon fichier sans table de correspondance et que le code, les agents et les modèles disent tous la même chose.

## Contexte & objectif

La règle de l'infix était recopiée à six endroits et lue par le code en trois grammaires. Elle tient désormais en un texte de référence (`ubiquitous-language.md`) et un package Go `internal/infix`: 5 lettres au moins, 18 caractères au plus underscores compris, relation bijective avec le slug (`SKYSCRAPER_WATCH` et `skyscraper-watch`). Les documents existants gardent l'`infix` de leur frontmatter.

## Delivered

### Requirements

- R-INFIXGRAMMAR-01: `valid` accepts exactly the rule: uppercase words joined by single underscores, at least 5 letters, at most 18 characters underscores included, any number of underscores.
- R-INFIXGRAMMAR-02: `validSlug` accepts exactly the slug side: lowercase words joined by single hyphens, at least 5 letters, at most 18 characters hyphens included, no digit.
- R-INFIXGRAMMAR-03: `fromSlug` uppercases and turns `-` into `_`; `toSlug` lowercases and turns `_` into `-`; each refuses an input outside its grammar.
- R-INFIXGRAMMAR-04: `RULE` is the single code statement of the rule; every message refusing an infix quotes it.
- R-INFIXGRAMMAR-21: `frontmatterInfix` accepts a value `valid` accepts; any other value gives the warning of the CLI definition and the infix is read from the body.
- R-INFIXGRAMMAR-22: `keySource` builds its infix field from `SHAPE`; `parseHeadLine` and `parseKey` treat a key whose infix `valid` refuses as no key, which is today's reading of `OQ-ABCD-1`.
- R-INFIXGRAMMAR-23: `boldInfixRe` captures `SHAPE`, then `valid` filters, so `**Infix :**` reads under the same rule.
- R-INFIXGRAMMAR-24: `epicInfixRe` has no reader in the package and is deleted.
- R-INFIXGRAMMAR-41: `acKey`, `fixHead`, `submittedFix` and `entryHead` build their infix field from `LOOSE`; they never apply `valid`, so a document of `__done/` with digits in its keys is read as today. `acKey` thus also reads lowercase AC keys (`AC-foo-1` becomes tracked); none exists under `features/`.
- R-INFIXGRAMMAR-61: `skills/compound-routine/references/ubiquitous-language.md` §Identifiers holds the reference statement: uppercase words joined by single underscores, none leading, trailing or doubled; at least 5 letters, at most 18 characters underscores included; never initials; the slug of the document's files is the infix in lowercase with `_` turned into `-`, and back (`SKYSCRAPER_WATCH`, `skyscraper-watch`); each document carries the infix of its own slug, a brainstorm, design, bulk or fix its owner's; documents created before the rule keep their frontmatter `infix`.
- R-INFIXGRAMMAR-62: `agents/epicman.md` §The Infix of the epic states the same rule, links the reference, and derives the epic infix from the epic slug at creation; a name the slug grammar refuses is shortened, or its digit removed, before the slug is written.
- R-INFIXGRAMMAR-63: `agents/storyman.md`, where it sets the default path and the slug, states the same rule for a new story: slug under the grammar, `infix` key written with the value derived from it.
- R-INFIXGRAMMAR-64: `references/storyman/story.template.md` replaces its Infix hard rule with the same rule and the example `SKYSCRAPER_WATCH` / `skyscraper-watch`.
- R-INFIXGRAMMAR-65: `go/internal/bulker/README.md` §Infix states the grammar bulker reads and that `<slug>.bulk.md` is found from the epic infix by the derivation.
- R-INFIXGRAMMAR-66: `grep "5 to 15\|5 à 15"` finds nothing in `agents/`, `skills/`, `references/` and `go/`, the expected message of `go/internal/bulker/infix_test.go` included.
- R-INFIXGRAMMAR-81: the output of `rbc harness check doc` on every story and design of `features/`, and of `rbc bulker --dry-run --json` on every epic folder of `features/`, is captured before the code change and is identical after it.

### Acceptance Criteria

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

## Decisions

- 2026-12-12 — la bijection d'un nouveau document n'est énoncée que dans la prose des agents, aucun contrôle au CLI. Why: le contrôle est l'objet d'une autre story.
- 2026-12-12 — les lecteurs de `harness` lisent les clés par `LOOSE` sans `valid`. Why: un document de `__done/` aux clés à chiffres se lit comme avant.

## Documentation updates

- changed la règle de l'infix in `agents/epicman.md` (§The Infix of the epic)
- changed la règle de l'infix et du slug in `agents/storyman.md`
- changed la définition d'Infix in `skills/compound-routine/references/ubiquitous-language.md`
- changed la règle dure de l'infix in `references/storyman/story.template.md`
- changed §Infix in `go/internal/bulker/README.md`
- change la liste des packages in `go/go.archi.md` — why: le package `internal/infix` n'y est pas encore décrit

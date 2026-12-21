---
feature: bulker-show
infix: BULKER_SHOW
status: SUBMITTED
statusDate: '2026-12-21'
commit: '565acc9'
resolved: '2026-12-21'
---
# Story : `rbc bulker show` donne le bulk YAML d'un epic sans rien écrire

## Story

En tant que client externe, je veux que `rbc bulker show <target>` donne sur stdout le bulk YAML 0.2 d'un epic et sur stderr le rapport, sans toucher au projet, afin de lire les questions en attente de chaque epic de plusieurs projets sans y laisser de fichier.

## Contexte & objectif

Un client externe lance `rbc bulker show` sur chaque epic de plusieurs projets et lit son bulk YAML 0.2 sur stdout, là où `--yaml` ([bulker-yaml](../__done/bulker-yaml/bulker-yaml.story.md)) écrit un fichier dans le projet. `show` ne lit que les sources : un bulk sur disque n'est pas lu, ni ses Answers pas encore reportées, ni ses `project`, `module` et clés inconnues.

## Livré

### Requirements

- R-BULKER_SHOW-01: A call is a `show` when its first positional argument is `show`, the second being its target; `show`, `resolve`, `convert` and `refresh` in second position are targets. A folder named `show` is gathered by `rbc bulker ./show --yaml`.
- R-BULKER_SHOW-02: `show` refuses every option with code 1, before or after the word `show`: the options of the other forms, `--to` and its value, an unknown one, and `--help`, `-h`, `--version`, `-V`, which win over any other call. The parsing of a call that is not a `show` does not change.
- R-BULKER_SHOW-03: The target goes through the resolution of a gathering, with its messages and its codes 1 and 2.
- R-BULKER_SHOW-21: `show` never opens a form on disk, not even the one given as target: the bulk is the one a gathering computes when no form is on disk. None of the refusals over a form on disk (unreadable, `conflict`, bulk 0.1) applies to it.
- R-BULKER_SHOW-22: `show` and a `--yaml` gathering share one path of code, from the reading of the sources to the text of the YAML form, version of the executable included. The gathering then decides the write, `show` prints the text; there is no second rendering.
- R-BULKER_SHOW-23: The text is rendered with no entry too, `questions: []`: the rule that deletes or does not create an empty form (R-BULKERYAML-03) belongs to the gathering. The header follows R-BULKERYAML-81 to R-BULKERYAML-84 unchanged; when the questions section of the epic is malformed, `infix` comes from its frontmatter or its bold marker.
- R-BULKER_SHOW-24: `show` creates, changes and deletes no file, no temporary file either, whatever its code.
- R-BULKER_SHOW-41: The report is the current JSON report, `version: 2`, `phase: "refresh"`, `exitCode: 0`. `bulk` and `bulkYaml` are both present, each with the path a gathering would use and `action: "none"`, whatever is on disk. `applied`, `skipped`, `refused` and `followUps` are empty lists.
- R-BULKER_SHOW-42: `pending` and `warnings` are those of a `--yaml` gathering with no form on disk: a question without a key (`key: null`) and a question that is not UTF-8 (with its key) stay in `pending`, each with its current warning.
- R-BULKER_SHOW-43: `show` alone adds to `unparsable` each folder of the epic whose listing fails, the epic folder included: absolute path, line 1, `cannot open the folder: <cause>`, after the documents and in path order. A folder the scan skips (`__done/`, `__future/`, dotted…) is not named. The scan and the report of the gathering and of `resolve` do not change: such a folder stays unreported there and does not fail the preflight.
- R-BULKER_SHOW-61: Every refusal is known before the first byte on stdout. The bulk is written whole on stdout, then the report on stderr.
- R-BULKER_SHOW-62: Any error of the write on stdout gives code 4 and the cause on stderr, without the report. `show` ignores SIGPIPE, so a reader that closes its end gives the same code 4 as a full disk.
- R-BULKER_SHOW-63: A failing stderr changes nothing to the code, as in the other forms.
- R-BULKER_SHOW-81: The usage text of `bulker` gives `show`, its two outputs, `./show` and code 4 for stdout. It is code: it is written with the implementation, before `go/bin` is rebuilt, never after. The files of `testdata/cli` that print it follow; every other reference file stays byte for byte, and `rbc bulker --version` still prints `0.7.0`.
- R-BULKER_SHOW-82: The checks AC-BULKER_SHOW-7 asks on the built executable are automated tests of package `cmd/rbc`, which already builds and runs `rbc` in `main_test.go`.

### Acceptance Criteria

- AC-BULKER_SHOW-1 : Given un epic avec des questions en attente et sans bulk sur disque, When `rbc bulker show <target>` tourne depuis la racine du projet, sur une cible qu'un rassemblement accepte, relative ou absolue, Then il sort en 0, stdout porte le bulk YAML 0.2 et rien d'autre, octet pour octet le fichier que `rbc bulker <target> --yaml` écrirait (`rbc` en tête : la version de l'exécutable), et stderr porte le rapport JSON `version: 2` et rien d'autre
- AC-BULKER_SHOW-2 : Given un epic sans question en attente, When `show` tourne, Then il sort en 0 et stdout porte un bulk valide, son en-tête puis `questions: []` ; l'en-tête d'une feature sans epic porte `rbc` et l'`infix` de sa story, celui d'un dossier sans document Compound `rbc` seul
- AC-BULKER_SHOW-3 : Given un document de l'epic qui ne se lit pas ou un dossier de l'epic, le sien compris, qui ne s'ouvre pas, When `show` tourne, Then il sort en 0, `unparsable` le nomme avec `path`, `line` et `reason` (pour un dossier : le dossier, 1, la cause), et les questions des autres documents sont au bulk ; quand c'est le document de l'epic lui-même, l'en-tête garde `epic`, `infix`, `title`, `featureStatement` et `context` si seule sa section de questions est mal formée, et porte `rbc` seul s'il ne s'ouvre pas
- AC-BULKER_SHOW-4 : Given un projet avec ou sans bulk sur disque, sous une forme ou les deux, When `show` tourne, réussi ou non, Then aucun fichier du projet n'est créé, modifié ni supprimé
- AC-BULKER_SHOW-5 : Given un appel refusé, When `show` tourne, Then stdout est vide et stderr dit la cause en clair, avec les codes d'un rassemblement : 1 pour une cible absente, double ou introuvable (un `<epic>.bulk.yaml` ou `<epic>.bulk.md` absent du disque compris) et pour toute option (`--json`, `--yaml` et `--help` comprises), 2 pour une cible hors du projet Claude courant ; Given stdout qui échoue pendant l'écriture (disque plein), Then le code est 4 et stderr porte la cause en clair à la place du rapport, stdout pouvant alors porter un bulk tronqué, seule exception à « vide si le code n'est pas 0 »
- AC-BULKER_SHOW-6 : Given les cas limites, When ils sont rejoués, Then une question sans clé est absente du bulk et reste dans `pending` avec `key: null` et son avertissement actuel, un epic qui n'a que de telles questions donnant `questions: []` ; une question avec clé dont le texte n'est pas en UTF-8 est traitée de même, avec sa clé dans `pending` ; une question déjà répondue dans sa source est écartée comme dans un rassemblement ; un bulk sur disque rempli, illisible ou en conflit avec l'autre forme ne change ni la sortie ni le code, même donné comme cible ; des sources en CRLF donnent un stdout en LF seul, Windows compris
- AC-BULKER_SHOW-7 : Given la story livrée, When on la vérifie, Then les autres formes de `rbc bulker` se comportent comme avant, balayage et rapport compris, sauf pour un dossier nommé `show`, à écrire `./show` : `rbc bulker show show` le montre, `rbc bulker ./show --yaml` le rassemble, et `rbc bulker show --yaml`, un rassemblement jusqu'ici, est refusé en code 1 sans rien écrire ; `go/bin` est reconstruit et commité avec le code, et `go run ./cmd/build check`, lancé depuis `go/` après le commit, sort en 0 ; sur l'exécutable construit, et pas seulement par des tests unitaires, sont constatés l'égalité des octets avec `--yaml` sur le même epic, l'epic vide, le document illisible, la question sans clé et l'arborescence du projet identique avant et après

## Boundaries

Zoom : les packages du module `go`.

```likec4
specification {
  element package
  element external
  tag modified
}
model {
  cmdRbc = package 'cmd/rbc' {
    #modified
  }
  bulker = package 'internal/bulker'
  clientTool = external 'client externe'
  clientTool -> cmdRbc 'CLI'
  cmdRbc -> bulker 'library'
}
```

- CLI API of package `cmd/rbc`, sous-commande `bulker` — modified

```
rbc bulker show <target>        (nouveau, aucune option)
stdout : le bulk YAML 0.2, vide si le code n'est pas 0 ; au code 4, peut-être tronqué
stderr : code 0, le rapport JSON version 2 ; sinon la cause en clair
codes  : 0 fait, 1 usage ou cible introuvable, 2 hors du projet Claude courant,
         4 stdout en échec pendant l'écriture
```

Client code: le client externe, qui lit dans le rapport `version`, `pending` (`key`, `head`, `source`), `unparsable` (`path`, `line`, `reason`) et `warnings` ; ces clés gardent leurs noms et leurs types. Dans `show` seul, `unparsable` nomme aussi chaque dossier de l'epic qui ne s'ouvre pas (`line` 1). `bulk` et `bulkYaml` sont toujours présents, avec `action: "none"`.

La sous-commande est portée par `bulker.Command` (`internal/bulker`), dont la signature ne change pas. Aucun agent n'appelle `show`.

## Décisions

- 2026-12-21 — Une sous-commande `show` sans option ; `--yaml --stdout --json` est refusé, et aucune option ne combine des formats. Pourquoi : deux formats nommés dans un même appel ne disent pas lequel décrit quoi (Nicolas).

## Documentation updates

- modifié le texte d'usage de `bulker` dans `go/internal/bulker/command.go`, avec le code : `show`, ses deux sorties et ses codes
- modifié l'accès du client externe, les commandes, les codes de sortie et les garanties dans `go/internal/bulker/README.md`, et créé sa section « Output of `show` »
- modifié les deux accès au bulk YAML, stdout par `show` ou fichier, dans `go/internal/bulker/BULK-FORMAT.md`
- modifié §External clients dans `README.md` : `show` depuis la racine du projet, réponse sur la ligne `Answer:` du document source
- modifier `rb-compound.archi.md`, `go/go.archi.md` et `go/cmd/rbc/rbc.archi.md`, là où ils listent les appels de `rbc bulker` — pourquoi : `show`, ses deux sorties et ses codes y manquent

Ces textes disent « le client externe », sans nommer d'outil ni d'autre projet. Aucun fichier d'agent ne change : parmi les agents, seul `rbc:bulkman` connaît la forme YAML.

---
feature: bulker-show
infix: BULKER_SHOW
status: IMPLEMENTED
statusDate: '2026-12-21'
commit: '565acc9'
sources: '[story](./bulker-show.story.md), [brainstorm](./bulker-show.brainstorm.md), [epic](../frontmatter.epic.md)'
---

# Design: `rbc bulker show` prints the YAML bulk of an epic and writes nothing

Status note: validated by boss atw

## Goal

`bulker` gains the subcommand `show <target>`: the bulk of an epic in YAML 0.2 on stdout, the JSON report on stderr, computed from the sources alone, no file written. The bulk comes from the code that computes the file of `--yaml`; `show` prints the text where a gathering writes it. Why: [story](./bulker-show.story.md). Builds on [bulker-yaml](../__done/bulker-yaml/bulker-yaml.design.md).

## Boundaries

Zoom: the packages of module `go`.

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
  clientTool = external 'external client'
  clientTool -> cmdRbc 'CLI'
  cmdRbc -> bulker 'library'
}
```

The library API of package `internal/bulker` is unchanged: `show` is internal code behind `Command.Run`. `Gather`, `Resolve`, `Convert`, `Options`, `Report` and `Command` keep their signatures, nothing joins them, and `cmd/rbc/main.go` does not change.

- CLI API of package `cmd/rbc`, subcommand `bulker` — modified

```
rbc bulker show <target>        (new, no option)
<target>  as for a gathering: an epic folder, <epic>.epic.md, <epic>.bulk.md or <epic>.bulk.yaml
stdout    code 0: the YAML 0.2 bulk and nothing else; code 4: maybe truncated; other codes: empty
stderr    code 0: the JSON report, version 2, and nothing else; other codes: the cause in plain words
exit      0 done, 1 usage or target not found, 2 outside the current Claude project,
          4 stdout failed during the write
```

The other forms of `rbc bulker` are unchanged, except for a target written `show` (R-BULKER_SHOW-01).

Refusals, stdout empty:

- an option, whatever it is: 1, `show takes no option, got --json`, then the usage
- no target: 1, `show needs a target`, then the usage
- two targets: 1, `show takes exactly one target, got 2`, then the usage
- a target absent from disk, or that is no target of `bulker`: 1, the message of a gathering
- a target outside the project, or no Claude project found: 2, the message of a gathering

Failure: stdout fails during the write: 4, `cannot write the bulk to stdout: <cause>` in place of the report.

stdout of an epic with no pending question:

```yaml
rbc: 0.1.0-rc.4
epic: "crane-watch"
infix: "CRANE_WATCH"
title: "Watch the cranes"
questions: []
```

stderr at code 0, the keys and types of the current report:

```json
{
  "version": 2,
  "phase": "refresh",
  "target": "/work/harbor/features/crane-watch",
  "exitCode": 0,
  "bulk": { "path": "/work/harbor/features/crane-watch/crane-watch.bulk.md", "action": "none" },
  "bulkYaml": { "path": "/work/harbor/features/crane-watch/crane-watch.bulk.yaml", "action": "none" },
  "applied": [],
  "pending": [{ "key": "OQ-CRANE_FEED-3", "head": "OQ-CRANE_FEED-3: Which feed wins on a tie?", "source": "crane-feed/crane-feed.story.md" }],
  "skipped": [],
  "refused": [],
  "unparsable": [{ "path": "/work/harbor/features/crane-watch/crane-dock", "line": 1, "reason": "cannot open the folder: <cause>" }],
  "warnings": [],
  "followUps": []
}
```

Client code, the external client, from the root of the project it reads, its two files outside that project:

```
"<plugin>/go/bin/rbc" bulker show features/crane-watch > "$out/bulk.yaml" 2> "$out/report.json"
```

## Technical Constraints

- Go 1.23 ends a process that writes to a closed pipe on descriptor 1 or 2 by SIGPIPE, with no message and no code 4, unless the signal is ignored. `signal.Ignore(syscall.SIGPIPE)` compiles for Windows too, where the write returns an error by itself.
- A stdout closed before the launch (`>&-`) is opened on the null device by the Go runtime: the write succeeds, code 0.
- To make stdout fail on the built executable, macOS included: a stdout open for reading only (`1</dev/null`), or a pipe whose reader has exited.
- The tests on a folder that does not open remove its permissions: they are skipped on Windows and for root.
- `go run ./cmd/build check` counts `command.go` among the sources and ignores the `.md` files, the tests and `testdata`.

## Requirements

Command:

- R-BULKER_SHOW-01: A call is a `show` when its first positional argument is `show`, the second being its target; `show`, `resolve`, `convert` and `refresh` in second position are targets. A folder named `show` is gathered by `rbc bulker ./show --yaml`.
- R-BULKER_SHOW-02: `show` refuses every option with code 1, before or after the word `show`: the options of the other forms, `--to` and its value, an unknown one, and `--help`, `-h`, `--version`, `-V`, which win over any other call. The parsing of a call that is not a `show` does not change.
- R-BULKER_SHOW-03: The target goes through the resolution of a gathering, with its messages and its codes 1 and 2.

Bulk:

- R-BULKER_SHOW-21: `show` never opens a form on disk, not even the one given as target: the bulk is the one a gathering computes when no form is on disk. None of the refusals over a form on disk (unreadable, `conflict`, bulk 0.1) applies to it.
- R-BULKER_SHOW-22: `show` and a `--yaml` gathering share one path of code, from the reading of the sources to the text of the YAML form, version of the executable included. The gathering then decides the write, `show` prints the text; there is no second rendering.
- R-BULKER_SHOW-23: The text is rendered with no entry too, `questions: []`: the rule that deletes or does not create an empty form (R-BULKERYAML-03) belongs to the gathering. The header follows R-BULKERYAML-81 to R-BULKERYAML-84 unchanged; when the questions section of the epic is malformed, `infix` comes from its frontmatter or its bold marker.
- R-BULKER_SHOW-24: `show` creates, changes and deletes no file, no temporary file either, whatever its code.

Report:

- R-BULKER_SHOW-41: The report is the current JSON report, `version: 2`, `phase: "refresh"`, `exitCode: 0`. `bulk` and `bulkYaml` are both present, each with the path a gathering would use and `action: "none"`, whatever is on disk. `applied`, `skipped`, `refused` and `followUps` are empty lists.
- R-BULKER_SHOW-42: `pending` and `warnings` are those of a `--yaml` gathering with no form on disk: a question without a key (`key: null`) and a question that is not UTF-8 (with its key) stay in `pending`, each with its current warning.
- R-BULKER_SHOW-43: `show` alone adds to `unparsable` each folder of the epic whose listing fails, the epic folder included: absolute path, line 1, `cannot open the folder: <cause>`, after the documents and in path order. A folder the scan skips (`__done/`, `__future/`, dotted…) is not named. The scan and the report of the gathering and of `resolve` do not change: such a folder stays unreported there and does not fail the preflight.

Outputs and failures:

- R-BULKER_SHOW-61: Every refusal is known before the first byte on stdout. The bulk is written whole on stdout, then the report on stderr.
- R-BULKER_SHOW-62: Any error of the write on stdout gives code 4 and the cause on stderr, without the report. `show` ignores SIGPIPE, so a reader that closes its end gives the same code 4 as a full disk.
- R-BULKER_SHOW-63: A failing stderr changes nothing to the code, as in the other forms.

Delivery:

- R-BULKER_SHOW-81: The usage text of `bulker` gives `show`, its two outputs, `./show` and code 4 for stdout. It is code: it is written with the implementation, before `go/bin` is rebuilt, never after. The files of `testdata/cli` that print it follow; every other reference file stays byte for byte, and `rbc bulker --version` still prints `0.7.0`.
- R-BULKER_SHOW-82: The checks AC-BULKER_SHOW-7 asks on the built executable are automated tests of package `cmd/rbc`, which already builds and runs `rbc` in `main_test.go`.

## Acceptance Criteria

- AC-BULKER_SHOW-1 : Given un epic avec des questions en attente et sans bulk sur disque, When `rbc bulker show <target>` tourne depuis la racine du projet, sur une cible qu'un rassemblement accepte, relative ou absolue, Then il sort en 0, stdout porte le bulk YAML 0.2 et rien d'autre, octet pour octet le fichier que `rbc bulker <target> --yaml` écrirait (`rbc` en tête : la version de l'exécutable), et stderr porte le rapport JSON `version: 2` et rien d'autre
- AC-BULKER_SHOW-2 : Given un epic sans question en attente, When `show` tourne, Then il sort en 0 et stdout porte un bulk valide, son en-tête puis `questions: []` ; l'en-tête d'une feature sans epic porte `rbc` et l'`infix` de sa story, celui d'un dossier sans document Compound `rbc` seul
- AC-BULKER_SHOW-3 : Given un document de l'epic qui ne se lit pas ou un dossier de l'epic, le sien compris, qui ne s'ouvre pas, When `show` tourne, Then il sort en 0, `unparsable` le nomme avec `path`, `line` et `reason` (pour un dossier : le dossier, 1, la cause), et les questions des autres documents sont au bulk ; quand c'est le document de l'epic lui-même, l'en-tête garde `epic`, `infix`, `title`, `featureStatement` et `context` si seule sa section de questions est mal formée, et porte `rbc` seul s'il ne s'ouvre pas
- AC-BULKER_SHOW-4 : Given un projet avec ou sans bulk sur disque, sous une forme ou les deux, When `show` tourne, réussi ou non, Then aucun fichier du projet n'est créé, modifié ni supprimé
- AC-BULKER_SHOW-5 : Given un appel refusé, When `show` tourne, Then stdout est vide et stderr dit la cause en clair, avec les codes d'un rassemblement : 1 pour une cible absente, double ou introuvable (un `<epic>.bulk.yaml` ou `<epic>.bulk.md` absent du disque compris) et pour toute option (`--json`, `--yaml` et `--help` comprises), 2 pour une cible hors du projet Claude courant ; Given stdout qui échoue pendant l'écriture (disque plein), Then le code est 4 et stderr porte la cause en clair à la place du rapport, stdout pouvant alors porter un bulk tronqué, seule exception à « vide si le code n'est pas 0 »
- AC-BULKER_SHOW-6 : Given les cas limites, When ils sont rejoués, Then une question sans clé est absente du bulk et reste dans `pending` avec `key: null` et son avertissement actuel, un epic qui n'a que de telles questions donnant `questions: []` ; une question avec clé dont le texte n'est pas en UTF-8 est traitée de même, avec sa clé dans `pending` ; une question déjà répondue dans sa source est écartée comme dans un rassemblement ; un bulk sur disque rempli, illisible ou en conflit avec l'autre forme ne change ni la sortie ni le code, même donné comme cible ; des sources en CRLF donnent un stdout en LF seul, Windows compris
- AC-BULKER_SHOW-7 : Given la story livrée, When on la vérifie, Then les autres formes de `rbc bulker` se comportent comme avant, balayage et rapport compris, sauf pour un dossier nommé `show`, à écrire `./show` : `rbc bulker show show` le montre, `rbc bulker ./show --yaml` le rassemble, et `rbc bulker show --yaml`, un rassemblement jusqu'ici, est refusé en code 1 sans rien écrire ; `go/bin` est reconstruit et commité avec le code, et `go run ./cmd/build check`, lancé depuis `go/` après le commit, sort en 0 ; sur l'exécutable construit, et pas seulement par des tests unitaires, sont constatés l'égalité des octets avec `--yaml` sur le même epic, l'epic vide, le document illisible, la question sans clé et l'arborescence du projet identique avant et après

Edge cases to test:

- An epic whose questions are all answered in their sources: `questions: []`, `pending` empty.
- An epic whose only pending questions have no key: `questions: []`, each in `pending` with its warning.
- A YAML form on disk with filled Answers, `project`, `module` and unknown keys: none of them on stdout, which holds the bytes given without that file.
- Both forms on disk with two different Answers for one question, then a YAML form that is not YAML, given as target: same stdout, code 0, both files untouched.
- `<epic>.bulk.yaml` as target when no such file is on disk: code 1, stdout empty.
- A subfolder that does not open and holds a story: `show` names it and gives the questions of the others; on the same epic, the report of `--yaml` does not name it and `resolve` is not refused.
- The epic folder itself does not open: `rbc` then `questions: []`, the folder in `unparsable`, code 0.
- A `__done/` that does not open: not named.
- The epic document with a malformed questions section, then with no read permission: the header as AC-BULKER_SHOW-3 says, the questions of its stories in the bulk.
- A feature folder with no epic, then a folder with no Compound document.
- An epic folder named `show` in the working directory: `show show`, `./show --yaml`, `show --yaml`.
- A question in two documents of the epic, multi-line texts and CRLF sources: the bytes of `--yaml`, LF only.
- A reader that closes stdout before the bulk is written: code 4, the cause on stderr, no report.

## Dependencies

- Depends on: `bulker-yaml` (DONE), whose YAML form, header rules and report this story reuses.
- Blocks: the external client, already written, which waits for this command.

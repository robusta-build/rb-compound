---
feature: bulker-show
infix: BULKER_SHOW
status: ACTIVE
resolved: '2026-12-21'
---
# Story : `rbc bulker show` donne le bulk YAML d'un epic sans rien écrire

## Story

En tant que client externe, je veux que `rbc bulker show <target>` donne sur stdout le bulk YAML 0.2 d'un epic et sur stderr le rapport, sans toucher au projet, afin de lire les questions en attente de chaque epic de plusieurs projets sans y laisser de fichier.

## Contexte & objectif

Un client externe lance `rbc` sur chaque epic de plusieurs projets et lit son bulk YAML. [bulker-yaml](../__done/bulker-yaml/bulker-yaml.story.md) ne le permet pas : `--yaml` écrit `<epic>.bulk.yaml` dans le projet, stdout ne porte que le rapport, et un epic sans question en attente ne donne aucun bulk.

Priorité absolue : le client est déjà codé et n'attend que cette commande. Le périmètre est cette seule sous-commande ; les noms (`rbc`, clé `rbc`) et le format 0.2 ne changent pas.

`show` ne lit que les sources. Un bulk sur disque n'est pas lu : ni ses Answers pas encore reportées, ni ses `project`, `module` et clés inconnues.

## Acceptance Criteria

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

Client code: le client externe, qui lit dans le rapport `version`, `pending` (`key`, `head`, `source`), `unparsable` (`path`, `line`, `reason`) et `warnings` ; ces clés gardent leurs noms et leurs types. Dans `show` seul, `unparsable` nomme aussi chaque dossier de l'epic qui ne s'ouvre pas (`line` 1). Le contenu de `bulk` et `bulkYaml`, quand rien n'est écrit, revient au design.

La sous-commande est portée par `bulker.Command` (`internal/bulker`), dont la signature ne change pas. Aucun agent n'appelle `show`.

## Décisions

- 2026-12-21 — Une sous-commande `show` sans option ; `--yaml --stdout --json` est refusé, et aucune option ne combine des formats. Pourquoi : deux formats nommés dans un même appel ne disent pas lequel décrit quoi (Nicolas).

## Documentation updates

- modifier le texte d'usage de `bulker` (`go/internal/bulker/command.go`) — pourquoi : `show`, ses deux sorties et ses codes y manquent
- modifier `go/internal/bulker/README.md` (accès du client externe, commandes, codes de sortie, garanties) — pourquoi : décrire `show`, qui n'écrit rien et ne lit que les sources, et ce que le client doit savoir : lire stdout et stderr en même temps, sinon `rbc` peut rester bloqué ; lire `unparsable` avant de croire un bulk vide ; `pending` peut compter plus de questions que le bulk ; le `path` d'`unparsable` est absolu, la `source` d'une question relative au dossier de l'epic
- modifier `go/internal/bulker/BULK-FORMAT.md`, là où il dit comment obtenir un bulk — pourquoi : `show` le donne sans fichier, avec `questions: []` pour un epic sans question en attente
- modifier `README.md` §External clients — pourquoi : dire de lancer `show` depuis la racine du projet, et comment reviennent les réponses : le client remplit la ligne `Answer:` du document source
- modifier `rb-compound.archi.md`, `go/go.archi.md` et `go/cmd/rbc/rbc.archi.md`, là où ils listent les appels de `rbc bulker` — pourquoi : `show`, ses deux sorties et ses codes y manquent

Ces textes disent « le client externe », sans nommer d'outil ni d'autre projet. Aucun fichier d'agent ne change : parmi les agents, seul `rbc:bulkman` connaît la forme YAML.

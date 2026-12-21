---
feature: reintegration-check
infix: REINTCHECK
status: DONE
statusDate: '2026-12-20'
commit: '4a82a01'
branch: 'epic/agent-iteration-4'
---
# Story : Contrôle mécanique de la réintégration d'un brainstorm


## Story

En tant que Nicolas, je veux que le Boss ne passe pas au design file tant que la story n'a pas réintégré les réponses de son brainstorm, afin qu'en ATW la story reste la source de vérité sans que le Boss me demande « dois-je mettre à jour la story ? ».

## Contexte & objectif

Epique `harness`, batch B7. Le harnais constate, avant le design file, que la clé `reintegration` est à jour et que git ne prouve pas la story inchangée depuis son brainstorm. Il ne juge pas la qualité de la réécriture. Le passage vers l'épique reste une consigne texte, sans contrôle (Réf : OQ-REINTCHECK-1).

## Livré

### Requirements

- R-REINTCHECK-01: `rb-compound harness check reintegration <story path>` exits 0 when no fact fails, 1 when at least one fails.
- R-REINTCHECK-02: exit 5 with one stderr line and an empty stdout for: no check name, unknown check name, no story path, an extra argument, a path that is not an existing `*.story.md` file, a story or brainstorm that cannot be read.
- R-REINTCHECK-03: stdout carries one line per failed fact, `<story path>: <reason> (brainstorm <brainstorm path>)`, key fact before git fact.
- R-REINTCHECK-04: the other subcommands and their exit codes are unchanged; the top-level usage line lists `check`.
- R-REINTCHECK-21: the brainstorm is `<name>.brainstorm.md` in the story's directory; absent, the check passes with no requirement.
- R-REINTCHECK-22: the key is read from the story's frontmatter only; absent → `no reintegration key`; not a valid date, or an unparsable block → `unreadable reintegration key`.
- R-REINTCHECK-23: the brainstorm date is its valid `lastUpdate` key, else its valid header-zone date marker read by `frontmatter.ReadMarker`; neither, the key's presence is enough.
- R-REINTCHECK-24: a key earlier than the brainstorm date, compared as text, fails with `reintegration older than brainstorm`; the same day passes.
- R-REINTCHECK-41: the git fact abstains, never fails, without a repository, without `git`, on any git error, or when the brainstorm has neither a working-tree change nor a commit.
- R-REINTCHECK-42: the brainstorm's last change is the working tree when git status lists it, else its last commit.
- R-REINTCHECK-43: the story's reference text is its `HEAD` version for a working-tree change, its version in the brainstorm's last commit otherwise; the fact abstains when that commit also touched the story or when the story is absent from the revision.
- R-REINTCHECK-44: the fact fails with `story unchanged since brainstorm` when the working-tree story equals its reference text with the `reintegration` entry removed from both, line ends read as LF.
- R-REINTCHECK-61: the check reads the story, the brainstorm and git only; no state file, no write, nothing kept between calls.
- R-REINTCHECK-62: `internal/harness` depends on `internal/frontmatter`, whose API is unchanged; the reverse import never exists.

### Acceptance Criteria

- AC-REINTCHECK-1 : Given un brainstorm écrit pour une story qui n'a pas bougé depuis (git la montre commitée avant le brainstorm et propre), When le Boss lance le contrôle avant le design file, Then il échoue et une ligne nomme la story et le brainstorm.
- AC-REINTCHECK-2 : Given une story modifiée après son brainstorm et portant la clé `reintegration` à jour, When le contrôle est lancé, Then il réussit ; une clé datée du même jour que le brainstorm est à jour.
- AC-REINTCHECK-3 : Given une story sans clé `reintegration`, ou à clé illisible ou plus ancienne que le brainstorm, ou portant une clé à jour mais restée identique depuis le brainstorm (clé nue posée le jour du brainstorm, clé d'un brainstorm antérieur du même jour, story rouverte après SUBMITTED avec un nouveau brainstorm), When le contrôle est lancé, Then il échoue : les deux faits sont exigés.
- AC-REINTCHECK-4 : Given une story sans brainstorm, When le contrôle est lancé, Then il réussit sans rien exiger ; Given un brainstorm sans date lisible, Then la présence de la clé suffit.
- AC-REINTCHECK-5 : Given une story réécrite en recopiant le brainstorm, ou touchée seulement par un changement de `lastUpdate` avec une clé à jour, When le contrôle est lancé, Then il réussit : la qualité de la réintégration reste jugée par les agents et le relecteur, jamais par le contrôle.
- AC-REINTCHECK-6 : Given le contrôle lancé hors ATW, sans fichier d'état, ou sans dépôt git, ou avec story et brainstorm commités ensemble ou non commités, When il s'exécute, Then il lit la story, son brainstorm et git, jamais le fichier d'état, et le fait git s'abstient quand il ne peut pas prouver : la clé et sa date décident seules.
- AC-REINTCHECK-7 : Given les cas limites, When ils sont rejoués, Then story introuvable : usage invalide, exit 5, chemin sur stderr, pas un échec de réintégration ; brainstorm sans réponse remplie : même exigence de réintégration ; story modifiée avant la dernière version du brainstorm : échec ; Boss qui relance le contrôle après correction : résultat recalculé, pas mémorisé.

## Boundaries


Le contrôle est une sous-commande de l'exécutable `go/bin/rb-compound`, dans le package `go/internal/harness` créé par `stop-list` et étendu par `atw-state-file` (commande `harness`). Aucun type du fichier d'état n'est touché. La clé `reintegration` et son gate sont définis par `reintegration-steps` : cette story les lit, ne les définit pas ; le paquet `go/internal/frontmatter` la connaît déjà.

### CLI API of command `harness` — modified

Client code: `boss-method` (le Boss lance la commande avant le design file).

```
rb-compound harness check reintegration <story path>
    exit 0 pass, 1 check failed, 5 invalid use (no path, unknown check name, story not found)
    stdout: one line per failed fact: <story path>: <reason> (brainstorm <brainstorm path>)
    stderr: the invalid use, one line
```

Les autres sous-commandes et leurs codes de sortie ne changent pas.

### library API of package `internal/harness` — modified

Client code: `cmd/rb-compound`, `harness.go`. Livré : `CheckReintegration(storyPath string) ([]ReintegrationFailure, error)`, `ReintegrationFailure`, `ReintegrationReason` et ses quatre constantes, `ErrNotStory`, et l'aide `BrainstormPath(story string) string` (le CLI en tire le chemin du brainstorm). Le package dépend désormais de `internal/frontmatter`, dont l'API ne change pas.

## Décisions

- 2026-11-29 — Aide exportée `harness.BrainstormPath`, absente des Boundaries du design. Why: le CLI dérive le chemin du brainstorm du chemin de la story.

## Documentation updates

- changed `go/internal/harness/README.md` — commande `check reintegration` et codes de sortie 0, 1 et 5
- changed the design phase in `skills/boss-method/SKILL.md` — le Boss lance le contrôle avant le design file
- changed `go/go.archi.md` — flèche `internal/harness` vers `internal/frontmatter`

## Dependencies

- Dep 1: `reintegration-steps` (batch B4), lifted
- Dep 2: `atw-state-file` (batch B6), lifted (commit 3d2483d)

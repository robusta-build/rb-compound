---
lastUpdate: '2026-12-06'
feature: boss-prepare
infix: BOSSPREPARE
status: SUBMITTED
statusDate: '2026-12-06'
commit: 'a59e10a'
dependsOn: boss-update
reintegration: '2026-12-06'
---

# Story : boss prepare rend le dépôt prêt pour des runs de boss

## Story

En tant que Nicolas, je veux `boss prepare [<cible>]`, qui commite les documents Compound en attente, replie les réponses et rapporte l'état de chaque épique, afin que `boss atw` ou `boss pmf` démarre sur un arbre propre au lieu d'être refusé.

## Contexte & objectif

`boss prepare` classe les fichiers suivis modifiés (classement fait par le Go, `harness check clean --classify`), commite les documents Compound un commit par propriétaire, puis, avec une cible, lance `boss update` sur elle. Il commite sur la branche courante sans en changer, sans stash, checkout ni reset. `prepare` n'a qu'un sens : rendre le dépôt prêt pour boss, distinct de l'ancien `prepare` roadmap supprimé.

## Livré

### Requirements

- R-BOSSPREPARE-01 : `harness check clean --classify` prints `<class> <path>` per dirty tracked path, classes and rules of §Boundaries; without `--classify` the output and exits are those of today.
- R-BOSSPREPARE-02 : with `--classify`, a detached HEAD, or a merge, rebase, cherry-pick or revert in progress, prints one `unsafe <reason>` line per fact and no path, exit 1, even on a clean tree.
- R-BOSSPREPARE-03 : `target` holds exactly the paths `--target` tolerates; with a story target, a sibling story of the same epic is `epic:<slug>`.
- R-BOSSPREPARE-04 : an unmerged path is `other`; a deleted Compound document is classified by its folder; untracked and ignored files never appear.
- R-BOSSPREPARE-05 : `--classify` works with or without `--target`; it reads git and the file system and writes nothing.
- R-BOSSPREPARE-21 : `boss prepare` runs the prepare commits of §Boundaries in order, one commit per owner, every commit by `git commit --only -- <paths>`, never `git add .`, stash, checkout, reset or push.
- R-BOSSPREPARE-22 : an `unsafe` line or a `check clean` exit 5 stops prepare before any commit; the report names the cause.
- R-BOSSPREPARE-23 : `other` paths not confirmed by `with` are never committed; prepare stops after the document commits, runs no update, lists the paths and prints the relaunch line `boss prepare [<target>] with <path>, <path>`.
- R-BOSSPREPARE-24 : `with` takes paths only, no global word; a confirmed path dirty at this run is committed in the `chore(...)` commit and listed in the report, a confirmed path not dirty is reported ignored.
- R-BOSSPREPARE-25 : prepare commits on the current branch whatever it is, never switches, creates or merges one, and its report names the branch (D49).
- R-BOSSPREPARE-26 : after the commits, with a target and no stop, prepare runs the update chain of §Update on the target, without Phase 1; without a target it runs none.
- R-BOSSPREPARE-27 : the report gives the commits, the ignored paths, the update line, then one line per epic: `ready`, `blocked by <items>`, `pending RLOQ <keys>`, or both facts on one line.
- R-BOSSPREPARE-28 : a clean tree gives no commit and the report alone; a second run right after commits nothing.
- R-BOSSPREPARE-29 : prepare writes no state file and no document; `harness check doc` does not run, no agent wrote the committed documents.
- R-BOSSPREPARE-30 : `boss prepare` with a mode word, `until`, `deliver`, `new story` or `on <branch>` is refused, nothing written; it runs the same with pmf on, without pushing.
- R-BOSSPREPARE-31 : `<target>` is an epic or a story, resolved as Phase 2 Target; a story target commits its documents in `docs(<story>): prepare` and runs the update on the story.
- R-BOSSPREPARE-41 : pmf runs the prepare commits on the picked epic before `harness check clean --target`, `harness write` and the update; a prepare stop ends the pmf run before `harness write`.
- R-BOSSPREPARE-42 : atw and rloq runs keep Phase 1 and its refusal on a dirty tree; their update keeps running before the phases.
- R-BOSSPREPARE-61 : `ubiquitous-language.md` gains the entry `prepare`, one line: makes the repository ready for boss runs; the roadmap `prepare` removed by drop-roadmap-prepare is another word, and the Go comments citing that design refer to it.
- R-BOSSPREPARE-62 : the commit sentence of `skills/compound-routine/SKILL.md` §boss names `boss prepare`, which commits on the current branch.

### Acceptance Criteria

- AC-BOSSPREPARE-1 : Given seuls des documents Compound de la cible sont modifiés, When `boss prepare <epic>` tourne, Then ils sont commités (`docs(<epic>): prepare`), puis `boss update` replie les réponses dans son propre commit, l'arbre est propre et le rapport nomme les commits
- AC-BOSSPREPARE-2 : Given des documents Compound d'autres épiques sont modifiés, When `boss prepare` tourne, Then un commit séparé par épique les enregistre et le rapport les nomme ; une story sœur de la cible compte comme document de son épique, pas de la cible ; une story sans épique a son propre commit, nommé d'après elle, et le rapport dit qu'elle n'a pas d'épique ; un document suivi supprimé (bulk consommé) est commité avec les documents de son épique
- AC-BOSSPREPARE-3 : Given un fichier de code ou de configuration est modifié, When `boss prepare` tourne, Then rien n'est commité pour ce fichier, boss s'arrête en listant les chemins et la relance qui les confirme, `boss prepare <epic> with <chemin>, <chemin>`, sans stash, checkout ni reset ; les documents Compound modifiés dans le même temps sont déjà commités et l'arrêt ne les défait pas
- AC-BOSSPREPARE-4 : Given boss s'est arrêté sur des fichiers de code, When Nicolas relance `boss prepare <epic> with <chemin>, <chemin>`, Then seuls ces chemins (pas de mot global `all`) sont commités avec le reste et les autres restent intacts ; un chemin non modifié est rapporté ignoré ; un chemin absent de la liste de l'arrêt n'est commité que s'il est modifié à cet instant, et le rapport le liste
- AC-BOSSPREPARE-5 : Given aucune cible, When `boss prepare` tourne, Then toutes les épiques sont traitées et le rapport donne pour chacune : prête, bloquée par `dependsOn` (avec la cause), RLOQs en attente (avec les clés) ; une épique à la fois bloquée et avec des RLOQs en attente montre les deux faits sur sa ligne
- AC-BOSSPREPARE-6 : Given `boss atw` ou pmf, When le run démarre, Then atw fait un `boss update` avant le run, pmf fait prepare puis update, et un arbre encore sale pour une autre raison garde le refus actuel
- AC-BOSSPREPARE-7 : Given les cas limites, When ils sont rejoués, Then arbre déjà propre : aucun commit, rapport seul ; fichier non suivi : ignoré ; épique bloquée : rapportée, jamais lancée ; branche courante quelle qu'elle soit : commit sur elle sans en changer, le rapport nomme la branche ; HEAD détaché : arrêt, rien commité, le rapport le dit ; fusion ou rebase en cours : arrêt, rien commité ; fichiers déjà indexés par une autre session : seuls les chemins classés sont commités, par chemin explicite, les autres restent indexés

## Boundaries

### CLI API of package `go` — modified

`harness check clean --target` existe déjà et sa sortie (un chemin par ligne) reste inchangée : boss Phase 1 et §Update la lisent. Le drapeau additif `--classify` classe chaque chemin modifié ; il signale aussi `unsafe <raison>` (HEAD détaché, fusion, rebase, cherry-pick ou revert en cours).

```
harness check clean [--target <epic|story path>] --classify
stdout: one line per dirty path, `<class> <path>`
  class: target (Compound document of the target)
       | epic:<slug> (Compound document of another epic, sibling stories included)
       | story:<slug> (Compound document of a story with no epic)
       | other (code, config, anything else)
exit: 0 clean, 1 dirty, 5 error (as today)
```

### CLI API of agent `rbc:boss` — modified

```
boss prepare [<target>] [with <path>, <path>]
  <target>: an epic or a story, resolved as boss Phase 2 Target; none: every epic
  epic target : commits `docs(<epic>): prepare`, then the update on the epic
  story target: commits `docs(<story>): prepare`, then the update on the story
  no target   : commits and report only, no update
report: commits, branch, then per epic: ready | blocked by <dependsOn> | pending RLOQ <keys>
```

Client code: Nicolas, ou boss lui-même en tête d'un run (atw : update seul ; pmf : prepare puis update).

## Décisions

- 2026-12-06 — `harness check clean --classify` est le drapeau de classement ; sa sortie sans le drapeau reste inchangée. Pourquoi : boss Phase 1 et §Update la lisent.
- 2026-12-06 — les chemins de code ne sont commités que confirmés par `with <chemin>, <chemin>`, par `git commit --only`. Pourquoi : les fichiers indexés par une autre session restent indexés.

## Documentation updates

- changé §prepare, §Input, §Commits, Phase 1 et §pmf in agents/boss.md
- créé l'entrée `prepare` in skills/compound-routine/references/ubiquitous-language.md
- changé les mots de boss in skills/compound-routine/SKILL.md
- changé `harness check clean` in go/internal/harness/README.md

## Dépendances

- Dep 1: boss-update — `boss prepare` lance `boss update` après ses commits.

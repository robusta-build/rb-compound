---
lastUpdate: '2026-12-06'
feature: boss-prepare
infix: BOSSPREPARE
status: ACTIVE
dependsOn: boss-update
reintegration: '2026-12-06'
---

# Story : boss prepare rend le dépôt prêt pour des runs de boss

## Story

En tant que Nicolas, je veux `boss prepare [<cible>]`, qui commite les documents Compound en attente, replie les réponses et rapporte l'état de chaque épique, afin que `boss atw` ou `boss pmf` démarre sur un arbre propre au lieu d'être refusé.

## Contexte & objectif

Proposer `boss atw` ne sert à rien si le dépôt n'est pas prêt : boss refuse de démarrer sur un arbre sale (`harness check clean`, Phase 1 de `agents/boss.md`). Les documents Compound modifiés à la main (réponses aux RLOQs, stories éditées) sont la cause courante.

`boss prepare` ne lance pas le pipeline. Il classe les fichiers suivis modifiés, commite ce qui est sûr, puis, avec une cible, lance `boss update` (story boss-update) sur elle. Sans cible, il commite et rapporte, sans update. Le classement est fait par le Go, pas jugé par l'agent. Les documents de la cible sont commités par prepare (`docs(<epic>): prepare`, ou `docs(<story>): prepare` pour une story) avant que `boss update` ne replie les réponses : l'édition à la main et le repli restent deux commits distincts.

Il commite sur la branche courante, quelle qu'elle soit, sans en changer : ni création ni fusion, et changer de branche emporterait des fichiers modifiés d'une autre session. HEAD détaché : boss s'arrête sans rien commiter, un commit y se perd facilement. Jamais de stash, checkout ni reset : le travail d'une autre session en parallèle ne doit pas disparaître, et au pire tout est dans l'historique Git.

Enchaînement : `boss atw` fait un `boss update` avant son run (déjà en place depuis boss-update) ; pmf fait prepare puis update.

Vocabulaire : `prepare` prend ici un seul sens, rendre le dépôt prêt pour boss. L'ancien `boss prepare` (carte de modules `roadmap.yaml`) est supprimé par `drop-roadmap-prepare` et ne revient pas. L'entrée du glossaire `ubiquitous-language.md` le dit en une ligne, pour que les 4 commentaires Go qui citent le design de `drop-roadmap-prepare` ne se lisent pas comme le nouveau `prepare`.

## Acceptance Criteria

- AC-BOSSPREPARE-1 : Given seuls des documents Compound de la cible sont modifiés, When `boss prepare <epic>` tourne, Then ils sont commités (`docs(<epic>): prepare`), puis `boss update` replie les réponses dans son propre commit, l'arbre est propre et le rapport nomme les commits
- AC-BOSSPREPARE-2 : Given des documents Compound d'autres épiques sont modifiés, When `boss prepare` tourne, Then un commit séparé par épique les enregistre et le rapport les nomme ; une story sœur de la cible compte comme document de son épique, pas de la cible ; une story sans épique a son propre commit, nommé d'après elle, et le rapport dit qu'elle n'a pas d'épique ; un document suivi supprimé (bulk consommé) est commité avec les documents de son épique
- AC-BOSSPREPARE-3 : Given un fichier de code ou de configuration est modifié, When `boss prepare` tourne, Then rien n'est commité pour ce fichier, boss s'arrête en listant les chemins et la relance qui les confirme, `boss prepare <epic> with <chemin>, <chemin>`, sans stash, checkout ni reset ; les documents Compound modifiés dans le même temps sont déjà commités et l'arrêt ne les défait pas
- AC-BOSSPREPARE-4 : Given boss s'est arrêté sur des fichiers de code, When Nicolas relance `boss prepare <epic> with <chemin>, <chemin>`, Then seuls ces chemins (pas de mot global `all`) sont commités avec le reste et les autres restent intacts ; un chemin non modifié est rapporté ignoré ; un chemin absent de la liste de l'arrêt n'est commité que s'il est modifié à cet instant, et le rapport le liste
- AC-BOSSPREPARE-5 : Given aucune cible, When `boss prepare` tourne, Then toutes les épiques sont traitées et le rapport donne pour chacune : prête, bloquée par `dependsOn` (avec la cause), RLOQs en attente (avec les clés) ; une épique à la fois bloquée et avec des RLOQs en attente montre les deux faits sur sa ligne
- AC-BOSSPREPARE-6 : Given `boss atw` ou pmf, When le run démarre, Then atw fait un `boss update` avant le run, pmf fait prepare puis update, et un arbre encore sale pour une autre raison garde le refus actuel
- AC-BOSSPREPARE-7 : Given les cas limites, When ils sont rejoués, Then arbre déjà propre : aucun commit, rapport seul ; fichier non suivi : ignoré ; épique bloquée : rapportée, jamais lancée ; branche courante quelle qu'elle soit : commit sur elle sans en changer, le rapport nomme la branche ; HEAD détaché : arrêt, rien commité, le rapport le dit ; fusion ou rebase en cours : arrêt, rien commité ; fichiers déjà indexés par une autre session : seuls les chemins classés sont commités, par chemin explicite, les autres restent indexés

## Boundaries

### CLI API of package `go` — modified

`harness check clean --target` existe déjà et sa sortie (un chemin par ligne) reste inchangée : boss Phase 1 et §Update la lisent. Un nouveau drapeau, additif, classe chaque chemin modifié. Le nom du drapeau et les étiquettes sont fixés par designman.

```
harness check clean --target <epic|story path> <classify flag>
stdout: one line per dirty path, `<class> <path>`
  class: target (Compound document of the target)
       | epic:<slug> (Compound document of another epic, sibling stories included)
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

## Documentation updates

- change §prepare, §Input, §Commits, Phase 1 et §pmf in agents/boss.md — why: la grammaire `boss prepare [<cible>]`, le commit sur toute branche et l'enchaînement avec `boss update`
- add l'entrée `prepare` in skills/compound-routine/references/ubiquitous-language.md — why: aucune n'existe ; sens unique, distinct de l'ancien `prepare` roadmap supprimé
- change les mots de boss in skills/compound-routine/SKILL.md, dont sa phrase de commit de §boss ("sur epic/<epic> ou feat/<story> seulement") — why: `boss prepare [<cible>]` commite sur la branche courante (D49)
- change `harness check clean` in go/internal/harness/README.md — why: le drapeau de classement et les étiquettes, sortie par défaut inchangée

## Dependencies

- Dep 1: boss-update — `boss prepare` lance `boss update` après ses commits.

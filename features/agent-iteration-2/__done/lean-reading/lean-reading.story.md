---
feature: lean-reading
infix: LEANREADING
status: DONE
statusDate: '2026-12-10'
commit: '6e517a1'
branch: 'epic/agent-iteration'
reintegration: '2026-12-08'
---
# Story : Lecture ciblée et Boss qui ne refait pas

## Story

En tant que Nicolas, je veux que les agents lisent par grep ou plage de lignes, chiffrent en ordres de grandeur et que boss ne revérifie pas, afin de réduire les tours et la taille du contexte.

## Contexte & objectif

Sur une autre epic (274 transcriptions de sous-agents), le contexte est rempli à 48 % par des `cat` et `sed` de fichiers entiers et à 32 % par des documents Compound relus ; le Boss revérifie ce que checkbot et tddman ont déjà vérifié. Les règles sont de la prose dans les fichiers d'agents, sans hook. L'extension de la règle de lecture à codebot, checkbot et reviewbot reste à décider après mesure.

## Livré

### Requirements

- R-LEANREADING-01: Phase 6 step 5 gains one sentence: once tddman's report holds a green checkbot and a Review, boss runs no test, compares no test output, and rereads neither the code, the tests nor the design those agents checked. It reads the report, and the entries named by `Review RLOQ:` by their keys (step 6 unchanged).
- R-LEANREADING-02: The same sentence keeps one exception: the human's request names a verification explicitly; boss makes it.
- R-LEANREADING-03: A red or absent checkbot, or a report without a Review, follows step 5 as written (BLOCKED, relaunch counted, `wip` after two retries, fix loop in atw); boss never checks the code itself in place of the relaunch.
- R-LEANREADING-04: §Sub-agent contract, bullet DONE: "The status alone is never trusted" stays; one clause adds that the trust goes to the report, and that a tddman report with a green checkbot is read per Phase 6 step 5, without a recheck.
- R-LEANREADING-05: No other passage of `agents/boss.md` changes.
- R-LEANREADING-21: §Gathering Context gains the reading rule of the `TddMan` block: Grep or line range for code and documents, whole read under 50 lines only, never `cat` nor a Read without limit on a larger file.
- R-LEANREADING-22: Step 1 of §Gathering Context ("Read the design file") reads the design by its sections, per R-LEANREADING-21.
- R-LEANREADING-23: Test output, the checkbot and reviewbot launches, and the final report are unchanged.
- R-LEANREADING-41: §Discovery of the project context gains the figure rule: orders of magnitude; no probe (a command run only to count, as `find | wc -l`, `wc -c` or a transcript count); a precise figure already in a document copied as written; a measurement made only when the human's request asks for it.
- R-LEANREADING-42: submit step 3 states that the condensation copies figures as written and corrects none.
- R-LEANREADING-61: §Hard Constraints gains the figure rule of R-LEANREADING-41, for the brainstorm; a precise figure of the story is cited as written.
- R-LEANREADING-81: Unchanged: `go/` (harness and tests), `agents/codebot.md`, `agents/checkbot.md`, `agents/reviewbot.md`, `agents/docman.md`, `hooks/`, `skills/`. `go test ./...` run in `go/` stays green.

### Acceptance Criteria

- AC-LEANREADING-1 : Given une story ou un brainstorm, When on cherche des chiffres, Then ce sont des ordres de grandeur ; aucune sonde n'est lancée pour mesurer, et submit ne corrige aucun chiffre.
- AC-LEANREADING-2 : Given tddman, When il lit un fichier de code ou de document, Then il passe par grep ou par une plage de lignes ; un fichier de quelques lignes peut être lu en entier, un gros fichier jamais par `cat`.
- AC-LEANREADING-3 : Given un run où checkbot est vert et tddman a terminé, When boss reprend la main, Then il ne relance pas les tests, ne compare pas leurs sorties et ne relit pas les documents déjà vérifiés ; un checkbot rouge ou absent suit les règles existantes.
- AC-LEANREADING-4 : Given les cas limites, When ils sont rejoués, Then un chiffre précis déjà présent reste tel quel ; une vérification demandée explicitement par l'humain est faite ; un checkbot vert sans Review relance tddman et boss ne vérifie pas lui-même ; aucun test n'est modifié.

## Boundaries

Aucune API touchée : des fichiers de prose du plugin (agents).

## Décisions

- 2026-12-08 — docman a élagué les passages posés par l'implémentation (`boss.md`, `bsman.md`, `storyman.md`), sans changer les règles. Why: une règle dite une fois, par renvoi ailleurs.

## Documentation updates

- changé `agents/boss.md` — pas de revérification de ce que checkbot et tddman ont vérifié (§Contrat des sous-agents, étape 5)
- changé `agents/tddman.md`, `agents/storyman.md` et `agents/bsman.md` — lecture par grep ou plage de lignes ; ordres de grandeur, sans sonde

## Dependencies

- lean-epic : SUBMITTED, lifted

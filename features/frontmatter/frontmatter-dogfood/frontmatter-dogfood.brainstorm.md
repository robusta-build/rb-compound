---
lastUpdate: '2026-11-28'
feature: frontmatter-dogfood
infix: FRONTDOGFOOD
---

# Brainstorm : Les `features/` de rb-compound passent au frontmatter

Participants : bsman (autonomous)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Decision (autonomous):** for review.

Source : `features/frontmatter/frontmatter-dogfood/frontmatter-dogfood.story.md`. Contrat : `skills/compound-routine/references/frontmatter.md`.

Mesures faites sur le dépôt, `migrate --dry-run` seul (aucun fichier touché), cible par cible :

- `features/__done` : 95 would write ; `features/frontmatter` : 22 (+ 1 unchanged, la story de cette feature, qui porte déjà son frontmatter) ; `features/fixman` : 2 ; `features/open-questions` : 1 ; `features/storyman` : 1. Total 121, 0 conflit.
- `git ls-files` compte aussi 121 documents `.epic/.story/.design/.brainstorm/.fix` commités : le compte par dossier colle au compte git. Les 144 de la story contiennent les 23 fichiers de `features/bulker/` et `features/harness*/` (un `--dry-run` sur `features/harness` seul en annonce 8).
- 31 brainstorms, 39 designs, 42 stories, 6 epics, 3 fix. Aucun fichier CRLF, aucun `.bulk.md` ni `.prd.md` commité dans les cinq dossiers.
- Statuts vus : 36 `IMPLEMENTED`, 8 `DONE`, 5 `LANDED`, 24 `SUBMITTED`, 5 `APPROVED`, `ACTIVE`, `DRAFT`, `OPEN`, `CLOSED`. Seize lignes de statut portent un reste hors grammaire (`validated by the human…`, deux commits dans deux dépôts) : elles deviennent une ligne `Status note:`.

---

## Challenge des Acceptance Criteria

- AC-FRONTDOGFOOD-1 : testable (`git diff` par fichier), métier. Insuffisant sur deux points : « chacun » ne dit pas le nombre attendu (121, mesuré) ; « le diff se limite à l'en-tête » doit admettre les lignes `Status note:`, ajoutées dans l'en-tête. Verdict : à préciser.
- AC-FRONTDOGFOOD-2 : testable (somme de contrôle avant/après des 23 fichiers, `git status --short` identique). Verdict : bon. Le dossier `features/frontmatter/frontmatter-dogfood/`, non commité lui aussi, est dans un dossier migré : il doit rester inchangé (il porte déjà son frontmatter).
- AC-FRONTDOGFOOD-3 : testable mais l'attendu est calculable d'avance. Erreurs prévisibles de `check` après migration, toutes sur des clés que le document n'a jamais eues : `features/storyman/storyman.story.md` sans `infix`, trois brainstorms sans `lastUpdate` (`bootstrap-skill`, `session-hook`, `relevant-oq`). Une erreur d'une autre nature existe : voir Gap-FRONTDOGFOOD-2. Verdict : testable, à compléter par la liste attendue.
- AC-FRONTDOGFOOD-4 : testable (second run, `0 would write`, exit 0). Verdict : bon.
- AC-FRONTDOGFOOD-5 : « les mêmes statut, infix et epic » : un statut composite est éclaté en `status` + `statusDate` + `commit` + `branch`, donc « même statut » se lit sur le mot. Les lecteurs (nxt, hook, bulker) lisent le frontmatter d'abord : le test est de lancer chacun avant et après et de comparer. Verdict : à préciser (le mot du statut), et lié à Gap-FRONTDOGFOOD-2 pour `epic`.
- AC-FRONTDOGFOOD-6 : quatre assertions dans un critère. Le conflit n'existe pas sur ce dépôt (0 mesuré) et le CRLF non plus (0 fichier) : ces deux cas ne se rejouent que sur des fichiers de test, pas sur le projet. Verdict : testable, mais à découper et à situer (tests du programme, pas dogfood).

Cas limites métier proposés à storyman :

- Given un document de `features/__done/` dont la story est `LANDED`, When la migration tourne, Then `status: LANDED` est écrit tel quel et `nxt` le range comme avant (couvert par AC-6, à citer dans AC-5).
- Given l'état git des dossiers cibles non propre (une modification non commitée dans `features/__done`), When la migration est lancée, Then Nicolas est arrêté avant le run, le diff git ne distinguant plus la migration du reste. Dep 2 le dit mais aucun AC ne le teste.
- Given le dossier non commité `features/frontmatter/frontmatter-dogfood/` dans un dossier migré, When `migrate features/frontmatter` tourne, Then ses fichiers sont inchangés (ils portent déjà un frontmatter).
- Given un document dont l'en-tête porte un statut composite avec reste, When il est migré, Then le reste est conservé dans une ligne `Status note:` : rien de ce que Nicolas avait écrit n'est perdu.
- Given un second `migrate` après un nouveau document écrit à l'ancienne par un agent d'une autre machine, When il tourne, Then seul ce document est écrit.

---

## 1. Product Role

Problème : le dépôt qui porte le standard doit le suivre, et la migration doit être éprouvée sur un vrai projet avant les autres machines.

Décision (autonome) : la story est une opération sur les documents, sans code livré : un run encadré de `migrate`, un `check`, un rapport. Ce n'est pas un chantier d'outil : toute anomalie du programme part en fix ou en story du programme, pas en retouche ici.

Rationale : l'AC-3 demande de rapporter, pas de réparer ; le programme est livré et ne doit pas changer.

---

## 2. Target Audience

Décision (autonome) : Nicolas seul, sur macOS, depuis ce dépôt. Les agents et hooks sont des lecteurs indirects (AC-5).

Rationale : les autres machines viennent après, avec l'expérience de ce run.

---

## 3. Core Problem

Problème : 121 documents portent des lignes grasses ; les lecteurs lisent le frontmatter d'abord, le repli gras reste en place. Tant que le dépôt n'est pas migré, la preuve que `migrate` tient sur un vrai projet manque, et le repli ne peut pas être retiré un jour.

Options considérées :
- Migrer à la main ou par agent : coût élevé, déjà écarté par l'epic.
- `migrate features` d'un coup : touche les dossiers de l'autre épique.
- `migrate` dossier par dossier : retenu par la story.

Décision (autonome) : dossier par dossier, cinq runs (`__done`, `frontmatter`, `fixman`, `open-questions`, `storyman`), chacun précédé de son `--dry-run`.

Rationale : aucune option à ajouter au programme, la cible reste commitée donc le diff git est le retour arrière.

---

## 4. Unique Value Proposition

Décision (autonome) : la valeur est la preuve : 121 vrais documents, d'âges et de formes variés (dix statuts, composites avec reste, `__done` imbriqué), plus larges que les jeux de test du programme.

Rationale : une migration éprouvée sur ses propres documents est la seule recette crédible pour les autres machines.

---

## 5. Functional Scope

Dans le périmètre :
- les 121 documents commités des cinq dossiers ;
- le `check` des cinq dossiers et le rapport des erreurs restantes ;
- la vérification que nxt, le hook et bulker lisent les mêmes valeurs.

Hors périmètre :
- `features/bulker/`, `features/harness*/`, `.bulk.md`, `.prd.md`, les autres fichiers (`.idea.md`, `.inventory.md`, scripts) ;
- toute correction à la main des erreurs de `check` ;
- tout changement du programme ou du schéma ;
- le retrait du repli gras (épique dédiée) ;
- les autres projets et machines.

Décision (autonome) : tel quel.

Rationale : conforme à la story et à l'epic.

---

## 6. Core Features

Feature : migration encadrée des cinq dossiers

Capacité : pour chaque dossier, `--dry-run`, contrôle du compte, run réel, relecture du diff.

Acceptance Criteria : AC-FRONTDOGFOOD-1, AC-FRONTDOGFOOD-2, AC-FRONTDOGFOOD-4, AC-FRONTDOGFOOD-6.
- Proposé à storyman : Given la story LANDED, When elle est migrée, Then `status: LANDED` et son `statusDate`/`commit` sont écrits tels quels.
- Proposé à storyman : Given 121 documents attendus, When les cinq runs ont fini, Then la somme des `written` vaut 121 et un second jeu de runs vaut 0.

Approche de test : avant/après sur `git diff --stat` (seules des lignes d'en-tête changent, `git diff` par fichier hors ligne `Status note:` n'ajoute que des lignes `---`/clés et ne retire que des lignes grasses), somme de contrôle des 23 fichiers de l'autre épique, second run à 0.

---

Feature : contrôle et rapport

Capacité : `check` sur les cinq dossiers, liste des erreurs attendues, rapport à Nicolas.

Acceptance Criteria : AC-FRONTDOGFOOD-3.
- Proposé à storyman : Given la migration finie, When `check` tourne, Then ses seules erreurs sont les quatre clés absentes listées (un `infix` de story, trois `lastUpdate` de brainstorm) et celles de Gap-FRONTDOGFOOD-2.

Approche de test : comparer la sortie de `check` à la liste attendue, mot pour mot.

---

Feature : lecteurs avant/après

Capacité : nxt, hook et bulker lus avant et après la migration sur le même état.

Acceptance Criteria : AC-FRONTDOGFOOD-5.
- Proposé à storyman : Given `nxt` lancé avant la migration, When il est relancé après, Then sa sortie est identique, ligne pour ligne.

Approche de test : capturer la sortie de nxt, du hook `SessionStart` (`go/bin/rb-compound hook`) et de `bulker` (lecture de l'infix) avant, puis après, `diff` vide. Le dépôt n'a que les documents comme entrée : la comparaison se fait sur l'état git du jour.

---

## 7. Critical Edge Cases

- Un document non commité dans un dossier migré (cette feature elle-même) : inchangé car il porte déjà son frontmatter ; sinon il serait migré.
- État git non propre avant le run : arrêt (Dep 2).
- Statut composite avec reste (16 cas) : ligne `Status note:`.
- Marqueur `**Epic :**` dans une story ou un brainstorm (5 cas) : clé inconnue pour le schéma, voir Gap-FRONTDOGFOOD-2.
- Document déjà frontmatter plus marqueurs gras de valeur différente : conflit, 0 mesuré.
- CRLF, BOM : 0 fichier concerné, couvert par les tests du programme seulement.
- Racine du projet Claude à `~` (ni `CLAUDE.md` ni `.claude`) : la cible est dans la racine, exit 2 écarté ; les chemins du rapport sont relatifs à `~` (`.herdr/worktrees/...`).

Décision (autonome) : les cas ci-dessus sont rejoués en `--dry-run` et au `check`, sans rien corriger à la main.

Rationale : AC-3 demande de rapporter.

---

## 8. Non-Functional Constraints

- Sécurité des données : aucun fichier hors des cinq dossiers n'est écrit ; le retour arrière est `git checkout` des fichiers listés.
- Coût et durée : secondes, une seule machine.
- Conformité : néant.

Décision (autonome) : aucune sauvegarde ajoutée ; git suffit.

Rationale : cibles commitées (Dep 2).

---

## 9. External Dependencies

- Le binaire `go/bin/rb-compound`, sous-commande `frontmatter`, livré (commit 27767bf), exécuté sur macOS.
- git, pour l'état propre et le retour arrière.

Décision (autonome) : aucune autre.

Rationale : le programme est autonome.

---

## 10. Major Risks

- Un `migrate features` lancé par réflexe écrit dans les dossiers de l'autre épique. Parade : dossier par dossier, somme de contrôle avant/après des 23 fichiers.
- Une anomalie du programme sur un vrai document (par exemple un statut hors set). Parade : diff relu, anomalie rapportée, jamais corrigée ici.
- Un lecteur qui lit mal le frontmatter migré. Parade : comparaison avant/après de nxt, hook et bulker.
- Le diff de 121 fichiers est long à relire. Parade : `git diff --stat` d'abord, puis un contrôle automatique « seules les lignes en tête changent ».

Décision (autonome) : ces parades suffisent.

Rationale : le retour arrière est gratuit.

---

## 11. Boundaries

Aucune API créée ni modifiée. La story utilise la CLI API de package `frontmatter` livrée, grepée dans `go/internal/frontmatter` (`Migrate`, `Check`, `Parse`, `Stringify`) :

```
  Arrow = depends on. Zoom: package. Nothing changes.

  Nicolas (shell)
      │ CLI
      ↓
  package `frontmatter` (Go)      ← unchanged
      │ writes only
      ↓
  features/{__done,frontmatter,fixman,open-questions,storyman}
```

### CLI API of package `frontmatter` — unchanged

Client code : Nicolas, dossier par dossier.

```
rb-compound frontmatter migrate <dossier> [--dry-run] [--json]
rb-compound frontmatter check <dossier> [--json]
exit : 0 succès, 1 usage, 2 cible hors du projet Claude, 3 conflit ou illisible, 4 échec d'écriture
```

Frontière non dessinable : aucune. La frontière à protéger est organisationnelle (les 23 fichiers de l'autre épique), pas une API.

---

## Open Questions & Gaps

---

## Next Steps

- `rb-compound:storyman update frontmatter-dogfood avec brainstorm` : intégrer les précisions d'AC-1, AC-3, AC-5, AC-6 et les cinq cas limites, arbitrer Gap-FRONTDOGFOOD-2.
- `designman` : fixer l'ordre des cinq runs, la liste des erreurs attendues de `check` et la procédure de comparaison avant/après de nxt, du hook et de bulker.

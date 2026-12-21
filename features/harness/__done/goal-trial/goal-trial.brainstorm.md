# Brainstorm : Essai de /goal sur une épique rejouée en ATW

Date : 2026-11-28
Participants : bsman (autonomous)
**Infix :** GOALTRIAL
Source : [goal-trial.story.md](goal-trial.story.md)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Decision (autonomous):** for review.

Sources lues : l'épique `harness`, `plan-action-boss.md` (étape 3 de l'ordre conseillé, section hook d'arrêt), `harness-baseline.report.md`. Rien de B2 à B4 n'est livré à ce jour : l'épique dit « Rien n'est livré ». L'essai ne peut donc pas être lancé avant B4 ; ce brainstorm prépare sa forme.

---

## Acceptance Criteria challenge

Verdicts :

- AC-GOALTRIAL-1 : testable, en langage métier. Insuffisant sur un point : le texte exact de la condition donnée à `/goal` doit figurer dans le compte rendu, sinon le résultat n'est pas rejouable. Proposé à storyman : ajouter « et le compte rendu cite la condition mot pour mot ».
- AC-GOALTRIAL-2 : testable. Piège : la mesure de départ compte 64 questions sur 65 en canal fichier (entrées RLOQ), invisibles de l'évaluateur de `/goal`, qui ne lit que la conversation. Le relevé doit donc porter sur le clone rejoué (entrées écrites) et pas seulement sur le transcript. Proposé à storyman : « les questions sont relevées dans le transcript et dans les fichiers du clone ».
- AC-GOALTRIAL-3 : testable. La baseline a déjà établi que le Boss, sous-agent, n'appelle jamais l'outil de question ; l'essai confirme ou infirme sur sa propre session. Suffisant.
- AC-GOALTRIAL-4 : testable (présence de « non testé » et du renvoi). Suffisant.
- AC-GOALTRIAL-5 : testable, mais la recommandation repose sur un seul rejeu non déterministe. Proposé à storyman : « le compte rendu dit combien de rejeux la fondent ».
- AC-GOALTRIAL-6 : trop dense, quatre cas dans un critère, et deux ne se provoquent pas à volonté (limite de huit continuations, évaluateur trompé). Proposé à storyman : « chaque cas est dit observé, non atteint, ou impossible à provoquer ; jamais supposé ».
- AC-GOALTRIAL-7 : testable par diff. Suffisant.

Cas limites métier que les AC manquent, proposés à storyman :

- Given les lots B2 à B4 non tous livrés, When l'essai est demandé, Then le compte rendu dit « essai non lancé » et nomme le lot manquant (le dernier cas d'AC-6 couvre l'épique absente, pas le texte non réécrit).
- Given `/goal` indisponible dans la session choisie (mode non interactif, réglage managé), When l'essai est lancé, Then le compte rendu dit « /goal indisponible », avec la raison relevée, et ne conclut pas sur le jugement du Boss.
- Given que le Boss pose une question à travers la session appelante (relais) plutôt qu'en propre, When le compte rendu la décrit, Then le canal dit « relais » et précise si l'évaluateur de `/goal` l'a vue.
- Given l'évaluateur laisse passer un arrêt sans motif numéroté, When le compte rendu conclut, Then l'arrêt est classé « hors liste » et compté comme un échec de `/goal`, pas du Boss.

---

## 1. Product Role

**Problem:** Savoir ce que `/goal` tient sans code, avant de poser B6 et B7.

**Decision (autonomous):** L'essai est une mesure jetable qui produit un compte rendu. Il n'est ni un livrable du harnais, ni un test automatisé, ni une préfiguration du hook.

**Rationale:** La story l'écrit : aucun fichier du plugin ne change.

---

## 2. Target Audience

**Problem:** Qui lit le compte rendu.

**Decision (autonomous):** Nicolas seul, puis epicman et designman de `harness-mechanics` qui reprennent la recommandation pour atw-state-file et atw-stop-hook.

**Rationale:** Le compte rendu alimente un choix d'architecture, pas un utilisateur final.

---

## 3. Core Problem

**Problem:** Le plan hésite entre un hook `command` déterministe et `/goal`, jugé par un petit modèle sur la conversation seule. La baseline ajoute un fait : 64 questions sur 65 passent par des fichiers, hors de portée de tout hook `Stop` et de l'évaluateur. Le vrai risque de `/goal` est donc moins un jugement faux qu'une cécité structurelle.

**Decision (autonomous):** L'essai teste deux choses séparées : (a) le Boss va-t-il au bout avec une condition portée par la conversation, (b) quelles sorties de route l'évaluateur n'a pas pu voir.

**Rationale:** Séparer (a) de (b) évite de lire « le Boss a fini » comme « `/goal` a gardé ».

---

## 4. Unique Value Proposition

**Problem:** Pourquoi essayer `/goal` plutôt que livrer directement le hook `command`.

**Decision (autonomous):** Une session sans code dit ce que le texte réécrit (B2 à B4) obtient déjà seul, donc la part que le code doit encore tenir.

**Rationale:** Le coût de l'essai est une session ; l'erreur évitée est un hook trop gros ou mal ciblé.

---

## 5. Functional Scope

**In:**
- Un rejeu de l'épique retenue (compound-plugins-epic, ancre de rejeu de la baseline) avec `/goal` et une condition fixée.
- Relevé des questions, des arrêts, des continuations, depuis des pièces brutes.
- Un compte rendu.

**Out:**
- `allowManagedHooksOnly` (écrit « non testé », renvoi à Gap-HARNESS-3).
- Tout fichier du plugin, tout hook, tout fichier d'état.
- Un jugement par le Boss de sa propre réussite.

**Decision (autonomous):** Périmètre ci-dessus.

**Rationale:** C'est celui de la story, sans ajout.

---

## 6. Core Features

### Feature: Rejeu en session sans surveillance

**Capability:** Une session ATW lancée par `claude -p`, plugin chargé depuis le worktree (`--plugin-dir`), dans un clone jetable de l'ancre de rejeu, avec une condition `/goal` fixée et un plafond de dépense. Transcript complet en `stream-json`.

**Acceptance Criteria:** AC-GOALTRIAL-1, AC-GOALTRIAL-6 (verdicts ci-dessus)
- Proposed to storyman : Given `/goal` indisponible en mode non interactif, When l'essai est lancé, Then le compte rendu dit « /goal indisponible » et le rejeu passe à Nicolas au clavier.

**Test Approach:** Le transcript `stream-json` est la pièce brute ; le compte rendu en cite les lignes, pas un récit.

---

### Feature: Relevé et classement des questions

**Capability:** Compter les questions du transcript et des fichiers du clone (entrées `Rloq: true` sans Resolution), les classer avec la grille de la baseline, dire le canal et la visibilité pour un hook `Stop`.

**Acceptance Criteria:** AC-GOALTRIAL-2, AC-GOALTRIAL-3
- Proposed to storyman : voir verdict AC-2 (fichiers du clone inclus).

**Test Approach:** Réutiliser `baseline.go extract` sur le transcript du rejeu, si l'outil lit ce format ; sinon relevé à la main, dit tel quel. Comparaison chiffrée avec les totaux de la baseline (65 questions, 57 décisions à trancher).

---

### Feature: Compte rendu et recommandation

**Capability:** `goal-trial.report.md` : condition citée, issue (livré, arrêt avec numéro, hors liste), chiffres, canaux, cas limites, « non testé » pour `allowManagedHooksOnly`, recommandation (hook `command`, `/goal`, ou les deux) et ce que `/goal` n'a pas tenu.

**Acceptance Criteria:** AC-GOALTRIAL-4, AC-GOALTRIAL-5, AC-GOALTRIAL-7

**Test Approach:** Relecture contre les sept AC ; `git diff --stat` sans fichier de `agents/`, `skills/`, `hooks/`, `harness/`.

---

## 7. Critical Edge Cases

Voir la section Acceptance Criteria challenge. S'y ajoutent :

- Le Boss, sous-agent, rend un texte de fin que la session principale juge : l'évaluateur de `/goal` ne voit que la session principale. Un Boss bloqué dans son propre sous-agent n'est pas distingué d'un Boss qui a fini. Le compte rendu note cette cécité.
- L'ancre de rejeu est un commit d'un autre dépôt (`~/.claude`) : le rejeu y touche des fichiers de configuration réels si on le lance sur place.

**Decision (autonomous):** Le rejeu tourne dans un clone, jamais sur place (OQ-GOALTRIAL-5).

**Rationale:** Le Boss écrit, commit et pourrait pousser.

---

## 8. Non-Functional Constraints

- Coût : un rejeu d'épique complet est la dépense principale de l'essai ; un plafond `--max-budget-usd` le borne (OQ-GOALTRIAL-4).
- Sécurité : clone sans remote, aucun push possible.
- Confidentialité : le transcript contient du contenu du dépôt de config ; le compte rendu cite des extraits courts, comme la baseline.

**Decision (autonomous):** Plafond de dépense et isolation obligatoires.

**Rationale:** Une session ATW lancée seule est le cas où une erreur coûte sans que personne regarde.

---

## 9. External Dependencies

- Claude Code (`claude -p`, `--plugin-dir`, `--max-budget-usd`, `--output-format stream-json` existent dans la version installée, 2.1.332) ; reste à vérifier que `/goal` s'exécute en mode non interactif.
- harness-baseline : ancre de rejeu, grille, `baseline.go`.
- B2 à B4 : texte du Boss réécrit.

**Decision (autonomous):** L'essai échoue proprement (« non lancé ») plutôt que de rejouer sur l'ancien texte.

**Rationale:** Dep 2 de la story : l'essai mesure le texte réécrit.

---

## 10. Major Risks

- Un seul rejeu, non déterministe : la recommandation est un indice (OQ-GOALTRIAL-6).
- Une condition trop souple : l'évaluateur déclare fini trop tôt ; trop stricte : le Boss boucle jusqu'au plafond.
- L'essai se lit comme un test de réussite du Boss et non de `/goal`.
- `/goal` indisponible en `-p` : l'essai bascule vers Nicolas au clavier, coût humain non nul.

**Decision (autonomous):** Le compte rendu sépare toujours ce que l'évaluateur a vu de ce que le Boss a fait.

**Rationale:** C'est la distinction que le choix du hook doit exploiter.

---

## 11. Boundaries

Aucune API du plugin n'est touchée ou créée. L'essai consomme deux boundaries existantes et n'écrit qu'un document.

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: what the trial reads. Nothing points into the trial.

  document `goal-trial.report.md`   [new]
      │ reads
      ├──────────────→ CLI `claude`   (-p, /goal, --plugin-dir)
      ├──────────────→ package `harness-baseline`   (baseline.go extract,
      │                 replay anchor, grid)
      └──────────────→ plugin `rb-compound`   (read only, B2 to B4 text)
```

Noms réels relevés : `harness-baseline/baseline.go`, `harness-baseline.judgement.json`, `harness-baseline.questions.json`. Aucun nom nouveau dans le code.

**Decision (autonomous):** Pas de boundary à dessiner au-delà de ce croquis.

**Rationale:** Un compte rendu n'expose aucune API.

---

## Open Questions & Gaps

---

## Next Steps

- `rb-compound:storyman update goal-trial avec brainstorm` : reprendre les propositions de l'AC challenge (condition citée, relevé dans les fichiers du clone, nombre de rejeux, statut des cas limites, essai non lancé, `/goal` indisponible, relais, arrêt hors liste) ; supprimer les entrées de ce brainstorm une fois pliées.
- Attendre B4 (stop-list, decision-register, atw-instructions, rloq-atw, reintegration-steps) avant tout lancement : l'essai n'a pas de sens sur l'ancien texte.
- Avant le lancement, vérifier que `/goal` s'exécute avec `claude -p` ; sinon passer à Nicolas au clavier.

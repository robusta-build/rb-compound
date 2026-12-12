---
feature: project-config
infix: PROJECTCONFIG
---

# Brainstorm : `rbc.yaml`, les niveaux des agents et les défauts du harnais par projet

Participants: bsman (autonomous)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Décision (autonome):** for review.

Source: `features/agent-iteration-3/project-config/project-config.story.md`.

---

## Acceptance Criteria challenge

- AC-PROJECTCONFIG-1: testable (README et gabarit lus, `config init` sans écrasement). Suffisant. Le gabarit « porte les niveaux proposés » est vérifiable en comparant les commentaires aux trois groupes du story.
- AC-PROJECTCONFIG-2: testable pour le message unique via le fichier témoin. Le « chacun tourne sur le modèle de l'agent principal » n'est observable que par le frontmatter `model: inherit` sans `effort`; le verdict porte sur le frontmatter, pas sur le runtime. Langage métier correct.
- AC-PROJECTCONFIG-3: testable et complet sur les trois familles d'erreur. Manque: un `rbc.yaml` vide ou non YAML (voir proposition 1).
- AC-PROJECTCONFIG-4: testable. Le texte « ou `session` pour un agent sans entrée » ne dit pas ce que `show` affiche pour le modèle: le nom `session`, pas une valeur résolue (le Go ne connaît pas le modèle de la session).
- AC-PROJECTCONFIG-5: testable (trois niveaux de priorité). Demande un cas par clé: un flag absent, `rbc.yaml` absent.
- AC-PROJECTCONFIG-6: testable sur le contexte injecté; l'application par le lanceur n'est pas prouvable (contrainte posée). Le critère « `agents/boss.md` ne grossit pas » est vérifiable par diff.
- AC-PROJECTCONFIG-7: bon filet de cas limites, mais regroupe six assertions: à scinder en scénarios à l'étape de tests.

Cas limites métier proposés à storyman:

1. Given un `rbc.yaml` vide ou qui n'est pas du YAML, When `rbc config check` tourne, Then sortie non nulle qui dit que le fichier est illisible; un fichier vide vaut absent.
2. Given un `rbc.yaml` qui ne fixe que le modèle d'un agent, When on demande les valeurs effectives, Then le modèle vient de `rbc.yaml` et l'effort reste `session`, chaque champ avec sa propre source.
3. Given un `rbc.yaml` qui fixe `fable` pour bsman alors que la session tourne sur un autre modèle, When bsman est lancé, Then l'effort de la session ne lui est pas appliqué (AC-7) et seul l'effort de `rbc.yaml`, s'il existe, compte; sans effort dans `rbc.yaml`, l'agent prend l'effort par défaut de son modèle.
4. Given un projet dont l'utilisateur a déjà un `rbc.yaml`, When il lance `rbc config init`, Then rien n'est écrit et la sortie est non nulle.
5. Given le plugin mis à jour après une première session, When une nouvelle session démarre, Then le message de bienvenue ne revient pas, tant que `${CLAUDE_PLUGIN_DATA}` survit à la mise à jour.
6. Given un `rbc.yaml` modifié au milieu d'une session, When un sous-agent démarre, Then la table injectée au SubagentStart reflète le fichier courant, pas celui du début de session.
7. Given un `rbc.yaml` qui nomme un agent du plugin renommé ou supprimé, When on le valide, Then la clé est refusée comme agent inconnu et nommée.

---

## 1. Product Role

Problem: les niveaux des agents et les défauts du harnais sont figés par le plugin; un projet ne peut rien régler.

Décision (autonome): `rbc.yaml` est un fichier de valeurs typées lues et validées par `rbc`, rien d'autre. Il n'est ni un fichier de prose (CLAUDE.md garde ce rôle) ni un mécanisme d'application: le harnais ne vérifie jamais le niveau sous lequel un agent tourne.

Rationale: contrainte posée par Nicolas, et un fichier typé est le seul que Go prouve.

---

## 2. Target Audience

Décision (autonome): Nicolas et les utilisateurs de Compound qui écrivent des projets avec le plugin; ils connaissent Claude Code, pas le format de `rbc.yaml`. Le gabarit commenté est leur documentation.

Rationale: l'utilisateur décommente ce qu'il veut, sans lire la doc.

---

## 3. Core Problem

Problem: des besoins de projets opposés (opus partout sur un projet exigeant, haiku sur un projet sobre, huit tours de fix) sans fork du plugin.

Décision (autonome): une surcharge par projet des niveaux d'agents et des clés du harnais, avec « suivre la session » comme défaut.

Rationale: le défaut zéro-configuration supprime la dérive entre le plugin et la session.

---

## 4. Unique Value Proposition

Options considérées:
- CLAUDE.md: aucune validation, rien ne le prouve.
- Variables d'environnement Claude Code (`CLAUDE_CODE_SUBAGENT_MODEL`): globales, pas par agent.
- `rbc.yaml`: par agent, validé, lisible par le harnais.

Décision (autonome): `rbc.yaml`.

Rationale: seul levier à la fois par projet, par agent et vérifiable en syntaxe.

---

## 5. Functional Scope

Dans le périmètre: format de `rbc.yaml`, `rbc config check|show|init`, gabarit commenté, résolution flag > `rbc.yaml` > défaut dans `harness write`, injection de la table par le hook, message de bienvenue unique, frontmatter des agents en `model: inherit`.

Hors périmètre: vérifier ou imposer le niveau d'un agent, `rbc config update`, fixer une version de modèle (l'appel d'Agent n'accepte que des alias), un `rbc.yaml` global à la machine, un fichier de surcharge par développeur.

Décision (autonome): le périmètre ci-dessus.

Rationale: la story le pose; le global et le local sont de l'extension sans besoin énoncé.

---

## 6. Core Features

### Feature: Format et validation de `rbc.yaml`

Capability: lire, valider (agents connus, alias de modèle, efforts, clés du harnais) et refuser tout `rbc.yaml` invalide en entier.

Acceptance Criteria: AC-PROJECTCONFIG-3, AC-PROJECTCONFIG-7 (cas « jamais appliqué à moitié »)
- Proposed to storyman: Given un fichier vide ou non YAML, When `config check` tourne, Then sortie non nulle; un fichier vide vaut absent.

Test Approach: tests unitaires Go table-driven (clé inconnue, alias faux, effort faux, fichier vide); un test par code de sortie.

---

### Feature: Gabarit et `rbc config init`

Capability: écrire à la racine le gabarit commenté (niveaux proposés en commentaires), sans écraser.

Acceptance Criteria: AC-PROJECTCONFIG-1
- Proposed to storyman: Given un `rbc.yaml` existant, When `config init` tourne, Then le fichier est inchangé et la sortie non nulle.

Test Approach: test Go sur répertoire temporaire; vérifier que le gabarit, une fois décommenté en entier, passe `config check`.

---

### Feature: Valeurs effectives (`rbc config show`)

Capability: une ligne par agent et par clé du harnais, valeur et source.

Acceptance Criteria: AC-PROJECTCONFIG-4
- Proposed to storyman: Given un `rbc.yaml` qui fixe le modèle seul, When `config show` tourne, Then le modèle a pour source `rbc.yaml` et l'effort `session`.

Test Approach: test de sortie texte avec cas absent, partiel, complet.

---

### Feature: Priorité dans `harness write`

Capability: flag, puis `rbc.yaml`, puis défaut intégré, pour settings, delivery, budgets et budget du replay.

Acceptance Criteria: AC-PROJECTCONFIG-5, AC-PROJECTCONFIG-7 (`hookRelaunches` change aussi le budget de refus de reviewbot)

Test Approach: tests Go du harnais sur les trois sources; test d'intégration `harness write` avec un `rbc.yaml` de budget.

---

### Feature: Injection de la table et message de bienvenue

Capability: `rbc hook` injecte la table des agents surchargés (SessionStart, SubagentStart), rien sans surcharge; le message de bienvenue une seule fois.

Acceptance Criteria: AC-PROJECTCONFIG-2, AC-PROJECTCONFIG-6
- Proposed to storyman: Given un `rbc.yaml` modifié en cours de session, When un sous-agent démarre, Then la table injectée est celle du fichier courant.

Test Approach: tests Go du hook sur la sortie JSON; test avec `${CLAUDE_PLUGIN_DATA}` temporaire (deux appels, un seul message). L'application par le lanceur n'est pas testée (contrainte posée).

---

### Feature: Frontmatter `model: inherit`

Capability: les agents suivent la session par défaut.

Acceptance Criteria: AC-PROJECTCONFIG-1, AC-PROJECTCONFIG-2

Test Approach: contrôle automatisé du frontmatter de `agents/*.md` (aucune ligne `effort`, `model: inherit`).

---

## 7. Critical Edge Cases

Voir la section « Acceptance Criteria challenge », propositions 1 à 7. Le plus risqué: la table injectée dérive du fichier si elle est mise en cache (proposition 6).

Décision (autonome): le hook relit `rbc.yaml` à chaque événement.

Rationale: un fichier de quelques lignes, aucune raison de cache.

---

## 8. Non-Functional Constraints

- Sécurité: le fichier ne porte aucun secret; `rbc` ne lit que `rbc.yaml` à la racine du projet.
- Coût: un modèle plus fort par projet coûte plus; c'est le choix de l'utilisateur, le harnais n'impose rien.
- Performance: le hook lit un petit fichier; négligeable.
- Conformité: aucune.

Décision (autonome): aucune contrainte nouvelle hors lecture stricte et refus d'un fichier invalide.

Rationale: le fichier reste un réglage, sans surface de risque.

---

## 9. External Dependencies

- Claude Code: alias de modèle de l'appel d'Agent, valeurs d'effort, ordre de priorité des variables, absence de hook d'installation.
- Bibliothèque YAML en Go.

Décision (autonome): une bibliothèque YAML maintenue, en mode strict (clés inconnues refusées).

Rationale: la validation des clés inconnues est une exigence de l'AC-3.

---

## 10. Major Risks

- Le lanceur oublie de passer `model` et `effort`: la surcharge est ignorée sans trace. Accepté: contrainte posée, la prose de la routine et la table injectée sont le seul levier.
- Claude Code change les alias ou les valeurs d'effort: le validateur refuse un fichier valable. Le jeu d'alias vit à un seul endroit du code.
- Le frontmatter `inherit` hérite d'un modèle faible de la session sur des agents exigeants: choix de Nicolas.

Décision (autonome): ces risques sont acceptés et rendus lisibles par `config show`.

Rationale: pas de contrôle possible sans contredire la contrainte posée.

---

## 11. Boundaries

```likec4
specification {
  element module
  element external
  tag modified
}
model {
  launchers = external 'main session, boss, tddman, storyman'
  go = module 'go (rbc)' {
    #modified
  }
  launchers -> go 'CLI'
}
```

- CLI API of module `go` (`rbc`) — modified

Client code: les lanceurs et l'utilisateur.

```
rbc config check [<project path>]   0 valid or absent | 1 unknown key or bad value | 5 bad usage
rbc config show  [<project path>]   one line per agent and harness key: value, source
rbc config init  [<project path>]   writes the commented template, refuses to overwrite
rbc hook                            existing; adds the effective table and the welcome message
rbc harness write                   existing; resolves flag, rbc.yaml, built-in default
```

Existant dans le code: `go/cmd/rbc/` (`hook.go`, `harness.go`, `harness_replay.go`), `defaults()` dans `go/internal/harness/state.go`. Nouveau: le groupe `config` et la lecture de `rbc.yaml`. Dépendances: les lanceurs appellent `rbc`; `rbc` ne dépend de rien de plus; rien ne pointe dans une app.

Décision (autonome): la lecture et la validation de `rbc.yaml` vivent dans un package du module `go`, appelé par `config`, `hook` et `harness`; les noms exacts reviennent à designman.

Rationale: une seule lecture partagée évite que `check` et `harness write` divergent.

---

## Open Questions & Gaps

---

## Next Steps

- `rbc:storyman update project-config with brainstorm`: reprendre les sept cas limites, le verdict des AC et résoudre les entrées signées.
- Arbitrage de Gap-PROJECTCONFIG-1 (contenu de la table injectée).
- `rbc:designman`: noms et signatures des commandes `rbc config`, forme de `rbc.yaml`, package partagé de lecture.

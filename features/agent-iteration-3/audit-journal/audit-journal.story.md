---
feature: audit-journal
epic: agent-iteration-3
infix: AUDITJOURNAL
status: ACTIVE
dependsOn: project-config, version-key
resolved: '2026-12-12'
---

# Story : le journal d'audit `rbc-audit/`, activé par `rbc.yaml`

## Story

En tant que Nicolas, je veux activer par une clé de `rbc.yaml` un journal des actions et des interruptions d'une session, écrit par le plugin dans un dossier `rbc-audit/`, afin de mesurer le travail et mes interruptions sans outil installé à la main.

## Contexte & objectif

Le journal existe aujourd'hui hors du plugin: `action-audit`, une app Node installée globalement (`npm install -g .`), branchée à la main dans `~/.claude/settings.json` (async) sur UserPromptSubmit, PostToolUse (`Agent|SendMessage|AskUserQuestion|Edit|Write|MultiEdit|Bash`), Stop et Notification (`permission_prompt`). Il écrit `~/.claude/action-audit/<AAAA-MM>.jsonl`, global à tous les projets, 7015 lignes à ce jour; il ne marche pas très bien et n'a pas d'intérêt à conserver. Le plugin n'en fournit rien; personne dans le plugin ne le lit (seuls `baseline.go`, un script jetable et `goal-trial` le lisent). Le nom `action-audit` est laid, et ses noms d'agents sont périmés (codeman, archiman, doneman, wkman, préfixe `rb-compound:`, `bulker.mjs`, ROADMAP.md, nxt).

Le journal entre dans le plugin: le `rbc hook` Go l'écrit, sans Node. Il est absent par défaut; une clé de `rbc.yaml` (nom pour designman) l'active; il écrit alors dans `rbc-audit/`, sous le dossier de données du plugin (`${CLAUDE_PLUGIN_DATA}`, `~/.claude/plugins/data`), créé à la première ligne, jamais avant; sans `${CLAUDE_PLUGIN_DATA}` dans l'environnement du hook, rien n'est écrit, le hook sort 0, sans dossier de repli. Un seul journal pour tous les projets: chaque ligne porte son projet, les statistiques se filtrent par la clé JSON `project`, pas par dossier. Pas de `summary` en Go: chacun exploite le JSONL avec ses propres outils. L'ancien journal global peut être supprimé, sans migration.

Contraintes: les hooks d'un plugin ne sont pas conditionnels par projet. Les événements UserPromptSubmit, PostToolUse et Notification, que `hooks/hooks.json` n'enregistre pas aujourd'hui, le seront pour tous les projets: `rbc hook` doit y rendre la main aussitôt quand `rbc.yaml` n'active pas l'audit, sans cache, et rester `async`. `rbc.yaml` se lit depuis le dossier de travail de la session, comme `project-config`; un projet sans `.git` peut activer l'audit et journalise `project` vide. Stop appelle déjà `rbc hook` pour le harnais: l'audit y ajoute une seconde entrée `async` dans `hooks/hooks.json`, l'appel du harnais reste synchrone.

## Lignes du journal

Une ligne JSON par événement, mêmes champs que le format v2 de `action-audit`: `v`, `at`, `project`, `session`, `kind`, `agent`, `verb`, `target`, `feature`, `launcher`, `run`, `agentId`. `v` porte la version de RB Compound (0.1-rc3 aujourd'hui): le journal n'a pas de version de format propre. `project` est l'ancêtre le plus proche qui porte `.git`.

- actions: `call` (appel d'Agent d'un agent du workflow), `message` (SendMessage), `write` (écriture directe de l'agent principal sur un document Compound: résolution, ligne de statut, bloc de progression), `relaunch` (tour d'un mot de l'utilisateur: lgtm, lfg, commit, ok; mêmes mots que la story `lgtm-ok` accepte comme réponse, une seule liste; seul un prompt qui est exactement ce mot, sans espaces autour ni casse, est un `relaunch`, un prompt plus long n'en est pas un), `git` (commit, push, merge, pr, worktree), `bulker`
- interruptions: `stop`, `question`, `permission`
- vie privée: ni texte de prompt, ni message de commit, ni commande
- noms d'agents courants: codebot, donebot, wkbot, préfixe `rbc:`, `rbc bulker`; archiman n'existe plus; un nom absent de la liste est écrit tel que reçu
- `kind` prend neuf valeurs, liste fermée lue par d'autres programmes: `call`, `message`, `write`, `relaunch`, `git`, `bulker`, `stop`, `question`, `permission`; il n'existe pas de valeur `interruption`

## Acceptance Criteria

- AC-AUDITJOURNAL-1 : Given un projet sans `rbc.yaml` ou dont la clé d'audit est absente ou fausse, When une session tourne, Then aucune ligne n'est écrite pour ce projet, aucun fichier n'est créé et `rbc hook` rend la main aussitôt sur UserPromptSubmit, PostToolUse et Notification; si `rbc.yaml` active l'audit en cours de session, l'événement suivant est journalisé sans redémarrage; avec l'audit activé dans le projet A et coupé dans le projet B, une session de B n'ajoute aucune ligne.
- AC-AUDITJOURNAL-2 : Given la clé d'audit activée, When le premier événement journalisé survient, Then `rbc-audit/` du dossier de données du plugin est créé avec la première ligne; tant qu'aucun projet n'a journalisé, le dossier n'existe pas; la première ligne d'un nouveau mois crée `<AAAA-MM>.jsonl` dans le dossier existant.
- AC-AUDITJOURNAL-3 : Given l'audit activé, When une session enchaîne appels d'agents, messages, écritures directes sur un document Compound, relances d'un mot, opérations git et appels de `rbc bulker`, Then une ligne par action porte le `kind` correspondant et le nom courant de l'agent.
- AC-AUDITJOURNAL-4 : Given l'audit activé, When la session s'arrête, pose une question ou attend une permission, Then une ligne de kind `stop`, `question` ou `permission` est écrite.
- AC-AUDITJOURNAL-5 : Given l'audit activé, When n'importe quel événement est journalisé, Then la ligne ne contient ni texte de prompt, ni message de commit, ni commande; un prompt `lgtm` suivi d'un texte n'est pas un `relaunch` et son texte n'est jamais gardé.
- AC-AUDITJOURNAL-6 : Given `rbc config check` de la story `project-config`, When la clé d'audit porte une valeur invalide, Then la commande sort non nulle et nomme la clé et la valeur; `rbc config show` donne sa valeur effective et sa source.
- AC-AUDITJOURNAL-7 : Given les cas limites, When ils sont rejoués, Then le hook reste `async` et un échec d'écriture ne bloque ni ne dégrade la session; deux sessions de deux projets qui écrivent en même temps laissent chaque ligne entière; `${CLAUDE_PLUGIN_DATA}` absent ou non inscriptible n'écrit rien et le hook sort 0; un projet sans `.git` écrit un `project` vide plutôt que d'échouer; dans un worktree git (`.git` est un fichier), `project` est la racine du worktree; un agent absent de la liste courante est écrit sous son nom reçu; les fichiers `.harness-state.json`, `.harness-reports/` et `.harness-denied.jsonl` restent à leur place; l'ancien journal `~/.claude/action-audit/` n'est ni lu ni modifié.

## Boundaries

```likec4
specification {
  element module
  element external
  tag modified
}
model {
  claudeCode = external 'Claude Code (hooks)'
  user = external 'Nicolas (rbc.yaml)'
  go = module 'go (rbc)' {
    #modified
    description 'audit-journal'
  }
  claudeCode -> go 'CLI'
  user -> go 'CLI'
}
```

- CLI API of module `go` (`rbc`) — modified

Client code: Claude Code, qui appelle `rbc hook` sur chaque événement enregistré, et l'utilisateur.

```
rbc hook   +3 events: UserPromptSubmit | PostToolUse | Notification  (async, exit 0 at once when the audit is off)
           writes ${CLAUDE_PLUGIN_DATA}/rbc-audit/<AAAA-MM>.jsonl, one line per action or interruption, all projects in one journal
rbc config check|show   knows the audit key (story project-config)
```

La clé de `rbc.yaml`, le nom des fichiers du dossier et le découpage interne sont arrêtés par designman. Les fichiers `.harness-*` ne bougent pas et n'entrent pas dans `rbc-audit/`.

## Documentation updates

- change la section de l'audit et le dossier `rbc-audit/` in `README.md` — why: fonction nouvelle, désactivée par défaut
- change la clé d'audit dans la référence de `rbc.yaml` in la documentation de la story `project-config` (README.md §Agents et `go/cmd/rbc/rbc.archi.md`) — why: nouvelle clé typée validée par `rbc config check`
- change les trois événements et la sortie immédiate in `hooks/README.md` — why: le hook s'enregistre sur UserPromptSubmit, PostToolUse et Notification
- create le terme `rbc-audit` in `skills/compound-routine/references/ubiquitous-language.md` — why: terme nouveau
- change les trois nouveaux événements et l'entrée `async` de Stop in `go/internal/hook/hook.archi.md` et `hooks/hooks.archi.md` — why: le hook s'enregistre sur de nouveaux événements et rend la main aussitôt quand l'audit est coupé
- create une note d'architecture du nouveau package `go/internal/audit` — why: package nouveau, il écrit le journal

## Dependencies

- Dep 1: `project-config` — la clé d'audit vit dans `rbc.yaml`, lu et validé par cette story
- Dep 2: `version-key` — le champ `v` porte la version de RB Compound que cette story met dans l'exécutable

# Story : Garde de permissions contre le push direct sur develop et main

**Dernière mise à jour :** 2026-11-28
**Feature :** permission-guard
**Infix :** PERMISSIONGUARD
**Status :** ACTIVE

## Story

En tant que Nicolas, je veux qu'un hook refuse tout push direct sur develop ou main, journalise chaque refus du classifieur et qu'un modèle de permissions étroit soit livré avec sa vérification, afin qu'en ATW le Boss ne puisse pas écrire sur une branche protégée même s'il le tente.

## Contexte & objectif

Action 9 du plan, partie réglages. Le mode auto autorise un push sur develop et main : rien côté agent ne l'empêche. Une règle `permissions.deny` par préfixe se contourne avec `git -C <dir> push`. `autoMode` n'est lu que dans `~/.claude/settings.json`, les réglages managés ou `--settings` : le plugin ne peut pas le livrer.

La barrière de la forge (branche protégée) reste la seule qui ne dépend pas de l'agent ; cette story pose la barrière locale, qui refuse tôt et laisse une trace. Le hook ne fait rien sans fichier d'état (décision de l'épique).

Répartition :

- Code : le hook `PreToolUse` qui lit la commande entière et refuse ; le hook `PermissionDenied` qui journalise ; le modèle de `permissions.allow` et `permissions.deny` ; la commande de vérification en lecture seule.
- Prompt : ce que fait le Boss d'un refus (il ne cherche pas une autre forme de la même commande, il pousse la branche de feature ou s'arrête par un motif de la liste) ; la consigne vit dans `atw-instructions`, pas ici.

## Acceptance Criteria

- AC-PERMISSIONGUARD-1 : Given une session avec fichier d'état, When le Boss lance un push dont la cible est develop ou main, sous n'importe quelle forme (`git -C <dir> push`, `git push origin HEAD:develop`, commande chaînée après `cd`, option `-c`), Then le hook refuse avec une raison qui nomme la branche et le Boss voit le refus
- AC-PERMISSIONGUARD-2 : Given une session avec fichier d'état, When le Boss pousse la branche de feature, y compris avec `--force-with-lease`, Then le hook laisse passer
- AC-PERMISSIONGUARD-3 : Given aucun fichier d'état, When n'importe quelle commande est lancée, Then les deux hooks ne font rien et sortent sans bruit
- AC-PERMISSIONGUARD-4 : Given le classifieur du mode auto refuse une action, When le refus survient, Then une ligne (date, outil, commande, raison) est ajoutée au journal sans modifier la décision, et `harness-replay` peut la relire
- AC-PERMISSIONGUARD-5 : Given le plugin installé, When Nicolas lit le modèle de permissions, Then il y trouve des règles `allow` et `deny` étroites (pas de joker sur `git push`) et une commande de vérification en lecture seule qui liste les règles manquantes ou en trop et échoue si l'une manque
- AC-PERMISSIONGUARD-6 : Given Windows, macOS et Linux, When les mêmes commandes d'essai sont rejouées, Then les verdicts sont identiques (Node 20.11+, sans shell, sans dépendance)
- AC-PERMISSIONGUARD-7 : Given les cas limites, When ils sont rejoués, Then un push de tag passe ; la suppression de develop ou main est refusée ; `develop-2` et `feature/develop` ne sont pas confondues avec develop ; un push sans refspec depuis develop est refusé ; une commande que le hook ne sait pas lire et qui contient `git push` en branche protégée est refusée ; un `bash -c "git push …"` est lu comme la commande qu'il enveloppe

## Boundaries

Le hook est client de rien d'autre que du fichier d'état (présence). Les noms sont des esquisses, fixés par designman.

### CLI API of package `hooks` — modified

Événements ajoutés à `hooks/hooks.json` : `PreToolUse` (outil Bash) et `PermissionDenied`, vers `hooks/permission-guard.mjs`. Les autres événements du harnais (`Stop`, `SubagentStop`…) sont ceux d'autres stories ; le fichier `hooks.json` est partagé.

```
node hooks/permission-guard.mjs pre-tool-use    stdin: JSON de l'événement
    refus : stdout { "decision": "block", "reason": "…" }, exit 0
    sinon : rien, exit 0 (y compris sans fichier d'état)
node hooks/permission-guard.mjs denied          stdin: JSON de l'événement
    ajoute une ligne au journal des refus, exit 0
node hooks/permission-guard.mjs verify          lecture seule
    exit 0 conforme, 1 sinon ; stdout : une ligne par règle manquante ou en trop
```

### Modèle de permissions — new

Un fichier modèle livré avec le plugin, à recopier dans les réglages de Nicolas.

```ts
type PermissionTemplate = { allow: string[]; deny: string[] }
```

## Open Questions & Gaps

- OQ-PERMISSIONGUARD-1: La commande de vérification vit-elle dans `hooks/` avec le garde, ou dans `harness/check.mjs` à côté des autres contrôles ?
- Proposition: dans `hooks/permission-guard.mjs verify`, pour rester dans le périmètre annoncé par l'épique (`hooks/hooks.json` et un script de `hooks/`).
- Rationale: elle ne lit que des réglages, pas l'état d'une épique ; la déplacer dans `harness/` est possible plus tard.
- Rloq: true
- Resolution:

- OQ-PERMISSIONGUARD-2: Que protège le garde : develop et main seulement, ou aussi master et la branche d'intégration nommée par le CLAUDE.md du projet ?
- Proposition: la branche d'intégration lue dans le CLAUDE.md, sinon develop, main et master.
- Rationale: même règle de lecture que `storyman done` ; un projet à branche d'intégration atypique reste protégé.
- Rloq: false
- Resolution: lgtm (storyman)

- OQ-PERMISSIONGUARD-3: Où s'écrit le journal des refus du classifieur ?
- Proposition: un fichier JSON lignes à la racine du worktree, à côté du fichier d'état, ignoré par git.
- Rationale: même emplacement et même isolation par épique que le fichier d'état (OQ-HARNESS-11).
- Rloq: false
- Resolution: lgtm (storyman)

## Documentation updates

- change la section Hook du README du plugin — why: deux événements de plus et le modèle de permissions à poser à la main
- create le modèle de permissions et sa procédure de vérification dans `hooks/` — why: `autoMode` ne se livre pas dans un plugin, Nicolas le recopie
- change le chemin ATW de `skills/boss-method/` pour citer le refus du garde — why: le Boss doit savoir qu'un refus n'appelle pas une variante de la commande (porté par `atw-instructions`)

## Dependencies

- Dep 1: atw-state-file — le garde se désactive sans fichier d'état et le lit pour savoir si une session ATW tourne
- Dep 2: atw-stop-hook — `hooks/hooks.json` reçoit ses événements en même temps ; l'ordre d'écriture évite un conflit
- Dep 3: Gap-HARNESS-1 de l'épique — ce que devient l'interdit de push du Boss en ATW ; le garde suit la Proposition de l'épique (push de la branche de feature seulement)

---
lastUpdate: '2026-11-29'
feature: permission-guard
infix: PERMISSIONGUARD
status: ACTIVE
---
# Story : Garde de permissions contre le push direct sur une branche protégée


## Story

En tant que Nicolas, je veux qu'un hook refuse en ATW tout push direct sur une branche protégée, journalise chaque refus du classifieur et qu'un modèle de permissions étroit soit livré avec sa vérification, afin qu'en ATW le Boss ne puisse pas écrire sur une branche protégée même s'il le tente.

## Contexte & objectif

Action 9 du plan, partie réglages. Le mode auto autorise un push sur develop et main : rien côté agent ne l'empêche. Une règle `permissions.deny` par préfixe se contourne avec `git -C <dir> push`. `autoMode` n'est lu que dans `~/.claude/settings.json`, les réglages managés ou `--settings` : le plugin ne peut pas le livrer.

La barrière de la forge (branche protégée) reste la seule qui ne dépend pas de l'agent ; cette story pose la barrière locale, qui refuse tôt et laisse une trace. Elle arrête l'erreur de bonne foi et la relance sous une autre forme, pas un agent hostile.

Le hook ne fait rien sans fichier d'état (décision de l'épique). Il se lit sur `presets` : `pmf` présent, il s'efface ; `atw` seul ou fichier illisible, il refuse (Gap-PERMISSIONGUARD-1, D13). Il s'efface aussi quand l'état est `finished` (D17). En ATW le Boss ne pousse que la branche de feature ; en PMF il peut pousser la branche courante, develop et main compris (Gap-HARNESS-1, `harness.epic.md`, 2026-11-28).

Branches protégées : develop, main et master, liste fixe, sans lecture du CLAUDE.md (D19). Le garde est un événement de `rb-compound hook` ; la vérification est `rb-compound harness check permissions`. Il couvre `git push` seulement : `gh pr merge`, `gh api`, `git update-ref` relèvent de la forge.

Répartition :

- Code : l'événement `PreToolUse` de `rb-compound hook` qui lit la commande entière et refuse, pour tout appelant (sous-agents compris) ; l'événement `PermissionDenied` qui journalise ; le modèle de `permissions.allow` et `permissions.deny` ; la commande de vérification en lecture seule.
- Prompt : ce que fait le Boss d'un refus (il ne cherche pas une autre forme de la même commande, il pousse la branche de feature ou s'arrête par un motif de la liste) ; la consigne vit dans `atw-instructions`, pas ici.

## Acceptance Criteria

- AC-PERMISSIONGUARD-1 : Given une session ATW active avec fichier d'état, When un push vise une branche protégée sous n'importe quelle forme (`git -C <dir> push`, `git push origin HEAD:develop`, commande chaînée après `cd`, option `-c`), Then le hook refuse avec une raison qui nomme la branche et le Boss voit le refus ; When le Boss pousse la branche de feature, y compris avec `--force-with-lease`, Then le hook laisse passer
- AC-PERMISSIONGUARD-3 : Given aucun fichier d'état, un état `finished` ou un état avec `pmf` dans `presets`, When n'importe quelle commande est lancée, Then le refus de push ne s'applique pas et le hook sort sans bruit ; sans fichier d'état, le journal ne s'écrit pas non plus
- AC-PERMISSIONGUARD-4 : Given le classifieur du mode auto refuse une action, ou le garde refuse un push, When le refus survient, Then une ligne (date, source `classifier` ou `guard`, outil, commande, raison) est ajoutée à `.harness-denied.jsonl` (JSON lignes à la racine du worktree, à côté du fichier d'état, ignoré par git) sans modifier la décision, et un lecteur du même fichier relit la ligne écrite
- AC-PERMISSIONGUARD-5 : Given le plugin installé, When Nicolas lit `hooks/permissions.template.json`, Then il y trouve des règles `allow` et `deny` étroites, sans joker sur `git push`
- AC-PERMISSIONGUARD-8 : Given les réglages de Nicolas (union de `~/.claude/settings.json`, `.claude/settings.json` et `.claude/settings.local.json`), When il lance `rb-compound harness check permissions`, Then la commande, en lecture seule, liste une ligne par règle du modèle absente ou par règle `allow` sur `git push` absente du modèle (joker compris), et sort en 1 si une ligne existe, 0 sinon (D18)
- AC-PERMISSIONGUARD-6 : Given Windows, macOS et Linux, When la même table de commandes d'essai est rejouée (chemin à lettre de lecteur après `-C` compris), Then les verdicts sont identiques (binaire Go, sans shell, sans dépendance)
- AC-PERMISSIONGUARD-7 : Given les cas limites, When ils sont rejoués, Then un push de tag seul passe ; `--all` et `--mirror` sont refusés ; `+develop`, `feature:refs/heads/develop` et `:develop` (suppression) sont refusés ; `develop-2` et `feature/develop` ne sont pas confondues avec develop ; un push sans refspec ou `git push origin HEAD` depuis develop est refusé, le même depuis la branche de feature passe ; un push dont la cible n'est pas un nom littéral (variable, substitution) est refusé quelle que soit la branche courante, et un `git push` sans cible depuis une branche non protégée passe (D16) ; `bash -c "git push …"` est lu comme la commande qu'il enveloppe ; une commande illisible contenant `git push` est refusée

## Boundaries

Le garde est client de rien d'autre que du fichier d'état (présence, `presets`, fin de run). Les noms sont des esquisses, fixés par designman.

### CLI API of package `go/internal/hook` — modified

Deux événements ajoutés à `rb-compound hook`, câblés dans `hooks/hooks.json` comme les événements existants : `PreToolUse` (outil Bash, seconde entrée à côté de celle de `AskUserQuestion|SubagentHandback`) et `PermissionDenied`. Les autres événements du harnais (`Stop`, `SubagentStop`…) sont ceux d'autres stories ; le fichier `hooks.json` est partagé.

```
rb-compound hook PreToolUse        stdin: JSON de l'événement
    refus : stdout { "hookSpecificOutput": { "hookEventName": "PreToolUse",
            "permissionDecision": "deny", "permissionDecisionReason": "…" } }, exit 0
    sinon : rien, exit 0 (sans fichier d'état, en PMF ou état finished)
rb-compound hook PermissionDenied  stdin: JSON de l'événement
    ajoute une ligne au journal des refus, exit 0
```

### library API of package `go/internal/harness` — modified

```ts
type RefusalLine = { date: string; source: "classifier" | "guard"; tool: string; command: string; reason: string }

interface RefusalJournal {
  /** ajoute une ligne ; sans effet sans fichier d'état */
  append(line: RefusalLine): void;
  /** relit le fichier, pour les tests et harness-replay */
  read(): RefusalLine[];
}
```

### CLI API of package `go/internal/harness` — modified

```
rb-compound harness check permissions    lecture seule
    exit 0 conforme, 1 sinon, 5 usage invalide ; stdout : une ligne par règle manquante ou en trop
```

### Modèle de permissions — new

`hooks/permissions.template.json`, à recopier dans les réglages de Nicolas.

```ts
type PermissionTemplate = { allow: string[]; deny: string[] }
```

## Documentation updates

- change la section Hook du README du plugin — why: deux événements de plus dans `rb-compound hook`, la commande `harness check permissions` et le modèle de permissions à poser à la main
- create le modèle de permissions dans `hooks/` et sa procédure de vérification (`harness check permissions`) — why: `autoMode` ne se livre pas dans un plugin, Nicolas le recopie
- change `go/internal/harness/README.md` — why: la commande `check permissions`, le journal des refus, et sa ligne disant qu'aucun hook ne lit `presets`, que le garde rend fausse (D13)
- change `go/internal/hook/hook.archi.md` — why: les deux événements ajoutés (`PreToolUse` sur `Bash|PowerShell`, `PermissionDenied`) et leur aiguillage (D22)
- change le chemin ATW de `skills/boss-method/` pour citer le refus du garde — why: le Boss doit savoir qu'un refus n'appelle pas une variante de la commande (porté par `atw-instructions`)

## Dependencies

- Dep 1: atw-state-file — le garde se désactive sans fichier d'état et le lit pour savoir si une session ATW tourne
- Dep 2: atw-stop-hook — `hooks/hooks.json` reçoit ses événements en même temps ; l'ordre d'écriture évite un conflit
- Dep 3: Gap-HARNESS-1, décidé dans `harness.epic.md` (2026-11-28) — ATW : le Boss ne pousse que la branche de feature ; PMF : il peut pousser la branche courante, develop et main compris. Le garde refuse en ATW, s'efface en PMF (mode lu dans `presets`, D13)

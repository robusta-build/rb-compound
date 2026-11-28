# Story : ATW et PMF deviennent deux préréglages du fichier d'état

**Dernière mise à jour :** 2026-11-28
**Feature :** modes-presets
**Infix :** MODESPRESETS
**Status :** ACTIVE

## Story

En tant que Nicolas, je veux qu'ATW et PMF ne soient plus que deux préréglages écrits dans le fichier d'état, afin de changer de mode sans réécrire de consignes et de savoir où lire chaque réglage.

## Context & goal

Aujourd'hui ATW est un paragraphe et PMF une section entière de `skills/boss-method/SKILL.md` : chaque mode porte ses propres consignes, et les sous-agents et les hooks ne les voient pas. L'action 10 du plan en fait des réglages : ATW règle l'autonomie (qui répond aux RLOQ, droit de s'arrêter), PMF règle la livraison (branche de travail, pull request et porte de merge, rangement des commits, revue). Ajouter un mode revient alors à ajouter un préréglage.

Répartition de l'épique :

- Code (harnais) : `boss atw` et `boss pmf` écrivent les réglages dans le fichier d'état ; le contrôle « branche protégée » ; la pose de l'étiquette Git avant chaque épique.
- Prompt (agents) : le Boss, les sous-agents et les hooks lisent ce seul fichier ; `skills/boss-method/SKILL.md` §pmf se réduit à ce que le préréglage ne peut pas dire, sans consigne par mode.

Ce qui ne change dans aucun mode : les arrêts sur l'irréversible et la sécurité, les tests verts avant chaque commit, le registre de décisions.

## Acceptance Criteria

- AC-MODESPRESETS-1 : Given une épique prête, When Nicolas lance `boss atw <batch>` puis, dans un autre worktree, `boss pmf`, Then chaque lancement écrit dans le fichier d'état les réglages de son préréglage (autonomie pour ATW, livraison pour PMF) et rien d'autre
- AC-MODESPRESETS-2 : Given un fichier d'état en PMF, When le Boss, un sous-agent et un hook s'exécutent, Then tous se comportent d'après ce fichier : commits sur la branche courante, ni pull request ni porte de merge, ni rangement des commits, revue allégée, sans consigne propre au mode
- AC-MODESPRESETS-3 : Given une épique en cours sous un préréglage, When Nicolas passe à l'autre, Then seul le fichier d'état change, aucun fichier du plugin n'est modifié et les compteurs et budgets déjà consignés sont conservés
- AC-MODESPRESETS-4 : Given un lancement en PMF, When l'épique démarre, Then une étiquette Git est posée sur le commit de départ avant le premier commit, et la commande de retour arrière tient en une ligne
- AC-MODESPRESETS-5 : Given une branche protégée ou partagée, When Nicolas lance `boss pmf`, Then le lancement est refusé avec le motif, le fichier d'état n'est pas écrit et aucun commit n'est fait
- AC-MODESPRESETS-6 : Given n'importe quel préréglage, When une épique se déroule, Then les arrêts sur l'irréversible et la sécurité tiennent, aucun commit ne part avec des tests rouges et chaque ruling est au registre de décisions
- AC-MODESPRESETS-7 : Given les cas limites, When ils sont rejoués, Then HEAD détaché : lancement refusé ; étiquette déjà existante : refus nommant l'étiquette, sans l'écraser ; état de protection de la branche introuvable (forge injoignable) : traité comme protégée ; fichier d'état absent : valeurs normales et hooks inactifs ; préréglage inconnu : refus sans écriture

## Boundaries

Zoom : les packages du module `rb-compound`. Les noms sont des esquisses, fixés par designman.

```
  Arrow = depends on, from client code to the API it uses.

  package `boss-method`  [modified: modes-presets]
      │ CLI
      ↓
  package `harness`      [modified: modes-presets]
```

### CLI API of package `harness` — modified

Client code: `boss-method` (le Boss lance les commandes).

```
node harness/state.mjs write --preset atw|pmf [--batch <Bn>]   exit 0, writes the settings of the preset
node harness/state.mjs write ... refused (protected branch, unknown preset,
    detached HEAD, existing tag)                               exit 1, stdout: the reason
```

### library API of skill `boss-method` — modified

Le Boss lit les réglages du fichier d'état à chaque étape ; `§pmf` ne décrit plus que le préréglage.

```ts
type Preset = "atw" | "pmf"   // two names over the same settings
```

## Open Questions & Gaps

- OQ-MODESPRESETS-1: Que retire exactement la revue « allégée » du PMF : seulement la revue adversariale de la branche, ou aussi les contrôles mécaniques ?
- Proposition: PMF garde les tests verts et le registre, et retire la revue adversariale et la porte de merge.
- Rationale: sans pull request, la porte de merge n'a rien à garder ; le plan écrit « allégée » sans la définir.
- Rloq: true
- Resolution:

- OQ-MODESPRESETS-2: Quel nom et quelle portée pour l'étiquette posée avant une épique PMF ?
- Proposition: `pmf/<epic>/avant`, locale, jamais poussée.
- Rationale: PMF ne pousse que la branche courante ; une étiquette locale suffit au retour arrière.
- Rloq: false
- Resolution: lgtm (storyman)

## Documentation updates

- change §pmf in `skills/boss-method/SKILL.md` — why: réduit à un préréglage lu dans le fichier d'état
- change la section des modes in `README.md` — why: ATW règle l'autonomie, PMF la livraison, les deux se cumulent selon OQ-HARNESS-4
- create la liste des réglages et de leurs valeurs par préréglage in `harness/README.md` — why: un seul endroit où lire ce que chaque mode change

## Dependencies

- Dep 1: atw-state-file (B6), le fichier d'état et son schéma, qui prévoit déjà les réglages de cette story.
- Dep 2: branch-tidy et merge-gate (B10, B11), dont PMF désactive le rangement et la porte ; le lot B13 suit B12.
- Dep 3: OQ-HARNESS-4 de l'épique, le cumul `boss atw pmf` ; la story suit sa Proposition (réglages indépendants).
- Dep 4: OQ-HARNESS-5 de l'épique, PMF refusé sur une branche protégée ; la story suit sa Proposition.

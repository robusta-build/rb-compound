# Epic : Régler le harnais par préréglages et mesurer ses arrêts par rejeu

**Dernière mise à jour :** 2026-11-28
**Epic :** harness-tuning
**Infix :** HARNESSTUNING
**Version :** MVP
**Depends on :** harness-delivery, harness-mechanics, harness

## Epic

En tant que Nicolas, je veux qu'ATW et PMF soient deux préréglages écrits dans le fichier d'état, et pouvoir rejouer une épique passée après chaque changement du Boss en comptant ses arrêts, afin de changer de mode sans réécrire de consignes et de transformer chaque arrêt inutile en règle. Fini quand le nombre de questions par épique ATW égale celui des seuls motifs d'arrêt.

## Contexte & architecture cible

Dernière épique de la famille `harness`, issue du découpage décidé par Nicolas le 2026-11-28. Le plan, le principe structurant, les contraintes et les décisions structurantes de la famille restent dans [features/harness/harness.epic.md](../harness/harness.epic.md), et le plan de Nicolas dans [features/harness/plan-action-boss.md](../harness/plan-action-boss.md).

Cette épique couvre la généralisation du plan, actions 10 et 11 :

- Action 10, préréglages. Code : le fichier d'état porte les réglages ; `boss atw` et `boss pmf` les écrivent ; contrôle « branche protégée » et étiquette Git avant une épique PMF. Prompt : le Boss, les sous-agents et les hooks lisent ce seul fichier, sans consigne par mode ; `skills/boss-method/SKILL.md` §pmf se réduit à un préréglage. ATW règle l'autonomie, PMF la livraison, les deux se cumulent (OQ-HARNESS-4) ; PMF est refusé sur une branche protégée (OQ-HARNESS-5).
- Action 11, boucle d'amélioration. Code : rejeu d'une épique dans un worktree jetable, classement des arrêts par motif, trois mesures (questions par épique, part hors liste d'arrêts, rulings annulés après coup), comparaison de deux rapports, lecture du journal `PermissionDenied`. Prompt : le Boss transforme chaque arrêt hors liste en règle ou en contrôle proposé, Nicolas relit.

Les deux stories attendent la fin du déploiement (B12, epic `harness-delivery`) ; harness-replay lit aussi les arrêts, le registre, le journal des refus et les rapports de `harness-mechanics` et `harness`.

## Stories de l'epic

- [modes-presets](modes-presets/modes-presets.story.md) — ATW et PMF deviennent deux préréglages du fichier d'état — à faire
- [harness-replay](harness-replay/harness-replay.story.md) — rejouer une épique pour compter les arrêts du Boss — à faire

## Boundaries

Zoom : les packages du module `rb-compound`. Aucun `roadmap.yaml` à la racine : pas de module déclaré. Les noms de commandes et de types sont des esquisses, fixés par designman. Le package `harness/` existe déjà, créé par atw-state-file (epic `harness-mechanics`).

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: the packages of the plugin. Nothing points into an app, no loop.

  package `boss-method`
  [modified: modes-presets, harness-replay (references/)]
      │
      │ CLI
      ↓
  package `harness`
  [modified: modes-presets (state.mjs)]
  [new: harness-replay (replay.mjs)]
      │ reads
      ↓
  state file, PermissionDenied journal   (written by other epics)
```

### CLI API of package `harness` — modified, new

Client code: `boss-method` (le Boss et Nicolas lancent les commandes).

```
node harness/state.mjs write --preset atw|pmf [--batch <Bn>]   exit 0, writes the settings of the preset
    refused (protected branch, unknown preset, detached HEAD, existing tag)   exit 1, stdout: the reason
node harness/replay.mjs run --epic <path> --ref <git ref>      exit 0 report written, 1 replay failed
node harness/replay.mjs compare <before.json> <after.json>     exit 0 no rise, 1 rise of out-of-list questions
```

### library API of skill `boss-method` — modified

`§pmf` ne décrit plus que le préréglage ; la procédure de rejeu et ses trois mesures vivent dans `skills/boss-method/references/`.

```ts
type Preset = "atw" | "pmf"   // two names over the same settings
type Asked = { at: string; motive: number | null }   // null = outside the list
type ReplayReport = { epic: string; complete: boolean; asked: Asked[]
  refusals: { command: string; count: number }[]; overturnedRulings: number }
```

## Fait

Rien n'est livré.

## À faire

* Batch B13 — bloqué par B12 (epic harness-delivery)
    - [modes-presets](modes-presets/modes-presets.story.md) — story écrite, pas commencée. Action 10. ATW règle l'autonomie, PMF règle la livraison, tous deux écrits dans le fichier d'état par `boss atw` et `boss pmf` ; le Boss, les sous-agents et les hooks lisent ce seul fichier, et la prose de `skills/boss-method/SKILL.md` §pmf se réduit à un préréglage. Garde-fous PMF : étiquette Git avant chaque épique, refus sur une branche protégée. Passer d'un mode à l'autre ne modifie que le fichier d'état.
    - [harness-replay](harness-replay/harness-replay.story.md) — story écrite, pas commencée. Action 11, boucle continue. Rejouer une épique passée après chaque changement du Boss et compter les arrêts ; trois mesures (questions par épique, part hors liste d'arrêts, rulings annulés après coup) ; les refus journalisés par `PermissionDenied` alimentent la même boucle. Fini quand le nombre de questions par épique ATW égale celui des seuls motifs d'arrêt. Touche `harness/` et `skills/boss-method/references/`. Dépend de harness-baseline, atw-stop-hook, decision-register, permission-guard, run-report et modes-presets (même lot B13).

## Décisions structurantes

- 2026-11-28 — L'épique `harness` (21 stories en 13 lots) est découpée en quatre épiques séquentielles le long des lots existants : `harness` (B1 à B5), `harness-mechanics` (B6 à B8), `harness-delivery` (B9 à B12) et `harness-tuning` (B13). La numérotation des lots reste globale : le lot est B13, jamais renuméroté, car les stories le citent. B13 est bloqué par B12 (epic `harness-delivery`). Décision de Nicolas.
- 2026-11-28 — La liste d'arrêts est fermée à sept motifs : opération irréversible, action sensible côté sécurité, effet de bord hors du worktree non délégué, plan cassé, boundary d'épique non prévue qui casse, dépendance non levée vers une autre épique, budget d'escalade épuisé. Tout le reste, le Boss le tranche et le consigne (plan, action 1, par Nicolas). Le rejeu classe chaque arrêt « motif 1 à 7 » ou « hors liste » d'après cette liste.
- 2026-11-28 — Le coût d'un ruling se choisit parmi trois niveaux imposés, sans champ libre : réversible dans la story, réversible dans l'épique, touche l'extérieur (plan, action 2). Le registre se lit par regex : la mesure des rulings annulés s'appuie dessus.
- 2026-11-28 — Durées et compteurs sont mesurés par le harnais, jamais déclarés par l'agent (plan, action 8).
- 2026-11-28 — Chaque hook du harnais ne fait rien sans fichier d'état, car les hooks d'un plugin tournent dans toutes les sessions. Fichier d'état absent : valeurs normales et hooks inactifs.
- 2026-11-28 — La réponse du Boss à une RLOQ garde la forme existante `lgtm (boss atw)[ : <option>]`. Les rulings s'écrivent dans `decisions-and-questions.md` de l'épique.

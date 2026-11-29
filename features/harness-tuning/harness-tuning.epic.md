---
lastUpdate: '2026-11-29'
epic: harness-tuning
infix: HARNESSTUNING
version: MVP
dependsOn: harness-delivery, harness-mechanics, harness
---
# Epic : Régler le harnais par préréglages et mesurer ses arrêts par rejeu


## Epic

En tant que Nicolas, je veux qu'ATW et PMF soient deux préréglages écrits dans le fichier d'état, et pouvoir rejouer une épique passée après chaque changement du Boss en comptant ses arrêts, afin de changer de mode sans réécrire de consignes et de transformer chaque arrêt inutile en règle. Fini quand le nombre de questions par épique ATW égale celui des seuls motifs d'arrêt.

## Contexte & architecture cible

Dernière épique de la famille `harness`, issue du découpage décidé par Nicolas le 2026-11-28. Le plan, le principe structurant, les contraintes et les décisions structurantes de la famille restent dans [features/harness/harness.epic.md](../harness/harness.epic.md), et le plan de Nicolas dans [features/harness/plan-action-boss.md](../harness/plan-action-boss.md).

Cette épique couvre la généralisation du plan, actions 10 et 11 :

- Action 10, préréglages. Code : le fichier d'état porte les réglages ; `boss atw` et `boss pmf` les écrivent ; étiquette Git avant une épique PMF. Prompt : le Boss, les sous-agents et les hooks lisent ce seul fichier, sans consigne par mode ; `skills/boss-method/SKILL.md` §pmf se réduit à un préréglage. PMF implique ATW : `boss pmf` active aussi l'autonomie d'ATW, ce ne sont pas deux réglages indépendants (OQ-HARNESS-4). PMF reste possible sur develop, sans contrôle de Compound : sur une branche protégée le push échoue et l'erreur remonte (OQ-HARNESS-5).
- Action 11, boucle d'amélioration. Code : rejeu d'une épique dans un worktree jetable, classement des arrêts par motif, trois mesures (questions par épique, part hors liste d'arrêts, rulings annulés après coup), comparaison de deux rapports, lecture du journal `PermissionDenied`. Prompt : le Boss transforme chaque arrêt hors liste en règle ou en contrôle proposé, Nicolas relit.

B12 (`harness-delivery`) est soumis (5bdec6b) : B13 n'est plus bloqué. harness-replay lit aussi les arrêts, le registre, le journal des refus et les rapports de `harness-mechanics` et `harness`.

## Stories de l'epic

- [modes-presets](modes-presets/modes-presets.story.md) — ATW et PMF deviennent deux préréglages du fichier d'état — soumise
- [harness-replay](harness-replay/harness-replay.story.md) — rejouer une épique pour compter les arrêts du Boss — soumise

## Boundaries

Zoom : les packages du module `rb-compound`. Aucun `roadmap.yaml` à la racine : pas de module déclaré. Les noms de commandes et de types sont des esquisses, fixés par designman. Le harnais est écrit en Go (D3 de `harness-mechanics`) : le package `go/internal/harness` existe déjà, avec la sous-commande `rb-compound harness` (voir son README), et `harness write --preset atw|pmf` existe.

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: the packages of the plugin. Nothing points into an app, no loop.

  package `boss-method`
  [modified: modes-presets, harness-replay (references/)]
      │
      │ CLI
      ↓
  package `harness` (go/internal/harness)
  [modified: modes-presets (write --preset, delivered)]
  [new: harness-replay (replay.go)]
      │ reads
      ↓
  state file, PermissionDenied journal   (written by other epics)
```

### CLI API of package `harness` — modified, new

Client code: `boss-method` (le Boss et Nicolas lancent les commandes).

```
rb-compound harness write --preset atw|pmf --batch <Bn> [--epic <epic>]   exit 0, writes the settings of the preset (pmf implies atw)
    --epic required with pmf, names the tag pmf/<epic>/avant
    refused (unknown preset, detached HEAD, existing tag)   exit 1, stderr: one line, the reason
rb-compound harness replay run --epic <path> --ref <git ref> [--budget <usd>]   exit 0 clone prepared, prints the command to launch; 1 refused (unknown ref, epic absent at ref); 5 invalid use
rb-compound harness replay report --dir <replay dir> [--transcript <file>]       exit 0 report written (incomplete replay included); 5 invalid use
rb-compound harness replay compare <before.json> <after.json>                  exit 0 no fail line, 1 rise of out-of-list questions or incomplete report; 5 invalid use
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

* 2026-11-29 — [modes-presets](modes-presets/modes-presets.story.md), lot B13, commit 6f8d973, validée par Nicolas. `harness write --preset atw|pmf` écrit seul les réglages d'un mode ; une reprise avec un autre préréglage ne réécrit que `presets`, `settings` et `delivery.tidy` ; un lancement PMF pose l'étiquette locale `pmf/<epic>/avant` (`--epic` requis) et affiche le retour arrière ; le Boss et les hooks lisent chaque comportement à son réglage, `boss-method` §pmf est réduit au préréglage.
* 2026-11-29 — [harness-replay](harness-replay/harness-replay.story.md), lot B13, commit 45cdd0d, validée par Nicolas. `harness replay run` prépare un clone jetable au ref donné et affiche la commande à lancer, sans jamais exécuter `claude` ; `replay report` classe les arrêts de la transcription par motif 1 à 7 ou hors liste et écrit le rapport (questions, part hors liste, rulings annulés, refus du journal `PermissionDenied`) ; `replay compare` échoue si les arrêts hors liste augmentent ou si un rapport est incomplet. Dernière story de l'épique.

## À faire

Rien : les deux stories de l'épique sont soumises.

## Décisions structurantes

- 2026-11-28 — L'épique `harness` (21 stories en 13 lots) est découpée en quatre épiques séquentielles le long des lots existants : `harness` (B1 à B5), `harness-mechanics` (B6 à B8), `harness-delivery` (B9 à B12) et `harness-tuning` (B13). La numérotation des lots reste globale : le lot est B13, jamais renuméroté, car les stories le citent. B13 est bloqué par B12 (epic `harness-delivery`), levé le 2026-11-29. Décision de Nicolas.
- 2026-11-28 — La liste d'arrêts est fermée à sept motifs : opération irréversible, action sensible côté sécurité, effet de bord hors du worktree non délégué, plan cassé, boundary d'épique non prévue qui casse, dépendance non levée vers une autre épique, budget d'escalade épuisé. Tout le reste, le Boss le tranche et le consigne (plan, action 1, par Nicolas). Le rejeu classe chaque arrêt « motif 1 à 7 » ou « hors liste » d'après cette liste.
- 2026-11-28 — Le coût d'un ruling se choisit parmi trois niveaux imposés, sans champ libre : réversible dans la story, réversible dans l'épique, touche l'extérieur (plan, action 2). Le registre se lit par regex : la mesure des rulings annulés s'appuie dessus.
- 2026-11-28 — Durées et compteurs sont mesurés par le harnais, jamais déclarés par l'agent (plan, action 8).
- 2026-11-28 — Chaque hook du harnais ne fait rien sans fichier d'état, car les hooks d'un plugin tournent dans toutes les sessions. Fichier d'état absent : valeurs normales et hooks inactifs.
- 2026-11-28 — La réponse du Boss à une RLOQ garde la forme existante `lgtm (boss atw)[ : <option>]`. Les rulings s'écrivent dans `decisions-and-questions.md` de l'épique.
- 2026-11-29 — PMF implique ATW : `boss pmf` active aussi l'autonomie d'ATW, les deux ne sont pas des réglages indépendants (OQ-HARNESS-4, Nicolas, 2026-11-28).
- 2026-11-29 — PMF reste possible sur develop, sans contrôle de Compound : une branche protégée fait échouer le push et l'erreur remonte. Le refus « branche protégée » quitte la CLI de `harness write` (OQ-HARNESS-5, Nicolas, 2026-11-28).
- 2026-11-29 — Le harnais est en Go (D3 de `harness-mechanics`) : les esquisses `node harness/*.mjs` deviennent des sous-commandes `rb-compound harness …` dans `go/internal/harness`. Les noms restent des esquisses fixées par designman.
- 2026-11-29 — Le garde de push teste la présence de `pmf` dans `presets`, seul endroit où le code branche sur un nom de préréglage ; aucun champ nouveau dans le fichier d'état (D8 de `decisions-and-questions.md`). Livré avec modes-presets, 6f8d973.
- 2026-11-29 — `pmf on` et `pmf off` restent des mots de session qui n'écrivent rien ; un run du Boss écrit `harness write --preset …` avant son premier commit, et le `write` suivant bascule le préréglage (D6). Livré avec modes-presets, 6f8d973.
- 2026-11-29 — L'étiquette `pmf/<epic>/avant` n'est jamais déplacée : posée sur le HEAD courant au premier lancement PMF, conservée par un `--reset` ou un retour à ATW, et le Boss ne force jamais un push (D7, D14). Livré avec modes-presets, 6f8d973.
- 2026-11-29 — Le rejeu est en deux temps : `replay run` ne lance que `git` et affiche la commande `claude` ; Nicolas la lance, puis `replay report` lit la transcription stream-json. Le harnais n'exécute jamais `claude` (45cdd0d).
- 2026-11-29 — `replay compare` sort 0 sans ligne `fail`, 1 sur une hausse des questions hors liste ou un rapport incomplet, 5 sur usage invalide (version de rapport autre que 1, épiques différentes). Un rejeu incomplet s'écrit quand même (45cdd0d).

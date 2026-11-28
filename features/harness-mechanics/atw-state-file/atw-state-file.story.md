# Story : Le fichier d'état du harnais ATW

**Dernière mise à jour :** 2026-11-28
**Feature :** atw-state-file
**Infix :** ATWSTATEFILE
**Status :** ACTIVE

## Story

En tant que Nicolas, je veux que `boss atw <batch>` écrive un fichier d'état que le Boss relit à chaque étape et que les hooks lisent, afin que le mode, le batch, la livraison, les budgets et le motif d'arrêt vivent hors de la conversation et survivent aux longues sessions.

## Contexte & objectif

Aujourd'hui ATW est un paragraphe de `skills/boss-method/SKILL.md` : sur une longue session, la règle générale « les RLOQ sont pour l'humain » gagne. Le fichier d'état est la pièce 1 de l'action 3 du plan : il rend le mode lisible par du code. Les hooks `Stop` et `SubagentStop` (atw-stop-hook), les contrôles (reintegration-check, boundaries-gate, merge-gate) et les budgets (fixman-budgets) lisent tous ce fichier ; la story est donc seule dans son lot.

Le schéma porte déjà les réglages de l'action 10 (qui répond aux RLOQ, droit de s'arrêter, branche de travail, pull request, rangement des commits, revue) pour que modes-presets n'impose aucune migration. Les deux réglages ATW et PMF étant indépendants (OQ-HARNESS-4 dans `features/harness/harness.epic.md`, Proposition suivie), le fichier ne porte pas un « mode » unique mais des réglages séparés ; le nom du préréglage n'est qu'une étiquette.

## Part code, part prompt

- Code (cette story) : le package `harness/`, `state.mjs`, le schéma JSON, la validation (motif 1 à 7, budgets entiers positifs, champs obligatoires), l'écriture sans état intermédiaire illisible.
- Prompt (cette story) : `boss atw <batch>` appelle `state.mjs write` au lancement ; le Boss relit le fichier à chaque étape et inscrit son arrêt par `state.mjs stop` ; la consigne tient en quelques lignes de `skills/boss-method/SKILL.md`.
- Hors story : les hooks qui lisent le fichier (atw-stop-hook), les compteurs écrits par le harnais (fixman-budgets), la liste des sept motifs (stop-list).

## Acceptance Criteria

- AC-ATWSTATEFILE-1 : Given un worktree sans fichier d'état, When Nicolas lance `boss atw <batch>`, Then un fichier JSON existe à la racine du worktree avec le préréglage, le batch, la livraison, les réglages, les budgets par défaut (5 tours de correction, 3 relances, 15 minutes sans avancée) et aucun arrêt, et git l'ignore
- AC-ATWSTATEFILE-2 : Given une session longue dont le contexte est compacté, When le Boss reprend une étape, Then il retrouve préréglage, batch, budgets et arrêt en relisant le seul fichier, sans question à Nicolas
- AC-ATWSTATEFILE-3 : Given un fichier d'état, When le Boss inscrit un arrêt avec un motif de 1 à 7 et un détail, Then l'arrêt est lu tel quel par tout lecteur ; Given un motif hors de 1 à 7 ou un détail vide, Then la commande échoue, nomme le champ fautif et le fichier reste inchangé
- AC-ATWSTATEFILE-4 : Given un fichier écrit par `boss atw`, When on compare avec celui d'un préréglage pmf, Then les deux portent les mêmes champs et ne diffèrent que par les valeurs : passer d'un mode à l'autre ne demande aucune migration
- AC-ATWSTATEFILE-5 : Given un fichier d'état existant, When Nicolas relance `boss atw` sur le même batch, Then le Boss reprend sans remettre les compteurs à zéro ni perdre le motif d'arrêt déjà inscrit, sauf demande explicite de réinitialisation (OQ-ATWSTATEFILE-1)
- AC-ATWSTATEFILE-6 : Given les cas limites, When ils sont rejoués, Then fichier absent : lecteurs informés « absent », jamais une erreur, les hooks ne font rien ; fichier illisible ou hors schéma : erreur qui nomme le champ, jamais traité comme absent ; écriture interrompue : l'ancien fichier reste valide ; deux worktrees : deux fichiers distincts ; budget ou compteur négatif ou non entier : refusé

## Boundaries

Zoom : packages du plugin. Les noms de commandes et de champs sont des esquisses, fixés par designman.

```
  Arrow = depends on, from client code to the API it uses.

  package `hooks`  [modified by atw-stop-hook, later]
      │ library
      ↓
  package `harness` [new: atw-state-file]
      ↑ CLI
      │
  package `boss-method` [modified: atw-state-file]
```

### CLI API of package `harness` — new

Client code: `boss-method` (le Boss lance les commandes).

```
node harness/state.mjs write --preset atw|pmf --batch <Bn> [--reset]   exit 0, writes the state file
node harness/state.mjs stop --motive 1..7 --detail "<text>"            exit 0, records the stop
node harness/state.mjs read                                            exit 0 prints JSON, exit 3 absent, exit 1 invalid
```

### library API of package `harness` — new

Client code: les hooks et `harness/check.mjs` (stories suivantes), qui lisent seulement.

```ts
type Stop = { motive: number; detail: string }   // motive 1..7
type Budgets = { fixRounds: number; hookRelaunches: number; minutes: number }
type Delivery = { branch: string; merge: "auto-to-develop" | "none"; tidy: boolean }

type HarnessState = {
  presets: string[]       // "atw", "pmf" : étiquettes, pas des modes exclusifs
  batch: string
  delivery: Delivery
  budgets: Budgets
  stop: Stop | null
  // … settings (action 10), counters spent
}

interface StateFile {
  read(): HarnessState | "absent"      // throws on an invalid file
}
```

## Open Questions & Gaps

- OQ-ATWSTATEFILE-1: Quand Nicolas relance `boss atw` sur un état existant, les compteurs de budget repartent-ils à zéro ?
- Proposition: non pour le même batch : le Boss reprend avec ses compteurs et efface seulement l'arrêt traité ; un `--reset` explicite remet tout à zéro, un autre batch écrit un état neuf.
- Rationale: une relance sans mémoire contournerait les budgets (motif 7) ; Nicolas seul sait s'il veut redonner du crédit après un arrêt.
- Rloq: true
- Resolution:

- OQ-ATWSTATEFILE-2: Comment git ignore-t-il le fichier d'état, sans toucher au `.gitignore` versionné de chaque projet ?
- Proposition: `state.mjs write` ajoute le nom du fichier à `.git/info/exclude`, une seule fois.
- Rationale: l'écriture reste dans le dépôt local et ne crée aucun commit ; un `.gitignore` versionné modifierait chaque projet client.
- Rloq: false
- Resolution: lgtm (storyman)

## Documentation updates

- create `harness/README.md` — why: le schéma du fichier d'état, les commandes et les codes de sortie, lus par les stories suivantes
- change `README.md` §Hook — why: le fichier d'état est la condition d'activité de chaque hook du harnais
- change `skills/boss-method/SKILL.md` — why: `boss atw` écrit l'état, le Boss le relit à chaque étape

## Dependencies

- Dep 1: goal-trial (B5) : son compte rendu décide du choix du hook `command`, donc de ce que le fichier d'état doit porter pour les hooks.
- Dep 2: stop-list (B2) : les numéros 1 à 7 validés ici sont le même jeu de constantes que la liste d'arrêts ; le test qui compare les deux vit dans cette story-là.
- Dep 3: Gap-HARNESS-1 (épique) : le champ `delivery` ne s'active que sur une livraison explicite de `boss atw`, d'après sa Proposition ; le push de la branche de feature reste hors de cette story.

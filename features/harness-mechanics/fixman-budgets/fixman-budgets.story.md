# Story : Un bug dans le périmètre se corrige en boucle, dans un budget

**Dernière mise à jour :** 2026-11-28
**Feature :** fixman-budgets
**Infix :** FIXMANBUDGETS
**Status :** ACTIVE

## Story

En tant que Nicolas, je veux qu'en mode ATW un bug du périmètre de l'épique soit répertorié et corrigé en boucle, dans un budget compté par le harnais, afin que le Boss ne me pose aucune question sur un bug qu'il peut corriger et ne s'arrête que budget épuisé (motif 7).

## Context & goal

Aujourd'hui le Boss s'arrête sur des bugs qu'il pourrait corriger lui-même, et rien ne limite ses tentatives. Action 6 du plan : périmètre déclaré, échelle d'escalade, budgets.

Le jugement reste aux agents : ce qui est dans le périmètre, quoi changer entre deux tentatives, quel modèle essayer. L'exactitude va au harnais : les compteurs, le refus d'une tentative identique à la précédente, l'épuisement du budget.

## Jugement et exactitude

- Prompt (`skills/fixman-method/`, chemin ATW de `skills/boss-method/`) : décider qu'un bug est dans le périmètre, le répertorier, choisir ce qui change à chaque tentative (contexte ajouté, tâche découpée, plan corrigé), choisir l'échelon suivant de l'échelle.
- Code (`harness/`, schéma d'état) : compter les tours de correction et les relances, refuser une tentative sans changement sur le même modèle, signaler le budget épuisé, mesurer le temps sans avancée. L'agent ne déclare jamais un compteur.
- Échelle : réessayer avec un changement, Fixman, modèle plus capable, Nicolas (arrêt motif 7).
- Valeurs de départ, réglables dans le fichier d'état : 5 tours de correction, 3 relances, 15 minutes sans avancée (OQ-HARNESS-9 de l'épique, réf : OQ-HARNESS-9).

## Acceptance Criteria

- AC-FIXMANBUDGETS-1 : Given un bug dans le périmètre déclaré de l'épique, When le Boss le rencontre en ATW, Then il est répertorié dans le document fix de l'épique et corrigé en boucle, sans question à Nicolas.
- AC-FIXMANBUDGETS-2 : Given une tentative de correction, When le Boss la lance, Then le harnais l'enregistre avec son modèle et ce qui a changé depuis la précédente, et le compteur de tours monte sans que l'agent le déclare.
- AC-FIXMANBUDGETS-3 : Given une tentative sur le même modèle que la précédente sans aucun changement déclaré, When le Boss la demande, Then le harnais la refuse et le Boss doit changer le contexte, le découpage, le plan ou le modèle.
- AC-FIXMANBUDGETS-4 : Given les tentatives échouées, When le Boss monte l'échelle, Then l'ordre est réessayer avec un changement, Fixman, modèle plus capable, puis Nicolas, sans échelon sauté ni répété à l'identique.
- AC-FIXMANBUDGETS-5 : Given un budget épuisé (tours, relances ou temps sans avancée), When le Boss veut tenter encore, Then le harnais refuse, le Boss s'arrête avec le motif 7 et un détail nommant le bug et les compteurs, et c'est la seule question posée à Nicolas pour ce bug.
- AC-FIXMANBUDGETS-6 : Given un bug dont la correction sort du périmètre, When le Boss le rencontre, Then il suit la proposition de OQ-HARNESS-7 de l'épique (ticket Fixman, poursuite des stories indépendantes, arrêt motif 5 si la suite en dépend), réf : OQ-HARNESS-7.
- AC-FIXMANBUDGETS-7 : Given les cas limites, When ils sont rejoués, Then un bug corrigé qui en fait apparaître un autre ouvre une nouvelle entrée avec son propre budget de tours ; un fichier d'état absent ne compte rien et ne bloque rien ; une correction qui touche l'extérieur est un arrêt, jamais une tentative de plus ; un bug sans reproduction reste répertorié sans tentative comptée.

## Boundaries

Zoom : les packages du plugin, esquisses ; les noms sont fixés par designman.

```
  Arrow = depends on, from client code to the API it uses.

  skill `boss-method`  [modified: atw path]
      │ CLI
      ↓
  package `harness`  [modified: fixman-budgets]
      ↑ prose only
  skill `fixman-method`  [modified: fixman-budgets]
```

### CLI API of package `harness` — modified

Client code: skill `boss-method`.

```
node harness/state.mjs attempt --bug <key> --model <id> --changed "<what differs>"
    exit 0 attempt counted; stdout: remaining rounds
    exit 1 refused; stdout: same-model-no-change | budget-exhausted
```

L'arrêt motif 7 passe par la commande existante `state.mjs stop --motive 7 --detail "<text>"` (atw-state-file).

### library API of package `harness` — modified

```ts
type Attempt = { bug: string; round: number; model: string; changed: string }
type Counters = { rounds: Record<string, number>; hookRelaunches: number; lastProgressAt: string }
// HarnessState gains: attempts: Attempt[]; counters: Counters
```

### library API of skill `fixman-method` — modified

Le Boss lit l'échelle et le contrat de la boucle ; Fixman répertorie, il ne compte pas.

```ts
type Rung = "retry-with-change" | "fixman" | "stronger-model" | "nicolas"
```

## Open Questions & Gaps

### Gaps

- Gap-FIXMANBUDGETS-1: Le Boss ne peut lancer ni Fixman ni aucun agent hors ses huit, alors que la boucle l'exige : l'ajoute-t-on à ses outils ?
- Proposition: oui, `rb-compound:fixman` rejoint les outils de `agents/boss.md`, en ATW seulement.
- Rationale: sans lui, l'échelon Fixman reste une phrase ; l'ajout change la liste des agents que le Boss lance, donc l'API du plugin.
- Rloq: true
- Resolution:

- Gap-FIXMANBUDGETS-2: L'épique dit que Fixman corrige, mais `fixman-method` répertorie seulement et laisse l'agent d'implémentation remplir `Fixed` : qui applique la correction ?
- Proposition: Fixman répertorie et enrichit le document fix, tddman (ou codeman) applique, le Boss tient la boucle.
- Rationale: respecte `fixman-method` (un fichier écrit par Fixman, aucun autre agent appelé) ; l'échelon Fixman devient « réécrire l'entrée avec plus de contexte ».
- Rloq: true
- Resolution:

### Open Questions

- OQ-FIXMANBUDGETS-3: Où l'épique déclare-t-elle son périmètre, ce qui décide si un bug est dedans ou dehors ?
- Proposition: les modules déclarés modifiables par l'épique (mode de boundary de boundaries-gate) ; tant qu'il n'existe pas, les chemins des stories de l'épique.
- Rationale: une seule déclaration pour le périmètre et la porte de boundaries ; le format est lu par un script, donc il engage les autres stories.
- Rloq: true
- Resolution:

- OQ-FIXMANBUDGETS-4: Le budget de tours est-il compté par bug ou pour toute l'épique ?
- Proposition: tours de correction par bug ; relances du hook et minutes sans avancée pour toute l'épique.
- Rationale: un bug difficile n'épuise pas les tours des suivants ; les relances et le temps mesurent la session.
- Rloq: false
- Resolution: lgtm (storyman)

## Documentation updates

- change la section ATW de `README.md` — why: les budgets et leur réglage dans le fichier d'état
- change le document du fichier d'état du package `harness` (créé par atw-state-file) — why: tentatives, compteurs et refus de la commande `attempt`

## Dependencies

- Dep 1: atw-state-file (B6), le schéma d'état et `state.mjs` que cette story étend
- Dep 2: atw-stop-hook (B7), qui valide le numéro 7 et laisse passer l'arrêt
- Dep 3: stop-list (B2), la définition du motif 7 ; atw-instructions (B3), le chemin ATW du Boss que cette story complète
- Dep 4: boundaries-gate (B8, même lot), pour la déclaration du périmètre (OQ-FIXMANBUDGETS-3)

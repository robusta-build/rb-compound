---
lastUpdate: '2026-11-29'
feature: fixman-budgets
infix: FIXMANBUDGETS
status: ACTIVE
---
# Story : Un bug dans le périmètre se corrige en boucle, dans un budget


## Story

En tant que Nicolas, je veux qu'en mode ATW un bug du périmètre de l'épique soit répertorié et corrigé en boucle, dans un budget compté par le harnais, afin que le Boss ne me pose aucune question sur un bug qu'il peut corriger et ne s'arrête que budget épuisé (motif 7).

## Context & goal

Aujourd'hui le Boss s'arrête sur des bugs qu'il pourrait corriger lui-même, et rien ne limite ses tentatives. Action 6 du plan : périmètre déclaré, échelle d'escalade, budgets.

Le jugement reste aux agents : ce qui est dans le périmètre, quoi changer entre deux tentatives, quel modèle essayer. L'exactitude va au harnais : les compteurs, le refus d'une tentative identique à la précédente, l'épuisement du budget.

## Jugement et exactitude

- Prompt (`skills/fixman-method/`, chemin ATW de `skills/boss-method/`) : décider qu'un bug est dans le périmètre, le répertorier, choisir ce qui change à chaque tentative (contexte ajouté, tâche découpée, plan corrigé), choisir l'échelon suivant de l'échelle.
- Code (package Go `go/internal/harness`, schéma d'état) : compter les tours de correction et les relances, refuser une tentative sans changement sur le même modèle, signaler le budget épuisé, mesurer le temps sans avancée. L'agent ne déclare jamais un compteur.
- Échelle : réessayer avec un changement, Fixman, modèle plus capable, Nicolas (arrêt motif 7). Le harnais n'enregistre pas l'échelon : l'ordre vit dans le prompt, et AC-FIXMANBUDGETS-4 se vérifie par un essai, pas par du code. « Plus capable » : le Boss choisit un modèle d'un palier supérieur à celui de la tentative précédente, lu dans le `model:` du frontmatter des agents tant que `compound.yaml` n'existe pas ; le harnais compare des identifiants, sans ordre.
- Valeurs de départ, réglables dans le fichier d'état : 5 tours de correction par bug, 3 relances et 15 minutes sans avancée pour toute l'épique (OQ-HARNESS-9 de l'épique, réf : OQ-HARNESS-9). Le budget de tours est un seul nombre, appliqué à chaque bug ; aucun plafond de tours pour toute la course : le temps sans avancée et le rapport de course signalent une dérive, un plafond s'ajoute si une course en montre le besoin. Seul Nicolas relève un budget, dans le fichier d'état ; le Boss n'édite ni budget ni compteur.
- Avancée : un commit sur le worktree. Le temps se mesure depuis la date de HEAD, ou depuis la première tentative de la boucle si elle est plus récente, à chaque appel de `attempt`.
- Sans changement déclaré : un texte vide, ou égal après trim à celui de la tentative précédente du bug. Un autre modèle sans texte est accepté : le modèle est le changement. La première tentative d'un bug est toujours acceptée. Le texte est déclaré : le harnais le compare, il ne vérifie pas qu'il est vrai.
- Qui fait quoi : Fixman répertorie et enrichit le document fix (l'échelon Fixman est « réécrire l'entrée avec plus de contexte ») ; tddman ou codeman applique la correction ; le Boss tient la boucle. `rb-compound:fixman` rejoint les outils de `agents/boss.md`, en ATW seulement.
- Périmètre : les boundaries que l'épique déclare `Mode : modifiable-by-this-epic`, déclaration lue aussi par la porte de boundaries (boundaries-gate, codée avant cette story). Le contrôle mécanique du diff est celui de la porte : après chaque tentative, le Boss lance `harness check boundaries`, la sortie 1 est un arrêt motif 5. La boucle et cet appel ne sont actifs que si l'épique porte au moins une ligne `Mode :` ; sans elle, aucun périmètre n'est déclaré et la boucle est éteinte (réf : D40).
- Les tests restés rouges après les deux relances de la phase 6 en ATW sont un bug du périmètre et entrent dans la boucle, quand l'épique déclare un périmètre ; sans ligne `Mode :`, ils restent motif 7, comme aujourd'hui. Un agent BLOCKED, un contrôle de design en échec et un submit arrêté restent motif 7.
- Deux captures du même défaut sous deux clés par Fixman ont chacune leur budget : accepté.
- Les programmes du harnais sont en Go (décision structurante de l'épique `harness`, 2026-11-28) : aucun `state.mjs`.

## Acceptance Criteria

- AC-FIXMANBUDGETS-1 : Given un bug dans le périmètre déclaré de l'épique, When le Boss le rencontre en ATW, Then il est répertorié dans le document fix de l'épique et corrigé en boucle, sans question à Nicolas.
- AC-FIXMANBUDGETS-2 : Given une tentative de correction, When le Boss la lance, Then le harnais l'enregistre avec son modèle et le changement déclaré depuis la précédente, et le compteur de tours du bug monte sans que l'agent le déclare ; les compteurs de deux bugs restent séparés.
- AC-FIXMANBUDGETS-3 : Given une tentative sur le même modèle que la précédente avec un changement vide ou identique à celui de la précédente, When le Boss la demande, Then le harnais la refuse et le Boss doit changer le contexte, le découpage, le plan ou le modèle.
- AC-FIXMANBUDGETS-4 : Given les tentatives échouées, When le Boss monte l'échelle, Then l'ordre est réessayer avec un changement, Fixman, modèle plus capable, puis Nicolas, sans échelon sauté ni répété à l'identique (vérifié par un essai : worktree jetable, test en échec posé, budget abaissé à 2, la course finit en motif 7 nommant le bug).
- AC-FIXMANBUDGETS-5 : Given un budget épuisé (tours, relances ou temps sans avancée), When le Boss veut tenter encore, Then le harnais refuse, le refus nomme le compteur épuisé, le Boss s'arrête avec le motif 7 et un détail nommant le bug et les compteurs, et c'est la seule question posée à Nicolas pour ce bug.
- AC-FIXMANBUDGETS-6 : Given un bug dont la correction sort du périmètre, When le Boss le rencontre, Then il suit la proposition de OQ-HARNESS-7 de l'épique (ticket Fixman, poursuite des stories indépendantes, arrêt motif 5 si la suite en dépend), réf : OQ-HARNESS-7.
- AC-FIXMANBUDGETS-7 : Given les cas limites, When ils sont rejoués, Then un bug corrigé qui en fait apparaître un autre ouvre une nouvelle entrée avec son propre budget de tours ; un bug rouvert par `fixman reopen` garde ses tours déjà comptés ; un fichier d'état absent ne compte rien et ne bloque rien (sortie 3) ; une correction qui touche un module en lecture seule est un arrêt motif 5 de la porte, jamais une tentative de plus ; un bug sans reproduction reste répertorié sans tentative comptée.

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

Client code: skill `boss-method`, through the executable `rb-compound`.

```
rb-compound harness attempt --bug <key> --model <id> --changed "<what differs>"
    exit 0 attempt counted; stdout: remaining rounds of the bug
    exit 1 refused; stdout: same-model-no-change | budget-exhausted <counter n/max>
    exit 3 no state file; nothing counted
```

L'arrêt motif 7 passe par la commande existante `rb-compound harness stop --motive 7 --detail "<text>"` (atw-state-file).

### library API of package `harness` — modified

```go
type Attempt struct { Bug string; Round int; Model string; Changed string }
// Counters.FixRounds changes from int to map[string]int (per bug): version 2
type Counters struct { FixRounds map[string]int; HookRelaunches int; LastProgressAt string }
// State gains: Attempts []Attempt
// StateStore gains: Attempt(bug, model, changed string) (remaining int, err error)
```

Le fichier passe à `version: 2` : le changement de type de `counters.fixRounds` impose le bump (notes de conception d'atw-state-file). Un fichier de version 1 se lit avec `fixRounds` abandonné (map vide) et se réécrit en version 2 à la prochaine écriture. `Spent()` et la reprise de `write` ignorent les tours par bug (un bug épuisé refuse une tentative, il n'arrête pas la course) ; `Bump` refuse `fixRounds` : seul `attempt` compte les tours.

### library API of skill `fixman-method` — modified

Le Boss lit l'échelle et le contrat de la boucle ; Fixman répertorie, il ne compte pas.

```
Rung = retry-with-change | fixman | stronger-model | nicolas
```

## Documentation updates

- change la section ATW de `README.md` — why: les budgets et leur réglage dans le fichier d'état
- change `go/internal/harness/README.md` — why: sous-commande `attempt`, tentatives, compteurs par bug, `version` 2

## Dependencies

- Dep 1: atw-state-file (B6), le schéma d'état et le package Go `go/internal/harness` avec sa CLI `rb-compound harness`, que cette story étend
- Dep 2: atw-stop-hook (B7), qui valide le numéro 7 et laisse passer l'arrêt
- Dep 3: stop-list (B2), la définition du motif 7 ; atw-instructions (B3), le chemin ATW du Boss que cette story complète
- Dep 4: boundaries-gate (B8, même lot, codée en premier), pour les lignes `Mode : modifiable-by-this-epic` qui déclarent le périmètre

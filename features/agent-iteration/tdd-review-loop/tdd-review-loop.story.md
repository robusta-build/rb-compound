---
lastUpdate: '2026-12-01'
feature: tdd-review-loop
infix: TDDREVIEW
status: ACTIVE
reintegration: '2026-12-01'
---

# Story : tddman discute les objections de reviewbot et la revue d'épique disparaît

## Story

En tant que Nicolas, je veux que tddman discute les objections de reviewbot au lieu de les exécuter, et que la revue d'épique de `deliver` disparaisse, afin que chaque story soit relue une fois, de façon adversariale, avec ou sans `deliver`.

## Contexte & objectif

agent-levels (D23) a livré le lancement : tddman porte `Agent(rbc:checkbot, rbc:reviewbot)`, lance checkbot après ses tests puis reviewbot en mode story (story, design, diff, sans test ni verdict), et reporte la Review dans son rapport final. Il reste la discussion, les RLOQ de revue et les suppressions. Aujourd'hui tddman ne discute pas : il ne lit pas les objections comme un échange, et `rbc:reviewbot` en mode épique tourne encore en Phase 7 bis de `references/boss/delivery.md`, puis `harness check verdict` et la condition `reviewer` de `harness check gate` lisent son verdict.

Reste donc, par story :

- tddman lit la réponse de reviewbot, corrige ce qu'il juge fondé, répond au reste ; reviewbot maintient ou retire chaque objection ; un désaccord devient une RLOQ ;
- la chaîne de revue d'épique est supprimée : Phase 7 bis, mode épique de reviewbot, `harness check verdict`, `harness verdict write`, `harness check report`, condition `reviewer`, `settings.review`.

La revue a lieu une fois, par story, dans la boucle de tddman. `deliver` ne revoit plus l'épique. Aucune revue n'est lancée en CI par Compound : l'utilisateur lance checkbot ou reviewbot à la main quand il veut. Cela règle Gap-BOSSREDUCTION-1. Le boss n'est pas relancé à chaque échange.

Ce qui ne change pas :

- en rloq, une RLOQ pendante arrête sa story et les autres continuent (agents/boss.md) ; une story bloquée par sa revue suit la même règle en atw ;
- une story SUBMITTED avec des fix en attente ne bloque pas ses dépendantes ;
- une story implémentée par codeman n'entre pas dans la boucle.

## Acceptance Criteria

- AC-TDDREVIEW-1 : Given une story que tddman implémente, avec ou sans `deliver`, en rloq comme en atw, When ses tests sont verts ou qu'il vient de corriger une objection, Then checkbot tourne dans un contexte neuf, puis reviewbot dans un contexte neuf si checkbot est vert, avant le commit ; aucune story passée par tddman n'est commitée sans un checkbot vert et une réponse de reviewbot ; un checkbot rouge après une correction renvoie à la correction sans nouvel appel à reviewbot.
- AC-TDDREVIEW-2 : Given reviewbot lancé, When il relit, Then il ne lit que la story, son design et le diff courant de la story, jamais le compte rendu de tddman, et rend deux jugements, conformité aux AC et qualité (style compris), chaque objection avec sa preuve (fichier et ligne). Déjà livré pour le premier appel (agent-levels).
- AC-TDDREVIEW-3 : Given une objection, When tddman la lit, Then il corrige ce qu'il juge fondé et répond au reste en un paragraphe ; le second appel de reviewbot lit la story, son design, le diff courant (corrections comprises) et chaque objection avec la réponse de tddman, rien d'autre, et maintient ou retire chaque objection ; une objection encore maintenue après la seconde réponse de tddman devient une RLOQ au format `open-question`, que tddman ajoute à la section Open Questions du design de la story (clé `OQ-<INFIX>-n` à la suite du fichier, designman la reprend à son prochain passage).
- AC-TDDREVIEW-4 : Given une RLOQ de revue dans un run atw, When elle est levée, Then le boss la tranche et la signe `lgtm (boss atw)` comme les autres RLOQ du run, jamais le bot qui l'a soulevée, une ligne au registre de décisions ; tddman relancé applique le ruling sans nouvel appel à reviewbot sur cette objection et continue jusqu'au submit ; cette relance ne compte pas dans la borne de deux relances du boss, une relance causée par un échec (réponse illisible, BLOCKED, statut invalide) y compte.
- AC-TDDREVIEW-5 : Given une RLOQ de revue que personne ne tranche dans le run, When le run continue, Then la story s'arrête avec un commit `wip`, les stories qui n'en dépendent pas sont implémentées et soumises, celles qui en dépendent (`Dependencies` de la story, « bloqué par » de l'épique) sont sautées, en rloq comme en atw, et le rapport nomme la story, la clé et les stories sautées.
- AC-TDDREVIEW-6 : Given un run avec `deliver`, When il atteint la livraison, Then aucune revue d'épique n'est lancée, reviewbot ne garde que le mode story, la porte de merge ne lit aucun verdict de revue, les commandes supprimées sont inconnues du harness, et un `.harness-state.json` qui porte encore `settings.review` est lu sans erreur.
- AC-TDDREVIEW-7 : Given les cas limites, When ils sont rejoués, Then un bot qui ne rend aucune réponse lisible est relancé une fois, puis la story est BLOCKED ; un checkbot rouge après des tests verts renvoie à la correction sans lancer reviewbot, jamais compté comme un vert ; une objection sans preuve est ignorée et nommée dans le rapport ; une correction qui corrige une objection et en casse une autre fait lever une nouvelle objection au relancement, le compte de réponses repart par objection, non par story ; deux `pass` sans objection n'écrivent rien dans le design ; une story qui ne touche que de la documentation passe par les deux bots ; un fix d'une story déjà SUBMITTED lance checkbot seul, pas reviewbot.

## Boundaries

Zoom : les packages du plugin. Les agents sont des fichiers de prose ; leur API est leur prompt et leur message final. reviewbot rend sa réponse à tddman dans son message final, sans fichier.

```
  Arrow = depends on, from client code to the API it uses.

  package `agents` [modified: tddman, reviewbot, boss]
    boss   ──launch──→ tddman
    tddman ──launch, fresh context──→ checkbot    (exists)
    tddman ──launch, fresh context──→ reviewbot   (exists, story mode)

  package `harness` [modified]
    boss (deliver) ──CLI──→ harness check gate    (ci, registry)
```

### library API of package `agents` — modified

Seul l'échange est nouveau ; checkbot et reviewbot (mode story) existent.

```ts
type Objection = { what: string; evidence: string; ac?: string }      // no evidence, no objection
type Review = { conformity: "pass" | "fail"; quality: "pass" | "fail"; objections: Objection[] }

interface ReviewBot {
  /** exists: story mode, fresh context; story, design, diff */
  review(story: string): Review;
  /** new: story, design, current diff, and tddman's one-paragraph reply per objection; keeps or withdraws each */
  reply(story: string, answers: { objection: Objection; argument: string }[]): Review;
}
```

### CLI API of package `harness` — modified

- removed : `harness check verdict`, `harness verdict write`, `harness check report`, la condition `reviewer` de `harness check gate`, le fichier `.harness-verdict.json`, le réglage `settings.review` (`full`, `light`) ; les lignes `boundaries:` de `check report` sont déjà parties avec remove-boundaries-gate.
- `harness check gate` passe de `ci`, `reviewer`, `registry` à `ci`, `registry`.

## Documentation updates

- change l'étape Code de la routine dans `skills/compound-routine/SKILL.md` — why : tddman discute les objections de reviewbot
- change la description de la revue (par story, une fois, plus à la livraison ni en CI) dans `README.md` — why : elle ne dépend plus de `deliver`
- change la section Review et la condition `reviewer` de `go/internal/harness/README.md` — why : le verdict de revue, `settings.review` et `harness check report` sont supprimés
- change l'entrée reviewbot (plus de mode épique) et ajoute « objection » dans `skills/compound-routine/references/ubiquitous-language.md` — why : mode épique supprimé, nouveau terme

## Dependencies

- Dep 1 : agent-levels (SUBMITTED, 187096b), lifted : le niveau *bot, checkbot, reviewbot et leur lancement par tddman existent.
- Dep 2 : boss-reduction (SUBMITTED, 2589ea8) : la Phase 6 et `references/boss/delivery.md` sont ceux qu'elle a livrés.
- Dep 3 : remove-boundaries-gate, lifted : la condition `boundaries` et ses lignes sont déjà supprimées.

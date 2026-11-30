---
lastUpdate: '2026-11-30'
feature: tdd-review-loop
infix: TDDREVIEW
status: ACTIVE
---

# Story : tddman fait vérifier puis relire chaque story par deux bots, et discute les objections

## Story

En tant que Nicolas, je veux que tddman fasse vérifier le code de chaque story par checkbot, puis relire par reviewbot, chacun dans un contexte neuf, et qu'il discute les objections de reviewbot au lieu de les exécuter, afin que chaque story soit relue une fois, de façon adversariale, avec ou sans `deliver`.

## Contexte & objectif

Aujourd'hui la relecture indépendante ne tourne qu'avec `deliver` : `rbc:reviewman` relit l'épique entière en Phase 7 bis de `references/boss/delivery.md`, puis `harness check verdict` et la condition `reviewer` de `harness check gate` lisent son verdict. Un run sans `deliver` commite des stories que seul leur auteur a relues. tddman lance le skill `rbc:checker` lui-même et lit son propre résultat.

Cette story place la vérification et la relecture dans la boucle de tddman, par story. Deux bots, dans cet ordre :

- checkbot, statique : build, lint, formatage, tests ; aucun jugement ;
- reviewbot, qualitatif : conformité aux AC, qualité, style ; lancé seulement quand checkbot est vert.

tddman lit la réponse de reviewbot, corrige ce qu'il juge fondé, répond au reste, et lève une RLOQ quand ils ne s'accordent pas.

tddman lance lui-même les deux bots par l'outil Agent (`subagent_type: rbc:checkbot`, puis `rbc:reviewbot`) et porte la discussion avec reviewbot ; `claude -p --agent` sert de repli seulement si l'outil Agent manque. Le boss n'est pas relancé à chaque échange : sa borne de deux relances reste intacte.

La revue a lieu une fois, par story. `deliver` ne lance plus de revue d'épique : la refaire à la livraison coûte cher et n'apporte rien. Aucune revue n'est lancée en CI par Compound : l'utilisateur lance checkbot ou reviewbot à la main quand il veut, éventuellement avec un autre modèle. La relecture ne dépend donc plus de `deliver`, ce qui règle Gap-BOSSREDUCTION-1.

Ce qui ne change pas :

- en rloq, une RLOQ pendante arrête sa story et les autres stories continuent (agents/boss.md, Pipeline Overview) ; une story bloquée par sa revue suit la même règle en atw ;
- une story SUBMITTED avec des fix en attente ne bloque pas ses dépendantes : le bug n'empêche pas la suite ;
- une story implémentée par codeman n'entre pas dans la boucle.

## Acceptance Criteria

- AC-TDDREVIEW-1 : Given une story que tddman implémente, avec ou sans `deliver`, en rloq comme en atw, When ses tests sont verts, Then tddman lance checkbot dans un contexte neuf, puis reviewbot dans un contexte neuf si checkbot est vert, avant le commit de la story et après chaque correction qui suit une objection ; aucune story passée par tddman n'est commitée sans un checkbot vert et une réponse de reviewbot.
- AC-TDDREVIEW-2 : Given reviewbot lancé, When il relit, Then il ne lit que la story, son design et le diff de la story, jamais le compte rendu de tddman, et rend deux jugements, conformité aux AC et qualité (style compris), chaque objection avec sa preuve (fichier et ligne).
- AC-TDDREVIEW-3 : Given une objection, When tddman la lit, Then il corrige ce qu'il juge fondé et répond au reste avec son argument ; reviewbot maintient ou retire chaque objection ; une objection encore maintenue après la seconde réponse de tddman devient une RLOQ au format `open-question`, dans le design de la story.
- AC-TDDREVIEW-4 : Given une RLOQ de revue dans un run atw, When elle est levée, Then le boss la tranche et la signe `lgtm (boss atw)` comme les autres RLOQ du run, jamais le bot qui l'a soulevée, une ligne au registre de décisions, et la story continue jusqu'au submit.
- AC-TDDREVIEW-5 : Given une RLOQ de revue que personne ne tranche dans le run, When le run continue, Then la story s'arrête avec un commit `wip`, les stories qui n'en dépendent pas sont implémentées et soumises, celles qui en dépendent (`Dependencies` de la story, « bloqué par » de l'épique) sont sautées, en rloq comme en atw, et le rapport nomme la story, la clé et les stories sautées.
- AC-TDDREVIEW-6 : Given un run avec `deliver`, When il atteint la livraison, Then aucune revue d'épique n'est lancée et la porte de merge ne lit aucun verdict de revue.
- AC-TDDREVIEW-7 : Given les cas limites, When ils sont rejoués, Then un bot qui ne rend aucune réponse lisible est relancé une fois, puis la story est BLOCKED ; un checkbot rouge après des tests verts chez tddman renvoie à la correction sans lancer reviewbot, jamais compté comme un vert ; une objection sans preuve est ignorée et nommée dans le rapport ; une story qui ne touche que de la documentation passe par les deux bots comme les autres.

## Boundaries

Zoom : les packages du plugin. Les agents sont des fichiers de prose ; leur API est leur prompt et leur message final. reviewbot rend sa réponse à tddman dans son message final, sans fichier.

```
  Arrow = depends on, from client code to the API it uses.

  package `agents` [modified]
    boss   ──launch──→ tddman
    tddman ──launch, fresh context──→ checkbot   (ex-skill checker)
    tddman ──launch, fresh context──→ reviewbot  (ex-reviewman)

  package `harness` [modified]
    boss (deliver) ──CLI──→ harness check gate   (no `reviewer` condition)
```

### library API of package `agents` — modified

```ts
type CheckAnswer = { green: boolean; failures: string[] }             // build, lint, format, tests; no judgement
type ReviewRequest = { story: string; design: string; diff: string }  // never the author's account
type Objection = { what: string; evidence: string; ac?: string }      // no evidence, no objection
type ReviewAnswer = { conformity: "pass" | "fail"; quality: "pass" | "fail"; objections: Objection[] }

interface CheckBot {
  /** fresh context; runs the checks of the touched code */
  check(diff: string): CheckAnswer;
}

interface ReviewBot {
  /** fresh context; launched only after a green CheckAnswer */
  review(req: ReviewRequest): ReviewAnswer;
  /** tddman's reply to each objection; the bot keeps or withdraws it */
  reply(answers: { objection: Objection; argument: string }[]): ReviewAnswer;
}
```

### CLI API of package `harness` — modified

- removed : `harness check verdict`, `harness verdict write`, the `reviewer` condition of `harness check gate`, the file `.harness-verdict.json`, the setting `settings.review` (`full`, `light`).
- removed : `harness check report`, with Phase 7 bis ; its `boundaries:` lines follow remove-boundaries-gate, the AC cited by a test move to reviewbot's review.
- `harness check gate` keeps `ci`, `boundaries`, `registry`.

## Documentation updates

- change l'étape Code de la routine dans `skills/compound-routine/SKILL.md` — why : checkbot puis reviewbot entrent dans la boucle de tddman
- change la description de la revue (par story, une fois, plus à la livraison ni en CI) dans `README.md` — why : elle ne dépend plus de `deliver`
- change la section Review et la condition `reviewer` de `go/internal/harness/README.md` — why : le verdict de revue, `settings.review` et `harness check report` sont supprimés
- change l'entrée reviewman en reviewbot, ajoute checkbot et « objection » dans `skills/compound-routine/references/ubiquitous-language.md` — why : nouveaux noms, nouveau terme

## Dependencies

- Dep 1 : agent-levels, qui introduit le niveau *bot, reviewbot et checkbot ; sans lui, cette story crée les deux bots elle-même.
- Dep 2 : boss-reduction (SUBMITTED, 2589ea8) : la Phase 6 et `references/boss/delivery.md` sont ceux qu'elle a livrés.
- Dep 3 : remove-boundaries-gate, pour les lignes `boundaries:` de `harness check report`, supprimé ici.

# Story : Registre de décisions à trois champs et coût imposé

**Dernière mise à jour :** 2026-11-28
**Feature :** decision-register
**Infix :** DECISIONREG
**Status :** ACTIVE

## Story

En tant que Nicolas, je veux que chaque décision que le Boss prend à la place d'une question soit consignée en trois champs (décidé, pourquoi, coût si faux) avec un coût parmi trois niveaux imposés, afin de relire le registre avant un merge et que la porte de merge puisse le contrôler sans juger.

## Contexte & objectif

Batch B2 de l'épique `harness` (action 2 du plan). Aujourd'hui le Boss écrit une ligne `D<n>` par RLOQ décidée en ATW (`skills/boss-method/SKILL.md` §Sorting Open Questions) : l'option retenue, les options écartées, une confiance `high | medium | low`. Rien n'oblige à dire ce que coûte l'erreur, et un agent sous-estime volontiers le coût de ses choix.

L'épique étend `decisions-and-questions.md` (même fichier, mêmes lignes `D<n>`) au lieu de créer un second registre. Le coût se choisit parmi trois niveaux sans champ libre. « Touche l'extérieur » n'est pas une décision : c'est un arrêt.

## Ce qui est du code, ce qui est du prompt

- Code : le format de ligne et les trois niveaux de coût, lisibles par une regex, que la porte de merge (`merge-gate`) et le relecteur lisent plus tard. Un test compare le format documenté et la regex.
- Prompt : le Boss tranche, choisit le niveau de coût, écrit la ligne ; le Boss reconnaît un coût « touche l'extérieur » et s'arrête au lieu de décider.
- Hors de cette story : le contrôle de la porte de merge lui-même (`merge-gate`), la liste des sept motifs (`stop-list`).

## Acceptance Criteria

- AC-DECISIONREG-1 : Given une RLOQ décidée en ATW, When le Boss la consigne, Then une seule ligne `D<n>` de `decisions-and-questions.md` porte la clé de l'entrée, le fichier, ce qui est décidé, pourquoi (options écartées comprises) et le coût si faux.
- AC-DECISIONREG-2 : Given le champ coût d'une ligne, When il est écrit, Then sa valeur est l'une de `reversible-in-story`, `reversible-in-epic`, `touches-outside` ; toute autre valeur ou un champ libre rend la ligne invalide.
- AC-DECISIONREG-3 : Given une décision dont le coût serait `touches-outside`, When le Boss veut la consigner, Then aucune ligne de décision n'est écrite : le Boss s'arrête sur un motif de la liste d'arrêts, avec son numéro et le détail.
- AC-DECISIONREG-4 : Given le fichier d'une épique, When un script le lit avec une seule regex, Then chaque ligne au nouveau format rend ses champs, et une ligne mal formée est signalée avec son numéro de ligne.
- AC-DECISIONREG-5 : Given un fichier qui contient des lignes `D<n>` de l'ancien format, When le script le lit, Then ces lignes restent intactes et ne sont pas signalées comme invalides.
- AC-DECISIONREG-6 : Given les cas limites, When ils sont rejoués, Then un « pourquoi » vide rend la ligne invalide ; un texte qui contient le séparateur de champs se lit sans glissement ; un numéro `D<n>` n'est jamais réutilisé ; une ligne `touches-outside` écrite à la main est lisible par le script, pour que la porte de merge la refuse.

## Boundaries

Zoom : les packages `boss-method` (consigne) et `harness` (consommateur futur). Les noms sont des esquisses, fixés par designman.

```
  Arrow = depends on, from client code to the API it uses.

  package `boss-method`                    package `harness`
  [modified: register — decision-register]  [read later: merge-gate]
      │                                          │
      │ file format                              │ file format
      ↓                                          ↓
        `decisions-and-questions.md` of the epic
```

### file format API of skill `boss-method` — modified

Client code: le Boss (écrit), `merge-gate` et le relecteur (lisent).

```ts
type Cost = "reversible-in-story" | "reversible-in-epic" | "touches-outside"

type Ruling = { decided: string; why: string; costIfWrong: Cost; origin: string }
```

Ligne du registre, une par décision, lue par une seule regex :

```
- D<n> — atw <key> — <file> — decided: <…>. Why: <…>. Cost-if-wrong: <Cost>. Confidence: high | medium | low.
```

`touches-outside` reste une valeur lisible, pour que la porte de merge refuse une ligne écrite à la main ; le Boss, lui, ne l'écrit jamais comme décision.

## Open Questions & Gaps

- OQ-DECISIONREG-1: Les étiquettes de la ligne et les trois niveaux de coût s'écrivent-ils en anglais, comme la ligne actuelle ?
- Proposition : oui, `decided`, `Why`, `Cost-if-wrong` et les trois niveaux `reversible-in-story`, `reversible-in-epic`, `touches-outside`, qui sont les types de l'épique.
- Rationale : un script lit ces chaînes ; la ligne `D<n>` actuelle est en anglais, le registre s'étend sans migration de langue.
- Rloq : true
- Resolution : lgtm

- OQ-DECISIONREG-2: La confiance `high | medium | low` reste-t-elle sur la ligne à côté du coût ?
- Proposition : oui, en dernier champ ; la confiance mesure le doute du Boss, le coût mesure l'enjeu, les deux se lisent.
- Rationale : la retirer perdrait une information déjà produite sans rien gagner.
- Rloq : false
- Resolution : lgtm (storyman)

- OQ-DECISIONREG-3: Les options écartées ont-elles un champ propre ?
- Proposition : non, elles entrent dans « pourquoi » ; trois champs seulement, comme le plan.
- Rationale : le plan fixe trois champs, et « pourquoi » dit déjà ce qui a été écarté.
- Rloq : false
- Resolution : lgtm (storyman)

## Documentation updates

- change la ligne `D<n>` de `skills/boss-method/SKILL.md` §Sorting Open Questions — why : trois champs et coût imposé remplacent « retained / set aside »
- create un exemple de ligne et la table des trois niveaux dans `skills/boss-method/references/` — why : le Boss et le relecteur y lisent le format exact
- change `README.md` §registre de décisions s'il existe — why : le coût imposé est visible de l'utilisateur

## Dependencies

- Dep 1 : harness-baseline (batch B1), qui mesure les décisions réelles du Boss avant qu'on fixe le format.
- Dep 2 : stop-list (même batch B2) pour le numéro du motif de l'AC-DECISIONREG-3 ; le design peut commencer sans, le code attend.
- Dep 3 : merge-gate (batch B11) lira ce format ; rien à attendre de lui ici.

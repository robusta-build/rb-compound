---
feature: decision-register
infix: DECISIONREG
status: DONE
statusDate: '2026-12-20'
commit: '4a82a01'
branch: 'epic/agent-iteration-4'
---
# Story : Registre de décisions à trois champs et coût imposé

## Story

En tant que Nicolas, je veux que chaque décision que le Boss prend à la place d'une question soit consignée en trois champs (décidé, pourquoi, coût si faux) avec un coût parmi trois niveaux imposés, afin de relire le registre avant un merge et que la porte de merge puisse le contrôler sans juger.

## Contexte & objectif

Batch B2 de l'épique `harness` (action 2 du plan). Chaque décision que le Boss prend en ATW à la place d'une question est une ligne `D<n>` de `decisions-and-questions.md` à trois champs (décidé, pourquoi, coût si faux) plus la confiance, avec un coût parmi trois niveaux imposés. « Touche l'extérieur » n'est pas une décision : c'est un arrêt. Le format est lu par une regex Go (`ReadRegister`) que `merge-gate` (B11) utilisera.

## Livré

### Requirements

- R-DECISIONREG-01 : A decision line follows `- D<n> — <origin> — <file> — decided: <text>. Why: <text>. Cost-if-wrong: <cost>. Confidence: <confidence>.` on a single line.
- R-DECISIONREG-02 : The origin is `atw` or `user`, followed by an entry key or nothing.
- R-DECISIONREG-03 : The cost is one of `reversible-in-story`, `reversible-in-epic`, `touches-outside`, defined by what must be redone to undo the decision; the confidence is one of `high`, `medium`, `low`.
- R-DECISIONREG-04 : `decided` and `Why` are non-empty; `decided` ends at the first `. Why: `, `Why` at the anchored tail.
- R-DECISIONREG-05 : A line holding `decided:` or `Cost-if-wrong:` is new-format and must match whole; every other line is legacy.
- R-DECISIONREG-21 : Each RLOQ decided in atw gets exactly one line; a Boss decision no entry asks gets a keyless `atw` line.
- R-DECISIONREG-22 : `<n>` is the highest D number of the file plus one, legacy lines included; a number is never reused.
- R-DECISIONREG-23 : The line is written before the Resolution; on resume, an existing line for the key and file means no second line.
- R-DECISIONREG-24 : Between two cost levels, the Boss takes the higher one.
- R-DECISIONREG-25 : A `touches-outside` decision writes no line and no Resolution; the Boss stops on a motive of `stop-list.md` with its number and the detail, or re-rates the cost when no motive applies.
- R-DECISIONREG-26 : Outcome lines and the register header never carry `decided:` nor `Cost-if-wrong:`.
- R-DECISIONREG-27 : A written line is never edited nor deleted; a user override is a new `user` line.
- R-DECISIONREG-41 : `harness.ReadRegister(text)` returns the rulings of the new-format lines in file order and the problems with 1-based line numbers, from the text only.
- R-DECISIONREG-42 : A malformed new-format line is a `Malformed` problem and yields no Ruling.
- R-DECISIONREG-43 : Two D-lines with the same number, one of them at least new-format, are a `DuplicateNumber` problem carrying both lines; a gap is not a problem.
- R-DECISIONREG-44 : Two `atw` lines with the same key and file are a `DuplicateKey` problem carrying both lines.
- R-DECISIONREG-45 : A `touches-outside` line is a Ruling with no problem.
- R-DECISIONREG-46 : The reader uses the standard library only and exposes no CLI subcommand.
- R-DECISIONREG-61 : `skills/boss-method/references/decision-register.md` holds the template line, the three levels as a list, the confidence values, the writing rules and a block of example lines.
- R-DECISIONREG-62 : `SKILL.md` §Sorting Open Questions carries the new template line and cites the reference file, with no level definition.
- R-DECISIONREG-63 : A test fails when an example line of the reference does not read as a Ruling without problem, when its level list differs from the `Cost` constants, or when the template line of `SKILL.md` differs from the reference's.

### Acceptance Criteria

- AC-DECISIONREG-1 : Given une RLOQ décidée en ATW, When le Boss la consigne, Then une seule ligne `D<n>` de `decisions-and-questions.md` porte l'origine (`atw` suivi de la clé de l'entrée ; sans clé pour une décision qui ne répond à aucune question, comme un choix de branche), le fichier, ce qui est décidé, pourquoi (options écartées comprises), le coût si faux et la confiance.
- AC-DECISIONREG-2 : Given le champ coût d'une ligne, When il est écrit, Then sa valeur est l'une de `reversible-in-story`, `reversible-in-epic`, `touches-outside` ; toute autre valeur ou un champ libre rend la ligne invalide. Les niveaux se distinguent par ce qu'il faut refaire pour défaire la décision : les seuls fichiers de la story, d'autres stories ou fichiers partagés de l'épique, ou tout ce qui dépasse l'épique ou le worktree. La confiance manquante ou inconnue rend aussi la ligne invalide.
- AC-DECISIONREG-3 : Given une décision dont le coût serait `touches-outside`, When le Boss veut la consigner, Then aucune ligne de décision n'est écrite : le Boss s'arrête sur un motif de la liste d'arrêts, avec son numéro et le détail. Si aucun motif de la liste ne s'applique, le coût était surévalué : le Boss le réévalue, il ne s'arrête pas sur un huitième motif.
- AC-DECISIONREG-4 : Given le fichier d'une épique, When un script le lit avec une seule regex, Then chaque ligne au nouveau format rend ses champs, et une ligne mal formée est signalée avec son numéro de ligne. Une ligne qui porte `decided:` ou `Cost-if-wrong:` est du nouveau format et doit correspondre en entier ; toute autre ligne est de l'ancien format.
- AC-DECISIONREG-5 : Given un fichier qui contient des lignes `D<n>` de l'ancien format, When le script le lit, Then ces lignes restent intactes et ne sont pas signalées comme invalides.
- AC-DECISIONREG-6 : Given les cas limites, When ils sont rejoués, Then un « pourquoi » vide rend la ligne invalide ; un texte qui contient le séparateur de champs se lit sans glissement ; un numéro `D<n>` n'est jamais réutilisé ; une ligne `touches-outside` écrite à la main est lisible par le script, pour que la porte de merge la refuse ; un Boss repris après interruption n'écrit pas de seconde ligne pour une clé qui en a déjà une ; deux lignes de même numéro (deux worktrees fusionnés) sont signalées avec leurs deux numéros de ligne, un trou dans la numérotation n'est pas une erreur ; une décision de l'utilisateur qui contredit celle du Boss s'écrit en nouvelle ligne avec son numéro, la ligne d'origine reste telle quelle.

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

type Confidence = "high" | "medium" | "low"

type Ruling = { decided: string; why: string; costIfWrong: Cost; confidence: Confidence; origin: string }
```

Ligne du registre, une par décision, lue par une seule regex :

```
- D<n> — atw [<key>] — <file> — decided: <…>. Why: <…>. Cost-if-wrong: <Cost>. Confidence: high | medium | low.
```

`touches-outside` reste une valeur lisible, pour que la porte de merge refuse une ligne écrite à la main ; le Boss, lui, ne l'écrit jamais comme décision.

Étiquettes et niveaux de coût sont en anglais, comme la ligne `D<n>` actuelle : un script lit ces chaînes, le registre s'étend sans migration de langue. La confiance `high | medium | low` reste en dernier champ, à côté du coût : elle mesure le doute du Boss, le coût mesure l'enjeu. Les options écartées n'ont pas de champ propre : elles entrent dans `Why`, trois champs seulement (decided, why, coût si faux).

## Décisions

- 2026-11-28 — Le lecteur Go vit dans `go/internal/harness/register.go`, avec `stopmotive.go`. Pourquoi : un seul package `harness`, bibliothèque sans CLI.

## Documentation updates

- changed la ligne `D<n>` dans `skills/boss-method/SKILL.md` §Sorting Open Questions
- created l'exemple de ligne et les trois niveaux dans `skills/boss-method/references/decision-register.md`
- changed `go/README.md` (package `internal/harness`)
- changed `go/go.archi.md` (package `internal/harness`, API `ReadRegister`)
- changed `README.md` §boss, puce `atw`

## Dependencies

- Dep 1 : harness-baseline (B1), livrée, levée
- Dep 2 : stop-list (B2), livrée, levée
- Dep 3 : merge-gate (B11) lira ce format ; rien à attendre de lui ici

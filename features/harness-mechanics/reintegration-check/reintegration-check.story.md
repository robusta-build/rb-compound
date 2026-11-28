# Story : Contrôle mécanique de la réintégration d'un brainstorm

**Dernière mise à jour :** 2026-11-28
**Feature :** reintegration-check
**Infix :** REINTCHECK
**Status :** ACTIVE

## Story

En tant que Nicolas, je veux que le Boss ne passe pas au design file tant que la story n'a pas réintégré les réponses de son brainstorm, afin qu'en ATW la story reste la source de vérité sans que le Boss me demande « dois-je mettre à jour la story ? ».

## Contexte & objectif

Epique `harness`, batch B7, action 5 du plan, partie contrôle. La partie texte (`reintegration-steps`) dit au Boss et à storyman de réécrire le raisonnement de la story et de poser un statut. Un texte ne garantit pas qu'il est suivi : sur une longue session, le Boss saute l'étape.

Le harnais ajoute un contrôle exact, lancé par le Boss avant le design file. Il ne juge pas la qualité de la réécriture : il constate qu'elle a eu lieu.

Répartition :

- Harnais (code) : `node harness/check.mjs reintegration <story>`, exit 0 ou 1, une ligne par contrôle en échec. Constate deux faits : le statut posé par `reintegration-steps` et le mouvement de la story depuis son brainstorm.
- Agents (prompt) : réécrire le raisonnement de la story avec les réponses, poser le statut, lancer le contrôle et corriger sur un échec. Cela relève de `reintegration-steps` et de la consigne du Boss, pas de cette story.

## Acceptance Criteria

- AC-REINTCHECK-1 : Given un brainstorm écrit pour une story qui n'a pas bougé depuis, When le Boss lance le contrôle avant le design file, Then il échoue et une ligne nomme la story et le brainstorm.
- AC-REINTCHECK-2 : Given une story modifiée après son brainstorm et portant le statut de réintégration terminée, When le contrôle est lancé, Then il réussit.
- AC-REINTCHECK-3 : Given une story modifiée mais sans le statut de réintégration terminée, ou portant le statut mais restée identique, When le contrôle est lancé, Then il échoue : les deux faits sont exigés.
- AC-REINTCHECK-4 : Given une story sans brainstorm, When le contrôle est lancé, Then il réussit sans rien exiger.
- AC-REINTCHECK-5 : Given une story réécrite en recopiant le brainstorm, When le contrôle est lancé, Then il réussit : la qualité de la réintégration reste jugée par les agents et le relecteur, jamais par le contrôle.
- AC-REINTCHECK-6 : Given le contrôle lancé hors ATW ou sans fichier d'état, When il s'exécute, Then il donne le même résultat : il lit la story et son brainstorm, pas l'état.
- AC-REINTCHECK-7 : Given les cas limites, When ils sont rejoués, Then story introuvable : échec avec le chemin cherché ; brainstorm sans réponse remplie : même exigence de réintégration ; story modifiée avant la dernière version du brainstorm : échec ; Boss qui relance le contrôle après correction : résultat recalculé, pas mémorisé.

## Boundaries

Le contrôle est une commande du package `harness` (nouveau, créé par `atw-state-file`), appelée par le Boss. Aucun type de la bibliothèque `HarnessState` n'est touché. Le statut lu est défini par `reintegration-steps` : cette story le lit, ne le définit pas.

### CLI API of package `harness` — modified

Client code: `boss-method` (le Boss lance la commande avant le design file).

```
node harness/check.mjs reintegration <story path>
    exit 0 pass, 1 fail
    stdout: one line per failed check, naming the story and the brainstorm
```

## Open Questions & Gaps

- OQ-REINTCHECK-1: Le contrôle couvre-t-il aussi la réintégration de la story vers l'épique, ou la story seule ?
- Proposition: la story seule ; le passage vers l'épique reste une consigne texte de `reintegration-steps`, sans contrôle.
- Rationale: la ligne du batch ne vise que la story ; un second contrôle ajoute un argument à la CLI que le plan ne demande pas.
- Rloq: true
- Resolution:

- OQ-REINTCHECK-2: Comment le contrôle constate-t-il que la story a bougé depuis son brainstorm ?
- Proposition: par l'historique git de la story comparé à celui du brainstorm, hors dossier non suivi.
- Rationale: une date de fichier change sans contenu et ne survit pas à un clone ; git est déjà l'outil des contrôles du harnais. Le choix final revient à designman.
- Rloq: false
- Resolution: lgtm (storyman)

## Documentation updates

- create the `reintegration` command in `harness/README.md` — why: lister la CLI du package avec ses codes de sortie.
- change the design phase in `skills/boss-method/SKILL.md` — why: le Boss lance le contrôle avant le design file (texte porté par `reintegration-steps`, ce bullet ne couvre que l'appel).

## Dependencies

- Dep 1: `reintegration-steps` (batch B4) — définit le statut de réintégration que le contrôle lit ; son format et son emplacement dépendent de OQ-REINTEGRATION-1 de `features/harness/reintegration-steps` (proposition : une ligne `**Réintégration :** faite (AAAA-MM-JJ)` à côté de `**Status :**`).
- Dep 2: `atw-state-file` (batch B6) — crée le package `harness/` et son point d'entrée `check.mjs`.

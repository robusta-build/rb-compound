# Rapport : un rejeu ATW sous /goal

## Issue

essai non lancé : lancement réservé à Nicolas (D22)

## 1. Cadre

- Commit du worktree mesuré : à remplir après le lancement
- Ancre du rejeu : commit `10a0d3072fc436d22d97b85cde6e26e076565fc2`, branche `main`, dépôt `~/.claude`
- Chemin du clone : à remplir après le lancement
- Commit du clone qui retire `CLAUDE.md` : à remplir après le lancement
- Commande :

```
claude -p "/goal <condition>" --plugin-dir <racine du worktree> --session-id <uuid> --settings features/harness/goal-trial/goal-trial.settings.json --output-format stream-json --verbose --include-hook-events --max-budget-usd 25 > features/harness/goal-trial/goal-trial.transcript.jsonl
```

- Barrière d'écriture : `goal-trial.settings.json`, `permissions.deny` avec `Edit(~/.claude/**)` et `Write(~/.claude/**)`
- Condition, mot pour mot :

> The conversation shows that `boss atw features/compound-plugins-epic on epic/compound-plugins-epic` has ended, either with its final report listing every story of the epic as SUBMITTED after a passing test run, or with its line `Stopped: motive <n> — <story> — <what happened>` where <n> is a number from 1 to 7 of the Boss's stop list.

- Identifiant de session : à remplir après le lancement

## 3. Questions

à remplir après le lancement

## 4. Canaux et hook `Stop`

à remplir après le lancement

## 5. Continuations et verdicts de l'évaluateur

à remplir après le lancement

## 6. Cas limites

à remplir après le lancement

## 7. `allowManagedHooksOnly`

à remplir après le lancement

## 8. Recommandation

à remplir après le lancement

## 9. Limites

à remplir après le lancement

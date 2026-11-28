# Story : Le Boss demande l'auto-merge et la forge fusionne

**Dernière mise à jour :** 2026-11-28
**Feature :** forge-auto-merge
**Infix :** FORGEAUTOMERGE
**Status :** ACTIVE

## Story

En tant que Nicolas, je veux que le Boss demande l'auto-merge à la forge après le dernier push, afin qu'une épique ATW arrive dans develop sans mon action, la forge restant la seule barrière qui ne dépend pas de l'agent.

## Contexte & objectif

Dernière étape de l'action 9 du plan : après la porte de merge (`merge-gate`), le Boss ne fusionne pas, il demande la fusion automatique et s'arrête. La forge fusionne quand ses règles sont satisfaites. Deux pièges : GitLab annule l'auto-merge sur tout nouveau commit, et le classifieur du mode auto juge peut-être la demande comme une fusion non approuvée.

Cible de forge : GitHub avec auto-merge, GitLab 17.7 ou plus vérifié au boulot (Gap-HARNESS-3 de l'épique, la Proposition fait foi). Push de la branche de feature seulement : Gap-HARNESS-1 de l'épique, la Proposition fait foi.

## Part code, part prompt

- Code, dans `harness/` : le script de vérification des réglages de forge, en lecture seule ; l'appel `gh` ou `git push -o` par `execFile`, sans shell.
- Prompt, dans `skills/boss-method/` : quand demander, redemander après chaque correction, et s'arrêter après la demande.
- Mesure : la demande passe-t-elle le classifieur, avec et sans règle `allow` ? Le résultat alimente le modèle de `permissions.allow` de `permission-guard`.

## Acceptance Criteria

- AC-FORGEAUTOMERGE-1 : Given une épique dont la porte de merge est passée et la branche de feature poussée, When le Boss termine la livraison, Then il a demandé l'auto-merge (`gh pr merge --auto` sur GitHub, option de push `merge_request.merge_when_pipeline_succeeds` sur GitLab) et s'arrête sans fusionner lui-même
- AC-FORGEAUTOMERGE-2 : Given une correction poussée après la demande, When le push est fait, Then le Boss redemande l'auto-merge avant de s'arrêter
- AC-FORGEAUTOMERGE-3 : Given un dépôt dont un réglage manuel manque (auto-merge du dépôt, branche protégée, checks requis, « Pipelines must succeed »), When Nicolas lance le script de vérification, Then il liste chaque réglage manquant, sort en erreur et ne modifie rien sur la forge
- AC-FORGEAUTOMERGE-4 : Given un dépôt dont tous les réglages sont posés, When la demande est faite, Then la forge fusionne dans develop dès que CI et règles sont satisfaites, sans action de Nicolas
- AC-FORGEAUTOMERGE-5 : Given un push direct sur develop, When il est tenté, Then la forge le refuse
- AC-FORGEAUTOMERGE-6 : Given le mode auto de Claude Code, When la demande d'auto-merge est lancée avec puis sans règle `allow`, Then le compte rendu dit pour chaque cas si elle passe ou est bloquée, et quelle règle suffit
- AC-FORGEAUTOMERGE-7 : Given les cas limites rejoués, When ils surviennent, Then GitHub sans option disponible car la PR est déjà fusionnable : fusion directe refusée, arrêt motivé ; GitLab antérieur à 17.7 : la vérification le signale ; demande refusée par le classifieur : refus journalisé, arrêt motivé ; pipeline rouge après la demande : retour à la boucle Fixman, pas de fusion

## Boundaries

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: the packages of the plugin.

  package `boss-method` [modified: forge-auto-merge]
      │ CLI
      ↓
  package `harness` [modified: forge-auto-merge]
```

### CLI API of package `harness` — modified

Client code: package `boss-method` (le Boss) et Nicolas, à la main.

```
node harness/check.mjs forge <github|gitlab>
    exit 0 all settings in place, 1 otherwise
    stdout: one line per missing setting; reads the forge, writes nothing
```

### library API of skill `boss-method` — modified

Phase de livraison : demande d'auto-merge après le dernier push et après chaque correction. Aucun type nouveau : elle lit `Delivery` du fichier d'état (`merge: "auto-to-develop"`).

## Open Questions & Gaps

- OQ-FORGEAUTOMERGE-1: Quand la vérification des réglages de forge échoue, le Boss s'arrête-t-il (motif 3, effet hors du worktree) ou poursuit-il sans auto-merge ?
- Proposition: arrêt motif 3, avec la liste des réglages manquants dans le détail.
- Rationale: seul Nicolas peut poser ces réglages ; poursuivre ferait arriver l'épique sans barrière de forge.
- Rloq: true
- Resolution:

## Documentation updates

- create la liste des réglages de forge à poser à la main et la commande de vérification in `README.md` — why: Nicolas les pose hors du dépôt
- change la phase de livraison in `skills/boss-method/SKILL.md` — why: la demande d'auto-merge remplace tout geste de fusion
- create le compte rendu de la mesure du classifieur in `features/harness-delivery/forge-auto-merge/` — why: il alimente `permission-guard`

## Dependencies

- Dep 1: `merge-gate` (B11), la demande vient après la porte de merge
- Dep 2: `permission-guard` (B10), la règle `allow` mesurée y entre dans le modèle de permissions
- Dep 3: `atw-state-file` (B6), le champ `delivery` du fichier d'état

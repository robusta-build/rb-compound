---
lastUpdate: '2026-11-28'
feature: reintegration-check
infix: REINTCHECK
status: ACTIVE
---
# Story : Contrôle mécanique de la réintégration d'un brainstorm


## Story

En tant que Nicolas, je veux que le Boss ne passe pas au design file tant que la story n'a pas réintégré les réponses de son brainstorm, afin qu'en ATW la story reste la source de vérité sans que le Boss me demande « dois-je mettre à jour la story ? ».

## Contexte & objectif

Epique `harness`, batch B7, action 5 du plan, partie contrôle. La partie texte (`reintegration-steps`, livrée) dit au Boss et à storyman de réécrire le raisonnement de la story et de poser la clé de frontmatter `reintegration`. Un texte ne garantit pas qu'il est suivi : sur une longue session, le Boss saute l'étape.

Le harnais ajoute un contrôle exact, lancé par le Boss avant le design file. Il ne juge pas la qualité de la réécriture : il constate qu'elle a eu lieu. Il couvre la story seule ; le passage vers l'épique reste une consigne texte de `reintegration-steps`, sans contrôle (Réf : OQ-REINTCHECK-1).

Répartition :

- Harnais (code Go) : la sous-commande `harness check reintegration <story>` de l'exécutable `rb-compound`, dans le package `go/internal/harness`. Elle constate deux faits. La clé `reintegration` au sens de `reintegration-steps` : présente, lisible, et égale ou postérieure au `lastUpdate` du brainstorm (comparaison au jour, en texte ; brainstorm sans date lisible : la présence suffit). Le mouvement de la story depuis son brainstorm, lu dans l'historique git (Réf : OQ-REINTCHECK-2). Le fait git ne vaut que comme preuve : il échoue quand git montre la story commitée avant la dernière modification du brainstorm et propre dans l'arbre de travail, et s'abstient quand il ne peut pas ordonner les deux fichiers (même commit, rien de commité, pas de dépôt). La clé et sa date s'appliquent toujours (Réf : OQ-REINTCHECK-4). Le choix final du mécanisme git revient à designman.
- Sortie : une ligne par fait en échec, `<chemin story> : <raison> (brainstorm <chemin brainstorm>)`, avec une raison en mots simples (`no reintegration key`, `reintegration older than brainstorm`, `story unchanged since brainstorm`). Exit 0 réussite, 1 contrôle en échec, 5 usage invalide (chemin absent, nom de contrôle inconnu, story introuvable) : le Boss corrige la story sur 1, sa propre commande sur 5 (Réf : OQ-REINTCHECK-3).
- Agents (prompt) : réécrire le raisonnement de la story avec les réponses, poser la clé, lancer le contrôle et corriger sur un échec. Cela relève de `reintegration-steps` et de la consigne du Boss, pas de cette story.

## Acceptance Criteria

- AC-REINTCHECK-1 : Given un brainstorm écrit pour une story qui n'a pas bougé depuis (git la montre commitée avant le brainstorm et propre), When le Boss lance le contrôle avant le design file, Then il échoue et une ligne nomme la story et le brainstorm.
- AC-REINTCHECK-2 : Given une story modifiée après son brainstorm et portant la clé `reintegration` à jour, When le contrôle est lancé, Then il réussit ; une clé datée du même jour que le brainstorm est à jour.
- AC-REINTCHECK-3 : Given une story sans clé `reintegration`, ou à clé illisible ou plus ancienne que le brainstorm, ou portant une clé à jour mais restée identique depuis le brainstorm (clé nue posée le jour du brainstorm, clé d'un brainstorm antérieur du même jour, story rouverte après SUBMITTED avec un nouveau brainstorm), When le contrôle est lancé, Then il échoue : les deux faits sont exigés.
- AC-REINTCHECK-4 : Given une story sans brainstorm, When le contrôle est lancé, Then il réussit sans rien exiger ; Given un brainstorm sans date lisible, Then la présence de la clé suffit.
- AC-REINTCHECK-5 : Given une story réécrite en recopiant le brainstorm, ou touchée seulement par un changement de `lastUpdate` avec une clé à jour, When le contrôle est lancé, Then il réussit : la qualité de la réintégration reste jugée par les agents et le relecteur, jamais par le contrôle.
- AC-REINTCHECK-6 : Given le contrôle lancé hors ATW, sans fichier d'état, ou sans dépôt git, ou avec story et brainstorm commités ensemble ou non commités, When il s'exécute, Then il lit la story, son brainstorm et git, jamais le fichier d'état, et le fait git s'abstient quand il ne peut pas prouver : la clé et sa date décident seules.
- AC-REINTCHECK-7 : Given les cas limites, When ils sont rejoués, Then story introuvable : usage invalide, exit 5, chemin sur stderr, pas un échec de réintégration ; brainstorm sans réponse remplie : même exigence de réintégration ; story modifiée avant la dernière version du brainstorm : échec ; Boss qui relance le contrôle après correction : résultat recalculé, pas mémorisé.

## Boundaries

Le contrôle est une sous-commande de l'exécutable `go/bin/rb-compound`, dans le package `go/internal/harness` créé par `stop-list` et étendu par `atw-state-file` (commande `harness`). Aucun type du fichier d'état n'est touché. La clé `reintegration` et son gate sont définis par `reintegration-steps` : cette story les lit, ne les définit pas ; le paquet `go/internal/frontmatter` la connaît déjà.

### CLI API of command `harness` — modified

Client code: `boss-method` (le Boss lance la commande avant le design file).

```
rb-compound harness check reintegration <story path>
    exit 0 pass, 1 check failed, 5 invalid use (no path, unknown check name, story not found)
    stdout: one line per failed fact: <story path>: <reason> (brainstorm <brainstorm path>)
    stderr: the invalid use, one line
```

Les autres sous-commandes et leurs codes de sortie ne changent pas.

## Documentation updates

- change `go/internal/harness/README.md` — why: ajouter `check reintegration` à la liste des commandes avec ses codes de sortie 0, 1 et 5.
- change the design phase in `skills/boss-method/SKILL.md` — why: le Boss lance le contrôle avant le design file (texte porté par `reintegration-steps`, ce bullet ne couvre que l'appel).

## Dependencies

- Dep 1: `reintegration-steps` (batch B4), lifted — définit la clé `reintegration` et son gate (`features/harness/reintegration-steps/`).
- Dep 2: `atw-state-file` (batch B6), lifted — crée la sous-commande `harness` de `rb-compound` (commit 3d2483d).

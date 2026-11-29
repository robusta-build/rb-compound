---
lastUpdate: '2026-11-30'
feature: boss-reduction
infix: BOSSREDUCTION
status: ACTIVE
reintegration: '2026-11-30'
---
# Story : Réduire le Boss sous 7 574 mots, sans perdre une règle que le Go n'applique pas

## Story

En tant que Nicolas, je veux que `agents/boss.md` pèse moins que l'ancien agent (7 574 mots) en ne décrivant plus ce que le Go garantit déjà, afin d'avoir un Boss plus court à lire, à faire évoluer et à faire tenir dans le contexte d'un run.

## Contexte & objectif

Lot B5 de l'épique [agent-iteration](../agent-iteration.epic.md). Après B2 à B4, `agents/boss.md` pèse 9 933 mots (`wc -w`) ; `references/boss/` n'existe pas encore. Il faut retirer au moins 2 360 mots.

L'entrée est le rapport [audit-boss.report.md](../audit-boss/audit-boss.report.md) : règle par règle, sa classe (Go, en partie, prose seule), son poids, les doublons, les contradictions et la liste inverse des commandes. Son estimation donne 7 433 mots pour 12 737 mesurés, soit 141 sous la cible ; avec les 9 933 d'aujourd'hui, la marge est de l'ordre de 50 mots. Elle est étroite : rien ne se rajoute pendant la réduction.

Le principe : une règle que le Go applique se réduit à l'appel de la commande (et, pour `en partie`, à la part qui reste en prose). Le format d'une ligne de registre, les codes de sortie, la grammaire d'un champ que le Go valide ne se répètent plus. Les règles `prose seule` restent, reformulées plus court ; les doublons disparaissent.

## Réduction : mesure, lecture à la demande, contradiction Status

- Mesure : `wc -w` de `agents/boss.md` plus tout fichier de `references/boss/` qu'il lit, tous comptés même s'ils ne se lisent que dans un cas. Déplacer du texte dans un fichier ne rapporte aucun mot : cela évite la lecture hors `deliver`. Le `description` du frontmatter compte.
- Lecture à la demande : Review (phase 7 bis), `tidy run`, Delivery, Pull request et auto-merge, Merge gate vont dans `references/boss/delivery.md`, lu seulement quand `harness read` montre `delivery.branch`, posé par `deliver`. Sans `deliver` : ni revue, ni `tidy run`, ni lecture du fichier. L'ordre `tidy`, `forge`, revue, porte, `auto-merge` est inchangé.
- Les titres `## ATW instructions`, `## Decision register` et la liste d'arrêt restent : le hook les cite dans ses refus.
- Ordre des coupes : doublons, règles Go, en partie, texte écrit après l'audit (environ 183 mots, sans ligne d'audit : en-têtes, `description`, citations `Design:`), puis exemples et reformulations (exemples REJECT/ACCEPT, syntaxe de requête, deux exemples d'OQ pertinente, détail du format du rapport), jamais une règle de comportement. On s'arrête au premier compte sous 7 574, avec 30 mots de marge.
- Une règle que le Boss écrit et que le Go ne valide qu'après coup (ligne de registre, signature `lgtm (boss atw)`, niveaux de coût, confiance, origine) garde une ligne de format et les noms des valeurs : sans elle, un run atw sans `deliver` écrit des lignes que personne ne contrôle (seule la livraison appelle `harness check gate`).
- Contradiction `Status:` (Hors batch de l'épique), tranchée : le Go gagne. Dès qu'un fichier d'état est actif, le hook refuse le retour de tout agent Compound sans bloc `Status:`, `Mode: atw` ou non. Une seule règle dit que tout sous-agent d'un run avec fichier d'état termine par `Status:`, un bloc absent ou invalide valant BLOCKED ; la ligne « défaut de lancement » disparaît. Dans un run rloq, sans fichier d'état ni hook, le résultat se lit comme avant, mode normal. `Mode: atw` ne règle que le protocole de décision, réservé à storyman, bsman, designman, tddman, fixman et reviewman.
- Rejeu : le run imprime les deux lignes `rbc harness replay run`, "avant" = 24bf058, "après" = le commit de la réduction, epique et `--budget` en espaces réservés pour Nicolas. Nicolas lance chaque rejeu (D4 de `harness-tuning`), le Boss jamais.
- Hors périmètre : un test Go qui échoue au-delà de 7 574 mots (le chiffre est dans le rapport de run) ; le `Status:` des autres agents.

## Critères d'acceptation

- AC-BOSSREDUCTION-1 : Given `agents/boss.md` réduit, When on compte `wc -w` de l'agent et des fichiers de `references/boss/` qu'il lit, Then le total est inférieur à 7 574 mots, et le rapport de run donne le chiffre avant (9 933 à 24bf058) et après.
- AC-BOSSREDUCTION-2 : Given une règle classée Go ou en partie par l'audit, When on la lit dans le Boss, Then elle se réduit à l'appel de la commande (plus la part restée en prose pour `en partie`), sauf une ligne de format et les noms de valeurs pour ce que le Boss écrit et que le Go valide après ; chaque doublon de l'audit est supprimé ; le rapport rattache chaque coupe à une ligne de l'audit (`<id> : mots avant -> après`), ou la nomme "hors audit" avec ses mots avant et après.
- AC-BOSSREDUCTION-3 : Given un run sans le mot `deliver`, When le Boss avance, Then il ne lit ni la revue, ni la livraison, ni la porte de merge, et ne lance pas `tidy run` ; avec `deliver`, il lit `references/boss/delivery.md` à l'entrée de la phase et l'ordre `tidy`, `forge`, revue, porte, `auto-merge` est inchangé.
- AC-BOSSREDUCTION-4 : Given la contradiction `Status:`, When on lit le Boss, Then une seule règle dit que tout sous-agent d'un run avec fichier d'état termine par `Status:` ; aucune phrase ne réserve la ligne aux agents lancés avec `Mode: atw` ; la ligne « défaut de lancement » est supprimée ; dans un run rloq, un résultat sans `Status:` se lit comme avant et ne vaut pas BLOCKED.
- AC-BOSSREDUCTION-5 : Given les rejeux avant et après, When Nicolas les lance et lit `rbc harness replay compare`, Then la part de questions hors liste ne monte pas et la comparaison sort 0 ; si la première comparaison sort 1 sur une seule hausse, il rejoue l'"après" une fois et la story se juge sur la seconde ; le rapport porte les deux commandes préparées, et la story n'est pas validée sur ce point tant que Nicolas n'a pas lancé les rejeux.
- AC-BOSSREDUCTION-6 : Given le dépôt après la réduction, When le checker tourne, Then il est vert : les tests Go qui lisent des sections de `agents/boss.md` (registre, exemples et niveaux, liste d'arrêt) lisent ce qui reste ; un test qui fige une prose retirée est adapté dans le même commit, jamais supprimé en silence.
- AC-BOSSREDUCTION-7 : Given les cas limites, When ils sont rejoués, Then aucune règle `prose seule` de l'audit n'a perdu son effet (le rapport donne, par ligne gardée, ses mots et la phrase d'ancrage qui porte l'effet) ; pmf, rloq et atw gardent leur flux ; les motifs d'arrêt 1 à 7 sont intacts ; un run sans ligne `Mode :` dans l'épique s'arrête sur le motif 7 ; `boss atw <epic> until design deliver` ne lit jamais le fichier de livraison, ni un run rloq avec `deliver` (pas de `harness write`), ni un run sans `delivery.branch` arrivé à la fin des stories (il passe à la phase 8) ; aucun mot ne réintroduit `boss prepare`, `boss roadmap`, `rb-compound:` ou un chemin absolu de home.

## Boundaries

Deux blocs touchés ; le Go est lu, jamais modifié (hors adaptation d'un test, AC-6).

### library API of package `agents` — modified

Mode : modifiable-by-this-epic
Path : agents

```ts
type Agent = { name: "boss"; body: string }   // body + side files < 7574 words
```

### library API of package `references` — modified

Mode : modifiable-by-this-epic
Path : references

```ts
type SideFile = { agent: "boss"; path: string }   // references/boss/delivery.md, read with Read when delivery.branch is set
```

## Documentation updates

- change la description de la lecture de la revue, de `tidy run` et de la livraison (avec `deliver` seulement) dans `README.md` — why: le Boss ne les lit plus à chaque run
- change le passage sur `Status:` des sous-agents dans `skills/compound-routine/SKILL.md`, s'il réserve la ligne à `Mode: atw` (aucune phrase de ce type aujourd'hui, la mise à jour peut être vide) — why: contradiction tranchée avec le hook

## Dépendances

- Dep 1: B4 livré (`rbc-prefix`, commit eaedeb0) ; la réduction travaille sur les chemins et noms `rbc`.
- Dep 2: les rejeux (AC-5) sont lancés par Nicolas ; la réduction se code sans eux, la validation de la story les attend.
- Dep 3: les réglages de permission du Boss (Hors batch de l'épique) : si les invites reviennent aux premiers runs sous `rbc`, la reprise se fait dans ce lot.

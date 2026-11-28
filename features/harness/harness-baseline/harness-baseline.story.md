# Story : mesure de départ des questions du Boss

**Dernière mise à jour :** 2026-11-28
**Feature :** harness-baseline
**Infix :** BASELINE
**Status :** ACTIVE

## Story

En tant que Nicolas, je veux savoir combien de questions le Boss m'a posées sur une épique récente, par quel canal, et lesquelles étaient légitimes, afin de réécrire ses consignes et de poser le harnais sur des chiffres et non sur une impression de 25 questions.

## Contexte & objectif

Le plan (`plan-action-boss.md`) part d'un constat : environ 25 demandes d'avis sur une épique. Aucune mesure ne le confirme, et rien ne dit quelles questions étaient de vrais arrêts. Cette story établit le point de départ de l'action 11 et alimente B2 à B4 (liste d'arrêts, registre, RLOQ, réintégration), puis B5 et B7 (canal des questions, hooks).

Le journal d'action-audit (`~/.claude/action-audit/<mois>.jsonl`) ne porte aucune ligne `AskUserQuestion` ni texte de question : il ne sert qu'à retrouver les sessions du Boss par projet, date et cible. Le texte des questions est dans les transcripts de session.

La story livre une mesure et un classement. Elle ne modifie aucun fichier du plugin.

## Part du code, part du jugement

- Code, qui doit être exact : extraire les questions des transcripts, les compter par épique et par canal, produire des totaux identiques à chaque relance. Un script jetable, pas livré dans le plugin.
- Jugement, par l'agent : classer chaque question contre la liste des sept motifs de l'épique (« Décisions structurantes ») et nommer sa cause.
- Nicolas relit le classement avant que B2 démarre.

## Acceptance Criteria

- AC-BASELINE-1 : Given les sessions du Boss sur les épiques récentes, When la mesure est lancée, Then le rapport donne pour chaque épique candidate le nombre de questions posées à Nicolas, et retient celle qui en compte le plus.
- AC-BASELINE-2 : Given l'épique retenue, When Nicolas lit le rapport, Then chaque question est listée avec sa date, sa story, son canal et son libellé abrégé, et le total par canal est donné.
- AC-BASELINE-3 : Given une question, When elle est classée, Then elle porte soit le numéro d'un motif d'arrêt (1 à 7) avec une phrase de raison, soit « décision à trancher », et dans les deux cas une cause parmi RLOQ en ATW, bug corrigeable, réintégration d'un brainstorm, autre.
- AC-BASELINE-4 : Given le classement, When Nicolas lit les totaux, Then il voit le nombre de questions par classe, la part hors liste d'arrêts, et le nombre par cause : la mesure de départ des actions 1 à 6.
- AC-BASELINE-5 : Given les canaux relevés, When Nicolas lit la conclusion, Then elle dit comment le Boss pose ses questions (fin de tour, outil de question, fichier, relais par la session appelante) et lesquels un hook `Stop` ne voit pas.
- AC-BASELINE-6 : Given l'épique retenue, When le rapport est clos, Then il nomme le commit de départ et la branche qui permettent de la rejouer, pour goal-trial (B5) et harness-replay (B13).
- AC-BASELINE-7 : Given les cas limites, When ils sont rejoués, Then une question relayée par la session appelante est comptée une fois ; une même question reposée après réponse est comptée deux fois ; une session déjà purgée rend le total borné par le bas et le dit ; une question posée hors ATW est comptée et marquée ; deux lancements du script donnent les mêmes totaux.

## Boundaries

Aucune API touchée : la story lit des traces locales et écrit un rapport dans son propre dossier. Aucun fichier du plugin n'est modifié.

## Open Questions & Gaps

### Gaps

- Gap-BASELINE-1: L'épique cite le journal action-audit (lignes `AskUserQuestion`), qui n'en contient aucune ni aucun texte de question : quelle source lit-on ?
- Proposition : les transcripts de session de Claude Code (`~/.claude/projects/`), le journal ne servant qu'à retrouver les sessions du Boss.
- Rationale : seuls les transcripts portent le texte des questions et les appels de l'outil de question ; ils vivent hors du dépôt, sur la machine de Nicolas.
- Rloq : true
- Resolution:

### Open Questions

- OQ-BASELINE-2: Où vit le script d'extraction, dans le plugin ou dans le dossier de la story ?
- Proposition : dans le dossier de la story, jetable ; harness-replay (B13) en reprend l'idée dans `harness/`.
- Rationale : le package `harness/` n'existe qu'à partir de B6, et la story ne touche aucun fichier du plugin.
- Rloq : false
- Resolution: lgtm (storyman)

## Dependencies

- Dep 1 : aucune en amont. La liste des sept motifs est dans l'épique ; `stop-list` n'existe pas encore.
- Aval : B2 est bloqué par cette story ; goal-trial (B5) rejoue l'épique retenue.

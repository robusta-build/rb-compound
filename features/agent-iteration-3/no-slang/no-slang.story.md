---
feature: no-slang
epic: agent-iteration-3
infix: NOSLANG
status: ACTIVE
dependsOn: lgtm-ok
resolved: '2026-12-12'
---
# Story : RB Compound ne porte aucun slang

## Story

En tant que Nicolas, je veux que le plugin RB Compound ne définisse aucun mot de slang conversationnel afin qu'il fonctionne sans, chacun ajoutant ses raccourcis dans son propre `CLAUDE.md`, indépendamment du plugin.

## Contexte & objectif

Décision de Nicolas du 2026-12-11, réponse à OQ-COMPOUNDPLUGIN-12 (`features/__done/compound-plugins-epic/compound-plugins.epic.md`) : « RB Compound ne porte aucun slang : il fonctionne sans. Chacun ajoute ses raccourcis dans son propre CLAUDE.md s'il le veut, indépendamment du plugin. » Elle remplace la Proposition qui gardait `oq`, `rloq`, `atw`, `wk`, `lgtm`, `pmf` dans le plugin.

Aujourd'hui `skills/compound-routine/SKILL.md` §Words déclare six mots « never implicit, each acts only when typed », sa description précise « Not loaded by `lgtm`, `oq`, `rloq` or `atw` alone », le README les cite et le hook SessionStart injecte la routine, donc ces mots, dans chaque session.

Certains de ces mots ne sont pas du slang mais la grammaire d'une commande (`boss atw`, `pmf on|off`, `wk <feature>`) ou un acronyme (`oq`). La story retire le slang et garde la grammaire, documentée là où vit la commande.

Décisions :
- Le sens de conversation de `lgtm` sort du plugin avec tout le slang; `lgtm` ne reste que comme valeur d'`Answer:`, avec `ok` comme équivalent accepté (définition unique dans `open-question` §Rules, story lgtm-ok).
- `atw` n'est pas un mot à part, c'est un mode de la commande `boss` (`boss atw <cible>`, `all the way`), décrit dans `agents/boss.md` et le README. `atw` seul ne veut rien dire.
- `rloq` est le mode par défaut de `boss`, nommé dans `agents/boss.md`; plus aucun mot `rloq` seul n'est défini comme commande. La phrase de `agents/boss.md` disant que `rloq` « est accepté partout et ne change rien » est supprimée. `RLOQ` reste un terme du glossaire pour la catégorie d'entrée.
- `pmf on|off` reste une commande décrite dans §pmf de `compound-routine`, sortie de la liste de mots.
- `wk <feature|epic>` reste l'appel de wkbot, décrit dans `agents/wkbot.md`.
- `oq` reste un acronyme du glossaire, plus un mot à taper.

## Acceptance Criteria

- AC-NOSLANG-1 : Given le plugin installé, When on lit les skills, agents, hooks et le README, Then aucun mot de slang conversationnel n'y est défini : plus de section §Words qui déclare des mots « jamais implicites », et plus de phrase sur leur sens hors appel Compound, ni la phrase de `agents/boss.md` qui dit `rloq` accepté partout.
- AC-NOSLANG-2 : Given une session sans aucun raccourci dans le `CLAUDE.md` de l'utilisateur, When il pilote Compound par les commandes (`boss`, `rbc:storyman`, `wk`, `pmf on`…), Then tout le flux fonctionne.
- AC-NOSLANG-3 : Given les mots qui sont de la grammaire de commande, When on lit leur agent ou §pmf, Then chacun y est décrit comme argument ou mode de sa commande, pas comme mot de routine.
- AC-NOSLANG-4 : Given `lgtm` écrit dans une `Answer:`, When l'entrée est resolve, Then la Proposition est portée comme avant, `ok` valant `lgtm`; seul le sens conversationnel « fais ce dont on vient de parler » disparaît du plugin.
- AC-NOSLANG-5 : Given les cas limites, When ils sont rejoués, Then le hook injecte une routine sans §Words; la description de `compound-routine` charge toujours sur `boss`, `pmf on`, `wk` et les noms d'agents; un utilisateur qui a ses propres raccourcis dans son `CLAUDE.md` ne les voit ni redéfinis ni contredits par le plugin; le mot « slang » ne subsiste ni dans `agents/wkbot.md` ni ailleurs dans le plugin; un utilisateur dont le `CLAUDE.md` définit `lgtm` autrement voit `Answer: lgtm (storyman)` résolue comme Proposition acceptée, son sens à lui intact en conversation; `atw` tapé seul ne déclenche rien et ne charge pas `compound-routine`; `boss rloq <cible>` tapé par habitude lance le mode par défaut, `rloq` étant du texte libre; un projet qui a déjà `oq` ou `lgtm` dans son `CLAUDE.md` reçoit une routine injectée qui n'en définit aucun.

## Boundaries

Aucune API touchée : prose de skills, d'agents et de README, aucun code Go ne change.

## Documentation updates

- change §Words in `skills/compound-routine/SKILL.md` — why: retirer la liste de mots et la phrase « keep their ordinary sense », garder les acronymes
- change la description de `skills/compound-routine/SKILL.md` — why: retirer « Not loaded by `lgtm`, `oq`, `rloq` or `atw` alone », garder les déclencheurs `boss`, `pmf on`, `wk`
- change `agents/wkbot.md` (description) — why: « the slang `wk` » devient « the call `wk` »
- change `agents/boss.md` et `README.md` — why: décrire `atw` et le mode par défaut comme arguments de `boss`, sans renvoi à §Words
- change la ligne « Not the roadmap `prepare` removed by drop-roadmap-prepare » in `skills/compound-routine/references/ubiquitous-language.md` (ligne 62) — why: reliquat du roadmap et de `nxt` retirés (Gap-COMPOUNDPLUGIN-20), dans le même nettoyage du glossaire
- change §Words in `docs/agents.md` — why: retirer la liste de mots, « never implicit » et « ordinary sense », garder la grammaire des commandes
- change « its words » in §Hooks of `docs/boss.md` — why: le hook n'injecte plus de mots, seulement la routine
- change « the routine words » of the package `compound-routine` in `rb-compound.archi.md` — why: le package ne porte plus de liste de mots
- change la ligne sur `lgtm` de §Words dans `skills/compound-routine/references/ubiquitous-language.md` si elle y est recopiée — why: définition unique dans `open-question` §Rules

## Dependencies

- Dep 1: lgtm-ok, qui réécrit aussi la ligne `lgtm` de §Words de `skills/compound-routine/SKILL.md`; ce story-ci supprime ensuite la section.

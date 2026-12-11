---
feature: no-slang
epic: agent-iteration-3
infix: NOSLANG
status: ACTIVE
dependsOn: lgtm-ok
---
# Story : RB Compound ne porte aucun slang

## Story

En tant que Nicolas, je veux que le plugin RB Compound ne définisse aucun mot de slang conversationnel afin qu'il fonctionne sans, chacun ajoutant ses raccourcis dans son propre `CLAUDE.md`, indépendamment du plugin.

## Contexte & objectif

Décision de Nicolas du 2026-12-11, réponse à OQ-COMPOUNDPLUGIN-12 (`features/__done/compound-plugins-epic/compound-plugins.epic.md`) : « RB Compound ne porte aucun slang : il fonctionne sans. Chacun ajoute ses raccourcis dans son propre CLAUDE.md s'il le veut, indépendamment du plugin. » Elle remplace la Proposition qui gardait `oq`, `rloq`, `atw`, `wk`, `lgtm`, `pmf` dans le plugin.

Aujourd'hui `skills/compound-routine/SKILL.md` §Words déclare six mots « never implicit, each acts only when typed », sa description précise « Not loaded by `lgtm`, `oq`, `rloq` or `atw` alone », le README les cite et le hook SessionStart injecte la routine, donc ces mots, dans chaque session.

Certains de ces mots ne sont pas du slang mais la grammaire d'une commande (`boss atw`, `pmf on|off`, `wk <feature>`) ou un acronyme (`oq`). La story retire le slang et garde la grammaire, documentée là où vit la commande.

## Acceptance Criteria

- AC-NOSLANG-1 : Given le plugin installé, When on lit les skills, agents, hooks et le README, Then aucun mot de slang conversationnel n'y est défini : plus de section §Words qui déclare des mots « jamais implicites », et plus de phrase sur leur sens hors appel Compound.
- AC-NOSLANG-2 : Given une session sans aucun raccourci dans le `CLAUDE.md` de l'utilisateur, When il pilote Compound par les commandes (`boss`, `rbc:storyman`, `wk`, `pmf on`…), Then tout le flux fonctionne.
- AC-NOSLANG-3 : Given les mots qui sont de la grammaire de commande, When on lit leur agent ou §pmf, Then chacun y est décrit comme argument ou mode de sa commande, pas comme mot de routine.
- AC-NOSLANG-4 : Given `lgtm` écrit dans une `Answer:`, When l'entrée est resolve, Then la Proposition est portée comme avant; seul le sens conversationnel « fais ce dont on vient de parler » disparaît du plugin.
- AC-NOSLANG-5 : Given les cas limites, When ils sont rejoués, Then le hook injecte une routine sans §Words; la description de `compound-routine` charge toujours sur `boss`, `pmf on`, `wk` et les noms d'agents; un utilisateur qui a ses propres raccourcis dans son `CLAUDE.md` ne les voit ni redéfinis ni contredits par le plugin; le mot « slang » ne subsiste ni dans `agents/wkbot.md` ni ailleurs dans le plugin.

## Boundaries

Aucune API touchée : prose de skills, d'agents et de README, aucun code Go ne change.

## Open Questions & Gaps

- OQ-NOSLANG-1 : Que devient `lgtm` en conversation : le sens « fais ce dont on vient de parler » sort-il du plugin, la valeur d'`Answer:` restant ?
- Proposition : oui, la phrase de §Words disparaît; `lgtm` ne reste que comme valeur d'`Answer:`, définie par `open-question` §Rules (story lgtm-ok).
- Rationale : le sens conversationnel est du slang pur; l'autre est une valeur de donnée lue par les agents.
- Rloq : true
- Answer:

- OQ-NOSLANG-2 : `boss atw <cible>` et `all the way` restent-ils la façon de lancer boss jusqu'au bout, décrits dans boss seul ?
- Proposition : oui, argument de la commande `boss`, décrit dans `agents/boss.md` et le README; `atw` seul ne veut rien dire.
- Rationale : c'est un mode de boss que d'autres agents lisent (signature `lgtm (boss atw)`), pas un raccourci de conversation.
- Rloq : true
- Answer:

- OQ-NOSLANG-3 : `rloq`, mode par défaut de boss, garde-t-il un mot à taper, ou le mode se nomme-t-il seulement dans boss ?
- Proposition : le mode reste le défaut de `boss`, nommé dans `agents/boss.md`; plus aucun mot `rloq` seul n'est défini comme commande.
- Rationale : un défaut n'a pas besoin d'être tapé; `RLOQ` reste un terme du glossaire pour la catégorie d'entrée.
- Rloq : true
- Answer:

- OQ-NOSLANG-4 : `pmf on|off` reste-t-il une commande documentée dans §pmf ?
- Proposition : oui, bascule de mode décrite dans §pmf de `compound-routine`, sortie de la liste de mots.
- Rationale : c'est le seul moyen de changer ce mode; la commande ne change pas, seul son classement.
- Rloq : false
- Answer: lgtm (storyman)

- OQ-NOSLANG-5 : `wk <feature|epic>` reste-t-il l'appel de wkbot ?
- Proposition : oui, syntaxe d'appel décrite dans `agents/wkbot.md`; « the slang `wk` » devient « the call `wk` ».
- Rationale : la syntaxe n'est pas en cause, seule la qualification de slang.
- Rloq : false
- Answer: lgtm (storyman)

- OQ-NOSLANG-6 : `oq` sort-il de la liste de mots pour rester un acronyme du glossaire ?
- Proposition : oui, OQ reste dans les acronymes de `compound-routine` et du glossaire, plus comme mot à taper.
- Rationale : l'acronyme est du vocabulaire de domaine, pas une commande.
- Rloq : false
- Answer: lgtm (storyman)

## Documentation updates

- change §Words in `skills/compound-routine/SKILL.md` — why: retirer la liste de mots et la phrase « keep their ordinary sense », garder les acronymes
- change la description de `skills/compound-routine/SKILL.md` — why: retirer « Not loaded by `lgtm`, `oq`, `rloq` or `atw` alone », garder les déclencheurs `boss`, `pmf on`, `wk`
- change `agents/wkbot.md` (description) — why: « the slang `wk` » devient « the call `wk` »
- change `agents/boss.md` et `README.md` — why: décrire `atw` et le mode par défaut comme arguments de `boss`, sans renvoi à §Words
- change la ligne « Not the roadmap `prepare` removed by drop-roadmap-prepare » in `skills/compound-routine/references/ubiquitous-language.md` (ligne 62) — why: reliquat du roadmap et de `nxt` retirés (Gap-COMPOUNDPLUGIN-20), dans le même nettoyage du glossaire
- change la ligne sur `lgtm` de §Words dans `skills/compound-routine/references/ubiquitous-language.md` si elle y est recopiée — why: définition unique dans `open-question` §Rules

## Dependencies

- Dep 1: lgtm-ok, qui réécrit aussi la ligne `lgtm` de §Words de `skills/compound-routine/SKILL.md`; ce story-ci supprime ensuite la section.

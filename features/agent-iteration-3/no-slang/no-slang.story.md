---
feature: no-slang
epic: agent-iteration-3
infix: NOSLANG
status: SUBMITTED
statusDate: '2026-12-12'
commit: '3faed4c'
dependsOn: lgtm-ok
resolved: '2026-12-12'
---
# Story : RB Compound ne porte aucun slang

## Story

En tant que Nicolas, je veux que le plugin RB Compound ne définisse aucun mot de slang conversationnel afin qu'il fonctionne sans, chacun ajoutant ses raccourcis dans son propre `CLAUDE.md`, indépendamment du plugin.

## Contexte & objectif

Décision de Nicolas du 2026-12-11 (OQ-COMPOUNDPLUGIN-12) : le plugin ne porte aucun slang. §Words de `compound-routine`, « never implicit » et « ordinary sense » sont supprimés; `atw` et `rloq` sont des modes de `boss`, `pmf on|off` une commande de §pmf, `wk` l'appel de wkbot, `oq` un acronyme du glossaire, `lgtm` seulement une valeur d'`Answer:` (`ok` équivalent, définition dans `open-question` §Rules).

## Delivered

### Requirements

- R-NOSLANG-01: `## Words` of `skills/compound-routine/SKILL.md` is deleted: the line "Never implicit, each acts only when typed:", the six bullets (`oq`, `rloq`, `atw`, `wk`, `lgtm`, `pmf`) and the sentence "Outside a Compound call, `lgtm`, `oq`, `rloq` and `atw` keep their ordinary sense."
- R-NOSLANG-02: In its place, `## Acronyms` holds the current Acronyms line (OQ, RLOQ, BS, UL, INFIX, AC, `R-<INFIX>-n`) and "The glossary's terms win over this skill.", unchanged.
- R-NOSLANG-03: The `description` of the skill drops "the routine words" from its scope list and the clause "Not loaded by `lgtm`, `oq`, `rloq` or `atw` alone"; it keeps every positive trigger (`boss`, `pmf on`, `pmf off`, `wk`, the agent names, `/start`, the document kinds) and ends "Not loaded by a bug, a question or a review in a repository that has `features/`." `atw` appears nowhere as a trigger.
- R-NOSLANG-04: §Agents gains one line: "`wk <name>`, `wk open <name>` and `wk close <name>` launch `rbc:wkbot`; the grammar is in the agent.", same pattern as §boss for `boss <target>`.
- R-NOSLANG-05: §boss and §pmf keep their text: §boss already names rloq as the default mode of `rbc:boss` and `atw` as its mode word, §pmf already describes `pmf on` and `pmf off` as a command.
- R-NOSLANG-21: The `prepare` line of `skills/compound-routine/references/ubiquitous-language.md` loses the sentence "Not the roadmap `prepare` removed by drop-roadmap-prepare."
- R-NOSLANG-22: No other glossary line changes here: the glossary carries no copy of the §Words `lgtm` line; its `Answer` field definition is lgtm-ok's.
- R-NOSLANG-41: The `description` of `agents/wkbot.md` reads "Called by `wk`." in place of "Called by the slang `wk`."; the rest of the string is unchanged.
- R-NOSLANG-42: `agents/boss.md` §Input carries the mode slot `[atw | all the way | rloq]` of §Boundaries in its two mode-bearing lines.
- R-NOSLANG-43: The mode bullet of `agents/boss.md` (CRITICAL: two modes) reads: the mode is read only right after `boss`, `atw` or `all the way` select atw, `rloq` selects the default; anywhere else these words are free text. The sentence "`rloq` is accepted anywhere and changes nothing." is deleted.
- R-NOSLANG-61: After the change, `grep -rniE "slang|never implicit|ordinary sense|^## Words" skills agents hooks commands go README.md` returns nothing.
- R-NOSLANG-62: No Go file changes; `go test ./...` in `go/` stays green with the shortened SKILL.md.

### Acceptance Criteria

- AC-NOSLANG-1 : Given le plugin installé, When on lit les skills, agents, hooks et le README, Then aucun mot de slang conversationnel n'y est défini : plus de section §Words qui déclare des mots « jamais implicites », et plus de phrase sur leur sens hors appel Compound, ni la phrase de `agents/boss.md` qui dit `rloq` accepté partout.
- AC-NOSLANG-2 : Given une session sans aucun raccourci dans le `CLAUDE.md` de l'utilisateur, When il pilote Compound par les commandes (`boss`, `rbc:storyman`, `wk`, `pmf on`…), Then tout le flux fonctionne.
- AC-NOSLANG-3 : Given les mots qui sont de la grammaire de commande, When on lit leur agent ou §pmf, Then chacun y est décrit comme argument ou mode de sa commande, pas comme mot de routine.
- AC-NOSLANG-4 : Given `lgtm` écrit dans une `Answer:`, When l'entrée est resolve, Then la Proposition est portée comme avant, `ok` valant `lgtm`; seul le sens conversationnel « fais ce dont on vient de parler » disparaît du plugin.
- AC-NOSLANG-5 : Given les cas limites, When ils sont rejoués, Then le hook injecte une routine sans §Words; la description de `compound-routine` charge toujours sur `boss`, `pmf on`, `wk` et les noms d'agents; un utilisateur qui a ses propres raccourcis dans son `CLAUDE.md` ne les voit ni redéfinis ni contredits par le plugin; le mot « slang » ne subsiste ni dans `agents/wkbot.md` ni ailleurs dans le plugin; un utilisateur dont le `CLAUDE.md` définit `lgtm` autrement voit `Answer: lgtm (storyman)` résolue comme Proposition acceptée, son sens à lui intact en conversation; `atw` tapé seul ne déclenche rien et ne charge pas `compound-routine`; `boss rloq <cible>` tapé par habitude lance le mode par défaut, `rloq` étant du texte libre; un projet qui a déjà `oq` ou `lgtm` dans son `CLAUDE.md` reçoit une routine injectée qui n'en définit aucun.

## Boundaries

Aucune API touchée : prose de skills, d'agents et de README, aucun code Go ne change.

## Decisions

- 2026-12-12 — le plugin ne définit aucun slang : les mots deviennent grammaire de leur commande (`boss`, §pmf, `wkbot`) ou acronyme du glossaire. Why: décision de Nicolas du 2026-12-11, le plugin fonctionne sans raccourci.

## Documentation updates

- changed §Words in `skills/compound-routine/SKILL.md` : liste de mots et « ordinary sense » retirées, acronymes gardés
- changed la description de `skills/compound-routine/SKILL.md` : clause « Not loaded by `lgtm`, `oq`, `rloq` or `atw` alone » retirée
- changed `agents/wkbot.md` (description) : « the call `wk` »
- changed `agents/boss.md` : `atw` et `rloq` décrits comme modes de `boss`; `README.md` vérifié, inchangé
- changed la ligne `prepare` in `skills/compound-routine/references/ubiquitous-language.md`
- changed §Words in `docs/agents.md` : remplacée par §Commands
- changed « its words » in §Hooks of `docs/boss.md`, et le slot `rloq` des lignes Input
- change « the routine words » of the package `compound-routine` in `rb-compound.archi.md` : docman n'écrit pas les fichiers archi, reste dû

## Dependencies

- Dep 1: lgtm-ok, lifted

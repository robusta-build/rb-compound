---
lastUpdate: '2026-12-10'
feature: resolved-key
epic: agent-iteration-2
infix: RESOLVEDKEY
status: ACTIVE
reintegration: '2026-12-10'
---
# Story : La clé `resolved`, date du dernier resolve

## Story

En tant que Nicolas, je veux que la clé de frontmatter `reintegration: '<date>'` devienne `resolved: '<date>'`, la date du dernier resolve de la story, afin que le nom suive le verbe unique `resolve` posé par answer-resolve et que chaque source de réponses compte, pas seulement le brainstorm.

## Context & goal

`reintegration` n'est écrite que par `storyman update … with brainstorm`. Or le brainstorm n'est qu'un artefact parmi d'autres: une réponse peut venir d'un bulk, du relay (côté Skyscraper et Rooftop) ou du document lui-même. `resolved` dit une seule chose: la date du dernier resolve. En cas de doute, on la rapproche des logs.

Où vit `reintegration` aujourd'hui:
- `skills/compound-routine/references/frontmatter.md:33,42,43,44`: liste des clés, ordre, guillemets, « un changement de status garde la clé »;
- `agents/storyman.md:53` (étape après `update with brainstorm`) et `:72` (`resolve` n'écrit pas la clé);
- `agents/boss.md:268`, `:274`, `:465`: Phase 4 étape 3, la porte `harness check reintegration` avant le design;
- `agents/epicman.md:48`: événement `reintegration <story>: <key>`;
- `go/internal/harness/reintegration.go`: la porte compare la clé à la `lastUpdate` du brainstorm, avec un repli git; `go/internal/frontmatter` (`schema.go`, `write.go`, `frontmatter.go`): schéma, guillemets, ordre;
- `references/storyman/story.template.md:9`, `go/cmd/rbc/harness.go`, `go/go.archi.md`, `go/cmd/rbc/rbc.archi.md`, `go/internal/harness/harness.archi.md` et son README.

Des stories existantes, dont celles des projets suivis par Rooftop, portent `reintegration:`: la clé ancienne se lit comme `resolved`, comme LANDED se lit SUBMITTED, et aucune migration en masse n'est faite.

`lastUpdate` disparaît du code de rbc en même temps: requise par le schéma sur tous les types, elle n'est lue par le harnais qu'à un endroit, la porte de `resolved`, et l'édition à la main ne la fait pas bouger. La porte lit à la place la date git du brainstorm. Les clés `lastUpdate` sont retirées des documents du projet rb-compound seulement; les autres projets les gardent, et le schéma les tolère comme des clés inconnues. Cette tolérance est voulue: RBC est une base que d'autres outils utilisent sans connaître ce qu'il y a au-dessus, et ils doivent pouvoir ajouter leurs propres clés dans les frontmatters.

## Acceptance Criteria

- AC-RESOLVEDKEY-1 : Given un `update … with brainstorm` sur une story avec brainstorm, When il se termine, Then `resolved: '<aujourd'hui>'` est écrite après `branch`, même quand rien n'a été porté (la porte avant le design a besoin de la clé), et `reintegration` n'est plus jamais écrite.
- AC-RESOLVEDKEY-2 : Given un resolve autre que `update … with brainstorm` (`resolve <story>`, `resolve <epic>`, ou la passe d'un `update` sans brainstorm) qui porte au moins une entrée answered, quelle que soit sa source (brainstorm, bulk, relay, `Answer:` en place), When la story est écrite, Then `resolved` vaut aujourd'hui; Given aucune entrée answered, Then la story reste identique octet pour octet, clé comprise.
- AC-RESOLVEDKEY-3 : Given une story qui porte `reintegration`, When le frontmatter, la porte ou un agent la lit, Then la clé se lit comme `resolved` (valeur validée comme une date); au prochain resolve qui l'écrit, `reintegration` disparaît au profit de `resolved`; une story qui porte les deux garde `resolved`; les stories SUBMITTED, LANDED et DONE ne sont pas réécrites.
- AC-RESOLVEDKEY-4 : Given une story avec brainstorm, When la porte avant le design tourne, Then elle vérifie les mêmes faits qu'aujourd'hui (clé absente, illisible, plus ancienne que le brainstorm, story inchangée depuis le brainstorm) sur `resolved`, la date du brainstorm étant celle de son dernier commit git (un brainstorm modifié, ou jamais commité, compte pour aujourd'hui) et non sa `lastUpdate`; sa sortie nomme `resolved`; Given un repo sans historique git, Then elle échoue sur le fait nommé `no git history` (exit 1), sans repli sur le frontmatter.
- AC-RESOLVEDKEY-5 : Given le plugin, When on le lit, Then `agents/storyman.md`, `agents/boss.md`, `agents/epicman.md` (événement `resolved <story>: <key>`), `frontmatter.md`, le template de story, la prose Go (`go.archi.md`, `rbc.archi.md`, `harness.archi.md`, README) et les tests écrivent `resolved`; `reintegration` ne reste que dans la lecture de l'ancienne clé, sa fixture de test, et les documents sous `features/` qui gardent leur historique.
- AC-RESOLVEDKEY-6 : Given les cas limites, When ils sont rejoués, Then une story sans bloc frontmatter est migrée avant l'écriture et un conflit (exit 3) termine BLOCKED sans clé; un changement de status garde `resolved`; une date invalide, `reintegration` comprise, est illisible et le prochain resolve écrit `resolved`; un resolve le même jour que le commit du brainstorm passe la porte (comparaison stricte « plus ancienne »); une epic, un design ou un brainstorm qui porte `resolved` la lit comme clé inconnue; un resolve de story qui échoue laisse la clé comme elle était; une clé inconnue (la `lastUpdate` d'un autre projet, la clé d'un outil tiers) est lue sans erreur, conservée octet pour octet par tout écrivain et signalée par `rbc frontmatter check` en avertissement, exit 0; les tests Go restent verts.
- AC-RESOLVEDKEY-7 : Given le plugin et le code de rbc, When on les lit, Then `lastUpdate` n'est plus requise par le schéma ni écrite par les agents et par `rbc`, et aucun code ne la lit; les documents du projet rb-compound ne la portent plus comme clé de frontmatter, archives comprises; les autres projets gardent la leur sans erreur.

## Boundaries

### CLI API of module `go` (`rbc`) — modified

Client code: `boss`.

- `rbc harness check resolved <story path>` remplace `rbc harness check reintegration <story path>`: mêmes codes de sortie (0 passe, 1 un fait échoue, 5 usage invalide), même forme de sortie, `resolved` dans les raisons (`no resolved key`, `resolved older than brainstorm`…). L'ancien nom n'est plus documenté.
- Le schéma de frontmatter ne connaît plus `lastUpdate`, ni requise ni optionnelle; elle devient une clé inconnue comme une autre. `rbc frontmatter check` signale toute clé inconnue en avertissement sans changer le code de sortie, et les écrivains la gardent octet pour octet: c'est la garantie donnée aux outils tiers.
- `rbc harness check resolved` lit la date du brainstorm dans git (`git log -1 --format=%cs`), pas dans son frontmatter; sans historique git, le fait `no git history` échoue (exit 1), sans repli.
- Le frontmatter d'une story accepte `resolved` (optionnelle, avec tout status, date entre guillemets simples, après `branch`) et lit `reintegration` comme son synonyme ancien.

Le reste du plugin (agents, skills, references) est de la prose, sans API.

## Documentation updates

- change `reintegration` en `resolved`, ordre et guillemets, lecture de l'ancienne clé in `skills/compound-routine/references/frontmatter.md` — why: la clé est listée aux lignes 33, 42, 43 et 44
- change l'étape de `storyman`, la porte et l'événement in `agents/storyman.md`, `agents/boss.md`, `agents/epicman.md` — why: les trois agents nomment la clé et la porte
- change la clé optionnelle in `references/storyman/story.template.md` — why: la ligne 9 décrit `reintegration`
- change la commande et la clé in `go/go.archi.md`, `go/cmd/rbc/rbc.archi.md`, `go/internal/harness/harness.archi.md`, `go/internal/harness/README.md` — why: ils décrivent la porte et la clé
- retire `lastUpdate` des listes de clés, de l'ordre et des guillemets, et énonce la tolérance des clés inconnues (avertissement, conservées, exit 0) in `skills/compound-routine/references/frontmatter.md` — why: le schéma ne la connaît plus et les outils tiers ajoutent leurs clés
- retire `lastUpdate` des instructions d'écriture in `agents/*.md`, `references/storyman/story.template.md` et des templates des autres documents — why: les agents ne l'écrivent plus
- retire « `lastUpdate` is set on every update » et dit que `resolved` est écrite par le resolve, que `reintegration` se lit comme `resolved`, et que les clés inconnues sont conservées in `skills/compound-routine/SKILL.md` §Frontmatter — why: la ligne 69 fait de `lastUpdate` une écriture systématique
- retire le marqueur `lastUpdate` (`Dernière mise à jour` / `Last update`) du document brainstorm, et ses équivalents epic et fix, in `skills/compound-routine/references/headers.md` — why: les lignes 26, 46 et 73 nomment une clé que le schéma ne connaît plus
- retire `lastUpdate` du bloc frontmatter d'un brainstorm in `skills/brainstorm/SKILL.md` — why: la ligne 136 liste la clé parmi celles que le brainstorm écrit
- retire `lastUpdate`, ajoute `resolved` (avec `reintegration` en synonyme ancien) et la tolérance des clés inconnues in `go/internal/frontmatter/frontmatter.archi.md` — why: le schéma, l'ordre et l'écriture changent
- change le mot et sa lecture ancienne in `skills/compound-routine/references/ubiquitous-language.md` et `README.md` si `reintegration` y figure — why: le langage commun suit le nom

## Dependencies

- Dep 1: answer-resolve (SUBMITTED): le verbe unique `resolve` dont la clé reprend le nom.

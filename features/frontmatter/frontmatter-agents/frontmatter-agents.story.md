# Story : Les templates, skills et agents écrivent et lisent le frontmatter

**Dernière mise à jour :** 2026-11-28
**Feature :** frontmatter-agents
**Infix :** FRONTAGENTS
**Status :** ACTIVE

## Story

En tant que Nicolas, je veux que les agents Compound écrivent les métadonnées d'un document dans son frontmatter et le lisent d'abord, avec les marqueurs gras en repli, afin que les documents créés dès maintenant soient au standard et que les projets non migrés restent lisibles.

## Contexte & objectif

Le schéma, le parser, `frontmatter migrate` et `check`, le hook et bulker sont livrés. Les templates, les skills `*-method`, `compound-routine` et le README décrivent encore les lignes grasses (`**Status :**`, `**Infix :**`, `**Epic :**`, `**Dernière mise à jour :**`…) : un agent qui crée ou met à jour un document écrit donc l'ancien format.

Cette story aligne le texte du plugin sur `skills/compound-routine/references/frontmatter.md` (la référence) ; `headers.md` garde les en-têtes du corps. Les skills sont du texte, pas du code : aucun programme ne change. La migration des `features/` de ce dépôt est `frontmatter-dogfood`, hors story.

## Ce qui change

- Règle unique : l'écriture (Edit sur la clé) et la lecture (clé puis repli) sont décrites une fois dans `skills/compound-routine/SKILL.md` ; chaque `*-method` y renvoie en une phrase et garde ses clés propres. `frontmatter.md` n'est pas modifié.
- Écrivains (storyman, epicman, designman, bsman, fixman, boss) : un document créé porte le bloc `---` ; une métadonnée se change par Edit sur la ligne de la clé (Réf : OQ-FRONTMATTER-10). Une clé absente est insérée par Edit à son rang dans l'ordre de la référence, ancrée sur la ligne voisine. Un changement de statut applique la règle de la référence (`statusDate`, `commit`, `branch` retirés puis réécrits).
- Un document non migré reste édité sur sa ligne grasse : seul un document créé reçoit le frontmatter, la migration d'un projet restant à `frontmatter migrate`.
- Lecteurs (nxt, storyman, epicman, designman, bsman, doneman, boss, bulkman) : la clé du frontmatter d'abord ; le marqueur gras en repli quand la clé manque ou est vide, clé par clé ; le frontmatter l'emporte en cas de valeur différente (Réf : OQ-FRONTMATTER-8).
- Templates (story, design, epic) : le bloc frontmatter remplace les lignes grasses du haut du document. Les brainstorms et les fix, sans template, reçoivent le bloc de leur type par `bsman-method` et `fixman-method`.
- Langue du projet : sans ligne `**Dernière mise à jour :**` dans les documents neufs, elle se lit sur la série du premier en-tête non partagé de la story, puis de l'épic, puis le README ; aucune clé de langue n'est ajoutée au schéma.
- Hors périmètre : le corps des documents, `.bulk.md`, `.prd.md`, tout programme Go, le retrait du repli.

## Acceptance Criteria

- AC-FRONTAGENTS-1 : Given les templates story, design et epic, et les consignes de bsman et fixman, When un agent crée un document, Then le haut du fichier est le bloc frontmatter de son type, aux clés de la référence, sans ligne grasse de métadonnée
- AC-FRONTAGENTS-2 : Given un document au frontmatter, When un agent change le statut, la date ou le commit, Then il modifie ou insère les seules lignes de clés concernées par Edit, sans réécrire le bloc ni le corps ; une story ACTIVE passée SUBMITTED gagne `statusDate` et `commit` à leur rang, une story rouverte les perd avec `branch`
- AC-FRONTAGENTS-3 : Given un document au frontmatter, When nxt, doneman ou un autre lecteur cherche statut, infix ou epic, Then il lit la clé du frontmatter et ne consulte le marqueur gras que si la clé manque ou est vide, clé par clé
- AC-FRONTAGENTS-4 : Given un document non migré, aux seuls marqueurs gras, When un lecteur le lit, Then il trouve les mêmes valeurs par le marqueur en repli, y compris le statut composite `SUBMITTED (date, commit sha)` lu par morceaux ; un agent qui le met à jour édite la ligne grasse et n'ajoute pas de bloc ; un projet mêlant documents neufs et anciens se lit sans distinguer les formats
- AC-FRONTAGENTS-5 : Given la commande `grep -rnE '\*\*(Status|Infix|Epic|Feature|Version|Dernière mise à jour|Last update) ?:' skills agents README.md`, When on la lance, Then toute ligne restante est dans `frontmatter.md`, `headers.md`, le format du bulk de `skills/designman-method/references/bulk.md`, une ligne de repli de lecture (marquée du mot « repli ») ou un exemple de migration
- AC-FRONTAGENTS-6 : Given les cas limites, When ils sont rejoués, Then un document aux deux formats de valeurs différentes lit le frontmatter ; un statut `LANDED` ou `READY` se lit `SUBMITTED` ou `ACTIVE` ; un `.bulk.md` ne reçoit aucun frontmatter ; les clés restent anglaises quelle que soit la langue du projet
- AC-FRONTAGENTS-7 : Given un projet dont les documents n'ont plus de ligne `**Dernière mise à jour :**`, When un agent détermine la langue, Then il la trouve par la série d'en-têtes de la story, puis de l'épic, puis du README

## Boundaries

Aucune API de code touchée. Le contrat est documentaire : les clés, leurs valeurs et leur ordre sont ceux de `skills/compound-routine/references/frontmatter.md` ; les skills et templates y renvoient sans le recopier. La règle d'agent vit dans `skills/compound-routine/SKILL.md`, non dans la référence.

## Documentation updates

- change les templates `story.template.md`, `design.template.md`, `epic.template.md` dans `skills/*/assets/` — why : le haut du document devient le frontmatter
- change `skills/compound-routine/SKILL.md` — why : porte la règle unique d'écriture et de lecture
- change les skills `*-method` (dont `bsman-method`, `fixman-method`), `brainstorm`, `open-question` dans `skills/` — why : renvoi à la règle, bloc frontmatter des brainstorms et fix
- change `skills/compound-routine/references/headers.md` §Project language — why : la langue se lit sur la série d'en-têtes de la story, de l'épic, du README, plus sur la ligne `**Dernière mise à jour :**`
- change `skills/compound-routine/references/headers.md` et `ubiquitous-language.md` ailleurs — why : renvoyer aux clés, retirer les consignes sur la ligne grasse
- change `README.md` §First steps, §boss, §Skills — why : le format décrit est le frontmatter, le repli est signalé
- change `skills/compound-routine/references/progress.md`, `skills/boss-method/references/roadmap.md`, `skills/boss-method/references/prepare.md` — why : ils citent un statut ou une clé de métadonnée au format gras
- change `agents/*.md` s'ils citent un marqueur gras — why : cohérence avec les skills (un `grep` en mesure l'étendue)

## Dependencies

- Dep 1 : `frontmatter-schema`, `frontmatter-parser`, `frontmatter-migrate` — livrées ; la référence `frontmatter.md` est la source
- Dep 2 : `frontmatter-dogfood` (B6) est bloquée par cette story : les `features/` ne sont migrés qu'une fois les agents au frontmatter

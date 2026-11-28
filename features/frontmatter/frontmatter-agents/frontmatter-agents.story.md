# Story : Les templates, skills et agents écrivent et lisent le frontmatter

**Dernière mise à jour :** 2026-11-28
**Feature :** frontmatter-agents
**Infix :** FRONTAGENTS
**Status :** SUBMITTED (2026-11-28, commit de472b3)

## Story

En tant que Nicolas, je veux que les agents Compound écrivent les métadonnées d'un document dans son frontmatter et le lisent d'abord, avec les marqueurs gras en repli, afin que les documents créés dès maintenant soient au standard et que les projets non migrés restent lisibles.

## Contexte & objectif

Les templates, les skills `*-method`, `compound-routine` et le README décrivaient encore les lignes grasses. Ils renvoient désormais à la règle unique de `skills/compound-routine/SKILL.md` §Frontmatter, alignée sur `skills/compound-routine/references/frontmatter.md`. Aucun programme ne change ; la migration des `features/` est `frontmatter-dogfood`.

## Livré

### Exigences

- R-FRONTAGENTS-01 : `skills/compound-routine/SKILL.md` gains `## Frontmatter`, holding the read and write rule of §Boundaries; it links `references/frontmatter.md` and copies none of its keys, order, quoting or status sets.
- R-FRONTAGENTS-02 : A document has a block when its line 1 is `---`; a key is read only inside the block, a marker only in the header zone.
- R-FRONTAGENTS-03 : Read: the key first, the mapped marker when the key is absent or empty, key by key; the block wins over a different marker; a composite status reads by pieces; `LANDED` reads `SUBMITTED`, `READY` reads `ACTIVE`.
- R-FRONTAGENTS-04 : Create: a new `.epic`, `.story`, `.design`, `.brainstorm` or `.fix` opens with the block of its kind, keys English whatever the project language; `.bulk.md` gets none.
- R-FRONTAGENTS-05 : Change: one Edit per key line; an absent key inserted at its rank, anchored on the neighbour line; an ambiguous line anchored on the neighbour key; `lastUpdate` set on every update; the block never rewritten whole.
- R-FRONTAGENTS-06 : Status change: `statusDate`, `commit`, `branch` removed, then those of the new status written, in one Edit.
- R-FRONTAGENTS-07 : A document without a block is edited on its marker line, a dated status in the composite form of `headers.md`; no block is added.
- R-FRONTAGENTS-08 : §Frontmatter stays under 1,500 characters; the hook context stays under its cap.
- R-FRONTAGENTS-09 : Each `*-method` that reads or writes metadata cites §Frontmatter in one sentence and keeps only its own keys and transitions.
- R-FRONTAGENTS-21 : `skills/storyman-method/assets/story.template.md`: the ACTIVE and SUBMITTED blocks of §Boundaries; the infix hard rules move to the preamble; the preamble line on `storyman done` names the status keys.
- R-FRONTAGENTS-22 : `skills/designman-method/assets/design.template.md`: the design block, `sources` included.
- R-FRONTAGENTS-23 : `skills/epicman-method/assets/epic.template.md`: the epic block; the omission rules of `module` and `dependsOn` move to the preamble.
- R-FRONTAGENTS-24 : `skills/bsman-method/SKILL.md` and `skills/brainstorm/SKILL.md` §Format: the brainstorm block replaces the date and `Infix` header lines; `Participants` stays in the body.
- R-FRONTAGENTS-25 : `skills/fixman-method/SKILL.md` §The fix document: the fix block replaces the five header lines; the date label chosen by language and the spaced-colon rule go; the missing-Infix stop reads the owner's `infix` per the rule.
- R-FRONTAGENTS-41 : `skills/storyman-method/SKILL.md`: the `status` key is the story's switch (lifecycle paragraph); submit step 2 sets the design's `status`, `statusDate`, `commit`; step 3 the story's SUBMITTED keys; done the DONE keys with `branch`; §Output names "the status lines of the design doc" as the extra write.
- R-FRONTAGENTS-42 : `skills/designman-method/SKILL.md`: the infix is read from the story's `infix` per the rule; §Status ownership and its grammar block show the key lines of DRAFT, APPROVED (with its `Status note:` line) and IMPLEMENTED; the status read by `grep -m1` becomes the `status` key of the block.
- R-FRONTAGENTS-43 : `skills/boss-method/SKILL.md`: approval writes `status: APPROVED`, `statusDate` and `Status note: validated by boss[ atw]` (lines 211, 223, 247 today); epic pick reads `dependsOn` and `epic` per the rule.
- R-FRONTAGENTS-44 : `skills/epicman-method/SKILL.md`: `done` changes a story's status keys only; the header date is `lastUpdate`; `module` and `dependsOn` are keys, omitted when empty; a dependency is confirmed by the `epic` value read per the rule; mode 1 on an existing epic without a block keeps its markers.
- R-FRONTAGENTS-45 : `skills/codeman-method/SKILL.md` and `skills/tddman-method/SKILL.md`: the fix document flips to CLOSED through its `status` key.
- R-FRONTAGENTS-61 : `skills/compound-routine/SKILL.md` §nxt reads the status of each story and design per the rule, both formats in the same project.
- R-FRONTAGENTS-62 : `skills/doneman-method/SKILL.md` §1: the story's and the designs' statuses read per the rule.
- R-FRONTAGENTS-63 : `skills/wkman-method/SKILL.md`: epic lookup (step 2), story of an epic and status for close read `epic` and `status` per the rule; its `sh` and PowerShell commands match the key inside the block and the marker in the header zone.
- R-FRONTAGENTS-64 : `skills/boss-method/references/roadmap.md` (`module`), `skills/boss-method/references/prepare.md` (`owner`), `skills/bulkman-method/SKILL.md` (`status`), `skills/open-question/SKILL.md` (brainstorm `infix`) name the key.
- R-FRONTAGENTS-81 : `skills/compound-routine/references/headers.md` §Project language follows §Boundaries.
- R-FRONTAGENTS-82 : `headers.md`: the date labels, `doneStatus`, `submittedStatus`, `onBranch` and the shared bold markers are marked as read in fallback and edited only on a document without a block, mapped to keys by `frontmatter.md`.
- R-FRONTAGENTS-83 : `skills/compound-routine/references/ubiquitous-language.md`: Infix, Status, epic (module, dependencies) and approve name the keys; Status is the `status` key, the marker in fallback.
- R-FRONTAGENTS-84 : `skills/compound-routine/references/progress.md`: `<STATUS>` copies the `status` key; the block header is never a status.
- R-FRONTAGENTS-85 : `README.md` §First steps (approve a design) and §boss (`dependsOn`) name the keys; §Skills says `headers.md` holds the fallback markers.
- R-FRONTAGENTS-86 : Unchanged: `references/frontmatter.md`, `agents/*.md` (no marker today), `skills/frontmatter/`, every Go source.
- R-FRONTAGENTS-87 : The story's grep lists only `frontmatter.md`, `headers.md` and the bulk format of `skills/designman-method/references/bulk.md`, whose two bold lines document what `go/internal/bulker/render.go` writes; bulker and the bulk stay unchanged.

### Acceptance Criteria

- AC-FRONTAGENTS-1 : Given les templates story, design et epic, et les consignes de bsman et fixman, When un agent crée un document, Then le haut du fichier est le bloc frontmatter de son type, aux clés de la référence, sans ligne grasse de métadonnée
- AC-FRONTAGENTS-2 : Given un document au frontmatter, When un agent change le statut, la date ou le commit, Then il modifie ou insère les seules lignes de clés concernées par Edit, sans réécrire le bloc ni le corps ; une story ACTIVE passée SUBMITTED gagne `statusDate` et `commit` à leur rang, une story rouverte les perd avec `branch`
- AC-FRONTAGENTS-3 : Given un document au frontmatter, When nxt, doneman ou un autre lecteur cherche statut, infix ou epic, Then il lit la clé du frontmatter et ne consulte le marqueur gras que si la clé manque ou est vide, clé par clé
- AC-FRONTAGENTS-4 : Given un document non migré, aux seuls marqueurs gras, When un lecteur le lit, Then il trouve les mêmes valeurs par le marqueur en repli, y compris le statut composite `SUBMITTED (date, commit sha)` lu par morceaux ; un agent qui le met à jour édite la ligne grasse et n'ajoute pas de bloc ; un projet mêlant documents neufs et anciens se lit sans distinguer les formats
- AC-FRONTAGENTS-5 : Given la commande `grep -rnE '\*\*(Status|Infix|Epic|Feature|Version|Dernière mise à jour|Last update) ?:' skills agents README.md`, When on la lance, Then toute ligne restante est dans `frontmatter.md`, `headers.md`, le format du bulk de `skills/designman-method/references/bulk.md`, une ligne de repli de lecture (marquée du mot « repli ») ou un exemple de migration
- AC-FRONTAGENTS-6 : Given les cas limites, When ils sont rejoués, Then un document aux deux formats de valeurs différentes lit le frontmatter ; un statut `LANDED` ou `READY` se lit `SUBMITTED` ou `ACTIVE` ; un `.bulk.md` ne reçoit aucun frontmatter ; les clés restent anglaises quelle que soit la langue du projet
- AC-FRONTAGENTS-7 : Given un projet dont les documents n'ont plus de ligne `**Dernière mise à jour :**`, When un agent détermine la langue, Then il la trouve par la série d'en-têtes de la story, puis de l'épic, puis du README

## Boundaries

Aucune API de code touchée. Le contrat est documentaire : les clés, leurs valeurs et leur ordre sont ceux de `skills/compound-routine/references/frontmatter.md` ; les skills et templates y renvoient sans le recopier. La règle d'agent vit dans `skills/compound-routine/SKILL.md`, non dans la référence.

## Décisions

- 2026-11-28 — Un document non migré reste édité sur sa ligne grasse ; seul un document créé reçoit le bloc. Why : la migration d'un projet appartient à `frontmatter migrate`.
- 2026-11-28 — La langue du projet se lit sur la série d'en-têtes de la story, de l'épic, puis du README. Why : les documents neufs n'ont plus de ligne `**Dernière mise à jour :**`.

## Documentation updates

- changed les templates `story.template.md`, `design.template.md`, `epic.template.md` — why : le haut du document est le frontmatter
- changed `skills/compound-routine/SKILL.md` §Frontmatter — why : porte la règle unique d'écriture et de lecture
- changed les skills `*-method`, `brainstorm`, `open-question` — why : renvoi à la règle, bloc des brainstorms et fix
- changed `headers.md` (§Project language et repli) et `ubiquitous-language.md` — why : clés, langue par la série d'en-têtes
- changed `README.md` §First steps, §boss, §Skills — why : le format décrit est le frontmatter, le repli est signalé
- changed `progress.md`, `roadmap.md`, `prepare.md` — why : statut et clés au format du frontmatter

## Dépendances

- Dep 1 : `frontmatter-schema`, `frontmatter-parser`, `frontmatter-migrate` — lifted
- Dep 2 : `frontmatter-dogfood` (B6) est bloquée par cette story

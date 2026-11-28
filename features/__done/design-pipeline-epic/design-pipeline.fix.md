# Fix : design-pipeline

**Dernière mise à jour :** 2026-09-27
**Owner :** features/design-pipeline-epic/design-pipeline.epic.md
**Infix :** DESIGNDOC
**Status :** CLOSED
**Grain :** BATCH

## FIX-DESIGNDOC-1 — Structure des sections codée en ligne dans la prose des agents (P2)

### Problem

Epic, story et design file devraient suivre chacun une liste de sections fixe et vérifiable. Les gabarits vivent en ligne dans epicman.md, storyman.md et designman.md, si bien qu'un refine ou un land peut perdre une section sans que rien ne le signale.

### Context

    epic         : Epic*, Contexte & architecture cible, Stories de l'epic, Business Rules,
                   Boundaries, Fait*, À faire*, Décisions structurantes*, OQ & Gaps, Hors scope
    story ACTIVE : Story*, Contexte & objectif*, <section métier>, Acceptance Criteria*,
                   Boundaries, OQ & Gaps, Documentation updates, Dependencies
    story LANDED : Story*, Contexte & objectif*, <section métier>, Livré* (Requirements,
                   Acceptance Criteria), Décisions, Fixes, OQ & Gaps, Documentation updates,
                   Dependencies
    design       : Goal*, Ubiquitous Language, Business Rules (cited), Boundaries*,
                   Technical Constraints, Requirements*, Acceptance Criteria*, Dependencies,
                   OQ & Gaps
    * obligatoire ; l'en-tête (titre, date, Feature|Epic, Infix, Status) reste hors liste

Reproduction : la story story-lifecycle landée (85fda95, 43bdb27) a perdu sa section Dependencies, et le gabarit ACTIVE de storyman mêlait encore la formulation Definition of done. Ci-dessus, les trois gabarits proposés, relevés sur les gabarits en ligne actuels ; Dependencies survit au land, contrairement à la note du gabarit landed.

### Intended fix

Un fichier gabarit par type de document, qui liste dans l'ordre les sections obligatoires et optionnelles avec une ligne d'indication chacune. L'agent propriétaire le lit et ne le recopie jamais.

### Resolution proposal

- Retenu : un dossier commun, templates/epic.template.md, templates/story.template.md (ACTIVE et LANDED), templates/design.template.md.
- Écarté : un gabarit à côté de chaque agent — Claude Code lit tout fichier de agents/ comme une définition d'agent.
- Contrainte : refine et land vérifient la présence des sections obligatoires du gabarit avant d'écrire.

- Fixed: 2026-09-27, commit 5df548d

## FIX-DESIGNDOC-2 — Décisions structurantes d'epicman trop verbeuses et pas toutes structurantes (P3)

### Problem

Une décision structurante devrait tenir en une phrase et contraindre les stories suivantes. Les entrées du 2026-09-27 écrites par epicman dans design-pipeline.epic.md mêlent choix locaux, redites de la story et dette déjà tracée.

### Context

    design-pipeline.epic.md, Décisions structurantes, 2026-09-27 (résumé)
    l.92  story-lifecycle livrée sans design file          -> choix local, déjà dans Fait
    l.93  bulkman et bulker n'écrivent jamais de Status    -> contraint les stories suivantes
    l.94  branche d'intégration de done lue au CLAUDE.md   -> redit le mode done de storyman
    l.95  aucun balayage des stories existantes vers AC    -> contraint les stories suivantes
    l.96  agents/agents.archi.md supprimé volontairement   -> choix local
    l.97  landée avant land-closure (encore ACTIVE)        -> dette, déjà en item 10 d'À faire

Six décisions pour une story, dont deux contraignent la suite. Le §Décisions structurantes d'epicman exclut déjà le choix local, mais rien n'écarte la redite de la story ni du Fait.

### Intended fix

Resserrer la règle : une phrase de décision, un Pourquoi court, et seulement ce qui contraint les stories suivantes. Un choix local ou un fait déjà dit dans la story reste dehors.

- Fixed: 2026-09-27, commit 5df548d

## FIX-DESIGNDOC-3 — « invariant » surutilisé dans la prose française (P4)

### Problem

La prose française devrait dire règle, garantie ou contrainte selon le cas, ou rien. « invariant » y revient par réflexe et ne figure dans aucune liste de slop français.

### Context

    $ grep -rci invariant agents features   (extrait, fichiers les plus touchés)
    features/trwg-epic/trwg.epic.md:5
    features/trwg-epic/great-verdict/great-verdict.story.md:5
    features/trwg-epic/great-verdict/great-verdict.brainstorm.md:5
    agents/lovman.md:4
    features/design-pipeline-epic/design-pipeline.epic.md:3
    design-pipeline.epic.md:37  Invariants structurants : la règle métier naît à la story…
    design-pipeline.epic.md:105 Invariants candidats du pipeline (prose — à convertir en BR…
    lovman.md:62  les invariants métier et sécurité (qui voit quoi, …)

La liste française vit à deux endroits : la section AI Slop du CLAUDE.md global (qui porte déjà « geste ») et les Generic patterns — français de la skill deslop. Les occurrences anglaises du gabarit design (« errors, invariants ») ne sont pas de la prose française.

### Intended fix

Ajouter « invariant » à la liste de slop français, avec ses remplacements : règle, garantie, contrainte, ou rien.

### Resolution proposal

- Retenu : la section AI Slop du CLAUDE.md global — deslop l'empile déjà sur ses patterns, un seul endroit suffit.
- Écarté : seulement les Generic patterns — français de deslop — ils décrivent le slop générique, pas une habitude de Claude.

- Fixed: 2026-09-27, commit 5df548d

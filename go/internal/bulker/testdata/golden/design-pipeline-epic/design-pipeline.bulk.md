# Epic DESIGNDOC

**Last update:** 2026-08-08
**Epic:** design-pipeline

3 entries across 1 document: 0 gaps, 3 open questions.
0 filled Resolutions ready for `bulker resolve`, 3 pending.
3 entries carry no key — key them in their source before `bulker resolve`.

### Epic OQ (design-pipeline.epic.md)

Open Questions:

- Open Question 3 : Où définir le glossaire UL quand le projet cible n'a pas de README adapté ?
- Proposition : README du projet par défaut ; repli sur une section dédiée du `.epic.md`. `business-rules.md` suit la même logique de niveau projet (créé/bootstrappé par le greffier au niveau du README).
- Rationale : cohérence de niveau projet entre le glossaire UL et le registre BR.
- Resolution:

- Open Question 4 : Qui attribue le numéro `BR-<INFIX>-n` ?
- Proposition : `storyman` propose le numéro (il connaît l'Infix de la story et hérite de l'Infix de l'epic pour les BR) ; le greffier `epicman` garantit l'unicité à l'enregistrement dans `business-rules.md`.
- Rationale : storyman a le contexte de l'Infix, epicman a la vue registre globale.
- Resolution:

- Open Question 5 : `.claude` doit-il avoir son propre `ROADMAP.md` ?
- Proposition : non pour l'instant — la section À faire de cet `.epic.md`, déjà ordonnée par priorité, tient lieu de backlog pour le repo ; on créera un `ROADMAP.md` le jour où plusieurs chantiers coexisteront hors de cette epic.
- Rationale : la skill `roadmap` crée le fichier au premier mode d'écriture, mais amorcer le tout premier `ROADMAP.md` d'un repo est un choix de projet, pas un effet de bord d'un `epicman update` — et deux backlogs concurrents coûteraient plus qu'ils ne rapporteraient.
- Resolution:

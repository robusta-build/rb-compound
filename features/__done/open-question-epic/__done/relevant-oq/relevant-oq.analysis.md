# Analyse : pertinence des Open Questions et des Gaps

**Date :** 2026-10-10
**Epic :** open-question-epic
**Sert à :** story `relevant-oq` (storyman)

## 1. Méthode et volume

Méthode :

- Script sur l'historique git de `features/**/*.md` (mts : 367 commits, trwg : 7). Chaque version de fichier est parsée. Une entrée est identifiée par sa clé, ou par fichier + texte de question si elle n'a pas de clé. On garde la première Resolution non vide, la date d'apparition et la présence à HEAD.
- Relu à la main : les 77 Resolutions en texte libre, les 129 entrées restées vides, les 122 `lgtm`. Les entrées des trois epics trwg, repliées sans Resolution commitée, sont relues dans les décisions datées du commit `4ca06f3`.
- Deux époques dans mts. Legacy (PRD, idea, `- [ ]`, `Q1 :`, champ `Note :`) : 351 entrées. Leurs 120 `Note: lgtm` sont préremplies par les agents et ne valent rien. Les 46 notes en texte libre de Nicolas servent d'exemples. Les chiffres ci-dessous portent sur le format actuel (`OQ-`, `Gap-`, `Open Question n`, `Gap n` + `Resolution:`).

Volume du format actuel, 328 entrées :

- mts 162, trwg 166. Gaps 126, OQ 202.
- Par type de document : mts story 84, design 52, brainstorm 25, epic 1. trwg brainstorm 71, story 58, design 19, epic 18.
- Par epic : trwg data-epic 66, foundation-epic 60, ratings-epic 40, écrits en deux jours. mts watcher-mvp-epic 63, curation-epic 54, terraform 24. Moyenne 5 entrées par document, jusqu'à 11 (`whitelist.story.md`).

Répartition de la première Resolution :

- `lgtm` sec : 122 (mts 26, trwg 96).
- Texte libre : 77 (mts 44, trwg 33). À la lecture : 29 corrections franches de la Proposition, 9 nuances partielles, 8 entrées rendues sans objet (par l'implémentation ou par une autre réponse), 31 acceptations argumentées.
- Vide : 129 (mts 92, trwg 37). Parmi elles, les 18 entrées des epics trwg ont été arbitrées hors fichier : 9 corrections d'après les décisions datées.
- Au total, environ 50 entrées ont changé la direction (corrections et nuances), soit 15 % du corpus.

Délais :

- 197 Resolutions sur 199 sont écrites le jour où l'entrée apparaît.
- Les 67 entrées mts encore vides à HEAD ont toutes plus de 30 jours (médiane 64). Une question restée sans réponse pendant la session ne reçoit plus jamais de réponse.

## 2. Exemples

### Pertinentes : la réponse change la direction ou apporte une information absente

- mts `chain-socket-liveness.design.md`, Open Question 2 : « le superviseur vit-il dans `src/liveness/`, ou dans un workspace dédié ? » P : dans l'app. R : « proposition refusée… la frontière devient une impossibilité de résolution de module ». Frontière.
- trwg `vitest-projects.story.md`, OQ-VITESTPROJECTS-2 : script `test` par module ou racine seule ? P : racine. R : « un test par module. On peut abandonner un module, et je ne veux pas que ça casse tout ». Frontière et intention.
- trwg `foundation-epic.epic.md`, Gap-FOUNDATION-2 : émission vers `dist/` ou exécution directe des `.ts` ? Décision : pas d'émission, Node 24, « l'humain veut la pratique courante plutôt que l'existant ». Modèle d'exécution.
- mts `whitelist.story.md`, OQ-PROFILESCOPE-3 : « où vit le répertoire de profils ? » P : dans l'app watcher. R : `packages/mts-oracle/profiles/`. Emplacement entre paquets.
- trwg `race-results.story.md`, OQ-RACERESULTS-2 : « d'où viennent les résultats ? » P : saisis à la main. R : « Ah non, je vais pas le faire à la main ». Effort humain.
- mts `alerting-cleanup.story.md`, Open Question 2 : garder le flux Firehose ? P : le garder. R : « remove, against the proposition… zero cost ». Budget.
- mts `_future/swaap-epic/treasury-curve/treasury-curve.design.md`, Gap-TREASURY-2 : compléter la curation pour trois chaînes ? R : « on ne touche pas à la curation pour swaap, c'est vraiment un side project ». Priorité.
- trwg `race-results.brainstorm.md`, OQ-RACERESULTS-10 : quand relever le podium ? P : dans la semaine. R : « il faut distinguer un vainqueur asap ». Produit visible.
- trwg `kerbside-collector.story.md`, Gap-KERBSIDE-1 : contre quel texte vérifier l'extrait ? R : « Utiliser l'api JSON plutôt, même incomplète ». Question racine : la réponse a rendu 4 autres entrées sans objet.
- mts `__done/venue-discovery/venue-discovery.design.md`, Open Question 1 : renommer la clé `pools` en `venues`, changement de contrat. R : « lgtm : on peut se permettre de détruire les données anciennes ». Un `lgtm` qui porte l'information décisive sur des données persistées.
- mts legacy `watcher-multichain.story.md` : un process par chaîne ou un seul runtime ? R : « plutôt un process par token ». Architecture.

### Non pertinentes : l'IA pouvait trancher, ou rien n'était à demander

- trwg `ci-pipeline.story.md`, OQ-CIPIPELINE-2 : « à quelle heure le cron du lundi ? » `lgtm` sur 08:00 UTC. Le brainstorm l'a ensuite corrigé seul en 08:17 (OQ-CIPIPELINE-9, `lgtm`) : l'état de l'art suffisait.
- trwg `racefans-collector.story.md`, OQ-RACEFANS-2 : 20 ou 100 posts ? `lgtm` sur 100. Le même jour, Gap-RATINGSBACKFILL-9 : « Avec 20 posts, on aura assez ». Deux réponses contradictoires : `lgtm` d'inattention.
- mts `pool-shortlist.story.md`, OQ-POOLSHORTLIST-3 : `pool-shortlist.yaml` ou `pools-shortlist.yaml` ? Vide depuis deux mois. Nom de fichier.
- mts `venue-family-coverage.design.md`, Open Question 1 : « quelle marge ? » P : 25 bps. Vide, et le design est passé APPROVED quand même. Paramètre calibrable.
- mts `__done/identity-resolution/identity-resolution.design.md`, Gap 2 : plan `Documentation updates` incomplet. Vide, story LANDED. 19 entrées de ce type ; sur chain-socket-liveness Gap 2, Nicolas : « docman dérivera lui-même les lieux depuis le code livré ».
- trwg `infra-terraform.design.md`, Gap-INFRATERRAFORM-10 : « the story has not folded the arbitrated brainstorm entries ». Six entrées de ce type, toutes vides : c'est une action pour storyman.
- trwg `racefans-collector.brainstorm.md`, OQ-RACEFANS-6 : enregistrer une BR provisoire ? R : « c'est une tautologie, pas une BR ».
- trwg `ci-pipeline.story.md`, OQ-CIPIPELINE-3 : protéger `main` ? R : « non, let's break things and move fast ». Même refus de rigueur ajoutée sur OQ-WORKSPACELAYOUT-1 (« ne rien prouver ») et OQ-PROFILESCOPE-18 (« on abandonne le snapshot »).
- trwg `workspace-layout.design.md`, OQ-WORKSPACELAYOUT-7 : « is that the intended reading? » Interpréter une Resolution déjà donnée. Vide.
- trwg `lint-format.story.md`, OQ-LINTFORMAT-1 : Prettier ou oxfmt ? P : Prettier. R : « oxfmt… Prettier, qui est deprecated ». Même cas pour OQ-FOUNDATION-5 (ESLint ou Biome, décidé : oxlint). La question était superflue, mais la Proposition, conservatrice, était fausse.
- Contre-exemple, trwg `infra-terraform.story.md`, Gap-INFRATERRAFORM-1 : OpenTofu choisi par l'IA. R : « ok, on utilise terraform, je l'ai installé partout, flemme de changer ». L'état de l'art doit compter l'outillage que l'utilisateur a déjà sur ses autres repos et sur son poste.

## 3. Heuristique

### Critères, chacun testable par oui ou non

- C1, coût de retour : se tromper oblige-t-il à migrer des données persistées, casser un consommateur hors du module, ou réécrire plus d'un module ? Confirmé, avec une réserve : Nicolas juge réversible ce que l'IA croit coûteux (« on changera le lendemain si besoin », « on peut détruire les données anciennes »). Des données jetables font tomber le critère.
- C2, frontière : le choix déplace-t-il une frontière (app, module, package, workspace, contrat public, format lu par un autre programme, répertoire racine) ? Confirmé : les questions d'emplacement (où vit X, quel module, quel répertoire) sont la catégorie la plus corrigée, avec 7 corrections et 1 nuance sur 14 réponses, contre 15 % de corrections en moyenne. Un emplacement interne à un module reçoit un `lgtm` (`averageOf` dans le parser).
- C3, information détenue par l'humain : la réponse dépend-elle d'un budget, de l'appétit au risque, d'une priorité entre sous-projets, de l'effort humain, ou d'un état hors du repo (outils installés, ressources déjà détruites, fournisseur unique) ? Confirmé : c'est le motif dominant des textes libres (« zero cost », « side project », « On n'utilise que Alchemy », « ça a déjà été drop », « je l'ai installé partout »).
- C4, produit et périmètre : le choix change-t-il ce que l'utilisateur final voit, ou ce que la feature livre ? Confirmé (OQ-RACERESULTS-10, OQ-RACEDATA-3, repli LLM retiré par OQ-RATINGS-5).
- C5, interchangeable : les options rendent-elles le même service et se remplacent-elles localement (outil, lib, format interne, nom interne, horaire) ? Confirmé. Les corrections sur ce type vont vers l'option moderne (oxlint, oxfmt, exécution `.ts` native) ou vers l'outillage déjà présent chez l'utilisateur (Terraform), jamais vers l'option prudente proposée.
- C6, calibrable : est-ce un nombre ajustable par config, sans migration ? Confirmé (25 bps, 200 sous-appels, seuil 0.25 : vides ou `lgtm`). Exception : un nombre qui encode une tolérance métier ou un coût reste soumis à C3 (staleness 3 jours corrigée en 30, rétention « 5 jours max », un appel toutes les 30 secondes).
- C7, vérifiable : la réponse est-elle dans le code, git, l'epic, l'UL ou le registre ? C'est déjà la règle de la skill `open-question`. Le legacy montre des questions que l'IA pouvait vérifier seule (`README.md` existe-t-il ?).
- C8, dépendante : l'entrée découle-t-elle d'une autre entrée ouverte ? Confirmé : 12 entrées « bloqué sur ». Gap-SEASONCALENDAR-6 en a engendré 5, et la réponse sur l'API JSON de Kerbside en a fermé 4.
- C9, ménage : l'entrée demande-t-elle à un agent de faire son travail (refine, plan de doc, entrée UL, commentaire périmé, mesure après livraison) ? Confirmé : 29 entrées mts restent vides sur une feature LANDED, APPROVED ou IMPLEMENTED. Ce sont 5 entrées UL, 5 plans de doc, 5 mesures après livraison, 10 paramètres techniques et 4 divers.

### Les hypothèses de départ face aux données

- « Les Gaps sont plus critiques que les OQ » : infirmé en l'état. Les Gaps sont corrigés moins souvent (9 % contre 13 %) et laissés vides plus souvent (44 % contre 37 %). La cause : le ménage (UL, plan de doc, story non repliée) est rangé en Gap. Les Gaps restants sont bien critiques : contradiction entre story et code, entre deux stories, pièce amont manquante (Gap-SEASONCALENDAR-6, Gap-FOUNDATION-1 et 2, Gap-SOLIDSTACK-1).
- « `lgtm` = faible pertinence » : vrai en masse (96 `lgtm` en une passe sur trwg, dont deux réponses contradictoires), faux entrée par entrée. Gap-SEASONCALENDAR-6 (qui lit `./config/`) et Fargate contre EC2 (watcher-on-aws) sont structurants et ont reçu `lgtm`. Sur une question qui passe C1 à C4, un `lgtm` reste une validation utile.
- « Texte libre qui corrige = forte pertinence » : confirmé.
- « Sans réponse alors que le travail avance = non pertinent » : confirmé par les 29 entrées ci-dessus.

Biais de l'IA révélés par les données :

- Candidates BR : 20 propositions d'enregistrer une règle. 11 refusées (« pas du tout une BR », « tautologie », « solution technique »), 7 jamais répondues, 2 `lgtm` jamais enregistrées : le registre trwg est vide.
- Rigueur ajoutée (protection de branche, preuve, snapshot, scénarios destructifs) : refusée à chaque fois.
- Outillage : l'IA propose de garder l'existant, Nicolas choisit le standard moderne.
- UL : 8 `lgtm`, 4 refus (« rien de plus en UL », side project), 7 sans réponse.

### Classification

- Niveau 1, demander : au moins un critère parmi C1 à C4, et ni C7 ni C8. L'IA écrit une OQ ou un Gap avec une Proposition. Exemples : Rust ou TypeScript, emplacement d'un package, budget, effort demandé à l'humain.
- Niveau 2, trancher et tracer : C5 ou C6, sans C1 à C4. Règles par défaut : l'outil déjà en place dans le repo ou dans les autres repos de l'utilisateur, sinon le standard moderne accepté par l'industrie ; l'option la plus légère ; pas de BR ; pas d'ajout d'UL hors des termes que le code ou un contrat emploie. La décision est écrite comme une affirmation dans le corps, avec une ligne de motif, hors de la section OQ. Nicolas la conteste en relisant, sans qu'on l'interroge.
- Niveau 3, ne rien écrire : C7, C8 ou C9. L'IA vérifie et affirme, renvoie à la clé racine, ou exécute ou délègue l'action (storyman refine, docman, fixman).

Couverture sur le corpus :

- Environ 27 des 50 entrées corrigées ou nuancées sont de niveau 1.
- Environ 17 auraient été bien tranchées par les règles par défaut des niveaux 2 et 3 : 8 BR, 3 refus de rigueur, 5 choix d'outils, 1 plan de doc.
- 3 restent mal couvertes : deux refus d'UL et un choix de process (OQ-PROFILESCOPE-16).
- Environ 45 entrées relèvent du niveau 3 sur leur seule catégorie (12 dépendantes, 19 plans de doc, 6 stories non repliées, 3 interprétations, 8 sans objet), et 39 du niveau 2 (20 BR, 19 UL).

### À trancher par la story

- Conflit avec la skill `business-rule`, où une BR naît comme OQ validée par un humain. Les données plaident pour « pas de BR » par défaut et aucune question.
- Forme de la trace du niveau 2 : la skill `open-question` interdit les marqueurs inline. Une ligne de décision datée dans le corps suffit-elle ?
- Source de « l'outillage déjà en place chez l'utilisateur » : `CLAUDE.md` du projet, repos voisins, poste.

## 4. Ce qui rend une question incompréhensible

Constats :

- Une question qui n'en est pas une : 19 OQ sur 202 n'ont pas de « ? ». Exemple, Open Question 1 de `venue-discovery.design.md` : « renommer la clé yaml `pools` en `venues` est un changement de contrat que l'opérateur peut refuser. »
- Des clés en chaîne : Gap-SEASONROLLOVER-3 cite 4 clés d'entrées et 5 AC dans la question elle-même.
- Des rafales de `fichier:ligne` : Gap-PROFILESCOPE-7 en aligne 7.
- Un vocabulaire inventé par l'agent et absent de l'UL : « porte A », « cran », « escalier aval à trois barreaux », « rayon de repointage », « recours », « remontée », « E5 et H6 », « section 12 ».
- Deux décisions dans une question : OQ-PROFILESCOPE-3, « où vit le répertoire de profils, et le mot « profil » désigne-t-il une seule notion ? ».
- Du jargon de process Compound : « folded », « DoD », « Dep 3 », « plan Documentation updates », « bulk ».
- La langue : 27 entrées en anglais dans des projets rédigés en français, 22 restées vides. Signal faible, mêlé à leur date récente.
- La longueur seule ne prédit rien (médiane 213 caractères sur mts, p90 429), et le taux de vide est le même dans chaque tranche. Ce qui gêne, c'est la densité de références et les termes inventés.

Règles d'écriture :

- La ligne de question finit par « ? » et se lit seule, sans ouvrir de fichier, en 150 caractères environ.
- Une question porte une seule décision.
- Les options sont nommées par leur conséquence pour Nicolas (« qui pourra consommer la lib »), pas par un identifiant.
- Le vocabulaire vient de l'UL ou du langage courant. Un terme forgé dans le document est interdit dans la question.
- Aucune clé `R-`, `AC-` ou `OQ-` dans la question ; une au plus dans le Rationale.
- Aucun `fichier:ligne` dans la question ; un seul dans le Rationale, si la preuve l'exige.
- La question est écrite dans la langue du document.
- Test final : la question se comprend-elle dans le bulk, sans sa source ? Sinon, la réécrire.

## 5. Limites

- mts : beaucoup de Resolutions ont été réécrites par l'agent après un arbitrage oral (« lgtm (2026-08-26). `var.ami_id` is pinned… »). La part de `lgtm` et de texte libre y est bruitée, et l'arbitrage réel, fait en conversation, n'est pas dans git.
- Une Resolution saisie puis repliée dans le même commit n'apparaît jamais dans git : 25 entrées mts et 18 trwg ont disparu vides. Elles sont reconstituées pour les epics trwg, pas pour mts.
- trwg, c'est une seule passe d'arbitrage sur deux jours, presque entièrement en `lgtm`. mts couvre trois mois mais avec plus de bruit.
- Le classement en correction, nuance ou acceptation est fait par un seul lecteur. Les catégories (BR, UL, plan de doc, emplacement) sont repérées par mots-clés : les chiffres sont des ordres de grandeur.
- Les anciennes clés `Open Question n` se confondent entre bulk et source : quelques doublons subsistent (cicd).
- On ne mesure pas ce qu'aurait coûté une mauvaise décision prise sans question.
- Le seuil de pertinence dépend du stade du projet. trwg et swaap sont en mode « move fast ». Un projet client (armée, hôpital) ferait monter C3 et demanderait plus de questions.

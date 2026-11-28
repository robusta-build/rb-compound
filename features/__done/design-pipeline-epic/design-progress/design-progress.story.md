# Story : L'avancement par groupe de Requirements sur un design doc en cours

**Dernière mise à jour :** 2026-08-11
**Feature :** design-progress
**Infix :** DESIGNPROGRESS
**Status :** ACTIVE

## Story

En tant que mainteneur du pipeline Compound, je veux voir d'un coup d'œil, sur un design doc partiellement implémenté, ce qui est fait, ce qui est en cours et ce qui n'est pas commencé par groupe de Requirements, afin de reprendre un chantier interrompu sans relire le code ni rouvrir les tests.

## Contexte & objectif

Les anciens documents `/concept` (les « PRD ») portaient un en-tête de suivi : une ligne par groupe de Requirements, un état, un compte `2/4`, un total. Sur un document terminé cette vue ne servait à rien, mais sur un document en cours elle répondait à la seule question qui compte à la reprise : par où j'en étais. C'est cette vue-là que la story ramène, et rien d'autre.

Elle amende deux textes existants sans les effacer. La décision d'epic du 2026-07-18 supprimait « la machinerie de suivi de progression héritée de `concept.md` » (états ❌📝⏳🧪✅, tables Progress synchronisées, règle « Progress is truth ») au motif qu'elle contredisait « le code est la référence » ; ce motif reste valide et la story ne le renverse pas. `design-lifecycle.story.md:40` exclut « le retour d'une machinerie de progression, sous quelque forme que ce soit » : cette exclusion date d'une story qui n'avait à trancher que l'état du document, et c'est elle que la présente story rouvre, explicitement.

Le pivot tient en une phrase : l'échelle `DRAFT → APPROVED → IMPLEMENTED` livrée par `design-lifecycle` reste l'état du document, seule ligne grepable et inchangée ; ce que cette story ajoute est la granularité par groupe de Requirements, visible seulement tant que le document est en cours. L'échelle reste à trois barreaux — un document en cours se reconnaît au bloc lui-même, `ITERATING` n'est pas rouvert.

La forme est arbitrée : une jauge ASCII de 20 cellules par groupe, un préfixe texte à largeur fixe (`TODO`, ` WIP`, rien quand le groupe est clos), `✅` en fin de ligne sur les seuls groupes clos. Pas d'emoji en tête de ligne : il occupe deux colonnes là où `WIP` en occupe trois, et l'alignement du bloc casse. Le rendu normatif vit dans le design doc et dans `agents/designman.md` §Bloc Progress ; la story ne le duplique pas.

L'écrivain est le main agent, qui possède déjà la ligne de statut : le bloc se pose juste en dessous et se rafraîchit avant le commit, au moment où l'information existe. `designman` ne compte jamais, `tddman` et `codeman` continuent de ne rien écrire dans le design doc — la décision du 2026-07-31 n'est pas rouverte. Une vue déclarée dérivera par moments : coût assumé, déjà payé en faisant du bloc un indicateur et non un contrat.

## Ce qui revient, ce qui ne revient pas

- Revient : l'avancement par groupe de Requirements, avec un compte lisible (`3/4`) et le libellé du groupe.
- Revient : la lecture instantanée d'un chantier interrompu, sans ouvrir le code.
- Ne revient pas : « Progress is truth » — le code reste la référence, la vue est un indicateur, jamais un contrat.
- Ne revient pas : le tableau markdown, les états sur les lignes `R-`, l'annotation de report (`R84 → V1`), ni un pourcentage faisant autorité contre le code.
- Ne revient pas : la vue sur un document terminé, où elle n'a jamais rien appris à personne.

## Definition of done

- Un design doc en cours d'implémentation porte une vue d'avancement par groupe de Requirements, lisible en un coup d'œil, sans ouvrir le code.
- La forme retenue — jauge ASCII, non tabulaire — est gravée dans `agents/designman.md`, rendu normatif à l'appui.
- L'échelle `DRAFT / APPROVED / IMPLEMENTED` est inchangée : elle reste le seul état du document, sur la première ligne `**Status:**`, et la vue ne s'y substitue pas.
- Le main agent possède la vue et la rafraîchit pendant l'implémentation ; `designman` ne compte jamais, `tddman` et `codeman` restent hors du design doc.
- La vue disparaît quand le document passe IMPLEMENTED, supprimée dans l'édition même qui écrit le statut.
- L'exclusion de `design-lifecycle.story.md:40` est amendée d'un renvoi vers cette story, plutôt que laissée en contradiction frontale.
- Ne couvre pas `commands/concept.md` ni `commands/migrate.md`, déjà tracés en items 4 et 7 de l'epic.
- Aucune Business Rule créée.

## Documentation updates

- change la description publique de `designman` dans `README.md` — why: elle annonce un design doc sans suivi de progression, ce qui devient faux.
- change `ubiquitous-language.md` (§States and locations) — why: le bloc Progress devient un mot du vocabulaire, à définir à côté de `Status` et `LANDED`.

## Dependencies

- `design-lifecycle` : l'échelle à trois barreaux est livrée et le bloc se pose par-dessus, pas à côté — dépendance levée.

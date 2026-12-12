---
feature: integration
epic: agent-iteration-3
infix: INTEGRATION
status: ACTIVE
dependsOn: document-access
resolved: '2026-12-12'
---

# Story : boss resolve intègre n'importe quelle source

## Story

En tant que Nicolas, je veux que `boss resolve <integration-source>` intègre dans l'epic courante ce que contient une source (un MCP, une page web, une epic), en confiant chaque contenu au propriétaire du document concerné, afin de dire « boss resolve » sur un connecteur externe sans que boss le prenne pour un nom d'epic ni porte lui-même les cas particuliers.

## Contexte & objectif

Aujourd'hui `boss resolve` ne connaît que `<epic>` et `<story>`. Dans « boss resolve the relay », boss prend « the relay » pour une epic; or le relay est un MCP externe que rbc ne connaît pas, et il peut renvoyer plusieurs epics. `boss resolve <epic>` est déjà une intégration : sa source est l'epic et les documents de ses stories. On le range dans un cas général au lieu d'ajouter un cas.

Pour que boss.md n'ait plus de cas particuliers, chaque agent déclare `## Document access` et `## Resolve policy` (story `document-access`, dont celle-ci dépend). Boss remet chaque contenu au propriétaire du document où il atterrit, qui applique sa `Resolve policy`.

- Grammaire visée: `<integration-source> ::= <source> | <epic> | <epics>`; une source est un MCP, une page web, un document de brainstorm, de réflexion, d'itération ou de retour d'expérience.
- Ce qu'on intègre n'est pas que des Open Questions: une réponse d'entrée est une forme parmi d'autres.
- Quand la source ne désigne pas l'epic cible, c'est l'epic courante. À tout moment boss sait quelle est son epic, ou qu'elle n'est pas définie et en réclame une.
- L'epic courante, dans l'ordre: 1) la dernière epic travaillée par un agent RBC, quel qu'il soit (boss, epicman, storyman…), en atw ou non, lue dans git (l'epic du dernier commit touchant `features/<epic>/`, une epic archivée dans `__done/` est écartée, aucun fichier d'état) ; 2) l'agent principal décide selon le contexte récent de la conversation; 3) on demande à l'utilisateur. Aucune branche n'est imposée.
- Boss n'a aucun outil MCP: l'agent principal parle à la source et transmet son contenu à boss, par une ligne `Source: <nom>` suivie du contenu dans un bloc de code du prompt; pour un contenu qui n'est pas une réponse, il nomme aussi le document d'atterrissage (story, epic ou chemin). L'utilisateur connecte lui-même le MCP, et Claude peut changer sa gestion des MCP, il faudra être réactif. RB Compound n'utilise pas le relay.
- Contrainte forte: boss.md ne grossit pas. Des cas particuliers disparaissent au profit du cas général.
- rbc ne nomme aucune source précise dans ses agents; le relay n'est qu'un exemple de MCP. Le `grep` d'AC-INTEGRATION-5 reste tel quel: les mots ordinaires qu'il trouve aujourd'hui (`relayed` dans `agents/`, `skills/`, `references/`) sont reformulés.

## Acceptance Criteria

- AC-INTEGRATION-1 : Given `boss resolve <name>` où `<name>` n'est ni une story ni une epic, When l'agent principal peut lire une source de ce nom (serveur d'outils connecté par l'utilisateur, URL, chemin d'un document) et transmet son contenu à boss (ligne `Source: <nom>` puis bloc de code), Then boss la traite comme source d'intégration; sans contenu transmis, il refuse sans rien écrire et cite les formes acceptées.
- AC-INTEGRATION-2 : Given `boss resolve <epic>` ou `boss resolve <story>`, When il tourne, Then le résultat, le commit et le rapport (dont `Source: bulk | documents`) restent ceux d'aujourd'hui, et boss.md décrit ces deux formes comme des cas de la source d'intégration, sans section à part.
- AC-INTEGRATION-3 : Given une source dont le contenu est une réponse à une entrée existante, When boss intègre, Then la réponse est écrite dans l'`Answer:` de l'entrée puis suit la chaîne de resolve; Given un contenu qui n'est pas une réponse (brainstorm, réflexion, itération, retour d'expérience), Then boss le remet au propriétaire du document où il atterrit, que l'agent principal nomme en transmettant le contenu, qui le traite selon sa `Resolve policy`, et boss n'écrit aucun corps; sans document nommé, boss rapporte le contenu non placé et n'écrit rien.
- AC-INTEGRATION-4 : Given une source, When elle désigne une ou plusieurs epics, Then seule l'epic courante est intégrée, les autres sont nommées au rapport et boss peut demander à l'utilisateur s'il doit reporter partout; When elle n'en désigne aucune, Then l'epic cible est l'epic courante; When la dernière epic travaillée est archivée, Then elle est écartée et la règle suivante s'applique; When l'epic courante n'est pas définie, Then boss demande laquelle à l'utilisateur. boss.md définit l'epic courante en un seul endroit que les autres sections citent.
- AC-INTEGRATION-5 : Given boss.md avant et après la story, When on compte, Then le fichier n'a pas plus de lignes (582) ni plus de mots (8730) qu'avant, exemples compris; il contient au moins trois bons exemples (une epic, une URL, un MCP) et au moins deux mauvais exemples trop ambigus, chacun suivi de la réponse de boss: un refus qui demande une précision; `grep -ri "relay\|rooftop"` sur `agents/`, `skills/` et `references/` ne trouve rien.
- AC-INTEGRATION-7 : Given les cas limites, When ils sont rejoués, Then un nom à la fois story et source, ou epic et source, est refusé (« passe un chemin ») ; `boss resolve` sans cible est refusé ; une source que l'agent principal ne peut lire arrête le run sans écriture ; une source vide donne `Resolve: nothing to resolve` ; une epic désignée par la source hors de l'epic courante est signalée et non résolue ; une source sans epic quand l'epic courante est indéfinie réclame une epic ; un agent sans `Resolve policy` est signalé et ne reçoit rien.
- AC-INTEGRATION-8 : Given une source qui porte des réponses, When boss intègre, Then les réponses de plusieurs stories de l'epic courante atterrissent chacune dans leur entrée et le rapport les compte par story ; une réponse dont la clé ne correspond à aucune entrée est nommée au rapport et écrite nulle part ; une entrée déjà répondue garde son `Answer:` et la réponse de la source est signalée ignorée ; une seconde exécution avec le même contenu donne `Resolve: nothing to resolve`.

## Boundaries

Prose du plugin seulement (`agents/*.md`, `ubiquitous-language.md`, `README.md`): aucune API de code n'est touchée.

## Documentation updates

- change la grammaire de `resolve`, l'epic courante et les exemples in `agents/boss.md` — why: la source d'intégration remplace des cas particuliers, boss passe par la `Resolve policy` des propriétaires
- change `resolve`, et ajouter `integration source`, `current epic` in `skills/compound-routine/references/ubiquitous-language.md` — why: termes nouveaux
- change les mots ordinaires qui contiennent `relay` (`relayed`) in `agents/boss.md`, `agents/bulkman.md`, `agents/storyman.md` — why: le `grep` d'AC-INTEGRATION-5 ne doit rien trouver
- change §boss in `skills/compound-routine/SKILL.md`: l'agent principal lit la source et envoie `Source:`, `Landing:` et `Epic:` à boss — why: boss n'a aucun outil MCP, ce contrat est le seul chemin d'une source vers lui
- ajoute la ligne `boss resolve <integration-source>` in `README.md` (aucune ligne `boss resolve` aujourd'hui, c'est une création) — why: elle accepte une source

## Dependencies

- Dep 1: `document-access` — chaque agent déclare sa `Resolve policy` avant que boss y remette un contenu

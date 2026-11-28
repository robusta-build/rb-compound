# Story : Rendre storyman concis par défaut

**Dernière mise à jour :** 2026-06-22
**Feature :** storyman

## Story

En tant qu'utilisateur de l'agent storyman,
je veux qu'il produise des stories courtes et directement exploitables,
afin de ne plus avoir à réécrire une version « Simplifié » à la main en bas de chaque fichier.

## Contexte & objectif

L'agent storyman (`agents/storyman.md`) sur-produit. Sur les stories bl-gap de la semaine dernière (serveur-dev, dumps-reference-db, daoloader-factory-spring, blexchange-local, openapi-codegen), la sortie faisait 150 à 195 lignes, et j'ai dû ajouter à la fin de chaque fichier une section `=== Simplifié` de 30 à 50 lignes qui était la seule vraiment utilisable.

En comparant la sortie de l'agent et ma version simplifiée, le constat est clair : l'agent gonfle la story avec des sections que je jette systématiquement. Le template actuel impose toutes ces sections comme obligatoires ; il faut inverser la logique et faire du court le défaut.

Ce que je garde, à chaque fois :

- la Story (En tant que / je veux / afin de), avec un titre de section simple `## Story` — pas `## Story clarifiée` ;
- `## Contexte & objectif` réduit à 2-3 paragraphes courts, avec le blocage majeur écrit en une phrase dans le texte (pas en tableau) ;
- éventuellement une seule section métier propre à la story (ex. « Quels services déporter »), en puces courtes ;
- `## Definition of done` en puces plates décrivant les attendus/le périmètre — pas de cases à cocher, pas de numérotation AC1…AC8 ;
- `## Open Questions` : on la garde. Mes versions « Simplifié » ne la montraient pas, mais c'est une omission de ma part — la section reste utile pour remonter les vrais arbitrages au PO. Elle doit rester sélective (quelques questions qui comptent), pas exhaustive.

Ce que je supprime à chaque fois :

- la section `## Prérequis` et son tableau type / statut / détenteur / autorisation requise ;
- la section `## Contrat (entrées / sorties)` ;
- la section `## Périmètre` (Dans / Hors) — le « hors périmètre » utile se fond dans la Definition of done ;
- les `## Tâches` (T1/T2/T3) et la double Definition of Done ;
- les callouts d'en-tête (`> Story technique…`) et le boilerplate (« Tests UT passants », « Documentation écrite si pertinent ») quand il n'apporte rien.

## Definition of done

- Le template de sortie de `agents/storyman.md` ne contient plus que : titre, méta (date + feature), `## Story`, `## Contexte & objectif`, une section métier optionnelle, `## Definition of done`, et `## Open Questions`.
- Prérequis, Contrat, Périmètre, Tâches sont retirés du template imposé. S'ils restent mentionnés, c'est comme « à n'ajouter que si la story le réclame vraiment », pas comme sections par défaut.
- Open Questions est conservée mais sélective : quelques vrais arbitrages pour le PO, au format Q / Proposition / Note: lgtm, à omettre s'il n'y en a pas.
- La Definition of done est en puces plates, sans cases à cocher ni numérotation AC.
- Les règles d'or et les consignes de formatage sont alignées : viser ~50 lignes, supprimer ce dont l'utilisateur ne se sert pas plutôt que tout détailler.
- Vérification : relancer storyman sur une des stories bl-gap brutes produit une sortie proche de ma version `Simplifié` (plus les Open Questions), sans réécriture manuelle nécessaire.

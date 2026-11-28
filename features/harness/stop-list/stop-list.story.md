# Story : Une liste fermée de sept motifs d'arrêt, écrite une seule fois

**Dernière mise à jour :** 2026-11-28
**Feature :** stop-list
**Epic :** [harness](../harness.epic.md)
**Infix :** STOPLIST
**Status :** ACTIVE

## Story

**En tant que** Nicolas, **je veux** une seule liste fermée de sept motifs d'arrêt, lue par le Boss et validée par le code, **afin que** le Boss en ATW ne s'arrête que sur ces sept motifs et que le hook d'arrêt de B7 sache lesquels sont valides.

## Contexte & objectif

Action 1 du plan, batch B2. Aujourd'hui les arrêts du Boss sont dispersés dans `skills/boss-method/SKILL.md` (§Pipeline Overview) et la règle « demande à l'humain » pèse plus lourd que le mode ATW. La liste de sept motifs est déjà arrêtée par Nicolas (épique, Décisions structurantes) : cette story l'écrit à un seul endroit et la rend vérifiable.

Cette story livre la liste et ses numéros. Le registre de décisions (decision-register), la consigne ATW complète (atw-instructions) et le hook (atw-stop-hook) viennent dans leurs stories.

## Prompt et code

- Prompt : `skills/boss-method/references/stop-list.md` (nouveau), les sept motifs avec numéro, libellé et exemple ; le chemin ATW de `skills/boss-method/SKILL.md` la cite sans la recopier. Le jugement « ce cas tombe-t-il dans la liste » reste au Boss.
- Code : les numéros 1 à 7 comme jeu de constantes, plus un test qui lit les numéros du fichier et les compare aux constantes. Le hook de B7 valide un motif d'après ces constantes.

## Acceptance Criteria

- AC-STOPLIST-1 : Étant donné le Boss en ATW qui envisage de s'arrêter, quand il cherche les motifs permis, alors il trouve les sept motifs, numérotés de 1 à 7, dans un seul fichier, chacun avec son libellé et un exemple.
- AC-STOPLIST-2 : Étant donné le chemin ATW de `skills/boss-method/SKILL.md`, quand on le lit, alors il renvoie au fichier de la liste et ne reproduit aucun motif : la liste n'existe qu'à un endroit.
- AC-STOPLIST-3 : Étant donné le fichier de la liste et le jeu de constantes, quand le test s'exécute, alors il passe si les deux portent les mêmes numéros ; il échoue en nommant le numéro si un motif est ajouté, retiré ou renuméroté d'un seul côté.
- AC-STOPLIST-4 : Étant donné le jeu de constantes, quand on lui présente un numéro hors de 1 à 7 (0, 8, un texte, vide), alors il le refuse.
- AC-STOPLIST-5 : Étant donné un doute qui n'est dans aucun des sept motifs (une RLOQ, un bug dans le périmètre, « est-ce que je continue ? »), quand le Boss relit la liste, alors elle lui dit que ce n'est pas un arrêt : il tranche et consigne.
- AC-STOPLIST-6 : Étant donné les cas limites, quand ils sont relus contre la liste, alors : la fusion de l'épique dans develop n'est pas un arrêt du motif 3 ; la release vers main en est un (OQ-HARNESS-6) ; un bug hors périmètre n'arrête que si la suite en dépend, motif 5 (OQ-HARNESS-7) ; un budget d'escalade épuisé est le motif 7 ; un motif d'une liste non fermée (huitième numéro) n'existe pas.

## Boundaries

Zoom : les packages touchés. Les noms sont des esquisses, fixés par designman. Rien dans `boss-method` ne pointe vers `harness` dans cette story : le Boss lit un fichier, il ne lance aucune commande. La boucle `boss-method` / `harness` de l'épique naît avec les commandes de B6, pas ici.

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: the packages touched by this story. No loop.

  package `harness` [new: stop-motives, stop-list test]
      │
      │ library (reads the list file)
      ↓
  skill `boss-method` [modified: stop-list.md, SKILL.md ATW path]
```

### library API of skill `boss-method` — modified

Client code: le Boss, et le test de `harness`.

Une ligne par motif, du numéro 1 au numéro 7 sans trou, que le test lit par expression régulière :

```
1. <libellé> — <exemple>
…
7. <libellé> — <exemple>
```

### library API of package `harness` — new

Client code: le test de la liste ; plus tard `hooks/atw-stop.mjs` et `state.mjs` (B6, B7).

```ts
type StopMotive = number   // 1..7

interface StopMotives {
  /** false for 0, 8, a non-integer, a text */
  isValid(motive: number): boolean
}
```

## Open Questions & Gaps

### Gaps

- Gap-STOPLIST-1: `SKILL.md` §Pipeline Overview porte déjà une liste d'arrêts (fin de demande, tests rouges, agent BLOCKED, contrôle de la phase 5, verrou entre batches) qui diffère des sept motifs : que devient-elle en ATW ?
- Proposition: en ATW, les sept motifs remplacent cette liste côté arrêt demandé à l'humain ; tests rouges et BLOCKED passent par la boucle Fixman puis le motif 7. La fin de la demande (`until`) et le verrou entre batches restent des fins de course, pas des motifs. Le mode rloq garde sa liste.
- Rationale: une seule liste d'arrêts par mode ; la fin de course n'est pas une question posée à Nicolas.
- Rloq: true
- Resolution: lgtm ; c'est des vieux trucs, fais à l'intuition

### Open Questions

- OQ-STOPLIST-2: Où vivent les constantes avant que `harness/` n'existe (créé par atw-state-file, B6) : dans `harness/` dès cette story, ou ailleurs ?
- Proposition: `harness/stop-motives.mjs`, premier fichier du package `harness` ; atw-state-file l'adopte.
- Rationale: le hook et `state.mjs` le liront, et `hooks/` ne garde que les points d'entrée (OQ-HARNESS-13).
- Rloq: true
- Resolution: lgtm

## Dependencies

- Dep 1: harness-baseline (B1) : la mesure peut corriger un exemple ou un libellé, jamais le nombre de motifs. Lot bloqué selon l'épique.
- Dep 2: OQ-HARNESS-6 et OQ-HARNESS-7 de l'épique, encore ouvertes : AC-STOPLIST-6 suit leurs Propositions.
- Dep 3: Gap-STOPLIST-1 ci-dessus, pour le texte exact du chemin ATW de `SKILL.md`.

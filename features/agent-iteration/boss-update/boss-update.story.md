---
lastUpdate: '2026-12-06'
feature: boss-update
infix: BOSSUPDATE
status: ACTIVE
reintegration: '2026-12-06'
---

# Story : Boss intègre seul les réponses de l'utilisateur avant chaque run

## Story

En tant que Nicolas, je veux taper seulement `boss <epic>` (ou `boss update <epic>`) pour que mes réponses aux Open Questions soient copiées, intégrées et commitées, afin de ne plus lancer à la main `rbc:bulkman resolve`, `rbc:storyman update`, `rbc:designman update` et `rbc:epicman update`.

## Contexte & objectif

Aujourd'hui une réponse écrite dans `<epic>.bulk.md` est ignorée par boss tant que l'utilisateur n'a pas lancé `rbc:bulkman resolve` ; boss ne lance jamais bulkman ni bulker. Les réponses écrites à la main dans les documents laissent l'arbre sale et bloquent `harness check clean`.

Cette story ajoute à boss une étape update, lancée avant chaque run : lancer boss vaut « j'ai fini de répondre ». Elle précède `boss-prepare` (nettoyage de l'arbre), qui en dépend.

Chaîne de `boss update <epic>` :

- `rbc bulker resolve <epic> --if-exists`, appelé directement (bulkman n'est qu'un wrapper : retrouver l'épique, résumer) ; bulk absent, sortie 0 et rien d'écrit ; aujourd'hui `resolve` sans bulk en crée un à partir des sources, c'est le défaut corrigé
- `rbc:storyman update <epic> with brainstorms` : réponses des stories et des brainstorms
- `rbc:designman update <story>` pour chaque design qui porte une Resolution remplie
- `rbc:epicman update <epic> : fold the resolved entries`
- commit `docs(<epic>): ...`, qui inclut tout document Compound modifié de la cible, même sans réponse ; une étape en échec : pas de commit, la cause est rapportée, les changements restent dans l'arbre

Sur une cible story : pas de bulker (le bulk et l'épique n'existent qu'au niveau de l'épique) ; `rbc:storyman update <story> with brainstorm`, `rbc:designman update <story>` si le design porte une Resolution remplie, puis le commit.

## Acceptance Criteria

- AC-BOSSUPDATE-1 : Given un bulk dont des Resolutions sont remplies, When `boss <epic>` démarre, en rloq, en atw ou en pmf (pmf : pour chaque épique choisie, avant ses stories), Then la chaîne update tourne avant tout autre travail : réponses copiées dans les stories, brainstorms, designs et l'épique, intégrées dans les stories (brainstorms compris), les designs concernés et l'épique, puis un commit `docs(<epic>): ...`.
- AC-BOSSUPDATE-2 : Given une épique sans bulk, When la chaîne update tourne, Then `bulker resolve --if-exists` sort 0 sans rien écrire ni créer de bulk, et le reste de la chaîne traite les réponses écrites directement dans les documents.
- AC-BOSSUPDATE-3 : Given des documents Compound de la cible modifiés et non commités (story, brainstorm, design, fix pour une cible story ; ceux de l'épique, bulk et épique compris, pour une cible épique), When boss démarre, Then `harness check clean` ne les refuse pas et le commit update les inclut tous, même celui qui ne contient aucune réponse ; tout autre chemin modifié reste refusé, et seul lui est nommé.
- AC-BOSSUPDATE-4 : Given `boss update <epic>` seul, When il tourne, Then seule la chaîne update et son commit s'exécutent, aucune story n'est lancée.
- AC-BOSSUPDATE-5 : Given un run rloq arrêté sur une question, When l'utilisateur répond dans le bulk puis relance la même requête, Then la réponse est comptée dès ce run, sans `rbc:bulkman resolve` lancé par l'utilisateur.
- AC-BOSSUPDATE-6 : Given le plugin, When on lit `agents/boss.md` et `skills/compound-routine/SKILL.md`, Then ils ne disent plus que boss ne lance ni bulkman ni bulker, qu'une réponse du bulk compte après le resolve de l'utilisateur, ni que bulkman est un agent que boss nomme sans lancer.
- AC-BOSSUPDATE-7 : Given les cas limites, When ils sont rejoués, Then rien à intégrer : aucun agent lancé, pas de commit, et un second run juste après ne change rien ; un bulk où seules certaines Resolutions sont remplies copie celles-ci et laisse les autres en attente ; une Resolution remplie à la fois dans le bulk et dans le document, avec deux textes, garde celle du document et abandonne l'entrée du bulk ; une entrée du bulk dont la question a disparu de sa source quitte le bulk sans rien copier ; un bulk illisible (sortie 3) arrête boss avec la cause, rien d'intégré ensuite ; une étape de la chaîne en échec : pas de commit, cause rapportée, changements laissés dans l'arbre ; en pmf sur plusieurs épiques, chacune a son update et son commit avant ses stories.

## Boundaries

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: the packages of the plugin. No loop.

  package `agents`  [modified: boss-update]
      │ CLI
      └───────────────→ package `go`  [modified: boss-update]
```

### CLI API of package `go` — modified

```
rbc bulker resolve <target> --if-exists [--json] [--dry-run]
  bulk absent : exit 0, nothing written, no bulk created
  bulk present : as today

rbc harness check clean [--target <path>[,<path>…]]
  story target : its story, brainstorm, design and fix documents : tolerated
  epic target : the story, brainstorm, design, fix, epic and bulk documents of the epic : tolerated
  no --target, or any other dirty path : refused as today
```

### Boss update — modified

`boss update <epic>` : the chain of §Context & goal, run by `agents/boss.md` before every run, rloq, atw and pmf included.

## Documentation updates

- change la section update et les règles retirées dans `agents/boss.md` (lignes sur bulkman et bulker, comptage de la réponse du bulk, liste des agents nommés sans lancer) — why : boss lance désormais la chaîne
- change la phrase sur boss et bulkman dans `skills/compound-routine/SKILL.md` — why : la règle est retirée
- change `go/internal/bulker/README.md` — why : option `--if-exists`
- change `agents/bulkman.md` si son option est citée — why : cohérence avec la commande
- change `skills/compound-routine/references/ubiquitous-language.md` §Workflow verbs : `resolve` dit « lancé par l'humain » — why : boss le lance
- change `skills/compound-routine/SKILL.md` : nxt dit à l'utilisateur d'intégrer ses réponses avant tout run de boss — why : boss intègre seul
- change `go/go.archi.md`, `go/cmd/rbc/rbc.archi.md`, `go/internal/harness/README.md` et `go/internal/harness/harness.archi.md` — why : `check clean --target`, `--if-exists`, boss appelle bulker

## Dependencies

- Aucune. `boss-prepare` dépend de cette story.

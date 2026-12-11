---
feature: boss-update
infix: BOSSUPDATE
status: DONE
statusDate: '2026-12-11'
commit: 'efe958a'
branch: epic/agent-iteration
reintegration: '2026-12-06'
---

# Story : Boss intègre seul les réponses de l'utilisateur avant chaque run

## Story

En tant que Nicolas, je veux taper seulement `boss <epic>` (ou `boss update <epic>`) pour que mes réponses aux Open Questions soient copiées, intégrées et commitées, afin de ne plus lancer à la main `rbc:bulkman resolve`, `rbc:storyman update`, `rbc:designman update` et `rbc:epicman update`.

## Contexte & objectif

Boss lance seul, avant chaque run, la chaîne update : `rbc bulker resolve <epic> --if-exists`, puis les intégrateurs storyman, designman et epicman pour chaque Resolution remplie, puis un commit `docs(<epic>): integrate answers`. `harness check clean --target` ne refuse plus les documents Compound de la cible. Elle précède `boss-prepare`, qui en dépend.

## Livré

### Exigences

- R-BOSSUPDATE-01: `bulker resolve --if-exists` with no bulk on disk exits 0, reads no source, writes nothing and creates no bulk.
- R-BOSSUPDATE-02: with a bulk on disk, `--if-exists` changes nothing: partial copy, source wins over the bulk (`answered-in-source`), entry gone from its source (`not-in-source`), exits 3 and 4, as today.
- R-BOSSUPDATE-03: `--if-exists` on a gathering is a usage error, exit 1; it combines with `--json` and `--dry-run`.
- R-BOSSUPDATE-21: `harness check clean --target` lists and fails only on paths outside the tolerated set of §Boundaries; without `--target` it behaves as today.
- R-BOSSUPDATE-22: a story target tolerates its story, brainstorm, design and the fix document of its owner; an epic target tolerates the epic, bulk, fix, story, brainstorm and design documents under its folder.
- R-BOSSUPDATE-23: an unmerged path is always refused.
- R-BOSSUPDATE-24: a target that is not a story file, an epic file or an epic folder is exit 5, one stderr line, nothing on stdout.
- R-BOSSUPDATE-41: every run of boss, rloq, atw and pmf, runs the update chain after `harness write` and before Pick and any other agent; pmf runs it once per run, on the picked epic, before step 1.
- R-BOSSUPDATE-42: Phase 1 step 2 runs `harness check clean --target` on the target paths, after Target; its exits keep today's messages.
- R-BOSSUPDATE-43: the chain runs the steps of §Boundaries in order and launches only the integrators whose documents carry a filled Resolution; a story target runs no bulker.
- R-BOSSUPDATE-44: the commit holds every Compound document of the target that differs from HEAD at the end of the chain, answer or not: a hand-edited document with no filled Resolution is committed with no agent launched; "nothing to integrate" means no filled Resolution and no such document. Before the commit: `harness check clean --target` again, exit 0 required; `harness check doc` on each story and design an agent wrote; staged by explicit path, deletion of the bulk included; `docs(<epic>): integrate answers`, `docs(<story>): integrate answers` for a story target.
- R-BOSSUPDATE-45: a step that fails (bulker exit other than 0, an agent BLOCKED or NEEDS_CONTEXT, `harness check doc` exit 1, `harness check clean` exit 1 before the commit) stops the run: no commit, no relaunch, changes left in the tree, the cause in the report.
- R-BOSSUPDATE-46: the update sorts and signs no entry; entries born in its folds wait for the phases of their story.
- R-BOSSUPDATE-47: in atw, the prompts of the update's storyman and designman carry `Mode: atw` on line 1; a `Concerns:` key they return is decided when its story advances, not in the update.
- R-BOSSUPDATE-48: pmf launches `rbc:storyman` and `rbc:designman` in its update only; the rest of pmf keeps epicman and tddman.
- R-BOSSUPDATE-49: `boss update <target>` runs Phase 1, Target, the chain and its commit, then reports; no `harness write`, no push, no story phase, in any mode.
- R-BOSSUPDATE-50: a bulk answer of a story target is counted by the next run on its epic; the story target never copies it.
- R-BOSSUPDATE-61: `agents/boss.md` drops the sentence that boss never runs bulkman nor bulker, the sentence that a bulk answer counts after the user's resolve, and `rbc:bulkman` from the agents boss names without launching; §Input gains `boss update`.
- R-BOSSUPDATE-62: `skills/compound-routine/SKILL.md` drops the sentence that boss never runs bulkman and says boss resolves the bulk at the start of every run.

### Acceptance Criteria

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

## Décisions

- 2026-12-06 — soumise après implémentation (commit b223d21) et validation. Why: checkbot vert, 7 AC sur 7.
- 2026-12-06 — les fichiers `*.archi.md` ne sont pas mis à jour. Why: aucun agent ne les maintient ; `go/go.archi.md` reste à revoir (bulker appelé par boss, `--target`).

## Documentation updates

- changed `go/internal/bulker/README.md` : option `--if-exists`
- changed `go/internal/harness/README.md` : `check clean --target`
- changed `skills/compound-routine/references/ubiquitous-language.md` : `resolve` lancé par l'humain ou par boss
- changed `agents/boss.md` et `skills/compound-routine/SKILL.md` : chaîne update, règles retirées (livré avec le commit b223d21)
- `agents/bulkman.md` : inchangé, l'option n'y est pas citée
- abandonné `go/go.archi.md`, `go/cmd/rbc/rbc.archi.md`, `go/internal/harness/harness.archi.md` : fichiers .archi obsolètes, remplacés par LikeC4

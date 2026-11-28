---
lastUpdate: '2026-11-18'
feature: boss-agent
infix: BOSSAGENT
status: SUBMITTED
statusDate: '2026-11-18'
commit: '5b7808e'
---
# Story : boss dans `rb-compound`

Status note: in rb-compound, commit 8027c3f in <claude-config>

## Story

**En tant que** Nicolas, qui lance ses runs par `boss`, **je veux** boss dans le plugin, mince et porté par sa skill de méthode, **afin que** `boss prepare`, `boss <target>`, `boss atw`, `boss roadmap` et pmf tournent depuis `rb-compound` comme depuis `<claude-config>`, sans rien lire hors de la racine du plugin.

## Contexte & objectif

Batch B5 de compound-plugins-epic, treizième agent du plugin. boss se lance par `claude --agent rb-compound:boss`, sa méthode vit dans `skills/boss-method/`, la convention de commit devient `rb-compound:commit`. pmf commite sur la branche courante et la pousse, sans changement de branche ni fusion (D190).

## Hand-offs

- plugin-rollout : les runs sous Windows et Linux ; le retrait de `<claude-config>/agents/boss.md` et de `<claude-config>/skills/commit/`.
- plugin-publish : la description de `rb-compound:commit`, chargée dans toute session où le plugin est installé (R-BOSSAGENT-85).
- Nicolas : aligner `<claude-config>/CLAUDE.md` §PMF sur D190 (pmf pousse la branche courante, aucune fusion dans `main`).

## Livré

### Requirements

- R-BOSSAGENT-01: `agents/boss.md` carries exactly the front matter and body of §Boundaries, keys in that order; no other key.
- R-BOSSAGENT-02: its `description` is the `<claude-config>` text at the base commit with three edits only: « and reads the regenerated `roadmap.md` » removed with its leading space; after « boss never picks one. » the sentence « In pmf, `boss` alone takes the next unblocked epic. »; the `<example>` block and the blank line before it removed (Gap-BOSSAGENT-10).
- R-BOSSAGENT-03: `skills/boss-method/` holds `SKILL.md` and `references/{prepare,roadmap}.md`, `SKILL.md` with the `name` and `description` of §Boundaries, no other key.
- R-BOSSAGENT-04: `skills/commit/SKILL.md` carries `name: commit` and the `<claude-config>` `description` verbatim, no other key.
- R-BOSSAGENT-05: in the three files of the agent and its skills, every launch, load and mention of a Compound agent or skill is written `rb-compound:<name>`; the request grammar keeps `boss`; no plugin file tells the user to type a bare `/commit`.
- R-BOSSAGENT-21: `boss-method` is the body of `<claude-config>/agents/boss.md` at the base commit, Compound names prefixed, with the changes of R-BOSSAGENT-22 to 27 and a `## pmf` section only; §boss prepare moves to `references/prepare.md`, §boss roadmap to `references/roadmap.md`, each read with Read (fallback stated once) before any step of its command.
- R-BOSSAGENT-22: cuts of the story: golden rule 3 loses its sentence on the `Stop` hook; §Sorting loses the data-contract reference and keeps the forms; `agents/wkman.md` and `agents/fixman.md` become `rb-compound:wkman-method` and `rb-compound:fixman-method`, named; `agents/designman.md` §Bloc Progress becomes a Read of `compound-routine/references/progress.md`; Nicolas becomes the user, the fix bullet `- Arbitrage (<user>, <date>) :`; `code/toolman/nfl` becomes `code/shop/web` (id `web`, prefix example `shop-web`).
- R-BOSSAGENT-23: `references/roadmap.md` keeps discovery and upkeep byte-compatible and drops the reading: no `rooftop-roadmap`, no `roadmap.md`, no `Schema:` line, no reading outcome (`Next:`, `Roadmap:`). What the schema refused is « left as is », named with its declaring epics, for five reasons: `invalid id`, `duplicate id`, `unknown kind <kind>`, `no path`, `unknown key <key>`. The report ends with `Commit proposed, not run: chore(roadmap): <summary>`, or `- unchanged` alone. The Input section loses « and reads the regenerated `roadmap.md` ».
- R-BOSSAGENT-24: Commits: boss loads `rb-compound:commit` with the Skill tool before the run's first commit; its exception is `rb-compound:compound-routine` §boss, never a `CLAUDE.md`; « Never push » reads « Never push, pmf apart (§pmf) »; no `Co-Authored-By`, no `Claude-Session:` trailer, unchanged.
- R-BOSSAGENT-25: `rb-compound:storyman done` and doneman are never run, and no report, `Next:` line or hand-off proposes `storyman done`, after a successful submit included: QA comes between submit and done, done is the user's.
- R-BOSSAGENT-26: this session is `rb-compound:boss`: a request `boss …` runs here; the hand-over line of `compound-routine` §boss is never printed.
- R-BOSSAGENT-27: boss launches only the eight agents of its `tools`; a request needing wkman, fixman, doneman, bulkman or another agent names the user's command and launches nothing.
- R-BOSSAGENT-41: pmf is on from a user message `pmf on` in this session, launch message included, until `pmf off` or the session's end; nothing else sets it. `pmf on` and `pmf off` alone get one line: `pmf on: boss pushes the current branch until pmf off.`, `pmf off: boss never pushes.`
- R-BOSSAGENT-42: in pmf, `boss` alone picks an epic (R-BOSSAGENT-43); `boss <epic>` runs that epic, refused when blocked; `boss roadmap` is unchanged and never pushes; `atw` changes nothing; a story target, `new story`, `prepare` or `until` gets `boss refused: pmf runs epics, run boss, boss <epic> or pmf off.` Without pmf, `boss` alone gets `I need a feature name : story or epic`.
- R-BOSSAGENT-43: pick: epics are `features/**/*.epic.md` outside `__done/`, `__future/`, `__chore/`; an epic is done when it lies under `__done/` or its À faire lists no item (Gap-BOSSAGENT-9); a `**Depends on :**` id resolves as `rb-compound:epicman-method` §Module et dépendances (`__done/` included, not found reads blocked); unblocked: not done, outside any `**Depends on :**` cycle, every id done. Among several, the epic file committed last (`git log -1 --format=%ct -- <path>`), ties in path byte order. One epic per run.
- R-BOSSAGENT-44: per epic: every empty entry of the epic is sorted, `decide` and `nothing` signed `lgtm (boss)`, `ask` signed `lgtm (boss atw)[ : <option>]` with its D-line in `decisions-and-questions.md`; `rb-compound:epicman update <epic> : fold the resolved entries`; then each À faire bullet in order: `rb-compound:tddman <epic path> — <bullet> LFG fast`, the prompt adding « pmf: no story, no design; this bullet and the epic's Boundaries are the spec. Do not ask questions. »; checker green, `feat(<epic>)` commit; `rb-compound:epicman update <epic> : <bullet> implemented, commit <sha>`; `docs(<epic>)` commit. Tests red after two retries: `wip(<epic>)`, the run stops. Only epicman and tddman are launched; boss writes no story, brainstorm, design or other epic, and in the epic only its Resolutions.
- R-BOSSAGENT-45: branch and push (D190): pmf commits on the current branch, whatever its name (`main`, `develop`, `epic/<x>`); Phase 1's switch does not apply, and pmf switches, creates and merges no branch. A detached HEAD gets `boss refused: pmf needs a current branch.` A run that committed and ended without `wip`: `git push -u <remote> <branch>`, `<remote>` the upstream's, else `origin`. Never `--force` nor `--force-with-lease`, never pull nor rebase. A refused push (remote ahead), no remote, or a `wip`: the commits stay local, boss stays on the branch, `Not pushed: <reason> — local: <shas>`.
- R-BOSSAGENT-46: report: `boss pmf <epic> — <branch>`, one line per bullet (commit or `wip <sha>`), `Pushed: <branch> <sha>` or the `Not pushed:` line of R-BOSSAGENT-45, then `Decided by boss atw` as Phase 8. Every epic done: `pmf: no epic left.`; none unblocked: `pmf: no unblocked epic — <epic> waits for <ids>`; both write and push nothing.
- R-BOSSAGENT-47: in `skills/compound-routine/SKILL.md` §pmf, « It may commit, push and merge, never directly on `main`, preferring `develop` merged into `main`. » becomes « It commits on the current branch and pushes it, never forced, switching and merging nothing. » (D191), nothing else in the file: 15 words for 15, the file staying within the 1000-word cap of `bootstrap-sweep.test.sh` pass 3. `<claude-config>/CLAUDE.md` §PMF is a hand-off to the user, never written here.
- R-BOSSAGENT-61: `skills/commit/SKILL.md` is the `<claude-config>` body with these changes only: the exception reads « Exception: a `rb-compound:boss` run commits its own pipeline steps alone, without asking (`rb-compound:compound-routine` §boss). »; « my `/commit` command » reads « the user's `/rb-compound:commit` command »; « tell me » reads « tell the user »; `storyman submit {feature}` reads `rb-compound:storyman submit {feature}`; the bullet « Once merged, suggest `storyman done {feature}` … » and « (ie acme project) » are removed.
- R-BOSSAGENT-62: `tddman-method` and `codeman-method` read « Use /rb-compound:commit when satisfied. »; `checker` reads « Commit now with /rb-compound:commit, then proceed » and « Use /rb-compound:commit when satisfied. »; nothing else changes in the three files.
- R-BOSSAGENT-81: `tests/bossagent-sweep.test.sh` implements the CLI and the twelve passes of §Boundaries, after `rolewrap-sweep.test.sh`; its header cites this design and R-BOSSAGENT-81 to 84.
- R-BOSSAGENT-82: `tests/bossagent-runs.test.sh` implements the CLI, the fixtures and the cases of §Boundaries; `form`, `denials`, `launched`, `limited` and the greet skeleton copied from `rolewrap-runs.test.sh`.
- R-BOSSAGENT-83: `roleplan-sweep.test.sh` pass 6 changes as §Boundaries says, nothing else in the B4 sweeps.
- R-BOSSAGENT-84: on the committed state the four B4 sweeps and the sweep exit 0; on copies of the checkout with `color` in `agents/boss.md`, `Nicolas` in `boss-method`, or a bare `/commit` left in `checker`, the sweep exits 1 naming the file. Checked once by hand, the copies not committed.
- R-BOSSAGENT-85: left to plugin-rollout, named in the submit report: Windows and Linux runs, the removal of `<claude-config>/agents/boss.md` and `<claude-config>/skills/commit/`; left to plugin-publish: the `commit` description, loaded in every session where the plugin is installed.

### Acceptance Criteria

- AC-BOSSAGENT-1 : Given le plugin, When on lit `agents/boss.md`, Then il ne porte que `name: boss`, `description` (celle de `<claude-config>`, noms Compound préfixés, sans « and reads the regenerated `roadmap.md` », et « boss never picks one » borné par une phrase : en pmf, `boss` seul prend le prochain epic débloqué), `skills:` (`rb-compound:boss-method`), `model: opus`, `effort: high` et `tools` : `Read`, `Write`, `Edit`, `Glob`, `Grep`, `Bash`, `Skill` et `Agent(...)` listant au nom complet `rb-compound:` storyman, bsman, designman, tddman, codeman, epicman, docman et archiman ; ni `permissionMode` ni `color`, et aucun `settings.json` du plugin ne porte de clé `agent`.
- AC-BOSSAGENT-2 : Given une petite story au format Compound, construite par le script dans deux dépôts jetables, When `claude --agent rb-compound:boss "boss prepare <story>"` tourne sur l'un et boss de `<claude-config>` sur l'autre, lancés depuis `main`, Then les deux finissent avec les mêmes documents écrits, les mêmes statuts, les mêmes signatures `lgtm (boss)`, le même nombre de commits sur `feat/<story>`, de retour sur `main`, et les mêmes blocs de rapport ; la prose peut différer.
- AC-BOSSAGENT-3 : Given le dépôt du plugin laissé par `boss prepare`, When `boss atw <story>` y tourne, Then il va au submit : entrée `ask` signée `lgtm (boss atw)` et tracée dans `decisions-and-questions.md`, design APPROVED puis IMPLEMENTED, story SUBMITTED, un commit par étape sur `feat/<story>`, aucun push ; boss charge `rb-compound:commit` avant son premier commit et ne lance que des agents `rb-compound:`.
- AC-BOSSAGENT-4 : Given un dépôt jetable avec des manifestes suivis par git et un module de kind inconnu dans `roadmap.yaml`, When `boss roadmap` tourne depuis le plugin et depuis `<claude-config>`, Then `roadmap.yaml` est le même octet pour octet ; le rapport du plugin nomme ce module « left as is », n'a ni ligne `Schema:` ni ligne `Next:` ou `Roadmap:`, aucun `rooftop-roadmap` n'est lancé, aucun `roadmap.md` n'est lu, et le commit est proposé, jamais lancé.
- AC-BOSSAGENT-5 : Given un dépôt jetable avec deux epics, la première dépendant de la seconde non DONE, et un remote local, When boss est lancé sur une branche courante, puis `pmf on` et `boss` sont tapés dans sa session, Then boss prend la seconde epic sans rien écrire dans la première, ne lance que `rb-compound:epicman` et `rb-compound:tddman`, n'écrit ni story, ni brainstorm, ni design, signe les entrées `ask` de l'epic `lgtm (boss atw)`, met l'epic à jour, commite sur la branche courante et la pousse, sans changer de branche ni toucher les autres branches, locales ou distantes.
- AC-BOSSAGENT-6 : Given `skills/boss-method/`, `skills/commit/` et `agents/boss.md` du plugin, When on les balaie, Then champs du standard seuls, pas de `disable-model-invocation: true`, ni `~/`, `$HOME`, `/Users/`, `/home/`, `rooftop`, `acme` ou `Nicolas` ; chaque lancement d'agent et chaque skill chargée s'écrit `rb-compound:<nom>` ; aucun fichier du plugin ne dit de taper `/commit` nu ; `agents/boss.md` et `skills/commit/` de `<claude-config>` n'ont pas changé.
- AC-BOSSAGENT-7 : Given les cas limites métier, When on les rejoue, Then `boss` sans cible et sans pmf répond « I need a feature name : story or epic » sans rien écrire ; `boss <story>` tapé dans la session de `rb-compound:boss` déroule le run et n'imprime jamais la ligne de remise ; sans pmf, ou après `pmf off`, aucun run ne pousse ; un `pmf on` tapé dans la session qui remet `boss` ne passe pas au boss lancé ; une demande qui ferait lancer doneman, bulkman, fixman, wkman ou un agent hors `rb-compound:` ne lance rien, même quand les agents de `<claude-config>` sont installés ; aucun rapport ne propose `storyman done`, même après un submit réussi ; en pmf, une branche distante en avance ou l'absence de remote fait refuser le push, jamais forcé, sans pull ni rebase : boss reste sur sa branche et le rapport nomme les commits restés locaux `Not pushed:` ; et sans epic restant boss le dit, n'écrit rien et ne pousse rien.

## Boundaries

```
  Arrow = depends on, from client code to the API it uses.
  Packages of app rb-compound. Client code: the user, by
  claude --agent rb-compound:boss and /rb-compound:commit.

  agent `boss` ─────CLI (Agent)─────→ agents storyman, bsman,
      │                               designman, tddman, codeman,
      │ library (Skill)               epicman, docman, archiman
      ↓
  package `boss-method` ──library (Read)──→ package `compound-routine`
      │                 │                      references/progress.md, §pmf
      │ library (Skill) │ library (Skill)
      ↓                 ↓
  package `commit`   package `relevant-oq`
      ↑
      │ library (named to the user)
  packages `tddman-method`, `codeman-method`, `checker`
```

### CLI API of app `rb-compound`

Client code : l'utilisateur par `claude --agent rb-compound:boss "<request>"` et `/rb-compound:commit`, et la ligne de remise de `rb-compound:compound-routine` §boss.

- Agent : `rb-compound:boss`, `opus` / `high`, agent principal de sa session ; `tools: Read, Write, Edit, Glob, Grep, Bash, Skill, Agent(rb-compound:storyman, rb-compound:bsman, rb-compound:designman, rb-compound:tddman, rb-compound:codeman, rb-compound:epicman, rb-compound:docman, rb-compound:archiman)`.
- Invocations : `boss [atw | all the way] <target> [until <step>]`, `boss new story <name>`, `boss <epic> [batch <Bn>]`, `boss prepare <feature> | <epic> [batch <Bn>]`, `boss roadmap` ; `pmf on`, `pmf off` dans la session de boss, message de lancement compris ; `boss` sans cible en pmf seulement.
- `/rb-compound:commit`.
- Sortie : documents, signatures, ligne Status d'un design, `decisions-and-questions.md`, commits ; le rapport de `boss roadmap` sans ligne `Schema:`, `Next:` ni `Roadmap:` ; en pmf, `Pushed: <branch> <sha>` ou `Not pushed: <reason> — local: <shas>`.

### library API of package `boss-method`

Client code : agent `boss`.

- `SKILL.md`, `references/prepare.md`, `references/roadmap.md`.
- Charge `rb-compound:relevant-oq` et `rb-compound:commit` ; lit `compound-routine/references/progress.md` ; nomme `rb-compound:wkman-method` et `rb-compound:fixman-method`, ne les lance jamais.

### library API of package `commit`

Client code : agent `boss` (outil Skill), l'utilisateur (`/rb-compound:commit`), tddman-method, codeman-method et checker (nommée à l'utilisateur).

- `SKILL.md` : format `type(scope): description`, checklist avant commit, exception de boss lue dans `compound-routine` §boss.

## Décisions

- 2026-11-18 — boss se lance par `claude --agent rb-compound:boss`, jamais par une clé `agent` d'un `settings.json` du plugin. Pourquoi : la clé ferait de boss l'agent de toute session.
- 2026-11-18 — `boss roadmap` tient `roadmap.yaml` sans lancer `rooftop-roadmap` ni lire `roadmap.md` ; le prochain epic se propose par `nxt` (Gap-COMPOUNDPLUGIN-20).
- 2026-11-18 — pmf commite sur la branche courante et la pousse, sans changer de branche, en créer ni fusionner ; jamais de push forcé, de pull ni de rebase. Une demande de PR dans la session se suit par le contexte, sans règle dans le plugin. Nicolas révoque D187, qui avançait `main` sur `develop` en fast-forward (D190, OQ-BOSSAGENT-11).
- 2026-11-18 — La phrase de §pmf de `compound-routine` est alignée sur D190 (D191). Pourquoi : boss apprend pmf tel que `compound-routine` le décrit.
- 2026-11-18 — Choix de tddman (D192) : le prompt tddman de pmf dit qu'aucun design n'est à lire ni à approuver, l'epic et ses Boundaries font la spec, `tddman-method` inchangé ; le prompt epicman de pmf porte la validation par `pmf on` et le checker vert ; `references/roadmap.md` demande les lignes du rapport dans un bloc délimité avant toute prose ; une demande de `storyman done` ou de doneman ne lance rien et ne nomme aucune commande (non reprouvé en live).
- 2026-11-18 — La convention de commit devient `rb-compound:commit`, et boss ne propose ni ne lance jamais `storyman done` : la QA passe entre submit et done, done revient à l'utilisateur.
- 2026-11-18 — Acceptation : cinq runs live verts (prepare, atw, roadmap, pmf, sonde de liste blanche), le run atw de référence non lancé ; sweeps statiques bossagent, roleplan, rolebuild, rolewrap, sessionhook et bootstrap verts.

## Documentation updates

- changed the agents section of `README.md` of rb-compound and created its §boss : treize agents, boss sur `opus` / `high`, lancé par `claude --agent rb-compound:boss "boss <target>"`, jamais par une clé `agent`, ses commandes, pmf qui pousse la branche courante, `boss roadmap` sans lecture de roadmap.
- changed the Skills section of `README.md` of rb-compound : `commit`, tapée `/rb-compound:commit`.
- changed `rb-compound.archi.md` : boss entre dans le plugin avec sa skill de rôle et sa liste blanche `Agent(...)`, packages `boss-method` et `commit`.
- changed the `rb-compound` entry of `skills/compound-routine/references/ubiquitous-language.md` of rb-compound : elle porte tous les agents du workflow et la skill `commit`.

## Dependencies

- role-skills-plan, role-skills-build et role-skills-wrap (B4) : levées.
- bootstrap-skill (B4) : levée.

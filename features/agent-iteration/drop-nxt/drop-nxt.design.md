---
lastUpdate: '2026-12-06'
feature: drop-nxt
infix: DROPNXT
status: APPROVED
statusDate: '2026-12-06'
sources: '[story](drop-nxt.story.md), [brainstorm](drop-nxt.brainstorm.md), [epic](../agent-iteration.epic.md)'
---

# Design: Take `nxt` out of the plugin

Status note: validated by boss atw

## Goal

Remove the word `nxt` from the live plugin: the `## nxt` section, the Words entry and the load signals of `compound-routine`, the third step and the last output of `/rbc:start`, one sentence of `designman`, one example name of `boss`, and the README and archi lines that describe them. `/rbc:start` ends on the project's purpose and the absent files. Prose only, no Go change. Why: [story](drop-nxt.story.md).

## Boundaries

```
  Arrow = loads or reads, from client code to the API it uses.
  Zoom: the packages of app rbc. No loop.

  package `start` [modified] ──library──→ package `compound-routine` [modified]
                                                ↑                  ↑
  package `agents` [modified] ──library─────────┘                  │
  package `hooks` ──injects the body at SessionStart───────────────┘
```

Package `hooks` is unchanged: it injects whatever body `SKILL.md` holds. `README.md` and `rb-compound.archi.md` sit at the root of app `rbc`, outside any package.

### library API of package `compound-routine` in app `rbc` — modified

A skill's API is its `description` (what triggers a load) and the text it loads.

Types:

```ts
type Word = 'oq' | 'rloq' | 'atw' | 'wk' | 'lgtm' | 'pmf';           // `nxt` leaves; the others unchanged, text and order
type LoadSignal = 'boss' | 'pmf on' | 'pmf off' | 'wk' | AgentName | '/start' | CompoundDocument;   // `nxt` leaves
type Section = 'Routine' | 'Agents' | 'boss' | 'pmf' | 'Frontmatter' | 'Words' | 'Files';          // `nxt` leaves, order kept
```

Interfaces:

```ts
interface CompoundRoutine {
  /** scope list: epic, story, brainstorm, design, code, submit, done, fix cycle, pmf mode, boss commits,
      the routine words and the Compound glossary. Signals: LoadSignal only.
      "Not loaded by `lgtm`, `oq`, `rloq` or `atw` alone ..." unchanged: `nxt` is not added to it */
  description(): string;
  /** the injected body: Section in that order, no section names or reads `nxt` */
  body(): string;
}
```

Client code, the hook of module `go` at `SessionStart` (unchanged):

```ts
const skill = read('skills/compound-routine/SKILL.md');
print(header + bodyOf(skill));   // shorter by the `## nxt` section, under the 10000-character cap
```

### CLI API of package `start` in app `rbc` — modified

Client code: the user, in a main session.

```
/rbc:start                no argument
  reads    README.md, ubiquitous-language.md at the root of the working directory, one Read per file
           no *.archi.md (root.archi.md included), nothing in features/, nothing outside the project and the plugin
  loads    rbc:compound-routine once, only when the context lacks the header line of package hooks
  stdout   1. the project's purpose, at most 3 lines, drawn from the files read; none when both are absent
           2. one line `<file>: absent` per missing file
           nothing else: no option, no state of features/
  writes   nothing; a missing file is not created
```

```
> /rbc:start
Compound is the documentation-first workflow of Robusta Build, shipped as the Claude Code plugin rbc.
ubiquitous-language.md: absent
```

### library API of package `agents` in app `rbc` — modified

An agent's API is its name, its `tools` line, its prompt and its final message. Names, tools and final messages are unchanged; two prompts change.

```ts
interface DesignMan {
  /** §Status ownership: "A single author because the token attests a single bar, the committed code and the
      delivered documentation: `rbc:docman` first, the flip afterwards." The sentence on who reads the token leaves. */
  write(story: string): string;
}

interface Boss {
  /** §boss prepare, report example: `billing: blocked by tax-rates, invoices (not found)`; the story name `drop-nxt` leaves */
  prepare(target: string): string;
}
```

## Technical Constraints

- `go/internal/hook/hook.go` injects the body of `SKILL.md` with a cap of 10000 characters; the change only shrinks it.
- `go run ./cmd/build check` compares `go/bin/` with the Go sources and excludes `.md` files; no Go source changes, so it stays green.
- The `description` of `SKILL.md` is a YAML folded scalar (`>-`) and that of `commands/start.md` a plain scalar: both stay valid YAML after the cut.

## Requirements

Package `compound-routine`:

- R-DROPNXT-01: `skills/compound-routine/SKILL.md` loses its `## nxt` section whole; no other section moves or changes.
- R-DROPNXT-02: the Words lose the `nxt` entry; the entries `oq`, `rloq`, `atw`, `wk`, `lgtm`, `pmf` stay byte for byte, in their order.
- R-DROPNXT-03: the `description` cites `nxt` neither in its scope list nor among the words that trigger a load; the rest of it stays as written.

Package `start`:

- R-DROPNXT-21: `commands/start.md` has the description `Load the purpose of this project and the Compound routine.`; its header comment names no `nxt` and adds `Design: drop-nxt` with the requirements R-DROPNXT-21 to R-DROPNXT-23.
- R-DROPNXT-22: step 3 leaves; step 1 keeps its two reads and its `No *.archi.md`, and adds that nothing in `features/` is read.
- R-DROPNXT-23: the printed list holds the purpose and the `<file>: absent` lines only; no option, no `nxt` output.

Package `agents`:

- R-DROPNXT-41: `agents/designman.md` §Status ownership keeps the sentence on the single author and drops the one that names `nxt`.
- R-DROPNXT-42: `agents/boss.md`, report example of `boss prepare`: `drop-nxt` becomes `tax-rates`, a name no story of the plugin carries.

Root of app `rbc`:

- R-DROPNXT-61: `README.md` §Skills, bullet compound-routine: `nxt` leaves the content, the list of words and the list of explicit calls; §Command describes `/rbc:start` as per the CLI block above.
- R-DROPNXT-62: `rb-compound.archi.md`: package `compound-routine` (line 21) and the skill bullet (line 109) drop `nxt`, the sub-bullet of line 110 leaves, the `/rbc:start` bullet (line 131) matches the CLI block above, without `root.archi.md`; `**Last updated:**` set to the delivery date.

Scope:

- R-DROPNXT-81: unchanged: `go/` (its `testdata/` included), `hooks/`, `skills/compound-routine/references/` (no occurrence of `nxt`), the documents of `features/`, the user's local copy.
- R-DROPNXT-82: `grep -rnw nxt agents skills commands hooks go README.md rb-compound.archi.md --exclude-dir=testdata`, from the project root, prints nothing.
- R-DROPNXT-83: the implementation edits every file of R-DROPNXT-01 to R-DROPNXT-62, `README.md` and `rb-compound.archi.md` included, so AC-DROPNXT-1 and AC-DROPNXT-3 pass before submit; at submit, docman finds those bullets of the story's Documentation updates already done and checks them.

## Acceptance Criteria

- AC-DROPNXT-1 : Given le plugin vivant, When on cherche le mot `nxt` dans `agents/`, `skills/`, `commands/`, `hooks/`, `go/` hors `testdata`, `README.md` et `rb-compound.archi.md`, Then rien ne reste, l'exemple de `agents/boss.md` compris.
- AC-DROPNXT-2 : Given `/rbc:start`, When il tourne, Then il lit `README.md` et `ubiquitous-language.md`, charge `rbc:compound-routine` si le hook ne l'a pas injectée, et affiche le but du projet en 3 lignes au plus et une ligne `<file>: absent` par fichier manquant ; il ne lit pas `features/`, n'affiche aucune option et ne crée aucun fichier ; il ne lit plus `root.archi.md`, et l'archi décrit cette commande.
- AC-DROPNXT-3 : Given la skill `rbc:compound-routine`, When on lit ses Words, Then `oq`, `rloq`, `atw`, `wk` et les autres restent inchangés, et la description ne cite plus `nxt` comme signal d'appel.
- AC-DROPNXT-4 : Given les cas limites, When ils sont rejoués, Then la phrase de `designman` sur le jeton de l'auteur unique se lit sans `nxt` et garde sa règle (`rbc:docman` d'abord, le basculement ensuite) ; un utilisateur qui tape `nxt` ne déclenche aucune réaction du plugin ni le chargement de `rbc:compound-routine` pour ce seul mot ; un projet sans `README.md` ni `ubiquitous-language.md` obtient deux lignes `<file>: absent`, aucun but et aucun fichier créé ; un document de `features/` encore en cours qui cite `nxt` est hors des chemins cherchés et reste tel quel ; les fixtures `testdata/`, les documents livrés de `features/` et la copie locale de l'utilisateur ne changent pas ; `go run ./cmd/build check` reste vert.

Edge cases to test:

- A user types `nxt` alone: neither the description nor the injected body gives it a meaning, so the plugin does not react.
- A project with neither `README.md` nor `ubiquitous-language.md`: two `<file>: absent` lines, no purpose, no file created.
- A project with only `README.md`: the purpose, then `ubiquitous-language.md: absent`.
- The archi bullet of `/rbc:start` and `commands/start.md` name the same reads and the same output.
- A story of `features/` still in progress that cites `nxt` (this one included) stays as it is.

## Open Questions & Gaps

- OQ-DROPNXT-1: reviewbot holds an objection on commands/start.md:12 (the header line `Design: drop-nxt` matches the search of R-DROPNXT-82): keep the code as written or change it as asked?
- Proposition: keep the code: R-DROPNXT-21 imposes the line `Design: drop-nxt`; the clash with R-DROPNXT-82 is a design matter, designman exempts the slug from the search or changes R-DROPNXT-21.
- Rationale: reviewbot: `grep -w` matches `nxt` inside `drop-nxt`, so AC-DROPNXT-1 is not met; tddman: the design asks for both the line and an empty search, and every form of the design name contains `drop-nxt`.
- Rloq: true
- Resolution: lgtm (boss atw) : change the code, the header of commands/start.md drops `Design: drop-nxt` and keeps the R-DROPNXT-21 to 23 Requirements line

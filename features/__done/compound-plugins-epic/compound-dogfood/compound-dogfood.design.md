---
lastUpdate: '2026-11-23'
feature: compound-dogfood
infix: COMPOUNDDOGFOOD
status: IMPLEMENTED
statusDate: '2026-11-23'
commit: 'f2bf092'
sources: '[story](compound-dogfood.story.md), [brainstorm](compound-dogfood.brainstorm.md), [epic](../compound-plugins.epic.md)'
---
# Design: Compound developed in its own repository


## Goal

A one-shot migration run by an implementation agent: the moved features go from `~/.claude/features/` to `features/` of the rb-compound checkout, their paths are rewritten, their sweeps stop reading the private repo, the copy is scanned (paths, links, names, secrets) and its sweeps run, then the features leave `~/.claude`. No script stays behind: this document is the procedure. Why: [story](compound-dogfood.story.md).

Words of this document:

- private repo: `~/.claude`, the git repository the features leave.
- checkout: the rb-compound clone, `<checkout>` in the sweeps.
- moved set: the « Part » list of the story.
- static sweep: one of the 14 `*-sweep.test.sh` run without `--live`. Runs script: one of the 5 `*-runs.test.sh`, real model calls.
- scratch dir: the session scratch directory; nothing in it is committed.

## Boundaries

One API changes: the CLI of the 19 sweeps. The migration has no client code.

### CLI API of the sweeps in `features/compound-plugins-epic/*/tests` — modified

Client code: Nicolas, `boss`, and the sweeps that chain other sweeps (agentsenglish pass 7, bossagent pass 1, licensekey pass 7, plugin-publish pass 7, pluginrollout pass 8, rolebuild pass 1, rolewrap pass 1, sessionhook pass 7). A chaining pass judges a sweep by its exit code and filters its lines on the prefixes `== pass`, `SKIP `, `FAIL: `.

Invocation, unchanged:

```
bash <sweep>.test.sh <checkout> [--live]
bash pluginrollout-sweep.test.sh <checkout> <rb-business-rules> [--live]
bash rulesplugin-sweep.test.sh <rb-business-rules>
bash br-sweep.test.sh                      # no argument, same for inventory-sweep
bash <name>-runs.test.sh <checkout> [<case>…]   # rulesplugin-runs: <rb-business-rules>
```

Stdout: the format the sweeps already print, unchanged:

```
== pass <n>: <title>      opens each pass; `== case <id>: <title>` in a runs script
<path>: <failure>         zero or more; one makes the pass FAIL
SKIP pass <n>: <reason>   the pass is SKIP; `SKIP <case>: <reason>` in a runs script
OK: <subject>             last line, exit 0
FAIL: <n> failure(s)      last line, exit 1
SKIP <sweep>: <reason>    sole line of a sweep with no pass left, exit 0
```

- Verdict of a pass, read from its lines: FAIL with one failure line or more, else SKIP with a SKIP line, else PASS.
- Exit codes, unchanged: 0 when every pass is PASS or SKIP, 1 when one is FAIL, 2 when the sweep cannot run (argument, tool, API or usage limit).
- SKIP reasons, two texts: `reads the private repo the features left (compound-dogfood)`, and for the E1 cases of the runs scripts `guards reads under its repo root, now the checkout itself (compound-dogfood)`.

Rules:

- A SKIP pass keeps its header and prints one SKIP line. Its body, and the setup only it used (`BASE`, `REMOVAL`, `REF`, hash constants of the private repo), are deleted, never rebuilt from the copy.
- No pass of a moved sweep reads `$ROOT` outside `features/`, nor a commit of the private repo.
- Commit hashes of the checkout stay (`PLUGIN_BASE`, `SKELETON_COMMIT`, `EN_BASE`, `LK_BASE`, `PP_BASE`): they resolve in the checkout.
- Nothing is dropped: a SKIP pass still prints what AC-COMPOUNDDOGFOOD-5 asks.

Verdict per sweep, recounted from the files. Keep means unchanged, SKIP per the rules above.

- agentsenglish-sweep: 1–4, 6, 7, 8 (live) keep. 5 SKIP: pins its epic fixture at a commit of the private repo.
- bootstrap-sweep: 1–6, 10, 11–15 (live) keep; the live fixture archives `features/compound-plugins-epic` at the HEAD of the sweep's repo, the checkout. 7 SKIP (glossary of the private repo), 8 SKIP (`agents/designman.md` of the private repo), 9 SKIP (history of the private repo).
- bossagent-sweep: 1, 2, 6, 8, 10, 12 keep. 5 keep, its client-name literal replaced by `acme` (R-COMPOUNDDOGFOOD-24). 3, 4, 7, 9, 11 SKIP: base commit or files of the private repo.
- br-sweep: its 3 passes grep the private repo's tree. No pass left: one SKIP line.
- inventory-sweep: its 8 passes read the private repo at the inventory's commit. No pass left: one SKIP line.
- licensekey-sweep: 1–7 keep, file unchanged.
- plugin-publish-sweep: 1–3, 5–7, 8–10 (live) keep. 4 keep, `features/` out of its file list (R-COMPOUNDDOGFOOD-43).
- pluginrollout-sweep: 1, 8, 9 (live) keep. 2–7 SKIP: glossary, templates, agents, `CLAUDE.md` and history of the private repo. 10 (live) SKIP: side by side with the private repo's agents, gated on its removal commit.
- skeleton-sweep: 1–4, 6, 9, 10 keep. 5, 7, 8 SKIP: skills and history of the private repo. Red at HEAD on its B3 passes (7d), green at `SKELETON_COMMIT`, where pluginrollout pass 8 runs it.
- rolebuild-sweep: 1–4, 7 keep. 5, 6 SKIP: base commit of the private repo.
- roleplan-sweep: 2, 3, 5–10 keep. 1 and 4 keep, `features/` out of their file lists (R-COMPOUNDDOGFOOD-43). 11 SKIP: history of the private repo.
- rolewrap-sweep: 1, 2, 4, 6 keep. 3, 5 SKIP: agents of the private repo.
- rulesplugin-sweep: 1–3, 6–9, 11 keep. 4, 5 SKIP (sources of the private repo), 10 SKIP (history of the private repo).
- sessionhook-sweep: 1–7, 9–14 (live) keep; the `git status` guard of the live passes reads no content of the private repo. 8 SKIP: history of the private repo.
- bossagent-runs: every case keep, file unchanged.
- rolebuild-runs: L1, D1, D2, E2, F1, F2 keep. T1, C1 SKIP: replay clone of the private repo at `REPLAY_AT`, spec at `REPLAY_SPEC`. E1 SKIP, second reason.
- roleplan-runs: every case keep but E1, SKIP with the second reason.
- rolewrap-runs: every case keep but E1, SKIP with the second reason.
- rulesplugin-runs: R1 keep, file unchanged.

Total: 44 passes or cases SKIP, 2 sweeps reduced to one SKIP line, 3 files unchanged.

## Technical Constraints

- `$ROOT` is the git toplevel of the sweep's folder: after the copy it is the checkout. A read meant for the private repo then reads the checkout without error (`agents/designman.md`, `skills/checker/SKILL.md` exist in both, with other content), so a guard `[ -f "$ROOT/…" ] || skip` does not skip: the pass is SKIP explicitly.
- Whole-checkout listings (roleplan 1 and 4, plugin-publish 4, skeleton 1 and 4) would read `features/`, full of personal paths and of the sweeps' own forbidden strings. Skeleton stays as is: red at HEAD by design, run green at `SKELETON_COMMIT`, which has no `features/`.
- `/bin/bash` is 3.2 on macOS, with BSD `sed` and `grep`: edits to the sweeps stay 3.2-compatible and use no GNU-only flag.
- Static sweeps need `jq`, `claude`, `node`, `npm`, `perl`, `shasum`; they call `claude plugin` in a temporary `CLAUDE_CONFIG_DIR` (no model call) and `npm ci` for bulker.
- Several sweeps default rb-business-rules to `$(dirname <checkout>)/rb-business-rules`: the scratch clone of R-COMPOUNDDOGFOOD-45 gets that sibling, a link to the real checkout.
- The marketplace source is `./`: an install copies `features/` (about 2.4 MB) with the plugin. Claude Code loads only `agents/`, `skills/`, `commands/`, `hooks/` and `.claude-plugin/` from it.
- bulker finds neither `CLAUDE.md` nor `.claude/` at the checkout root and takes the first ancestor holding one, the home directory; a target under `features/` stays inside it and is accepted. AC-COMPOUNDDOGFOOD-2 holds without change.
- From the copy on, a moved document is written only in the checkout: the `## Progress` block of this design, the epic's batch lines, boss's log in `decisions-and-questions.md`. A write to a moved path in the private repo blocks the removal (7e).
- licensekey-sweep pass 6 fails when the checkout's `README.md` names `~/.claude`: the README edit of the story's doc plan writes no such path.

## Requirements

Copy:

- R-COMPOUNDDOGFOOD-01: Before any write, the 14 static sweeps run from the private repo against the checkout and rb-business-rules as they are; the verdict of each pass is kept in the scratch dir as the baseline (Dep 2). A FAIL outside skeleton-sweep stops the migration before the copy and is reported.
- R-COMPOUNDDOGFOOD-02: The moved set is read from the private repo at a recorded HEAD, git-tracked files only. An uncommitted or untracked change under a moved path stops the copy.
- R-COMPOUNDDOGFOOD-03: A moved name already present at the same path under `<checkout>/features/` stops the copy before any write; the report names it (7a).
- R-COMPOUNDDOGFOOD-04: The copy keeps relative paths (`compound-plugins-epic/__done/…`, `__done/<feature>`) and file modes. The « Hors migration » folder and `.docx` of the story and the staying features stay out.

Rewrite:

- R-COMPOUNDDOGFOOD-21: In each moved file, `~/.claude/features/`, `$HOME/.claude/features/` and `/Users/nicolaszozol/.claude/features/` become `features/`; `/Users/nicolaszozol/code/robusta/rb-compound` becomes `<checkout>`; any other `~/.claude`, `$HOME/.claude` or `/Users/nicolaszozol/.claude` becomes `<claude-config>`, any other `/Users/nicolaszozol` becomes `<home>`.
- R-COMPOUNDDOGFOOD-22: A markdown link target is relative to its file; a path cited in backticks or prose is relative to the repo root.
- R-COMPOUNDDOGFOOD-23: The rewrite leaves alone a string inside a forbidden-string list or a guard pattern of a sweep (7b), the section « Fait » of `compound-plugins.epic.md`, the `decisions-and-questions.md` files, the `compound-dogfood` folder, which describes the migration and quotes the searched strings, and commit hashes, kept as text (7f).
- R-COMPOUNDDOGFOOD-24: A name found by R-COMPOUNDDOGFOOD-63 becomes a neutral name: `acme` in a sweep fixture, « a client project » in prose. The sweep keeps checking its other forbidden forms.

Sweeps:

- R-COMPOUNDDOGFOOD-41: Each pass or case listed SKIP in §Boundaries prints its header and one SKIP line with its reason; its body and the setup only it used are deleted.
- R-COMPOUNDDOGFOOD-42: br-sweep and inventory-sweep print the single line `SKIP <sweep>: <reason>` and exit 0.
- R-COMPOUNDDOGFOOD-43: roleplan-sweep (passes 1 and 4) and plugin-publish-sweep (pass 4) list the checkout's files without `features/`.
- R-COMPOUNDDOGFOOD-44: Nothing else changes in a sweep: no PASS line, no new pass, same invocation and exit codes.
- R-COMPOUNDDOGFOOD-45: After the copy, the 14 static sweeps run on a scratch clone of the checkout where the copy is committed with a throwaway identity. The runs scripts and the live passes are not run; they are adapted by reading and checked with `bash -n`.
- R-COMPOUNDDOGFOOD-46: Each pass's verdict is compared with the baseline: a PASS stays PASS or becomes a SKIP of §Boundaries; skeleton-sweep's passes red at HEAD are not counted (7d). Any other FAIL blocks the removal: the copy is corrected and R-COMPOUNDDOGFOOD-45 reruns (7e).

Scans:

- R-COMPOUNDDOGFOOD-61: A search of `~/.claude`, `$HOME/.claude` and `/Users/nicolaszozol` over the copy finds only the exceptions of R-COMPOUNDDOGFOOD-23.
- R-COMPOUNDDOGFOOD-62: Each relative link of a moved `.md` resolves in the checkout, `__done/` included. A link to a staying feature or to a file of the private repo outside `features/` is listed and left as is (7c). A link already dangling in the private repo points to its target when exactly one file of that name exists in the copy, else it is listed. Links from staying features into the moved set are listed too.
- R-COMPOUNDDOGFOOD-63: The name scan reads `~/.claude/compound-dogfood.names`, one name per line, matched as case-insensitive fixed strings over every file of the copy, sweeps included. A missing or empty list stops the scan. Nicolas writes the list; it sits at the root of the private repo, ignored by its `.gitignore`, and never enters the checkout.
- R-COMPOUNDDOGFOOD-64: A secret scan runs `rg` over the copy: private key blocks, tokens `AKIA`, `ghp_`, `github_pat_`, `sk-ant-`, `sk-`, `xoxb-`, `xoxp-`, and `password`, `secret`, `token` or `api_key` assigned a literal of 8 characters or more. Each hit is triaged by hand and none stays.
- R-COMPOUNDDOGFOOD-65: The report lists the baseline and after verdicts that differ, the SKIP passes, the links of R-COMPOUNDDOGFOOD-62, the count of names replaced and the triaged secret hits. It never quotes a name of the list.

Removal:

- R-COMPOUNDDOGFOOD-81: The removal starts only when the copy is committed on the checkout's current branch with the `features/` tree R-COMPOUNDDOGFOOD-45 tested, R-COMPOUNDDOGFOOD-46 is green, and no commit since the recorded HEAD and no uncommitted change touches a moved path in the private repo. Otherwise it does not start and the report says why (7e). A run that reaches this point before the copy commit stops; the removal resumes after it.
- R-COMPOUNDDOGFOOD-82: The removal stages the deletion of the moved set in the private repo (`git rm -r`); `features/__done/` goes with its last entry. The commits of both repos follow the routine, never the agent (Dep 1).
- R-COMPOUNDDOGFOOD-83: After the removal, `~/.claude/features/` holds the « Reste » features and the « Hors migration » folder and `.docx`, and the `robusta-build` entry of `plugins/known_marketplaces.json` names the checkout path.

## Acceptance Criteria

- AC-COMPOUNDDOGFOOD-1 : Given la migration faite, When on liste `~/.claude/features/`, Then il ne reste que les features de la liste « Reste », et tout ce qui est parti est dans `rb-compound/features/`. Seuls `decisions-and-questions.md` et la section « Fait » de `compound-plugins.epic.md` peuvent garder une mention personnelle historique.
- AC-COMPOUNDDOGFOOD-2 : Given une session ouverte dans le checkout `rb-compound`, When Nicolas lance `nxt` ou un agent `rb-compound:*`, Then il lit les features du checkout, et l'entrée `robusta-build` du marketplace se résout vers le chemin du checkout.
- AC-COMPOUNDDOGFOOD-3 : Given les documents déplacés, When on cherche `~/.claude`, `$HOME/.claude` et `/Users/nicolaszozol`, Then il ne reste que les chaînes interdites contrôlées par un sweep, les mentions historiques de « Fait » et de `decisions-and-questions.md`, et le dossier `compound-dogfood`, exempt de la réécriture de chemins.
- AC-COMPOUNDDOGFOOD-4 : Given les liens relatifs entre features, When on les suit depuis `rb-compound/features/`, Then aucun ne pend, y compris vers `__done/` ; les liens vers une feature restée dans `~/.claude` sont listés dans un rapport.
- AC-COMPOUNDDOGFOOD-5 : Given un sweep déplacé, When on le lance depuis `rb-compound` avec `<checkout>`, Then il passe ou il est classé SKIP, chaque SKIP imprime la passe écartée et sa raison, et aucune passe ne dépend d'un commit de `~/.claude`. Un sweep sans passe restante imprime une ligne SKIP et sort à zéro. Pendant la migration, seuls les 14 sweeps statiques sont lancés ; les scripts runs sont vérifiés par `bash -n`.
- AC-COMPOUNDDOGFOOD-6 : Given rb-compound public, When on scanne l'arbre copié avant le premier push avec la liste de noms hors dépôt, Then aucun nom de client ou de projet tiers n'apparaît, fixtures de sweeps comprises, et le scan de motifs de secrets (clés, jetons, mots de passe) ne trouve rien.
- AC-COMPOUNDDOGFOOD-7 : Given les cas limites, When ils sont rejoués, Then chacun se vérifie seul :
  - 7a : une feature au même nom dans les deux dépôts bloque la copie, rien n'est copié et le nom est signalé ;
  - 7b : un sweep dont la forme interdite est contrôlée (`~/`, `$HOME` dans les agents) garde cette chaîne et passe ; un exemple de chemin personnel dans un document est réécrit, sauf si un sweep contrôle cette chaîne exacte ;
  - 7c : un lien vers une feature restée dans `~/.claude` est signalé, jamais réécrit en silence ;
  - 7d : `skeleton-sweep` garde son échec historique B3, non compté comme régression ;
  - 7e : un sweep en échec après la copie, ou une feature modifiée dans `~/.claude` entre la copie et le retrait, bloque le retrait ; la copie est corrigée, le retrait ne démarre pas ;
  - 7f : un hash de commit de `~/.claude` cité dans un design reste en texte, aucune passe ne le résout.

Edge cases to test:

- A moved path with an uncommitted change in the private repo stops the copy before any write.
- A chained sweep reduced to one SKIP line (br-sweep under pluginrollout pass 8) exits 0, and the chaining pass stays PASS.
- A missing name list stops the scan; nothing reaches a commit.
- The same feature path cited in backticks becomes `features/…`, and in a markdown link becomes relative to the citing file.
- A link already dangling in the private repo is repointed or listed, never counted as a regression of the copy.

## Dependencies

- Depends on: Nicolas writes `~/.claude/compound-dogfood.names` before R-COMPOUNDDOGFOOD-63; the copy commit in the checkout, made by the routine, before R-COMPOUNDDOGFOOD-81. Dep 1 and Dep 2 of the story apply as stated there.
- Blocks: the story's doc plan, run by docman on the checkout once the copy is committed.

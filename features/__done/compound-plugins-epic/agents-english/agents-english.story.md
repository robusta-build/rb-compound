# Story : Le plugin `rb-compound` entièrement en anglais, les documents de Nicolas intacts

**Dernière mise à jour :** 2026-11-19
**Feature :** agents-english
**Infix :** AGENTSENGLISH
**Status :** SUBMITTED (2026-11-19, commit 0a5280a)

## Story

En tant que développeur qui installe `rb-compound`, je veux lire en anglais les treize agents, leurs skills, la skill d'amorçage et les gabarits, afin de comprendre et d'adapter le plugin sans connaître le français, pendant que Nicolas garde ses documents français sans les convertir.

## Contexte & objectif

Batch B7 de compound-plugins-epic : le plugin devient entièrement anglais avant sa publication en B8, la traduction est fidèle et non éditoriale. Les lecteurs acceptent les séries d'en-têtes française et anglaise, les documents de Nicolas restent valides sans conversion.

## Livré

### Requirements

- R-AGENTSENGLISH-01: `skills/compound-routine/references/headers.md` exists with the layout, line grammar and rules of §Boundaries.
- R-AGENTSENGLISH-02: §Story maps `**Dernière mise à jour :**` → `**Last update :**`, `## Contexte & objectif` → `## Context & goal`, `## Livré` → `## Delivered`, `## Décisions` → `## Decisions`, `- AAAA-MM-JJ — <décision>. Pourquoi : <rationale courte>.` → `- YYYY-MM-DD — <decision>. Why: <short rationale>.`, `réouverte : <pourquoi>` → `reopened: <why>`, `Réf : <clé>` → `Ref: <key>`, `levée` → `lifted`, `DONE (AAAA-MM-JJ, commit abc1234 sur <branche>)` → `DONE (YYYY-MM-DD, commit abc1234 on <branch>)`, the statement `En tant que <rôle>, je veux <capacité> afin de <bénéfice>` → `As a <role>, I want <capability> so that <benefit>`, and the entry fields `- Proposition :`, `- Rationale :`, `- Rloq :` → `- Proposition:`, `- Rationale:`, `- Rloq:`.
- R-AGENTSENGLISH-03: §Epic maps the date label, `## Contexte & architecture cible` → `## Context & target architecture`, `## Stories de l'epic` → `## Stories of the epic`, `## Fait` → `## Done`, `## À faire` → `## To do`, `## Décisions structurantes` → `## Structuring decisions`, `## Hors scope` → `## Out of scope`, `— bloqué par` → `— blocked by`, `Hors batch` → `Outside batch`, `story à écrire` → `story to write`, `story écrite` → `story written`, and the story states `en cours / prête / landed / done / à faire / archivée` → `in progress / ready / landed / done / to do / archived`.
- R-AGENTSENGLISH-04: §Brainstorm maps `**Décision (autonome):**` → `**Decision (autonomous):**`, `**Décision:**` → `**Decision:**`, `**Problème:**` → `**Problem:**`, `**Options considérées:**` → `**Options considered:**`, `**Conséquences si on ne fait rien:**` → `**Consequences if nothing is done:**`; one rule for every label of the brainstorm.
- R-AGENTSENGLISH-05: §Shared lists, once each: `# Story :`, `# Epic :`, `# Fix :`, `**Feature :**`, `**Infix :**`, `**Status :**`, `**Epic :**`, `**Version :**`, `**Module :**`, `**Depends on :**`, `**Owner :**`, `**Grain :**`, `## Story`, `## Epic`, `## Acceptance Criteria`, `## Boundaries`, `## Open Questions & Gaps`, `## Documentation updates`, `## Dependencies`, `### Requirements`, `### Acceptance Criteria`, `* Batch Bn`, the status tokens with LANDED and READY, `- Arbitrage (<user>, <date>) :`, `- Fixed:`.
- R-AGENTSENGLISH-06: §Project language holds the precedence, the detection and the mixed-document rule of §Boundaries; brainstorm and design never count; a project with no README and no document takes the request's language.
- R-AGENTSENGLISH-07: §Arguments and replies maps `avec brainstorm` → `with brainstorm`, `avec brainstorms` → `with brainstorms`, `jusqu'au <step>` and `jusqu'à la <step>` → `until <step>`, and lists in English the refusals another agent matches: epicman's `awaiting user validation — nothing logged`, storyman submit's `awaiting user validation — nothing submitted`. These are written in English whatever the request language: storyman submit matches epicman's refusal word for word.
- R-AGENTSENGLISH-21: every French instruction of the files of §Boundaries is translated into English, faithfully per §Technical Constraints; pass 3 is the check.
- R-AGENTSENGLISH-22: the descriptions of `agents/storyman.md`, `epicman.md`, `designman.md` are English, their `<example>` blocks kept, the assistant line in the form of the other agents (`Launching storyman in submit mode to close poste-dev.`); the event of epicman's example is translated. No other front matter key changes on any agent.
- R-AGENTSENGLISH-23: `storyman-method` and `epicman-method` say they write the document in the project's language, read through `headers.md` §Project language, in place of "Tu travailles en français".
- R-AGENTSENGLISH-24: one English template each for story and epic, sections and order of the story base, owner notes and placeholders in English; a writer in a French project maps each header and label through `headers.md`.
- R-AGENTSENGLISH-25: `designman-method` and the design template are English; the design doc is written in English by default, in the project's language when explicitly another, its headers English in every project; the date placeholder of its Status grammar is `YYYY-MM-DD`, as storyman submit's IMPLEMENTED line.
- R-AGENTSENGLISH-26: `progress.md` is English.
- R-AGENTSENGLISH-27: `bsman-method` and `brainstorm` write their labels in the project's language (R-AGENTSENGLISH-04), the rest of the brainstorm in English; the brainstorm's mid-session acknowledgement is given in English with the rule "in the language of the request".
- R-AGENTSENGLISH-28: the fix document's date label follows the project's language: `headers.md` §Fix maps `**Dernière mise à jour :**` → `**Last update :**`; `**Owner :**`, the entry blocks and `- Arbitrage (<user>, <date>) :` stay as they are.
- R-AGENTSENGLISH-29: `boss-method` request examples keep their recognised French tokens (`jusqu'au`, `jusqu'à la`); their free text is translated. `wkman-method` keeps its slug example `epic/été`; `patterns.md` reads "regime".
- R-AGENTSENGLISH-30: `deslop`, module `bulker` and `skills/bulkman-method/scripts/` are not changed.
- R-AGENTSENGLISH-41: each reader names, where it matches a marker, the French and the English string inline, and cites `${CLAUDE_SKILL_DIR}/../compound-routine/references/headers.md` once; no reader has to open `headers.md` to recognise a marker. `compound-routine` SKILL.md names its pair inline only.
- R-AGENTSENGLISH-42: markers per reader: `storyman-method` — `Réf :`/`Ref:`, `## Livré`/`## Delivered`, `## Décisions`/`## Decisions`, `réouverte`/`reopened`, the To do section and `Batch Bn` of the epic, Fait/Done of step 4, `sur`/`on <branch>`, the four brainstorm arguments; `epicman-method` — every epic marker of R-AGENTSENGLISH-03; `boss-method` and `prepare.md` — To do, `Batch Bn`, Outside batch, story to write, Done, reopened, the brainstorm arguments; `doneman-method` — Done and To do; `docman-method` and `bulk.md` — Decisions; `compound-routine` (`nxt`) — To do; `bulkman-method` — `with brainstorms`, noting that `bulker` prints `avec brainstorm`.
- R-AGENTSENGLISH-43: storyman accepts the four brainstorm arguments with one meaning; its invocation block documents `with brainstorm` and `with brainstorms`; boss and bulkman launch storyman with the English form.
- R-AGENTSENGLISH-44: LANDED reads SUBMITTED and READY reads ACTIVE, as before, in both series.
- R-AGENTSENGLISH-45: refusals and reports of every agent are English, or in the language of the request when answering it, the fixed strings of R-AGENTSENGLISH-07 apart.
- R-AGENTSENGLISH-61: §Writing in French of the plugin glossary says the plugin is in English; French remains in the examples of `deslop` and in the recognised markers of `references/headers.md`; the nine word entries and the closing paragraph stay byte for byte. Written by the implementation; docman finds the two glossary items of the documentation plan done at submit.
- R-AGENTSENGLISH-81: `rolebuild-sweep`, `bossagent-sweep`, `bootstrap-sweep` and `pluginrollout-sweep` resolve EN_BASE and read the plugin side of the passes listed in §Boundaries at EN_BASE when the path changed; `rolebuild-sweep` pass 4 forbids `data contract` too. Each header comment cites this design and R-AGENTSENGLISH-81.
- R-AGENTSENGLISH-82: no other change to earlier sweeps. A pass red after the translation and not listed: pinned the same way if it compares a plugin file with a French source, otherwise the implementer stops and reports. `*-runs.test.sh` are neither edited nor run.
- R-AGENTSENGLISH-101: `features/compound-plugins-epic/agents-english/tests/agentsenglish-sweep.test.sh` implements the CLI and the eight passes of §Boundaries; its header cites this design and R-AGENTSENGLISH-101.
- R-AGENTSENGLISH-102: the French stop-word list and `ALLOW` are each declared once at the head of the sweep; the French strings removed by pass 1 are read from `headers.md`, never copied into the sweep.
- R-AGENTSENGLISH-121: `--live` starts exactly one `claude -p` process, with the flags of §Technical Constraints, after the plugin commits; passes 1 to 7 failing, it prints `SKIP live: static passes red` and starts nothing.
- R-AGENTSENGLISH-141: Windows and Linux checks stay with Nicolas. No agent installs a plugin into a real config, pushes, or opens a merge request.

### Acceptance Criteria

- AC-AGENTSENGLISH-1 : Given le dépôt `rb-compound` après la story, When un sweep statique relit les agents, les skills, les références, les gabarits et les commandes, Then toute consigne est en anglais, y compris la description des treize agents, hors une allowlist nommée : les exemples français de `deslop`, les marqueurs de documents français reconnus, le code tiers (`masala-parser`) ; `bulker.mjs` reste intact.
- AC-AGENTSENGLISH-2 : Given un projet français avec des epics, stories, designs, brainstorms et fix déjà écrits (ceux de Nicolas), When storyman, epicman, designman, boss, doneman, bulkman et `nxt` les lisent après la traduction, Then ils les lisent comme avant, sans conversion : sections, statuts, `À faire`, `Batch Bn`, `Hors batch`, « story à écrire », `Fait`, `Réf :`, `**Status :**`, `AAAA-MM-JJ`, la puce `Arbitrage (<user>, <date>) :`, `**Owner :**`, `**Décision (autonome):**`, l'argument `avec brainstorm`, anciens statuts LANDED et READY.
- AC-AGENTSENGLISH-3 : Given un projet français, When storyman ou epicman crée un document, Then il porte les en-têtes français que Nicolas reconnaît ; Given un projet anglais, Then il porte leurs équivalents anglais (`To do`, `Done`, `Batch Bn`, `Outside batch`), de même structure et de même ordre, et bsman écrit `**Decision (autonomous):**`. designman écrit des en-têtes anglais dans les deux cas. La langue se lit selon la précédence des Décisions.
- AC-AGENTSENGLISH-4 : Given les treize agents, When on compare avant et après, Then noms, verbes (`storyman submit`, `boss atw`, `epicman update`…), modèle, effort et appels entre agents sont inchangés ; chaque agent tourne en sonnet ; aucun `permissionMode`, aucun mode de permission forcé, aucun `rtk`, aucun nom de Rooftop, aucune mention de `rb-business-rules` n'est ajouté.
- AC-AGENTSENGLISH-5 : Given une copie d'une story française de Nicolas, When un seul run live `claude -p` en sonnet lance `rb-compound:storyman update` dessus avec la skill traduite, Then le document sort en français, mêmes sections et mêmes marqueurs, et ses lecteurs le relisent sans erreur.
- AC-AGENTSENGLISH-6 : Given le glossaire `ubiquitous-language.md`, When on lit §Writing in French, Then il dit que le plugin est entièrement en anglais, garde la liste des mots français qui renvoient à un terme du glossaire (gabarit, périmètre, arbitrage…) et dit où le français subsiste (exemples de deslop, marqueurs reconnus).
- AC-AGENTSENGLISH-7 : Given les cas limites, When on les rejoue, Then un document français porte des en-têtes déjà anglais (`## Open Questions & Gaps`, `## Boundaries`) et reste valide ; une epic française dont la feature n'a qu'un brainstorm et un design anglais donne une story française ; `**Status :**` garde son espace avant les deux-points et le mot après la date (`sur <branche>`) suit la langue du document ; un fix français arbitré le reste, et un projet anglais utilise la même puce ; une ligne de batch est lue par son lien ou son marqueur « story à écrire » quelle que soit la langue de sa prose ; un document mêlant les deux séries est lu section par section, et storyman y ajoute les sections dans la langue de celle qu'il étend sans réécrire un en-tête existant ; une epic anglaise lance un batch comme une epic française ; les refus et comptes-rendus d'agent sont en anglais, sauf pour répondre à la langue de la demande.

## Boundaries

Deux API touchées : la CLI du plugin, dont les noms ne bougent pas, et une nouvelle référence lue par les agents.

### CLI API of app `rb-compound` — modified

Client code : le Claude Code de Nicolas, puis celui de tout développeur après B8.

- Invocations : `rb-compound:<agent> …` et `claude --agent rb-compound:boss "boss <target>"`, mêmes verbes ; `/rb-compound:start`, `/rb-compound:commit` inchangés.
- Arguments : `avec brainstorm` et `with brainstorm` acceptés.
- Skills : mêmes noms `rb-compound:<skill>` ; textes en anglais.
- Sortie : documents de `features/` au format Compound, en-têtes selon la langue du projet pour les stories et epics, anglais pour les designs ; les lecteurs acceptent les deux séries.
- Pas de nouvel agent, pas de nouvelle skill ; l'ajout d'un outil à un agent reste permis pour tenir en sonnet.

### library API of package `compound-routine` in app `rb-compound` — new

La référence `references/headers.md`, lue par `storyman-method`, `epicman-method`, `boss-method`, `doneman-method` et `compound-routine` (`nxt`) ; aucun code ne l'exécute.

```ts
type Language = "fr" | "en"
type MarkerKey = "todo" | "done" | "outsideBatch" | "storyToWrite" | "status" | "ref" | "arbitration" | "owner" | "autonomousDecision"

interface HeaderMapping {
  header(key: MarkerKey, lang: Language): string
  /** both series, so a mixed document is read section by section */
  recognize(text: string): MarkerKey | undefined
}
```

## Décisions

- 2026-11-19 — Les lecteurs acceptent la série d'en-têtes française et la série anglaise ; le plugin ne modifie aucun fichier de l'utilisateur et n'ajoute aucun réglage. Pourquoi : les documents de Nicolas restent valides sans conversion.
- 2026-11-19 — Un seul gabarit anglais par skill de rôle, plus le mapping `compound-routine/references/headers.md`. Pourquoi : une source unique des deux séries.
- 2026-11-19 — Langue du projet pour les stories et les epics : documents de la feature, puis de l'epic, puis README, puis demande ; brainstorms et designs ne comptent pas. Pourquoi : leur langue est fixée par leurs skills.
- 2026-11-19 — designman garde des en-têtes anglais partout ; le libellé de bsman suit la langue du projet. Pourquoi : la règle de langue ne vaut que pour les stories et les epics.
- 2026-11-19 — `avec brainstorm` et `with brainstorm` sont acceptés, l'anglais documenté en premier. Pourquoi : un seul sens pour les deux formes.
- 2026-11-19 — Pas de run live sur un projet anglais. Pourquoi : la série anglaise est prouvée par le contrôle statique du gabarit et des fixtures.

## Documentation updates

- changed §Writing in French and the glossary line on the French definitions in `skills/compound-routine/references/ubiquitous-language.md` (commit 6266512)
- changed the language line in `README.md`, and added `references/headers.md` to its references
- changed `rb-compound.archi.md` to list `references/headers.md` and its readers

## Dependencies

- Dep 1 : plugin-rollout SUBMITTED (B6 fait) : levée
- Dep 3 : les vérifications sous Windows et Linux restent des hand-offs de Nicolas, hors AC.

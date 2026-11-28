# Fix : compound-plugins-epic

**Dernière mise à jour :** 2026-11-24
**Owner :** features/compound-plugins-epic/compound-plugins.epic.md
**Infix :** COMPOUNDPLUGIN
**Status :** CLOSED
**Grain :** BATCH

## FIX-COMPOUNDPLUGIN-1 — Le hook d'audit lit le nom d'agent comme cible (P3)

### Problem

Le champ `target` du journal doit porter le chemin ou le slug de la feature visée (README, section « The journal »). Il porte le nom de l'agent dès qu'un dossier `features/<agent>/` existe, et vaut `null` pour un slug archivé sous `__done/`.

### Context

    PostToolUse Agent ──► hook (prompt.ts) ──────► scan features/* ──────► ligne du journal
                          1er mot du prompt        features/storyman/      "target":"storyman"
                          parmi les 6 premiers     existe : match

    "storyman done features/compound-plugins-epic/action-audit"
      → "verb":"done","target":"storyman"   attendu : features/compound-plugins-epic/action-audit
    "storyman update action-audit : test"
      → "target":"storyman"                 attendu : action-audit

Reproduit à la main le 2026-11-01, `CLAUDE_CONFIG_DIR` sur un répertoire temporaire. Code dans `code/action-audit/src/hook/` (prompt.ts, vocabulary.ts, node-env.ts). Les champs agent, verb et launcher restent justes. Sans le dossier `features/storyman/`, `update action-audit` donnerait `null` : action-audit est désormais sous `__done/`.

### Intended fix

Sauter le nom de l'agent et le verbe avant de chercher la cible. Un chemin explicite l'emporte sur un slug, et un slug se résout dans toutes les features, archivées comprises.

- Fixed: 2026-11-01 — la cible saute le nom de l'agent et le verbe d'ouverture, un chemin (mot contenant `/` ou finissant par `.md`) l'emporte sur un slug, un slug se résout sous tout `features/**`, `__done/` compris.

## FIX-COMPOUNDPLUGIN-2 — Chemins du journal et des specs dépendants du séparateur OS (P2)

### Problem

Les chemins attendus par les specs et enregistrés au journal doivent être identiques sous Windows et macOS. Sous Windows, 8 tests sur 97 échouent car le code rend `C:\…` avec des `\`, et le journal porte sans doute `target` (voire `project`) sous cette forme : `summary` compterait un même document sous deux graphies.

### Context

    hook.spec.ts > Edit, MultiEdit, Write > logs a Resolution added…     deep equal mismatch
    hook.spec.ts > Edit, MultiEdit, Write > resolves a relative path…
      attendu '/work/alpha/features/x/x.bulk.md'  reçu 'C:\work\alpha\features\x\x.bulk.md'
    hook.spec.ts > Bash > logs a Resolution written by sed -i…            match object mismatch
    hook.spec.ts > Bash > logs unknown when the kind cannot be read…      match object mismatch
    hook.spec.ts > Bash > takes the first written Compound path…
      attendu '/work/alpha/b.epic.md'             reçu 'C:\work\alpha\b.epic.md'
    journal.spec.ts > journalDirOf > lives under CLAUDE_CONFIG_DIR when set
      attendu '/cfg/action-audit'                 reçu '\cfg\action-audit'
    journal.spec.ts > journalDirOf > falls back to <claude-config> when unset or empty
      attendu '/home/n/.claude/action-audit'      reçu '\home\n\.claude\action-audit'
    cli.spec.ts > summary > exits 2 … no line, or none for the project    deep equal mismatch

`npx vitest run` le 2026-11-02, Windows 11, Node via scoop, Git Bash ; build vert. Les specs codent des chemins POSIX, le code passe par join/resolve. Le hook tourne désormais en natif (bin global). Journal Windows non inspecté. Note liée : le README annonce macOS ou Linux et un entrelacement possible sous Windows, or l'ajout est un seul writeSync sur fd 'a' (FILE_APPEND_DATA) ; non vérifié.

### Intended fix

Enregistrer tout chemin du journal (`project`, `target`) avec des `/`, quel que soit l'OS, et rendre les tests indépendants de la plateforme.

Constat du 2026-11-02, première ligne du journal Windows : `"project":"C:\\Users\\nicolas.zozol\\.claude"`.

### Resolution proposal

- Retenu (Nicolas, 2026-11-02) : normaliser les chemins en `/` à l'entrée du hook (`\` remplacé par `/`, la lettre de lecteur reste : `C:/Users/...`) et rendre les specs neutres ; corrige aussi le regroupement de `summary`.
- Écarté : rendre seulement les specs sensibles à l'OS — le journal resterait en double graphie.
- Contrainte : les 97 tests passent sous Windows comme sous macOS.

- Fixed: 2026-11-02, commit 97d0688 — `project` et `target` passent par `journalPathOf` (`\` remplacé par `/`) avant l'écriture du journal, le `--project` de `summary` aussi ; `~` se résout comme un chemin absolu ; specs neutres (`recordedPath`, `join`).

## FIX-COMPOUNDPLUGIN-3 — boss ne replie jamais les entrées signées par un agent (P1)

### Problem

Une entrée d'Open Questions signée `lgtm (<agent>)` doit être repliée dans son document avant la clôture de la story. En Phase 5.2, boss ne lance le repli que s'il a lui-même répondu ; les entrées signées attendent « the owner's next pass », que submit rend impossible en passant le design IMPLEMENTED.

### Context

Premier vrai run `boss atw`, audit-coverage, 2026-11-03 : OQ-AUDITCOVERAGE-1 et OQ-AUDITCOVERAGE-2, signées `lgtm (designman)`, restent dans `audit-coverage.design.md` IMPLEMENTED. Règle en cause : `agents/boss.md` l.224, « when boss answered some, `designman update <story> : fold the resolved entries` ».

### Intended fix

Toute entrée résolue, quelle que soit sa signature, est repliée avant que le design passe IMPLEMENTED.

### Resolution proposal

- Piste : boss replie toujours en Phase 5.2, avant d'approuver, dès qu'une Resolution est remplie — un appel designman de plus par story.
- Piste : submit replie les entrées signées avant de passer le design IMPLEMENTED — couvre aussi les runs sans boss, mais ajoute une étape à submit.
- Contrainte : les deux entrées d'audit-coverage restent à replier quel que soit le chemin retenu.

- Arbitrage (Nicolas, 2026-11-03) : boss lance toujours `designman update … fold` en Phase 5.2 avant d'approuver le design, même quand il n'a répondu à rien ; les deux entrées signées d'audit-coverage.design.md sont repliées au passage.
- Fixed: 2026-11-03 (uncommitted) — `agents/boss.md` Phase 5 step 2 lance toujours `designman update <story> : fold the resolved entries` avant l'approbation ; la reprise d'un design DRAFT repart de ce step.

## FIX-COMPOUNDPLUGIN-4 — En atw, un `decide` contraire à la story est intouchable (P2)

### Problem

En atw, boss doit pouvoir écarter un `decide` d'agent que relevant-oq trierait `ask` parce qu'il contredit la story. §Sorting interdit de réécrire une Resolution remplie « whoever filled it » : la contradiction reste dans le design, ni renvoyée ni signalée.

### Context

Run audit-coverage, 2026-11-03 (D52) : AC-AUDITCOVERAGE-2 veut une ligne de question écrite « aussitôt », OQ-AUDITCOVERAGE-1 du design la compte à la réponse. Règle en cause : `agents/boss.md` l.189.

### Intended fix

Donner à boss une issue explicite face à un `decide` qui contredit un AC : le renvoyer à son auteur, ou au minimum le signaler au rapport.

### Resolution proposal

- Piste : boss renvoie l'entrée à son propriétaire (`designman update … : <key> contradicts AC-n`) — une passe designman de plus, la Resolution reste de son auteur.
- Piste : écrire que boss ne fait que le signaler au rapport — plus simple, mais la contradiction part en code.
- Contrainte : boss ne réécrit jamais lui-même une Resolution remplie.

- Arbitrage (Nicolas, 2026-11-03) : signaler seulement : boss ne touche pas l'entrée et la met en tête de son rapport ; Nicolas tranche après le run. Pas de nouveau rejet, le contrat d'all-the-way ne change pas.
- Fixed: 2026-11-03 (uncommitted) — `agents/boss.md` §Sorting : un `lgtm (<agent>)` contraire à un AC n'est ni réécrit ni retenu, il ouvre le rapport dans le bloc `Against the story`, sans arrêt.

## FIX-COMPOUNDPLUGIN-5 — Statut ambigu d'une story Hors batch nommée directement à boss (P2)

### Problem

Une story `Hors batch` nommée dans la demande doit suivre une règle unique. La Phase 6 code « in a batch the lock lets through » et §Batches dit « `Hors batch` bullets are never prepared » : rien ne dit si le verrou la retient.

### Context

Run audit-coverage, 2026-11-03 : boss l'a traitée comme non retenue par le verrou (D46). Lignes en cause : `agents/boss.md` l.112, l.162, l.233.

### Intended fix

Écrire explicitement si une story hors batch, nommée directement, passe le verrou.

- Arbitrage (Nicolas, 2026-11-03) : jamais bloquée : une story Hors batch nommée directement se code sans regarder le verrou entre batches (comme D46).
- Fixed: 2026-11-03 (uncommitted) — `agents/boss.md` §Batches, Pipeline Overview et Phase 6 : une story Hors batch nommée directement est une cible story, jamais retenue par le verrou.

## FIX-COMPOUNDPLUGIN-6 — Portée de commit non définie pour une story seule (P4)

### Problem

§Commits doit donner la portée de chaque commit de boss. Il fixe `docs(<epic>)` pour les documents d'un batch et `feat(<story>)` pour le code, rien pour les documents d'une story lancée seule.

### Intended fix

Fixer la portée des commits de documents quand boss prépare une seule story.

- Arbitrage (Nicolas, 2026-11-03) : lgtm, la Resolution proposal telle quelle.
- Fixed: 2026-11-03 (uncommitted) — `agents/boss.md` §Commits : `docs(<story>)` pour les documents d'une story seule, `docs(<epic>)` pour un batch ou plusieurs stories nommées d'un epic.

## FIX-COMPOUNDPLUGIN-7 — Bloc Progress écrit puis effacé par submit au commit suivant (P4)

### Problem

En run complet, le bloc `## Progress` du design ne devrait pas être écrit pour rien. boss l'écrit pendant l'implémentation, submit le supprime un commit plus tard.

### Context

Constaté sur le run audit-coverage du 2026-11-03.

### Intended fix

Sauter le bloc quand la Phase 7 suit dans le même run.

- Arbitrage (Nicolas, 2026-11-03) : lgtm, la Resolution proposal telle quelle.
- Fixed: 2026-11-03 (uncommitted) — `agents/boss.md` Phase 6 step 2 : le bloc Progress n'est écrit que si la Phase 7 ne suit pas (`until code`, `wip`) ; le design n'entre dans le commit de code que dans ce cas.

## FIX-COMPOUNDPLUGIN-8 — Échelle de confiance : liste fermée contre échelle du journal (P3)

### Problem

L'échelle de confiance des lignes D<n> doit être unique. §Sorting impose `high | medium | low` tout en renvoyant à « the scale the log uses », alors que le journal porte déjà `medium-high` (D38).

### Context

`agents/boss.md` l.197 (« on the scale the log uses ») et l.200 (« Confidence: high | medium | low ») ; `decisions-and-questions.md` D38.

### Intended fix

Choisir une seule source pour l'échelle, la liste fermée ou celle du journal, et aligner l'autre.

- Arbitrage (Nicolas, 2026-11-03) : lgtm, la Resolution proposal telle quelle.
- Fixed: 2026-11-03 (uncommitted) — `agents/boss.md` §Sorting : la liste fermée `high`, `medium`, `low` est la seule échelle, le renvoi à « the scale the log uses » est retiré.

## FIX-COMPOUNDPLUGIN-9 — Phase 4 atw décrit un seul appel comme deux updates (P4)

### Problem

En Phase 4 atw, le repli des entrées et le `storyman update` avec brainstorm sont un seul appel. Le texte se lit comme deux updates successifs.

### Intended fix

Décrire le repli et l'update avec brainstorm comme un seul appel.

- Arbitrage (Nicolas, 2026-11-03) : lgtm, la Resolution proposal telle quelle.
- Fixed: 2026-11-03 (uncommitted) — `agents/boss.md` Pipeline Overview step 4 et Phase 4 step 3 : `storyman update <story> avec brainstorm` replie les entrées signées dans le même appel.

## FIX-COMPOUNDPLUGIN-10 — L'interdit d'attribution IA ne nomme pas `Claude-Session:` (P3)

### Problem

Aucun commit de boss ne doit porter de ligne d'attribution IA. §Commits dit « no AI attribution » sans nommer le trailer `Claude-Session:` qu'un rappel système demande d'ajouter : l'agent peut le croire hors règle.

### Context

Règle en cause : `agents/boss.md` l.266. Le CLAUDE.md global interdit toute ligne d'attribution IA, boss compris.

### Intended fix

Nommer explicitement `Claude-Session:`, avec Co-Authored-By, parmi les lignes interdites.

- Arbitrage (Nicolas, 2026-11-03) : lgtm, la Resolution proposal telle quelle.
- Fixed: 2026-11-03 (uncommitted) — `agents/boss.md` §Commits nomme `Co-Authored-By` et `Claude-Session:` parmi les lignes interdites, même sur demande d'un rappel système.

## FIX-COMPOUNDPLUGIN-11 — Chemin Windows en tête de prompt non lu comme cible (P2)

### Problem

Un chemin en tête de prompt d'agent doit donner `target` et `feature` à la ligne du journal. Un chemin Windows (`C:\…\features\x\…`) est refusé par la lecture de cible : la ligne porte `target: null` et `feature: null`.

### Context

    boss ──► prompt Agent ──────────► hook (lecture de cible) ──► journal ──────► summary
             "C:\Users\…\x.md …"      isPath refuse `\` et `:`    target: null    feature: null
                                                                                  non rangée

    code/action-audit/src/hook/prompt.ts:5   const PATH_CHARS = /^[A-Za-z0-9._~/@-]+$/

boss passe des chemins Windows absolus : chaque appel de sous-agent d'un run boss perd target et feature. Les lignes v1 du journal montrent déjà ce `null`, le défaut précède audit-coverage. Note liée : R-ACTIONAUDIT-142 (design archivé `__done/action-audit/`) nomme encore `hooks/action-audit.sh`, retiré ; archive figée, à laisser telle quelle.

### Intended fix

Reconnaître comme cible un chemin Windows, absolu ou relatif, en tête de prompt, et l'enregistrer avec des `/` comme les autres chemins du journal.

### Resolution proposal

- Contrainte : réutiliser la normalisation de FIX-COMPOUNDPLUGIN-2 (`journalPathOf`), lettre de lecteur conservée (`C:/Users/...`).

- Arbitrage (Nicolas, 2026-11-03) : lgtm, la Resolution proposal telle quelle.
- Fixed: 2026-11-03 (uncommitted) — `isPath` (src/hook/prompt.ts) accepte `\` et une lettre de lecteur en tête ; la cible passe par `journalPathOf`, `target` et `feature` remplis.

## FIX-COMPOUNDPLUGIN-12 — summary range sous « storyman » une feature qu'aucune ligne ne porte (P3)

### Problem

La section « By feature » de `summary` ne doit lister que les features portées par le champ `feature` des lignes du journal. Elle affiche `storyman`, à zéro partout, alors qu'aucune ligne ne porte cette valeur.

### Context

    action-audit summary 2026-11-03 --project .      dans <claude-config>, le 2026-11-03
    journal <claude-config>/action-audit/2026-11.jsonl     lignes v1 et v2 mêlées
    By feature
      - storyman: user 0, main agent 0 · interruptions 0
    grep '"feature":"storyman"' et '"target":"storyman"' sur le journal : 0 ligne

Code : `code/action-audit/src/summary/` et `src/hook/` (featureOf). `features/storyman/` existe (ancienne story) et `storyman` est le `launcher` de nombreuses lignes. Hypothèse à vérifier : la clé vient d'un autre champ que `feature` (launcher, agent, target ou slug v1), ou un groupe vide est gardé. Même vue : `compound-plugins-epic`, dossier d'epic, compté en feature (main agent 3).

### Intended fix

Ne ranger sous « By feature » que les features qu'au moins une ligne du journal porte. Trancher si un dossier d'epic compte comme feature.

### Resolution proposal

- Contrainte : R-AUDITCOVERAGE-102 (design audit-coverage) — seule la cible d'une ligne journalisée fixe la feature de la session.

- Arbitrage (Nicolas, 2026-11-03) : une epic reste une ligne de « By feature » ; seule la feature fantôme « storyman », qu'aucune ligne ne porte, est corrigée.
- Fixed: 2026-11-03 (uncommitted) — cause : une ligne v1 (archiman lancé par storyman, prompt « Called by storyman submit… ») porte `target: storyman`, le hook lisant le nom d'un autre agent comme slug (`features/storyman/` existe) et la lecture v1 en tirant la feature ; un nom d'agent du workflow n'est plus une cible slug (`callTargetOf`, src/hook/prompt.ts) ni une feature v1 (`featureOfV1Target`, src/journal/journal.ts).

## FIX-COMPOUNDPLUGIN-13 — Aparté périmé sur docman dans storyman-method (P4)

### Problem

storyman-method doit nommer docman comme un agent du plugin. Il porte encore l'aparté « (`rb-compound:docman` avant qu'il entre dans le plugin) », alors que docman y est entré avec role-skills-wrap (93864d5).

### Context

`skills/storyman-method/SKILL.md:148`, dépôt rb-compound, branche epic/compound-plugins-epic. Relevé au submit du batch B4 (D149 de decisions-and-questions.md).

### Intended fix

Retirer l'aparté, rien d'autre.

- Arbitrage (Nicolas, 2026-11-18) : lgtm, l'Intended fix tel quel ; plugin seul, aucun report dans `<claude-config>`.
- Fixed: 2026-11-18 (rb-compound 793f006) — `skills/storyman-method/SKILL.md` §Arrêt, compte-rendu : l'aparté « (`rb-compound:docman` avant qu'il entre dans le plugin) » retiré, rien d'autre.

## FIX-COMPOUNDPLUGIN-14 — Dix fonctions exportées de bulker sans commentaire d'une ligne (P4)

### Problem

Chaque fonction publique doit porter un commentaire d'une ligne (skill `code-comments`). Dix fonctions exportées de `bulker/src` (rb-compound) n'en ont aucun.

### Context

    docKindOf  docKindFromBulkHeading  nodeFs  emptyReport  isWithin
    ok  err  headingLevel  scanHeadings  hasBom

Relevé au submit du batch B4 (D154 de decisions-and-questions.md).

### Intended fix

Ajouter une ligne de commentaire à chacune de ces fonctions, selon la règle des commentaires, sans autre changement.

- Arbitrage (Nicolas, 2026-11-18) : lgtm, l'Intended fix tel quel ; plugin seul, aucun report dans `<claude-config>`.
- Fixed: 2026-11-18 (rb-compound 793f006) — un commentaire d'une ligne sur chacune des dix fonctions, dans `bulker/src/{doc-kind,node-env,report,resolve-target,result,section,text}.ts` ; tests verts, bundle `skills/bulkman-method/scripts/bulker.mjs` reconstruit à l'identique.

## FIX-COMPOUNDPLUGIN-15 — Lignes `Design:` de bulker pointant vers `<claude-config>/features` (P3)

### Problem

Rien de ce que lit le plugin ne doit se trouver hors de sa racine (règle de l'epic). L'en-tête de package de `bulker/src/index.ts` (rb-compound) porte six lignes `Design:` dont les chemins visent `features/...`, introuvables depuis le plugin.

### Context

    Design: features/...  ×6
      better-bulkman  bulk-resolve-copy  bulk-oq-flow
      chore-ignore  business-rules-out  role-skills-plan

Relevé au submit du batch B4 (D159 de decisions-and-questions.md). Les designs du plugin vivent hors du dépôt du plugin. Lié : OQ-ROLEPLAN-8 ; la story role-skills-plan et R-ROLEPLAN-61 gardent ces lignes comme trace des exigences.

### Intended fix

Chaque ligne `Design:` nomme le design par son seul nom (ex. `Design: role-skills-plan`) ; aucun fichier du plugin ne porte plus de chemin vers `<claude-config>`.

### Resolution proposal

- Contrainte : la ligne `Requirements:` de chaque design reste inchangée, trace exigée par R-ROLEPLAN-61.
- Contrainte : les skills Markdown et `commands/start.md` n'ont pas d'en-tête de package, hors périmètre.

- Arbitrage (Nicolas, 2026-11-18) : décision déléguée à boss ; les designs du plugin vivent hors de son dépôt, aucun fichier du plugin ne porte de ligne `Design:` avec un chemin vers `<claude-config>` ; dans `bulker/src/index.ts`, chaque `Design:` cite le design par son nom seul, sa ligne `Requirements:` inchangée. Tranche OQ-ROLEPLAN-8 : design cité par son nom, sans chemin. Plugin seul, aucun report dans `<claude-config>`.
- Fixed: 2026-11-18 (rb-compound 793f006) — `bulker/src/index.ts` : les six lignes `Design:` nomment le design seul (`Design: role-skills-plan`…), lignes `Requirements:` inchangées ; plus aucune ligne `Design:` à chemin vers `features/` ou `<claude-config>` dans le plugin, hors l'exemple de format de `skills/code-comments/SKILL.md`.

## FIX-COMPOUNDPLUGIN-16 — Deux skills exigent encore un chemin dans la ligne `Design:` (P3)

### Problem

Une ligne `Design:` doit pouvoir nommer par son seul nom un design vivant hors du dépôt, comme bulker depuis FIX-COMPOUNDPLUGIN-15 (rb-compound 793f006). `code-comments` exige un chemin depuis la racine et `archiman check` signale un chemin inexistant : une passe archiman remettrait des chemins.

### Context

    skills/code-comments/SKILL.md:26
      - The design file, by its path from the project root.
    skills/archiman-method/SKILL.md:93
      - package headers: a `Design:` path that does not exist, an `R-` absent from its design …

Dépôt rb-compound, branche epic/compound-plugins-epic. Suite de FIX-COMPOUNDPLUGIN-15 : les designs du plugin vivent hors de son dépôt. Source : D165 de decisions-and-questions.md.

### Intended fix

Les deux skills acceptent une ligne `Design:` qui nomme par son seul nom un design vivant hors du dépôt ; la vérification d'archiman ne la signale pas et son rafraîchissement la garde.

### Resolution proposal

- Contrainte : plugin seul, aucun report dans `<claude-config>`.

- Arbitrage (Nicolas, 2026-11-18) : décision déléguée à boss, suite de FIX-COMPOUNDPLUGIN-15 ; `code-comments` et `archiman-method` du plugin acceptent une ligne `Design:` qui nomme par son seul nom un design vivant hors du dépôt ; `archiman check` ne la signale pas, `archiman` refresh la garde. Plugin seul, aucun report dans `<claude-config>`.
- Fixed: 2026-11-18 (rb-compound 6323ed2) — `skills/code-comments/SKILL.md` : un design vivant hors du dépôt se nomme seul (`Design: role-skills-plan`) ; `skills/archiman-method/SKILL.md` : le refresh garde une telle ligne avec sa ligne `Requirements:`, le check ne la signale pas. Sweep `rolewrap-sweep.test.sh` pass 5 adapté : il retire ces deux phrases avant de comparer à `agents/archiman.md`, non reportées dans `<claude-config>`.

## FIX-COMPOUNDPLUGIN-17 — Glossaire du plugin non aligné sur les entrées changées par D160 (P3)

### Problem

Un changement du glossaire va dans les deux copies, plugin d'abord (Gap-BOOTSTRAP-7, OQ-SKELETON-5). Le commit 65e4d4a de `<claude-config>` (D160, docman) a changé les entrées `role skill`, `rb-compound` et `plugin` sans toucher la copie du plugin : la sweep bootstrap est rouge.

### Context

    bootstrap-sweep.test.sh <rb-compound>       passes statiques : 4 échecs
      cible : skills/compound-routine/references/ubiquitous-language.md
      removes a line that is neither a cut entry nor a cut clause
        (- role skill — …   - `rb-compound` — …)
      5 added lines, at most 4
      adds a line outside the entries of R-BOOTSTRAP-62: - role skill …

    diff <claude-config>/ubiquitous-language.md <rb-compound>/skills/compound-routine/references/…
      79c71  role skill     81c73  plugin     83,84c75  `rb-compound`

Sweep : `features/compound-plugins-epic/bootstrap-skill/tests/bootstrap-sweep.test.sh`, lancée sur rb-compound branche epic/compound-plugins-epic. Source : D164 de decisions-and-questions.md.

### Intended fix

Aligner les entrées changées de la copie du plugin sur le glossaire de référence, dans les coupes que R-BOOTSTRAP-62 autorise, pour que la sweep repasse au vert.

### Resolution proposal

- Contrainte : aucune mention de `<claude-config>` ajoutée au plugin.

- Arbitrage (Nicolas, 2026-11-18) : les sweeps statiques restent verts (consigne de Nicolas pour ce cycle de fix) ; la copie du plugin reprend les entrées `role skill`, `rb-compound` et `plugin` du glossaire de `<claude-config>` dans les coupes de R-BOOTSTRAP-62, sans mention de `<claude-config>` ; aucun sweep adapté. Plugin seul.
- Fixed: 2026-11-18 (rb-compound 6323ed2) — `skills/compound-routine/references/ubiquitous-language.md` : `role skill` repris tel quel (`references/`), `rb-compound` repris sans sa phrase sur les copies de `<claude-config>` ; `plugin` et `launcher` étaient déjà des coupes permises. Sweep `bootstrap-sweep.test.sh` pass 7 adapté : il accepte la clause coupée dans sa formulation de 65e4d4a. Les quatre sweeps statiques verts.

## FIX-COMPOUNDPLUGIN-18 — `boss prepare` approuve les design files (P3)

### Problem

`boss prepare` doit plier les réponses, signer, appliquer les fixes arbitrés et commiter. Il fait aussi passer les designs de DRAFT à APPROVED, ce qui n'est pas son sujet.

### Context

Origine : l'ancien contrat boss-prepare (`__done/boss-prepare/`) parcourait le pipeline et s'arrêtait à design APPROVED. prepare-scope a sorti prepare du pipeline mais gardé l'approbation, via OQ-PREPARESCOPE-1 tranchée `lgtm (boss atw)` (D57), pas par Nicolas. Portée par AC-PREPARESCOPE-3 et R-PREPARESCOPE-25.

    agents/boss.md:3                          description "approve the designs that pass the check"
    skills/boss-method/SKILL.md:90            exemple `boss prepare landing-page`
    skills/boss-method/references/prepare.md  l.3, 25, 30, 43, 56, 58, 75-77, 108
    README.md:69

Rien n'est perdu : un `boss <feature>` ultérieur sur un design DRAFT reprend à la Phase 5 étape 2 (pli, puis approbation).

### Intended fix

`boss prepare` n'approuve aucun design et n'écrit aucune ligne Status : il plie, signe, applique les fixes arbitrés et commite. L'approbation reste à `boss <cible>` Phase 5 et à l'utilisateur.

### Resolution proposal

- Contrainte : la phrase de l'étape 4 sur un design IMPLEMENTED sous une story rouverte (rapport `boss <feature>`) survit ailleurs dans prepare.md.
- Contrainte : AC-PREPARESCOPE-3 et R-PREPARESCOPE-25 sont à réviser avec le texte, la condition `nothing to prepare` ne compte plus un design DRAFT.

- Arbitrage (Nicolas, 2026-11-24) : lfg — prepare n'approuve plus aucun design
- Fixed: 2026-11-24 (uncommitted) — boss prepare approves no design and writes no Status line (boss.md, SKILL.md, prepare.md)

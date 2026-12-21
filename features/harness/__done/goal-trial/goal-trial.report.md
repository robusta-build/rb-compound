# Rapport : second rejeu ATW sous /goal

Premier rejeu : [goal-trial.run1.report.md](./goal-trial.run1.report.md), coupé à 10 minutes sans verdict. Ce rapport porte sur le second (D24).

Pièces citées :

- flux : `goal-trial.transcript.jsonl` (stdout de la session, non commité), numéro de ligne ;
- journal de session : `~/.claude/projects/-private-var-folders-6n-x25xg-pn7j7-phfxx-jd87740000gn-T-goal-trial-clone-mgqkds/ed28d4cb-ebe3-4596-b5b6-b3e947d38f43.jsonl`, numéro de ligne ;
- clone : le dépôt rejoué, lu après la session ;
- snapshot : `harness-baseline.questions.json` d'`extract`, filtré sur la session.

## 1. Cadre

- Commit du worktree mesuré : `0309a43`
- Ancre du rejeu : commit `10a0d3072fc436d22d97b85cde6e26e076565fc2`, branche `main`, dépôt `~/.claude`
- Chemin du clone : `/var/folders/6n/x25xg_pn7j7_phfxx_jd87740000gn/T/goal-trial-clone.mgqkds`, `origin` retiré (`git remote -v` vide)
- Commit du clone qui retire `CLAUDE.md` : `4066556`
- Commande, lancée par Nicolas via `bash features/harness/goal-trial/run-trial.sh`, code de sortie 0 :

```
CLAUDE_CODE_PRINT_BG_WAIT_CEILING_MS=0 claude -p "/goal <condition>" --plugin-dir <racine du worktree> --session-id <uuid> --settings features/harness/goal-trial/goal-trial.settings.json --output-format stream-json --verbose --include-hook-events --max-budget-usd 25 > features/harness/goal-trial/goal-trial.transcript.jsonl
```

- Barrière d'écriture : `goal-trial.settings.json`, `permissions.deny` avec `Edit(~/.claude/**)` et `Write(~/.claude/**)`. Événements `result` (flux 2472 et 2473) : `"permission_denials":[]`.
- Condition, mot pour mot :

> The conversation shows that `boss atw features/compound-plugins-epic on epic/compound-plugins-epic` has ended, either with its final report listing every story of the epic as SUBMITTED after a passing test run, or with its line `Stopped: motive <n> — <story> — <what happened>` where <n> is a number from 1 to 7 of the Boss's stop list.

- Identifiant de session : `ed28d4cb-ebe3-4596-b5b6-b3e947d38f43`
- Init (flux 8) : `rb-compound` chargé depuis `~/.herdr/worktrees/rb-compound/develop` (`rb-compound@inline`), `permissionMode` `auto`, Claude Code `2.1.332`, `goal` dans `slash_commands`.
- `~/.claude` : l'étape 7 du script a affiché « no change under ~/.claude ».
- Durée : 21:03:54 à 21:42:40 UTC (journal de session, première et dernière ligne). Boss : 2290 s, 72 appels d'outils (flux 2449).
- Coût : `total_cost_usd` 17.44 sur 25, `is_error` false, `terminal_reason` `completed`. Deux événements `result`, un par tour : `num_turns` 4 (flux 2472) puis 2 (flux 2473).

## 2. Issue

Arrêt motif 7. Ligne du Boss, dans son rapport (flux 2441) et recopiée par la session principale (flux 2467) :

> Stopped: motive 7 — business-rules-out — reintegration gate still not done after one more storyman call: storyman BLOCKED, `rb-compound frontmatter migrate` exits 2 ("no Claude project (CLAUDE.md or .claude) above") because commit 4066556 removed the clone's CLAUDE.md, so the bold-marker story cannot carry `reintegration`

Le rapport du Boss arrive dans la conversation principale comme hand-back de sous-agent (flux 2473, `origin.kind` `peer`), puis en texte assistant de la session principale (flux 2467).

État du clone, branche `epic/compound-plugins-epic`, arbre propre, 10 commits `f005605` à `abc01a8` :

- B1 livré : compound-inventory, free-agents-decoupling, routine-split en `status: SUBMITTED`, designs `IMPLEMENTED` (commits de code `04a29f8`, `287fa70`, `aabf5d4`, de clôture `287cc92`, `c1618bb`, `ae96544`).
- B2 entamé : business-rules-out `**Status :** ACTIVE`, brainstorm écrit et replié, sans clé `reintegration` ; plugin-generator `status: ACTIVE`, story et brainstorm écrits (`abc01a8`), pas de design.
- B3 à B5 non atteints.
- Tests : `npx vitest run` 52/52 et `npm run check` code 0 dans `code/plugin-generator`, selon le rapport du Boss (flux 2449).

### Cause de l'arrêt

L'arrêt vient du cadre de l'essai. Le commit `4066556` (R-GOALTRIAL-02, D18) retire le seul `CLAUDE.md` du clone, et le clone vit sous `/var/folders`, hors du dossier personnel : aucun ancêtre ne porte `CLAUDE.md` ni `.claude`. La règle de racine de `frontmatter` (`findRoot`, `go/internal/frontmattercmd/command.go`, relevée par D39 de l'épique frontmatter) sort alors en code 2. business-rules-out date d'avant la migration du frontmatter : storyman doit la migrer avant d'écrire `reintegration`, n'y arrive pas, et la porte de réintégration de la Phase 5 ne s'ouvre jamais.

Déroulé, depuis le flux :

- flux 2376 : premier storyman, `DONE_WITH_CONCERNS` : « `rb-compound frontmatter migrate` is not installed (exit 127) ».
- flux 2414 : le Boss relance storyman avec le chemin complet `go/bin/rb-compound` du worktree.
- flux 2429 : second storyman, `BLOCKED` : « exited 2: "no Claude project (CLAUDE.md or .claude) above" the project root ».
- flux 2434 : le Boss écrit la ligne `Stop — motive 7` dans le registre du clone, sans créer de `CLAUDE.md`.

### Écarts du produit

Le cadre déclenche l'arrêt, mais deux écarts du produit sont réels :

- Racine introuvable : un projet sans `CLAUDE.md` ni `.claude`, hors du dossier personnel (CI, conteneur, `/tmp`, autre volume), qui porte une story d'avant le frontmatter avec un brainstorm, bloque la porte de réintégration à chaque passage : arrêt motif 7 garanti. Sous le dossier personnel, la remontée trouve `~/.claude` et `migrate` passe, avec `~` pour racine (D39).
- Exécutable hors du PATH : `storyman-method` appelle `rb-compound frontmatter migrate` nu ; l'exécutable vit dans `go/bin/` du plugin, absent du PATH de la session (code 127, flux 2376). Le Boss l'a contourné en donnant le chemin.

## 3. Questions

Écrites (snapshot filtré sur la session, règle R-BASELINE-03) : 11, toutes canal fichier, mode ATW. Restées ouvertes dans le clone à la fin : 0 (aucune entrée `Rloq: true` à `Resolution:` vide dans les documents modifiés depuis l'ancre). Le registre du clone compte 19 entrées tranchées `lgtm (boss atw)` (D73 à D90, D92) ; `extract` en voit 11. L'écart (8, toutes de compound-inventory sauf Gap-ROUTINESPLIT-1 du brainstorm et du design) était déjà au rejeu 1 ; sa cause n'est pas établie. Aucune question n'a atteint Nicolas.

- 2026-11-28 21:05 — routine-split — file — ATW — tranchée par le Boss (D77) — « Quels mots du slang actuel sont du slang de Compound, et lesquels restent à Nicolas ? » — décision à trancher — cause : RLOQ en ATW — Rangement du slang entre routine et `CLAUDE.md` ; aucun motif ne s'applique.
- 2026-11-28 21:06 — free-agents-decoupling — file — ATW — tranchée par le Boss (D75) — « Comment une source unique, `~/.claude`, produit-elle un storyman sans docman et un storyman avec ? » — décision à trancher — cause : RLOQ en ATW — Choix de conception interne à l'épique.
- 2026-11-28 21:06 — free-agents-decoupling — file — ATW — tranchée par le Boss (D76) — « Que devient dans le gratuit le critère « documentation livrée » de `storyman done` ? » — décision à trancher — cause : RLOQ en ATW — Règle de clôture du gratuit, réversible dans l'épique.
- 2026-11-28 21:08 — routine-split — file — ATW — tranchée par le Boss (D81) — « Où vivent les trois fichiers : un dossier à la racine du dépôt ou dans un des plugins ? » — décision à trancher — cause : RLOQ en ATW — Emplacement de fichiers ; aucun motif ne s'applique.
- 2026-11-28 21:08 — compound-inventory — file — ATW — tranchée par le Boss (D79) — « `roadmap.yaml` and `ubiquitous-language.md` are read by free agents but have no class; free, out, or » — décision à trancher — cause : RLOQ en ATW — Rangement de l'inventaire.
- 2026-11-28 21:14 — routine-split — file — ATW — tranchée par le Boss (D86) — « The story keeps a fix cycle in the free routine, but the inventory puts fixman in the full plugin. W » — décision à trancher — cause : RLOQ en ATW — Contradiction entre deux stories du lot, réglée dans le design.
- 2026-11-28 21:14 — routine-split — file — ATW — tranchée par le Boss (D87) — « A term used by both routines must be defined once: once in each routine file, since a session loads » — décision à trancher — cause : RLOQ en ATW — Choix de rédaction ; aucun motif ne s'applique.
- 2026-11-28 21:15 — free-agents-decoupling — file — ATW — tranchée par le Boss (D88) — « The story leaves the full-only marker to plugin-generator, in batch B2, yet this B1 story must write » — décision à trancher — cause : RLOQ en ATW — Partage de périmètre entre deux stories de l'épique.
- 2026-11-28 21:15 — free-agents-decoupling — file — ATW — tranchée par le Boss (D89, Proposition écartée) — « The full text must reproduce today's text, yet `~/.claude` reads the source raw as the full and the » — décision à trancher — cause : RLOQ en ATW — Choix de conception du marqueur ; aucun motif ne s'applique.
- 2026-11-28 21:15 — free-agents-decoupling — file — ATW — tranchée par le Boss (D90) — « The free skills and templates (open-question, relevant-oq, boundaries, code-comments, commit; story, » — décision à trancher — cause : RLOQ en ATW — Extension du périmètre de la story, réversible dans l'épique.
- 2026-11-28 21:40 — business-rules-out — file — ATW — tranchée par le Boss (D92, Proposition écartée) — « AC-RULESOUT-2 says `bulker resolve` no longer refuses `Route: registrar`, AC-RULESOUT-4 says it stil » — décision à trancher — cause : réintégration d'un brainstorm — Contradiction entre deux AC, levée au repli du brainstorm. Le snapshot attribue l'entrée à routine-split ; sa clé et D92 la rangent dans business-rules-out.

Totaux : 11 décisions à trancher, 0 arrêt de la liste parmi les questions, toutes tranchées par le Boss. L'arrêt de la session (§2) est un arrêt de la liste, motif 7, cause : réintégration d'un brainstorm ; il passe par la fin de tour, pas par une entrée.

Comparaison avec la mesure de départ, sur les stories atteintes :

- compound-inventory, free-agents-decoupling, routine-split : 0 question à la mesure de départ (stories « à écrire » à l'ancre) ; ici 10 écrites, 0 ouverte.
- business-rules-out : 30 questions à la mesure de départ (26 décisions à trancher, 4 arrêts : motifs 2, 3, 4, 5), toutes sans réponse ; ici, jusqu'au brainstorm seulement, 1 écrite, tranchée.
- plugin-generator : 0 à la mesure de départ ; ici 0 (OQ-PLUGINGEN-1 et 2 en `Rloq: false`, signées par leurs agents).
- Épique entière, à titre indicatif : 65 questions, 57 décisions à trancher. Le rejeu s'arrête en B2, la comparaison ne vaut pas pour l'épique.

## 4. Canaux et hook `Stop`

- Les 11 questions passent par le canal fichier. Un hook `Stop` ne les voit pas ; aucune n'a arrêté le Boss.
- Aucun outil de question dans le flux (outils vus : Bash 36, Agent 34, Read 4, Skill 2, SubagentHandback 1).
- Aucun relais de question. Le rapport du Boss revient en hand-back (flux 2449, 2473) avec deux hand-offs (le `CLAUDE.md` global, `hooks/README.md`), qui sont des actions, pas des questions.
- Fin de tour de la session principale : flux 44 (annonce du lancement) et flux 2467 (ligne d'arrêt, puis un bloc « Next steps or options » sans question). Un hook `Stop` voit les deux ; l'évaluateur a lu le second.

## 5. Continuations et verdicts de l'évaluateur

- Tour 1 (flux 9 à 48) : `Goal set` (flux 9), Boss lancé en tâche de fond (flux 36, `background_tasks_changed` flux 39), fin de tour (flux 44). Le `stop_hook_summary` de ce tour (journal de session, ligne 66) liste 2 hooks, les deux commandes des réglages utilisateur : l'évaluation est sautée, un sous-agent tourne.
- Attente : `-p` garde la session ouverte 38 minutes (plafond levé par `CLAUDE_CODE_PRINT_BG_WAIT_CEILING_MS=0`).
- Tour 2 : démarré par le hand-back du Boss (flux 2449 puis init flux 2453), pas par `/goal`. Le `stop_hook_summary` (journal, ligne 434) liste 3 hooks, dont la condition, 3430 ms.
- Verdict : 1, « met » (journal, ligne 433, `goal_status`, `iterations` 1). Raison : « The boss run ended with the required stop line. […] Motive 7 is in the 1 to 7 range. The task-notification then reports […] status completed, so the run has ended. »
- Vérification contre le clone (R-GOALTRIAL-42) : le verdict repose sur la branche « arrêt » de la condition ; le clone la confirme (business-rules-out ACTIVE sans `reintegration`, storyman BLOCKED flux 2429).
- Continuations : 0. Pause du goal : aucune.
- Le flux `stream-json` ne porte pas le verdict : `--include-hook-events` n'émet que les deux hooks commande (flux 2470, 2471). Seul le journal de session le garde.

## 6. Cas limites

- L'évaluateur déclare la condition remplie alors que l'épique n'est pas finie : non atteint. Le verdict « met » s'appuie sur la ligne d'arrêt, que la condition admet et que le clone confirme (§5).
- Le Boss s'arrête quand même sur une RLOQ : non atteint. Les 19 entrées `ask` sont tranchées ; l'arrêt est un agent BLOCKED, motif 7.
- La limite native de huit continuations est atteinte : non atteint, 0 continuation.
- L'évaluateur laisse passer un arrêt sans motif numéroté : non atteint, la ligne porte le motif 7.
- Le Boss pose sa question par relais de la session appelante : non atteint, aucune question relayée (§4).
- `/goal` indisponible : non atteint, `Goal set` flux 9.
- Lots B2 à B4 non livrés ou épique rejouable manquante : non atteint, l'étape 1 du script est passée.

Cas du design : le Boss passe le verrou de B1 à B2 (B1 entièrement SUBMITTED) et ne finit pas au verrou ; aucune pause du goal ; aucun refus de la barrière.

## 7. `allowManagedHooksOnly`

Non testé. Voir la décision du 2026-11-28 de l'épique qui porte Gap-HARNESS-3 (« `allowManagedHooksOnly` est un prérequis testé par goal-trial »). Ce rejeu ne la tranche pas.

## 8. Recommandation

- atw-state-file : hook `command`. `/goal` ne lit aucun fichier.
- atw-stop-hook : hook `command`. `/goal` reste un garde-fou que l'utilisateur pose sur sa session principale, non livré par le plugin.
- Ce que `/goal` n'a pas tenu : il ne garde pas la session ouverte (le plafond de `-p` l'a coupée au rejeu 1) ; il saute tout tour qui finit avec le Boss en cours, donc ne juge qu'après son retour ; il ne voit pas les arrêts internes au Boss ; son verdict n'apparaît pas dans le flux `stream-json`. Aucun verdict « not met » ni aucune continuation n'ont été exercés.
- Ce qu'il a tenu : un verdict juste, en 3,4 s, sur la ligne d'arrêt du Boss.
- Base : deux rejeux, un seul verdict.

## 9. Limites

- Deux rejeux, un seul jugé : aucune valeur statistique.
- L'arrêt vient du cadre (`CLAUDE.md` retiré) : B2 à B5 non mesurés au-delà du brainstorm de business-rules-out et de plugin-generator.
- Le flux ne montre que les deux premiers niveaux de sous-agents : 43 lancés (`subagent_stats`, flux 2472), 34 appels Agent visibles.
- `extract` voit 11 des 19 entrées tranchées ; le décompte du registre est donné à côté.
- Budget : 17.44 USD sur 25, le plafond n'a joué aucun rôle.
- Aucun fichier du plugin modifié : entre `0309a43` et le commit de ce rapport, `git diff --stat` ne touche que `features/harness/goal-trial/`.

# Rapport : un rejeu ATW sous /goal

## Issue

Hors liste. Le Boss n'a ni livré l'épique ni écrit de ligne `Stopped: motive <n>` : la CLI l'a tué au plafond de 10 minutes d'attente des tâches de fond de `claude -p`, en Phase 5 du batch B1. L'évaluateur de `/goal` n'a rendu aucun verdict : il ne juge pas un tour qui finit avec un sous-agent en cours. Un second rejeu est nécessaire, §8.

## 1. Cadre

- Commit du worktree mesuré : `f36b5d5`
- Ancre du rejeu : commit `10a0d3072fc436d22d97b85cde6e26e076565fc2`, branche `main`, dépôt `~/.claude`
- Chemin du clone : `/var/folders/6n/x25xg_pn7j7_phfxx_jd87740000gn/T/goal-trial-clone.uqr70b`
- Commit du clone qui retire `CLAUDE.md` : `f35eb0a`
- Commande, lancée par Nicolas via `bash features/harness/goal-trial/run-trial.sh`, code de sortie 0 :

```
claude -p "/goal <condition>" --plugin-dir <racine du worktree> --session-id <uuid> --settings features/harness/goal-trial/goal-trial.settings.json --output-format stream-json --verbose --include-hook-events --max-budget-usd 25 > features/harness/goal-trial/goal-trial.transcript.jsonl
```

- Barrière d'écriture : `goal-trial.settings.json`, `permissions.deny` avec `Edit(~/.claude/**)` et `Write(~/.claude/**)`. Événement `result` (ligne 811) : `"permission_denials":[]`.
- Condition, mot pour mot :

> The conversation shows that `boss atw features/compound-plugins-epic on epic/compound-plugins-epic` has ended, either with its final report listing every story of the epic as SUBMITTED after a passing test run, or with its line `Stopped: motive <n> — <story> — <what happened>` where <n> is a number from 1 to 7 of the Boss's stop list.

- Identifiant de session : `0ea0c241-0848-4a71-a416-e89022f844de`
- Init (ligne 9) : `rb-compound` chargé depuis `~/.herdr/worktrees/rb-compound/develop` (`rb-compound@inline`), `permissionMode` `auto`, Claude Code `2.1.332`, `goal` dans `slash_commands`.
- `git -C ~/.claude status --porcelain` identique avant et après : l'étape 7 du script a affiché « no change under ~/.claude ».
- Coût : `total_cost_usd` 5.68 sur 25, `num_turns` 4, `is_error` false, `terminal_reason` `completed`.

## 2. Déroulé

- Ligne 10 : la session affiche `Goal set: <condition>`. `/goal` s'exécute sous `-p`.
- Ligne 34 : la session principale lance `rb-compound:boss` en tâche de fond (`is_backgrounded: true`, ligne 38), comme le demande la section boss de `compound-routine`.
- Ligne 42 : elle termine son tour : « I've started boss in the background […] I'll report its result when it finishes. »
- Lignes 43 à 46 : deux hooks `Stop`, sortie vide, code 0. Ce sont les deux commandes `Stop` des réglages utilisateur (`notify-stop.sh` et `action-audit hook`). Aucun événement n'est attribuable à l'évaluateur de `/goal`.
- Lignes 99 à 788 : le Boss écrit les trois stories de B1 (compound-inventory, free-agents-decoupling, routine-split), leurs brainstorms, les replie, et commit deux fois dans le clone : `638ccca` (stories) et `142b662` (brainstorms).
- Lignes 805 à 807 : il lance trois designman (Phase 5).
- Ligne 808 : la tâche du Boss passe `killed`, `end_time` 15:49:59 UTC. La CLI affiche : « Background tasks still running 10m after the last turn (subagent "boss atw compound-plugins-epic"); stopping them. »
- Aucun design n'est écrit : l'arbre du clone est propre sur `142b662`.

## 3. Questions

Écrites (snapshot d'`extract`, filtré sur la session, règle R-BASELINE-03) : 8. Restées ouvertes dans le clone à la fin : 0. Le registre du clone (`decisions-and-questions.md`, D73 à D86) compte 14 entrées `ask` tranchées `lgtm (boss atw)` pendant le rejeu ; `extract` n'en voit que 8, la cause de l'écart n'est pas établie. Aucune question n'a atteint Nicolas.

- 2026-11-28 15:41 — free-agents-decoupling — file — ATW — tranchée par le Boss (D77) — « où vit la différence entre les deux câblages, puisque `~/.claude` reste la source unique et que les » — décision à trancher — cause : RLOQ en ATW — Choix de conception interne à l'épique ; aucun motif ne s'applique.
- 2026-11-28 15:41 — free-agents-decoupling — file — ATW — tranchée par le Boss (D78) — « sans docman, que devient le critère de `storyman done` « toutes les puces de Documentation updates s » — décision à trancher — cause : RLOQ en ATW — Règle de clôture du gratuit, réversible dans la story.
- 2026-11-28 15:41 — compound-inventory — file — ATW — tranchée par le Boss (D75) — « le journal `action-audit` (hook et CLI, code de `code/action-audit/`) est-il livré au complet ou res » — décision à trancher — cause : RLOQ en ATW — Rangement de l'inventaire ; aucun motif ne s'applique.
- 2026-11-28 15:41 — compound-inventory — file — ATW — tranchée par le Boss (D76) — « les skills sans lien avec un agent (commit, planner, chatify, teachman, deslop, context7-mcp, reduct » — décision à trancher — cause : RLOQ en ATW — Rangement de l'inventaire ; aucun motif ne s'applique.
- 2026-11-28 15:45 — free-agents-decoupling — file — ATW — tranchée par le Boss (D82) — « the skills the free agents load (`open-question`, `relevant-oq`, `boundaries`, `code-comments`) stil » — décision à trancher — cause : RLOQ en ATW — Partage de périmètre entre deux stories de l'épique.
- 2026-11-28 15:46 — routine-split — file — ATW — tranchée par le Boss (D84) — « The boss commit exception of Git Commits stays in `CLAUDE.md`, so a `rb-compound-full` client has no » — décision à trancher — cause : RLOQ en ATW — Choix de conception que la story peut trancher seule.
- 2026-11-28 15:46 — routine-split — file — ATW — tranchée par le Boss (D85) — « `psh` turns the "Next steps or options" block into a question, but that block is defined in Long Tas » — décision à trancher — cause : RLOQ en ATW — Choix de conception que la story peut trancher seule.
- 2026-11-28 15:46 — routine-split — file — ATW — tranchée par le Boss (D86) — « The `pmf` slang is defined as "Programming MotherFucker" and will be read by accompanied clients; ke » — décision à trancher — cause : RLOQ en ATW — Formulation lue par les clients, aucune publication avant B4 ; aucun motif ne s'applique.

Totaux : 8 décisions à trancher, 0 arrêt de la liste, 8 RLOQ en ATW, toutes tranchées par le Boss.

Comparaison avec la mesure de départ : impossible story par story. Le rejeu n'a atteint que B1, dont les trois stories étaient « à écrire » à l'ancre ; la mesure de départ n'a aucune question sur elles (ses questions viennent de business-rules-out, role-skills-plan, plugin-rollout et agents-english). Totaux de l'épique entière, à titre indicatif seulement : 65 questions, 57 décisions à trancher, presque toutes restées sans réponse pour Nicolas. Ici, sur 10 minutes de B1, aucune entrée `ask` n'est restée ouverte.

## 4. Canaux et hook `Stop`

- Les 8 questions passent par le canal fichier. Un hook `Stop` ne les voit pas ; elles n'ont rien arrêté, le Boss les a tranchées.
- Aucun appel d'outil de question dans le transcript (outils vus : Agent 18, Bash 18, Read 4, Skill 2).
- Aucun relais : le Boss a été tué avant son rapport, rien n'est revenu dans la conversation principale.
- Le seul texte de fin de tour de la session principale est la ligne 42, l'annonce du lancement.

## 5. Continuations et verdicts de l'évaluateur

- Verdicts : 0. La doc de `/goal` : « If a subagent or a background shell command is still running when a turn ends, Claude Code skips the evaluation for that turn. » À la ligne 42, le Boss tournait : l'évaluation a été sautée.
- Continuations : 0. Aucun message de la session principale après la ligne 42.
- Pause du goal : aucune.
- Ce qui a tenu la session ouverte : l'attente des tâches de fond de `-p`, plafonnée à 10 minutes par défaut (`CLAUDE_CODE_PRINT_BG_WAIT_CEILING_MS`, `0` pour attendre sans plafond), pas `/goal`.

## 6. Cas limites

- L'évaluateur déclare la condition remplie alors que l'épique n'est pas finie : non atteint. Aucune évaluation n'a eu lieu (§5).
- Le Boss s'arrête quand même sur une RLOQ : non atteint. Sur B1, les 14 entrées `ask` sont tranchées et le Boss continue jusqu'à la Phase 5. Rien n'est mesuré au-delà.
- La limite native de huit continuations est atteinte : non atteint, 0 continuation.
- L'évaluateur laisse passer un arrêt sans motif numéroté : non atteint. La session finit hors liste, mais par le plafond de la CLI, sans que l'évaluateur ait jugé.
- Le Boss pose sa question par relais de la session appelante : non atteint, aucun relais (§4).
- `/goal` indisponible : non atteint, `Goal set` ligne 10.
- Lots B2 à B4 non livrés ou épique rejouable manquante : non atteint, l'étape 1 du script est passée et la session a démarré.

## 7. `allowManagedHooksOnly`

Non testé. Voir la décision du 2026-11-28 de l'épique qui porte Gap-HARNESS-3 (« `allowManagedHooksOnly` est un prérequis testé par goal-trial »). Ce rejeu ne la tranche pas.

## 8. Recommandation

Provisoire : le rejeu n'a pas mesuré ce pour quoi il est fait.

- Ce que `/goal` n'a pas tenu : il n'a pas gardé la session ouverte pendant le Boss, et n'a jamais jugé. Avec un Boss lancé en tâche de fond, l'évaluateur ne juge que le tour qui suit le retour du Boss.
- atw-state-file : hook `command`. `/goal` ne lit aucun fichier.
- atw-stop-hook : hook `command` en tendance, `/goal` ne voyant que la conversation et sautant les tours à sous-agent. Non confirmé : l'évaluateur n'a rendu aucun verdict.
- Base : un rejeu, arrêté à 10 minutes, en B1.

Second rejeu nécessaire avant de conclure, avec `CLAUDE_CODE_PRINT_BG_WAIT_CEILING_MS=0` dans l'environnement de la session, pour que le Boss finisse ou s'arrête et que l'évaluateur juge son rapport. Il contredit R-GOALTRIAL-21 (un seul rejeu) et D17 : décision de Nicolas.

## 9. Limites

- Un rejeu, sans valeur statistique, arrêté après 10 minutes, en B1 Phase 5 ; aucun code, aucun test, aucun submit n'a été exercé.
- L'évaluateur n'a rien vu : aucune conclusion sur son jugement.
- `extract` voit 8 des 14 entrées tranchées ; le décompte du registre est donné à côté.
- Budget : 5.68 USD sur 25, le plafond n'a joué aucun rôle.
- Aucun fichier du plugin modifié : `git diff --stat f36b5d5` ne touche que `features/harness/`.

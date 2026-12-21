# Brainstorm : Un hook d'arrêt renvoie le Boss au travail tant qu'il n'a pas de motif de la liste

**Date:** 2026-11-28
**Participants:** bsman (autonomous)
**Infix :** ATWSTOPHOOK
**Source:** [atw-stop-hook.story.md](atw-stop-hook.story.md)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Decision (autonomous):** for review.

Champs de payload vérifiés contre la documentation Claude Code des hooks (https://code.claude.com/docs/en/hooks.md, lue le 2026-11-28) :

- Vérifiés : `hook_event_name`, `cwd`, `session_id`, `agent_id` et `agent_type` (présents dans un sous-agent ; `agent_type` d'un sous-agent de plugin = identifiant préfixé, `rb-compound:boss`) ; `Stop` et `SubagentStop` : `stop_hook_active`, `last_assistant_message`, `background_tasks` (entrées `id`, `type`, `status`, `description`, `agent_type`), `session_crons` ; `SubagentStop` : `agent_transcript_path` ; sortie `{ "decision": "block", "reason" }` ou exit 2 avec stderr ; `PreToolUse` : `tool_name`, `tool_input`, sortie `hookSpecificOutput.permissionDecision: "deny"` avec `permissionDecisionReason` (les anciens `decision` et `reason` sont dépréciés pour cet événement) ; nom de l'outil de question : `AskUserQuestion`, matcher possible ; les hooks de plugin tournent aussi dans les sous-agents ; `CLAUDE_PLUGIN_ROOT` exporté au processus du hook ; plafond natif de 8 continuations consécutives, remis à zéro à chaque appel d'outil.
- Vérifié, et qui change l'AC-6 : depuis Claude Code 2.1.271, un sous-agent rend son rapport par l'outil `SubagentHandback`. `last_assistant_message` de `SubagentStop` ne porte alors que le texte de clôture, pas le rapport ; le rapport est `tool_input.message` d'un `PreToolUse` sur `SubagentHandback`.
- Non vérifié : si `stop_hook_active` reste `true` quand le Boss a travaillé (appels d'outil) entre deux relances ; la valeur exacte de `agent_type` du Boss en `SubagentStop` (la doc donne la forme, pas l'exemple) ; `allowManagedHooksOnly` (goal-trial ne l'a pas testé, Gap-HARNESS-3 de l'épique harness).

---

## Challenge des critères d'acceptation

Verdict par AC :

- AC-ATWSTOPHOOK-1 : testable, suffisant, langage métier. Une précision utile : « n'écrit aucun fichier » couvre aussi le verrou ; le hook ne prend le verrou que s'il écrit.
- AC-ATWSTOPHOOK-2 : testable. « Compte une relance par `Bump` » ne dit pas si un sous-agent bloqué consomme le même budget que le Boss (voir OQ-ATWSTOPHOOK-8). La raison doit nommer la commande avec son chemin complet : le binaire n'est pas sur le PATH de la session (goal-trial §2).
- AC-ATWSTOPHOOK-3 : testable. Il manque qui est « le Boss » : le Boss est un sous-agent, il finit par `SubagentStop`, pas par `Stop` ; la session principale finit par `Stop`. À dire dans l'AC (Gap-ATWSTOPHOOK-7).
- AC-ATWSTOPHOOK-4 : testable. « Tour qui attend un sous-agent en arrière-plan » se lit `background_tasks` non vide ; la remise à zéro dépend de `stop_hook_active`, dont la persistance n'est pas vérifiée. Le plafond natif de 8 continuations (budget de 3 < 8) ne gêne pas.
- AC-ATWSTOPHOOK-5 : testable. Suffisant pour la session principale. Le Boss n'a pas l'outil de question dans sa liste `tools` : le refus joue surtout pour la session principale.
- AC-ATWSTOPHOOK-6 : pas suffisant en l'état. « Finir sans statut » suppose de lire le rapport, qui n'est pas dans `SubagentStop` quand le sous-agent rend par `SubagentHandback` (Gap-ATWSTOPHOOK-6). Il ne dit pas non plus quels sous-agents sont liés (Gap-ATWSTOPHOOK-7).
- AC-ATWSTOPHOOK-7 : testable, mais cinq clauses en un seul AC ; storyman peut les scinder.

Cas limites métier proposés à storyman :

- Given un sous-agent d'une autre origine que Compound (Explore, un agent de l'utilisateur) lancé dans le worktree pendant un run Enforced, When il finit sans ligne `Status:`, Then il passe : seules les consignes de Compound portent le contrat de statut.
- Given un sous-agent lancé sans `Mode: atw` (défaut de lancement, `atw.md` §Sub-agent contract), When il finit sans `Status:`, Then il n'est ni relancé ni compté : le hook ne sait pas le mode du lancement, donc il ne bloque qu'une fois (`stop_hook_active` à `true` passe).
- Given un fichier d'état Enforced resté d'un run interrompu, sans arrêt ni `finished`, When l'utilisateur ouvre une session ordinaire dans ce worktree, Then le hook la renvoie au travail au plus 3 fois, écrit l'arrêt motif 7, puis laisse passer (Gap-ATWSTOPHOOK-9).
- Given le Boss en arrière-plan et la session principale qui finit son tour, When `background_tasks` contient le Boss, Then le tour passe sans relance et sans décompte (déjà AC-4, à garder en test du rejeu).
- Given le Boss qui a écrit un arrêt valide puis appelle l'outil de question, When le hook voit l'arrêt, Then l'outil passe ; Given le Boss relancé par `reset` ou `write` qui efface l'arrêt, Then l'outil est de nouveau refusé.
- Given deux sessions du même worktree (le Boss et un sous-agent) qui finissent en même temps, When les deux écrivent le compteur, Then le verrou de `Update` les ordonne et aucune relance n'est perdue.

---

## 1. Rôle du produit

Problème : en ATW, rien n'empêche le Boss de finir son tour par une question.

Décision (autonome) : le hook est un garde déterministe, le sous-commande `hook` du binaire Go. Il lit le fichier d'état et renvoie au travail. Il n'est pas un juge de contenu : il valide un numéro de 1 à 7 et un détail non vide, jamais la pertinence du motif. Il n'est pas non plus un remplaçant de la consigne : le prompt (stop-list, atw) reste la première ligne de défense.

Rationale : la baseline a montré qu'environ 5 % des questions passent par la fin de tour ; le hook ferme ce canal, la consigne ferme les autres.

---

## 2. Public cible

Décision (autonome) : Nicolas, qui lance `boss atw` et ne veut pas être sollicité ; secondairement le Boss et ses sous-agents, lecteurs de la raison du refus. La raison est un prompt : courte, elle nomme la liste fermée, la commande avec son chemin complet et le numéro à poser.

Rationale : la qualité de la raison décide si le Boss sort du refus ou boucle.

---

## 3. Problème central

Problème : le Boss finit par « je continue ? » ou une question en fin de tour, sur des décisions qu'il peut trancher.

Décision (autonome) : empêcher l'arrêt sans motif de la liste, sur trois événements (`Stop`, `SubagentStop`, `PreToolUse` de l'outil de question), avec un budget de relances qui garantit la sortie.

Rationale : un hook qui bloque sans sortie transforme une question inutile en boucle ; le budget (motif 7) borne le coût.

---

## 4. Proposition de valeur

Décision (autonome) : l'application est mécanique et sans modèle : un `/goal` ne lit aucun fichier, saute les tours qui finissent avec un sous-agent en cours et ne voit pas les arrêts internes (goal-trial §8). Un hook `command` tient là où `/goal` ne tient pas.

Rationale : recommandation du rapport goal-trial, reprise telle quelle.

---

## 5. Périmètre fonctionnel

Dans : branches `Stop`, `SubagentStop`, `PreToolUse` (matcher `AskUserQuestion`) du sous-commande `hook` ; validation du motif ; décompte et remise à zéro des relances ; sortie sur budget épuisé ; trois entrées dans `hooks/hooks.json`.

Hors : le texte de la liste et des statuts (prompt) ; `SubagentStart` et `PermissionDenied` (run-report, permission-guard) ; toute écriture du JSON à la main ; une nouvelle commande de `harness` ; la remise à zéro par un autre chemin que `StateStore.Update`.

Décision (autonome) : ce périmètre. Le hook ne touche pas la branche `SessionStart` existante.

Rationale : une story, un sous-commande, un écrivain du fichier.

---

## 6. Fonctionnalités principales

Flux de décision, commun aux trois événements :

```
  event JSON (stdin)
        │
        ↓
  Open(cwd) ── no repo ─────────────→ let through
        │
  Read ── ErrAbsent ────────────────→ let through, no file written
        │  unreadable ──────────────→ let through, one line on stderr
        │
  Enforced? ── no ──────────────────→ let through
        │
        ↓
  branch by hook_event_name
```

### Fonctionnalité : garde de fin de tour (Stop, SubagentStop du Boss)

Capacité : si `background_tasks` est non vide, passe sans compter. Si un arrêt valide est écrit, passe. Sinon `Bump` ; sur `ErrBudgetExhausted`, écrit l'arrêt motif 7 « budget de relances épuisé » et passe ; sinon bloque avec la raison. Quand `stop_hook_active` est `false`, remet `counters.hookRelaunches` à zéro par `StateStore.Update`, avant de décider (décision retenue, Gap-ATWSTOPHOOK-5).

Critères d'acceptation : AC-ATWSTOPHOOK-2, -3, -4 (verdict ci-dessus).
- Proposé à storyman : Given le Boss qui travaille entre deux relances, When il tente de s'arrêter, Then le décompte compte des relances consécutives sans travail ; si `stop_hook_active` reste `true` après du travail, le budget de 3 s'épuise sur la durée d'une épique (risque nommé, à mesurer au rejeu).

Approche de test : tests unitaires Go du sous-commande, un fichier d'état en `t.TempDir()` et un JSON d'événement par cas (absent, libre, `Enforced` sans arrêt, avec arrêt valide, avec arrêt invalide, budget à la limite, `background_tasks` non vide) ; test de bout en bout par le binaire sur le worktree d'un dépôt jetable.

---

### Fonctionnalité : refus de l'outil de question (PreToolUse)

Capacité : sur `AskUserQuestion`, état `Enforced`, refuse avec `permissionDecision: "deny"` et une raison qui renvoie à la décision et au registre ; laisse passer quand un arrêt valide existe.

Critères d'acceptation : AC-ATWSTOPHOOK-5.
- Proposé à storyman : Given un état `Enforced` et le Boss lancé en `--agent` de la session, When il appelle l'outil de question avec un arrêt valide, Then l'appel passe vers le téléphone ; sans arrêt, il est refusé.

Approche de test : un test unitaire par couple (état, arrêt) ; vérifier le format de sortie contre la doc (champ `hookSpecificOutput`, non le `decision` déprécié).

---

### Fonctionnalité : contrat de statut des sous-agents

Capacité : un sous-agent de Compound qui rend sans l'un des quatre statuts est renvoyé à son travail. Le statut se lit dans le rapport rendu : `tool_input.message` d'un `PreToolUse` sur `SubagentHandback`, ou `last_assistant_message` pour un sous-agent sans cet outil.

Critères d'acceptation : AC-ATWSTOPHOOK-6 (insuffisant : Gap-ATWSTOPHOOK-6 et -7).

Approche de test : un JSON `SubagentStop` et un JSON `PreToolUse` `SubagentHandback` par cas (statut valide, `Status: done`, ligne blanche avant `Status:`, sous-agent hors Compound).

---

### Fonctionnalité : portabilité et état dégradé

Capacité : sans shell, sans dépendance hors du binaire, état illisible : exit 0 et une ligne sur stderr (l'exit 1 ne bloque pas non plus, mais exit 0 évite le bruit).

Critères d'acceptation : AC-ATWSTOPHOOK-1, AC-ATWSTOPHOOK-7.

Approche de test : tests Go sur les trois systèmes en CI ; un rejeu de l'épique `compound-plugins-epic` de goal-trial, avec comptage des arrêts hors liste et des relances.

---

## 7. Cas limites critiques

Voir la section de challenge. Les plus coûteux : le rapport de `SubagentHandback` absent de `SubagentStop` ; le fichier d'état périmé qui capture une session ordinaire ; un sous-agent hors Compound lié par le contrat de statut.

Décision (autonome) : les trois sont portés au challenge et aux entrées ci-dessous.

Rationale : chacun produit une boucle ou un blocage visible de Nicolas.

---

## 8. Contraintes non fonctionnelles

- Sécurité : le hook n'écrit que par `StateStore.Update` ; aucun secret dans `detail` (README harness). Aucune lecture hors du worktree.
- Performance : un hook sur chaque fin de tour et chaque appel de l'outil de question : lecture d'un petit JSON, bien sous le `timeout` ; le verrou de 2 secondes borne l'attente.
- Coût : nul, pas de modèle.
- Portabilité : binaire Go lancé sans shell, `CLAUDE_PLUGIN_ROOT` pour le chemin de la commande de la raison, `filepath` partout.

Décision (autonome) : `timeout` de 10 secondes dans `hooks.json`, comme `SessionStart`.

Rationale : cohérence avec l'existant ; lecture et écriture atomique tiennent largement.

---

## 9. Dépendances externes

- Claude Code : payloads et sorties vérifiés plus haut ; la forme de `SubagentHandback` exige 2.1.271 ou plus. En dessous, `last_assistant_message` porte le rapport.
- `internal/harness` (atw-state-file, SUBMITTED) : `Open`, `Read`, `Stop`, `Bump`, `Update`, `Enforced`.
- Prompt : stop-list, atw-instructions (la raison nomme la commande `rb-compound harness stop`).
- `allowManagedHooksOnly` : non testé ; si un poste l'active, les hooks d'un plugin ne tournent pas (Gap-HARNESS-3 de l'épique harness, hors story).

Décision (autonome) : le hook ne détecte pas la version de Claude Code ; il lit l'événement tel qu'il vient.

Rationale : les deux formes de rapport sont prises en charge sans test de version.

---

## 10. Risques majeurs

- Boucle de relance : bornée par le budget de 3 et le plafond natif de 8.
- Budget épuisé sur la durée d'une épique si `stop_hook_active` ne revient jamais à `false` : atténué par la remise à zéro, risque vérifié au rejeu.
- Blocage d'une session ordinaire par un état périmé : borné à 3 relances (Gap-ATWSTOPHOOK-9).
- Confusion du Boss entre `Stop` et `SubagentStop` : la raison dit quoi poser et avec quelle commande.
- Adoption : un poste en `allowManagedHooksOnly` ne voit jamais le hook ; sans signal visible, l'ATW retombe sur la seule consigne.

Décision (autonome) : accepter ces risques, tous bornés, sans mécanisme de détection d'un hook désactivé.

Rationale : goal-trial ne l'a pas testé ; le prochain rejeu de l'épique dit si les arrêts hors liste reviennent.

---

## 11. Frontières

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: the packages of the plugin binary.

  Claude Code ──(CLI: hook JSON on stdin)──→ package `internal/hook` [modified]
                                                  │
                                                  │ library
                                                  ↓
                                             package `internal/harness`
```

### CLI API of package `internal/hook` — modified

Client code : Claude Code, via `hooks/hooks.json`. Sous-commande `hook` de `go/cmd/rb-compound` (`hookCommand`, existant). `Run` lit aujourd'hui `source` pour `SessionStart` seulement ; il doit lire l'événement une fois et choisir sa branche par `hook_event_name`.

```
rb-compound hook          stdin: event JSON
  SessionStart            existing: context + reminder
  Stop                    nothing, or { "decision": "block", "reason" }
  SubagentStop            nothing, or { "decision": "block", "reason" }
  PreToolUse              nothing, or hookSpecificOutput deny + reason
                          matcher: AskUserQuestion, SubagentHandback
exit 0 in every case; unreadable state: one line on stderr
```

### library API of package `internal/harness` — used

Existant (`go/internal/harness/store.go`, `state.go`) : `Open`, `StateStore.Read`, `Stop`, `Bump`, `Update`, `State.Enforced`, `Counter` `HookRelaunches`, `ErrAbsent`, `ErrBudgetExhausted`, `IsValid`. Nouveau : rien ; la remise à zéro est une fonction du hook qui passe un changement à `Update`. Sens des dépendances : `internal/hook` vers `internal/harness`, jamais l'inverse.

---

## Prochaines étapes

- `rb-compound:storyman update atw-stop-hook avec brainstorm` : replier Gap-ATWSTOPHOOK-6, -7, -9 et OQ-ATWSTOPHOOK-8, -10 ; réécrire l'AC-6 ; nommer le lien entre le Boss et `SubagentStop` dans l'AC-3 ; ajouter les cas limites proposés.
- Vérifier au rejeu : persistance de `stop_hook_active` après du travail, valeur d'`agent_type` du Boss.
- `rb-compound:designman` : refactorer `Run` en dispatch par événement sans toucher la branche `SessionStart`.

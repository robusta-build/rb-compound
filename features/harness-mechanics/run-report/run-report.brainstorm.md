---
lastUpdate: '2026-11-29'
feature: run-report
infix: RUNREPORT
---
# Brainstorm : Rapport factuel de chaque sous-agent, durées mesurées par le harnais

Participants: bsman (autonomous)
Source: [run-report.story.md](run-report.story.md)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Decision (autonomous):** for review.

Champs de payload vérifiés contre la documentation Claude Code des hooks (https://code.claude.com/docs/en/hooks.md, lue le 2026-11-29) :

- Vérifiés : `SubagentStart` reçoit les champs communs (`session_id`, `cwd`, `hook_event_name`) plus `agent_id` et `agent_type` ; il ne peut pas bloquer, mais renvoie `hookSpecificOutput.additionalContext` (`hookEventName: "SubagentStart"`), ajouté au contexte du sous-agent avant son premier prompt ; il se déclenche aussi quand un sous-agent est repris (resume). `SubagentStop` reçoit `stop_hook_active`, `agent_id`, `agent_type`, `agent_transcript_path` (dossier `subagents/` de la session), `last_assistant_message`, `background_tasks` et `session_crons` (ces deux tableaux sont ceux de la session parente, pas du sous-agent) ; `decision: "block"` avec `reason` garde le sous-agent au travail ; plafond natif de 8 continuations consécutives. Aucun des deux payloads ne porte d'horodatage : la mesure vient de l'horloge du hook. `SubagentStop` se déclenche aussi pour les agents internes de Claude Code (suggestions de prompt, `/btw`), avec pour `agent_type` le nom de l'agent de la session ou une chaîne vide. Le matcher d'un sous-agent de plugin se lit `^rb-compound:<nom>$` ; sans matcher, le hook tourne pour tous.
- Vérifié, et qui touche l'AC-3 : depuis Claude Code 2.1.271, un sous-agent en mode auto rend son rapport par `SubagentHandback`, avant de s'arrêter ; `last_assistant_message` ne porte plus que son texte de clôture. Un `PreToolUse` sur `SubagentHandback` qui refuse (`deny`) fait redemander l'appel au sous-agent jusqu'à trois fois ; au-delà, le sous-agent finit sans rapport délivré (comportement déjà exploité par `atwStatus`).
- Non vérifié, à lire au rejeu de bout en bout : qu'un `block` de `SubagentStop` posé après le `SubagentHandback` atteigne encore le sous-agent (déjà D17 du registre) ; que `SubagentStart` et `SubagentStop` d'un sous-agent lancé en arrière-plan se déclenchent à son vrai début et à sa vraie fin ; que `cwd` d'un sous-agent lancé dans un autre worktree (`isolation: worktree`) désigne ce worktree ; qu'un sous-agent repris après sa fin garde son `agent_id`.

Code lu : `go/internal/hook` (`hook.go`, `atw.go`, `status.go`, `event.go`, `hook.archi.md`), `hooks/hooks.json`, `go/internal/harness` (`state.go`, `store.go`, `README.md`), `skills/boss-method/references/atw.md` §Sub-agent contract, `decisions-and-questions.md` (D13, D14, D17, D23), `harness-mechanics.epic.md`.

---

## Challenge des critères d'acceptation

Verdict par AC :

- AC-RUNREPORT-1 : testable, en langage métier. Il dit « un sous-agent » sans dire lesquels : le hook sait déjà classer l'appelant (Boss, agent `rb-compound:*`, autre). À dire dans l'AC : les agents Compound hors Boss, comme `atwStatus` (D14). Il ne dit pas non plus que `agent_type` et `story` doivent être non vides.
- AC-RUNREPORT-2 : testable : le test fait écrire à l'agent un `measured` fantaisiste et lit la valeur finale. Il manque le cas où le harnais n'a pas vu le début (voir cas limites).
- AC-RUNREPORT-3 : pas suffisant en l'état. Il nomme `SubagentStop` seul ; or le rapport d'un sous-agent en mode auto est livré par `SubagentHandback`, et un refus tardif au `SubagentStop` n'est pas garanti d'atteindre quelqu'un (Gap-RUNREPORT-2).
- AC-RUNREPORT-4 : pas suffisant. « Consignée dans l'état » : le fichier d'état n'a aucun champ pour cela et atw-state-file est livré (Gap-RUNREPORT-1). « Budget de relances du hook » ne dit pas si ce budget est celui du Boss, `hookRelaunches` (voir OQ-RUNREPORT-3).
- AC-RUNREPORT-5 : testable. À compléter : fichier d'état marqué `finished`, état dont le droit d'arrêt est libre, agent hors Compound : mêmes silences.
- AC-RUNREPORT-6 : quatre clauses en un seul AC, à scinder. La clause « arrière-plan » ne se teste pas en test unitaire : elle suppose le rejeu de bout en bout (non vérifié ci-dessus). La clause « garde son début d'origine » est testable avec une charge `SubagentStart` rejouée.

Cas limites métier proposés à storyman, à ajouter comme AC ou clauses d'AC :

- Proposé : Given un sous-agent qui rend son rapport par `SubagentHandback`, When le rapport sur disque manque ou est mal formé, Then l'appel est refusé avec la raison de l'AC-3, avant que le Boss lise quoi que ce soit.
- Proposé : Given un sous-agent déjà terminé (rapport mesuré) qui est repris, When il termine de nouveau, Then la nouvelle exécution a son propre rapport et son propre début, et le rapport précédent reste lisible.
- Proposé : Given un `SubagentStop` sans début enregistré (fichier d'état créé en cours d'exécution, ou hook de début en échec), When le rapport est complété, Then la fin est écrite, le début et la durée sont absents et le relecteur lit « durée inconnue » ; aucune durée n'est inventée.
- Proposé : Given un sous-agent dont le rapport dit `DONE` et dont le dernier message dit `Status: BLOCKED` (ou l'inverse), When il termine, Then le harnais ne tranche pas (merge-review compare) ; l'AC le dit, pour qu'aucun test n'attende un refus.
- Proposé : Given un agent interne de Claude Code (suggestion de prompt, `/btw`) ou un agent hors Compound (`Explore`), When `SubagentStop` se déclenche pendant un run ATW, Then aucun rapport n'est exigé ni mesuré.
- Proposé : Given le Boss lui-même, When il termine, Then aucun rapport de sous-agent n'est exigé : il rend la main par un motif d'arrêt (atw-stop-hook), pas par un rapport.
- Proposé : Given un sous-agent qui écrit des fichiers dans le worktree et un rapport au chemin donné, When le diff du run est lu, Then le rapport n'y figure pas (ignoré par git) et la porte `boundaries-gate` ne le compte pas comme un module touché.

Aucun doute du challenge n'est laissé en ligne : ceux qui engagent l'humain sont dans Open Questions & Gaps.

---

## 1. Product Role

Problème : un sous-agent rend un récit ; ni le Boss, ni le relecteur, ni la porte de merge n'ont de pièce factuelle sur ce qu'il a fait ni sur le temps passé.

**Décision (autonome):** run-report est le dépôt d'une pièce par exécution de sous-agent : une part déclarée (agent, story, statut, fichiers, commandes, tests, rulings) écrite par l'agent, une part mesurée (début, fin, durée) écrite par le harnais. Ce n'est pas un juge : il ne compare pas le rapport au diff (merge-review, B9), ne remplace pas le bloc `Status:` du message final (atw-stop-hook), ne prend aucune décision d'arrêt.

**Rationale:** une pièce qui sépare jugement (agent) et exactitude (harnais) est la seule que le relecteur peut croire sans relire le récit.

---

## 2. Target Audience

**Décision (autonome):** trois lecteurs, dans cet ordre : merge-review et harness-replay (programmes qui lisent le fichier), le Boss (qui lit un rapport manquant ou un statut), Nicolas (qui lit après coup). Les sous-agents sont les auteurs, contraints par leur `*-method`.

**Rationale:** le format est d'abord lu par des programmes ; il reste du JSON lisible à l'œil, comme le fichier d'état.

---

## 3. Core Problem

**Problème:** un agent n'a pas d'horloge fiable : il invente ses durées et ne liste pas ce qu'il a touché. Les budgets de temps et la relecture reposent alors sur du déclaratif.

**Options considérées:**
- A : le harnais déduit tout (fichiers par `git diff`, commandes par la transcription) — exact, mais fragile à parser et hors de la story (c'est le travail de merge-review).
- B : l'agent déclare tout, y compris le temps — simple, faux.
- C : partage jugement / exactitude : l'agent déclare ce qu'il sait, le harnais mesure ce qu'il peut mesurer sans parser (temps).

**Décision (autonome):** C, celle de la story.

**Rationale:** la seule mesure sans ambiguïté que le hook peut faire est le temps ; le reste se compare plus tard, contre le diff.

---

## 4. Unique Value Proposition

**Décision (autonome):** le relecteur reçoit, pour chaque sous-agent, un fichier dont la part temps est certaine et dont la part déclarée est comparable au diff ; un rapport manquant est un fait consigné, jamais un silence.

**Rationale:** c'est ce qui distingue cette pièce du récit actuel, et ce que merge-review consomme.

---

## 5. Functional Scope

In :

- Hook `SubagentStart` : note le début, dit à l'agent où écrire son rapport.
- Hook `SubagentStop`, et `PreToolUse` sur `SubagentHandback` : refus d'un rapport manquant, illisible ou au statut hors des quatre ; ajout de la part mesurée à la fin acceptée.
- Format du rapport et règle « mesuré, jamais déclaré » dans `README.md` §Hook.
- Fin de mission de chaque `*-method` : écrire le rapport avant de rendre la main.

Out :

- Comparer le rapport au diff, juger sa vérité (merge-review).
- Lire ou croiser le `Status:` du message final (atw-stop-hook, `atwStatus`).
- Le Boss et les agents hors Compound.
- Un budget de temps (fixman-budgets lira les durées plus tard).
- Réécrire ou versionner les rapports : fichiers du worktree, ignorés par git (D23).

**Décision (autonome):** périmètre ci-dessus.

**Rationale:** il suit la story ; chaque ajout (croisement des statuts, rapport du Boss) est une autre story.

---

## 6. Core Features

Cycle de vie d'une exécution :

```
  SubagentStart        agent works         SubagentHandback      SubagentStop
  hook: note start  -> writes report JSON -> PreToolUse: check -> hook: check
  + tell the path      (Write tool)          report (deny x3)     again, add
                                                                   measured
```

### Feature: noter le début et donner le chemin

**Capability:** à `SubagentStart` d'un agent Compound en run ATW, le harnais enregistre l'instant de début sous l'`agent_id` et renvoie en `additionalContext` le chemin du rapport à écrire et son format. Un début déjà enregistré pour cet `agent_id` (relance après refus) n'est pas écrasé.

**Acceptance Criteria:** AC-RUNREPORT-2, AC-RUNREPORT-5, AC-RUNREPORT-6 (début d'origine).
- Proposé à storyman : Given un sous-agent déjà terminé puis repris, When `SubagentStart` se redéclenche, Then une nouvelle exécution commence et le rapport précédent reste lisible.

**Test Approach:** tests unitaires Go sur charges JSON rejouées (état absent, état `finished`, agent hors Compound, deuxième `SubagentStart` du même `agent_id`) ; l'horloge est injectée.

---

### Feature: refuser un rapport non conforme

**Capability:** à `SubagentHandback` (`PreToolUse`) et à `SubagentStop`, le harnais lit le fichier du rapport ; absent, illisible, champ obligatoire vide ou statut hors des quatre : refus, avec une raison qui nomme le chemin, les champs attendus et les quatre statuts. Le refus est compté par exécution ; le budget épuisé laisse finir et consigne l'absence.

**Acceptance Criteria:** AC-RUNREPORT-3, AC-RUNREPORT-4, AC-RUNREPORT-6 (BLOCKED, NEEDS_CONTEXT, parallèle).
- Proposé à storyman : le cas « rapport par `SubagentHandback` » ci-dessus (Gap-RUNREPORT-2).
- Proposé à storyman : Given un sous-agent `BLOCKED`, When il écrit un rapport au statut `BLOCKED`, Then il termine sans refus : le statut n'est pas un échec du rapport.

**Test Approach:** tests unitaires sur les quatre statuts valides, un statut `done`, un JSON tronqué, un fichier absent, le budget épuisé ; test d'intégration du binaire sur stdin/stdout ; rejeu de bout en bout pour l'effet réel du refus à `SubagentHandback`.

---

### Feature: écrire la part mesurée

**Capability:** à la fin acceptée, le harnais lit le début, ajoute `measured` (début, fin, secondes) au rapport, écrit le fichier de façon atomique. Toute valeur `measured` fournie par l'agent est écrasée.

**Acceptance Criteria:** AC-RUNREPORT-1, AC-RUNREPORT-2.
- Proposé à storyman : le cas « début jamais vu » ci-dessus.

**Test Approach:** tests unitaires avec horloge fixe : durée exacte, `measured` fantaisiste écrasé, début absent, deux sous-agents en parallèle (deux fichiers, aucune collision).

---

### Feature: consigner l'absence de rapport

**Capability:** budget de refus épuisé, le harnais laisse finir et écrit à la place du rapport une pièce marquée « rapport manquant » avec sa part mesurée ; le relecteur la lit comme un fait.

**Acceptance Criteria:** AC-RUNREPORT-4 (réécrite par storyman selon Gap-RUNREPORT-1).

**Test Approach:** test unitaire du budget (refus 1 à N, puis laisser finir) ; vérifier que le hook ne boucle pas et que `hookRelaunches` du Boss n'est pas consommé.

---

### Feature: fin de mission des sous-agents

**Capability:** chaque `*-method` d'un agent Compound ajoute à sa fin de mission : écrire le rapport au chemin reçu, avant le `Status:` du message final, sans valeur de temps.

**Acceptance Criteria:** AC-RUNREPORT-1.

**Test Approach:** relecture des méthodes (liste des `skills/*-method/SKILL.md`) et rejeu de bout en bout d'une épique ATW ; la garde du hook est le filet.

---

## 7. Critical Edge Cases

Voir « Challenge des critères d'acceptation » : tous les cas limites y sont proposés à storyman. Les trois qui pèsent le plus :

- Le rapport arrive par `SubagentHandback` : un refus tardif peut ne jamais atteindre l'agent.
- Un budget de relances partagé avec le Boss ferait basculer tout le run en motif 7 pour un rapport manquant d'un sous-agent.
- Une reprise d'agent déjà terminé mêle deux exécutions dans un même fichier et additionne le temps mort.

**Décision (autonome):** traiter les trois par les entrées Gap-RUNREPORT-2, OQ-RUNREPORT-3 et OQ-RUNREPORT-7.

**Rationale:** ce sont ceux qui changent ce que la porte de merge lit.

---

## 8. Non-Functional Constraints

- Sécurité : le rapport vit dans le worktree, ignoré par git ; `detail`, commandes et rulings sont stockés tels quels, aucun secret dedans (même règle que le fichier d'état).
- Performance : timeout de 10 s des hooks (`hooks.json`) ; un hook lit un fichier d'état et un JSON de rapport, il n'ouvre pas la transcription.
- Atomicité : écriture par fichier temporaire, `fsync`, renommage (règle de `harness`) ; un fichier par exécution, donc pas de verrou partagé entre sous-agents parallèles.
- Inactivité : sans fichier d'état, ou état `finished`, ou état non lié (`Enforced()` faux), le hook ne lit rien d'autre, n'écrit rien, n'émet rien (AC-5).
- Coût : aucun appel réseau, aucun modèle.

**Décision (autonome):** contraintes ci-dessus ; l'horloge est celle du hook (UTC, RFC 3339 pour les instants).

**Rationale:** le payload n'a pas d'horodatage ; c'est la seule source fiable hors agent.

---

## 9. External Dependencies

- Claude Code : événements `SubagentStart`, `SubagentStop`, `PreToolUse` sur `SubagentHandback`, `additionalContext`, `agent_id` : vérifiés ; les quatre faits non vérifiés de l'en-tête restent à rejouer.
- `atw-state-file` (B6), `atw-stop-hook` (B7), `atw-instructions` (B3) : livrés ou submitted, voir la story.
- `hooks/hooks.json` : un événement ajouté (`SubagentStart`).
- merge-review (B9) : consommateur du format.

**Décision (autonome):** aucune dépendance nouvelle ; pas de bibliothèque Go hors la bibliothèque standard.

**Rationale:** même pile que atw-stop-hook.

---

## 10. Major Risks

- Le `block` de `SubagentStop` après `SubagentHandback` n'atteint personne : couvert par un contrôle au `PreToolUse` (Gap-RUNREPORT-2).
- Un sous-agent lancé dans un autre worktree n'a pas de fichier d'état sous son `cwd` : les hooks se taisent, aucun rapport (silencieux). À lire au rejeu ; le Boss ne lance pas ses sous-agents en `isolation: worktree` aujourd'hui.
- L'agent écrit un JSON faux mais bien formé : hors scope, c'est merge-review.
- Les agents oublient le chemin : la raison de refus le redonne ; budget borné.
- Le fichier est écrasé par l'agent après la part mesurée : la part mesurée n'est écrite qu'à la fin acceptée, jamais avant.
- Dérive du format : merge-review et harness-replay lisent le même JSON ; un champ `version` le protège (voir la décision de l'axe 11).

**Décision (autonome):** aucune mitigation de plus que celles ci-dessus.

**Rationale:** chaque risque restant se lit au rejeu de bout en bout, comme HARNESSMECH-1 et HARNESSMECH-2.

---

## 11. Boundaries

Zoom : packages du module `go` (exécutable `go/bin/rb-compound`).

```
  Arrow = depends on, from client code to the API it uses.

  Claude Code ──CLI──► `rb-compound hook`
                       package `go/internal/hook`
                       [modified: run-report]
                              │ library
                              ↓
                       package `go/internal/harness`
                       [modified: run-report]

  Claude Code ──────► `hooks/hooks.json` [modified: run-report]
  prose: `skills/*-method/SKILL.md` [modified: run-report]
```

Nommés d'après le code lu : `Run`, `Deps`, `Event`, `Verdict`, `Scope`, `guards`, `atwTurnEnd`, `atwStatus`, `StateStore`, `Open`, `Bump`. Les noms marqués new sont des esquisses : designman les fixe.

### CLI API of package `internal/hook` — modified

Client code: Claude Code, par `hooks/hooks.json`.

- Entrée : un `SubagentStart` s'ajoute à `hooks/hooks.json` (même commande que les autres, sans matcher). `Event` lit déjà `agent_id`, `agent_type`, `agent_transcript_path`.
- `SubagentStart` : exit 0 ; stdout vide pour se taire, ou `{ "hookSpecificOutput": { "hookEventName": "SubagentStart", "additionalContext": "<chemin et format du rapport>" } }`.
- `SubagentStop` : exit 0 ; `{ "decision": "block", "reason": "…" }` pour refuser, rien sinon.
- `PreToolUse` sur `SubagentHandback` : `permissionDecision: "deny"` pour refuser, rien sinon.
- Gardes de rapport (new, ordre : après `atwTurnEnd` et `atwStatus`) : `runReportStart` sur `SubagentStart`, `runReportEnd` sur `SubagentStop` et `PreToolUse`. `Deps` gagne une horloge.

```go
// new guards, registered per event, the first block wins
"SubagentStart": {runReportStart}
"SubagentStop":  {atwTurnEnd, atwStatus, runReportEnd}
"PreToolUse":    {atwQuestion, atwStatus, atwTurnEnd, runReportEnd}
```

### library API of package `internal/harness` — modified

Client code: package `internal/hook`.

```go
type Status string               // existing contract of the epic (four values)
type Ruling struct{ /* … */ }    // existing contract of the epic

type Measured struct{ Start, End string; Seconds int }
type RunReport struct{ Agent, Story string; Status Status; Files, Commands []string; Tests struct{ Passed, Failed int }; Ruled []Ruling; Measured *Measured }

type ReportStore interface {
    Begin(agentID string, now time.Time) (path string, err error)    // new: keeps an earlier start
    Check(agentID string) (RunReport, error)                          // new: absent, unreadable, status out of four
    Refuse(agentID string) (left int, err error)                      // new: per-run count, budget of hookRelaunches
    Complete(agentID string, now time.Time) error                     // new: writes Measured, replaces any given
    Missing(agentID string, now time.Time) error                      // new: marked stub when the budget is spent
}
```

- `StateStore` expose le magasin de rapports du worktree (`Reports()` ou une ouverture sœur d'`Open`) : nom au choix de designman.
- `excludeFromGit` ajoute le dossier des rapports à `info/exclude`, comme le fichier d'état.
- Les dépendances vont dans un seul sens : `internal/hook` dépend de `internal/harness`, jamais l'inverse ; aucune dépendance n'entre dans une app.

Un bloc que cette esquisse ne dessine pas proprement : l'effet de `SubagentHandback` sur le moment du refus. Il est dans Gap-RUNREPORT-2, pas deviné ici.

---

## Open Questions & Gaps

---

## Next Steps

- `rb-compound:storyman update run-report avec brainstorm` : scinder l'AC-6, réécrire l'AC-3 et l'AC-4 (Gap-RUNREPORT-1, Gap-RUNREPORT-2), ajouter les cas limites proposés, remplacer `hooks/run-report.mjs` par le Go livré dans la story.
- `rb-compound:epicman update harness-mechanics : run-report en Go` : l'épique cite encore `hooks/run-report.mjs` (Boundaries et À faire) ; la décision structurante du 2026-11-29 met les hooks en Go.
- `rb-compound:designman` : fixer les noms de `ReportStore`, l'horloge de `Deps`, le format du rapport manquant et les raisons de refus.
- Rejeu de bout en bout d'une épique ATW avec le hook : effet réel d'un refus après `SubagentHandback`, `SubagentStart` d'un sous-agent en arrière-plan, `cwd` d'un sous-agent en worktree isolé.

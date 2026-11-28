---
lastUpdate: '2026-11-28'
epic: harness
infix: HARNESS
version: MVP
dependsOn: frontmatter
---
# Epic : Un harnais complet pour que le Boss finisse une épique seul


## Epic

En tant que Nicolas, je veux un harnais complet autour du Boss, afin qu'en mode ATW il finisse une épique et la fasse fusionner dans develop sans me solliciter, sauf sur une liste fermée de motifs d'arrêt. Ce qui demande du jugement est fait par les agents ; ce qui doit être exact est fait par le harnais.

## Contexte & architecture cible

Source : [plan-action-boss.md](plan-action-boss.md), le plan de Nicolas (onze actions, niveaux de preuve, sources). Il reste tel quel ; cette épique le découpe en stories et ne le réécrit pas.

La famille compte quatre épiques séquentielles, découpées selon les lots existants. Les numéros de lot restent globaux : les stories les citent.

- `harness` (celle-ci) : B1 à B5, 7 stories. Mesurer, liste fermée d'arrêts, registre de décisions, consigne ATW séparée, RLOQ et réintégration réécrites, essai `/goal`. Racine de la famille : le plan, le problème, le principe, les contraintes, les décisions structurantes et les questions ouvertes d'épique restent ici ; les autres épiques les citent par clé.
- `harness-mechanics` : B6 à B8, 6 stories. Fichier d'état, hooks, contrôles, budgets, rapport, porte des boundaries. Dépend de `harness`.
- `harness-delivery` : B9 à B12, 6 stories. Relecteur, rangement des commits, garde de permission, porte de merge, auto-merge. Le retour arrière sort du Boss (Gap-HARNESS-2 migré en décision) : la story merge-rollback est à retirer. Dépend de `harness-mechanics`.
- `harness-tuning` : B13, 2 stories. Préréglages et rejeu. Dépend de `harness-delivery`.

Problème : sur une épique, le Boss pose environ 25 questions, s'arrête sur des RLOQ en ATW, sur des bugs qu'il pourrait corriger, et demande s'il doit réintégrer un brainstorm. Cause probable : ATW n'est qu'un paragraphe dans `skills/boss-method/SKILL.md`, la règle « les RLOQ sont pour l'humain » pèse plus lourd, et les sous-agents ignorent le mode.

Principe structurant : pour chaque action, une part code (hooks, fichier d'état, scripts, contrôles, réglages de la forge) et une part prompt (le jugement du Boss et des sous-agents).

- Action 1, liste fermée de sept arrêts. Code : les numéros 1 à 7 que le hook valide. Prompt : la liste et son usage par le Boss.
- Action 2, registre de décisions. Code : le format à trois champs et le coût à trois niveaux, lisibles par un script. Prompt : le Boss tranche et écrit.
- Action 3, harnais ATW. Code : fichier d'état, hook `Stop`, hook `SubagentStop`, refus de l'outil de question. Prompt : consigne ATW séparée, transmission du mode, statuts des sous-agents.
- Action 4, RLOQ en ATW. Code : aucun. Prompt : le Boss répond et le consigne ; les phrases « pour l'humain » disparaissent du chemin ATW.
- Action 5, mises à jour. Code : un statut et un contrôle avant le design file. Prompt : réécrire le raisonnement de la story avec les réponses.
- Action 6, bugs et budgets. Code : compteurs et budgets dans le fichier d'état, arrêt motif 7. Prompt : échelle d'escalade, périmètre de l'épique.
- Action 7, boundaries. Code : mode par boundary, correspondance modules-chemins, contrôle du diff. Prompt : le Boss tranche les boundaries internes et les consigne.
- Action 8, vérification. Code : rapport factuel, durées mesurées par hooks, contrôles mécaniques. Prompt : le relecteur juge les pièces brutes.
- Action 9, déploiement. Code : rangement des commits, contrôle d'arbre identique, garde de push, réglages de permission, protection de la forge. Prompt : le Boss prépare et demande l'auto-merge.
- Action 10, préréglages. Code : le fichier d'état porte les réglages. Prompt : les agents lisent le fichier, sans consigne par mode.
- Action 11, boucle d'amélioration. Code : rejeu d'une épique et compteurs. Prompt : transformer chaque arrêt inutile en règle.

Contraintes :

- Les programmes et hooks du harnais sont en Go : un exécutable autonome par plateforme, sans Node, sans Python, sans élévation de droits (décision structurante de `frontmatter` du 2026-11-28). Un programme lit du YAML : le fichier d'état en JSON (OQ-HARNESS-11) est un choix, plus une contrainte.
- Les hooks d'un plugin tournent dans toutes les sessions où il est actif : chaque hook du harnais ne fait rien quand le fichier d'état est absent.
- Un agent de plugin ignore ses champs `hooks` et `permissionMode` : les hooks `SubagentStart`, `SubagentStop`, `PreToolUse` et `PermissionDenied` vivent dans `hooks/hooks.json`.
- `autoMode` n'est lu que dans `~/.claude/settings.json`, les réglages managés ou `--settings` : le plugin ne le livre pas, il documente et vérifie.

## Boundaries

Zoom : les packages du module `rb-compound`. Aucun `roadmap.yaml` à la racine : pas de module déclaré. Les noms de commandes et de types sont des esquisses, fixés par designman. Seules les boundaries que les stories B1 à B5 traversent sont décrites ici ; celles du package `harness`, du package `hooks` et du skill `boundaries` vivent dans `harness-mechanics`, `harness-delivery` et `harness-tuning`.

Création du package Go `internal/harness` (module `go`) : stop-list (B2) le crée avec `stopmotive.go`, les sept motifs d'arrêt en constantes `StopMotive` (1 à 7) et leur validation, premier fichier du package ; atw-state-file (B6, `harness-mechanics`) l'adopte et y ajoute le fichier d'état.

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: the packages of the plugin. Nothing points into an app, no loop.

  package `agents`
  [modified: atw-instructions]
      │
      │ library
      ↓
  package `boss-method`
  [modified: stop-list, register, atw-instructions, rloq-atw,
   reintegration-steps]

  Prose only, no arrow: `*-method` of the sub-agents, `relevant-oq`,
  `open-question`
```

### library API of skill `boss-method` — modified

Le contrat de rendu des sous-agents, défini par atw-instructions (statuts) et decision-register (coût, ruling), lu par le Boss.

```ts
type Status = "DONE" | "DONE_WITH_CONCERNS" | "NEEDS_CONTEXT" | "BLOCKED"
type Cost = "reversible-in-story" | "reversible-in-epic" | "touches-outside"

type Ruling = { decided: string; why: string; costIfWrong: Cost; origin: string }
```

`RunReport`, qui porte `Status` et `Ruling`, est défini par run-report (`harness-mechanics`).

## Fait

- 2026-11-28 — [stop-list](stop-list/stop-list.story.md), SUBMITTED, commit efed34e. Action 1. Liste fermée de sept motifs dans `skills/boss-method/references/stop-list.md` (nouveau), citée par le chemin ATW de `skills/boss-method/SKILL.md` ; les numéros 1 à 7 sont des constantes Go (`go/internal/harness/stopmotive.go`) avec un test qui les compare au fichier. Validée par Nicolas (boss atw harness).
- 2026-11-28 — [harness-baseline](harness-baseline/harness-baseline.story.md), SUBMITTED, commit 9385499. Mesure de départ en Go (`baseline.go`, `extract` et `report`) sur les journaux `action-audit` et les transcripts : 523 questions détectées sur 35 épiques candidates, épique retenue et rejouable `compound-plugins-epic` (65 questions, 64 en entrées de fichier RLOQ, 56 hors liste d'arrêts, 8 touchent un motif 1 à 5). Aucun fichier du plugin modifié. Rapport : [harness-baseline.report.md](harness-baseline/harness-baseline.report.md).
- 2026-11-28 — [decision-register](decision-register/decision-register.story.md), SUBMITTED, commit d1b41c8. Action 2. Ligne de registre à trois champs (décidé, pourquoi, coût si faux parmi `reversible-in-story`, `reversible-in-epic`, `touches-outside`) plus une confiance, décrite dans `skills/boss-method/references/decision-register.md` (nouveau) et citée par `skills/boss-method/SKILL.md` ; lecteur Go `harness.ReadRegister` (`go/internal/harness/register.go`), une regex, les lignes sans `decided:` ni `Cost-if-wrong:` restent des lignes héritées. Validée par Nicolas (boss atw harness).
- 2026-11-28 — [atw-instructions](atw-instructions/atw-instructions.story.md), SUBMITTED, commit 1111c42. Action 3, pièces 2 et 3. Consigne ATW séparée dans `skills/boss-method/references/atw.md` (nouveau) ; `Mode: atw` en ligne 1 de chaque lancement de storyman, bsman, designman et tddman ; en ATW un sous-agent rend l'un des quatre statuts `DONE`, `DONE_WITH_CONCERNS`, `NEEDS_CONTEXT`, `BLOCKED` en ligne 1 de son message final. Texte seul, aucun code. Validée par Nicolas (boss atw harness).
- 2026-11-28 — [rloq-atw](rloq-atw/rloq-atw.story.md), SUBMITTED, commit dc6277d. Action 4. En ATW et en PMF le Boss répond à chaque RLOQ (`lgtm (boss atw)`, ligne `D<n>` du registre avec le pourquoi et le coût) et ne s'arrête que sur un motif de la liste ; la règle est écrite une fois dans `skills/boss-method/references/atw.md`. Les phrases « seul l'humain remplit » sont rendues neutres au mode dans les skills `open-question`, `relevant-oq`, les méthodes des sous-agents, le glossaire et le README. Texte seul, aucun code. Validée par Nicolas (boss atw harness).

## À faire

Ordre proposé d'après l'« Ordre conseillé » du plan : mesurer (B1, livré), registre et liste d'arrêts (B2, livré), réécrire le texte (B3 livré, B4 en cours : rloq-atw livré), essayer `/goal` (B5). B6 à B13 vivent dans `harness-mechanics`, `harness-delivery` et `harness-tuning`. Les lots restent à réordonner par Nicolas.

* Batch B4
    - [reintegration-steps](reintegration-steps/reintegration-steps.story.md) — story écrite, pas commencée. Action 5, partie texte. Un brainstorm n'est pas fini tant que la story n'a pas réintégré ses réponses, la story de même vers l'épique. Réintégrer, c'est réécrire le raisonnement, pas recopier. Un statut marque l'étape. Touche les phases du Boss, `skills/storyman-method/`, `skills/epicman-method/`, pas les sections que rloq-atw réécrit.

* Batch B5 — bloqué par B4
    - [goal-trial](goal-trial/goal-trial.story.md) — story écrite, pas commencée. Essai du plan, étape 3. Une session ATW avec `/goal`, sans configuration, sur l'épique rejouable de harness-baseline (`compound-plugins-epic`) : le Boss va-t-il au bout ? Vérifie aussi si `allowManagedHooksOnly` bloque les hooks d'un plugin et si le Boss pose ses questions avec un outil que `Stop` ne voit pas. Livre un compte rendu et alimente le choix du hook `command` ; aucun fichier du plugin.

* Hors batch
    - `compound.yaml` et paliers de modèles `cheap`, `medium`, `high` — story à écrire. Fichier de configuration, résolution du modèle par palier, liaison des agents aux paliers (OQ-HARNESS-8). L'épique qui l'accueille reste à choisir.

## Décisions structurantes

- 2026-11-28 — La liste d'arrêts est fermée à sept motifs : opération irréversible, action sensible côté sécurité, effet de bord hors du worktree non délégué, plan cassé, boundary d'épique non prévue qui casse, dépendance non levée vers une autre épique, budget d'escalade épuisé. Tout le reste, le Boss le tranche et le consigne (plan, action 1, par Nicolas).
- 2026-11-28 — Le coût d'un ruling se choisit parmi trois niveaux imposés, sans champ libre : réversible dans la story, réversible dans l'épique, touche l'extérieur. « Touche l'extérieur » n'est pas une décision, c'est un arrêt (plan, action 2).
- 2026-11-28 — Le Boss ne fusionne pas : il demande l'auto-merge, la forge fusionne quand ses règles sont satisfaites. La barrière côté forge est la seule qui ne dépend pas de l'agent (plan, action 9).
- 2026-11-28 — La fusion de l'épique dans develop est déléguée explicitement ; elle n'est donc pas un arrêt du motif 3. La release vers main n'est pas du ressort de Compound (décision du 2026-11-28 sur la release).
- 2026-11-28 — Celui qui a fait le travail ne décide pas seul qu'il est bon. Le relecteur juge les pièces brutes, jamais le récit de l'auteur (plan, action 8).
- 2026-11-28 — Durées et compteurs sont mesurés par le harnais, jamais déclarés par l'agent (plan, action 8).
- 2026-11-28 — Chaque hook du harnais ne fait rien sans fichier d'état, car les hooks d'un plugin tournent dans toutes les sessions.
- 2026-11-28 — La réponse du Boss à une RLOQ garde la forme existante `lgtm (boss atw)[ : <option>]`, pas la forme `(boss)` du plan. Les rulings s'écrivent dans `decisions-and-questions.md` de l'épique.
- 2026-11-28 — Hors périmètre de cette épique, sur demande de Nicolas : renommage des agents et du produit, distribution du plugin, marque.
- 2026-11-28 — L'épique `harness` est scindée en quatre épiques séquentielles, par Nicolas : `harness` (B1 à B5), `harness-mechanics` (B6 à B8), `harness-delivery` (B9 à B12), `harness-tuning` (B13). Les numéros de lot restent globaux, les stories les citent. `harness` reste la racine de la famille : plan, problème, principe, contraintes, décisions structurantes et questions ouvertes d'épique y restent, avec leurs clés ; les trois autres épiques les citent sans les copier.
- 2026-11-28 — Les programmes et hooks du harnais sont en Go, un exécutable autonome par plateforme, sans Node, sans Python, sans élévation de droits ; la contrainte « Node 20.11+, un script lit du JSON, pas du YAML » ne tient plus. Pourquoi : décision structurante de `frontmatter` du même jour, dont `harness` dépend ; les scripts `.mjs` des stories du harnais sont à réécrire en Go.
- 2026-11-28 — En ATW, le Boss ne pousse que la branche de feature de l'épique, jamais develop ni main, et seulement quand Nicolas a lancé `boss atw` avec une livraison explicite portée par le fichier d'état. En PMF, il peut pousser sur la branche courante, develop et main compris. Remplace l'interdit « NEVER push » des consignes du Boss, qui ne tient plus que hors ATW et PMF (Gap-HARNESS-1, Nicolas).
- 2026-11-28 — Le retour arrière d'une épique fusionnée est hors du Boss : Nicolas dispose de `storyman` seul ou de Claude Code vanilla en cas de sortie du workflow. Le Boss ne prépare ni ne déclenche de revert (Gap-HARNESS-2, Nicolas ; la Proposition de préparer un revert est écartée).
- 2026-11-28 — Cible de la version livrée : GitHub avec auto-merge ; GitLab 17.7 ou plus vérifié au boulot ; `allowManagedHooksOnly` est un prérequis testé par goal-trial (Gap-HARNESS-3, Nicolas).
- 2026-11-28 — PMF implique ATW : `boss pmf` active aussi l'autonomie d'ATW (le Boss répond lui-même aux RLOQ). C'est le mode très bourrin ; PMF n'est pas un réglage indépendant (OQ-HARNESS-4, Nicolas ; la Proposition de réglages indépendants est écartée).
- 2026-11-28 — PMF reste possible sur develop, sans contrôle de Compound : en PMF on ne protège pas la branche. Si la branche est protégée, le push échoue, l'erreur remonte, Compound ne la devance pas (OQ-HARNESS-5, Nicolas ; la Proposition de refuser PMF sur branche protégée est écartée).
- 2026-11-28 — La release de develop vers main n'est pas décidée par Compound : le Boss ne la fait pas, et une CI qui fusionne develop dans main relève du projet (OQ-HARNESS-6, Nicolas).
- 2026-11-28 — Un bug hors périmètre déclaré devient un ticket Fixman et les stories qui n'en dépendent pas avancent ; arrêt motif 5 seulement si la suite en dépend (OQ-HARNESS-7, lgtm de Nicolas).
- 2026-11-28 — Un fichier `compound.yaml` nomme les modèles des trois paliers `cheap`, `medium`, `high` ; les agents sont liés à un palier, jamais à un modèle, et le harnais résout le modèle du moment. Les types de modèles changent trop souvent pour être écrits en dur. Vaut pour la revue finale de l'épique et le relecteur de la porte de merge (OQ-HARNESS-8, Nicolas ; la Proposition « le modèle le plus capable, en dur » est écartée).
- 2026-11-28 — Mesure de départ (harness-baseline) : le Boss ne pose aucune question lui-même, il tourne en sous-agent et rend un texte de fin. Ses questions passent par trois canaux : entrée de fichier RLOQ, relais par l'outil de question de la session appelante, relais en fin de tour. Un hook `Stop` ne voit que les relais en fin de tour : environ 95 % des questions détectées (499 sur 523) lui échappent. Conséquence pour B2 à B5 : l'effort porte sur la consigne ATW et la réponse aux RLOQ (action 4), le hook `Stop` seul ne suffit pas.
- 2026-11-28 — Le registre de décisions ajoute une confiance (`high`, `medium`, `low`) au coût : le coût dit l'enjeu, la confiance dit le doute du Boss. Une ligne se lit par une seule regex (`harness.ReadRegister`) ; les lignes héritées de `decisions-and-questions.md` restent telles quelles, un numéro `D<n>` n'est jamais réutilisé, une ligne écrite n'est jamais éditée (decision-register).
- 2026-11-28 — Le relecteur est un agent mince de plus, nommé par la story d'après la convention des agents, avec sa méthode en skill ; ajouter un agent change l'API du plugin (OQ-HARNESS-14, lgtm de Nicolas).

## Open Questions & Gaps

- OQ-HARNESS-9: Quelles valeurs de budget : tours de correction, relances du hook, durée sans avancée ?
- Proposition: 5 tours de correction, 3 relances du hook, 15 minutes sans avancée réelle, réglés dans le fichier d'état.
- Rationale: valeurs de Superpowers, d'Osmani et de la limite native de huit continuations ; elles se règlent après harness-baseline.
- Rloq: false
- Resolution: lgtm (epicman)

- OQ-HARNESS-10: Où vit la correspondance entre modules et chemins du dépôt ?
- Proposition: `roadmap.yaml`, où chaque module porte déjà le dossier de son manifeste ; boundaries-gate ajoute un champ de chemins seulement si un module en demande plusieurs.
- Rationale: le fichier existe, `boss roadmap` le tient, et epicman lit ses modules.
- Rloq: false
- Resolution: lgtm (epicman)

- OQ-HARNESS-11: Quel format et quel emplacement pour le fichier d'état : YAML du plan, ou JSON ?
- Proposition: JSON, à la racine du worktree, ignoré par git.
- Rationale: Node lit du JSON sans dépendance ; un fichier par worktree suit l'isolation par épique.
- Rloq: false
- Resolution: lgtm (epicman)

- OQ-HARNESS-12: Le registre de décisions remplace-t-il `decisions-and-questions.md` ou l'étend-il ?
- Proposition: il l'étend : même fichier par épique, mêmes lignes `D<n>`, avec les trois champs et le coût en plus.
- Rationale: le Boss y écrit déjà ses décisions ATW, un seul fichier à relire avant chaque merge.
- Rloq: false
- Resolution: lgtm (epicman)

- OQ-HARNESS-13: Où vivent les scripts de contrôle : dans `hooks/` avec les hooks, ou dans un package à part ?
- Proposition: un package `harness/` à la racine du plugin ; `hooks/` ne garde que les points d'entrée des hooks.
- Rationale: les contrôles sont appelés aussi par le Boss, pas seulement par des hooks.
- Rloq: false
- Resolution: lgtm (epicman)

## Hors scope

- Le renommage des agents et du produit, la distribution du plugin, la marque.
- Le format YAML complet des boundaries d'épique et son rendu en diagramme : sujet séparé, seul le champ de mode entre ici (boundaries-gate).
- Le retour arrière d'une épique fusionnée : hors du Boss, voir la décision du 2026-11-28 sur le retour arrière.
- La release de develop vers main : décision du projet, éventuellement de sa CI.
- B6 à B13 : elles vivent dans `harness-mechanics`, `harness-delivery` et `harness-tuning`.

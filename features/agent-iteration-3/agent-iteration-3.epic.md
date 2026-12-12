---
epic: agent-iteration-3
infix: AGENTITERTHREE
version: MVP
---
# Epic : Agents, itération 3

## Epic

En tant que Nicolas, je veux terminer les stories de l'itération 2 restées ouvertes et traiter les évolutions tirées de mes réponses aux anciennes Open Questions, afin que les agents Compound soient plus simples à configurer, à relire et à faire tourner sans moi.

## Contexte & architecture cible

L'itération 2 des agents est terminée. Cette itération reprend ses stories non finies (document-access, integration, infix-grammar, project-config, lgtm-ok, audit-journal, epic-sections) et ajoute une story par évolution décidée le 2026-12-11 en réponse à d'anciennes Open Questions d'epics archivées.

Direction annoncée : la robustesse des agents. Aucune story n'existe encore pour elle.

## Boundaries

project-config ajoute au CLI `rbc` du module `go` le groupe `config` (`check`, `show`, `init`) et fait lire `rbc.yaml` à `rbc hook` et à `rbc harness write` ; audit-journal ajoute à `rbc hook` les événements UserPromptSubmit, PostToolUse et Notification, écrits dans `rbc-audit/` ; ticket-key et version-key ajoutent des clés au frontmatter et à `rbc.yaml` ; version-key fait écrire la clé `rbc` par le Go, jamais par un agent. run-trace fait créer par le harness l'identifiant de run au démarrage de `boss` et l'écrit dans `.harness-state.json`, les rapports en fichier et le journal, sans rien dans le frontmatter des documents. no-git-flow retire `boss … deliver` et le réglage `workBranch` (`go/internal/harness/state.go`). epic-done ajoute le statut `cancelled`, le répertoire `__cancelled/` et les modes `cancel` de storyman et epicman, et touche `go/internal/frontmatter/schema.go`, `go/internal/bulker` et `go/internal/harness`, dont les scans sautent `__cancelled/` comme `__done/`. document-access, integration, no-slang, fix-red-test, grave-objections, review-security, lgtm-ok, epic-sections et infix-grammar touchent des fichiers de prose du plugin (agents, références), infix-grammar aussi la grammaire Go.

## Done

- [document-access](document-access/document-access.story.md) — chaque agent déclare l'interface entre lui et ses documents, en deux sections au texte identique — submitted

## To do

- [integration](integration/integration.story.md) — `boss resolve <integration-source>` intègre une source (MCP, page, epic) via le propriétaire de chaque document — design-file
- [project-config](project-config/project-config.story.md) — modèle et effort de chaque agent, défauts du harnais, dans un `rbc.yaml` lu et validé par l'exécutable Go — design-file
- [audit-journal](audit-journal/audit-journal.story.md) — journal des actions et interruptions écrit dans `rbc-audit/`, activé par une clé de `rbc.yaml` — design-file
- [lgtm-ok](lgtm-ok/lgtm-ok.story.md) — `ok` dans l'`Answer:` d'une Open Question ou d'un Gap vaut `lgtm` — design-file
- [no-slang](no-slang/no-slang.story.md) — le plugin ne définit aucun mot de slang conversationnel — design-file
- [infix-grammar](infix-grammar/infix-grammar.story.md) — règle unique d'écriture d'un INFIX, bijective avec le slug des fichiers, alignée dans agents, références et Go — design-file
- [epic-sections](epic-sections/epic-sections.story.md) — l'epic porte les sections `## Feature Statement` et `## Context`, identiques en français et en anglais — design-file
- [fix-red-test](fix-red-test/fix-red-test.story.md) — un fix passe par tddman avec un test rouge ; le Boss s'arrête sans réessayer si le test ne s'écrit pas — design-file
- [ticket-key](ticket-key/ticket-key.story.md) — clé de ticket sur une story et une epic, obligatoire pour les stories si `rbc.yaml` le demande — design-file
- [no-git-flow](no-git-flow/no-git-flow.story.md) — boss commite sur la branche courante, RBC ne réintègre ni ne livre rien (`deliver` retiré) — design-file
- [free-spike](free-spike/free-spike.story.md) — les agents ne connaissent plus la notion de spike : codebot sans mention ni `Spike: yes/no`, boss sans branche spike — design-file
- [grave-objections](grave-objections/grave-objections.story.md) — les objections graves du reviewer parviennent à Nicolas même en `boss atw`, sans arrêter le run — not-ready
- [review-security](review-security/review-security.story.md) — la review de tddman comprend toujours une vérification de sécurité et de performance — design-file
- [version-key](version-key/version-key.story.md) — tout document YAML écrit par RBC porte en tête une clé `rbc` avec la version qui l'a écrit — design-file
- [epic-done](epic-done/epic-done.story.md) — `rbc:epicman done <epic>` mène l'epic jusqu'à son archivage, sans passer par un `storyman done` par story — design-file
- [run-trace](run-trace/run-trace.story.md) — le journal d'audit trace sous-agents, décisions des hooks et sous-agents en cours, sous un identifiant de run — design-file

## Décisions structurantes

- 2026-12-11 — project-config étend le CLI du module `go` : `rbc config check|show|init`, `rbc hook` injecte au SessionStart et au SubagentStart la table des agents surchargés, `rbc harness write` résout flag, `rbc.yaml`, défaut intégré. Réf : Gap-PROJECTCONFIG-1
- 2026-12-11 — `rbc hook` affiche le message de bienvenue une seule fois, selon un fichier témoin de `${CLAUDE_PLUGIN_DATA}`, et le frontmatter des agents passe à `model: inherit` sans `effort`. Réf : OQ-PROJECTCONFIG-6
- 2026-12-11 — audit-journal ajoute trois événements à `rbc hook` (UserPromptSubmit, PostToolUse, Notification, async) et écrit `${CLAUDE_PLUGIN_DATA}/rbc-audit/<AAAA-MM>.jsonl` ; la clé d'audit vit dans `rbc.yaml` (story project-config). Réf : OQ-AUDITJOURNAL-1
- 2026-12-11 — la story integration est scindée : `document-access` d'abord, puis `integration`, qui en dépend (`dependsOn: document-access`). Réf : OQ-INTEGRATION-4
- 2026-12-11 — l'itération 3 reprend les stories non finies de l'itération 2 et ajoute une story par réponse de Nicolas à d'anciennes Open Questions d'epics archivées (COMPOUNDPLUGIN, QUALITYGATES, WORKTREESYNC, INTEGRATION, BULKERYAML, AUDITJOURNAL).
- 2026-12-12 — un spike n'est pas une story : c'est du code fait à côté, hors du pipeline, sans déclaration de spike ; le harnais n'intervient pas. free-spike perd ses critères de gates levées et devient le retrait de la notion de spike des agents. Réf : OQ-FREESPIKE-1
- 2026-12-12 — `boss … deliver` est retiré de RBC : livrer dépend du flow Git de chacun, chacun ajoute sa propre skill. L'epic `harness-delivery` (`features/harness-delivery/`) doit être modifiée en conséquence (réécrite ou retirée) ; cette modification est hors de cette epic : no-git-flow en dépend sans la porter. Réf : OQ-NOGITFLOW-1
- 2026-12-12 — le harnais, et non l'IA de boss, crée l'identifiant de run au démarrage de `boss` et l'écrit dans `.harness-state.json`, la trace et les rapports en fichier ; rien dans le frontmatter des documents ; vide hors `boss`. Réf : OQ-RUNTRACE-3
- 2026-12-12 — epic-done ajoute le statut `cancelled` (stories et epics) et le répertoire `__cancelled/` ; cela touche `go/internal/frontmatter/schema.go`, et `go/internal/bulker` et `go/internal/harness`, dont les scans sautent `__cancelled/` comme `__done/`. Réf : story epic-done
- 2026-12-12 — epic-done touche aussi `go/internal/bulker` et `go/internal/harness`, dont les scans sautent `__cancelled/` comme `__done/` ; schema.go n'est pas son seul code Go. Réf : Gap-EPICDONE-5
- 2026-12-12 — annuler passe par `rbc:storyman cancel <story>` et `rbc:epicman cancel <epic>`, jamais boss ; un epic qui compte au moins une story DONE part dans `__done/` avec ses stories annulées, sinon dans `__cancelled/`. Réf : OQ-EPICDONE-4
- 2026-12-12 — le Go de l'exécutable `rbc` écrit la clé `rbc`, dans les fichiers YAML entiers comme dans le frontmatter des documents Markdown ; un agent ne l'écrit ni ne la recopie. Réf : OQ-VERSIONKEY-5
- 2026-12-12 — `boss <cible> on <branche>` est refusé comme `deliver` (`boss refused: …`) : l'ignorer en silence commiterait ailleurs que là où l'utilisateur croit. Réf : OQ-NOGITFLOW-2
- 2026-12-12 — une nouvelle sous-commande `rbc run start` crée l'identifiant de run, l'écrit dans `.harness-state.json` et l'affiche ; `boss` l'appelle à son démarrage. Réf : Gap-RUNTRACE-2
- 2026-12-12 — un epic porte une clé optionnelle `status`, seule valeur `cancelled`, absente sinon, sans `statusDate` ni `commit`. Réf : Gap-EPICDONE-1
- 2026-12-12 — Une story `cancelled` porte `statusDate` seul (ni `commit`, ni `branch`). Réf : OQ-EPICDONE-3
- 2026-12-11 — ordre : les dépendances d'abord (document-access avant integration, project-config avant audit-journal et ticket-key, lgtm-ok avant no-slang) ; les stories ready avant celles qui attendent une réponse.

## Hors scope

- La robustesse des agents est une direction de l'itération, sans story pour l'instant.

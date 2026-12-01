---
lastUpdate: '2026-12-01'
feature: drop-batches
infix: DROPBATCHES
status: ACTIVE
reintegration: '2026-12-01'
---
# Story : Supprimer la notion de batch d'epic, les stories partent sur leurs dépendances

## Story

En tant que Nicolas, je veux que la notion de batch disparaisse de Compound, et que les stories d'une epic partent dès que les stories dont elles dépendent sont SUBMITTED, afin qu'une story bloquée en atw n'arrête que les stories qui en dépendent et que les autres soient livrées.

## Contexte & objectif

Les batchs `Batch Bn` sont trop compliqués : un verrou entre batchs, un batch courant, des commandes et un fichier d'état qui en dépendent. En atw, un motif d'arrêt qui touche une seule story arrête tout le run (`agents/boss.md` §Stop list) : si la story 1 bute, les stories 2 et 3, indépendantes, ne sont pas faites.

Décidé avec Nicolas : la feature est supprimée. Le mot sort du langage ubiquitaire, des skills, des agents, des références, du README et du Go. Pas d'alias, pas de lecture de compatibilité : aucun agent ne reconnaît plus une ligne `Batch Bn`. Les epics vivantes qui en portent (`frontmatter`, `harness-delivery`, `harness-mechanics`, `agent-iteration`) sont migrées par epicman : lignes de batch retirées, ordre des stories gardé, chaque « bloqué par » devient un `dependsOn` de la story ; l'ordre seul ne crée aucune dépendance. `__done/` et `__future/` restent intacts.

Ce qui remplace le verrou : les dépendances entre stories. La clé `dependsOn`, réservée aux epics aujourd'hui, s'ajoute au frontmatter des stories : des slugs de features joints par `, `. La section `## Dependencies` reste de la prose ; `dependsOn` est ce que le Boss et le harness lisent. epicman écrit `dependsOn` à la seule migration ; ensuite storyman en est le propriétaire, et une ligne « story à écrire » de l'epic passe ses dépendances à storyman. Un arrêt ne touche que la story et celles qui en dépendent. Même règle en pmf : Pick prend la prochaine epic non bloquée, puis ses stories selon leurs dépendances. Une epic de 12 stories sans regroupement est plus longue à lire : coût accepté. Entre stories qui ne dépendent pas l'une de l'autre, le Boss suit l'ordre de la section À faire de l'epic ; aucun champ de priorité n'est ajouté.

Motifs d'arrêt : seuls le motif 7 et un motif 4 qui porte sur une story arrêtent cette story et ses dépendantes (le Boss, Phase 6 : la règle de saut passe à `dependsOn`). Les motifs 1, 2, 3, 5, 6, un motif 4 sur l'epic et le budget du hook arrêtent le run.

Reprise d'un run : la cible (l'epic, ou la story pour un run sur une story) identifie le run à la place du batch. Un seul drapeau `harness write --target <slug>` remplace `--batch` et `--epic` ; en pmf la cible est une epic et donne le tag de retour arrière. Le fichier d'état garde, par story, son statut dans le run : en cours, soumise, arrêtée avec son motif, sautée. Un `harness write` sur la même cible reprend, sur une autre cible il remplace.

Livraison : l'arrêt par story et le harness sont livrés dans cette story, partie Go d'abord en test d'abord (tddman), partie prose ensuite (codebot), comme drop-roadmap-prepare. `*.archi.md` est édité à la main, sans agent.

Une story SUBMITTED avec un fix ouvert (story submit-with-fix) compte comme SUBMITTED : ses dépendantes partent.

Documents de fix : un seul mode. La clé `grain` (`BATCH | SINGLE`) est supprimée, sans renommage : SINGLE n'a jamais servi. Le seul document de fix est `<owner>.fix.md`, une entrée par bug. Un bug complexe, qui demanderait un brainstorm ou un design, n'est pas un fix : fixman le signale et propose une story (storyman). La ligne `grain:` du document de fix vivant `features/frontmatter/frontmatter.fix.md` est retirée ; `__done/` ne change pas.

## Inventaire à nettoyer

- routine : `skills/compound-routine/SKILL.md` (étape Epic, `nxt`, acronyme `B-<INFIX>-n`), `ubiquitous-language.md` (dont l'entrée « Grain »), `headers.md` (`* Batch Bn`, `outsideBatch`, `Hors batch` / `Outside batch`, marqueur `Grain`), `frontmatter.md` (clé `grain`), les autres références ; skill `commit` ;
- agents : `boss.md` (verrou, batch courant, `boss <epic> batch <Bn>`, en-tête du rapport, règle de saut de la Phase 6), `epicman.md`, `storyman.md` (`update <epic> [Bn]`), `fixman.md` (§Grain et son exemple, description de l'agent), tout autre `agents/*.md` ;
- références : `references/epicman/epic.template.md` (À faire sans `Batch Bn` ni `Hors batch` / `Outside batch`), tout `references/*/` ;
- `README.md` ;
- Go : `harness write --batch`, champ `batch` du fichier d'état, `harness stop` qui ne garde qu'un arrêt, hook Stop `atwTurnEnd`, replay, messages, tests, `*.archi.md` et `go/internal/harness/README.md` ; `grain`, clé requise des `.fix` dans le schéma frontmatter, et le marqueur `Grain` de `marker.go`, avec leurs tests ;
- `features/frontmatter/frontmatter.fix.md` : ligne `grain:`.

## Acceptance Criteria

- AC-DROPBATCHES-1 : Given une epic écrite, mise à jour ou migrée par epicman, When on lit sa section À faire, Then aucune ligne `Batch Bn` ni `Hors batch` / `Outside batch` ; les dépendances d'une story se lisent dans la clé `dependsOn` de son frontmatter, que `frontmatter check` accepte sur une story ; une ligne « story à écrire » passe ses dépendances à storyman, qui les écrit dans `dependsOn`.
- AC-DROPBATCHES-2 : Given un run du Boss sur une epic, When il choisit la story suivante, Then il prend une story ACTIVE dont toutes les stories de `dependsOn` sont SUBMITTED ou DONE, sans attendre les stories dont elle ne dépend pas ; une dépendance pas encore SUBMITTED (DRAFT ou arrêtée) bloque ; les slugs se résolvent dans `features/` puis `__done/` ; un slug sans fichier story n'est pas lancé.
- AC-DROPBATCHES-3 : Given un run atw où la story 1 est arrêtée par le motif 7 ou par un motif 4 qui ne touche qu'elle, y compris le RLOQ de revue non tranché, When le run continue, Then les stories 2 et 3, qui n'en dépendent pas, sont implémentées et soumises ; les stories qui dépendent de la 1, directement ou non, sont sautées ; le rapport nomme la story arrêtée, son motif et, pour chaque story sautée, la cause.
- AC-DROPBATCHES-4 : Given un motif d'arrêt qui ne tient à aucune story (motifs 1, 2, 3, 5, 6, un motif 4 sur l'epic, budget de relances du hook épuisé, `harness write` refusé, une étape de livraison), When il survient, Then tout le run s'arrête, comme aujourd'hui.
- AC-DROPBATCHES-5 : Given le harness, When un run atw ou pmf tourne, Then `harness write` se lance par la cible, sans option de regroupement ; l'état garde le statut de chaque story ; `harness stop --story <story> --motive <n> --detail <text>` garde un arrêt par story, et un arrêt sur RLOQ de revue s'enregistre en motif 7, détail `review RLOQ <clé>` ; le hook `atwTurnEnd` laisse finir le tour quand chaque story est soumise, arrêtée ou sautée, ou sur un arrêt de run ; le replay compte tous les arrêts ; un fichier d'état avec la clé `batch` est refusé, `--reset` le réécrit.
- AC-DROPBATCHES-6 : Given le dépôt hors `features/__done/`, `features/__future/` et les fixtures de test, When on cherche « batch », casse ignorée, dans `skills/`, `agents/`, `references/`, `README.md`, `go/` et les sections À faire des `*.epic.md` de `features/`, ainsi que « grain » dans les mêmes lieux et les `*.fix.md`, Then aucune occurrence ; les tests Go sont réécrits, seules les fixtures sont exemptées ; l'ancienne syntaxe est refusée comme argument inconnu, sans alias (seul `rbc harness write --batch` est testable comme binaire).
- AC-DROPBATCHES-7 : Given les cas limites, When ils sont rejoués, Then un cycle de `dependsOn`, dont l'auto-dépendance, arrête les stories du cycle et laisse partir les autres ; un `dependsOn` vers une story inconnue arrête la story qui le porte ; une dépendance archivée sous `__done/` compte comme livrée ; une story SUBMITTED avec un fix ouvert débloque ses dépendantes ; un À faire réordonné ne crée aucune dépendance.

## Boundaries

```
  Arrow = depends on, from client code to the API it uses.
  Zoom: the packages of the plugin. No loop.

  package `agents`  [modified]
      │ read
      ├───────────────→ package `references`  [modified]
      │ read
      ├───────────────→ package `skills`  [modified]
      │ CLI
      └───────────────→ package `go`  [modified]
```

### library API of package `agents` — modified

```ts
type Story = { feature: string; status: string; dependsOn: string[] }
// boss: `boss <epic>` runs every ACTIVE story whose dependsOn are SUBMITTED or DONE; no batch argument
// boss Stop list: motive 7 and a motive 4 on one story stop that story and its dependants; the others stop the run
// storyman: `update <epic> [with brainstorms]`; owns dependsOn after migration
// fixman: one fix document per owner, one entry per bug; a complex bug → propose a story
```

### library API of package `references` — modified

`references/epicman/epic.template.md` : À faire, une ligne par story, sans regroupement.

### library API of package `skills` — modified

Routine, glossaire, `headers.md` (marqueurs de batch et `Grain` retirés), `frontmatter.md` (`dependsOn` sur `.story`, `grain` retiré des `.fix`), skill `commit`.

### CLI API of package `go` — modified

```
rbc harness write --preset <atw|pmf|…> --target <slug> [--deliver] [--reset]   // --batch and --epic removed; in pmf the target is an epic
rbc harness stop --story <story> --motive <n> --detail <text>   // one stop per story, plus run stops
rbc frontmatter check <target>          // dependsOn accepted on a story: feature slugs joined by ", "; grain no longer a key of .fix
hook Stop atwTurnEnd                    // ends the turn when every story is submitted, stopped or skipped
```

## Documentation updates

- change la routine (étape Epic, `nxt`, mots, acronymes) dans `skills/compound-routine/SKILL.md` — why : plus de batch, les stories partent sur `dependsOn`
- change `skills/compound-routine/references/ubiquitous-language.md` — why : retirer batch, `B-<INFIX>-n` et « Grain », définir `dependsOn` d'une story
- change `README.md` — why : `boss <epic> batch <Bn>` et `storyman update <epic> [Bn]` disparaissent
- change `go/internal/harness/README.md`, `harness.archi.md`, `rbc.archi.md` et `go.archi.md` — why : `harness write --target`, arrêts par story
- change `rb-compound.archi.md` — why : il porte `[batch <Bn>]`, retiré

## Dependencies

- Dep 1 : tdd-review-loop porte la même règle en OQ-TDDREVIEW-5 ; cette story la livre dans le Boss et le harness, tdd-review-loop s'y appuie.

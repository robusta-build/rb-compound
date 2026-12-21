---
epic: frontmatter
infix: FRONTMATTER
version: MVP
---
# Epic : Un frontmatter YAML standard sur les documents Compound


## Epic

En tant que Nicolas, je veux que les epics, stories, design files et brainstorms portent leurs métadonnées dans un frontmatter YAML standard, et qu'un petit programme déterministe migre et vérifie un projet entier, afin de remplacer les marqueurs gras du corps (`**Status :**`, `**Epic :**`, `**Infix :**`…) et d'ouvrir la voie à des plugins plus riches construits sur ces documents.

## Contexte & architecture cible

Aujourd'hui les métadonnées sont des lignes grasses dans le corps, en deux séries de marqueurs, française et anglaise (`skills/compound-routine/references/headers.md`). Chaque lecteur (nxt, storyman, epicman, designman, bsman, doneman, boss, bulker) connaît les deux séries et les cherche par `grep`.

Cible : un bloc `---` en tête de fichier, des valeurs typées (chaîne, nombre, booléen), aucune valeur structurée pour l'instant : en avoir besoin signalerait probablement un problème de modèle. Une seule série de clés anglaises en camelCase (`lastUpdate`, `epic`, `infix`, `status`, `statusDate`, `commit`, `branch`, `version`, `module`, `dependsOn`). `status` ne porte que le mot (`ACTIVE`, `SUBMITTED`, `LANDED`, `DONE`). Les documents visés sont `*.epic.md`, `*.story.md`, `*.design.md`, `*.brainstorm.md`, `*.fix.md`, partout y compris sous `__done/` et `__future/`. `.bulk.md` (généré) et `.prd.md` (legacy) restent tels quels.

Le programme est déterministe, sans agent : migrer à la main ou par agent coûte trop cher et sera répété. La migration est transitoire, mais elle doit tourner sur le PC de travail de Nicolas (Windows). Le programme vit donc dans ce dépôt, dans le module Go `go/` (package `go/internal/frontmatter`), embarqué par un skill `rb-compound:frontmatter` ; après un push ici et un pull ou une mise à jour du plugin ailleurs, Nicolas le lance sur les projets des autres machines. Précédent : `bulker` (sources TypeScript dans `bulker/`, construit dans `skills/bulkman-method/scripts/`, lancé avec `node`).

Go : Node et Python ne sont pas disponibles sur les machines des développeurs, Windows compris. Go devient la seule technologie des programmes du plugin : un exécutable autonome par plateforme (macOS ARM et Intel, Windows x64 et ARM, Linux x64), construit d'une seule source, lancé sur place depuis le dossier du plugin, sans Node, sans Python, sans élévation de droits. Un seul module Go dans `go/` à la racine du plugin, un seul exécutable à sous-commandes (`hook`, `bulker`, `frontmatter`), les binaires dans `go/bin/` (un `bin/` à la racine est refusé par claude.ai et Cowork). Le hook `SessionStart` (`hooks/session-start.mjs`) et `bulker` sont réécrits en Go ; `@masala/parser` est abandonné. Seul macOS est testé ici.

Les lecteurs lisent le frontmatter d'abord et gardent les marqueurs gras en repli, le temps que chaque machine soit migrée ; une épique dédiée retire le repli quand tous les projets sont migrés.

Ordre : cette épique passe avant la famille `harness` (`harness`, `harness-mechanics`, `harness-delivery`, `harness-tuning`), décision de Nicolas : elle en est un prérequis. Les `**Depends on :**` de ces épiques se posent de leur côté.

Effet sur `harness` : le YAML est lu par une bibliothèque Go compilée dans l'exécutable. La contrainte de `harness.epic.md` §Contraintes (« Node 20.11+, un script lit du JSON, pas du YAML ») devient fausse une fois cette épique livrée : un programme Go lit du YAML, sans Node. À revoir côté `harness`, pas ici. Idem pour README §Compatibility (Node 20.11+) et §bulker, à réécrire quand le Go est livré.

## Boundaries

Zoom : les packages du plugin. Aucun `roadmap.yaml` à la racine : pas de module déclaré. Les noms sont des esquisses, fixés par designman. Tout repose sur la fondation Go de `frontmatter-go`.

```likec4
specification {
  element package
  element external
  tag new
  tag modified
}
model {
  frontmatter = package 'internal/frontmatter' {
    #new
    description 'frontmatter-schema, frontmatter-parser, frontmatter-migrate'
  }
  bulker = package 'internal/bulker' {
    #modified
    description 'frontmatter-bulker, bulker-yaml, bulker-show'
  }
  hook = package 'internal/hook' {
    #modified
    description 'frontmatter-hook'
  }
  frontmatterSkill = external 'skill rbc:frontmatter'
  bulkAgents = external 'agents rbc:bulkman, rbc:boss'
  clientTool = external 'client externe'
  frontmatterSkill -> frontmatter 'CLI'
  bulkAgents -> bulker 'CLI'
  clientTool -> bulker 'CLI'
  bulker -> frontmatter 'library'
  hook -> frontmatter 'library'
}
```

### library API of package `frontmatter` — new

Client code: package `bulker`, hook `SessionStart` ; plus tard, les hooks de `harness-mechanics`.

```go
// Delivered by frontmatter-parser (go/internal/frontmatter). Meta: the 14 keys of
// frontmatter-schema, ordered entries, each value one scalar read as text.
type Meta []Entry

type Document struct { Meta Meta; Body string }

// Parse reads YAML on go.yaml.in/yaml/v3, strictly then by line repair: a repaired line
// is reported. A structured value is a *LineError naming the line.
func Parse(text string) (doc Document, repairs []Repair, err error)

// Stringify writes the frontmatter in key order; an empty Meta writes no block.
func Stringify(doc Document) (string, error)
```

### CLI API of package `frontmatter` — new

- Lancement : skill `rb-compound:frontmatter` (livré par `frontmatter-migrate`), sous-commande `frontmatter` de l'exécutable unique (sources dans `go/internal/frontmatter`, binaires dans `go/bin/`), sans agent ; exécutable autonome par plateforme, lancé sur place, choisi par OS sans shell (story `frontmatter-go`). La sous-commande `frontmatter` est livrée avec `migrate` et `check` (`frontmatter-migrate`).
- `frontmatter migrate <target> [--dry-run] [--json]` : migre les documents du projet ou de l'epic cible (`.epic`, `.story`, `.design`, `.brainstorm`, `.fix`, `__done/` et `__future/` compris), rapporte ce qu'il écrit ; `--dry-run` liste les fichiers archivés touchés
- `frontmatter check <target> [--json]` : signale un frontmatter absent, invalide ou à valeur structurée
- Exit codes : 0 succès (un run sans effet compris), 1 usage, 2 cible hors du projet Claude, 3 document en conflit ou illisible, 4 échec d'écriture. À fixer par designman sur le modèle de `bulker`.

### library API of package `bulker` — modified

Réécrit en Go par `frontmatter-bulker` (`go/internal/bulker`, sous-commande `bulker`) ; le TypeScript, `skills/bulkman-method/scripts/` et `@masala/parser` sont supprimés. `bulker` lit la clé `infix` du frontmatter via `Codec`, avec le marqueur gras en repli. Avec `frontmatter-bulker`, le comportement et les commandes de `bulker` ne changent pas. `bulker-yaml` ajoute `Convert` ; le modèle du bulk et ses deux adaptateurs, YAML et Markdown, restent du code interne derrière `Command`.

Client code: `cmd/rbc`, qui n'appelle que `Command`.

```ts
// internal/bulker/command.go, enregistré par cmd/rbc
type Form = "yaml" | "markdown";                 // FormYAML, FormMarkdown (bulker-yaml)
type Options, Report

interface Command {
  Name(): string;                                // `bulker`
  Run(args: string[], stdio: cli.Stdio): number; // rassemble dans les formes nommées, montre, résout ou convertit ; code de sortie
}
// exportés : Gather(target, forms, opts), Resolve(target, opts) (frontmatter-bulker, formes nommées par bulker-yaml) ; Convert(bulkFile, to, opts), un fichier de bulk (bulker-yaml)
```

### CLI API of package `bulker` — modified

Sous-commande `bulker` de l'exécutable `rbc` (`bulker.Command`), modifiée par `bulker-yaml`, puis par `bulker-show` (`show`).

```
rbc bulker <target> [--yaml] [--markdown] [--if-exists] [--json] [--dry-run]
rbc bulker show <target>        (aucune option)
rbc bulker resolve <target> [--json] [--dry-run] [--if-exists]
rbc bulker convert <bulk file> --to yaml|md [--json] [--dry-run]
rbc bulker --help | --version
fichiers : <epic>.bulk.yaml (YAML 0.2, plat : rbc, project, module, epic,
           infix, title, featureStatement, context, questions)
           <epic>.bulk.md (Markdown), dans le dossier de l'epic
codes : 0 fait, 1 usage ou rassemblement et conversion refusés, 2 hors du projet,
        3 préflight de resolve, 4 écriture (dans show : stdout en échec)
stdout : le rapport, --json version 2 ; dans show, le bulk YAML 0.2
stderr : dans show, le rapport JSON version 2 au code 0, sinon la cause en clair
```

`show` n'écrit rien dans le projet et ne lit que les sources : un bulk sur disque ne change pas sa sortie. Un epic sans question en attente donne `questions: []`. Hors du code 0, stdout est vide, sauf au code 4 où le bulk peut être tronqué. Un dossier nommé `show` se rassemble par `./show`.

Un rassemblement porte au moins `--yaml`, `--markdown` ou `--if-exists`, sinon c'est une erreur d'usage, il n'y a pas de défaut (`--yaml --markdown` écrit les deux). `--if-exists`, dans un rassemblement comme dans `resolve` : sans forme sur disque, code 0 et rien d'écrit ; seule, elle reconstruit les formes sur disque sans en créer. `<target>` accepte aussi `<epic>.bulk.yaml`, comme `<epic>.bulk.md` ; `resolve` et `convert` lisent l'une ou l'autre forme. Toute écriture lit les Answers de chaque forme sur disque et réécrit chaque forme présente en plus des formes demandées ; deux Answers remplies différentes pour une même entrée arrêtent l'écriture sans rien écrire : code 3 dans `resolve`, code 1 dans un rassemblement ou une conversion.

Client code: `rbc:bulkman` (`--markdown`, `--yaml` sur `rbc:bulkman <epic> yaml`), `rbc:boss` (`--if-exists`, aucune forme nommée) ; le client externe lit le bulk par `show`, sans fichier, ou appelle le CLI ou bulkman, crée la forme YAML et y ajoute `project` et `module`. Aucun agent n'appelle `show`.

## Fait

- [frontmatter-schema](__done/frontmatter-schema/frontmatter-schema.story.md) — Les clés du frontmatter (une série anglaise), leurs types et la table marqueur gras vers clé, `.fix.md` compris — done
- [frontmatter-go](__done/frontmatter-go/frontmatter-go.story.md) — Fondation Go : module unique `go/`, exécutable à sous-commandes, binaires par plateforme commités dans `go/bin/`, lancés par OS sans shell — done
- [frontmatter-parser](frontmatter-parser/frontmatter-parser.story.md) — Lecture et écriture du frontmatter par une bibliothèque YAML Go, lecture tolérante du YAML mal formé — submitted
- [frontmatter-migrate](__done/frontmatter-migrate/frontmatter-migrate.story.md) — Migration et contrôle d'un projet entier, `__done/` et `__future/` compris, et le skill `rb-compound:frontmatter` — done
- [frontmatter-hook](frontmatter-hook/frontmatter-hook.story.md) — Le hook `SessionStart` réécrit en Go — submitted
- [frontmatter-bulker](__done/frontmatter-bulker/frontmatter-bulker.story.md) — `bulker` réécrit en Go, lisant le frontmatter, marqueurs gras en repli — done
- [frontmatter-agents](__done/frontmatter-agents/frontmatter-agents.story.md) — Templates, skills, agents et README passent au frontmatter, marqueurs gras en repli — done
- [frontmatter-dogfood](__done/frontmatter-dogfood/frontmatter-dogfood.story.md) — Migration des `features/` de rb-compound vers le frontmatter — done
- [bulker-yaml](__done/bulker-yaml/bulker-yaml.story.md) — `rbc bulker` produit le bulk d'epic en YAML 0.2, un modèle, deux adaptateurs, conversions par le code — done
- [bulker-show](bulker-show/bulker-show.story.md) — `rbc bulker show` donne sur stdout le bulk YAML d'un epic, sans rien écrire dans le projet — submitted

## À faire

- [rbc-standard](rbc-standard/rbc-standard.story.md) — Contrat écrit : une clé de frontmatter tierce n'est jamais une erreur, retirée ni réordonnée — ready

## Décisions structurantes

- 2026-11-28 — Les epics, stories, design files et brainstorms portent un frontmatter YAML standard à la place des marqueurs gras du corps. Pourquoi : les marqueurs gras en deux séries sont jugés barbares ; un standard ouvre la voie à des plugins plus riches.
- 2026-11-28 — Les valeurs sont typées : chaîne, nombre, booléen. Une valeur structurée est possible plus tard, pas voulue maintenant. Pourquoi : en avoir besoin signalerait probablement un problème.
- 2026-11-28 — La migration et la mise à jour d'un projet entier sont faites par un programme déterministe, pas par des agents. Pourquoi : le coût agentique est trop élevé pour un travail répété.
- 2026-11-28 — Le programme vit dans rb-compound et tourne sous Windows, macOS et Linux. Pourquoi : la migration est transitoire mais doit s'exécuter sur les projets du PC de travail, après un pull ou une mise à jour du plugin.
- 2026-11-28 — Cette épique passe avant la famille `harness`. Pourquoi : les hooks et fichiers d'état du harnais liront ces documents.
- 2026-11-28 — `status` ne porte que le mot (`ACTIVE`, `SUBMITTED`, `LANDED`, `DONE`) ; la date, le commit et la branche vont dans `statusDate`, `commit` et `branch`, lus par doneman et nxt. Pourquoi : une chaîne composite est une structure déguisée.
- 2026-11-28 — `.fix.md` porte un frontmatter aux mêmes clés et à la même migration ; `.bulk.md` n'en porte pas (généré, réécrit à chaque run de `bulker`) ; le `.prd.md` legacy reste tel quel. Pourquoi : un fix est écrit par un agent et lu comme une story.
- 2026-11-28 — Une seule série de clés anglaises en camelCase, quelle que soit la langue du projet ; la langue ne touche plus que le corps. Pourquoi : deux séries obligeraient chaque lecteur, hooks du harnais compris, à connaître les deux.
- 2026-11-28 — Les lecteurs lisent le frontmatter d'abord et les marqueurs gras en repli, retiré par une épique dédiée quand tous les projets sont migrés. Pourquoi : les projets des autres machines sont migrés après un pull.
- 2026-11-28 — La migration couvre aussi `__done/` et `__future/`, `--dry-run` listant les fichiers archivés touchés. Pourquoi : les lecteurs cherchent dans `__done/` ; c'est la seule écriture de Compound dans `__done/`.
- 2026-11-28 — Le programme est lancé par un nouveau skill `rb-compound:frontmatter`, sans agent. Pourquoi : un skill donne à Nicolas une commande documentée sous Windows. Le mode de lancement est décidé : Go ; l'emplacement des sources, voir la décision sur le module `go/`.
- 2026-11-28 — Le frontmatter est lu par une bibliothèque YAML Go compilée dans l'exécutable, pas par un lecteur maison. Il doit marcher sous macOS, Windows et Linux ; seul macOS est testé ici. Un programme peut lire du YAML : la contrainte de `harness` « Node 20.11+, un script lit du JSON, pas du YAML » est à revoir côté `harness`. Pourquoi : un programme lisant du YAML n'est pas un souci pour Nicolas. Remplace le lecteur « bundlé » côté Node.
- 2026-11-28 — Go est la seule technologie des programmes du plugin : un exécutable autonome par plateforme (macOS ARM et Intel, Windows x64 et ARM, Linux x64), construit d'une seule source, lancé sur place depuis le dossier du plugin, sans Node, sans Python, sans élévation de droits. Le hook `SessionStart` (`hooks/session-start.mjs`) et `bulker` (`bulker/`, TypeScript) sont réécrits en Go ; `@masala/parser` est abandonné. Pourquoi : Node et Python ne peuvent pas être supposés sur les machines des développeurs, Windows compris. Remplace le lancement par `node` (skill, bulker) et le mode de lancement ouvert.
- 2026-11-28 — Le YAML mal formé doit être lu, tolérance comprise. Le choix de la bibliothèque revient à la story `frontmatter-parser` ; fait connu : `gopkg.in/yaml.v3` n'est plus maintenue depuis avril 2025, reprise par l'organisation YAML sous `go.yaml.in/yaml/v3`. Piste pour la story : lecture stricte d'abord, puis repli ligne à ligne `key: value` qui répare aussi `key:value` et rapporte chaque ligne réparée. Pourquoi : les documents écrits à la main portent des erreurs de frappe.
- 2026-11-28 — La fondation Go (module, binaires par plateforme commités dans le dépôt, lancement du bon binaire par OS sans shell depuis `hooks.json` et les skills) précède le parser ; le port du hook et celui de bulker rejoignent l'épique, et `frontmatter-bulker` devient la réécriture Go de bulker lisant le frontmatter. Pourquoi : tout programme du plugin en dépend. À noter côté harnais : README §Compatibility (Node 20.11+), README §bulker et la contrainte « Node 20.11+, un script lit du JSON, pas du YAML » deviennent faux une fois livré.
- 2026-11-28 — Un seul module Go dans `go/` à la racine du plugin, un seul exécutable à sous-commandes (`hook`, `bulker`, `frontmatter`) ; le package `frontmatter` vit dans `go/internal/frontmatter`, les binaires dans `go/bin/`. Pourquoi : un `bin/` à la racine est refusé par claude.ai et Cowork. Remplace la décision « Sources dans `frontmatter/` à la racine ». Source : `frontmatter-go` (Gap-GOFOUNDATION-7).
- 2026-11-28 — Sur macOS et Linux l'entrée est un script `/bin/sh`, sous Windows un lanceur `.exe` Go ; les binaires par plateforme sont commités avec `fingerprint.txt`, et `go run ./cmd/build check` (0 synchronisé, 3 écart) se lance à la main au submit d'une story dont les commits touchent `go/`. Pourquoi : `hooks.json` ne sélectionne pas par OS, et un Mach-O et un ELF ne partagent pas un chemin. Source : `frontmatter-go`.

- 2026-11-28 — Le frontmatter porte 14 clés ; chaque valeur est un scalaire lu comme texte, quoi que le YAML résolve (sha, date, branche `no` ou `2026` reviennent à l'identique). `LANDED` et `READY` restent valides sur une story comme legacy ; une réouverture en `ACTIVE` retire `statusDate`, `commit` et `branch`. Pourquoi : un sha `1e10234` ou une branche `null` ne doivent pas changer de type. Précise la décision du 2026-11-28 sur les valeurs typées (chaîne, nombre, booléen) : seul le texte est lu pour l'instant. Source : `frontmatter-schema`.
- 2026-11-28 — Un fichier qui porte à la fois un frontmatter et des marqueurs gras : le frontmatter gagne, les lignes grasses de même valeur sont retirées, une valeur différente laisse le fichier intact et figure au rapport. Pourquoi : un second run sur un projet migré n'écrit aucun fichier.
- 2026-11-28 — Chaque fichier garde ses fins de ligne (CRLF ou LF) et son absence de BOM ; le frontmatter écrit les reprend. Pourquoi : le diff git d'une migration se limite à l'en-tête.
- 2026-11-28 — Les agents modifient le frontmatter avec Edit sur la ligne concernée, comme avec les marqueurs gras ; le programme ne fait que `migrate` et `check`. Pourquoi : un aller-retour par le programme pour changer une ligne est plus lourd.

- 2026-12-10 — L'épique se rouvre pour deux stories, `rbc-standard` et `bulker-yaml`, demandées par Nicolas depuis le projet Rooftop. `rbc-standard` : RBC est un standard, une clé de frontmatter inconnue ajoutée par un outil tiers n'est jamais une erreur et n'est jamais retirée ni réordonnée par un écrivain, contrat écrit pour les tiers (source : OQ-STDCREATION-2 de l'epic `standard-creation` de Rooftop). `bulker-yaml` : `rbc bulker` produit le bulk d'epic en YAML 0.2, qui devient la base, un modèle unique, deux adaptateurs YAML et Markdown, conversions dans les deux sens par le code de `bulker`, jamais par un agent, Skyscraper n'ajoute que `project` et `module` (source : Gap-OQFORMAT-6 de la story `oq-bulk-format` de Rooftop). Pourquoi : le package `bulker` figure dans les Boundaries de l'épique et le schéma du frontmatter y est défini. Les stories portent leur attente dans leur `dependsOn` (`resolved-key`, `answer-resolve`).

- 2026-12-19 — Le bulk YAML 0.2 s'écrit dans `<slug>.bulk.yaml`, dans le dossier de l'epic à côté de `<slug>.bulk.md`, et `resolve` et `convert` l'acceptent comme cible. Pourquoi : même nom, même dossier, l'extension dit la forme. Réf : Gap-BULKERYAML-6
- 2026-12-19 — Toute écriture de `bulker` (rassemblement, conversion, resolve) lit les Answers de chaque forme sur disque et réécrit chaque forme présente en plus de celles demandées ; une Answer remplie dans une seule forme est gardée, deux Answers remplies différentes pour une même entrée arrêtent l'écriture sans rien écrire, code 3 dans `resolve`, code 1 dans un rassemblement ou une conversion. Pourquoi : les formes ne divergent jamais, et 3 reste le code du seul préflight de `resolve`. Réf : OQ-BULKERYAML-10
- 2026-12-19 — Le modèle du bulk et ses deux adaptateurs, YAML et Markdown, sont du code interne de `go/internal/bulker`, derrière `Command` ; `Convert` rejoint `Gather` et `Resolve` parmi les exportés. Pourquoi : `cmd/rbc` n'appelle que `Command`, et aucun second client du module `go` n'a besoin du modèle. Réf : OQ-BULKERYAML-11
- 2026-12-19 — `bulker-yaml` se rouvre (commit `c60c65d`) : parmi les agents, seul `rbc:bulkman` connaît la forme YAML du bulk, `rbc:bulkman <epic> yaml` rassemble en YAML et `rbc:bulkman <epic>` en Markdown. Boss applique les Answers par `rbc bulker resolve <epic> --if-exists` et resynchronise par `rbc bulker <epic> --if-exists`, sans nommer de forme ; donebot supprime chaque `<epic>.bulk.*` ; `harness check clean` compte `<epic>.bulk.yaml` comme le bulk de son epic. Pourquoi : décision de Nicolas, la forme YAML sert les clients externes, pas la routine. Remplace la décision du 2026-12-19 « Boss reconstruit chaque forme du bulk présente sur disque, `--yaml`… `--markdown`… » (Gap-BULKERYAML-8).
- 2026-12-19 — Un rassemblement accepte `--if-exists` : il reconstruit les formes sur disque sans en créer, et n'écrit rien sans forme sur disque (code 0) ; sans `--yaml`, `--markdown` ni `--if-exists`, c'est une erreur d'usage (code 1). Pourquoi : l'option existe déjà dans `resolve` et garde son sens, rien quand aucun bulk n'est sur disque.

- 2026-12-21 — Le client externe lit le bulk YAML d'un epic par une sous-commande sans option, `rbc bulker show <target>`, bulk sur stdout et rapport sur stderr ; aucune option ne combine des formats. `bulker-show` passe avant `rbc-standard`, en priorité absolue. Pourquoi : décision de Nicolas, deux formats nommés dans un même appel ne disent pas lequel décrit quoi.
- 2026-12-21 — `show` nomme dans `unparsable` chaque dossier de l'epic qui ne s'ouvre pas (`path` le dossier, `line` 1, `reason` la cause), sort en 0 et rassemble les autres documents ; le balayage et le rapport des autres commandes ne changent pas. Pourquoi : un `questions: []` muet ferait croire au client que rien n'attend. Réf : Gap-BULKER_SHOW-1
- 2026-12-21 — Quand stdout échoue pendant l'écriture du bulk, `show` sort en 4 avec la cause en clair sur stderr ; stdout peut alors porter un bulk tronqué. Pourquoi : avec 0, le client prendrait un bulk tronqué pour un bulk complet, et 4 est déjà le code d'un échec d'écriture. Réf : OQ-BULKER_SHOW-2

## Hors scope

- Les plugins plus riches construits sur le frontmatter.
- Les valeurs structurées (listes, objets) dans le frontmatter.
- Le corps des documents : sa langue, ses sections et ses titres ne changent pas.
- Les autres fichiers (`ubiquitous-language.md`, `root.archi.md`, README) et les `.prd.md` legacy.
- Les stories de la famille `harness`, et leurs `**Depends on :**` vers cette épique.

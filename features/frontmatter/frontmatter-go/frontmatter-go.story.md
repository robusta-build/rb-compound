# Story : La fondation Go du plugin

**Dernière mise à jour :** 2026-11-28
**Feature :** frontmatter-go
**Infix :** GOFOUNDATION
**Status :** ACTIVE

## Story

En tant que Nicolas, je veux un module Go dont les exécutables, un par plateforme, sont construits d'une seule source, commités dans le dépôt et lancés sans shell par `hooks.json` et les skills, afin que tout programme du plugin tourne sur une machine sans Node ni Python.

## Contexte & objectif

Node et Python ne sont pas disponibles sur les machines des développeurs, Windows compris. L'epic fait de Go la seule technologie des programmes du plugin. Cette story pose le socle que `frontmatter-parser`, `frontmatter-hook` et `frontmatter-bulker` utilisent : le module, la construction multiplateforme, le choix du bon exécutable par OS, et un premier programme minimal qui prouve la chaîne de bout en bout.

Elle n'écrit aucune logique métier : ni parser, ni migration, ni port du hook ou de bulker. Seul macOS est exécuté ici, et la machine de l'auteur est Intel : le binaire macOS ARM est construit, non exécuté, comme ceux de Windows et de Linux.

## Plateformes et lancement

- Plateformes : macOS ARM et Intel, Windows x64 et ARM, Linux x64.
- Un seul module Go dans `go/`, package `frontmatter` dans `go/internal/frontmatter`. Sources dans le dépôt, binaires construits dans `go/bin/` et commités (`rb-compound-<os>-<arch>`, `.exe` sous Windows) : un `git pull` ou une mise à jour du plugin suffit, sans compilateur côté utilisateur. Ces noms sont internes, designman peut les changer.
- Un seul exécutable par plateforme, à sous-commandes (`hook`, `bulker`, `frontmatter`) : cinq binaires commités, une seule construction.
- Construction sans cgo et sans bibliothèque au-delà de celles de l'OS lui-même (Linux entièrement statique ; macOS lie `libSystem`, Windows ses DLL système), symboles retirés, options reproductibles ; bibliothèque standard de Go seule dans cette story.
- Les binaires sont reconstruits et commités uniquement quand les sources changent, jamais pour un commit cosmétique : cela borne la croissance de l'historique.
- Pas de signature des binaires ; le premier essai réel sous Windows est la migration lancée sur le PC de travail.
- Lancement sur place depuis le dossier du plugin, sans shell, sans élévation de droits, depuis `hooks.json` (`${CLAUDE_PLUGIN_ROOT}`) et depuis les skills. « Sans shell » veut dire : ni forme shell, ni Git Bash, ni PowerShell.
- `hooks.json` ne choisit pas par OS : un lanceur par OS, nommé dans `hooks.json`. Sur macOS et Linux, un script `/bin/sh` démarré par le noyau via son shebang ; sous Windows, un lanceur `.exe` écrit en Go.

## Hors périmètre

- Parser, migration, port du hook, port de bulker.
- Signature et notarisation des binaires, CI de release.
- Toute modification de `hooks.json` : le premier hook vivant est celui de `frontmatter-hook`.
- Une politique d'entreprise Windows qui bloque un `.exe` non signé, et le verrou d'un `.exe` en cours d'exécution pendant une mise à jour : documentés, non résolus ici.

## Acceptance Criteria

- AC-GOFOUNDATION-1 : Given les sources du module Go, When on lance la construction sur macOS, Then un exécutable sans cgo et sans bibliothèque au-delà de celles de l'OS lui-même est produit pour chacune des cinq plateformes, au bon format pour son OS et son architecture, sans dépendance à l'installation de Go sur la machine qui l'exécute
- AC-GOFOUNDATION-2 : Given les exécutables construits et commités, When un clone neuf est lancé sur le même Mac, sans `go`, `node` ni `python` dans le `PATH`, Then le programme est lançable ; ce clone sans outils remplace l'autre poste, qui n'est pas exécuté ici
- AC-GOFOUNDATION-3 : Given une plateforme parmi les cinq, définie par son OS et son architecture, When `hooks.json` ou un skill choisit le programme, Then c'est l'exécutable de cette plateforme qui est désigné, sans shell (ni forme shell, ni Git Bash, ni PowerShell), sans élévation de droits, depuis le dossier du plugin ; ce choix est vérifié pour les cinq plateformes sans exécuter les fichiers
- AC-GOFOUNDATION-4 : Given la plateforme de la machine (macOS Intel), When le programme minimal est lancé par le même chemin que celui d'un hook, Then il répond avec succès par une ligne et un code de sortie 0 ; c'est la seule plateforme exécutée
- AC-GOFOUNDATION-5 : Given des sources modifiées sans reconstruction, ou des binaires reconstruits mais non commités, When le contrôle est lancé à la main par l'étape submit de la routine, Then l'écart entre les sources et les binaires commités est signalé ; ni hook git ni CI, et l'empreinte est lue dans les fichiers commités, pas dans l'arbre de travail
- AC-GOFOUNDATION-6 : Given les cas limites métier, When ils sont rejoués, Then une plateforme sans exécutable correspondant échoue avec un message qui nomme l'OS et l'architecture ; un exécutable sans droit d'exécution échoue avec un message qui nomme le fichier et la permission manquante ; un chemin de plugin contenant des espaces ou des accents se lance ; Windows sans Git Bash se lance ; Windows ARM qui émule x64 et déclare `amd64` lance le programme de l'architecture déclarée ; deux reconstructions des mêmes sources donnent les mêmes octets, ou le contrôle ne dépend pas de ces octets ; un hook en échec ne bloque jamais le démarrage d'une session

## Boundaries

Zoom : les packages du plugin. Les noms sont une esquisse, fixée par designman.

```
  Arrow = depends on, from client code to the API it uses.

  hooks.json (SessionStart)        skills *-method
         │ CLI                          │ CLI
         ↓                              ↓
  executable `rb-compound` (Go), one per platform  [new]
         ↑
         │ CLI (build, check; maintainer only)
  build tooling [new]
```

### CLI API of the Go foundation executable — new

Client code: `hooks.json` (hook `SessionStart`), les skills `*-method`, et plus tard les sous-commandes `hook`, `bulker` et `frontmatter`.

- Invocation : `<executable> <subcommand> [args]`, lancé depuis le dossier du plugin.
- Programme minimal : une sous-commande qui prouve la chaîne, une ligne sur la sortie standard, code de sortie 0. Son nom est fixé par designman.
- Codes de sortie : 0 succès ; le reste fixé par designman sur le modèle de `bulker`.

### CLI API of the build tooling — new

Client code : Nicolas au submit ; rien à l'exécution.

- `build` : produit les cinq exécutables et inscrit l'empreinte des sources à côté d'eux. Code 0 en cas de succès.
- `check` : recalcule l'empreinte des sources et la compare à celle inscrite à la construction. Code 0 si égales, non nul sinon.

### Launch rule — new

Pas une API : une règle de `hooks.json` et des skills qui choisit le fichier par OS et architecture, par le lanceur par OS décrit plus haut (script `/bin/sh` sur macOS et Linux, `.exe` Go sous Windows).

Les dépendances vont dans un seul sens : hooks et skills vers l'exécutable ; l'outil de construction n'est appelé par rien à l'exécution.

## Documentation updates

- changer la section Compatibility du `README.md` : Node 20.11+ n'est plus requis une fois les programmes portés ; cette story ajoute la ligne Go et les cinq plateformes
- créer la description de la construction et du lancement dans `frontmatter/README.md` (ou le dossier des sources Go) — pourquoi : une machine sans Go doit savoir quoi lancer, et Nicolas comment reconstruire ; y signaler qu'une politique Windows peut bloquer un `.exe` non signé
- changer `rb-compound.archi.md` : le module Go figure dans la carte du plugin
- changer l'étape submit de `skills/compound-routine/SKILL.md` : elle lance `go run ./cmd/build check` quand les commits d'une story touchent `go/` (AC-GOFOUNDATION-5)

## Dependencies

- Dep 1 : `frontmatter-schema` livré. Cette story bloque `frontmatter-parser`, `frontmatter-hook`, `frontmatter-bulker` et `frontmatter-migrate` (Batch B2 de l'epic).

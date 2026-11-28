# Story : La fondation Go du plugin

**Dernière mise à jour :** 2026-11-28
**Feature :** frontmatter-go
**Infix :** GOFOUNDATION
**Status :** SUBMITTED (2026-11-28, commit 8229f13)

## Story

En tant que Nicolas, je veux un module Go dont les exécutables, un par plateforme, sont construits d'une seule source, commités dans le dépôt et lancés sans shell par `hooks.json` et les skills, afin que tout programme du plugin tourne sur une machine sans Node ni Python.

## Contexte & objectif

Node et Python ne sont pas disponibles sur les machines des développeurs, Windows compris. L'epic fait de Go la seule technologie des programmes du plugin. Cette story pose le socle des stories suivantes : le module, la construction multiplateforme, le choix du bon exécutable par OS et un programme minimal (`version`) qui prouve la chaîne. Aucune logique métier. Seul macOS Intel est exécuté ; les autres binaires sont construits, non exécutés.

## Delivered

### Requirements

- R-GOFOUNDATION-01 : Module `go` holds every Go source of the plugin, standard library only, toolchain pinned.
- R-GOFOUNDATION-02 : `build` produces, in `go/bin/`, the five targets, `rb-compound.exe` and `rb-compound`, mode 0755, with the flags written only in `cmd/build`.
- R-GOFOUNDATION-03 : Two builds of the same sources with the pinned toolchain give the same bytes; a build over unchanged sources leaves `git status` clean.
- R-GOFOUNDATION-04 : `bin/fingerprint.txt` is written last, only after every file of `go/bin/` was written.
- R-GOFOUNDATION-21 : A hook names `${CLAUDE_PLUGIN_ROOT}/go/bin/rb-compound` in exec form; a skill names the same path, with `.exe` on Windows.
- R-GOFOUNDATION-22 : The entry selects the target from the declared OS and architecture, and locates it next to itself.
- R-GOFOUNDATION-23 : No target for the platform: exit 127, stderr naming the OS and the architecture as declared.
- R-GOFOUNDATION-24 : Target without execute permission: exit 126, stderr naming the file and the missing execute permission.
- R-GOFOUNDATION-25 : An entry never exits 2, never needs elevation, never reads `PATH` to find its target.
- R-GOFOUNDATION-26 : The Windows launcher passes args, stdio, environment and working directory to the target and returns its exit code.
- R-GOFOUNDATION-41 : Subcommands are `cli.Command` values dispatched by `cli.Dispatch`; this story registers `version` only.
- R-GOFOUNDATION-42 : `version` prints one line with OS, architecture and fingerprint prefix, exit 0.
- R-GOFOUNDATION-43 : A missing or unknown subcommand prints the usage on stderr, exit 1.
- R-GOFOUNDATION-61 : `check` compares the sources fingerprint of the working tree with the one recorded in `HEAD`, and each file of `go/bin/` in `HEAD` with its recorded hash.
- R-GOFOUNDATION-62 : `check` exits 3 and lists each difference when sources changed without a rebuild, when a rebuild is not committed, or when `fingerprint.txt` is absent from `HEAD`.
- R-GOFOUNDATION-63 : `check` runs by hand at the submit step of a story whose commits touch `go/`; no git hook, no CI.

### Acceptance Criteria

- AC-GOFOUNDATION-1 : Given les sources du module Go, When on lance la construction sur macOS, Then un exécutable sans cgo et sans bibliothèque au-delà de celles de l'OS lui-même est produit pour chacune des cinq plateformes
- AC-GOFOUNDATION-2 : Given les exécutables commités, When un clone neuf est lancé sur le même Mac sans `go`, `node` ni `python` dans le `PATH`, Then le programme est lançable
- AC-GOFOUNDATION-3 : Given une plateforme parmi les cinq, When `hooks.json` ou un skill choisit le programme, Then c'est l'exécutable de cette plateforme qui est désigné, sans shell ni élévation de droits ; vérifié pour les cinq sans exécuter les fichiers
- AC-GOFOUNDATION-4 : Given macOS Intel, When le programme minimal est lancé par le chemin d'un hook, Then il répond par une ligne et un code de sortie 0
- AC-GOFOUNDATION-5 : Given des sources modifiées sans reconstruction, ou des binaires reconstruits mais non commités, When le contrôle est lancé à la main au submit, Then l'écart est signalé ; l'empreinte est lue dans les fichiers commités
- AC-GOFOUNDATION-6 : Given les cas limites métier, When ils sont rejoués, Then plateforme sans exécutable, exécutable sans droit d'exécution, chemin avec espaces ou accents, Windows sans Git Bash, Windows ARM déclarant `amd64`, reconstructions identiques et hook en échec non bloquant sont tous traités

## Boundaries

- CLI de l'exécutable `rb-compound` : `<executable> <subcommand> [args]`, sous-commande `version`, codes 0 succès, 1 usage, 2 à 4 réservés, 126 et 127 propres aux entrées. Fichiers d'entrée `go/bin/rb-compound` (script `/bin/sh`) et `go/bin/rb-compound.exe` (lanceur Go).
- CLI de l'outil de construction : `go run ./cmd/build build` et `go run ./cmd/build check` (0 synchronisé, 3 écart).
- Packages : `cmd/rb-compound`, `cmd/launch`, `cmd/build`, `internal/cli`, `internal/platform`. Détail dans `frontmatter-go.design.md` et `go/go.archi.md`.

## Decisions

- 2026-11-28 — Un script `/bin/sh` sur macOS et Linux, un lanceur `.exe` Go sous Windows, faute de sélection par OS dans `hooks.json`. Why: un fichier Mach-O et un ELF ne peuvent pas partager un chemin.

## Documentation updates

- changed la section Compatibility de `README.md` : ligne Go et cinq plateformes ; la mention de Node reste tant que `hooks.json` lance `node`
- created la description de la construction et du lancement dans `go/README.md`
- created `go/go.archi.md` et changed `rb-compound.archi.md` : le module Go figure dans la carte du plugin
- changed l'étape submit de `skills/compound-routine/SKILL.md` : elle lance `go run ./cmd/build check` quand les commits d'une story touchent `go/` (AC-GOFOUNDATION-5)

## Dependencies

- Dep 1 : `frontmatter-schema` livré, lifted. Cette story bloque `frontmatter-parser`, `frontmatter-hook`, `frontmatter-bulker` et `frontmatter-migrate` (Batch B2 de l'epic).

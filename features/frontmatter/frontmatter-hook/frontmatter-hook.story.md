# Story : Le hook SessionStart réécrit en Go

**Dernière mise à jour :** 2026-11-28
**Feature :** frontmatter-hook
**Infix :** FRONTHOOK
**Status :** SUBMITTED (2026-11-28, commit d98f339)

## Story

En tant que Nicolas, je veux que le hook `SessionStart` tourne dans l'exécutable Go `rb-compound` afin que le plugin démarre une session sans Node, y compris sur les PC Windows des développeurs.

## Contexte & objectif

Le hook `SessionStart` est le premier handler vivant de la fondation Go : `hooks/hooks.json` lance `go/bin/rb-compound hook` en forme exec, sans shell ni Node. Le comportement de `session-start.mjs` et `license.mjs` est repris, ces deux scripts et leurs tests Node sont supprimés. Le hook ne lit aucune métadonnée de document Compound : bibliothèque standard seule, sans le package `frontmatter`.

## Delivered

### Requirements

- R-FRONTHOOK-01 : `hooks/hooks.json` holds one `SessionStart` handler, matcher `startup|clear|compact`, in exec form: `command` `${CLAUDE_PLUGIN_ROOT}/go/bin/rb-compound`, `args` `["hook"]`, `timeout` 10; no `node`, no shell.
- R-FRONTHOOK-02 : `cmd/rb-compound` registers `hook`, a `cli.Command` that calls `hook.Run` with `os.LookupEnv`, `os.Executable` and `rand.Float64`.
- R-FRONTHOOK-03 : `go/bin/` is rebuilt and committed with the hook; `go run ./cmd/build check` exits 0 at submit.
- R-FRONTHOOK-21 : The plugin root is `CLAUDE_PLUGIN_ROOT` when set and non-empty, else three levels above the executable, symlinks resolved.
- R-FRONTHOOK-22 : The context is the header line, then the body of `<root>/skills/compound-routine/SKILL.md` read as LF, header removed by the rules of §Boundaries, leading blank lines removed, every `${CLAUDE_PLUGIN_ROOT}` replaced by the root.
- R-FRONTHOOK-23 : A context over 10000 runes is refused.
- R-FRONTHOOK-24 : Stdout carries one JSON line ended by LF, UTF-8 without BOM, `systemMessage` only when a reminder is drawn, HTML characters unescaped.
- R-FRONTHOOK-41 : Stdin is read after the context is built, never when it is a terminal; an unreadable stdin reads as empty.
- R-FRONTHOOK-42 : The reminder shows only for source `startup`, an interactive session, an absent or refused license, and a draw below 1/40.
- R-FRONTHOOK-43 : A session is non-interactive when `CLAUDE_CODE_ENTRYPOINT` starts with `sdk-` or `CI` is set to anything but `0` or `false`, case ignored.
- R-FRONTHOOK-44 : The license number is normalised with the JavaScript `\s` set and `Pd`, upper-cased, then refused for the first failing reason among prefix, length, character, check; unset or empty is absent.
- R-FRONTHOOK-45 : The reminder texts are those of `license.mjs`, byte for byte; the license number is never printed.
- R-FRONTHOOK-46 : An error or a panic on the reminder path gives no `systemMessage` and changes neither the exit code, nor stderr, nor `hookSpecificOutput`.
- R-FRONTHOOK-61 : An unreadable `SKILL.md`, an unclosed header, a context over the cap or an unknown plugin folder writes one line `rb-compound hook: <reason>` on stderr, nothing on stdout, exit 1; the reasons of §Boundaries name the file or the count.
- R-FRONTHOOK-81 : `hooks/session-start.mjs`, `hooks/license.mjs` and the three tests that run them are deleted: `license-key/tests/licensekey.test.mjs`, `license-key/tests/licensekey-sweep.test.sh`, `session-hook/tests/sessionhook-sweep.test.sh`, under `features/__done/compound-plugins-epic/`. The `plugin-publish` and `plugin-rollout` sweeps, which only read a path, stay.
- R-FRONTHOOK-82 : README, `rb-compound.archi.md`, `go/README.md`, `go/go.archi.md` and the designs `session-hook` and `license-key` no longer cite the two scripts; other delivered documents stay as they are.

### Acceptance Criteria

- AC-FRONTHOOK-1 : Given une session qui démarre (`startup`, `clear` ou `compact`) sur un PC sans Node ni shell dans le chemin, When `hooks.json` lance le hook, Then c'est `go/bin/rb-compound hook` en forme exec et le contexte de session est celui de la version Node, comparé sur le JSON parsé et non sur les octets
- AC-FRONTHOOK-2 : Given `compound-routine` dont l'en-tête YAML est suivi d'un corps, When le hook construit le contexte, Then l'en-tête est retiré, `${CLAUDE_PLUGIN_ROOT}` est remplacé, et un contexte de plus de 10000 caractères est refusé avec un message qui le dit
- AC-FRONTHOOK-3 : Given une licence valide, absente ou refusée, une source de démarrage et un contexte interactif ou non, When le rappel est décidé, Then il n'apparaît que pour `startup`, en interactif, sans licence valide, au tirage ; le texte distingue absente et refusée en nommant la raison parmi quatre (préfixe, longueur, caractère, contrôle) ; un démarrage `startup` par le SDK ou avec `CI` autre que `0` ou `false` ne rappelle jamais
- AC-FRONTHOOK-4 : Given les cas limites métier, When ils sont rejoués, Then un `SKILL.md` introuvable ou dont l'en-tête n'est jamais fermé échoue avec un message qui nomme le fichier, code 1 ; un `SKILL.md` qui commence par un BOM, ou dont la première ligne est `--- ` avec une espace finale, garde son en-tête comme la version Node ; un stdin vide, non JSON ou sans `source`, ou un terminal sans stdin redirigé, ne provoque aucun rappel et n'attend pas ; un numéro de licence en minuscules, avec espaces ou tiret Unicode (demi-cadratin, espace insécable, BOM) est normalisé comme en Node ; `CLAUDE_PLUGIN_ROOT` défini et différent de l'exécutable fait lire le fichier sous cette racine, sinon la racine est déduite de l'exécutable ; des fins de ligne CRLF et un chemin de plugin avec espaces ou accents donnent le même contexte ; une erreur du rappel de licence n'empêche jamais le contexte
- AC-FRONTHOOK-5 : Given le hook migré, When le dépôt est cherché, Then `hooks/session-start.mjs`, `hooks/license.mjs` et leurs tests Node n'existent plus et aucun document vivant (README, archi, designs `session-hook` et `license-key`) ne les cite ; les stories livrées, brainstorms et décisions datées restent tels quels
- AC-FRONTHOOK-6 : Given des binaires commités plus anciens que les sources Go, When la story est soumise, Then `go run ./cmd/build check` échoue (code 3) et la story n'est pas soumise

## Boundaries

Zoom : les packages du plugin.

```
  Arrow = depends on, from client code to the API it uses.

  hooks/hooks.json ──CLI──→ executable `rb-compound`      [modified]
                            │ subcommand `hook`           [new]
                            ↓ library
                       package `internal/hook`            [new]
```

### CLI API of module `go`, subcommand `hook` — new

Client code: `hooks/hooks.json`.

- Invocation : `${CLAUDE_PLUGIN_ROOT}/go/bin/rb-compound hook`, sans extension ni argument, stdin : le JSON du hook, stdout : le JSON de sortie `SessionStart`. Sous Windows le même chemin est à vérifier sur un PC avant la livraison. Un seul handler : aucun champ de hook ne choisit par OS.
- Codes de sortie : 0 succès, 1 échec de lecture du skill ou contexte trop long (message sur stderr), le contexte n'est alors pas émis.

Le package `internal/hook` porte le contexte et la lecture de la licence ; le hook en est le seul client, la licence n'a pas de package propre. Cette story ne change pas les autres APIs de `go` : `internal/hook` n'est appelé que par la sous-commande.

## Decisions

- 2026-11-28 — Un seul handler pour tous les OS ; si la vérification sur un PC Windows échoue, la story est rouverte par `storyman update`. Why: `hooks.json` ne sélectionne pas par OS, un second handler échouerait sur les autres OS.
- 2026-11-28 — `CLAUDE_PLUGIN_ROOT` défini et non vide fixe la racine du plugin, sinon elle est déduite de l'exécutable. Why: Node lit à côté du script, les deux coïncident au lancement par Claude Code.

## Documentation updates

- changed la description du hook et §Compatibility dans README.md
- changed `go/README.md` (package `internal/hook`)
- changed `go/go.archi.md` (sous-commande `hook`, package `internal/hook`)
- changed `rb-compound.archi.md` et créé `hooks/hooks.archi.md`
- change les designs `session-hook` et `license-key` — why: ils citent les scripts Node supprimés (AC-FRONTHOOK-5, R-FRONTHOOK-82)

## Dependencies

- Dep 1 : `frontmatter-go` (landed) — lifted
- Dep 3 : la vérification Windows du chemin de commande reste à faire sur un PC ; seul macOS est testé ici.

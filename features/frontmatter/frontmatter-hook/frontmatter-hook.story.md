# Story : Le hook SessionStart réécrit en Go

**Dernière mise à jour :** 2026-11-28
**Feature :** frontmatter-hook
**Infix :** FRONTHOOK
**Status :** ACTIVE

## Story

En tant que Nicolas, je veux que le hook `SessionStart` tourne dans l'exécutable Go `rb-compound` afin que le plugin démarre une session sans Node, y compris sur les PC Windows des développeurs.

## Contexte & objectif

`hooks/hooks.json` lance `node hooks/session-start.mjs`, qui imprime le corps de `compound-routine` dans le contexte de session, et `hooks/license.mjs`, qui décide du rappel occasionnel de la version gratuite. Node n'est pas disponible sur les machines cibles : sans lui, la session démarre sans la routine. Le hook est le premier handler vivant de la fondation Go (`frontmatter-go`), lancé par la forme exec, sans shell.

Le comportement ne change pas, seul le langage change. Le hook ne lit aucune métadonnée de document Compound : il retire l'en-tête `---` de `skills/compound-routine/SKILL.md` en gardant son retrait de lignes, sans le package `go/internal/frontmatter`. Bibliothèque standard seule.

## Hook SessionStart

Reprise à l'identique de `session-start.mjs` et `license.mjs` :

- Le contexte : la ligne d'en-tête « rb-compound:compound-routine is loaded below… », puis le corps de `SKILL.md` sans son en-tête, `${CLAUDE_PLUGIN_ROOT}` remplacé par la racine du plugin ; plafond de 10000 caractères Unicode (runes), pas des unités UTF-16.
- La sortie : un JSON `hookSpecificOutput` (`hookEventName`, `additionalContext`) sur stdout, avec `systemMessage` quand un rappel est tiré. UTF-8 sans BOM, fins de ligne LF.
- Le rappel de licence : seulement quand la source du démarrage (lue sur stdin) est `startup`, la session est interactive, la licence est absente ou refusée, et un tirage à 1 chance sur 40 réussit. Une licence valide ne rappelle jamais. Le numéro vient de l'option du plugin (`CLAUDE_PLUGIN_OPTION_LICENSE_NUMBER`) et n'est jamais imprimé, seule la raison du refus l'est. Le texte du rappel est repris à l'octet près.
- Une erreur écrit un message sur stderr et sort avec le code 1, rien sur stdout ; le rappel de licence ne la provoque jamais.

## Acceptance Criteria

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

## Documentation updates

- change §Compatibility (Node 20.11+) et la description du hook dans README.md — why: le hook n'a plus besoin de Node, bulker reste à réécrire
- change `go/README.md` et `go/go.archi.md` (sous-commande `hook`, package `internal/hook`, client code `hooks/hooks.json`) — why: première sous-commande vivante appelée par un hook
- change la section hooks de `rb-compound.archi.md` — why: le hook n'est plus `session-start.mjs`
- change les designs `session-hook` et `license-key` — why: ils citent les scripts Node supprimés

## Dependencies

- Dep 1 : `frontmatter-go` (landed) : exécutable, entrées par OS et reconstruction des binaires commités (`go run ./cmd/build build`, puis `check`).
- Dep 2 : aucune dépendance au package `frontmatter` ; le B4 se lance en parallèle de `frontmatter-migrate` et `frontmatter-bulker`.
- Dep 3 : la vérification Windows du chemin de commande est faite sur un PC avant la livraison ; seul macOS est testé ici. Une vérification en échec rouvre la story par `storyman update`.

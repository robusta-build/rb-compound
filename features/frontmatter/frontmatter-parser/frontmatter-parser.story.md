# Story : Lecture et écriture du frontmatter par une bibliothèque YAML Go

**Dernière mise à jour :** 2026-11-28
**Feature :** frontmatter-parser
**Infix :** FRONTPARSER
**Status :** ACTIVE

## Story

En tant que Nicolas, je veux une bibliothèque Go qui lit et écrit le frontmatter des documents Compound, même mal formé, et un skill `rb-compound:frontmatter` qui documente son lancement, afin que la migration, le hook, bulker et les agents partagent un seul lecteur au lieu de chercher des marqueurs gras par `grep`.

## Contexte & objectif

Le schéma (`frontmatter-schema`) fixe les 14 clés et la fondation Go (`frontmatter-go`) livre le module `go/` et son exécutable à sous-commandes. Reste le code qui lit et écrit le bloc `---` : le package `go/internal/frontmatter`, sur la bibliothèque `go.yaml.in/yaml/v3` (reprise officielle de `gopkg.in/yaml.v3`, plus maintenue).

Les documents écrits à la main portent des fautes de frappe (`key:value`, espace oublié). La lecture est donc stricte d'abord, puis, si le YAML est invalide, un repli ligne à ligne `key: value` qui répare et rapporte chaque ligne touchée. Aucune valeur structurée n'est lue : elle est une erreur nommant la ligne. Une clé inconnue garde sa ligne d'origine ; les commentaires sont écartés et rapportés.

Le skill `rb-compound:frontmatter` est créé ici : il décrit le lancement de la sous-commande `frontmatter` de l'exécutable (`go/bin/rb-compound`, `.exe` sous Windows). Les commandes `migrate` et `check` arrivent avec `frontmatter-migrate`.

Le codec ignore le type de document : les règles par type (`Schema`, `DocKind`) sont hors de cette story, `frontmatter-migrate` les implémente à côté de `check`. Les clés connues du lecteur et de l'écrivain sont les 14 du schéma, quel que soit le type ; une clé du schéma hors du type du document (`epic` dans une story) est écrite dans l'ordre et la forme canonique du schéma.

## Acceptance Criteria

- AC-FRONTPARSER-1 : Given un document dont l'en-tête est un frontmatter valide, When on le lit, Then on obtient les clés connues comme texte (un sha `1e10234`, une branche `no` ou `null`, une date, reviennent tels qu'écrits), les clés inconnues, et le corps inchangé octet pour octet
- AC-FRONTPARSER-2 : Given des métadonnées lues, When on les réécrit, Then les clés connues suivent l'ordre du schéma, suivies des clés inconnues dans leur ordre de lecture et telles qu'écrites ; `lastUpdate`, `statusDate`, `commit`, `branch` et `sources` sont toujours entre apostrophes simples, une autre valeur seulement quand `frontmatter.md` §Writing l'exige ; relire le résultat redonne les mêmes métadonnées
- AC-FRONTPARSER-3 : Given un frontmatter mal formé (`status:ACTIVE`, valeur non quotée contenant `: `, YAML invalide, clé répétée, ligne `# commentaire`, commentaire en fin de valeur `status: ACTIVE # old`), When on le lit, Then les lignes réparables sont lues, la première valeur d'une clé répétée gagne, le commentaire est écarté de la valeur, et chaque ligne touchée ou écartée est rapportée avec son numéro et son texte d'origine, sans rien écrire ; une ligne sans deux-points fait échouer la lecture en la nommant, sans autre réparation
- AC-FRONTPARSER-4 : Given une valeur structurée (liste, objet, valeur sur plusieurs lignes), dans un bloc valide ou déjà mal formé, When on lit le document, Then la lecture échoue en nommant la ligne, au lieu de la déformer
- AC-FRONTPARSER-5 : Given un fichier avec fins de ligne CRLF ou un BOM, y compris un frontmatter CRLF suivi d'un corps LF, When on le lit puis le réécrit, Then le corps, les fins de ligne et l'absence ou la présence du BOM sont conservés, et le frontmatter écrit reprend les fins de ligne du frontmatter lu ; sur un fichier sans frontmatter, le bloc ajouté prend la première fin de ligne du corps, LF si le corps n'en a pas
- AC-FRONTPARSER-6 : Given le skill `rb-compound:frontmatter`, When un utilisateur sous macOS, Linux ou Windows le charge, Then il y lit la commande de lancement de l'exécutable pour son OS, sans shell, et ce que la sous-commande fait aujourd'hui
- AC-FRONTPARSER-7 : Given les cas limites métier, When ils sont rejoués, Then un fichier sans frontmatter donne des métadonnées vides et son corps entier, et une écriture l'ajoute en tête ; une première ligne `---` sans bloc valide et refermé est une erreur nommant la ligne, jamais une règle horizontale ni un corps avalé ; un `---` de fermeture en dernière ligne sans saut de ligne donne un corps vide et la réécriture n'ajoute aucun saut de ligne ; une valeur vide se lit comme une clé absente ; un statut hérité (`LANDED`, `READY`) est gardé tel quel ; relire puis réécrire un frontmatter déjà canonique ne change aucun octet

## Boundaries

Zoom : le package `frontmatter` du module `go`, et son entrée dans l'exécutable. Les noms sont une esquisse, fixée par designman.

### library API of package `frontmatter` in module `go` — new

Client code: packages `bulker` et `hook` (stories suivantes), commande `frontmatter` de `migrate` et `check`.

```ts
type Entry = { key: string, value: string, raw?: string }  // raw: ligne d'origine, pour une clé inconnue
type Meta = Entry[]               // liste ordonnée, clés connues et inconnues, valeurs lues comme texte
type Repair = { line: number, text: string }

interface Codec {
  // strict read, then line-by-line `key: value` fallback; a structured value is an error naming the line
  parse(text: string): { meta: Meta, body: string, repairs: Repair[] }
  // a text without frontmatter gets one; empty meta writes no block
  stringify(meta: Meta, body: string): string
}
```

### CLI API of package `frontmatter` — new

- Sous-commande `frontmatter` enregistrée dans l'exécutable `rb-compound`, via `internal/cli`. Sans argument, elle affiche l'usage sur stderr, code 1. `migrate` et `check` sont ajoutées par `frontmatter-migrate`.

## Documentation updates

- créer le skill `skills/frontmatter/SKILL.md` — pourquoi : donne à Nicolas la commande documentée de lancement, Windows compris
- changer `go/README.md` et `go/go.archi.md` — pourquoi : le package `internal/frontmatter` et la sous-commande `frontmatter` s'y ajoutent
- changer `skills/compound-routine/references/frontmatter.md` — pourquoi : les règles de lecture tolérante et de réparation y sont décrites ; §Writing cite aussi les valeurs terminées par `:` ou commençant ou finissant par une espace, et précise que l'écrivain connaît les 14 clés quel que soit le type du document
- changer `README.md` §Skills — pourquoi : le nouveau skill `frontmatter` y est listé
- changer `README.md` §Compatibility — pourquoi : la phrase « No hook or skill calls it yet » devient fausse, le skill `frontmatter` lance l'exécutable
- changer `README.md` §License — pourquoi : la notice de licence de `go.yaml.in/yaml/v3`, compilée dans les binaires versionnés
- changer `rb-compound.archi.md` — pourquoi : le nombre de skills et le module `go`, qui ne se limite plus à `version`

## Dependencies

- Dep 1 : `frontmatter-schema` et `frontmatter-go`, livrées.
- Dep 2 : cette story bloque `frontmatter-migrate`, `frontmatter-hook` et `frontmatter-bulker` (Batch B4 de l'epic).
- Dep 3 : le module `go/` n'a aujourd'hui que la bibliothèque standard ; `go.yaml.in/yaml/v3` est sa première dépendance, dernière version stable au moment du build, figée par `go.sum`, et les binaires de `go/bin/` sont à reconstruire.

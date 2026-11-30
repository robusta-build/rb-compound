---
lastUpdate: '2026-11-28'
infix: FRONTMATTER
status: CLOSED
owner: features/frontmatter/frontmatter.epic.md
grain: BATCH
---
# Fix : frontmatter


## FIX-FRONTMATTER-1 — La règle eol=lf de go/** normalise la fixture CRLF du hook (P3)

### Problem

La fixture `crlf.md` du hook doit rester en CRLF pour exercer le traitement des fins de ligne Windows. `.gitattributes` la normalise en LF, donc un clone neuf ne contient plus de CRLF et le test passe sans rien vérifier.

### Context

    .gitattributes ──► index ──► clone neuf ──► test crlf
     "go/** eol=lf"    LF        fixture en LF   vert, sans CRLF

    $ git ls-files --eol go/internal/hook/testdata/skills/crlf.md
    i/lf    w/crlf  attr/text eol=lf   go/internal/hook/testdata/skills/crlf.md

Le fichier de travail local est en CRLF, l'index est en LF : le test ne casse jamais. Trouvé par boss à la fin de l'epic, story `frontmatter-hook`.

### Intended fix

Exempter les fixtures CRLF de la normalisation, pour que l'index et les clones les gardent telles quelles.

### Resolution proposal

- Une ligne `.gitattributes` plus spécifique, placée après `go/**`, qui désactive la conversion sur les fixtures du hook ; fichier à renormaliser une fois
- Construire le contenu CRLF dans le test à partir d'une fixture LF écartée : le test ne dépend plus de git, mais la fixture sur disque ne sert plus
- Le test doit échouer si la fixture lue ne contient pas `\r\n`, pour qu'une normalisation future ne passe plus inaperçue

- Fixed: 2026-11-28

## FIX-FRONTMATTER-2 — Le test sweep lit la constante HEADER du hook .mjs supprimé (P3)

### Problem

Le test archivé `plugin-publish-sweep.test.sh` doit valider l'en-tête de réponse du hook SessionStart. Il lit une constante dans le script `hooks/session-start.mjs`, supprimé au portage en Go, et sa passe 9 échoue.

### Context

    $ grep -n "session-start.mjs" features/__done/compound-plugins-epic/plugin-publish/tests/plugin-publish-sweep.test.sh
    104:HOOK_HEADER="$(sed -n "s/^const HEADER = '\(.*\)';$/\1/p" "$CHECKOUT/hooks/session-start.mjs" ...
    416:    [ -n "$HOOK_HEADER" ] || echo "live 9: no HEADER constant found in hooks/session-start.mjs"

Cause : commit d98f339 de la story `frontmatter-hook` (hook porté vers `go/bin/rb-compound hook`, `hooks/*.mjs` retirés). Deux designs archivés citent encore les scripts supprimés : `session-hook.design.md` et `license-key.design.md` (AC-FRONTHOOK-5 laissé ouvert pour eux).

### Intended fix

Faire lire au test l'en-tête émis par le hook Go, sans dépendre d'un script supprimé. Mettre à jour les deux designs archivés qui citent encore les scripts `.mjs`.

### Resolution proposal

- Extraire l'en-tête de la sortie réelle du hook Go dans le test : une seule source, pas de constante recopiée
- Constante recopiée en dur dans le test : écartée, elle dérive dès que le hook change
- Le test archivé et les designs archivés restent sous `features/__done/` : la correction y est une exception à documenter

- Fixed: 2026-11-28

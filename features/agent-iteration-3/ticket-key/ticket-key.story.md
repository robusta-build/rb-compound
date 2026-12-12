---
feature: ticket-key
epic: agent-iteration-3
infix: TICKETKEY
status: SUBMITTED
statusDate: '2026-12-12'
commit: '5af5faa'
dependsOn: project-config
resolved: '2026-12-12'
---

# Story : une clé ticket sur la story et l'epic, obligatoire par option de `rbc.yaml`

## Story

En tant que Nicolas, je veux porter une clé de ticket sur une story et sur une epic, et pouvoir rendre le ticket obligatoire pour les stories dans `rbc.yaml`, afin de suivre mon temps de développeur par ticket sans que Compound se synchronise avec un tracker.

## Contexte & objectif

Le but est le suivi du temps: rattacher le travail d'une story, et ses commits, à un ticket du tracker. Décision de Nicolas (2026-12-11, OQ-QUALITYGATES-3): pas de synchronisation avec un tracker; une epic et une story peuvent porter une clé `ticket`, et l'option `stories.ticketRequired` de `rbc.yaml` rend le ticket obligatoire pour soumettre une story, jamais pour une epic. Le TODO de `skills/commit/SKILL.md` est fermé: la clé termine l'objet du message de commit.

## Livré

### Requirements

- R-TICKETKEY-01: `ticket` is a known key of `internal/frontmatter`, optional on `.story` with any status and on `.epic`, unknown on `.design`, `.brainstorm` and `.fix`.
- R-TICKETKEY-02: `Validate` refuses a `ticket` value holding whitespace or a comma with `bad-value`, naming the key; no other pattern is imposed (`SBLF-73`, `salf-89`, `'#89'` pass).
- R-TICKETKEY-03: The writing order places `ticket` right after `infix`; `Keys()` returns 13 keys.
- R-TICKETKEY-04: An empty `ticket:` reads as an absent key, as any empty value: the document stays valid (exit 0).
- R-TICKETKEY-21: `rbc.yaml` accepts a `stories` section with one key, `ticketRequired`, `true` or `false`; absent file, section or key give `false` with source `default`.
- R-TICKETKEY-22: `rbc config check` exits 1 on any other value of `stories.ticketRequired`, naming the key and the value; an unknown key under `stories` is an unknown key per project-config.
- R-TICKETKEY-23: `rbc config show` prints `stories.ticketRequired` with its effective value and its source.
- R-TICKETKEY-24: `rbc config get <key> [<project path>]` prints the effective value alone; exit 0, 1 on an invalid or unreadable `rbc.yaml` (nothing on stdout), 5 on invalid use.
- R-TICKETKEY-25: The template written by `rbc config init` carries the `stories` section commented, with `ticketRequired: false` and one comment line.
- R-TICKETKEY-26: No Go code outside `cmd/rbc` config commands reads `stories.ticketRequired`: `rbc hook`, `rbc harness` and its gates are unchanged.
- R-TICKETKEY-41: storyman create and update write `ticket` in the story frontmatter when the request gives a non-empty value, replacing an existing one; an update that names no ticket, or an empty one, leaves the key as it is; storyman never invents a key, never copies the epic's.
- R-TICKETKEY-42: epicman writes `ticket` in the epic frontmatter under the same rules, never copies it into a story, and refuses nothing for a missing ticket (create, update, done).
- R-TICKETKEY-43: The `submit` entry condition, on an `ACTIVE` (or `READY`) story and after the existing validation check, runs `rbc config get stories.ticketRequired`; on `true` and no non-empty `ticket` on the story, it refuses with "missing ticket — nothing submitted" and writes nothing. The epic's key does not count.
- R-TICKETKEY-44: `rbc config get` exiting non-zero during the entry condition refuses with its stderr line followed by ` — nothing submitted`, nothing written.
- R-TICKETKEY-45: A story already `SUBMITTED`, `LANDED` or `DONE` gets no ticket check (the step 3 "already done" path, `storyman done`, donebot); a story reopened to `ACTIVE` is checked at its next submit.
- R-TICKETKEY-46: Step 3 (SUBMITTED condensation) and `storyman done` keep the `ticket` key as written.
- R-TICKETKEY-47: The closing commit proposed at step 5 follows the ticket rule of the commit skill.
- R-TICKETKEY-48: In atw, the ticket refusal is `NEEDS_CONTEXT`, like "awaiting user validation".
- R-TICKETKEY-49: `headers.md` §Refusals gains `storymanTicketRefusal: ticket manquant — rien soumis | missing ticket — nothing submitted`; the English form is written, the French form read only.
- R-TICKETKEY-50: `references/storyman/story.template.md` and `references/epicman/epic.template.md` name `ticket` as an optional frontmatter key, written only from a request.
- R-TICKETKEY-61: The final TODO of `skills/commit/SKILL.md` becomes a rule: the subject ends with ` <ticket>` after the description (`feat(auth): add login SBLF-73`), the value copied verbatim.
- R-TICKETKEY-62: The ticket comes from the story of the commit (named by the task, or whose folder holds the committed documents), else from its epic (nearest folder above holding an `*.epic.md`), read in the file and never copied into the story; else the subject is unchanged.
- R-TICKETKEY-63: A commit covering several stories carries the ticket of their common epic, else no key; never several keys.
- R-TICKETKEY-64: `fixup! <subject>` subjects are not rewritten; no format read by the harness changes.

### Acceptance Criteria

- AC-TICKETKEY-1 : Given une story ou une epic dont le frontmatter porte la clé `ticket`, When `rbc frontmatter check` la lit, Then elle est acceptée sans avertissement; sans clé, ou clé vide, le document reste valide; une valeur avec espace ou virgule (`SBLF 73`, `A,B`) est refusée en nommant la clé.
- AC-TICKETKEY-2 : Given une demande de création ou de mise à jour qui donne un ticket, When storyman ou epicman écrit le document, Then la clé est écrite au frontmatter; un update qui n'en parle pas ne la modifie ni ne l'efface, et aucun agent n'en invente une.
- AC-TICKETKEY-3 : Given un `rbc.yaml` absent ou sans l'option, When une story sans ticket est soumise, Then rien ne change: le ticket est facultatif.
- AC-TICKETKEY-4 : Given l'option active et une story sans ticket, When `storyman submit` tourne, Then il refuse avec « ticket manquant — rien soumis » et n'écrit rien; avec un ticket, la soumission suit son cours.
- AC-TICKETKEY-5 : Given l'option active, When une epic sans ticket avance (création, update, done), Then aucun refus; `rbc config check` rejette une valeur invalide de l'option en nommant la clé.
- AC-TICKETKEY-6 : Given une story ou une epic qui porte un ticket, When la routine propose un message de commit (skill commit, commit de clôture de submit), Then le message porte la clé en fin de ligne d'objet, après la description (`feat(auth): ajoute le login SBLF-73`); la clé de la story prime, sinon celle de l'epic est lue (jamais recopiée), sinon le message ne change pas.
- AC-TICKETKEY-7 : Given les cas limites, When ils sont rejoués, Then une story déjà SUBMITTED ou DONE n'est jamais refusée rétroactivement, mais rouverte par `update` puis resoumise sans ticket elle est refusée (nouvelle soumission); une story créée avant l'activation de l'option n'est refusée qu'à sa prochaine soumission; un update qui demande un ticket vide n'efface pas celui qui existe; la clé de l'epic ne vaut pas ticket de la story pour le refus; l'option n'ajoute aucune vérification à donebot ni aux portes du harnais; aucun appel réseau ni lecture d'un tracker; une epic sans ticket dont les stories en portent ne bloque rien; la clé d'une epic ne se recopie pas dans ses stories.

## Boundaries

```likec4
specification {
  element module
  element external
  tag modified
}
model {
  launchers = external 'storyman, epicman, commit skill, user'
  go = module 'go (rbc)' {
    #modified
  }
  launchers -> go 'CLI'
}
```

- CLI API of module `go` (`rbc`) — modified

Client code: storyman (submit), epicman, le skill commit, et l'utilisateur.

```
rbc frontmatter check <target>   accepts the ticket key on .story and .epic
rbc config check [<project path>]   accepts stories.ticketRequired, rejects a bad value naming the key
rbc config show  [<project path>]   shows the option with its source
rbc config get <key> [<project path>]   prints one effective value, read by storyman submit
```

## Decisions

- 2026-12-12 — une valeur de `ticket` avec espace ou virgule est refusée par `rbc frontmatter check`, en nommant la clé; aucun autre motif imposé. Why: une clé mal formée casserait le message de commit (OQ-TICKETKEY-3).
- 2026-12-12 — l'option se nomme `stories.ticketRequired` et se lit par `rbc config get`. Why: nom arrêté par designman.

## Documentation updates

- changé la clé `ticket` in `skills/compound-routine/references/frontmatter.md`
- changé la clé et le refus de submit in `agents/storyman.md`
- changé le TODO final in `skills/commit/SKILL.md`
- changé la ligne de `rbc.yaml` in `README.md`
- change l'option et son gabarit commenté in `go/cmd/rbc/rbc.archi.md` — doc encore due
- change le compte des clés connues (« 12 known keys ») et la liste des clés par type de document in `go/internal/frontmatter/frontmatter.archi.md` — doc encore due

## Dependencies

- project-config: SUBMITTED (lifted)

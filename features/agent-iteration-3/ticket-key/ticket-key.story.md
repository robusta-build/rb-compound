---
feature: ticket-key
epic: agent-iteration-3
infix: TICKETKEY
status: ACTIVE
dependsOn: project-config
resolved: '2026-12-12'
---

# Story : une clé ticket sur la story et l'epic, obligatoire par option de `rbc.yaml`

## Story

En tant que Nicolas, je veux porter une clé de ticket sur une story et sur une epic, et pouvoir rendre le ticket obligatoire pour les stories dans `rbc.yaml`, afin de suivre mon temps de développeur par ticket sans que Compound se synchronise avec un tracker.

## Context & goal

Le but est le suivi du temps: rattacher le travail d'une story, et ses commits, à un ticket du tracker (Jira chez un client). Aujourd'hui aucune clé n'existe dans le frontmatter et la routine ne sait pas qu'un ticket existe.

Décision de Nicolas (2026-12-11, réponse à OQ-QUALITYGATES-3 de l'epic quality-gates): pas de synchronisation avec un tracker. Une epic et une story peuvent porter une clé ticket. Une option de `rbc.yaml` rend le ticket obligatoire pour les stories: sans ticket, la story ne peut pas être soumise. Pour une epic le ticket reste facultatif, même avec l'option.

Ce qui a bougé depuis la question: l'agent adverse noman, devenu nobot, n'existe pas; le relecteur est reviewbot. Le tracker n'entre dans aucun agent de revue, ce qui rend caduque la moitié de la réponse. `rbc.yaml` arrive avec `project-config`, d'où la dépendance. Le TODO de `skills/commit/SKILL.md` (ajouter un numéro de ticket au message de commit quand le contexte le donne) est encore ouvert; cette story le ferme.

## Acceptance Criteria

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
rbc config check [<project path>]   accepts the story-ticket option of rbc.yaml, rejects a bad value naming the key
rbc config show  [<project path>]   shows the option with its source
rbc config get <key>                new, name to settle: prints one effective value, read by storyman submit
```

La clé du frontmatter se nomme `ticket`; sa valeur est une ligne de texte sans espace ni virgule, comme `SBLF-73`, sans motif imposé. Le refus de submit vit dans la condition d'entrée de `storyman submit` seule, sur une valeur lue par une commande Go; donebot ne revérifie rien. Le nom de l'option et celui de la commande de lecture sont arrêtés par designman. Un format de message de commit lu ailleurs dans le harnais est vérifié avant d'écrire la règle. Le reste (agents, skills, routine) est de la prose, sans API.

## Open Questions & Gaps

- OQ-TICKETKEY-3 : Une valeur de `ticket` avec espace ou virgule est-elle refusée ou acceptée par `rbc frontmatter check`?
- Proposition: refusée, en nommant la clé; aucun autre motif n'est imposé.
- Rationale: la story dit « sans espace ni virgule »; sans contrôle, une clé mal formée casserait le message de commit.
- Rloq: false
- Answer: lgtm (storyman)

## Documentation updates

- change la clé `ticket` (story et epic, valeur, ordre des clés) in `skills/compound-routine/references/frontmatter.md` — why: nouvelle clé du schéma
- change la clé et le refus de submit in `agents/storyman.md` — why: condition d'entrée de `submit`
- change l'option et son gabarit commenté in `go/cmd/rbc/rbc.archi.md` — why: nouvelle valeur de `rbc.yaml`
- change le TODO final in `skills/commit/SKILL.md` — why: le ticket du contexte entre dans le message
- change le compte des clés connues (« 12 known keys ») et la liste des clés par type de document in `go/internal/frontmatter/frontmatter.archi.md` — why: la clé `ticket` s'ajoute à la story et à l'epic
- change la ligne de `rbc.yaml` in `README.md` — why: l'option est une valeur par projet

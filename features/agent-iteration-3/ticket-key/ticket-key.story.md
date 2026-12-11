---
feature: ticket-key
epic: agent-iteration-3
infix: TICKETKEY
status: ACTIVE
dependsOn: project-config
---

# Story : une clé ticket sur la story et l'epic, obligatoire par option de `rbc.yaml`

## Story

En tant que Nicolas, je veux porter une clé de ticket sur une story et sur une epic, et pouvoir rendre le ticket obligatoire pour les stories dans `rbc.yaml`, afin de suivre mon temps de développeur par ticket sans que Compound se synchronise avec un tracker.

## Context & goal

Le but est le suivi du temps: rattacher le travail d'une story, et ses commits, à un ticket du tracker (Jira chez un client). Aujourd'hui aucune clé n'existe dans le frontmatter et la routine ne sait pas qu'un ticket existe.

Décision de Nicolas (2026-12-11, réponse à OQ-QUALITYGATES-3 de l'epic quality-gates): pas de synchronisation avec un tracker. Une epic et une story peuvent porter une clé ticket. Une option de `rbc.yaml` rend le ticket obligatoire pour les stories: sans ticket, la story ne peut pas être soumise. Pour une epic le ticket reste facultatif, même avec l'option.

Ce qui a bougé depuis la question: l'agent adverse noman, devenu nobot, n'existe pas; le relecteur est reviewbot. Le tracker n'entre dans aucun agent de revue, ce qui rend caduque la moitié de la réponse. `rbc.yaml` arrive avec `project-config`, d'où la dépendance. Le TODO de `skills/commit/SKILL.md` (ajouter un numéro de ticket au message de commit quand le contexte le donne) est encore ouvert; cette story le ferme.

## Acceptance Criteria

- AC-TICKETKEY-1 : Given une story ou une epic dont le frontmatter porte la clé ticket, When `rbc frontmatter check` la lit, Then elle est acceptée sans avertissement; sans clé, ou clé vide, le document reste valide.
- AC-TICKETKEY-2 : Given une demande de création ou de mise à jour qui donne un ticket, When storyman ou epicman écrit le document, Then la clé est écrite au frontmatter; un update qui n'en parle pas ne la modifie ni ne l'efface, et aucun agent n'en invente une.
- AC-TICKETKEY-3 : Given un `rbc.yaml` absent ou sans l'option, When une story sans ticket est soumise, Then rien ne change: le ticket est facultatif.
- AC-TICKETKEY-4 : Given l'option active et une story sans ticket, When `storyman submit` tourne, Then il refuse avec « ticket manquant — rien soumis » et n'écrit rien; avec un ticket, la soumission suit son cours.
- AC-TICKETKEY-5 : Given l'option active, When une epic sans ticket avance (création, update, done), Then aucun refus; `rbc config check` rejette une valeur invalide de l'option en nommant la clé.
- AC-TICKETKEY-6 : Given une story ou une epic qui porte un ticket, When la routine propose un message de commit (skill commit, commit de clôture de submit), Then le message porte la clé du ticket; sans ticket, le message ne change pas.
- AC-TICKETKEY-7 : Given les cas limites, When ils sont rejoués, Then une story déjà SUBMITTED ou DONE n'est jamais refusée rétroactivement; l'option n'ajoute aucune vérification à donebot ni aux portes du harnais; aucun appel réseau ni lecture d'un tracker; une epic sans ticket dont les stories en portent ne bloque rien; la clé d'une epic ne se recopie pas dans ses stories.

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
```

Le nom de la clé, celui de l'option et la commande qui porte le refus de submit sont proposés ci-dessous, designman les arrête. Le reste (agents, skills, routine) est de la prose, sans API.

## Open Questions & Gaps

- OQ-TICKETKEY-1: Où vit le refus de submit quand le ticket manque: dans la condition d'entrée de `storyman submit` seule, ou aussi dans la Definition of Done de donebot ?
- Proposition: Dans la condition d'entrée de `storyman submit` seule, sur une valeur lue par une commande Go; donebot ne revérifie rien.
- Rationale: La réponse de Nicolas dit « sans ticket, la story ne peut pas être soumise »; un second contrôle en aval ferait bloquer des stories déjà soumises.
- Rloq: true
- Answer:

- OQ-TICKETKEY-2: Quel nom pour la clé du frontmatter ?
- Proposition: `ticket`.
- Rationale: nom court, neutre vis-à-vis du tracker, compris sans glossaire; une clé inconnue n'est qu'un avertissement, le schéma l'ajoute.
- Rloq: false
- Answer: lgtm (storyman)

- OQ-TICKETKEY-3: Quel format pour la valeur de la clé ?
- Proposition: Une ligne de texte sans espace ni virgule, comme `SBLF-73`, sans motif imposé.
- Rationale: les trackers diffèrent; la grammaire des clés de `frontmatter.md` suffit, aucune validation de motif n'est requise.
- Rloq: false
- Answer: lgtm (storyman)

## Documentation updates

- change la clé `ticket` (story et epic, valeur, ordre des clés) in `skills/compound-routine/references/frontmatter.md` — why: nouvelle clé du schéma
- change la clé et le refus de submit in `agents/storyman.md` — why: condition d'entrée de `submit`
- change l'option et son gabarit commenté in `go/cmd/rbc/rbc.archi.md` — why: nouvelle valeur de `rbc.yaml`
- change le TODO final in `skills/commit/SKILL.md` — why: le ticket du contexte entre dans le message
- change la ligne de `rbc.yaml` in `README.md` — why: l'option est une valeur par projet

---
feature: ticket-key
infix: TICKETKEY
---
# Brainstorm : une clé ticket sur la story et l'epic, obligatoire par option de `rbc.yaml`

Participants : bsman (autonomous)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Decision (autonomous):** for review.

Source : `features/agent-iteration-3/ticket-key/ticket-key.story.md`. Dépend de `project-config` (`rbc.yaml`, `rbc config check|show`).

---

## Acceptance Criteria challenge

- AC-TICKETKEY-1 : testable (fixture avec, sans, clé vide). Suffisant sauf pour une valeur mal formée: voir les cas limites proposés.
- AC-TICKETKEY-2 : testable sur le texte des agents (prose), pas sur du Go. Le « aucun agent n'en invente une » se vérifie par un update sans ticket suivi d'un diff du frontmatter.
- AC-TICKETKEY-3 : testable, une fixture sans `rbc.yaml` et une avec `rbc.yaml` sans l'option.
- AC-TICKETKEY-4 : testable. Le message cité est une chaîne fixe en anglais (règle des refus de storyman); « n'écrit rien » se vérifie par `git status` propre.
- AC-TICKETKEY-5 : deux comportements dans un critère (epic jamais refusée, `config check` rejette). Lisible, mais le second relève de `project-config`: à garder pour la valeur propre à cette option.
- AC-TICKETKEY-6 : testable pour le skill commit (prose); le « commit de clôture de submit » est un message écrit par storyman, vérifiable. Le critère ne dit pas quelle clé gagne quand story et epic en portent chacune une, ni si la clé de l'epic sert à une story sans ticket (OQ-TICKETKEY-1).
- AC-TICKETKEY-7 : cinq cas limites dans un seul critère; testable, mais un échec n'indique pas lequel. Proposé à storyman de les éclater en Given/When/Then séparés si l'espace le permet.

Cas limites métier proposés à storyman:

- Given l'option active et une story SUBMITTED sans ticket rouverte par `update` puis resoumise, When `storyman submit` tourne, Then c'est une nouvelle soumission: le refus s'applique (AC-7 ne protège que l'état SUBMITTED ou DONE, pas la soumission suivante).
- Given l'option active, When `storyman update` demande un ticket vide pour une story qui en porte un, Then le ticket n'est pas effacé (un update n'efface pas).
- Given une story dont `ticket` vaut `SBLF 73` ou `A,B`, When `rbc frontmatter check` la lit, Then décider si la valeur est refusée ou acceptée; la story dit « sans espace ni virgule » sans dire qui le vérifie.
- Given l'option active et une story d'une epic qui porte un ticket, When `storyman submit` tourne sans ticket sur la story, Then refus: la clé de l'epic ne vaut pas ticket de la story (AC-7 dit qu'elle ne se recopie pas).
- Given une story créée avant l'activation de l'option, When l'option s'active, Then elle n'est refusée qu'à sa prochaine soumission.

---

## 1. Product Role

**Problème:** relier le travail et les commits à un ticket pour le suivi du temps, sans tracker.

**Decision (autonomous):** Compound porte une clé texte opaque; il ne la valide pas contre un tracker, ne l'interroge pas, ne synchronise rien.

**Rationale:** décision de Nicolas du 2026-12-11, déjà dans la story.

---

## 2. Target Audience

**Problème:** qui écrit et lit la clé.

**Decision (autonomous):** un développeur seul sur un client qui impose un tracker (Jira); les agents storyman, epicman, le skill commit et l'exécutable `rbc` sont les lecteurs.

**Rationale:** c'est le cas d'usage de la story; aucun autre persona n'apparaît.

---

## 3. Core Problem

**Problème:** la routine ignore qu'un ticket existe: le frontmatter n'a pas de clé, les messages de commit n'en portent pas.

**Decision (autonomous):** une clé `ticket` facultative sur story et epic, un refus de submit sur option, la clé dans les messages de commit.

**Rationale:** le minimum qui ferme le TODO de `skills/commit/SKILL.md` et sert le suivi du temps.

---

## 4. Unique Value Proposition

**Problème:** pourquoi pas un lien vers un tracker ou une synchronisation.

**Options considérées:**
- Synchronisation Jira: réseau, secrets, panne possible; écartée par la décision de Nicolas.
- Clé de texte seule: aucune dépendance, utile dès le premier commit.

**Decision (autonomous):** clé de texte seule.

**Rationale:** le suivi du temps a besoin de la clé dans l'historique git, pas de l'état du ticket.

---

## 5. Functional Scope

**Decision (autonomous):**
- Dedans: clé `ticket` au frontmatter story et epic; option de `rbc.yaml` qui rend le ticket obligatoire pour les stories; refus dans la condition d'entrée de `storyman submit`; clé dans le message de commit.
- Dehors: réseau, tracker, validation de motif, héritage epic vers story, vérification par donebot ou le harnais, rétroactivité sur SUBMITTED et DONE, fix et design (aucune clé).

**Rationale:** reprend les AC; un seul point d'application évite deux portes à maintenir.

---

## 6. Core Features

### Feature: clé `ticket` au frontmatter

**Capability:** `rbc frontmatter check` accepte la clé sur `.story` et `.epic`; storyman et epicman l'écrivent quand la demande la donne, ne la touchent pas sinon.

**Acceptance Criteria:** AC-TICKETKEY-1, AC-TICKETKEY-2 (verdict ci-dessus). Proposés à storyman: la valeur mal formée, l'update qui tente d'effacer.

**Test Approach:** test Go de table sur des fixtures de frontmatter (avec, sans, vide, mal formée); relecture des agents par le harnais de rejeu pour l'update silencieux.

---

### Feature: option de `rbc.yaml` et refus de submit

**Capability:** une valeur booléenne par projet; `storyman submit` lit la valeur par une commande Go et refuse sans ticket.

**Acceptance Criteria:** AC-TICKETKEY-3, AC-TICKETKEY-4, AC-TICKETKEY-5, AC-TICKETKEY-7. Proposés: la resoumission d'une story rouverte, la clé de l'epic qui ne vaut pas ticket de story.

**Test Approach:** tests Go de la validation de l'option (valide, invalide nommant la clé, absente); scénario de rejeu de `storyman submit` avec et sans ticket, option active, git propre après le refus.

---

### Feature: clé dans le message de commit

**Capability:** le skill commit et le commit de clôture de submit ajoutent la clé du contexte au message.

**Acceptance Criteria:** AC-TICKETKEY-6. Proposé: la règle de choix entre la clé de la story et celle de l'epic (OQ-TICKETKEY-1).

**Test Approach:** relecture de prose et rejeu: story avec ticket, sans ticket, epic seule avec ticket.

---

## 7. Critical Edge Cases

**Decision (autonomous):** les cinq cas de la section Acceptance Criteria challenge sont proposés à storyman; aucun n'est tranché ici.

**Rationale:** le brainstorm ne réécrit pas les AC.

---

## 8. Non-Functional Constraints

**Decision (autonomous):** aucun appel réseau; aucun secret; la lecture de l'option reste locale et instantanée; le message de refus est une chaîne fixe en anglais que les autres agents peuvent reconnaître.

**Rationale:** le refus vit dans une condition d'entrée, comme « awaiting user validation » de storyman.

---

## 9. External Dependencies

**Decision (autonomous):** une seule, interne: `project-config` (`rbc.yaml`, `rbc config`). Aucune API externe; le tracker n'est jamais appelé.

**Rationale:** story `dependsOn: project-config`; elle passe avant dans l'epic.

---

## 10. Major Risks

**Decision (autonomous):**
- Un agent invente ou recopie une clé: couvert par AC-2 et AC-7, à vérifier au rejeu.
- Le refus s'étend par glissement à donebot ou aux portes du harnais: AC-7 l'interdit, un test de non-régression le garde.
- Un format de commit parsé ailleurs casse avec la clé ajoutée: vérifier les lecteurs de messages de commit du harnais avant d'écrire la règle (voir OQ-TICKETKEY-2).

**Rationale:** ce sont les trois endroits où la clé sort de son périmètre.

---

## 11. Boundaries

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

Existe déjà: `rbc frontmatter check <target>` et, par `project-config`, `rbc config check|show`. Nouveau: la clé `ticket` acceptée par `frontmatter check`, une valeur d'option dans `rbc.yaml` vue par `config check|show`, et une commande de lecture de l'option pour `storyman submit` (nom arrêté par designman).

```
rbc frontmatter check <target>      accepts key ticket on .story and .epic; exit unchanged
rbc config check [<project path>]   rejects a bad value of the story-ticket option, naming the key
rbc config show  [<project path>]   prints the option and its source
rbc config get <key>                new, name to settle: prints one effective value, read by storyman submit
```

Sens des dépendances: les lanceurs (agents, skill, utilisateur) appellent `go`; `go` n'appelle personne. Pas de boucle; storyman lit une valeur, il n'importe rien de `go`.

---

## Open Questions & Gaps

---

## Next Steps

- `rbc:storyman update ticket-key with brainstorm`: reprendre les cinq cas limites proposés, éclater AC-TICKETKEY-7 si utile, résoudre OQ-TICKETKEY-1 et OQ-TICKETKEY-2.
- Vérifier que `project-config` a livré `rbc config` avant le design.
- `rbc:designman` : nom de l'option, nom de la commande de lecture, ordre des clés du frontmatter.

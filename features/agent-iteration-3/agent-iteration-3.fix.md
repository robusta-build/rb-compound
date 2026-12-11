---
owner: agent-iteration-3.epic.md
infix: AGENTITERTHREE
status: OPEN
---

# Fix : Agents, itération 3

## FIX-AGENTITERTHREE-1 — Boucles d'attente shell sans fin dans les agents (P2)

### Problem

Un agent qui attend un travail en arrière-plan doit finir sans rien laisser derrière lui. Les agents tddman, checkbot et boss écrivent des boucles `until` à la main, qui ne se terminent jamais ou survivent à l'agent.

### Context

    until ! pgrep -f "npm test"; do sleep 5; done
    until grep -q '"stop_reason":"end_turn"' <transcript>; do sleep 5; done

Session ee5f9d7f (boss atw, symetries, 2026-12-11) : 112 boucles pgrep (checkbot 76, tddman 26, boss 6, storyman 4) et 20 boucles grep end_turn, toutes dans tddman. Le grep ne finit jamais, un sous-agent se terminant par SubagentHandback ; le pgrep se voit lui-même. Contredit en partie : 3 boucles passées en arrière-plan à 180 s sont revenues avec le log. Chiffres de l'utilisateur, non revérifiables : ~10 h de boucles, 8 orphelines jusqu'à 5 h après boss.

La ligne 9 de tddman.md, checkbot.md et boss.md impose le premier plan, en conflit avec le passage en arrière-plan à 180 s, et ne dit pas comment attendre.

### Intended fix

Interdire les boucles d'attente et attendre la notification de fin de tâche. À défaut, une boucle bornée dont le motif ne se reconnaît pas lui-même, tuée avant le hand-back.

### Fix proposal

- Retenu : interdire les boucles, s'appuyer sur la notification de fin ; coût : réécrire la ligne 9 des trois agents.
- Repli : boucle bornée, motif auto-exclu (`[n]pm test`), tuée par l'agent avant son hand-back.
- Contrainte : dire ce que fait l'agent quand une commande passe en arrière-plan à 180 s.
- Contrainte : aucune boucle ne survit à son agent, quel que soit le chemin retenu.

- Fixed:

## FIX-AGENTITERTHREE-2 — Suites longues passées en arrière-plan sans règle d'attente (P2)

### Problem

Une suite de tests longue doit se terminer ou être attendue proprement par l'agent qui la lance. Au-delà de 180 s, le shell la passe en arrière-plan et l'agent reste à attendre une tâche de fond.

### Context

    "moved to the background after running for 180s"   125 commandes : checkbot 71, tddman 43, boss 11
    "so that a message that arrived ... be delivered"  123 commandes : tddman 100, boss 15, storyman 8

Session ee5f9d7f (boss atw, symetries, 2026-12-11) : `npm test` dépasse 180 s sous la charge d'agents parallèles. L'attente d'une tâche de fond alimente les refus SubagentStop (P1, features/harness-mechanics/harness-mechanics.fix.md) et les boucles faites à la main de FIX-AGENTITERTHREE-1, entrée liée et non fusionnée. Sous cette charge, les tests chronométrés deviennent instables (symetries FIX-PELUCHES-1, `tests/sabre.cjs` vert 2 fois sur 5) : bug côté projet, mais il déconseille les `npm test` en parallèle.

### Intended fix

Dire aux agents comment lancer une suite longue : en arrière-plan d'emblée, puis attendre la notification de fin sans rien boucler. Ne pas lancer deux suites en parallèle sur la même machine.

### Fix proposal

- Retenu : règle explicite dans checkbot et tddman, lancement en arrière-plan puis attente de la notification ; coût : deux fichiers d'agent à réécrire.
- Alternative : découper les suites pour tenir sous 180 s ; coût : travail côté projet, hors de ce dépôt.
- Contrainte : la règle ne produit aucune boucle d'attente, cf. FIX-AGENTITERTHREE-1.

- Fixed:

## FIX-AGENTITERTHREE-3 — Le hook exige le rapport via Write d'agents qui n'ont pas Write (P2)

### Problem

Tout agent `rbc:` doit pouvoir écrire son rapport d'exécution avec l'outil que le hook lui demande. Checkbot, bulkman et wkbot n'ont pas cet outil et se rabattent sur le shell, que le classifieur de permissions refuse.

### Context

    agents/checkbot.md:6            tools: Read, Glob, Grep, Bash      (bulkman, wkbot : pas de Write non plus)
    go/internal/hook/report.go:37   rapport demandé "with the Write tool" (contexte de départ)
    go/internal/hook/report.go:87   idem dans la raison de refus
    go/internal/hook/report.go:16   owesReport : tout agent au préfixe rbc: (atw.go:17)
    "No such tool available: Write"                    14 fois sur 20 appels Write de checkbot
    .harness-denied.jsonl (symetries) 08:20:15Z "Classifier unavailable", `cat >` agent a2b4cc42ae3ccc076
    .harness-denied.jsonl (symetries) 13:31:46Z "[Undermining Oversight]", agent abae1f7d504189859

Session atw peluche (symetries, 2026-12-11). Le premier refus a fini par écrire le rapport ; le second a laissé un seul stub `abae1f7d504189859.1.json` (587 s). Les 45 rapports manquants attribués à ce bug n'en viennent que pour 1 ; 44 viennent de runs repris, entrée de features/harness-mechanics/harness-mechanics.fix.md.

### Intended fix

Que le rapport d'un agent sans outil d'écriture existe quand même, sans passer par le shell. Soit l'agent reçoit l'outil, soit le hook écrit le rapport à partir du message de hand-back.

### Fix proposal

- Retenu : le hook écrit le rapport depuis le hand-back ; couvre checkbot, bulkman et wkbot, coût : changer le contrat du hook et son test.
- Alternative : ajouter Write à checkbot ; coût : trois fichiers d'agent, et un agent de plus qui peut écrire hors de son fichier.
- Écarté : laisser le repli shell, le classifieur le refuse de façon aléatoire.
- Contrainte : le texte du hook ne cite plus Write pour un agent qui ne l'a pas.

- Fixed:

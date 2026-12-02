---
lastUpdate: '2026-12-02'
owner: agent-iteration.epic.md
infix: AGENTITERATION
status: OPEN
---

# Fix : agent-iteration, Revenir à de simples agents Claude Code, sous le préfixe rbc

## FIX-AGENTITERATION-1 — storyman tronque une story en la découpant sur un index de chaîne (P2)

### Problem

Storyman doit modifier une story sans perdre une ligne qu'il ne touche pas. Il l'a découpée avec un script Python sur la première occurrence d'un titre, et la story drop-batches est tombée à 22 lignes.

### Context

Run `boss atw agent-iteration`, batch B12, 2026-12-01, appel `rbc:storyman update ... drop-batches.story.md with brainstorm`, script lancé par Bash :

    d=s.index('## Dependencies'); s=s[:d]+"## Dependencies\n\n- Dep 1 : ...\n"

La première occurrence de `## Dependencies` était dans le paragraphe de contexte (« La section `## Dependencies` reste de la prose »), pas dans le titre. La fin du contexte, les AC, les Boundaries et le plan de documentation ont disparu. Commitée telle quelle dans 60359bf, restaurée depuis 080f8b5 dans 07b70d9 (D41 de decisions-and-questions.md). Designman l'a rattrapée à l'étape suivante, sans lui la perte passait. Transcription du sous-agent : `~/.claude/projects/-Users-nicolaszozol--herdr-worktrees-rb-compound-develop/c42434c2-018c-4fb2-bedc-9f3035c8d225/subagents/agent-a0bb4c83a1013283d.jsonl`. Comparer `git show 60359bf^:features/agent-iteration/drop-batches/drop-batches.story.md` et `git show 60359bf:...`.

### Intended fix

Une modification de structure d'un document Compound (story, design, epic, brainstorm, fix), comme remplacer une section, se fait avec Edit, qui refuse une chaîne non unique, ou avec Write après lecture du fichier ; jamais en découpant le texte sur un index de chaîne. Les scripts restent permis pour les modifications mécaniques sur plusieurs fichiers (renommages) ; toute écriture par script est suivie d'un contrôle : `git diff --stat` sur les fichiers touchés, ou un comptage grep de ce qui devait changer.

### Resolution proposal

- Retenu (Nicolas, 2026-12-01) : la règle étroite ci-dessus, une phrase à côté du préambule commun des agents qui écrivent des fichiers, hors boss (couvert par FIX-AGENTITERATION-2)
- Écarté : interdire les scripts ; sed ou un script valent mieux que Edit pour un renommage sur des dizaines de fichiers, et l'habitude vient de la consigne du mode auto de Claude Code
- Écarté : un contrôle de taille après écriture, il ne voit pas une perte qui garde le titre

- Fixed: 2026-12-01

## FIX-AGENTITERATION-2 — Le Boss commite sans contrôle le document qu'un agent vient d'écrire (P3)

### Problem

Le Boss doit commiter une story ou un design seulement s'il a gardé ses sections et ses AC. Il commite le document tel que l'agent l'a écrit : la story tronquée de FIX-AGENTITERATION-1 est partie dans un commit de brainstorm.

### Context

Run `boss atw agent-iteration`, batch B12, 2026-12-01. Après `rbc:storyman update` sur drop-batches, le Boss a commité 60359bf « docs(drop-batches): brainstorm drop-batches » sans relire la story : elle avait perdu ses AC, ses Boundaries et son plan de documentation.

    git show --stat 60359bf
    git show 60359bf:features/agent-iteration/drop-batches/drop-batches.story.md

La story y fait 22 lignes (-84 dans un commit de brainstorm). La perte n'a été vue qu'à l'étape suivante, par designman, qui ne trouvait aucun AC à citer. D41 de decisions-and-questions.md note « committed unchecked by the Boss ». Le contrôle du Boss est de la prose, aucun code ne vérifie le document avant le commit.

### Intended fix

Avant de commiter une story ou un design écrit par un agent, un contrôle déterministe en Go vérifie que le document garde ses sections obligatoires et ne perd aucun AC par rapport à la version commitée, sauf retrait annoncé par l'agent. Un échec arrête l'étape au lieu de commiter.

### Resolution proposal

- Retenu : un contrôle Go appelé par le Boss avant chaque commit d'un document écrit par un agent, sections selon le gabarit (Story, Acceptance Criteria, Boundaries...)
- Retenu : comparer les AC au document du dernier commit, un AC disparu sans retrait annoncé fait échouer le contrôle
- Contrainte : l'échec arrête l'étape et ne commite rien, le Boss ne le contourne pas en prose

- Fixed: 2026-12-01

## FIX-AGENTITERATION-3 — wkbot cherche un Status d'epic qui n'existe pas à la fermeture (P4)

### Problem

À la fermeture du worktree d'un epic, wkbot doit rendre son rapport au format fixe. Il lit un Status dans le fichier epic, ne le trouve pas et ajoute une note hors format.

### Context

Reproduction, 2026-12-02, `wk close agent-iteration` depuis le checkout principal (worktree `develop`, branche `epic/agent-iteration`, workspace herdr wH). Issue `closed`, correcte, mais le rapport portait :

    note: epic status not found in .../features/agent-iteration/agent-iteration.epic.md; branch kept, nothing merged

Le glossaire dit : « An epic has no Status: it reads the Status of its stories. » La lecture du Status pour la fermeture (agents/wkbot.md:87) et la note de l'étape 8.4 (agents/wkbot.md:246) visent « the story or epic file ». La liste fixe des notes du Report (agents/wkbot.md:268) ne contient que `story status <status>`. La note ne bloque jamais, mais chaque fermeture d'epic produit cette fausse alerte.

### Intended fix

Fermer un epic n'émet aucune note de status : seule la fermeture d'une story en note un. Pas d'agrégat des stories de l'epic, car un epic peut avoir livré toutes ses stories et rester ouvert en attendant les suivantes.

### Resolution proposal

- Retenu (Nicolas, 2026-12-02) : restreindre la lecture du Status et la note de l'étape 8.4 à une story, les variantes bash et PowerShell restent inchangées
- Écarté : résumer le Status des stories de l'epic en une note, ce résumé ne dit rien d'un epic qui attend ses prochaines stories

- Fixed:

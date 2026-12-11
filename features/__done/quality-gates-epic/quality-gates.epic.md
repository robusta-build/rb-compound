---
epic: quality-gates-epic
infix: QUALITYGATES
version: MVP
---
# Epic : Quality gates, un regard adverse et un checker qui contrôle la façon d'arriver au vert


## Epic

En tant que Nicolas, qui destine RB Compound à des entreprises établies construisant de gros logiciels sur plusieurs mois, je veux que la suite porte un regard extérieur sur les designs et le code, et des contrôles qui vérifient comment on arrive au vert, afin qu'un run autonome ne valide plus seul son propre travail.

## Contexte & architecture cible

Un benchmark contre Pocock, pstack, Osmani et Superpowers (`output/benchmark/agent-suites-comparison.xlsx`, onglet Recommandations Compound) relève ces manques :

- Aucune revue de code dans la suite : boss enchaîne le code et le submit sans regard extérieur.
- `boss atw` approuve son propre design.
- Rien sur la sécurité et la performance.
- checker vérifie le vert, pas la façon d'y arriver.

Le partage des rôles proposé : checker établit des faits reproductibles, noman juge et rapporte, l'humain arbitre. Le benchmark nomme cet agent `reviewman` et le place avant `storyman submit` ; il devient noman, placé entre le code et le commit, car le submit vient après le commit.

Contraintes :

- Plugins (`features/compound-plugins-epic/compound-plugins.epic.md`) : tddman et checker sont dans `rb-compound`, gratuit, qui n'appelle aucun agent absent. Un nouvel agent va au complet : noman est dans `rb-compound-full`. L'appel à noman n'est donc jamais écrit dans tddman ; il revient à boss ou à l'agent principal. Le script de checker voyage avec la skill dans le gratuit, et compound-inventory doit le ranger, comme noman.
- Lancement : un sous-agent peut en lancer un autre sur ce poste, s'il a l'outil. 293 lancements en arrière-plan relevés dans les transcripts de sous-agents, du 2026-10-01 au 2026-11-04, plus 3 échecs dus au classifieur de permissions. boss peut donc lancer noman. `agents/storyman.md:69` et `agents/toolman.md:44` affirment le contraire.
- Epic voisine : le batch B1 de compound-plugins-epic réécrit aussi tddman et la routine de `CLAUDE.md` (OQ-QUALITYGATES-5).

## Boundaries

Ces blocs esquissent le contenu proposé des stories ; chaque design les fixe.

```
  Arrow = depends on, from client code to the API it uses.
  No arrow from tddman to noman: tddman ships in rb-compound, noman does not.

  agent `boss` [modified: codeman-spike, noman], main agent
      │                    │                      │
      │ CLI                │ CLI                  │ CLI
      ↓                    ↓                      ↓
  agent `noman`        agent `codeman`        agent `tddman`
  [new: noman]         [modified:             [modified: checker-depth,
                        codeman-spike]         codeman-spike]
      │                    │                      │
      │ CLI                │ CLI                  │ CLI
      ↓                    ↓                      ↓
  skill `checker` [modified: checker-depth]
```

### CLI API of skill `checker` — modified

Client code : tddman, codeman, `noman diff`, et les contrôles de `storyman done` et de doneman, qui appliquent la skill aux tests.

- Invocation : `/checker before [fast|full]`, `/checker after [fast|full]`. `before` prend la référence, `after` compare.
- Sortie : verdict PASS ou FAIL, sans question, avec les seuls échecs, séparés entre anciens et nouveaux, les tests disparus et les checks désactivés dans le diff. Les logs restent hors du contexte de l'appelant.
- Commandes : déclarées par le projet, détection en secours. Formatage et lint limités aux fichiers modifiés.
- Format exact, emplacement de la référence et codes de sortie : décidés par le design de checker-depth.

### CLI API of agent `codeman` — modified

Client code : l'humain, l'agent principal, boss.

- Invocation : `codeman <phrase | chemin de story>`.
- Sortie : le code et un rapport court. Ni archi, ni Progress, ni roadmap, ni pause de revue.
- Modèle : `sonnet`.

### CLI API of agent `tddman` — modified

Client code : l'humain, l'agent principal, boss.

- Invocation inchangée. La voie structurée : `checker before`, rouge puis vert, `checker after`, verdict lu sans dialogue.
- Ne lance jamais noman.

### CLI API of agent `noman` — new

Client code : boss et l'agent principal, jamais tddman.

- `noman design <feature>` : objections au design avant APPROVED, écrites en entrées Open Questions.
- `noman diff <feature>` : conformité aux R- et AC, puis standards du projet.
- `noman security`, `noman perf` : à la demande (OQ-QUALITYGATES-6).
- Sortie : un rapport. noman ne met aucun veto, l'humain arbitre.

### CLI API of agent `boss` — modified

Client code : l'humain.

- Invocations inchangées. Entre le code et le commit, boss lance `noman diff` ; avant d'approuver un design, `noman design`.
- La branche codeman de ses phases Implement et Fix suit OQ-QUALITYGATES-1 et OQ-QUALITYGATES-2.

## Fait

Rien de livré à ce jour.

## À faire

Stories à écrire par storyman. Leur périmètre est retenu par Nicolas ; leur nom et le détail ci-dessous sont des propositions issues de la discussion, non validées point par point.

* Batch B1
    - checker-depth — story à écrire. Approfondir `skills/checker/SKILL.md`. Défauts relevés : elle pose des questions (« Which option? ») alors que tddman et codeman ne peuvent pas dialoguer en cours de tâche ; elle propose de sauter les tests en échec, à rebours de sa règle 4 ; elle formate tout le dépôt (`prettier --write .`, `eslint . --fix`) malgré sa règle « scope smart » ; sans référence de départ, elle ne distingue ni échec ancien et nouveau, ni test disparu ; commandes devinées par une table figée ; tests d'intégration seulement sur demande ; logs déversés dans le contexte de l'appelant. Direction : verdict PASS/FAIL structuré sans question, commandes déclarées par le projet avec détection en secours, formatage et lint limités aux fichiers modifiés, référence prise en `before` puis comparée en `after`, détection des checks désactivés dans le diff (skip, `@Disabled`, `eslint-disable`, `ts-ignore`, seuils abaissés), niveaux `fast` et `full`, script qui ne renvoie que le verdict et les échecs. Fondation, seule dans son batch : tddman, codeman et `noman diff` lisent ce verdict, et tddman s'y aligne.

* Batch B2 — bloqué par checker-depth
    - codeman-spike — story à écrire. Séparer nettement `agents/codeman.md` et `agents/tddman.md` : tous deux en `model: opus`, textes presque identiques, et codeman n'a rien d'un one-shot (lecture des archi, design APPROVED attendu, pause de revue, bloc Progress), alors que boss l'emploie déjà pour les spikes, les stories sans design et les fix sans test runner (`agents/boss.md:237` et `:350`). Direction : codeman allégé, en `sonnet`, entrée une phrase ou une story, sortie le code et un rapport court, sans archi, Progress, roadmap ni pause ; que sonnet suffise se vérifie sur un vrai spike. tddman reste la voie structurée. Le cas des fix sans test runner garde le tampon `Fixed:` et le rapport des lignes de doc périmées (OQ-QUALITYGATES-2). codeman est cité dans 11 fichiers, dont `CLAUDE.md`, que seul Nicolas modifie : hand-off. Écrit dans tddman après checker-depth, dont il reprend le verdict.

* Batch B3 — bloqué par checker-depth, dont `noman diff` lit le verdict, et par codeman-spike, qui écrit aussi dans `agents/boss.md` et le `CLAUDE.md`
    - noman — story à écrire. Agent adversarial, en contexte neuf, sans enjeu dans ce qu'il lit : « le type qui apporte les mauvaises nouvelles ». Nom recommandé par l'agent naming, avec deux pièges à traiter : le nom peut suggérer un veto, alors que noman rapporte et que l'humain arbitre ; une signature nue « reviewed by noman » se lit « reviewed by no man ». Modes proposés : `noman design <feature>`, `noman diff <feature>`, `noman security` et `noman perf` (OQ-QUALITYGATES-6). Revue placée entre le code et le commit. Lancé par boss ou l'agent principal. Le tracker reste dehors (OQ-QUALITYGATES-3) ; le traitement de ses objections en `boss atw` suit OQ-QUALITYGATES-4. Conséquences constatées : `skills/open-question/SKILL.md` et `skills/relevant-oq/SKILL.md` gagnent un auteur d'entrées ; noman rejoint la liste fermée des workflow agents (`ubiquitous-language.md:73`, `code/action-audit/src/journal/types.ts`, `code/action-audit/src/hook/vocabulary.ts`) ; la routine de `CLAUDE.md` est un hand-off.

## Décisions structurantes

- 2026-11-04 — Le périmètre de l'epic est de trois stories : noman, checker-depth et codeman-spike (Nicolas).

## Open Questions & Gaps

- OQ-QUALITYGATES-1: Le code d'un spike peut-il aller jusqu'au submit ?
- Proposition: Non, il repasse par tddman, sauf si aucun test runner ne couvre les fichiers.
- Rationale: Un spike n'écrit pas de test pour son code jetable, alors qu'aujourd'hui boss mène au submit tout ce que produit codeman.
- Resolution: Un spike ne passe par aucune quality gate, par définition : son code peut être committé tel quel, sans repasser par tddman, qu'il soit bon ou pas. Si tddman veut ensuite en tirer quelque chose de propre, tant mieux.

- OQ-QUALITYGATES-2: Le cycle fix passe-t-il à tddman seul, avec un test de reproduction rouge ?
- Proposition: Oui, avec la même exception : aucun test runner ne couvre les fichiers.
- Rationale: Le test rouge prouve que le bug est reproduit avant sa correction, et boss applique déjà cette exception à ses fix.
- Resolution: Oui, le fix passe par tddman avec un test rouge qui reproduit le bug, sauf si aucun test runner ne couvre les fichiers. Si tddman n'arrive pas à écrire un test adéquat, on ne réessaie pas : le Boss s'arrête et propose des solutions, dont celle de passer en force sans test.

- OQ-QUALITYGATES-3: Le tracker reste-t-il hors de noman, dans sa propre story ?
- Proposition: Oui.
- Rationale: Synchroniser avec Jira n'est pas un travail adversarial.
- Resolution: Pas de synchronisation avec un tracker dans l'agent adverse (noman, devenu nobot). Une epic et une story peuvent porter une clé ticket. Une option de rbc.yaml peut rendre le ticket obligatoire pour les stories : sans ticket, la story ne peut pas être soumise. Le but est de suivre son temps de développeur. Pour les epics, le ticket reste toujours facultatif, même avec cette option. Question ancienne : vérifier ce qui a bougé depuis.

- OQ-QUALITYGATES-4: En `boss atw`, boss décide les entrées `ask` et pourrait balayer les objections de noman : les graves remontent-elles quand même à Nicolas ?
- Proposition: Oui, les objections graves remontent dans son rapport, même en atw.
- Rationale: Sans cela, atw efface le regard extérieur que noman apporte ; remonter n'arrête pas le run.
- Resolution: Oui, les objections graves remontent à Nicolas même en atw, sans arrêter le run ; par le rapport s'il existe encore, sinon par le canal qui l'a remplacé.

- OQ-QUALITYGATES-5: Cette epic passe-t-elle avant le batch B1 de compound-plugins-epic, qui réécrit aussi tddman et la routine ?
- Proposition: Oui, les trois stories d'abord, le batch B1 de compound-plugins-epic ensuite.
- Rationale: free-agents-decoupling découple alors le texte final de tddman et routine-split déplace une routine déjà à jour, sans double réécriture ; la ROADMAP note déjà ces plugins comme non prioritaires.
- Resolution: Plus rien à trancher : les batchs ont disparu et ces stories ont sans doute déjà été écrites. À revérifier pour s'assurer que le résultat est conforme.

- OQ-QUALITYGATES-6: Les modes sécurité et performance de noman font-ils partie de sa première livraison ?
- Proposition: Oui, à la demande seulement ; le déclenchement quand le design les signale attend, car il oblige à modifier designman.
- Rationale: Nicolas a répondu « peut-être » ; ces deux modes couvrent un manque du benchmark, et lancés à la demande ils ne coûtent rien aux autres stories.
- Resolution: L'agent adverse n'a rien à voir avec designman : il intervient après tddman, qui lance la review, et cette review comprend toujours une vérification de sécurité et de performance.

## Hors scope

- La synchronisation avec le tracker (Jira) : story séparée, hors de cette epic (OQ-QUALITYGATES-3).
- Les autres recommandations du benchmark.

# Amélioration du Workflow avec Claude Code

Actuellement, mon workflow avec Claude pour développer une application logicielle est le suivant:

## Deux projets en parallèle

En général, je travaille sur deux projets complètement disjoints, avec une fenêtre de Claude pour chaque projet.
Il peut m'arriver de travailler sur deux fenêtres de Claude pour le même projet sur des sujets orthogonaux.

Chaque projet avance alors à son rythme, et claude fait parfois des longues taches de 5 minutes ou plus,
et parfois, il a rapidement besoin de moi soit pour répondre à des questions, soit pour choisir la prochaine tâche à
faire.

## problematique

Mon problème est que j'ai besoin que Claude soit plus autonome pour choisir et executer la prochaine tâche,
et qu'il soit capacble de mettre dans un flux les questions en suspend, tout en avancçant, bien que je n'ai pas encore
répondu aux questions.
On verra cela en détail pâr la suite.
Cela me laissera du temps pour faire un travail en profondeur sur mes priorisation, ma revue de PRD ou le test des
résultats.

## Workflow par projet

Voici mon workflow pour un projet donnée:
J'écris un fichier Roadmap.md dans lequel je met les features qui me viennent en tête et surtout je les priorise.

Ensuite pour chaque feature de la roadmap, je fais un fichier <feature>.idea.md qui explique le problème, puis j'appelle
l'agent "brainstorm", qui est typiquement le raisonnement d'un Product Manager.
Celui-ci pose des questions pour clarifier le problème, propose de façon active les réponses avec une rationale,
que je valide ou pas.
Cela génère alors un fichier <feature>.brainstorm.md qui contient les réponses validées, avec différents axes du
produit.

On peut alors appeler un agent /concept qui va se baser sur le brainstorm pour proposer une solution technique et les
Acceptance criteria
validant la feature, que je valide ou pas.
Cela génère alors un fichier <feature>.prd.wip.md qui contient le plan d'action pour l'implémentation du code.

Enfin un agent appelé coder, ou tdd si on veut faire du test driven development, ou PBcode si on veut coder en
PowerBuilder,
va se baser sur le PRD pour implémenter le code, étape par étape. Il ne pose pas de question, et va itérer jusqu'au code
final. Les tests automatiques permettent de valider.

En cas de blocage ou à la fin de la réalisation, la Skill 'ping' me notifie par Slack du blocage ou de la réussite.

Après que le code soit implémenté, il faut ensuite mettre à jour la documentation avec la commande 'docs' puis commiter
encore une fois.
Pour cela, j'utilise la Skill /commit qui me génère un message de commit clair et précis, que je valide ou pas.

Une fois que j'ai validé personnellement la feature, je merge la Pull Request dans la branche `develop` on peut la
supprimer de la roadmap et renommer le prd en <feature>
.prd.done.md.

## Ce que je voudrais faire

Je voudrais que Claude soit plus autonome pour réaliser les tâche avec toutes les étapes, quitte à se tromper et devoir
recommencer.
Pendant qu'il avance, il me rédige toute une série de questions en suspend, mais Claude choisis une solution pour
avancer.
Il me note celle qu'il a choisit avec le rationale qui a conduit à ce choix, et note les propositions alternatives qu'il
aurait pu choisir, en précisant les "pro and cons".

IL y a donc deux sujets à traiter:

### Réalisation d'une tâche

- Ayant choisit une tâche dans Roadmap.md, Claude doit être autonome pour créer une nouvelle branche Git dédiée à la
  feature, la réalisation des fichiers .idea.md,
  .brainstorm.md, .prd.md, et l'implémentation du code, et la mise à jour de la documentation sans me demander de
  validation à chaque étape. Il doit avancer en itérant, quitte à devoir revenir en arrière et refaire une partie du
  travail.
- Claude doit être capable de gérer un flux de questions en suspend, tout en avançant dans la réalisation de la tâche.
  Il doit noter les questions, les propositions de réponses, et les choix qu'il fait pour avancer, avec une rationale
  claire.
- Claude doit être capable de me notifier par Slack en cas de blocage ou à la fin de la réalisation, sans que j'ai à lui
  demander.
- Claude ne fait JAMAIS plusieurs features en parallèle, parce que chaque feature est dans une branche dédiée, et que le
  travail sur une feature doit être terminé avant de passer à la suivante.

### Passage à la tâche suivante

- Une fois la tâche réalisée, Claude choisit tout seul dans la roadmap la prochaine tâche à réaliser. En utilisant la
  Skill nxt, il doit être capable de me proposer la prochaine tâche à réaliser, avec une rationale claire du pourquoi il
  a choisi cette tâche plutôt qu'une autre. Il est cependant essentiel dans son choix de prendre une tâche qui ne dépend
  pas d'une tâche précédente non encore validée personnellement.
- En effet, on va partir de la branche develop pour créer une nouvelle branche.

## Plan pour réaliser cette amélioration de Workflow

Voici mes idées. A toi ensuite de les questionner, améliorer et augmenter.

1. Il faut pour chaque projet avoir une structure claire des fichiers, afin que les agents ne s'embrouillent pas dans
   les fichiers. Par exemple, on peut faire une structure comme suit:
    - .claude/
    - CLAUDE.md
    - ROADMAP.md
    - features/
    - features/<features1>/
    - features/<features1>/<feature1>.idea.md
    - features/<features1>/<feature1>.brainstorm.md
    - features/<features1>/<feature1>.prd.wip.md -> features/<features1>/<feature1>.prd.done.md
    - features/<features2>/
    - features/<features2>/<feature2>.idea.md
    - etc.

2. Il faut réfléchir si les commandes et Skills concernées ne devraient pas plutôt être des agents, afin qu'il y ait une
   meilleure
   gestion du contexte. Cela doit être fait au cas par cas. Je pense que c'est bon tel quel, mais c'est à valider.

3. Il faut définir un agent "manager de projet" qui va être chargé de gérer le workflow, et de faire le lien entre les
   différents agents. C'est lui qui va choisir la prochaine tâche à réaliser, et qui va gérer le flux de questions en
   suspend. On va appeler cet agent "boss".





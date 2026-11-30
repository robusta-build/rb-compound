# RB Compound : plan d'action du harnais du Boss

Nov 28, 2026 · @Nicolas

En mode ATW, le Boss doit finir une épique et la fusionner dans develop sans te solliciter, sauf sur une liste fermée de motifs d'arrêt. Ce plan y arrive en onze actions, des plus simples (du texte à réécrire) aux plus mécaniques (hooks, contrôles, fusion automatique).

Hors périmètre, à ta demande : le renommage des agents et du produit, la distribution du plugin et les questions de marque. Les noms actuels sont gardés : Boss, Epic Man, Story Man, Brainstorm Man, Design Man, TDD Man, Fixman.

Chaque point porte son niveau de preuve. **(source)** : lu dans une page ouverte, listée en fin de document. **(raisonnement)** : déduit pendant notre échange, sans source. **(à vérifier)** : dépend de tes fichiers ou de ta configuration.

## Diagnostic : pourquoi le Boss s'arrête

Le Boss s'arrête surtout parce que, dans ses consignes, la règle générale « demande à l'humain » pèse plus lourd que le mode ATW.

Ce que tu as constaté :

- Environ 25 demandes d'avis pour une seule épique.
- En ATW, il s'arrête quand même sur des RLOQ.
- Il s'arrête sur des bugs qu'il pourrait corriger lui-même.
- Après un brainstorm, il demande s'il doit mettre à jour la story ou l'épique.
- Arrêt légitime : une épique voisine n'a pas avancé comme prévu, et la contourner obligerait à modifier son code.

Les trois causes probables **(raisonnement, à vérifier dans tes fichiers)** :

| Cause | Ce qu'elle produit | Traitée par |
| --- | --- | --- |
| Contradiction dans les consignes : « les RLOQ sont pour l'humain » est répété partout, ATW n'est qu'une exception dite une fois | Sur une longue session, la règle générale gagne | Actions 3 et 4 |
| Les sous-agents ignorent le mode | Story Man rend « RLOQ en attente d'un humain », le Boss relaie | Action 3 |
| Réflexe du modèle devant un document validé | Il demande la permission avant de réécrire une story ou une épique | Action 5 |

Fait confirmé par toi : ATW tient en un paragraphe à un endroit et un ou deux ailleurs, sans autre garde-fou qu'une phrase.

## Principes du harnais

Un harnais transforme « la plupart du temps » en « toujours ». Ce qui doit toujours arriver va dans du code ; ce qui demande du jugement reste dans le prompt.

Les leviers, du plus important au moins important. Le classement est un raisonnement, nourri des sources citées.

1. **La vérification.** Un agent qui constate lui-même que ça marche (tests, build, appli lancée) se corrige seul. Une boucle sans surveillance ne vaut que par un vérificateur digne de confiance **(source : Osmani, Loop Engineering)**.
2. **La condition d'arrêt.** Celui qui a fait le travail ne décide pas seul que c'est fini ou bloqué : un critère externe tranche **(source : Osmani ; doc Claude Code sur /goal)**.
3. **Le contexte.** Chaque agent reçoit le strict nécessaire, en contexte frais. L'état vit dans des fichiers, pas dans la conversation **(source : Osmani, Loop Engineering)**.
4. **Les permissions et l'isolation.** Un worktree par épique, des commandes autorisées nommément, l'interdit bloqué techniquement.
5. **L'observabilité.** Registre de décisions, rapports factuels, analytics.
6. **La boucle d'amélioration.** Chaque arrêt inutile devient une règle ou un contrôle.

Quand demander, quand trancher :

- Demander seulement si la probabilité d'erreur, multipliée par son coût, dépasse le coût de l'interruption.
- Réversible : décider vite et bas. Irréversible : s'arrêter.
- Noter le contexte, la décision et ses conséquences, pour pouvoir la contester plus tard.
- Imaginer l'échec avant d'agir.

Ces quatre règles viennent de la théorie de la décision, des portes à sens unique de Bezos, des ADR de Nygard et du pre-mortem de Klein, cités de mémoire.

Le prix de l'autonomie : sans le goulot humain, les petits défauts s'accumulent plus vite qu'on ne les rattrape **(source : Osmani, Code Agent Orchestra)**. D'où le registre de l'action 2, relu avant chaque merge au début.

## Actions 1 et 2 : liste d'arrêts et registre de décisions

Le Boss ne s'arrête que sur sept motifs ; tout le reste, il le tranche et le consigne.

### Action 1 : écrire la liste fermée des arrêts

| N° | Motif d'arrêt | Exemple | Origine |
| --- | --- | --- | --- |
| 1 | Opération irréversible ou destructrice | Suppression de données, migration sans retour | Superpowers |
| 2 | Action sensible côté sécurité | Secrets, droits, authentification | Superpowers |
| 3 | Effet de bord hors du worktree, non délégué | Publication, release vers main | Superpowers |
| 4 | Plan si cassé que toute suite serait une devinette | Story contradictoire avec son épique | Superpowers |
| 5 | Boundary d'épique non prévue qui casse | Corriger oblige à modifier le code d'une autre épique | Toi |
| 6 | Dépendance non levée vers une autre épique | L'épique attendue n'est pas encore livrée | Toi |
| 7 | Budget d'escalade épuisé | Fixman a consommé ses tentatives | Raisonnement |

Les quatre premiers motifs sont ceux des skills executing-plans et subagent-driven-development **(source)**. Superpowers range aussi la fusion dans le motif 3 : ici, la fusion de l'épique dans develop est déléguée explicitement (action 9).

Fini quand : la liste existe à un seul endroit, citée par la consigne ATW et lue par le hook d'arrêt.

### Action 2 : tenir un registre de décisions

Toute décision prise à la place d'une question s'écrit en trois champs : ce qui est décidé, pourquoi, ce que ça coûte si c'est faux **(source : Superpowers, « rulings »)**.

- Le coût se choisit parmi trois niveaux imposés : réversible dans la story, réversible dans l'épique, touche l'extérieur. Un agent sous-estime volontiers le coût de ses choix, d'où l'absence de champ libre **(raisonnement)**.
- « Touche l'extérieur » n'est pas une décision : c'est un arrêt.
- Un registre par épique, rangé à côté d'elle. Les réponses aux questions gardent ta convention « (boss) ».
- Au début, tu relis le registre avant chaque merge. Ensuite, seulement les décisions chères.

Exemple indicatif :

```yaml
- ruling: La story 3 réutilise le DTO de la story 1
  pourquoi: même contrat, évite une duplication
  cout_si_faux: reversible-dans-l-epique
  origine: RLOQ de la story 3
```

Fini quand : une épique ATW se termine sans aucune question « est-ce que je continue ? », et chaque décision a sa ligne.

## Action 3 : le harnais ATW en quatre pièces

ATW cesse d'être une exception écrite dans une phrase : c'est un état dans un fichier, gardé par un hook.

&#91;embedded content: hook d'arrêt en ATW · 3 décisions, 1 boucle\]

À chaque fin de tour, le hook lit le fichier d'état. Il ne laisse passer que trois arrêts : épique livrée, motif de la liste, budget épuisé.

1. **Fichier d'état.** Écrit au lancement de `boss atw <batch>` : mode, batch, réglages de livraison, budgets, motif d'arrêt éventuel. Le Boss le relit à chaque étape, et il survit aux longues sessions **(source : Osmani, état hors de la conversation)**.
2. **Consigne ATW séparée.** Chargée à la place du mode normal, pas comme une exception dedans. Elle contient la liste d'arrêts, le protocole de décision, les mises à jour obligatoires et les questions interdites, nommées : « est-ce que je continue ? », les résumés d'avancement, « est-ce que je mets à jour la story ? ». Superpowers interdit nommément les deux premières **(source)**.
3. **Transmission aux sous-agents.** À chaque lancement de Story Man, Design Man ou TDD Man, le Boss passe le mode. En ATW, un sous-agent rend une décision proposée ou un statut, jamais une question en attente. Superpowers utilise quatre statuts : DONE, DONE\_WITH\_CONCERNS, NEEDS\_CONTEXT, BLOCKED **(source)**.
4. **Hook d'arrêt.** Il lit le fichier d'état. Pour s'arrêter, le Boss doit y avoir écrit son motif avec un numéro de la liste ; sinon le hook le renvoie au travail.

Exemple indicatif de fichier d'état :

```yaml
mode: atw
batch: <nom du batch>
livraison:
  branche: feature
  fusion: auto-vers-develop
budgets:
  tours_de_correction: <à fixer>
  relances_du_hook: <à fixer>
arret: null   # sinon {motif: 5, detail: "..."}
```

### Ce que Claude Code fournit

Tout ce qui suit vient de la référence des hooks **(source)**.

- Un hook `Stop` empêche l'arrêt en renvoyant `decision: "block"` avec une `reason`. Claude reçoit la raison et continue. Sortir avec le code 2 a le même effet.
- `SubagentStop` fonctionne pareil pour un sous-agent : la raison devient sa prochaine instruction.
- L'entrée du hook contient `last_assistant_message` : le hook peut lire la dernière réponse du Boss.
- `stop_hook_active` vaut vrai quand Claude continue déjà à cause d'un hook d'arrêt.
- Garde-fou natif : après huit continuations de suite sans appel d'outil, Claude Code laisse le tour se terminer.
- `background_tasks` distingue « fini » de « en attente d'un sous-agent en arrière-plan ».
- Un plugin embarque ses hooks dans `hooks/hooks.json`.

Deux façons de l'écrire :

| Variante | Qui juge l'arrêt | Quand la choisir |
| --- | --- | --- |
| Hook de type `command` | Un script, d'après le fichier d'état | La version à livrer : déterministe |
| `/goal`, ou hook de type `prompt` | Un petit modèle, d'après la conversation seule | Pour essayer l'idée en une session, sans configuration |

`/goal` est un raccourci natif pour un hook d'arrêt jugé par un modèle. Son évaluateur ne lit ni fichiers ni commandes : la condition doit être démontrée dans la conversation **(source : doc /goal)**.

Deux points **(à vérifier)** :

- Si le Boss pose ses questions avec un outil de question plutôt qu'en fin de tour, le hook `Stop` ne les voit pas. Un hook `PreToolUse` sur cet outil peut les refuser en ATW.
- En entreprise, le réglage `allowManagedHooksOnly` rend `/goal` indisponible. Vérifier s'il bloque aussi les hooks d'un plugin.

Fini quand : sur une épique rejouée, aucun arrêt hors liste, et le hook a renvoyé le Boss au travail sans boucler.

## Actions 4 à 6 : RLOQ, mises à jour, bugs

Trois décisions cessent d'être des questions : répondre aux RLOQ, réintégrer un brainstorm, corriger un bug dans le périmètre.

### Action 4 : RLOQ en mode ATW

- En ATW, toute RLOQ reçoit une réponse du Boss, marquée « (boss) », avec le pourquoi et le niveau de coût.
- Elle ne remonte à toi que si elle tombe dans la liste d'arrêts.
- Relire les consignes du Boss et de chaque sous-agent, et retirer du chemin ATW toute phrase du type « les RLOQ sont pour l'humain ».

Fini quand : une épique ATW se termine sans RLOQ en attente, hors motifs d'arrêt.

### Action 5 : les mises à jour sont des étapes, pas des décisions

- Un brainstorm n'est pas terminé tant que la story n'a pas réintégré ses réponses. Même règle de la story vers l'épique.
- Réintégrer, c'est réécrire le raisonnement de la story avec les bonnes réponses en contexte. Ce n'est pas recopier le brainstorm.
- Un statut marque l'étape, et un contrôle mécanique la vérifie avant de passer au design file.

Fini quand : le Boss ne demande plus s'il doit mettre à jour la story, et le contrôle échoue si elle n'a pas bougé après un brainstorm.

### Action 6 : bugs, boucle Fixman et budgets

- Bug dans le périmètre déclaré de l'épique : Fixman le répertorie et le corrige en boucle, dans un budget.
- Bug dont la correction touche le code d'une autre épique : c'est le motif 5. Variante à trancher : ticket Fixman, et poursuite des autres stories.
- Échelle d'escalade : réessayer, puis Fixman, puis un modèle plus capable, puis toi.
- Ne jamais relancer le même modèle sans rien changer : ajouter du contexte, découper la tâche ou corriger le plan **(source : Superpowers)**.

Valeurs de référence pour fixer tes budgets **(sources)** :

| Référence | Règle |
| --- | --- |
| Superpowers | Cinq tours de correction au plus ; au quatrième, un implémenteur neuf sur un modèle plus capable |
| Osmani, Code Agent Orchestra | Un agent bloqué trois fois sur la même erreur est arrêté, et sa tâche réassignée |
| Osmani, Practical Loop Engineering | Abandon après deux tours de suite sans progrès, plus un plafond de tours |
| Osmani, Your AI coding agents need a manager | Signaler un blocage après environ 15 minutes sans avancée réelle |

Fini quand : un bug dans le périmètre ne produit plus de question, et un budget épuisé produit un arrêt motivé (motif 7).

## Action 7 : les boundaries comme critère d'arrêt

Un changement est permis tant qu'il respecte le contrat du niveau au-dessus.

| Boundary touchée | Ce que fait le Boss |
| --- | --- |
| Design file : entre classes, ou entre une classe et un package | Il tranche seul, le note au registre et met à jour le design file |
| Story | Pareil, tant que les boundaries de l'épique tiennent |
| Épique, déclarée modifiable par cette épique | Il avance : c'est le travail prévu |
| Épique, non déclarée, qui casse | Il s'arrête (motif 5) |

Ce qu'il faut pour que la règle soit mécanique :

- **Une donnée.** Pour chaque boundary d'épique, un mode : lecture seule, ou modifiable par cette épique. Le Boss n'a besoin que de ce champ. Le format YAML complet et son rendu en diagramme sont un sujet séparé.
- **Un pont vers le code.** Chaque module ou package pointe vers des chemins du dépôt. `roadmap.yaml`, qui liste déjà les modules, est le candidat.
- **Un contrôle avant merge, sur le diff.** Les modules touchés sont comparés aux modules déclarés, et des tests de contrat couvrent les boundaries d'épique.

Ce contrôle ne repose pas sur le jugement du Boss. Un agent sous pression « répare » volontiers en modifiant l'autre côté du contrat **(raisonnement)**. Osmani classe d'ailleurs le travail qui touche des interfaces partagées parmi ce qu'on délègue avec des points de contrôle **(source)**.

Fini quand : un diff qui touche un module non déclaré fait échouer la porte de merge, sans que le Boss ait à en juger.

## Action 8 : vérification indépendante et rapport factuel

Celui qui a fait le travail ne décide pas seul qu'il est bon : un autre agent juge les pièces brutes.

### Le rapport factuel

Chaque agent écrit un rapport quasi YAML en fin de travail, stocké dans les logs de tes analytics.

- Déclaré par l'agent : fichiers modifiés, commandes lancées, tests passés, décisions prises.
- Mesuré par le harnais, jamais par l'agent : durées et compteurs, par des hooks qui horodatent le début et la fin. Un agent ne sait pas mesurer son temps, il l'invente **(raisonnement)**.
- Un hook `SubagentStop` peut refuser la fin d'un sous-agent tant que le rapport manque **(source : référence des hooks)**.

Exemple indicatif :

```yaml
agent: tdd-man
story: <id de la story>
statut: DONE
fichiers_modifies: [<chemins>]
commandes: [<commandes lancées>]
tests: {passes: <n>, echecs: <n>}
rulings: [<références au registre>]
# début, fin, durée : ajoutés par le harnais
```

### Ce que juge le relecteur

- Les pièces brutes : la story et ses critères d'acceptance, le diff, le résultat des tests.
- Pas le récit de l'auteur. Un rapport narratif ancre le relecteur ; le rapport factuel sert d'index, pas de preuve.
- Superpowers fait rendre deux verdicts à un relecteur neuf, pour chaque tâche : conformité à la spec et qualité du code **(source)**.

### Deux étages

| Étage | Ce qu'il contrôle | Modèle |
| --- | --- | --- |
| Contrôles mécaniques | Le rapport correspond au diff, les critères d'acceptance sont cochés, les boundaries sont respectées | Économique |
| Revue adversariale de l'épique, avant merge | Tout le diff de la branche, en contexte neuf | Le plus capable |

Superpowers fait le même choix : exécution sur un modèle intermédiaire, modèle le plus capable réservé à la revue finale de la branche **(source)**. Un autre fournisseur reste une option, sur les seuls points chers : porte de merge, boundary d'épique.

Niveau de preuve, de mémoire et non revérifié : le biais d'un modèle en faveur de ses propres productions est assez bien établi. Le gain d'un relecteur d'un autre fournisseur sur du code réel est plausible, pas mesuré à ma connaissance. Un contexte neuf supprime l'héritage des justifications de l'auteur, pas les angles morts communs.

Fini quand : aucune épique ne passe la porte de merge sur la seule parole de son auteur.

## Action 9 : déploiement, de la branche à develop

Le Boss ne fusionne pas lui-même : il demande la fusion automatique, et la forge l'exécute quand ses règles sont satisfaites.

### La séquence

Ton flux reste le même : 4 à 5 commits lisibles par feature, gardés dans develop, puis un seul commit par release dans main.

1. Pendant le travail, chaque correction est un commit fixup, rattaché au commit qu'il corrige. La trace des rejets Sonar ou CI reste visible pour tes analytics.
2. Avant la fusion, un rebase avec autosquash range tout en commits propres, un par story.
3. Contrôle déterministe : l'arbre après rangement est identique à l'arbre d'avant. Le diff entre les deux doit être vide.
4. Push forcé avec lease, sur la branche de feature seulement.
5. La CI et la revue finale tournent sur l'état rangé, pas sur celui d'avant.
6. Porte de merge : CI verte, critères d'acceptance validés par le relecteur, contrôle des boundaries, aucun ruling « touche l'extérieur ».
7. Le Boss demande l'auto-merge. La forge fusionne dans develop, et le Boss s'arrête là.

Un échec aux étapes 5 ou 6 renvoie à la boucle Fixman de l'action 6. La release vers main reste une décision humaine **(proposé, à confirmer)**.

Commandes des étapes 1 à 4, de mémoire, à vérifier selon ta version de Git :

```bash
git commit --fixup=<sha>
GIT_SEQUENCE_EDITOR=true git rebase -i --autosquash <base>
git diff --quiet <sha-avant-rangement> HEAD   # code de sortie 0 attendu
git push --force-with-lease origin <branche>
```

### Ce que le mode auto bloque par défaut

Deux opérations de la séquence butent sur le classifieur du mode auto, et une troisième passe alors qu'elle ne devrait pas **(source : doc des modes de permission)**.

| Opération | Mode auto, par défaut |
| --- | --- |
| Push forcé (étape 4) | Bloqué |
| Fusionner une PR qu'aucun humain n'a approuvée (étape 7) | Bloqué |
| Amender un commit déjà poussé | Bloqué |
| Pousser sur une branche du dépôt, develop et main compris | Autorisé |

- Le push forcé et l'auto-merge demandent donc une délégation écrite. La demande d'auto-merge est sans doute jugée comme une fusion **(à vérifier)**.
- Rien, dans le mode auto, n'empêche un push direct sur develop : la barrière doit être ailleurs.
- Après trois refus de suite, ou vingt dans la session, le mode auto se met en pause et redemande une approbation. En ATW, c'est un arrêt que ta liste ne prévoit pas.
- Une règle `ask` force une question même en mode auto : aucune sur le chemin ATW.
- En mode auto, le `permissionMode` déclaré par un sous-agent est ignoré.

### Les réglages à poser

| Besoin | Mécanisme | Où |
| --- | --- | --- |
| Autoriser le push forcé avec lease sur les branches du Boss, et la demande d'auto-merge | Règle `permissions.allow` étroite, résolue avant le classifieur. Ou exception en prose dans `autoMode.allow` | `autoMode` n'est lu que dans `~/.claude/settings.json`, les réglages managés ou `--settings`. Jamais dans les réglages du projet |
| Interdire le push direct sur develop et main | `permissions.deny`, plus un hook `PreToolUse` qui lit la commande entière : une règle par préfixe se contourne avec `git -C <dir> push` | Réglages et plugin |
| Garantir la CI avant fusion | Branche protégée et checks requis | Forge |
| Journaliser chaque refus du classifieur | Hook `PermissionDenied` | Plugin |

Ces quatre lignes viennent de la doc de configuration du mode auto et de la référence des hooks **(source)**. La barrière côté forge est la seule qui ne dépend pas de l'agent.

### Côté forge

| Point | GitHub | GitLab |
| --- | --- | --- |
| Ce que fait l'auto-merge | Fusionne quand les revues et les checks requis sont passés | Fusionne quand tous les contrôles requis passent, pipeline compris |
| À activer | Auto-merge dans les réglages du dépôt | « Pipelines must succeed » pour exiger la CI |
| Droit nécessaire | Écriture sur le dépôt | Rôle Developer au minimum |
| Offre | Dépôts privés : Pro, Team ou Enterprise. Free : dépôts publics seulement | Free, Premium, Ultimate |
| Piège | L'option n'existe que si la PR ne peut pas encore être fusionnée | Tout nouveau commit sur la merge request annule l'auto-merge |
| En ligne de commande | `gh pr merge --auto` **(à vérifier)** | Option de push `merge_request.merge_when_pipeline_succeeds` |

Sur GitLab, l'auto-merge se demande donc après le dernier push, et se redemande après chaque correction. Les contrôles étendus sont en disponibilité générale depuis la version 17.7 : vérifier celle du boulot **(sources : docs GitHub et GitLab)**.

Variante pour l'entreprise : exiger une approbation humaine dans la forge. Le Boss prépare tout, tu approuves d'un clic, la forge fusionne **(raisonnement)**.

### Ce qui manque

Le retour arrière après merge n'est pas conçu : comment annuler une épique déjà fusionnée dans develop.

Fini quand : une épique ATW arrive dans develop sans action de ta part, et un push direct sur develop est refusé par la forge.

## Action 10 : les modes sont des préréglages

Un seul harnais, piloté par quelques réglages ; ATW et PMF en sont deux préréglages nommés.

ATW règle l'autonomie, PMF règle la livraison :

| Réglage | Valeur normale | Changé par |
| --- | --- | --- |
| Qui répond aux RLOQ | Toi | ATW : le Boss |
| Droit de s'arrêter | Libre | ATW : liste d'arrêts seulement |
| Branche de travail | Branche de feature | PMF : branche courante, par exemple develop |
| Pull request et porte de merge | Oui | PMF : non, commits directs et épiques enchaînées |
| Rangement des commits | Oui | PMF : non |
| Revue | Complète | PMF : allégée |

- `boss atw` et `boss pmf` écrivent ces réglages dans le fichier d'état. Le Boss, les sous-agents et le hook d'arrêt lisent ce même fichier.
- Ajouter un mode revient à ajouter un préréglage, pas à réécrire des consignes.

Ce qui ne change dans aucun mode : les arrêts sur l'irréversible et la sécurité, les tests verts avant chaque commit, le registre de décisions.

Garde-fous propres à PMF, puisqu'aucune pull request ne rattrape rien **(proposés, non confirmés)** :

- Une étiquette Git posée avant chaque épique, pour revenir en arrière en une commande.
- PMF refusé sur une branche protégée ou partagée, ce qui le réserve aux spikes et aux démarrages d'idée.

Ce second garde-fou heurte ton usage de PMF sur develop, si develop devient protégée par l'action 9. C'est une question ouverte.

Fini quand : passer d'un mode à l'autre ne modifie que le fichier d'état.

## Action 11 et ordre de mise en œuvre

Commencer par mesurer, réécrire le texte ensuite, poser la mécanique en dernier.

### Action 11 : boucle d'amélioration et tests du harnais

- Chaque arrêt inutile devient une règle dans les consignes, ou un contrôle dans le code.
- Le harnais se teste comme du code : rejouer une épique passée après chaque changement du Boss, et compter les arrêts.
- Trois mesures à suivre : questions par épique, part hors liste d'arrêts, rulings annulés après coup.
- Les refus du classifieur, journalisés par le hook `PermissionDenied`, alimentent la même boucle.

### Ordre conseillé

Cet ordre est une proposition : nous ne l'avons pas discuté.

1. **Mesurer.** Récupérer les questions du Boss sur une épique récente et classer chacune : arrêt légitime, ou décision à trancher. C'est le point de départ, autour de 25 aujourd'hui.
2. **Réécrire le texte.** Liste d'arrêts, registre, RLOQ, mises à jour (actions 1, 2, 4, 5), puis la consigne ATW séparée et la transmission aux sous-agents (action 3).
3. **Essayer l'arrêt gardé.** Une session avec `/goal`, sans rien configurer, pour voir si le Boss va au bout.
4. **Poser la mécanique.** Fichier d'état et hook d'arrêt (action 3), budgets et escalade (action 6).
5. **Vérifier.** Rapport factuel et relecteur (action 8), contrôle des boundaries (action 7).
6. **Déployer.** Réglages de permission, protection de develop, auto-merge (action 9).
7. **Généraliser.** Préréglage PMF (action 10), et la boucle d'amélioration en continu.

Fini quand : le nombre de questions par épique ATW est tombé au niveau des seuls motifs d'arrêt.

## Questions ouvertes

Douze points restent à trancher ou à vérifier avant de livrer le harnais.

- [ ] Retrouver la trace des questions posées par le Boss sur une épique récente, pour les classer.
- [ ] Comment le Boss pose ses questions aujourd'hui : fin de tour, outil de question, ou fichier Markdown ?
- [ ] PMF implique-t-il l'autonomie d'ATW, ou peut-on faire du PMF en répondant soi-même ?
- [ ] PMF sur develop : compatible avec une develop protégée ?
- [ ] La release vers main reste-t-elle une décision humaine ?
- [ ] Bug hors périmètre : arrêt net, ou ticket Fixman et poursuite des autres stories ?
- [ ] Valeurs des budgets : tours de correction, relances du hook, temps.
- [ ] Où vit la correspondance entre modules et chemins du dépôt : `roadmap.yaml` ?
- [ ] Quel modèle pour la revue finale, et un autre fournisseur sur la porte de merge ?
- [ ] Retour arrière après merge : quelle procédure ?
- [ ] La demande d'auto-merge passe-t-elle le classifieur du mode auto, avec et sans règle `allow` ?
- [ ] Version de GitLab au boulot, offre GitHub à la maison, et réglage `allowManagedHooksOnly` en entreprise.

## Sources

Pages ouvertes le 28 novembre 2026 :

- Superpowers : [executing-plans](https://github.com/obra/superpowers/blob/main/skills/executing-plans/SKILL.md) et [subagent-driven-development](https://github.com/obra/superpowers/blob/main/skills/subagent-driven-development/SKILL.md), pour la liste d'arrêts, les rulings, les statuts, les tours de correction et le choix des modèles.
- Addy Osmani : [Loop Engineering](https://oreilly.com/radar/loop-engineering), [Practical Loop Engineering](https://addyosmani.com/blog/practical-loop-engineering/), [The Code Agent Orchestra](https://addyosmani.com/blog/code-agent-orchestra/), [Your AI coding agents need a manager](https://addyosmani.com/blog/coding-agents-manager/).
- Claude Code : [référence des hooks](https://code.claude.com/docs/en/hooks), [/goal](https://code.claude.com/docs/en/goal.md), [modes de permission](https://code.claude.com/docs/en/permission-modes), [configuration du mode auto](https://code.claude.com/docs/en/auto-mode-config).
- Forges : [auto-merge sur GitHub](https://docs.github.com/en/pull-requests/how-tos/merge-and-close-pull-requests/automatically-merging-a-pull-request), [auto-merge sur GitLab](https://docs.gitlab.com/user/project/merge_requests/auto_merge).

Non revérifié, cité de mémoire : la théorie de la décision et les références à Bezos, Nygard et Klein ; l'état de la recherche sur l'auto-évaluation des modèles ; les commandes Git ; `gh pr merge --auto`.

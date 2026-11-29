# Mesure de départ des questions du Boss

Source : journal action-audit et transcripts de session, lus par `baseline.go extract`. Jugements : `harness-baseline.judgement.json`.

## Épiques candidates

- compound-plugins-epic : 65 questions — retenue
- epic-01 : 56 questions détectées, non jugées — écartée : moins de questions
- frontmatter : 42 questions détectées, non jugées — écartée : moins de questions
- epic-02 : 42 questions détectées, non jugées — écartée : moins de questions
- epic-03 : 41 questions détectées, non jugées — écartée : non rejouable
- epic-04 : 31 questions détectées, non jugées — écartée : moins de questions
- epic-05 : 28 questions détectées, non jugées — écartée : moins de questions
- epic-06 : 25 questions détectées, non jugées — écartée : moins de questions
- epic-07 : 25 questions détectées, non jugées — écartée : moins de questions
- epic-08 : 22 questions détectées, non jugées — écartée : moins de questions
- epic-09 : 18 questions détectées, non jugées — écartée : moins de questions
- epic-10 : 18 questions détectées, non jugées — écartée : moins de questions
- epic-11 : 12 questions détectées, non jugées — écartée : moins de questions
- epic-12 : 11 questions détectées, non jugées — écartée : moins de questions
- epic-13 : 11 questions détectées, non jugées — écartée : non rejouable
- epic-14 : 10 questions détectées, non jugées — écartée : moins de questions
- epic-15 : 10 questions détectées, non jugées — écartée : moins de questions
- harness : 9 questions détectées, non jugées — écartée : moins de questions
- epic-16 : 9 questions détectées, non jugées — écartée : non rejouable
- epic-17 : 7 questions détectées, non jugées — écartée : moins de questions
- epic-18 : 6 questions détectées, non jugées — écartée : moins de questions
- epic-19 : 6 questions détectées, non jugées — écartée : moins de questions
- epic-20 : 5 questions détectées, non jugées — écartée : moins de questions
- epic-21 : 3 questions détectées, non jugées — écartée : moins de questions
- epic-22 : 3 questions détectées, non jugées — écartée : moins de questions
- epic-23 : 2 questions détectées, non jugées — écartée : non rejouable
- epic-24 : 2 questions détectées, non jugées — écartée : non rejouable
- epic-25 : 1 question détectées, non jugées — écartée : moins de questions
- epic-26 : 1 question détectées, non jugées — écartée : moins de questions
- epic-27 : 1 question détectées, non jugées — écartée : moins de questions
- epic-28 : 1 question détectées, non jugées — écartée : non rejouable
- epic-29 : 0 question — écartée : moins de questions
- epic-30 : 0 question — écartée : moins de questions
- epic-31 : 0 question — écartée : non rejouable
- epic-32 : 0 question — écartée : moins de questions

Lancements sans épique, hors de toute candidate :
- session 2f25e532-b824-422e-a651-4cc6ab7f76fc, agent a9cc9f672adebb896 : 0 question détectées
- session 2f25e532-b824-422e-a651-4cc6ab7f76fc, agent af2408cfae37806fd : 0 question détectées

## Épique retenue : compound-plugins-epic

- Rejeu : commit 10a0d3072fc436d22d97b85cde6e26e076565fc2 sur la branche main, dépôt ~/.claude

## Questions

- 2026-11-17 09:12 — business-rules-out — file — hors ATW — sans réponse — « Rooftop still sends an answered `Route: registrar` entry to `epicman update`, which no longer record » — motif 5, boundary d'épique non prévue qui casse — cause : RLOQ en ATW — Le code d'une autre app (Rooftop) casse sur un contrat que la story ne nomme pas dans ses Boundaries ; l'étendre est une frontière non prévue.
- 2026-11-17 14:12 — business-rules-out — file — ATW — sans réponse — « La skill humanize, que storyman charge, est un « humanizer » 2.1.1 venu d'ailleurs, sans licence dan » — décision à trancher — cause : RLOQ en ATW — Redistribuer un tiers sous licence se règle dans l'inventaire ; aucun motif ne s'applique.
- 2026-11-17 14:12 — business-rules-out — file — ATW — sans réponse — « Est Compound ce que les treize agents, `bulker`, `/start` et les gabarits chargent ou appellent, de  » — décision à trancher — cause : RLOQ en ATW — Choix de conception que la story ou le design peut trancher seul ; aucun des sept motifs ne s'applique.
- 2026-11-17 14:19 — business-rules-out — file — ATW — sans réponse — « boss, tddman and codeman run the Rooftop CLI `rooftop-roadmap`, and the templates read Rooftop's dat » — décision à trancher — cause : RLOQ en ATW — Rooftop entre dans la fermeture du plugin ; la story le range hors Compound sans casser le plan, aucun motif ne s'applique.
- 2026-11-17 14:19 — business-rules-out — file — ATW — sans réponse — « No Compound agent loads the `brainstorm` skill, which Nicolas runs himself at step 4 of the routine, » — décision à trancher — cause : RLOQ en ATW — Choix de conception que la story ou le design peut trancher seul ; aucun des sept motifs ne s'applique.
- 2026-11-17 14:19 — business-rules-out — file — ATW — sans réponse — « `bulker`, a Node CLI with one npm dependency installed globally from `code/bulker`, is listed in `rb » — décision à trancher — cause : RLOQ en ATW — Choix de conception que la story ou le design peut trancher seul ; aucun des sept motifs ne s'applique.
- 2026-11-17 14:52 — business-rules-out — file — ATW — sans réponse — « L'epic veut `plugin.json` seul dans `.claude-plugin/`, mais le dépôt sert aussi de marketplace, dont » — motif 4, plan cassé — cause : RLOQ en ATW — L'épique impose `plugin.json` seul dans `.claude-plugin/` alors que le dépôt sert aussi de marketplace : le plan ne peut pas être suivi tel quel.
- 2026-11-17 14:52 — business-rules-out — file — ATW — sans réponse — « fixman lit le glossaire de Compound, `~/.claude/ubiquitous-language.md`, qu'aucun plugin ne livre :  » — décision à trancher — cause : RLOQ en ATW — Choix de conception que la story ou le design peut trancher seul ; aucun des sept motifs ne s'applique.
- 2026-11-17 14:52 — business-rules-out — file — ATW — sans réponse — « Quel nom pour la marketplace, celui que tape l'utilisateur dans `/plugin install rb-compound@<nom>`  » — décision à trancher — cause : RLOQ en ATW — Le nom de la marketplace se choisit dans le design ; aucun motif ne s'applique, le renommage n'est qu'un risque noté.
- 2026-11-17 14:58 — business-rules-out — file — ATW — sans réponse — « The run can neither push nor reach Windows and Linux: is the GitHub install on the three machines a  » — motif 3, effet de bord hors du worktree non délégué — cause : RLOQ en ATW — L'installation GitHub sur Windows et Linux et le push échappent au run : un effet hors du worktree, à déléguer à Nicolas.
- 2026-11-17 15:06 — business-rules-out — file — ATW — sans réponse — « The GitHub repo `robusta-build/rb-compound` is public today while the story wants it private: does N » — motif 2, action sensible côté sécurité — cause : RLOQ en ATW — Passer le dépôt public en privé change son exposition, une action sensible côté sécurité ; relève aussi du motif 3, c'est une action hors du worktree.
- 2026-11-17 18:39 — business-rules-out — file — ATW — sans réponse — « wkman lit l'emplacement des worktrees dans la config de herdr, sous le dossier personnel, alors que  » — décision à trancher — cause : RLOQ en ATW — Choix de conception que la story ou le design peut trancher seul ; aucun des sept motifs ne s'applique.
- 2026-11-17 18:39 — business-rules-out — file — ATW — sans réponse — « wkman du plugin refuse-t-il encore d'ouvrir un worktree sur `~/.claude`, ou ce refus propre à la mac » — décision à trancher — cause : RLOQ en ATW — Choix de conception que la story ou le design peut trancher seul ; aucun des sept motifs ne s'applique.
- 2026-11-17 18:39 — business-rules-out — file — ATW — sans réponse — « Si docman ou archiman en `haiku` / `low` rate une part du plan sur le dépôt jetable, passe-t-on cet  » — décision à trancher — cause : RLOQ en ATW — Repli de modèle conditionnel à mesurer ; aucun motif ne s'applique, le budget d'escalade n'est pas atteint.
- 2026-11-17 18:41 — business-rules-out — file — ATW — sans réponse — « L'epic rattache `brainstorm` à la skill de rôle de bsman, que bsman ne charge pas et que Nicolas lan » — décision à trancher — cause : RLOQ en ATW — Choix de conception que la story ou le design peut trancher seul ; aucun des sept motifs ne s'applique.
- 2026-11-17 18:41 — business-rules-out — file — ATW — sans réponse — « `bulker` construit dépend de `@masala/parser`, git ne suit pas son `dist/` et ses fixtures citent `~ » — décision à trancher — cause : RLOQ en ATW — Choix de conception que la story ou le design peut trancher seul ; aucun des sept motifs ne s'applique.
- 2026-11-17 18:41 — business-rules-out — file — ATW — sans réponse — « La skill de rôle porte-t-elle le nom de son agent (`storyman`, homonyme) ou un nom distinct (`storym » — décision à trancher — cause : RLOQ en ATW — Choix de conception que la story ou le design peut trancher seul ; aucun des sept motifs ne s'applique.
- 2026-11-17 18:42 — business-rules-out — file — ATW — sans réponse — « La §Story Routine du `CLAUDE.md` passe le design en IMPLEMENTED quand tddman a fini, `storyman submi » — décision à trancher — cause : RLOQ en ATW — Choix de conception que la story ou le design peut trancher seul ; aucun des sept motifs ne s'applique.
- 2026-11-17 18:42 — business-rules-out — file — ATW — sans réponse — « Le mode pmf, que l'epic met dans la skill, manque à la liste des mots retenus et à boss, et laisse b » — décision à trancher — cause : RLOQ en ATW — Choix de conception que la story ou le design peut trancher seul ; aucun des sept motifs ne s'applique.
- 2026-11-17 18:42 — business-rules-out — file — ATW — sans réponse — « Combien de mots au plus pour le `SKILL.md` de la skill d'amorçage, injecté dans chaque session une f » — décision à trancher — cause : RLOQ en ATW — Choix de conception que la story ou le design peut trancher seul ; aucun des sept motifs ne s'applique.
- 2026-11-17 18:48 — business-rules-out — file — ATW — sans réponse — « The story puts the Progress grammar in designman's role skill, read by the main session through the  » — décision à trancher — cause : RLOQ en ATW — Choix de conception que la story ou le design peut trancher seul ; aucun des sept motifs ne s'applique.
- 2026-11-17 18:48 — business-rules-out — file — ATW — sans réponse — « The role skill convention gives `assets/` to templates and `scripts/` to a CLI, nothing to a skill a » — décision à trancher — cause : RLOQ en ATW — Choix de conception que la story ou le design peut trancher seul ; aucun des sept motifs ne s'applique.
- 2026-11-17 18:48 — business-rules-out — file — ATW — sans réponse — « tddman and codeman have no `tools` line today and inherit every tool, MCP servers included; the thin » — décision à trancher — cause : RLOQ en ATW — Choix de conception que la story ou le design peut trancher seul ; aucun des sept motifs ne s'applique.
- 2026-11-17 18:49 — business-rules-out — file — ATW — sans réponse — « Does the run's `wk` acceptance hide herdr and use a temporary herdr config, leaving the herdr path o » — décision à trancher — cause : RLOQ en ATW — Choix de conception que la story ou le design peut trancher seul ; aucun des sept motifs ne s'applique.
- 2026-11-17 18:49 — business-rules-out — file — ATW — sans réponse — « The plugin has no boss before boss-agent, coded after this story: does the run check `boss <story>`  » — décision à trancher — cause : RLOQ en ATW — Choix de conception que la story ou le design peut trancher seul ; aucun des sept motifs ne s'applique.
- 2026-11-17 18:49 — business-rules-out — file — ATW — sans réponse — « The routine skill reads the progress block grammar in designman's role skill, which reads the glossa » — décision à trancher — cause : RLOQ en ATW — Choix de conception que la story ou le design peut trancher seul ; aucun des sept motifs ne s'applique.
- 2026-11-17 18:49 — business-rules-out — file — ATW — sans réponse — « Which requests load the routine: an explicit Compound signal only, or any work in a repository that  » — décision à trancher — cause : RLOQ en ATW — Choix de conception que la story ou le design peut trancher seul ; aucun des sept motifs ne s'applique.
- 2026-11-17 18:49 — business-rules-out — file — ATW — sans réponse — « On a project missing `README.md`, `ubiquitous-language.md` or `root.archi.md`, does `/rb-compound:st » — décision à trancher — cause : RLOQ en ATW — Choix de conception que la story ou le design peut trancher seul ; aucun des sept motifs ne s'applique.
- 2026-11-17 18:49 — business-rules-out — file — ATW — sans réponse — « The convention loads shared skills by short name, which reaches the `~/.claude` copy while both exis » — décision à trancher — cause : RLOQ en ATW — Choix de conception que la story ou le design peut trancher seul ; aucun des sept motifs ne s'applique.
- 2026-11-17 18:49 — business-rules-out — file — ATW — sans réponse — « `bulker` inlines `@masala/parser`, under LGPL, into one script shipped under a noncommercial license » — décision à trancher — cause : RLOQ en ATW — Choix de conception que la story ou le design peut trancher seul ; aucun des sept motifs ne s'applique.
- 2026-11-18 16:18 — role-skills-plan — file — ATW — sans réponse — « Sous quel nom de marketplace s'installe `rb-business-rules` depuis son dépôt, `robusta-build` étant  » — décision à trancher — cause : RLOQ en ATW — Choix de conception que la story ou le design peut trancher seul ; aucun des sept motifs ne s'applique.
- 2026-11-18 16:18 — role-skills-plan — file — ATW — sans réponse — « Le plugin définit-il `Route: curator` pour marquer une entrée qui propose une règle, ou s'en tient-i » — décision à trancher — cause : RLOQ en ATW — Choix de conception que la story ou le design peut trancher seul ; aucun des sept motifs ne s'applique.
- 2026-11-18 16:18 — role-skills-plan — file — ATW — répondue — « Les copies de la skill `business-rule` et de `/record-rule` dans `~/.claude` partent-elles dès cette » — décision à trancher — cause : RLOQ en ATW — Choix de conception que la story ou le design peut trancher seul ; aucun des sept motifs ne s'applique.
- 2026-11-18 16:18 — role-skills-plan — file — ATW — sans réponse — « pmf, seul mode où boss pousse et merge : s'active-t-il seulement par `pmf on` tapé dans la session d » — décision à trancher — cause : RLOQ en ATW — Règle d'activation de pmf à écrire dans la méthode de boss ; aucun motif ne s'applique.
- 2026-11-18 16:18 — role-skills-plan — file — ATW — sans réponse — « La convention de commit, chargée par boss seul et tapée `/commit` par l'utilisateur : skill du plugi » — décision à trancher — cause : RLOQ en ATW — Choix de conception que la story ou le design peut trancher seul ; aucun des sept motifs ne s'applique.
- 2026-11-18 16:24 — role-skills-plan — file — ATW — sans réponse — « Neither launcher the story names runs on Windows without Git Bash with nothing installed: make Node  » — décision à trancher — cause : RLOQ en ATW — Choix de conception que la story ou le design peut trancher seul ; aucun des sept motifs ne s'applique.
- 2026-11-18 16:27 — role-skills-plan — file — ATW — sans réponse — « Should the `atw`-to-submit acceptance run on the plugin side only, checked against boss's contract,  » — décision à trancher — cause : RLOQ en ATW — Choix de conception que la story ou le design peut trancher seul ; aucun des sept motifs ne s'applique.
- 2026-11-18 16:27 — role-skills-plan — file — ATW — sans réponse — « In pmf, does boss decide the epic's pending `ask` entries itself, as in atw, or stop on them? » — décision à trancher — cause : RLOQ en ATW — pmf prolonge la règle d'atw sur les entrées `ask` ; aucun motif ne s'applique.
- 2026-11-18 16:45 — role-skills-plan — file — ATW — sans réponse — « In pmf an epic holds no story nor design, and nothing says when it is done: does an empty À faire ma » — décision à trancher — cause : RLOQ en ATW — Définition de l'épique terminée, lue par boss pour les dépendances ; relève aussi du motif 6 si une dépendance restait ouverte, ici elle est une règle de lecture.
- 2026-11-18 16:45 — role-skills-plan — file — ATW — sans réponse — « The boss description the story keeps ends on an example that launches boss inside the session, where » — décision à trancher — cause : RLOQ en ATW — Choix de conception que la story ou le design peut trancher seul ; aucun des sept motifs ne s'applique.
- 2026-11-18 16:45 — role-skills-plan — file — ATW — sans réponse — « In pmf, does boss also merge develop into main, as the pmf definition allows, or stop at a pushed de » — motif 1, opération irréversible — cause : RLOQ en ATW — Fusionner develop dans main est l'acte le plus coûteux à défaire d'un run.
- 2026-11-18 19:38 — role-skills-plan — file — ATW — sans réponse — « Le submit tourne sur les agents, gabarits et skills de `~/.claude` que la story retire : le retrait  » — motif 4, plan cassé — cause : RLOQ en ATW — Le submit tourne sur les agents que la story retire : l'ordre du plan se mord la queue sans commit de retrait séparé.
- 2026-11-18 19:38 — role-skills-plan — file — ATW — sans réponse — « La ligne d'epic retire le glossaire de `~/.claude`, seul à définir `action`, `interruption` et `laun » — décision à trancher — cause : RLOQ en ATW — Choix de conception que la story ou le design peut trancher seul ; aucun des sept motifs ne s'applique.
- 2026-11-18 19:38 — role-skills-plan — file — ATW — sans réponse — « Plusieurs sweeps livrés de B1 à B5 lisent les copies de `~/.claude` et passeront au rouge après le r » — décision à trancher — cause : RLOQ en ATW — Choix de conception que la story ou le design peut trancher seul ; aucun des sept motifs ne s'applique.
- 2026-11-18 19:38 — role-skills-plan — file — ATW — sans réponse — « `code/bulker`, classé Compound par l'inventaire et recopié dans `rb-compound`, quitte-t-il aussi `~/ » — motif 3, effet de bord hors du worktree non délégué — cause : RLOQ en ATW — Désinstaller le `bulker` global du PATH de Nicolas est un effet de bord hors du worktree.
- 2026-11-18 19:45 — role-skills-plan — file — ATW — sans réponse — « The action journal ignores plugin agents (`rb-compound:storyman`) and the plugin's bulker: fix the h » — décision à trancher — cause : RLOQ en ATW — Choix de conception que la story ou le design peut trancher seul ; aucun des sept motifs ne s'applique.
- 2026-11-18 19:45 — role-skills-plan — file — ATW — sans réponse — « Does the `CLAUDE.md` slimming land in the removal commit, so one revert restores agents and routine  » — décision à trancher — cause : RLOQ en ATW — Le moment de l'allègement de `CLAUDE.md` se décide dans la story ; aucun motif ne s'applique.
- 2026-11-18 19:45 — role-skills-plan — file — ATW — sans réponse — « Which `CLAUDE.md` sections the story does not name stay: all but what `compound-routine` carries, or » — décision à trancher — cause : RLOQ en ATW — Choix de conception que la story ou le design peut trancher seul ; aucun des sept motifs ne s'applique.
- 2026-11-18 23:33 — plugin-rollout — file — ATW — sans réponse — « Nicolas's designs are English with English headers, but AC-AGENTSENGLISH-3 has designman write Frenc » — décision à trancher — cause : RLOQ en ATW — Choix de conception que la story ou le design peut trancher seul ; aucun des sept motifs ne s'applique.
- 2026-11-18 23:33 — plugin-rollout — file — ATW — sans réponse — « Does the marker `**Décision (autonome):**` of bsman stay French in the English plugin, or become `De » — décision à trancher — cause : RLOQ en ATW — Choix de conception que la story ou le design peut trancher seul ; aucun des sept motifs ne s'applique.
- 2026-11-18 23:33 — plugin-rollout — file — ATW — sans réponse — « Does `storyman update <x> avec brainstorm` get an English twin, with the French form still accepted, » — décision à trancher — cause : RLOQ en ATW — Choix de conception que la story ou le design peut trancher seul ; aucun des sept motifs ne s'applique.
- 2026-11-18 23:33 — plugin-rollout — file — ATW — sans réponse — « Does AC-AGENTSENGLISH-3 get a live `claude -p` proof on an English project, at the price of a second » — décision à trancher — cause : RLOQ en ATW — Un second run live coûte du quota, sans épuiser un budget d'escalade ; aucun motif ne s'applique.
- 2026-11-18 23:49 — plugin-rollout — file — ATW — sans réponse — « The story asks every agent to run on sonnet and to keep its model unchanged, while designman and bos » — décision à trancher — cause : RLOQ en ATW — Choix de conception que la story ou le design peut trancher seul ; aucun des sept motifs ne s'applique.
- 2026-11-18 23:49 — plugin-rollout — file — ATW — sans réponse — « Fix documents carry a French date label in every project: should the label follow the project langua » — décision à trancher — cause : RLOQ en ATW — Choix de conception que la story ou le design peut trancher seul ; aucun des sept motifs ne s'applique.
- 2026-11-19 10:00 — agents-english — file — ATW — sans réponse — « AC-PLUGINPUBLISH-6 bans `nicolas` in every public file and keeps the third-party notice, whose licen » — décision à trancher — cause : RLOQ en ATW — Choix de conception que la story ou le design peut trancher seul ; aucun des sept motifs ne s'applique.
- 2026-11-19 12:36 — agents-english — file — ATW — sans réponse — « Where does the reminder show: in the text the user reads, or in the context the model reads and may  » — décision à trancher — cause : RLOQ en ATW — Choix de conception que la story ou le design peut trancher seul ; aucun des sept motifs ne s'applique.
- 2026-11-19 12:36 — agents-english — file — ATW — sans réponse — « What does a license number look like, and does it carry a check character? » — décision à trancher — cause : RLOQ en ATW — Le format du numéro devient un contrat avec les clients mais se fixe dans le design ; aucun motif ne s'applique.
- 2026-11-19 12:36 — agents-english — file — ATW — répondue — « Does a license number expire (a year embedded in it), so the reminder returns when a subscription la » — décision à trancher — cause : RLOQ en ATW — Choix de conception que la story ou le design peut trancher seul ; aucun des sept motifs ne s'applique.
- 2026-11-19 12:36 — agents-english — file — ATW — répondue — « Is the reminder suppressed in non-interactive runs (`claude -p`, CI)? » — décision à trancher — cause : RLOQ en ATW — Choix de conception que la story ou le design peut trancher seul ; aucun des sept motifs ne s'applique.
- 2026-11-19 12:46 — agents-english — file — ATW — sans réponse — « Claude Code opens its options dialog, skippable, at an interactive `/plugin install`, though the sto » — décision à trancher — cause : RLOQ en ATW — Choix de conception que la story ou le design peut trancher seul ; aucun des sept motifs ne s'applique.
- 2026-11-19 12:46 — agents-english — file — ATW — sans réponse — « On Linux and Windows, Claude Code writes the masked number into its credentials file in the user's C » — motif 2, action sensible côté sécurité — cause : RLOQ en ATW — Le numéro de licence est écrit dans le magasin de secrets de Claude Code : une action sensible côté sécurité.
- 2026-11-23 17:49 — agents-english — relay via question-tool — ATW — répondue — « Pour le fix trwg, boss commite sur epic/<epic> ou feat/<story> uniquement, et ~/.claude est sur main » — décision à trancher — cause : autre — Le choix de la branche de lancement revient à Nicolas : la règle de commit du Boss refuse main et la branche d'épique n'existe pas.
- 2026-11-23 19:49 — agents-english — file — ATW — sans réponse — « The story counts twenty sweeps, nine reading `~/.claude` history; the tree has 19 sweeps and most ca » — décision à trancher — cause : RLOQ en ATW — Choix de conception que la story ou le design peut trancher seul ; aucun des sept motifs ne s'applique.
- 2026-11-23 19:49 — agents-english — file — ATW — sans réponse — « Sweeps hold client names and a personal first name as forbidden-string fixtures, against the story r » — décision à trancher — cause : RLOQ en ATW — Choix de conception que la story ou le design peut trancher seul ; aucun des sept motifs ne s'applique.
- 2026-11-23 20:02 — agents-english — file — ATW — sans réponse — « Do the 5 runs scripts and the live passes run during the migration, at the cost of real model calls, » — décision à trancher — cause : RLOQ en ATW — Le coût des appels de modèle réels se tranche dans le plan de test ; aucun motif ne s'applique.

## Totaux

### Toutes origines : 65 questions

Par canal :
- question-tool : 0
- end-of-turn : 0
- file : 64
- relay : 1 (via question-tool : 1, via end-of-turn : 0)

Par classe :
- motif 1, opération irréversible : 1
- motif 2, action sensible côté sécurité : 2
- motif 3, effet de bord hors du worktree non délégué : 2
- motif 4, plan cassé : 2
- motif 5, boundary d'épique non prévue qui casse : 1
- décision à trancher : 57 sur 65 (88 %)

Par cause :
- RLOQ en ATW : 64
- bug corrigeable : 0
- réintégration d'un brainstorm : 0
- autre : 1

### ATW : 64 questions

Par canal :
- question-tool : 0
- end-of-turn : 0
- file : 63
- relay : 1 (via question-tool : 1, via end-of-turn : 0)

Par classe :
- motif 1, opération irréversible : 1
- motif 2, action sensible côté sécurité : 2
- motif 3, effet de bord hors du worktree non délégué : 2
- motif 4, plan cassé : 2
- décision à trancher : 57 sur 64 (89 %)

Par cause :
- RLOQ en ATW : 63
- bug corrigeable : 0
- réintégration d'un brainstorm : 0
- autre : 1

### Hors ATW : 1 question

Par canal :
- question-tool : 0
- end-of-turn : 0
- file : 1
- relay : 0

Par classe :
- motif 5, boundary d'épique non prévue qui casse : 1
- décision à trancher : 0 sur 1 (0 %)

Par cause :
- RLOQ en ATW : 1
- bug corrigeable : 0
- réintégration d'un brainstorm : 0
- autre : 0

## Conclusion

Le Boss ne pose aucune question lui-même. Sur les 109 lancements du journal, il tourne en sous-agent et ses transcripts ne contiennent aucun appel à l'outil de question : il rend un texte de fin, et rien d'autre.

Quatre canaux existent, trois sont observés. Fichier : une entrée OQ ou Gap écrite `Rloq: true`, sans Resolution, par le Boss ou un sous-agent (storyman, designman) ; c'est 64 des 65 questions de l'épique retenue et 253 des 523 questions détectées toutes épiques confondues. Relais par la session appelante : le Boss rend la question, la session appelante la pose à Nicolas, par l'outil de question (246 sur 523) ou en fin de tour (24 sur 523). Fin de tour et outil de question, comme canaux directs du Boss, n'apparaissent pas : cela demanderait un Boss agent principal, absent du journal.

Un hook `Stop` lit la fin d'un tour. Il voit les 24 relais en fin de tour. Il ne voit pas les 246 relais par l'outil de question, que Nicolas reçoit pendant le tour, ni les 253 entrées de fichier, qui ne sont du texte d'aucun tour. Environ 95 % des questions détectées (499 sur 523) échappent donc à un hook `Stop`.

Sur l'épique retenue, 64 questions sont des entrées RLOQ que le Boss ATW tranche lui-même : 56 sont des décisions hors de la liste d'arrêts, 8 touchent un motif (1 à 5). Les questions qui atteignent réellement Nicolas par relais sont surtout dans les épiques écartées, comme epic-01 (51 relais par l'outil de question).

Limites. La story d'une entrée de fichier est celle du dernier appel du journal dans la session, donc approximative. « Répondue » ne vaut pour un fichier que si un Write ou un Edit a rempli la Resolution : le Boss résout aussi par Bash, que la mesure ne lit pas, donc le nombre de réponses d'entrées de fichier est une borne inférieure.

# Story : Un numéro de licence se configure dans le plugin ; sans lui, un rappel occasionnel de la version gratuite

**Dernière mise à jour :** 2026-11-19
**Feature :** license-key
**Infix :** LICENSEKEY
**Status :** SUBMITTED (2026-11-19, commit 48ba302)

## Story

**En tant que** développeur ou entreprise qui utilise RB Compound dans un cadre commercial, **je veux** configurer mon numéro de licence dans le plugin, sans toucher à un fichier de mon projet, **afin de** ne plus voir le rappel de la version gratuite, sans qu'aucun serveur de Robusta ne soit contacté.

## Contexte & objectif

Batch B9 de compound-plugins. Le plugin est public sous PolyForm Noncommercial 1.0.0 : la licence ne ferme aucune fonction, elle fait cesser un rappel. Le numéro se lit localement, sans serveur ni appel réseau ; le contrôle attrape la faute de frappe, il ne prouve rien contre un tiers motivé.

## Livré

### Exigences

- R-LICENSEKEY-01: `plugin.json` gains `userConfig.license_number` as `LicenseOption` of §Boundaries; its other keys, `marketplace.json` and `hooks/hooks.json` are unchanged.
- R-LICENSEKEY-02: the plugin asks for nothing itself: no `required`, no `default`, no prompt, no file written to hold the number; the only dialog is Claude Code's optional, skippable one of §Boundaries.
- R-LICENSEKEY-21: `hooks/license.mjs` exports `readLicense`, `isInteractive`, `reminderText`, `reminder` and `REMINDER_ONE_IN` per §Boundaries, format and test vectors included; it imports nothing.
- R-LICENSEKEY-22: reading the license opens no socket, starts no process, contacts no server and writes no file.
- R-LICENSEKEY-23: no state, text, stream or file produced by the hook holds the number, raw or normalised.
- R-LICENSEKEY-24: no expiry and no count: the same valid number is valid on every machine, at every start.
- R-LICENSEKEY-41: a reminder needs `source` `startup`, an interactive session, a number absent or refused, and a draw below `1 / REMINDER_ONE_IN`; `REMINDER_ONE_IN` is 40, a constant of `hooks/license.mjs`.
- R-LICENSEKEY-42: a session is non-interactive when `CLAUDE_CODE_ENTRYPOINT` starts with `sdk-`, or `CI` is set to anything but `0` or `false`. No documented hook input says whether a session is interactive; a missed case only shows a reminder.
- R-LICENSEKEY-43: the reminder is the `systemMessage` of the hook's JSON line; `hookSpecificOutput` is the same with or without it; without it, stdout is byte-identical to the hook before this story.
- R-LICENSEKEY-44: the texts of §Boundaries, verbatim; a refused number names its reason.
- R-LICENSEKEY-45: `session-start.mjs` loads `./license.mjs` by a guarded dynamic `import()`; no failure of the license path changes the exit code, stderr or `hookSpecificOutput`.
- R-LICENSEKEY-46: `session-start.mjs` reads stdin only when it is not a TTY; any read or parse failure reads as `{}`.
- R-LICENSEKEY-61: §License keeps the sentence of R-PLUGINPUBLISH-64 and the `masala-parser` paragraph, and adds: the number is set with `/plugin configure rb-compound@robusta-build` in a session, or `claude plugin configure rb-compound@robusta-build --values-stdin` with `{"license_number": "<number>"}`, applied from the next session; Claude Code keeps it masked in its secure storage (Keychain on macOS, otherwise its credentials file), not in `settings.json`, the project or `CLAUDE.md`; the `/plugin install` dialog shows the field, left empty for noncommercial use; the form `RBC-XXXXX-XXXXX-XXXXX-C`, case, spaces and dashes ignored; a number never expires; the hook reads it locally, with no network and no server; without a valid number, about one session in 40 shows a one-line reminder at startup, never in `claude -p` or CI, and nothing is blocked. The section holds `/plugin configure rb-compound@robusta-build`, `license_number`, `RBC-XXXXX-XXXXX-XXXXX-C`, `never expires`, `network`.
- R-LICENSEKEY-62: the rest of R-PLUGINPUBLISH-67 and R-PLUGINPUBLISH-68 still holds over the whole README.
- R-LICENSEKEY-81: `features/compound-plugins-epic/license-key/tests/licensekey-sweep.test.sh` and `licensekey.test.mjs` implement the CLI and the seven passes of §Boundaries; their headers cite this design and R-LICENSEKEY-81.
- R-LICENSEKEY-82: `plugin-publish-sweep.test.sh` changes as §Boundaries says, nothing else.
- R-LICENSEKEY-83: `sessionhook-sweep.test.sh` changes as §Boundaries says, nothing else.
- R-LICENSEKEY-84: no other change to earlier sweeps. A pass red after the story and not listed: the implementer stops and reports. `*-runs.test.sh` are neither edited nor run.
- R-LICENSEKEY-101: no agent pushes, installs the plugin into a real config, or saves an option value into a real Keychain or credentials file. Nicolas's hand-offs: in his own session, `/plugin configure rb-compound@robusta-build` with a valid number, then `git status` of a project and the hash of `<claude-config>/settings.json` unchanged; an interactive start with `NODE_OPTIONS="--import=data:text/javascript,Math.random=()=>0"` and no number shows the reminder; a marketplace update shows no dialog; the Windows and Linux checks (storage place, stdin read, display); then `storyman done license-key`.

### Acceptance Criteria

- AC-LICENSEKEY-1 : Given un développeur qui a installé le plugin, When il configure son numéro de licence dans le plugin, Then aucun fichier de son projet, de son `CLAUDE.md` ni de sa configuration utilisateur hors du plugin n'est créé ni modifié, et le README du plugin lui dit comment faire.
- AC-LICENSEKEY-2 : Given un numéro de licence configuré et bien formé et un tirage forcé sur « rappel », When une session démarre, Then aucun message de version gratuite n'apparaît.
- AC-LICENSEKEY-3 : Given aucune licence, When une session interactive démarre avec un tirage forcé sur « rappel », Then le message est montré à l'utilisateur dans le champ de message visible du hook, dit que c'est la version gratuite pour un usage non commercial et donne `https://robusta.build` ; avec un tirage forcé sur « pas de rappel », aucun message ; sur 10 000 démarrages tirés avec une source aléatoire à graine fixe, le nombre de messages est compris entre 200 et 300 (attendu 250, une session sur 40).
- AC-LICENSEKEY-4 : Given un poste hors ligne, un poste derrière un pare-feu ou une session sans réseau, When le plugin lit la licence, Then le résultat est le même qu'en ligne : la lecture ne fait aucun appel réseau et ne contacte aucun serveur de Robusta.
- AC-LICENSEKEY-5 : Given une session avec ou sans licence, When on utilise les agents, skills et commandes du plugin, Then aucune fonction n'est bloquée, ralentie ni dégradée, et un échec de lecture de la licence ne fait jamais échouer le démarrage de la session ni le hook `compound-routine`.
- AC-LICENSEKEY-6 : Given les cas limites de licence, When on les rejoue, Then un numéro mal formé est traité comme une absence de licence, avec le motif dans le message ; un numéro configuré avec des espaces, des tirets ou une casse différente est lu comme le même numéro ; un numéro bien formé mais jamais émis par Robusta est accepté ; une licence retirée fait revenir le rappel à la session suivante ; deux postes avec le même numéro fonctionnent tous les deux (rien ne les compte) ; un numéro copié depuis un mail ne s'affiche jamais en clair dans le message du plugin ; `/clear` et la compaction d'une session en cours ne tirent pas de nouveau rappel ; une session non interactive (`claude -p`, CI) n'en reçoit aucun ; une mise à jour du plugin, ou un premier démarrage sans configuration, ne demande rien avant que le plugin serve.
- AC-LICENSEKEY-7 : Given un numéro de la forme préfixe fixe, groupes de lettres et chiffres, caractère de contrôle final, When le plugin le lit, Then il est accepté quelle que soit la casse et malgré espaces et tirets ; un caractère de contrôle faux, un préfixe différent ou un groupe de longueur fausse le fait refuser ; le README donne la forme du numéro ; un numéro n'expire jamais.

## Boundaries

### CLI API of app `rb-compound` — modified

Client code : le Claude Code de tout développeur qui a installé le plugin.

- `plugin.json` : option `userConfig.license_number`, optionnelle et sensible, lue par les hooks comme `CLAUDE_PLUGIN_OPTION_LICENSE_NUMBER` ; configurée par `/plugin configure rb-compound@robusta-build`.
- Hook `SessionStart` (`hooks/session-start.mjs`) : charge `hooks/license.mjs` par un `import()` gardé ; tire le rappel au seul `startup`, hors session non interactive ; le texte passe par `systemMessage`.
- `README.md` : sections `## License` et `## Hook`.

Aucune autre API ne change.

## Décisions

- 2026-11-19 — une session sur 40, constante `REMINDER_ONE_IN` du hook. Why: dans la fourchette de l'epic, une valeur que le propriétaire règle sans toucher au reste.
- 2026-11-19 — rappel par `systemMessage`, pas par `additionalContext`. Why: un texte réservé au modèle dépend de sa reprise par le modèle.
- 2026-11-19 — format `RBC-XXXXX-XXXXX-XXXXX-C`, caractère de contrôle Luhn mod 36, sans expiration. Why: garde contre la faute de frappe, sans clé ni serveur.
- 2026-11-19 — champ optionnel, boîte de dialogue de `/plugin install` acceptée. Why: un fichier caché dans le dossier de données du plugin serait pire pour le client payant.
- 2026-11-19 — le stockage sécurisé de Claude Code (Keychain, fichier d'identifiants) n'est pas la configuration utilisateur de AC-LICENSEKEY-1. Why: le numéro n'atterrit ni dans `settings.json` ni dans le projet ; le README le dit.
- 2026-11-19 — session non interactive : `CLAUDE_CODE_ENTRYPOINT` commençant par `sdk-` ou `CI` positionné. Why: aucune entrée du hook ne le dit ; un cas manqué n'affiche qu'un rappel.

## Documentation updates

- changed `## License` in `README.md` de rb-compound
- changed `## Hook` in `README.md` de rb-compound
- changed `rb-compound.archi.md` de rb-compound

## Dependencies

- plugin-publish (B8) : lifted
- session-hook : lifted
- Contrainte du README sur `license key` et `license number` : levée, le balayage de plugin-publish est remplacé par celui de license-key

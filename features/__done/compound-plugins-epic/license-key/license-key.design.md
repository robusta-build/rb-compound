---
lastUpdate: '2026-11-19'
feature: license-key
infix: LICENSEKEY
status: IMPLEMENTED
statusDate: '2026-11-19'
commit: '48ba302'
sources: '[story](license-key.story.md), [brainstorm](license-key.brainstorm.md), [epic](../compound-plugins.epic.md) (B9, OQ-COMPOUNDPLUGIN-19)'
---
# Design: license number in the plugin configuration, occasional free-version reminder from the SessionStart hook

Archive note (FIX-FRONTMATTER-2): the scripts `hooks/session-start.mjs` and `hooks/license.mjs` cited below were deleted when the hook was ported to Go, `go/bin/rb-compound hook` (story `frontmatter-hook`). Their behavior now lives in `go/internal/hook/`; the text below describes the original Node design.


## Goal

`plugin.json` declares one optional, sensitive `userConfig` option, `license_number`, which Claude Code stores and hands to hooks as `CLAUDE_PLUGIN_OPTION_LICENSE_NUMBER`. The `SessionStart` hook keeps injecting `compound-routine` and, at `startup` only, in an interactive session, without a valid number, draws one session in 40 and shows the free-version reminder through `systemMessage`. The license code lives in a new file `hooks/license.mjs`, loaded so that no failure of it reaches the routine path. Why: [story](license-key.story.md).

## Boundaries

```
  Arrow = uses, from client code to the API it uses.

  Claude Code of any developer          Nicolas, boss, the implementer
       │                                           │
       │ CLI: userConfig, SessionStart             │ CLI
       ↓                                           ↓
  app `rb-compound`  ←──── library, CLI ──── sweep `licensekey-sweep`
  [modified]                                       │  [new]
       ↑                                           │ CLI
       │                                           ↓
       ├──────────── CLI ─────────────────── sweep `plugin-publish-sweep`
       │                                           │  [modified]
       │                                           │ CLI, chained sweeps
       │                                           ↓
       └──────────── CLI ─────────────────── sweep `sessionhook-sweep`
                                                      [modified]
```

### CLI API of app `rb-compound` — modified

Client code: the Claude Code of any developer.

`.claude-plugin/plugin.json` gains one key, `userConfig`, holding one option:

```ts
type LicenseOption = {
  type: "string";
  title: "License number";
  description: "Commercial license number, RBC-XXXXX-XXXXX-XXXXX-C. Leave empty for noncommercial use.";
  sensitive: true;
  // no `required`, no `default`, no `options`
};
// userConfig: { license_number: LicenseOption }
```

Invocations, as the README gives them:

```
/plugin configure rb-compound@robusta-build                         # in a session: the dialog, masked input
claude plugin configure rb-compound@robusta-build --values-stdin < license.json   # {"license_number": "<number>"}
claude plugin configure rb-compound@robusta-build                   # lists the option, set or not set, never its value
```

- Storage, by Claude Code: macOS Keychain, else its credentials file; never `settings.json` (`pluginConfigs` holds non-sensitive options only), never the project, never `CLAUDE.md`. Sensitive options have no `/config` row. The credentials file is Claude Code's secret store, the one holding the sign-in, not the user's configuration in the sense of AC-LICENSEKEY-1; the README names it.
- Prompting, by Claude Code: the dialog opens for an unset option at an interactive `/plugin install`, from the Discover tab, and when the plugin is enabled from the Installed tab; never with `--plugin-dir`, `claude plugin install`, a marketplace update or a session start. `claude plugin install` prints `1 userConfig options not yet set — run /plugin configure …`, without `required`. This dialog is accepted: the field is optional, an empty value passes, and its description says to leave it empty for noncommercial use.
- A value saved during a session applies at the next session (`Configuration saved. Restart Claude Code to apply it.`).
- Invariants: `hooks/hooks.json` and `marketplace.json` unchanged; no `version` key; the other keys of `plugin.json` unchanged.

### CLI API of package `hooks` — modified

Client code: Claude Code, on `SessionStart`.

```
SessionStart, matcher startup|clear|compact, timeout 10 s          (hooks.json unchanged)
node ${CLAUDE_PLUGIN_ROOT}/hooks/session-start.mjs
```

- Stdin (new): the `SessionStart` input; only `source` is used. Read only when stdin is not a TTY; unreadable or not a JSON object reads as `{}`, hence no draw.
- Environment (new): `CLAUDE_PLUGIN_OPTION_LICENSE_NUMBER` (absent when the option is unset), `CLAUDE_CODE_ENTRYPOINT`, `CI`. Read, never set.
- Stdout, exit 0, no reminder: byte-identical to today, `{"hookSpecificOutput":{"hookEventName":"SessionStart","additionalContext":"<header>\n<body>"}}`.
- Stdout, exit 0, reminder: one JSON line `{"systemMessage":"<text>","hookSpecificOutput":{…}}`, `hookSpecificOutput` identical to the line without reminder.
- Exit 1: the three routine failures of today, unchanged, stdout empty: Claude Code reads no JSON then, so that start shows no reminder. The license path never changes the exit code and writes nothing to stderr.
- `session-start.mjs` loads `./license.mjs` by dynamic `import()` inside a guard, after the routine context is built. Missing file, import error, missing export, throw: no reminder, the rest unchanged.
- The number never leaves the process: not in stdout, stderr, the message, `additionalContext`, nor any file.

### library API of `hooks/license.mjs` in package `hooks` — new

Client code: `hooks/session-start.mjs`; the test file of the sweep. Imports nothing, not even `node:` modules.

Types:

```ts
type Refusal = "prefix" | "length" | "character" | "check";
type LicenseState =
  | { kind: "valid" }
  | { kind: "absent" }
  | { kind: "refused"; reason: Refusal };   // never carries the number
type Env = Record<string, string | undefined>;
type Draw = () => number;                   // in [0, 1)
```

Interfaces:

```ts
interface License {
  /** normalises then checks; undefined, empty after normalising or not a string: absent; never throws */
  readLicense(raw: unknown): LicenseState;
  /** false when CLAUDE_CODE_ENTRYPOINT starts with "sdk-", or CI is set and is neither "0" nor "false" (case-insensitive) */
  isInteractive(env: Env): boolean;
  /** the visible text for an absent or refused state */
  reminderText(state: LicenseState): string;
  /** the systemMessage of this start, or undefined; never throws; draw defaults to Math.random, read at call time */
  reminder(stdin: string, env: Env, draw?: Draw): string | undefined;
}
// also exported: REMINDER_ONE_IN = 40
```

- `reminder` returns a text only when `source` is `"startup"`, `isInteractive(env)`, `readLicense(env.CLAUDE_PLUGIN_OPTION_LICENSE_NUMBER)` is not valid, and `draw() < 1 / REMINDER_ONE_IN`. It calls `draw` at most once, and only when the three other conditions hold.
- Number format, fixed once Robusta issues a first number. Normalising: every whitespace and every Unicode dash (`\p{Pd}`) removed, then upper case. Checks, in this order: starts with `RBC` (`prefix`); 19 characters (`length`); the 16 after `RBC` in `0-9A-Z` (`character`); the last one equal to the Luhn mod N check character, N = 36, alphabet `0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ`, computed over the 15 body characters (`check`). No expiry.
- Separators are ignored, so a group length is checked as the body length: a group with a missing or extra character is refused, a dash moved inside the number is not.
- Test vectors: `RBC-12345-ABCDE-6789Z-T` valid; `rbc 12345 abcde 6789z t` the same number; `RBC-00000-00000-00000-0` valid, never issued; `RBC-12345-ABCDE-6789Z-U` refused `check`; `RBX-12345-ABCDE-6789Z-T` refused `prefix`; `RBC-1234-ABCDE-6789Z-T` refused `length`; `RBC-12345-ABCDE-6789*-T` refused `character`.
- Texts, verbatim. Absent: `rb-compound is the free version, for noncommercial use. Commercial license: https://robusta.build`. Refused: `rb-compound: the configured license number is refused (<reason>). This is the free version, for noncommercial use. Commercial license: https://robusta.build`, `<reason>` being `it does not start with RBC`, `wrong number of characters`, `a character outside 0-9 and A-Z` or `wrong check character`.

Client code, in `hooks/session-start.mjs`:

```ts
let systemMessage;
try {
  const { reminder } = await import('./license.mjs');
  systemMessage = reminder(stdinText, process.env);
} catch {}
const output = systemMessage === undefined
  ? { hookSpecificOutput }
  : { systemMessage, hookSpecificOutput };
```

### CLI API of the acceptance sweep `licensekey-sweep.test.sh` — new

Client code: Nicolas, the implementer, boss.

```
bash features/compound-plugins-epic/license-key/tests/licensekey-sweep.test.sh <rb-compound-checkout>
```

- Exit 0 clean, 1 failure, 2 cannot run (missing argument, checkout not a git repository, `jq`, `claude`, `node`, `perl` missing). Last line `FAIL: <n> failure(s)` or `OK: license-key`; one `<path>: <failure>` per failure.
- `LICENSEKEY_PASSES` ("1 4") runs only the listed passes; `LICENSEKEY_KEEP=1` keeps the temp dir and prints its path; `PLUGINPUBLISH_RULES` is passed through to pass 7.
- LK_BASE: the parent of the oldest commit of the checkout whose subject carries `(license-key)`, else `HEAD`.
- No `claude -p` run, no model call. Writes nothing in the checkout nor in `<claude-config>`; configs, marketplace copies and plugin copies live in `mktemp -d`. Saves no option value: no Keychain or credentials write.
- Hook runs: `env -u CI -u CLAUDE_CODE_ENTRYPOINT -u CLAUDE_PLUGIN_OPTION_LICENSE_NUMBER`, then the variables of the case. A forced draw is `node --import 'data:text/javascript,Math.random=()=>0'` (hit) or `…=>0.999` (miss).

Passes:

1. Manifest (AC-LICENSEKEY-1): `userConfig` equals `{license_number: LicenseOption}` of §Boundaries; `plugin.json` without `userConfig` equals LK_BASE's; no `version` key; `claude plugin validate <checkout>` exits 0 in a temp `CLAUDE_CONFIG_DIR`.
2. Install (AC-LICENSEKEY-1, AC-LICENSEKEY-6): temp marketplace from `git archive HEAD`, its `rb-business-rules` entry removed; temp config; `perl` alarm 120 s, stdin `/dev/null`. `claude plugin install rb-compound@robusta-build` exits 0, its output holds `userConfig options not yet set` and no `required`; `claude plugin configure rb-compound@robusta-build --json` lists `license_number` unconfigured and sensitive.
3. Library (AC-LICENSEKEY-2, AC-LICENSEKEY-3, AC-LICENSEKEY-6, AC-LICENSEKEY-7): `LICENSEKEY_CHECKOUT=<checkout> node --test tests/licensekey.test.mjs` exits 0. The file holds: the test vectors; forced hit and miss with and without a valid number; 10,000 calls of `reminder` on a `startup` input, interactive env, no number, seeded `mulberry32(2026)`, count in [200, 300]; `clear`, `compact`, `resume`, `fork`, no `source`, a forced hit: undefined; `CLAUDE_CODE_ENTRYPOINT` `sdk-cli`, `sdk-ts`, `CI=true`, forced hit: undefined; `cli`, `claude-vscode`, `CI=0`, `CI=false`: a text; a refused text holds its reason and none of the raw number, its normalised form or its 15 body characters; `reminder` returns without throwing on `""`, `"{"`, `"null"`, `"[]"`, a 1 MB string.
4. Hook (AC-LICENSEKEY-2, AC-LICENSEKEY-3, AC-LICENSEKEY-5, AC-LICENSEKEY-6): `startup` input, forced hit, no number, interactive: exit 0, one JSON line, keys `systemMessage` and `hookSpecificOutput`, the absent text, `hookSpecificOutput` equal to the no-reminder run. Byte-identical to the no-reminder run, exit 0: forced hit with a valid number; forced miss; `clear` and `compact` with a forced hit; `CLAUDE_CODE_ENTRYPOINT=sdk-cli` or `CI=true` with a forced hit; a plugin copy without `license.mjs`, and one whose `license.mjs` throws at import, forced hit. A refused number holding a marker: stdout and stderr hold neither the marker nor the normalised number.
5. Hands off (AC-LICENSEKEY-4): `hooks/license.mjs` holds no `import` and no `require`; neither hook file holds `node:net`, `node:http`, `node:https`, `node:http2`, `node:dns`, `node:tls`, `node:dgram`, `child_process`, `fetch(`, `WebSocket`, `XMLHttpRequest`, `writeFile`, `appendFile`.
6. README (AC-LICENSEKEY-1, AC-LICENSEKEY-7): R-LICENSEKEY-61. Red until docman writes the README at submit.
7. Earlier sweeps: a checkout with uncommitted changes fails with one line, `commit first`; otherwise `plugin-publish-sweep.test.sh <checkout>` without `--live` exits 0 (its passes chain every earlier static sweep, `sessionhook-sweep` included).

### CLI API of `plugin-publish-sweep.test.sh` — modified

Client code: Nicolas, boss, pass 7 above. Invocation, exit codes and every other check unchanged.

- Pass 1: `plugin.json` compared with PP_BASE's after `del(.userConfig)`.
- Pass 6: `license key` and `license number` leave the forbidden list of R-PLUGINPUBLISH-67; the other words stay.
- Header: adds this design and R-LICENSEKEY-82.

### CLI API of `sessionhook-sweep.test.sh` — modified

Client code: Nicolas, the chained sweeps. Invocation, exit codes and every other check unchanged.

- Pass 1: `hooks/license.mjs` is a file of the design, with the same mode, symlink and CR checks.
- Pass 5: the forbidden-string scan also reads `hooks/license.mjs`; the import check accepts `./license.mjs` in `session-start.mjs`, and nothing else outside `node:`.
- `hook()`: runs the script with `CI=true`, so that a `startup` input never draws.
- Header: adds this design and R-LICENSEKEY-83.

## Technical Constraints

- Verified on 2026-11-19 against code.claude.com (plugins reference §User configuration, plugins/components §When the configuration dialog appears, plugins/troubleshooting, plugins/cli-reference §plugin configure, settings reference §pluginConfigs, hooks reference §SessionStart and §JSON output); context7 was not reachable from this session:
  - `userConfig` option: `type`, `title`, `description` required; `required` absent means an empty value is accepted; `sensitive: true` masks input, stores in the platform's secure store (macOS Keychain, falling back to `<claude-config>/.credentials.json`; that file on platforms without a supported keychain), and has no `/config` row; unknown keys inside an option fail validation.
  - Every option reaches hook processes as `CLAUDE_PLUGIN_OPTION_<KEY>`, key uppercased; exec-form hooks may also take `${user_config.KEY}` in `args`. The hook reads the variable and keeps its `args`.
  - The dialog triggers and the `claude plugin install` line quoted in §Boundaries; `claude plugin configure` needs Claude Code 2.1.285 or later (2.1.328 on this machine).
  - `SessionStart` input carries `source`: `startup`, `resume`, `clear`, `compact` or `fork`. `systemMessage` is a universal output field, "Warning message shown to the user", which the `SessionStart` section does not discard; in `stream-json` it can arrive as an informational message. Each of `systemMessage` and `additionalContext` is capped at 10,000 characters. A hook process inherits Claude Code's environment.
- Probe, 2026-11-19, Claude Code 2.1.327, a throwaway plugin under `--plugin-dir` with a sensitive option, one `claude -p`: hook stdin `{session_id, transcript_path, cwd, hook_event_name, source: "startup"}`; `CLAUDE_CODE_ENTRYPOINT=sdk-cli` (this interactive session: `cli`); no `CLAUDE_PLUGIN_OPTION_*` when the option is unset; `claude plugin validate` passes the manifest. The variable `CLAUDE_CODE_ENTRYPOINT` is not documented as such; its values are documented as the `app.entrypoint` telemetry attribute (`cli`, `sdk-cli`, `sdk-ts`, `sdk-py`, `claude-vscode`, `claude-desktop`).
- Not verified, hand-off: the dialog accepts an empty optional field; a marketplace update shows no dialog; the reminder appears in an interactive terminal; the stored location on Linux and Windows.
- Node 20.11 or later, ESM, no dependency; `session-start.mjs` imports `node:` built-ins and `./license.mjs` only. Top-level `await` is available. `readFileSync(0)` can throw on some pipes (Windows, `EAGAIN`): caught, read as `{}`.
- The README must not name `<claude-config>` (`plugin-publish-sweep` pass 4 scans every tracked file): the credentials file is named "Claude Code's credentials file".
- Earlier sweeps that run the hook with a `startup` input (`sessionhook-sweep` pass 4) would draw 1 time in 40 without the `CI=true` of §Boundaries. `plugin-publish-sweep` pass 9 runs under `claude -p`, non-interactive: no reminder.
- Repos: plugin edits in `rb-compound` (`.claude-plugin/plugin.json`, `hooks/session-start.mjs`, `hooks/license.mjs`), sweeps in `<claude-config>`, both on `epic/compound-plugins-epic`; commit subjects carry `(license-key)`, LK_BASE is found by it. `README.md` and `rb-compound.archi.md` are docman's at submit.
- Implementation: tddman. The sweep and `licensekey.test.mjs` first, red on passes 1 to 5; then the plugin edits and their commit; the two sweep amendments; pass 7; submit, where docman writes the README and pass 6 turns green.

## Requirements

### Configuration

- R-LICENSEKEY-01: `plugin.json` gains `userConfig.license_number` as `LicenseOption` of §Boundaries; its other keys, `marketplace.json` and `hooks/hooks.json` are unchanged.
- R-LICENSEKEY-02: the plugin asks for nothing itself: no `required`, no `default`, no prompt, no file written to hold the number; the only dialog is Claude Code's optional, skippable one of §Boundaries.

### License reading

- R-LICENSEKEY-21: `hooks/license.mjs` exports `readLicense`, `isInteractive`, `reminderText`, `reminder` and `REMINDER_ONE_IN` per §Boundaries, format and test vectors included; it imports nothing.
- R-LICENSEKEY-22: reading the license opens no socket, starts no process, contacts no server and writes no file.
- R-LICENSEKEY-23: no state, text, stream or file produced by the hook holds the number, raw or normalised.
- R-LICENSEKEY-24: no expiry and no count: the same valid number is valid on every machine, at every start.

### Reminder

- R-LICENSEKEY-41: a reminder needs `source` `startup`, an interactive session, a number absent or refused, and a draw below `1 / REMINDER_ONE_IN`; `REMINDER_ONE_IN` is 40, a constant of `hooks/license.mjs`.
- R-LICENSEKEY-42: a session is non-interactive when `CLAUDE_CODE_ENTRYPOINT` starts with `sdk-`, or `CI` is set to anything but `0` or `false`. No documented hook input says whether a session is interactive; a missed case only shows a reminder.
- R-LICENSEKEY-43: the reminder is the `systemMessage` of the hook's JSON line; `hookSpecificOutput` is the same with or without it; without it, stdout is byte-identical to the hook before this story.
- R-LICENSEKEY-44: the texts of §Boundaries, verbatim; a refused number names its reason.
- R-LICENSEKEY-45: `session-start.mjs` loads `./license.mjs` by a guarded dynamic `import()`; no failure of the license path changes the exit code, stderr or `hookSpecificOutput`.
- R-LICENSEKEY-46: `session-start.mjs` reads stdin only when it is not a TTY; any read or parse failure reads as `{}`.

### README

Written by docman at submit, from this contract (story, Documentation updates); the implementer does not edit `README.md`.

- R-LICENSEKEY-61: §License keeps the sentence of R-PLUGINPUBLISH-64 and the `masala-parser` paragraph, and adds: the number is set with `/plugin configure rb-compound@robusta-build` in a session, or `claude plugin configure rb-compound@robusta-build --values-stdin` with `{"license_number": "<number>"}`, applied from the next session; Claude Code keeps it masked in its secure storage (Keychain on macOS, otherwise its credentials file), not in `settings.json`, the project or `CLAUDE.md`; the `/plugin install` dialog shows the field, left empty for noncommercial use; the form `RBC-XXXXX-XXXXX-XXXXX-C`, case, spaces and dashes ignored; a number never expires; the hook reads it locally, with no network and no server; without a valid number, about one session in 40 shows a one-line reminder at startup, never in `claude -p` or CI, and nothing is blocked. The section holds `/plugin configure rb-compound@robusta-build`, `license_number`, `RBC-XXXXX-XXXXX-XXXXX-C`, `never expires`, `network`.
- R-LICENSEKEY-62: the rest of R-PLUGINPUBLISH-67 and R-PLUGINPUBLISH-68 still holds over the whole README.

### Sweeps

- R-LICENSEKEY-81: `features/compound-plugins-epic/license-key/tests/licensekey-sweep.test.sh` and `licensekey.test.mjs` implement the CLI and the seven passes of §Boundaries; their headers cite this design and R-LICENSEKEY-81.
- R-LICENSEKEY-82: `plugin-publish-sweep.test.sh` changes as §Boundaries says, nothing else.
- R-LICENSEKEY-83: `sessionhook-sweep.test.sh` changes as §Boundaries says, nothing else.
- R-LICENSEKEY-84: no other change to earlier sweeps. A pass red after the story and not listed: the implementer stops and reports. `*-runs.test.sh` are neither edited nor run.

### Hand-offs

- R-LICENSEKEY-101: no agent pushes, installs the plugin into a real config, or saves an option value into a real Keychain or credentials file. Nicolas's hand-offs: in his own session, `/plugin configure rb-compound@robusta-build` with a valid number, then `git status` of a project and the hash of `<claude-config>/settings.json` unchanged; an interactive start with `NODE_OPTIONS="--import=data:text/javascript,Math.random=()=>0"` and no number shows the reminder; a marketplace update shows no dialog; the Windows and Linux checks (storage place, stdin read, display); then `storyman done license-key`.

## Acceptance Criteria

- AC-LICENSEKEY-1 : Given un développeur qui a installé le plugin, When il configure son numéro de licence dans le plugin, Then aucun fichier de son projet, de son `CLAUDE.md` ni de sa configuration utilisateur hors du plugin n'est créé ni modifié, et le README du plugin lui dit comment faire.
- AC-LICENSEKEY-2 : Given un numéro de licence configuré et bien formé et un tirage forcé sur « rappel », When une session démarre, Then aucun message de version gratuite n'apparaît.
- AC-LICENSEKEY-3 : Given aucune licence, When une session interactive démarre avec un tirage forcé sur « rappel », Then le message est montré à l'utilisateur dans le champ de message visible du hook, dit que c'est la version gratuite pour un usage non commercial et donne `https://robusta.build` ; avec un tirage forcé sur « pas de rappel », aucun message ; sur 10 000 démarrages tirés avec une source aléatoire à graine fixe, le nombre de messages est compris entre 200 et 300 (attendu 250, une session sur 40).
- AC-LICENSEKEY-4 : Given un poste hors ligne, un poste derrière un pare-feu ou une session sans réseau, When le plugin lit la licence, Then le résultat est le même qu'en ligne : la lecture ne fait aucun appel réseau et ne contacte aucun serveur de Robusta.
- AC-LICENSEKEY-5 : Given une session avec ou sans licence, When on utilise les agents, skills et commandes du plugin, Then aucune fonction n'est bloquée, ralentie ni dégradée, et un échec de lecture de la licence ne fait jamais échouer le démarrage de la session ni le hook `compound-routine`.
- AC-LICENSEKEY-6 : Given les cas limites de licence, When on les rejoue, Then un numéro mal formé est traité comme une absence de licence, avec le motif dans le message ; un numéro configuré avec des espaces, des tirets ou une casse différente est lu comme le même numéro ; un numéro bien formé mais jamais émis par Robusta est accepté ; une licence retirée fait revenir le rappel à la session suivante ; deux postes avec le même numéro fonctionnent tous les deux (rien ne les compte) ; un numéro copié depuis un mail ne s'affiche jamais en clair dans le message du plugin ; `/clear` et la compaction d'une session en cours ne tirent pas de nouveau rappel ; une session non interactive (`claude -p`, CI) n'en reçoit aucun ; une mise à jour du plugin, ou un premier démarrage sans configuration, ne demande rien avant que le plugin serve.
- AC-LICENSEKEY-7 : Given un numéro de la forme préfixe fixe, groupes de lettres et chiffres, caractère de contrôle final, When le plugin le lit, Then il est accepté quelle que soit la casse et malgré espaces et tirets ; un caractère de contrôle faux, un préfixe différent ou un groupe de longueur fausse le fait refuser ; le README donne la forme du numéro ; un numéro n'expire jamais.


Edge cases to test:

- A number with spaces, dashes, en dashes or lower case is the same number (pass 3).
- A well-formed number never issued by Robusta is accepted (pass 3).
- A number with a wrong check character, another prefix or a missing character is refused, and the reminder says why without echoing it (passes 3, 4).
- A number removed from the configuration brings the reminder back at the next start (pass 3, absent case).
- Two machines with the same number: both valid, nothing counts them (pass 3, no state).
- `/clear` and compaction in a running session never draw (passes 3, 4).
- `claude -p` and CI never get a reminder (passes 3, 4).
- A broken or missing `license.mjs` leaves the routine injection and exit 0 intact (pass 4).
- An install from the shell or with `--plugin-dir` asks nothing; the option shows as optional (pass 2).

## Dependencies

- Depends on: plugin-publish SUBMITTED (B8), session-hook SUBMITTED; OQ-COMPOUNDPLUGIN-19 of the epic, resolved (local read, no server).
- Blocks: none, last batch.

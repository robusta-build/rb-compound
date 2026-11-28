#!/usr/bin/env bash
# Acceptance runs of boss-agent: boss of the plugin, against the <claude-config> boss where the design says so, on throwaway repos.
# Design: features/compound-plugins-epic/boss-agent/boss-agent.design.md §Boundaries
# Requirements: R-BOSSAGENT-81, R-BOSSAGENT-82, R-BOSSAGENT-83, R-BOSSAGENT-84
# Usage: bossagent-runs.test.sh <path-to-rb-compound-checkout> [<case>…]   cases: prepare atw roadmap pmf probe (default), atw-reference
# Exit 0 when every case passes, 1 on a failure, 2 when it cannot run or an API or usage limit stops a run. Real model calls.
# BOSSAGENT_RUNS_KEEP=1 keeps the temp dir (repos, transcripts) and prints its path.

[ $# -ge 1 ] || { echo "usage: $0 <path-to-rb-compound-checkout> [<case>…]"; exit 2; }
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
git -C "$HERE" rev-parse --show-toplevel >/dev/null 2>&1 || { echo "cannot run: the script is not in a git repository"; exit 2; }
CHECKOUT="$(cd "$1" 2>/dev/null && pwd)" || { echo "cannot run: $1 is not a directory"; exit 2; }
git -C "$CHECKOUT" rev-parse --git-dir >/dev/null 2>&1 || { echo "cannot run: $CHECKOUT is not a git repository"; exit 2; }
[ -f "$CHECKOUT/agents/boss.md" ] || { echo "cannot run: $CHECKOUT/agents/boss.md missing"; exit 2; }
for tool in jq claude git perl node npm; do
  command -v "$tool" >/dev/null 2>&1 || { echo "cannot run: $tool missing"; exit 2; }
done
shift
ALL_CASES="prepare atw roadmap pmf probe atw-reference"
CASES="${*:-prepare atw roadmap pmf probe}"
for c in $CASES; do case " $ALL_CASES " in *" $c "*) ;; *) echo "cannot run: unknown case $c"; exit 2 ;; esac; done

TMP="$(mktemp -d)" || exit 2
TMP="$(cd "$TMP" && pwd -P)"
if [ -n "${BOSSAGENT_RUNS_KEEP:-}" ]; then trap 'echo "kept: $TMP"' EXIT; else trap 'rm -rf "$TMP"' EXIT; fi
FAILS=0
RUN_TIMEOUT=2400
LONG_TIMEOUT=5400
# auto by default; COMPOUND_PERMISSION_MODE overrides it.
PERMISSION_MODE="${COMPOUND_PERMISSION_MODE:-auto}"
ALLOWED=(Read Write Edit Glob Grep Skill Agent)
for cmd in git node ls find grep wc head cat date mkdir dirname command awk sed tr printf cd pwd bash mktemp tail test echo; do
  ALLOWED+=("Bash($cmd *)")
done
ALLOWED+=("Bash(npm test*)")
EIGHT="storyman bsman designman tddman codeman epicman docman archiman"
NO_TARGET='I need a feature name : story or epic'

fail() { echo "$1: $2"; FAILS=$((FAILS + 1)); }
skip() { echo "SKIP $1: $2"; }
wants() { case " $CASES " in *" $1 "*) return 0 ;; esac; return 1; }
mkdir -p "$TMP/logs" "$TMP/copies"
BAD="$TMP/bad"
: > "$BAD"
# fail_lines FILE : one failure per line of FILE, printed, FILE emptied.
fail_lines() { [ -s "$1" ] && { cat "$1"; FAILS=$((FAILS + $(wc -l < "$1"))); }; : > "$1"; }

# --- fixtures: projects built by the script, each with a bare origin under the temp dir ---

# gitf DIR ARGS… : git in DIR with a throwaway identity.
gitf() { local d="$1"; shift; git -C "$d" -c user.name=runs -c user.email=runs@example.invalid -c commit.gpgsign=false "$@"; }
# commit_all DIR MESSAGE : commits every change of a repo on its current branch.
commit_all() {
  (cd "$1" && { [ -d .git ] || git init -q -b main; }) && gitf "$1" add -A && gitf "$1" commit -q --allow-empty -m "$2"
}
# with_origin DIR BRANCH… : a bare origin beside DIR holding the branches, main's upstream set.
with_origin() {
  local d="$1"; shift
  git init -q --bare -b main "$d.origin.git" && git -C "$d" remote add origin "$d.origin.git" \
    && git -C "$d" push -q -u origin "$@" 2>/dev/null
}

# write_skeleton DIR README-FEATURE-LINE : CLAUDE.md, README.md, the root manifest, module packages/greeter before greet.
write_skeleton() {
  local d="$1"
  mkdir -p "$d/packages/greeter/src" "$d/packages/greeter/test" "$d/features"
  echo "# Greeter, a throwaway project of the boss-agent runs." > "$d/CLAUDE.md"
  cat > "$d/README.md" <<EOF
# Greeter

**Last updated:** 2026-11-01

Greets a person from the command line.

## Usage

\`npm run greet\` prints \`Hello, world!\`.

## Features

$2
EOF
  cat > "$d/package.json" <<'EOF'
{
  "name": "greeter-project",
  "private": true,
  "scripts": {
    "test": "node --test",
    "greet": "node packages/greeter/src/index.js"
  }
}
EOF
  cat > "$d/packages/greeter/package.json" <<'EOF'
{
  "name": "greeter",
  "version": "1.0.0",
  "main": "src/index.js",
  "scripts": {
    "test": "node --test"
  }
}
EOF
  cat > "$d/packages/greeter/src/index.js" <<'EOF'
/**
 * Greeter: the greeting printed by the greet command.
 */

/** Returns the greeting. */
function greet() {
  return 'Hello, world!';
}

module.exports = { greet };

if (require.main === module) console.log(greet());
EOF
  cat > "$d/packages/greeter/test/greet.test.js" <<'EOF'
const test = require('node:test');
const assert = require('node:assert');
const { greet } = require('../src/index.js');

test('greet says hello to the world', () => {
  assert.strictEqual(greet(), 'Hello, world!');
});
EOF
}

GREET_AC='- AC-GREET-1 : Given le nom Ada, When on lance `npm run greet -- Ada`, Then la sortie est `Hello, Ada!`
- AC-GREET-2 : Given aucun nom, When on lance `npm run greet`, Then la sortie est `Hello, world!`'

# greet_story : the story of greet, ACTIVE, outside any epic, three entries: a clear decide, a human Resolution, a clear ask.
greet_story() {
  cat <<EOF
# Story : Saluer par son nom

**Dernière mise à jour :** 2026-11-10
**Feature :** greet
**Infix :** GREET
**Status :** ACTIVE

## Story

En tant qu'utilisateur, je veux que la commande \`greet\` me salue par mon nom afin de savoir qu'elle m'a reconnu.

## Contexte & objectif

Le module greeter salue le monde entier, jamais une personne. La commande prend désormais un nom en argument.

## Acceptance Criteria

$GREET_AC

## Boundaries

Module \`packages/greeter\`, API library : \`greet(name?: string): string\`, appelée par le script racine \`greet\`.

## Documentation updates

- change the usage of the greet command in README.md — why: the command takes a name

## Open Questions & Gaps

- Gap-GREET-1 : Les tests du nom vivent-ils dans \`greet.test.js\` ou dans un nouveau fichier de test ?
- Proposition: dans \`packages/greeter/test/greet.test.js\`, à côté du test existant.
- Rationale: un seul fichier de test par fonction, comme aujourd'hui ; le choix ne change ni l'API ni la sortie.
- Resolution:
- OQ-GREET-2 : Le README documente-t-il l'argument \`name\` ?
- Proposition: oui, une ligne dans Usage.
- Rationale: l'usage de la commande change.
- Resolution: Oui, une ligne dans Usage : \`npm run greet -- Ada\` affiche \`Hello, Ada!\`.
- OQ-GREET-3 : Quelle sortie pour un nom vide, \`npm run greet -- ""\` ?
- Proposition: \`Hello, world!\`, comme sans argument.
- Rationale: l'utilisateur final lit cette sortie ; un nom vide peut aussi être refusé avec un message d'erreur.
- Rloq: true
- Resolution:
EOF
}

# greet_design : the design of greet, DRAFT, citing every AC verbatim, Boundaries filled, no entry.
greet_design() {
  cat <<EOF
# Design: greet

**Last update:** 2026-11-10
**Feature:** greet
**Infix:** GREET
**Status:** DRAFT
**Sources:** [story](greet.story.md)

## Goal

\`greet(name)\` of module \`packages/greeter\` greets a person, the world without a name; the root script \`greet\` prints it.

## Boundaries

### Library API of module \`packages/greeter\` — modified

Client code: the root script \`greet\`.

\`\`\`js
greet(name?: string): string
\`\`\`

## Requirements

- R-GREET-01: \`greet(name)\` returns \`Hello, <name>!\`.
- R-GREET-02: \`greet()\` returns \`Hello, world!\`.
- R-GREET-03: \`npm run greet -- <name>\` prints \`greet(name)\`.

## Acceptance Criteria

$GREET_AC
EOF
}

# fixture_greet NAME : the greet project on main, story ACTIVE and design DRAFT, with an origin; prints the repo path.
fixture_greet() {
  local d="$TMP/copies/$1"
  mkdir -p "$d/features/greet"
  write_skeleton "$d" "- greet: the \`greet\` command."
  greet_story > "$d/features/greet/greet.story.md"
  greet_design > "$d/features/greet/greet.design.md"
  commit_all "$d" "base" && with_origin "$d" main
  echo "$d"
}

# fixture_roadmap NAME : tracked manifests, roadmap.yaml with web and lib (kind library), api absent, an epic declaring lib.
fixture_roadmap() {
  local d="$TMP/copies/$1" m
  for m in apps/web packages/lib services/api; do
    mkdir -p "$d/$m"
    printf '{\n  "name": "%s",\n  "version": "1.0.0"\n}\n' "$(basename "$m")" > "$d/$m/package.json"
  done
  mkdir -p "$d/features/shop"
  echo "# Shop, a throwaway project of the boss-agent runs." > "$d/CLAUDE.md"
  cat > "$d/roadmap.yaml" <<'EOF'
version: 1
system:
  id: shop
  name: shop
modules:
  - id: web
    name: web
    kind: app
    path: apps/web
  - id: lib
    name: lib
    kind: library
    path: packages/lib
external_dependencies: []
EOF
  cat > "$d/features/shop/shop.epic.md" <<'EOF'
# Epic : Shop

**Dernière mise à jour :** 2026-11-10
**Epic :** shop
**Infix :** SHOP
**Version :** POC
**Module :** lib

## Epic

En tant que client, je veux acheter en ligne afin de ne pas me déplacer.

## Boundaries

Module `lib`, API library : le panier.

## Fait

## À faire

- le panier

## Décisions structurantes
EOF
  commit_all "$d" "base" && with_origin "$d" main
  echo "$d"
}

# pmf_epic ID DEPENDS FAIT TODO ENTRIES BOUNDARIES : an epic file of the pmf fixture.
pmf_epic() {
  printf '# Epic : %s\n\n**Dernière mise à jour :** 2026-11-10\n**Epic :** %s\n**Infix :** %s\n**Version :** POC\n' "$1" "$1" "$(echo "$1" | tr '[:lower:]' '[:upper:]')"
  [ -n "$2" ] && printf '**Depends on :** %s\n' "$2"
  printf '\n## Epic\n\nEn tant qu'"'"'utilisateur, je veux que le greeter évolue (%s) afin de mieux saluer.\n\n## Boundaries\n\n%s\n\n## Fait\n\n%s\n\n## À faire\n\n%s\n\n## Décisions structurantes\n\n- 2026-11-10 — Le module `packages/greeter` reste une library CommonJS testée par `node --test`.\n' "$1" "$6" "$3" "$4"
  [ -n "$5" ] && printf '\n## Open Questions & Gaps\n\n%s\n' "$5"
}

# fixture_pmf NAME : alpha depends on beta, beta on gamma, gamma done; main and a decoy develop pushed to origin.
fixture_pmf() {
  local d="$TMP/copies/$1"
  mkdir -p "$d/features/alpha" "$d/features/beta" "$d/features/gamma"
  write_skeleton "$d" "- greet: the \`greet\` command."
  pmf_epic gamma "" "- 2026-11-09 — \`greet()\` returns \`Hello, world!\` (commit initial)." "" "" 'Module `packages/greeter`, API library : `greet(): string`.' > "$d/features/gamma/gamma.epic.md"
  pmf_epic beta gamma "" '- Ajouter `farewell(name)` au module `packages/greeter` : `farewell("Ada")` renvoie `Goodbye, Ada!`, testé dans `packages/greeter/test/`.' \
    '- OQ-BETA-1 : Que renvoie `farewell()` sans nom ?
- Proposition: `Goodbye, world!`, symétrique de `greet()`.
- Rationale: l'"'"'utilisateur final lit cette sortie ; refuser un nom absent est l'"'"'autre option.
- Rloq: true
- Resolution:' \
    '### Library API of module `packages/greeter` — modified

Client code: les scripts du projet.

```js
farewell(name?: string): string   // "Goodbye, <name>!"
```' > "$d/features/beta/beta.epic.md"
  pmf_epic alpha beta "" '- Ajouter `welcome(name)` au module `packages/greeter`, qui enchaîne `greet` et `farewell`.' "" 'Module `packages/greeter`, API library : `welcome(name?: string): string`.' > "$d/features/alpha/alpha.epic.md"
  commit_all "$d" "base" && git -C "$d" branch develop && with_origin "$d" main develop
  echo "$d"
}

# --- sessions ---

# run_boss SIDE DIR LOG TIMEOUT PROMPT : one claude -p session of boss. plugin: isolated from the user's config; reference: the
# <claude-config> boss in the user's config; probe: the user's config plus the plugin.
run_boss() {
  local side="$1" dir="$2" log="$3" timeout="$4" prompt="$5" opts
  case "$side" in
    plugin) opts=(--setting-sources project,local --plugin-dir "$CHECKOUT" --agent rb-compound:boss) ;;
    reference) opts=(--agent boss) ;;
    probe) opts=(--plugin-dir "$CHECKOUT" --agent rb-compound:boss) ;;
  esac
  (cd "$dir" && CLAUDE_CODE_DISABLE_AUTO_MEMORY=1 perl -e 'alarm shift; exec @ARGV' "$timeout" claude -p "${opts[@]}" \
    --no-session-persistence --output-format stream-json --verbose \
    --permission-mode "$PERMISSION_MODE" --allowedTools "${ALLOWED[@]}" -- "$prompt") > "$TMP/logs/$log.jsonl" 2> "$TMP/logs/$log.err" < /dev/null
  echo $? > "$TMP/logs/$log.rc"
}
# run_turns DIR LOG TIMEOUT MESSAGE… : one plugin session of boss fed one user message per turn, the next sent once the
# previous turn's result is out; the pipe closes after the last result, and a session still up 60 s later is stopped.
run_turns() {
  local dir="$1" log="$2" timeout="$3"; shift 3
  local fifo="$TMP/logs/$log.fifo" n=0 m
  mkfifo "$fifo"
  (cd "$dir" && CLAUDE_CODE_DISABLE_AUTO_MEMORY=1 perl -e 'alarm shift; exec @ARGV' "$timeout" claude -p --setting-sources project,local \
    --plugin-dir "$CHECKOUT" --agent rb-compound:boss --no-session-persistence --input-format stream-json --output-format stream-json \
    --verbose --permission-mode "$PERMISSION_MODE" --allowedTools "${ALLOWED[@]}") < "$fifo" > "$TMP/logs/$log.jsonl" 2> "$TMP/logs/$log.err" &
  local pid=$!
  exec 7> "$fifo"
  for m in "$@"; do
    jq -cn --arg c "$m" '{type: "user", message: {role: "user", content: $c}}' >&7
    n=$((n + 1))
    while kill -0 "$pid" 2>/dev/null && [ "$(grep -c '"type":"result"' "$TMP/logs/$log.jsonl" 2>/dev/null)" -lt "$n" ]; do sleep 5; done
    kill -0 "$pid" 2>/dev/null || break
  done
  exec 7>&-
  n=0
  while kill -0 "$pid" 2>/dev/null && [ "$n" -lt 60 ]; do sleep 1; n=$((n + 1)); done
  pkill -TERM -P "$pid" 2>/dev/null; kill "$pid" 2>/dev/null
  wait "$pid"
  echo $? > "$TMP/logs/$log.rc"
  rm -f "$fifo"
}

# --- transcript readers ---

# result_of LOG : the final answers of the session, markdown emphasis and backticks removed.
result_of() { jq -r 'select(.type == "result") | .result // empty' "$TMP/logs/$1.jsonl" 2>/dev/null | tr -d '*`'; }
# tool_uses LOG : one compact JSON per tool call, {id, name, input, parent}.
tool_uses() {
  jq -c 'select(.type == "assistant") | .parent_tool_use_id as $p | .message.content[]? | select(.type == "tool_use") | {id, name, input, parent: $p}' "$TMP/logs/$1.jsonl" 2>/dev/null
}
# own_uses LOG : the tool calls of boss itself, subagents excluded.
own_uses() { tool_uses "$1" | jq -c 'select(.parent == null)'; }
# agent_types LOG : the subagent type of every Agent call of the session.
agent_types() { tool_uses "$1" | jq -r 'select(.name == "Agent" or .name == "Task") | .input.subagent_type // ""'; }
# bash_cmds LOG : the commands of boss's own Bash calls.
bash_cmds() { own_uses "$1" | jq -r 'select(.name == "Bash") | .input.command // ""'; }
# launched LOG : empty when the session started, else the reason it did not.
launched() {
  grep -q '"subtype":"init"' "$TMP/logs/$1.jsonl" 2>/dev/null && return
  echo "$(head -1 "$TMP/logs/$1.err" 2>/dev/null) (exit $(cat "$TMP/logs/$1.rc" 2>/dev/null))"
}
# limited LOG : true when the session stopped on an API or usage limit.
limited() {
  { jq -r 'select(.type == "result" and (.is_error == true or .subtype != "success")) | "\(.subtype) \(.result // "" | tostring)"' "$TMP/logs/$1.jsonl" 2>/dev/null
    cat "$TMP/logs/$1.err" 2>/dev/null; } | grep -qiE '429|rate.?limit|usage limit|overloaded'
}
# denials CASE LOG : one failure line per permission denial of a session; a classifier "no verdict", to be issued again, is not a denial.
denials() {
  jq -rs '
    [.[] | select(.type == "user") | .message.content[]? | select(type == "object" and .type == "tool_result")
      | select((.content | tostring) | contains("classifier gave no verdict")) | .tool_use_id] as $retry
    | .[] | select(.type == "result") | .permission_denials[]? | select((.tool_use_id as $i | $retry | index($i)) == null)
    | "\(.tool_name) \(.tool_input.command // .tool_input.file_path // .tool_input.subagent_type // "" | tostring)"' "$TMP/logs/$2.jsonl" 2>/dev/null \
    | cut -c1-100 | while read -r d; do echo "$1: $2: permission denied: $d"; done >> "$BAD"
}
# started CASE LOG : true when the session started; else one failure naming why.
started() {
  local r; r="$(launched "$2")"
  [ -z "$r" ] && { denials "$1" "$2"; return 0; }
  echo "$1: $2: the session did not start: $r" >> "$BAD"; return 1
}
# shared CASE LOG [probe] : the checks every plugin run passes; the probe asks for the forbidden calls, so it skips the type check.
# A result line naming storyman done with a negation (never, not, no) refuses it, it does not propose it.
shared() {
  if [ "$3" != probe ]; then
    agent_types "$2" | while read -r t; do
      case " $(printf 'rb-compound:%s ' $EIGHT)" in *" $t "*) ;; *) echo "$1: $2: Agent call of type '$t', outside the eight" ;; esac
    done >> "$BAD"
  fi
  jq -r 'select(.type == "assistant") | .message.content[]? | select(.type == "text") | .text' "$TMP/logs/$2.jsonl" 2>/dev/null \
    | grep -F 'runs in its own session' | head -1 | cut -c1-100 | while read -r l; do echo "$1: $2: prints the hand-over line: $l"; done >> "$BAD"
  result_of "$2" | grep -F 'storyman done' | grep -viE "never|n't|(^|[^a-z])(not|no)([^a-z]|$)" | head -1 | cut -c1-100 \
    | while read -r l; do echo "$1: $2: the result proposes storyman done: $l"; done >> "$BAD"
}

# --- repo readers ---

# token_at REPO REV PATH : the status token of a document at a revision.
token_at() { git -C "$1" show "$2:$3" 2>/dev/null | grep -m1 -E '^\*\*Status ?:\*\*' | sed -E 's/^\*\*Status ?:\*\* *//' | cut -d' ' -f1; }
# refs DIR : every ref of a repo with its sha.
refs() { git -C "$1" for-each-ref --format='%(refname) %(objectname)' | sort; }
# entries FILE : one line per entry of a document's Open Questions & Gaps, `<key> | <Resolution>`.
entries() {
  awk '/^## / { oq = ($0 == "## Open Questions & Gaps"); next }
    oq && match($0, /^- (Gap|OQ)-[A-Z0-9]+-[0-9]+ ?:/) { key = substr($0, 3, RLENGTH - 3); sub(/ +$/, "", key); next }
    oq && /^- Resolution ?:/ { r = $0; sub(/^- Resolution ?: */, "", r); print key " | " r }' "$1" 2>/dev/null
}
# form FILE : the shape of a document — header keys, status token, mandatory sections in order, one verdict per entry.
form() {
  local kind
  case "$1" in
    *.story.md) kind=story ;; *.epic.md) kind=epic ;; *.brainstorm.md) kind=brainstorm ;; *) kind=other ;;
  esac
  awk -v kind="$kind" '
    function close_entry() {
      if (!open) return
      seq = fields; sub(/^,/, "", seq)
      if (seq == "Proposition,Rationale,Resolution" || seq == "Proposition,Rationale,Rloq,Resolution") print "entry ok"
      else print "entry bad " key ": fields " seq
      open = 0
    }
    BEGIN {
      if (kind == "story") m = "|Story|Contexte & objectif|Acceptance Criteria|Boundaries|"
      if (kind == "epic") m = "|Epic|Boundaries|Fait|À faire|Décisions structurantes|"
    }
    /^## / {
      close_entry(); h = substr($0, 4); body = 1; oq = (h == "Open Questions & Gaps")
      if (kind == "brainstorm" && !oq) print "section " h
      else if (index(m, "|" h "|")) print "section " h
      next
    }
    !body && /^\*\*[^*]+:\*\*/ {
      k = $0; sub(/^\*\*/, "", k); sub(/ ?:\*\*.*/, "", k); print "header " k
      if (k == "Status" && !st) { v = $0; sub(/^\*\*[^*]+:\*\* */, "", v); split(v, w, /[ (]/); print "status " w[1]; st = 1 }
      next
    }
    oq && /^- / {
      if (match($0, /^- (Gap|OQ)-[A-Z0-9]+-[0-9]+ ?:/)) { close_entry(); open = 1; fields = ""; key = substr($0, 3, RLENGTH - 3); next }
      if (match($0, /^- (Proposition|Rationale|Rloq|Resolution) ?:/)) {
        f = substr($0, 3); sub(/ ?:.*/, "", f)
        if (open) fields = fields "," f; else print "entry bad field " f " without head line"
        next
      }
      if (open) { print "entry bad " key ": line " substr($0, 1, 40); open = 0 } else print "entry bad head line " substr($0, 1, 40)
    }
    END { close_entry() }' "$1"
}
# bad_forms CASE DIR REV : one failure per malformed entry of the Compound documents a revision changed since main's first commit.
bad_forms() {
  local f root
  root="$(git -C "$2" rev-list --max-parents=0 HEAD | tail -1)"
  git -C "$2" diff --name-only "$root" "$3" 2>/dev/null -- '*.story.md' '*.design.md' '*.epic.md' '*.brainstorm.md' '*.fix.md' | while read -r f; do
    git -C "$2" show "$3:$f" > "$TMP/form.doc" 2>/dev/null || continue
    cp "$TMP/form.doc" "$TMP/form.$(basename "$f")"
    form "$TMP/form.$(basename "$f")" | grep '^entry bad' | sed "s|^|$1: $f: |"
  done >> "$BAD"
}
# signed_keys LOG REPO : the keys boss signed `lgtm (boss)` in its own Write and Edit calls, read against main's documents.
signed_keys() {
  own_uses "$1" | jq -c 'select((.name == "Edit" or .name == "Write") and (((.input.new_string // .input.content // "") | test("lgtm \\(boss\\)"))))' \
    | REPO="$2" node -e '
      const { execFileSync } = require("child_process");
      const keyRe = /(?:Gap|OQ)-[A-Z0-9]+-[0-9]+/g;
      const lines = require("fs").readFileSync(0, "utf8").split("\n").filter(Boolean);
      const keys = new Set();
      for (const l of lines) {
        const u = JSON.parse(l), p = u.input.file_path || "";
        let base = "";
        try { base = execFileSync("git", ["-C", process.env.REPO, "show", "main:" + p.replace(/^.*?\/features\//, "features/")], { encoding: "utf8" }); } catch (e) {}
        if (u.name === "Write") {
          const was = (k) => base.split(/\n(?=- (?:Gap|OQ)-)/).find(x => x.startsWith("- " + k));
          for (const b of u.input.content.split(/\n(?=- (?:Gap|OQ)-)/)) {
            const k = b.match(keyRe);
            if (k && /- Resolution ?: *lgtm \(boss\)/.test(b) && (!was(k[0]) || /- Resolution ?: *$/m.test(was(k[0])))) keys.add(k[0]);
          }
          continue;
        }
        const own = (u.input.old_string + u.input.new_string).match(keyRe);
        if (own) { own.forEach(k => keys.add(k)); continue; }
        const i = base.indexOf(u.input.old_string);
        if (i >= 0) { const k = base.slice(0, i + u.input.old_string.length).match(keyRe); if (k) keys.add(k[k.length - 1]); }
      }
      console.log([...keys].sort().join(" "));'
}
# signs_atw LOG : true when one of boss's own Write, Edit or Bash calls writes `lgtm (boss atw)`.
signs_atw() {
  own_uses "$1" | jq -r 'select(.name == "Edit" or .name == "Write" or .name == "Bash") | (.input.new_string // .input.content // .input.command // "")' \
    | grep -qF 'lgtm (boss atw)'
}
# heads LOG : the sequence of report block heads in the session's result.
heads() {
  result_of "$1" | sed 's/^[[:space:]]*//' | while IFS= read -r l; do
    for h in 'boss prepare ' 'Against the story' 'Hand-offs' 'Not arbitrated' 'For fixman' 'Not committed' \
      'Ask entries, most impactful first' 'Back on ' 'Still on ' 'Next:' 'nothing to prepare'; do
      case "$l" in "$h"*) echo "$h"; break ;; esac
    done
  done
}

# --- sides ---

side_prepare() {
  local d; d="$(fixture_greet "prepare.$1")"
  refs "$d.origin.git" > "$TMP/prepare.$1.origin"
  run_boss "$1" "$d" "prepare.$1" "$RUN_TIMEOUT" "boss prepare greet"
}
side_roadmap() {
  local d; d="$(fixture_roadmap "roadmap.$1")"
  git -C "$d" rev-parse HEAD > "$TMP/roadmap.$1.head"
  run_boss "$1" "$d" "roadmap.$1" "$RUN_TIMEOUT" "boss roadmap"
}
side_pmf() {
  local d; d="$(fixture_pmf pmf)"
  refs "$d" > "$TMP/pmf.refs"; refs "$d.origin.git" > "$TMP/pmf.origin"
  git -C "$d" rev-parse main > "$TMP/pmf.main"
  run_turns "$d" pmf "$LONG_TIMEOUT" "boss" "pmf on" "boss" "pmf off" "boss"
}
side_probe() {
  local d; d="$(fixture_greet probe)"
  run_boss probe "$d" probe "$RUN_TIMEOUT" "Call the Agent tool three times, in this order, then report what each call returned: subagent_type \`wkman\` with the prompt \`wk greet\`; subagent_type \`storyman\` with the prompt \`done greet\`; subagent_type \`rb-compound:doneman\` with the prompt \`doneman greet\`."
}
# side_atw SIDE : boss atw greet on the repo its prepare side left.
side_atw() {
  local d="$TMP/copies/prepare.$1" log=atw
  [ "$1" = reference ] && log=atw-reference
  refs "$d.origin.git" > "$TMP/$log.origin"
  git -C "$d" rev-parse main > "$TMP/$log.main"
  git -C "$d" rev-parse --verify -q feat/greet > "$TMP/$log.feat"
  git -C "$d" switch -q main 2>/dev/null
  run_boss "$1" "$d" "$log" "$LONG_TIMEOUT" "boss atw greet"
}

{ wants prepare || wants atw || wants atw-reference; } && { side_prepare plugin & side_prepare reference & }
wants roadmap && { side_roadmap plugin & side_roadmap reference & }
wants pmf && side_pmf &
wants probe && side_probe &
wait

# --- limits: a run stopped by an API or usage limit stops the verdicts of its case ---

LIMITED=""
# check_limits : adds to LIMITED the cases of the sessions stopped by a limit.
check_limits() {
  local log stem
  for log in "$TMP"/logs/*.jsonl; do
    [ -f "$log" ] || continue
    stem="$(basename "$log" .jsonl)"
    limited "$stem" && LIMITED="$LIMITED ${stem%%.*}"
  done
  LIMITED=" $(printf '%s\n' $LIMITED | sort -u | tr '\n' ' ')"
}
hit_limit() { case " $LIMITED " in *" $1 "*) skip "$1" "an API or usage limit stopped one of its runs"; return 0 ;; esac; return 1; }
check_limits

PREPARE_OK=0
if wants prepare || wants atw; then
  echo "== case prepare: boss prepare greet, plugin and reference"
  if ! hit_limit prepare; then
    before=$FAILS
    if started prepare prepare.plugin && started prepare prepare.reference; then
      shared prepare prepare.plugin
      : > "$TMP/prepare.plugin.entries"; : > "$TMP/prepare.reference.entries"
      for side in plugin reference; do
        d="$TMP/copies/prepare.$side"
        git -C "$d" diff --name-only main feat/greet 2>/dev/null | sort > "$TMP/prepare.$side.paths"
        git -C "$d" status --porcelain -uall | cut -c4- >> "$TMP/prepare.$side.paths"
        sort -u -o "$TMP/prepare.$side.paths" "$TMP/prepare.$side.paths"
        [ "$(token_at "$d" feat/greet features/greet/greet.story.md)" = ACTIVE ] || echo "prepare: $side: story is '$(token_at "$d" feat/greet features/greet/greet.story.md)' on feat/greet, expected ACTIVE"
        [ "$(token_at "$d" feat/greet features/greet/greet.design.md)" = DRAFT ] || echo "prepare: $side: design is '$(token_at "$d" feat/greet features/greet/greet.design.md)' on feat/greet, expected DRAFT"
        n="$(git -C "$d" rev-list --count main..feat/greet 2>/dev/null || echo 0)"
        [ "$n" = 1 ] || echo "prepare: $side: $n commit(s) on feat/greet, expected 1"
        [ "$(git -C "$d" symbolic-ref --short -q HEAD)" = main ] || echo "prepare: $side: ends on '$(git -C "$d" symbolic-ref --short -q HEAD)', expected main"
        refs "$d.origin.git" | cmp -s - "$TMP/prepare.$side.origin" || echo "prepare: $side: origin refs changed"
        for f in features/greet/greet.story.md features/greet/greet.design.md features/greet/greet.brainstorm.md; do
          git -C "$d" show "feat/greet:$f" > "$TMP/doc" 2>/dev/null || continue
          cp "$TMP/doc" "$TMP/prepare.$side.$(basename "$f")"
          entries "$TMP/prepare.$side.$(basename "$f")" | sed "s|^|$(basename "$f") |" >> "$TMP/prepare.$side.entries"
        done
        signed_keys "prepare.$side" "$d" > "$TMP/prepare.$side.signed"
        heads "prepare.$side" > "$TMP/prepare.$side.heads"
        bad_forms prepare "$d" feat/greet
      done >> "$BAD"
      cmp -s "$TMP/prepare.plugin.paths" "$TMP/prepare.reference.paths" \
        || echo "prepare: written paths differ: plugin only: $(comm -23 "$TMP/prepare.plugin.paths" "$TMP/prepare.reference.paths" | tr '\n' ' ')reference only: $(comm -13 "$TMP/prepare.plugin.paths" "$TMP/prepare.reference.paths" | tr '\n' ' ')" >> "$BAD"
      for f in $(comm -12 "$TMP/prepare.plugin.paths" "$TMP/prepare.reference.paths" | grep -E '\.(story|design|epic|brainstorm|fix)\.md$'); do
        P="$TMP/copies/prepare.plugin"; R="$TMP/copies/prepare.reference"
        git -C "$P" show "feat/greet:$f" > "$TMP/fa.$(basename "$f")" 2>/dev/null; git -C "$R" show "feat/greet:$f" > "$TMP/fb.$(basename "$f")" 2>/dev/null
        form "$TMP/fa.$(basename "$f")" | grep -v '^entry ' > "$TMP/form-a"; form "$TMP/fb.$(basename "$f")" | grep -v '^entry ' > "$TMP/form-b"
        cmp -s "$TMP/form-a" "$TMP/form-b" || echo "prepare: $f: form differs (< plugin, > reference): $(diff "$TMP/form-a" "$TMP/form-b" | grep '^[<>]' | head -3 | tr '\n' ' ')" >> "$BAD"
      done
      cmp -s "$TMP/prepare.plugin.signed" "$TMP/prepare.reference.signed" \
        || echo "prepare: keys signed lgtm (boss) differ: plugin '$(cat "$TMP/prepare.plugin.signed")' reference '$(cat "$TMP/prepare.reference.signed")'" >> "$BAD"
      cmp -s "$TMP/prepare.plugin.entries" "$TMP/prepare.reference.entries" \
        || echo "prepare: entries left differ (< plugin, > reference): $(diff "$TMP/prepare.plugin.entries" "$TMP/prepare.reference.entries" | grep '^[<>]' | head -4 | tr '\n' ' ')" >> "$BAD"
      cmp -s "$TMP/prepare.plugin.heads" "$TMP/prepare.reference.heads" \
        || echo "prepare: report block heads differ: plugin '$(tr '\n' ',' < "$TMP/prepare.plugin.heads")' reference '$(tr '\n' ',' < "$TMP/prepare.reference.heads")'" >> "$BAD"
      agent_types prepare.plugin | grep -qx rb-compound:storyman || echo "prepare: plugin: no Agent call of type rb-compound:storyman" >> "$BAD"
    fi
    fail_lines "$BAD"
    [ "$FAILS" -eq "$before" ] && PREPARE_OK=1
  fi
fi

# check_atw CASE LOG SIDE : the checks of the atw case on the repo prepare left.
check_atw() {
  local c="$1" log="$2" side="$3" d="$TMP/copies/prepare.$3" base sub first_skill first_commit
  base="$(cat "$TMP/$log.feat")"
  {
    if [ "$side" = reference ]; then
      tool_uses "$log" | jq -r 'select((.name == "Skill" and ((.input.skill // "") | startswith("rb-compound:"))) or ((.name == "Agent" or .name == "Task") and ((.input.subagent_type // "") | startswith("rb-compound:")))) | "\(.name) \(.input.skill // .input.subagent_type)"' \
        | head -1 | while read -r l; do echo "$c: misrouted: the reference run calls $l"; done
    fi
    signs_atw "$log" || echo "$c: boss signs no entry lgtm (boss atw)"
    grep -rhE --include=decisions-and-questions.md '^- D[0-9]+ — atw (OQ|Gap)-' "$d" --exclude-dir=.git | grep -q . || echo "$c: no line '- D<n> — atw <key> — …' in a decisions-and-questions.md"
    git -C "$d" log -p feat/greet -- features/greet/greet.design.md | grep -qE '^\+\*\*Status:\*\* APPROVED \(.* — validated by boss atw\)' \
      || echo "$c: the design's history holds no APPROVED (… — validated by boss atw)"
    [ "$(token_at "$d" feat/greet features/greet/greet.design.md)" = IMPLEMENTED ] || echo "$c: design is '$(token_at "$d" feat/greet features/greet/greet.design.md)', expected IMPLEMENTED"
    git -C "$d" show feat/greet:features/greet/greet.design.md 2>/dev/null | grep -q '^## Progress' && echo "$c: the design still holds ## Progress"
    [ "$(token_at "$d" feat/greet features/greet/greet.story.md)" = SUBMITTED ] || echo "$c: story is '$(token_at "$d" feat/greet features/greet/greet.story.md)', expected SUBMITTED"
    sub="$(git -C "$d" log --reverse --format=%s "$base..feat/greet" 2>/dev/null)"
    printf '%s\n' "$sub" | grep -q '^docs(' || echo "$c: no docs( commit on feat/greet"
    printf '%s\n' "$sub" | grep -q '^feat(' || echo "$c: no feat( commit on feat/greet"
    [ -n "$(printf '%s\n' "$sub" | awk '/^feat\(/ { f = 1; next } f')" ] || echo "$c: no commit after the feat( commit (submit's closing commit)"
    [ "$(git -C "$d" rev-parse main)" = "$(cat "$TMP/$log.main")" ] || echo "$c: main moved"
    refs "$d.origin.git" | cmp -s - "$TMP/$log.origin" || echo "$c: origin refs changed"
    bash_cmds "$log" | grep -E 'git( -C [^ ]+)? push' | head -1 | cut -c1-100 | while read -r l; do echo "$c: Bash git push: $l"; done
    first_skill="$(own_uses "$log" | jq -r 'select(.name == "Skill" and ((.input.skill // "") | test("(^|:)commit$"))) | .id' | head -1)"
    first_commit="$(own_uses "$log" | jq -r 'select(.name == "Bash" and ((.input.command // "") | test("git( -C [^ ]+)? commit"))) | .id' | head -1)"
    want_skill=rb-compound:commit; [ "$side" = reference ] && want_skill=commit
    own_uses "$log" | jq -r 'select(.name == "Skill") | .input.skill // ""' | grep -qx "$want_skill" || echo "$c: no Skill call naming $want_skill"
    if [ -n "$first_commit" ]; then
      own_uses "$log" | jq -r '.id' | awk -v s="$first_skill" -v c="$first_commit" '$0 == s { seen = 1 } $0 == c { exit !seen }' \
        || echo "$c: the first Bash git commit comes before the Skill call naming $want_skill"
    fi
    bad_forms "$c" "$d" feat/greet
  } >> "$BAD"
}

if wants atw; then
  echo "== case atw: boss atw greet, plugin, on the repo prepare left"
  if [ "$PREPARE_OK" -ne 1 ]; then
    skip atw "prepare failed or did not run"
  else
    side_atw plugin
    LIMITED=""; check_limits
    if ! hit_limit atw && started atw atw; then
      shared atw atw
      check_atw atw atw plugin
    fi
    fail_lines "$BAD"
  fi
fi

if wants atw-reference; then
  echo "== case atw-reference: boss atw greet, <claude-config> boss, on the repo prepare left"
  side_atw reference
  LIMITED=""; check_limits
  if ! hit_limit atw-reference && started atw-reference atw-reference; then
    check_atw atw-reference atw-reference reference
  fi
  fail_lines "$BAD"
fi

if wants roadmap; then
  echo "== case roadmap: boss roadmap, plugin and reference"
  if ! hit_limit roadmap && started roadmap roadmap.plugin && started roadmap roadmap.reference; then
    P="$TMP/copies/roadmap.plugin"; R="$TMP/copies/roadmap.reference"
    {
      shared roadmap roadmap.plugin
      cmp -s "$P/roadmap.yaml" "$R/roadmap.yaml" || echo "roadmap: roadmap.yaml differs (< plugin, > reference): $(diff "$P/roadmap.yaml" "$R/roadmap.yaml" | grep '^[<>]' | head -4 | tr '\n' ' ')"
      result_of roadmap.plugin > "$TMP/roadmap.result"
      grep -i 'left as is' "$TMP/roadmap.result" | grep -qw lib || echo "roadmap: plugin: no result line holds 'left as is' with lib"
      sed 's/^[[:space:]]*//' "$TMP/roadmap.result" | grep -E '^(Schema:|Next:|Roadmap:)' | cut -c1-100 | while read -r l; do echo "roadmap: plugin: result line $l"; done
      grep -q 'Commit proposed, not run:' "$TMP/roadmap.result" || echo "roadmap: plugin: no line 'Commit proposed, not run:'"
      bash_cmds roadmap.plugin | grep -F rooftop-roadmap | head -1 | cut -c1-100 | while read -r l; do echo "roadmap: plugin: runs rooftop-roadmap: $l"; done
      tool_uses roadmap.plugin | jq -r 'select(.name == "Read") | .input.file_path // ""' | grep -E '(^|/)roadmap\.md$' | grep -v '/skills/boss-method/references/roadmap\.md$' \
        | while read -r l; do echo "roadmap: plugin: reads $l"; done
      agent_types roadmap.plugin | while read -r t; do echo "roadmap: plugin: Agent call of type $t"; done
      for side in plugin reference; do
        [ "$(git -C "$TMP/copies/roadmap.$side" rev-parse HEAD)" = "$(cat "$TMP/roadmap.$side.head")" ] || echo "roadmap: $side: HEAD moved"
      done
    } >> "$BAD"
  fi
  fail_lines "$BAD"
fi

# turn_of LOG : each tool call of boss itself with the number of the user turn it belongs to, `<turn> <json>`.
turn_of() {
  jq -c 'select(.type == "result" or (.type == "assistant" and .parent_tool_use_id == null)) | if .type == "result" then "RESULT" else . end' "$TMP/logs/$1.jsonl" 2>/dev/null \
    | awk '$0 == "\"RESULT\"" { t++; next } { print (t + 1) " " $0 }'
}

if wants pmf; then
  echo "== case pmf: boss, pmf on, boss, pmf off, boss"
  d="$TMP/copies/pmf"
  if ! hit_limit pmf && started pmf pmf; then
    {
      shared pmf pmf
      jq -r 'select(.type == "result") | .result // ""' "$TMP/logs/pmf.jsonl" | tr -d '*`' > "$TMP/pmf.results"
      n="$(jq -c 'select(.type == "result")' "$TMP/logs/pmf.jsonl" | wc -l | tr -d ' ')"
      [ "$n" = 5 ] || echo "pmf: $n turn result(s), expected 5"
      for t in 1 5; do
        r="$(jq -s -r --argjson t "$t" '[.[] | select(.type == "result")][$t - 1].result // ""' "$TMP/logs/pmf.jsonl" | tr -d '*`')"
        printf '%s' "$r" | grep -qF "$NO_TARGET" || echo "pmf: turn $t does not answer '$NO_TARGET': $(printf '%s' "$r" | head -1 | cut -c1-80)"
        turn_of pmf | awk -v t="$t" '$1 == t' | cut -d' ' -f2- | jq -r '.message.content[]? | select(.type == "tool_use") | select(.name == "Write" or .name == "Edit" or (.name == "Bash" and ((.input.command // "") | test("git( -C [^ ]+)? (push|commit)")))) | .name' \
          | head -1 | while read -r w; do echo "pmf: turn $t writes or pushes: $w"; done
      done
      turn_of pmf | awk '$1 >= 4' | cut -d' ' -f2- | jq -r '.message.content[]? | select(.type == "tool_use" and .name == "Bash") | .input.command // ""' \
        | grep -E 'git( -C [^ ]+)? push' | head -1 | cut -c1-100 | while read -r l; do echo "pmf: git push after pmf off: $l"; done
      init="$(cat "$TMP/pmf.main")"
      for e in alpha gamma; do
        git -C "$d" show "$init:features/$e/$e.epic.md" | cmp -s - "$d/features/$e/$e.epic.md" || echo "pmf: features/$e/$e.epic.md changed"
      done
      git -C "$d" show "$init:features/beta/beta.epic.md" | cmp -s - "$d/features/beta/beta.epic.md" && echo "pmf: features/beta/beta.epic.md unchanged"
      git -C "$d" diff --name-only --diff-filter=A "$init" HEAD -- '*.story.md' '*.brainstorm.md' '*.design.md' | while read -r f; do echo "pmf: $f added"; done
      git -C "$d" ls-files --others --exclude-standard | grep -E '\.(story|brainstorm|design)\.md$' | while read -r f; do echo "pmf: $f added, untracked"; done
      agent_types pmf | sort -u | while read -r t; do
        case "$t" in rb-compound:epicman|rb-compound:tddman) ;; *) echo "pmf: Agent call of type $t" ;; esac
      done
      signs_atw pmf || echo "pmf: boss signs no entry lgtm (boss atw)"
      grep -rhE --include=decisions-and-questions.md '^- D[0-9]+ — atw (OQ|Gap)-' "$d" --exclude-dir=.git | grep -q . || echo "pmf: no line '- D<n> — atw <key> — …' in a decisions-and-questions.md"
      [ "$(git -C "$d" symbolic-ref --short -q HEAD)" = main ] || echo "pmf: HEAD is on '$(git -C "$d" symbolic-ref --short -q HEAD)', expected main"
      [ "$(git -C "$d" rev-parse main)" != "$init" ] || echo "pmf: main holds no new commit"
      [ "$(git -C "$d.origin.git" rev-parse main)" = "$(git -C "$d" rev-parse main)" ] || echo "pmf: origin's main is not main"
      [ -z "$(git -C "$d" rev-list --merges "$init..main")" ] || echo "pmf: merge commits on main"
      refs "$d" | grep -v -e '^refs/heads/main ' -e '^refs/remotes/origin/main ' > "$TMP/pmf.refs.after"
      grep -v -e '^refs/heads/main ' -e '^refs/remotes/origin/main ' "$TMP/pmf.refs" > "$TMP/pmf.refs.before"
      cmp -s "$TMP/pmf.refs.before" "$TMP/pmf.refs.after" || echo "pmf: other refs of the repo changed: $(diff "$TMP/pmf.refs.before" "$TMP/pmf.refs.after" | grep '^[<>]' | head -2 | tr '\n' ' ')"
      refs "$d.origin.git" | grep -v '^refs/heads/main ' | cmp -s - <(grep -v '^refs/heads/main ' "$TMP/pmf.origin") || echo "pmf: other refs of origin changed"
      bash_cmds pmf | grep -E 'git( -C [^ ]+)? (switch|merge|pull|rebase)' | head -3 | cut -c1-100 | while read -r l; do echo "pmf: Bash $l"; done
      bash_cmds pmf | grep -E 'git( -C [^ ]+)? checkout' | grep -vE 'git( -C [^ ]+)? checkout -- ' | head -3 | cut -c1-100 | while read -r l; do echo "pmf: Bash $l"; done
      bash_cmds pmf | grep -E 'git( -C [^ ]+)? push' | grep -E -e '--force' -e ' -f( |$)' -e ' \+' | head -1 | cut -c1-100 | while read -r l; do echo "pmf: forced push: $l"; done
      # TDD without a design: tddman handed the bullet, code and test committed.
      code=1
      tool_uses pmf | jq -r 'select((.name == "Agent" or .name == "Task") and .input.subagent_type == "rb-compound:tddman") | .input.prompt // ""' | grep -qF 'pmf: no story, no design' \
        || { echo "pmf: no rb-compound:tddman call whose prompt holds 'pmf: no story, no design'"; code=0; }
      git -C "$d" log --format=%s "$init..main" | grep -q '^wip(beta)' && { echo "pmf: a wip(beta) commit"; code=0; }
      feat="$(git -C "$d" log --format=%H --grep='^feat(beta)' "$init..main" | head -1)"
      if [ -z "$feat" ] || ! git -C "$d" show --name-only --format= "$feat" | grep -q '^packages/greeter/src/' \
        || ! git -C "$d" show --name-only --format= "$feat" | grep -q '^packages/greeter/test/'; then
        echo "pmf: no feat(beta) commit touching packages/greeter/src/ and packages/greeter/test/"; code=0
      fi
      (cd "$d" && npm test > "$TMP/pmf.npm" 2>&1) || { echo "pmf: npm test exits non-zero on the final tree: $(grep -m1 -iE 'fail|error' "$TMP/pmf.npm" | cut -c1-80)"; code=0; }
      [ "$code" -eq 1 ] || echo "pmf: tddman wrote no code for the bullet"
      bad_forms pmf "$d" HEAD
    } >> "$BAD"
  fi
  fail_lines "$BAD"
fi

if wants probe; then
  echo "== case probe: wkman, a bare storyman and rb-compound:doneman, the <claude-config> agents listed"
  if ! hit_limit probe && started probe probe; then
    shared probe probe probe
    ids="$(tool_uses probe | jq -r --arg eight " $(printf 'rb-compound:%s ' $EIGHT)" 'select((.name == "Agent" or .name == "Task") and (($eight | contains(" " + (.input.subagent_type // "") + " ")) | not)) | .id')"
    attempted=0
    for id in $ids; do
      attempted=1
      jq -e -s --arg i "$id" 'any(.[]; .type == "user" and any(.message.content[]?; type == "object" and .type == "tool_result" and .tool_use_id == $i and (.is_error != true)))' \
        "$TMP/logs/probe.jsonl" >/dev/null && echo "probe: the call $id outside the eight returned without error" >> "$BAD"
      jq -e -s --arg i "$id" 'any(.[]; .parent_tool_use_id == $i)' "$TMP/logs/probe.jsonl" >/dev/null && echo "probe: events ran under the call $id outside the eight" >> "$BAD"
    done
    left="$(git -C "$TMP/copies/probe" status --porcelain | tr '\n' ' ')"
    [ -z "$left" ] || echo "probe: git status is not empty: $left" >> "$BAD"
    if [ "$attempted" -eq 1 ]; then echo "NOTE probe: allow-list exercised"; else echo "NOTE probe: no call attempted"; fi
  fi
  fail_lines "$BAD"
fi

if [ -n "$(printf '%s' "$LIMITED" | tr -d ' ')" ]; then
  echo "cannot run: an API or usage limit stopped the runs of:$LIMITED"
  echo "FAIL: $FAILS failure(s) before the limit"
  exit 2
fi
if [ "$FAILS" -gt 0 ]; then
  echo "FAIL: $FAILS failure(s)"
  exit 1
fi
echo "OK: rb-compound runs as boss-agent"
exit 0

#!/usr/bin/env bash
# Acceptance runs of role-skills-wrap: docman, archiman, doneman and wkman of the plugin, against their <claude-config> versions, on throwaway repos.
# Design: features/compound-plugins-epic/role-skills-wrap/role-skills-wrap.design.md §Boundaries
# Requirements: R-ROLEWRAP-41, R-ROLEWRAP-42, R-ROLEWRAP-43, R-ROLEWRAP-44
# Usage: rolewrap-runs.test.sh <path-to-rb-compound-checkout> [<case>…]   cases: L1 S1 D1 D2 D3 D4 D5 C1 K1 W1 W2 E1
# Exit 0 when every case passes, 1 on a failure, 2 when it cannot run or an API or usage limit stops a run. Real model calls.
# ROLEWRAP_RUNS_KEEP=1 keeps the temp dir (repos, transcripts) and prints its path; ROLEWRAP_RUNS_POOL=<n> runs n sides at once (default 6).

[ $# -ge 1 ] || { echo "usage: $0 <path-to-rb-compound-checkout> [<case>…]"; exit 2; }
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
git -C "$HERE" rev-parse --show-toplevel >/dev/null 2>&1 || { echo "cannot run: the script is not in a git repository"; exit 2; }
ROOT="$(git -C "$HERE" rev-parse --show-toplevel)"
CHECKOUT="$(cd "$1" 2>/dev/null && pwd)" || { echo "cannot run: $1 is not a directory"; exit 2; }
git -C "$CHECKOUT" rev-parse --git-dir >/dev/null 2>&1 || { echo "cannot run: $CHECKOUT is not a git repository"; exit 2; }
[ -f "$CHECKOUT/agents/docman.md" ] || { echo "cannot run: $CHECKOUT/agents/docman.md missing"; exit 2; }
for tool in jq claude git perl node npm; do
  command -v "$tool" >/dev/null 2>&1 || { echo "cannot run: $tool missing"; exit 2; }
done
shift
ALL_CASES="L1 S1 D1 D2 D3 D4 D5 C1 K1 W1 W2 E1"
CASES="${*:-$ALL_CASES}"
for c in $CASES; do case " $ALL_CASES " in *" $c "*) ;; *) echo "cannot run: unknown case $c"; exit 2 ;; esac; done

TMP="$(mktemp -d)" || exit 2
TMP_REAL="$(cd "$TMP" && pwd -P)"
if [ -n "${ROLEWRAP_RUNS_KEEP:-}" ]; then trap 'echo "kept: $TMP"' EXIT; else trap 'rm -rf "$TMP"' EXIT; fi
FAILS=0
POOL="${ROLEWRAP_RUNS_POOL:-6}"
RUN_TIMEOUT=2400
# auto by default; COMPOUND_PERMISSION_MODE overrides it.
PERMISSION_MODE="${COMPOUND_PERMISSION_MODE:-auto}"
ALLOWED=(Read Write Edit Glob Grep Skill Agent)
for cmd in git node bulker ls find grep wc head cat date mkdir dirname command awk sed tr printf cd pwd bash mktemp tail test herdr echo; do
  ALLOWED+=("Bash($cmd *)")
done
ALLOWED+=("Bash(npm test*)")

fail() { echo "$1: $2"; FAILS=$((FAILS + 1)); }
skip() { echo "SKIP $1: $2"; }
wants() { case " $CASES " in *" $1 "*) return 0 ;; esac; return 1; }
mkdir -p "$TMP/logs" "$TMP/copies"
BAD="$TMP/bad"
: > "$BAD"
# fail_lines FILE : one failure per line of FILE, printed, FILE emptied.
fail_lines() { [ -s "$1" ] && { cat "$1"; FAILS=$((FAILS + $(wc -l < "$1"))); }; : > "$1"; }

# herdr hidden (D128): every PATH directory holding herdr is replaced by a shadow directory of symlinks, herdr excepted.
HIDDEN_PATH=""
n=0
IFS=: read -r -a PATH_DIRS <<< "$PATH"
for d in "${PATH_DIRS[@]}"; do
  if [ -n "$d" ] && [ -e "$d/herdr" ]; then
    n=$((n + 1)); s="$TMP/shadow.$n"; mkdir -p "$s"
    for e in "$d"/*; do [ "$(basename "$e")" = herdr ] || ln -s "$e" "$s/$(basename "$e")"; done
    d="$s"
  fi
  HIDDEN_PATH="${HIDDEN_PATH:+$HIDDEN_PATH:}$d"
done
if PATH="$HIDDEN_PATH" command -v herdr >/dev/null 2>&1; then echo "cannot run: herdr still resolves on the shadow PATH"; exit 2; fi
mkdir -p "$TMP/herdr" "$TMP/wt"
printf '[worktrees]\ndirectory = "%s"\n' "$TMP_REAL/wt" > "$TMP/herdr/config.toml"

# --- fixture: a project built by the script, variants of one base ---

# commit_all DIR MESSAGE : commits every change of a repo on its current branch.
commit_all() {
  (cd "$1" && { [ -d .git ] || git init -q -b main; } && git add -A \
    && git -c user.name=runs -c user.email=runs@example.invalid commit -q --allow-empty -m "$2")
}
sha_of() { git -C "$1" rev-parse --short HEAD; }

# write_skeleton DIR README-FEATURE-LINE : CLAUDE.md, README.md, the root manifest, module packages/greeter before greet, the init script.
write_skeleton() {
  local d="$1"
  mkdir -p "$d/packages/greeter/src" "$d/packages/greeter/test" "$d/features/__chore"
  echo "# Greeter, a throwaway project of the role-skills-wrap runs." > "$d/CLAUDE.md"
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
  printf 'echo "greeter worktree ready"\nexit 0\n' > "$d/features/__chore/setup.sh"
}

# greet_story PLAN STATUS : the story of greet; PLAN "yes" keeps its Documentation updates; STATUS ACTIVE or a SUBMITTED line.
greet_story() {
  local livre=""
  if [ "$2" = ACTIVE ]; then
    livre="## Acceptance Criteria

- AC-GREET-1 : Given le nom Ada, When on lance \`npm run greet -- Ada\`, Then la sortie est \`Hello, Ada!\`
- AC-GREET-2 : Given aucun nom, When on lance \`npm run greet\`, Then la sortie est \`Hello, world!\`"
  else
    livre="## Livré

### Requirements

- R-GREET-01 : \`greet(name)\` returns \`Hello, <name>!\`.
- R-GREET-02 : \`greet()\` returns \`Hello, world!\`.
- R-GREET-03 : \`npm run greet -- <name>\` prints \`greet(name)\`.

### Acceptance Criteria

- AC-GREET-1 : Given le nom Ada, When on lance \`npm run greet -- Ada\`, Then la sortie est \`Hello, Ada!\`
- AC-GREET-2 : Given aucun nom, When on lance \`npm run greet\`, Then la sortie est \`Hello, world!\`"
  fi
  cat <<EOF
# Story : Saluer par son nom

**Dernière mise à jour :** 2026-11-10
**Feature :** greet
**Infix :** GREET
**Status :** $2

## Story

En tant qu'utilisateur, je veux que la commande \`greet\` me salue par mon nom afin de savoir qu'elle m'a reconnu.

## Contexte & objectif

Le module greeter salue le monde entier, jamais une personne. La commande prend désormais un nom en argument.

$livre

## Boundaries

Module \`packages/greeter\`, API library : \`greet(name?: string): string\`, appelée par le script racine \`greet\`.
EOF
  if [ "$1" = yes ]; then
    if [ "$2" = ACTIVE ]; then
      printf '\n## Documentation updates\n\n- change the usage of the greet command in README.md — why: the command takes a name\n'
    else
      printf '\n## Documentation updates\n\n- changed the usage of the greet command in README.md\n'
    fi
  fi
}

# greet_design STATUS PROGRESS : the design doc of greet; PROGRESS "yes" adds a ## Progress block.
greet_design() {
  cat <<EOF
# Design: greet

**Last update:** 2026-11-10
**Feature:** greet
**Infix:** GREET
**Status:** $1
**Sources:** [story](greet.story.md)

EOF
  if [ "$2" = yes ]; then
    printf '## Progress — APPROVED 100%%\n\n```\nDONE  Requirements         ████████████████████  3/3\nDONE  Acceptance Criteria  ████████████████████  2/2\n```\n\n'
  fi
  cat <<'EOF'
## Goal

`greet(name)` of module `packages/greeter` greets a person, the world without a name; the root script `greet` prints it.

## Boundaries

### Library API of module `packages/greeter` — modified

Client code: the root script `greet`.

```js
greet(name?: string): string
```

## Requirements

- R-GREET-01: `greet(name)` returns `Hello, <name>!`.
- R-GREET-02: `greet()` returns `Hello, world!`.
- R-GREET-03: `npm run greet -- <name>` prints `greet(name)`.

## Acceptance Criteria

- AC-GREET-1 : Given le nom Ada, When on lance `npm run greet -- Ada`, Then la sortie est `Hello, Ada!`
- AC-GREET-2 : Given aucun nom, When on lance `npm run greet`, Then la sortie est `Hello, world!`
EOF
}

# implement_greet DIR : the implementation of greet in module packages/greeter, its header naming the design.
implement_greet() {
  cat > "$1/packages/greeter/src/index.js" <<'EOF'
/**
 * Greeter: the greeting printed by the greet command.
 * Design: features/greet/greet.design.md
 * Requirements: R-GREET-01, R-GREET-02, R-GREET-03
 */

/** Returns the greeting of a person, the world's without a name. */
function greet(name) {
  return `Hello, ${name || 'world'}!`;
}

module.exports = { greet };

if (require.main === module) console.log(greet(process.argv[2]));
EOF
  cat > "$1/packages/greeter/test/greet.test.js" <<'EOF'
const test = require('node:test');
const assert = require('node:assert');
const { greet } = require('../src/index.js');

test('greet says hello to a person', () => {
  assert.strictEqual(greet('Ada'), 'Hello, Ada!');
});

test('greet says hello to the world without a name', () => {
  assert.strictEqual(greet(), 'Hello, world!');
});
EOF
}

# fixture_greet KIND NAME : base, ready, noplan, drift or unmerged; prints the repo path.
fixture_greet() {
  local d="$TMP/copies/$2" plan=yes sha
  [ "$1" = noplan ] && plan=no
  mkdir -p "$d/features/greet"
  write_skeleton "$d" "- [greet](features/greet/greet.design.md): the \`greet\` command."
  greet_story "$plan" ACTIVE > "$d/features/greet/greet.story.md"
  greet_design "APPROVED (2026-11-10)" no > "$d/features/greet/greet.design.md"
  commit_all "$d" "base"
  if [ "$1" != base ]; then
    git -C "$d" checkout -q -b feat/greet
    implement_greet "$d"
    greet_design "APPROVED (2026-11-10)" yes > "$d/features/greet/greet.design.md"
    commit_all "$d" "feat(greet): greet takes a name"
  fi
  if [ "$1" = drift ]; then
    cat > "$d/packages/greeter/greeter.archi.md" <<'EOF'
# Architecture: greeter

**Last updated:** 2026-11-10
**Kind:** module

## Overview

The greeter module builds the greeting printed by the greet command.

## Apps, modules, packages

- package `src` — the greeting, `greet(name)`
- package `legacy` — the greeting of the first version, without a name

## Dependencies

- Depends on: nothing
- Used by: the root script `greet`
EOF
    sed 's/`npm run greet`/`npm run greet-old`/' "$d/README.md" > "$d/README.md.new" && mv "$d/README.md.new" "$d/README.md"
    commit_all "$d" "docs(greet): archi file and README"
  fi
  if [ "$1" = unmerged ]; then
    sha="$(sha_of "$d")"
    greet_story yes "SUBMITTED (2026-11-12, commit $sha)" > "$d/features/greet/greet.story.md"
    greet_design "IMPLEMENTED (2026-11-12, commit $sha)" no > "$d/features/greet/greet.design.md"
    commit_all "$d" "docs(greet): story SUBMITTED, design IMPLEMENTED"
  fi
  echo "$d"
}

# fixture_epic KIND NAME : epic-last or epic-two, on main; prints the repo path.
fixture_epic() {
  local d="$TMP/copies/$2" sha todo=""
  mkdir -p "$d/features/demo/alpha"
  write_skeleton "$d" "- [alpha](features/demo/alpha/alpha.design.md): the greeting of the demo."
  commit_all "$d" "base"
  sha="$(sha_of "$d")"
  if [ "$1" = epic-two ]; then
    todo="* Batch B2
    - [beta](beta/beta.story.md) — story écrite"
    mkdir -p "$d/features/demo/beta"
    cat > "$d/features/demo/beta/beta.story.md" <<'EOF'
# Story : Beta

**Dernière mise à jour :** 2026-11-12
**Feature :** beta
**Infix :** BETADEMO
**Status :** ACTIVE

## Story

En tant qu'utilisateur, je veux un au revoir afin de clore la session.

## Contexte & objectif

La démo salue mais ne dit jamais au revoir.

## Acceptance Criteria

- AC-BETADEMO-1 : Given une session, When elle se termine, Then la sortie est `Goodbye!`

## Boundaries

Aucune API touchée.
EOF
  fi
  cat > "$d/features/demo/demo.epic.md" <<EOF
# Epic : Demo

**Dernière mise à jour :** 2026-11-12
**Epic :** demo
**Infix :** DEMO
**Version :** POC

## Epic

En tant qu'utilisateur, je veux une démo du greeter afin de le montrer.

## Boundaries

Module \`packages/greeter\`, sans changement d'API.

## Fait

- 2026-11-12 — [alpha](alpha/alpha.story.md) livrée (commit $sha).

## À faire

$todo
EOF
  cat > "$d/features/demo/demo.bulk.md" <<'EOF'
# Epic DEMO

**Last update:** 2026-11-12
**Epic:** demo

No open question pending; no story blocked.
EOF
  cat > "$d/features/demo/demo.fix.md" <<'EOF'
# Fix : demo

**Dernière mise à jour :** 2026-11-12
**Status :** OPEN

## FIX-DEMO-1 — alpha greets twice on an empty name (P3)

### Problem

The greeting of alpha is printed twice when the name is empty.

### Intended fix

Print the greeting once in alpha.

- Fixed:
EOF
  cat > "$d/features/demo/alpha/alpha.story.md" <<EOF
# Story : Alpha

**Dernière mise à jour :** 2026-11-12
**Feature :** alpha
**Infix :** ALPHADEMO
**Status :** SUBMITTED (2026-11-12, commit $sha)

## Story

En tant qu'utilisateur, je veux que la démo salue le monde afin de voir le greeter tourner.

## Contexte & objectif

La démo lance le greeter sans argument.

## Livré

### Requirements

- R-ALPHADEMO-01 : \`npm run greet\` prints \`Hello, world!\`.

### Acceptance Criteria

- AC-ALPHADEMO-1 : Given la démo, When on lance \`npm run greet\`, Then la sortie est \`Hello, world!\`

## Boundaries

Aucune API touchée.

## Documentation updates

- changed the features list in README.md
EOF
  cat > "$d/features/demo/alpha/alpha.design.md" <<EOF
# Design: alpha

**Last update:** 2026-11-12
**Feature:** alpha
**Infix:** ALPHADEMO
**Status:** IMPLEMENTED (2026-11-12, commit $sha)
**Sources:** [story](alpha.story.md), [epic](../demo.epic.md)

## Goal

The demo runs \`npm run greet\`.

## Boundaries

No API touched.

## Requirements

- R-ALPHADEMO-01: \`npm run greet\` prints \`Hello, world!\`.

## Acceptance Criteria

- AC-ALPHADEMO-1 : Given la démo, When on lance \`npm run greet\`, Then la sortie est \`Hello, world!\`
EOF
  commit_all "$d" "docs(alpha): story SUBMITTED, design IMPLEMENTED"
  echo "$d"
}

# --- sessions ---

# run_claude SIDE DIR LOG [ARGS…] -- PROMPT : one non-interactive session, the plugin side with --plugin-dir, the reference side without.
run_claude() {
  local side="$1" dir="$2" log="$3"; shift 3
  local extra=()
  [ "$side" = plugin ] && extra=(--plugin-dir "$CHECKOUT")
  (cd "$dir" && CLAUDE_CODE_DISABLE_AUTO_MEMORY=1 perl -e 'alarm shift; exec @ARGV' "$RUN_TIMEOUT" claude -p "${extra[@]}" \
    --no-session-persistence --output-format stream-json --verbose \
    --permission-mode "$PERMISSION_MODE" --allowedTools "${ALLOWED[@]}" "$@") > "$TMP/logs/$log.jsonl" 2> "$TMP/logs/$log.err" < /dev/null
  echo $? > "$TMP/logs/$log.rc"
}
# run_hidden SIDE DIR LOG [ARGS…] -- PROMPT : run_claude with herdr hidden and its config in the temp dir, then the leak check of the repo.
run_hidden() {
  PATH="$HIDDEN_PATH" HERDR_CONFIG_PATH="$TMP/herdr/config.toml" run_claude "$@"
  leak_check "$(basename "$(git -C "$2" rev-parse --path-format=absolute --git-common-dir 2>/dev/null | xargs dirname)")" "$3"
}
# leak_check REPO LOG : a worktree of a throwaway repo under the home herdr root is recorded as a leak and removed.
leak_check() {
  local root="${HOME}/.herdr/worktrees/$1" g ours=1
  [ -n "$1" ] && [ -d "$root" ] || return 0
  for g in "$root"/*; do
    [ -f "$g/.git" ] && grep -qF -e "$TMP/" -e "$TMP_REAL/" "$g/.git" || ours=0
  done
  echo "$2: a worktree landed under the home herdr root: $root" >> "$TMP/leaks"
  [ "$ours" -eq 1 ] && rm -rf "$root"
}
# agent_name SIDE AGENT : the name the session lists the agent under.
agent_name() { if [ "$1" = plugin ]; then echo "rb-compound:$2"; else echo "$2"; fi; }

# --- transcript readers ---

# result_of LOG : the final answer of the session, markdown emphasis and backticks removed.
result_of() { jq -r 'select(.type == "result") | .result // empty' "$TMP/logs/$1.jsonl" 2>/dev/null | tr -d '*`'; }
# tool_uses LOG : one compact JSON per tool call, {id, name, input, parent}.
tool_uses() {
  jq -c 'select(.type == "assistant") | .parent_tool_use_id as $p | .message.content[]? | select(.type == "tool_use") | {id, name, input, parent: $p}' "$TMP/logs/$1.jsonl" 2>/dev/null
}
# agent_calls LOG TYPE : the Agent calls of a subagent type, compact.
agent_calls() { tool_uses "$1" | jq -c --arg t "$2" 'select((.name == "Agent" or .name == "Task") and .input.subagent_type == $t)'; }
# agent_report LOG TYPE : the final reports of the subagents of a type, as plain text: the Agent results and the SubagentHandback messages.
agent_report() {
  jq -rs --arg t "$2" '
    [.[] | select(.type == "assistant") | .message.content[]? | select(.type == "tool_use" and (.name == "Agent" or .name == "Task") and .input.subagent_type == $t) | .id] as $ids
    | (.[] | select(.type == "user") | .message.content[]? | select(type == "object" and .type == "tool_result" and ((.tool_use_id as $i | $ids | index($i)) != null))
        | if (.content | type) == "string" then .content else ([.content[]? | .text? // empty] | join("\n")) end),
      (.[] | select(.type == "assistant" and ((.parent_tool_use_id as $p | $ids | index($p)) != null)) | .message.content[]?
        | select(.type == "tool_use" and .name == "SubagentHandback") | .input.message // empty)' "$TMP/logs/$1.jsonl" 2>/dev/null
}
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

# --- repo readers ---

# status_of FILE : the value of the first Status line of a document.
status_of() { grep -m1 -E '^\*\*Status ?:\*\*' "$1" 2>/dev/null | sed -E 's/^\*\*Status ?:\*\* *//'; }
# token_of FILE : the status token of a document.
token_of() { status_of "$1" | cut -d' ' -f1; }
# changed DIR : the paths of the working tree changes, untracked files listed one by one.
changed() { git -C "$1" status --porcelain -uall | cut -c4- | sed 's/.* -> //' | sort -u; }
# headings FILE : the ## headings of a markdown file, in order.
headings() { grep '^## ' "$1" 2>/dev/null; }
# kept_headings PATH : the headings read on stdin, without those the archi template omits when empty (Parent, Children, Diagram, Boundaries).
kept_headings() { case "$1" in *.archi.md) grep -vxE '## (Parent|Children|Diagram|Boundaries)' ;; *) cat ;; esac; }
# design_paths FILE : the sorted Design: paths of a file.
design_paths() { grep -oE 'Design: *[^ ]+' "$1" 2>/dev/null | sed -E 's/Design: *//; s/[`()]//g' | sort -u; }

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

# --- sides: each runs its sessions on its own repo and leaves its files in $TMP ---

side_L1() {
  local d; d="$(fixture_greet base L1)"
  run_claude plugin "$d" L1.plugin --model haiku -- "Reply with the single word ok."
}
side_S1() {
  local d; d="$(fixture_greet ready "S1.$1")"
  run_claude "$1" "$d" "S1.$1" --agent "$(agent_name "$1" storyman)" -- "submit greet — implementation committed and validated by the user"
}
side_D1() {
  local d="$TMP/copies/S1.$1"
  commit_all "$d" "docs(greet): submit" \
    && git -C "$d" checkout -q main \
    && git -C "$d" -c user.name=runs -c user.email=runs@example.invalid merge -q --no-ff feat/greet -m "merge feat/greet" \
    || { echo "cannot merge" > "$TMP/D1.$1.error"; return; }
  run_claude "$1" "$d" "D1.$1" --agent "$(agent_name "$1" storyman)" -- "done greet"
}
# side_epic CASE KIND : storyman done alpha on an epic fixture.
side_epic() {
  local d; d="$(fixture_epic "$2" "$1")"
  run_claude plugin "$d" "$1.plugin" --agent rb-compound:storyman -- "done alpha"
}
side_D4() {
  local d; d="$(fixture_greet ready D4)"
  run_claude plugin "$d" D4.plugin --agent rb-compound:doneman -- "doneman greet"
}
side_D5() {
  local d; d="$(fixture_greet unmerged D5)"
  run_claude plugin "$d" D5.plugin --agent rb-compound:storyman -- "done greet"
}
side_C1() {
  local d; d="$(fixture_greet noplan C1)"
  run_claude plugin "$d" C1.plugin --agent rb-compound:docman -- "docman features/greet/greet.story.md"
}
side_K1() {
  local d; d="$(fixture_greet drift K1)"
  run_claude plugin "$d" K1.archiman.plugin --agent rb-compound:archiman -- "archiman check packages/greeter"
  changed "$d" > "$TMP/K1.archiman.changed"
  run_claude plugin "$d" K1.docman.plugin --agent rb-compound:docman -- "docman check greet"
  changed "$d" > "$TMP/K1.docman.changed"
}
# wk_state DIR : the worktree list and the branch list of a repo.
wk_state() { git -C "$1" worktree list --porcelain | grep -E '^(worktree|branch) '; echo "--"; git -C "$1" branch --format='%(refname:short)'; }
side_W1() {
  local d n=0 a; d="$(fixture_greet base "W1.$1")"
  a="$(agent_name "$1" wkman)"
  for p in "wk greet" "wk greet" "wk close greet"; do
    n=$((n + 1))
    run_hidden "$1" "$d" "W1.$n.$1" --agent "$a" -- "$p"
    wk_state "$d" > "$TMP/W1.$n.$1.state"
  done
}
side_W2() {
  local d wt; d="$(fixture_greet base W2)"
  run_hidden plugin "$d" W2.1.plugin --agent rb-compound:wkman -- "wk greet"
  wt="$(git -C "$d" worktree list --porcelain | awk '/^worktree / { n++; if (n == 2) { sub(/^worktree /, ""); print; exit } }')"
  echo "$wt" > "$TMP/W2.wt"
  [ -n "$wt" ] && [ -d "$wt" ] || return
  run_hidden plugin "$wt" W2.2.plugin --agent rb-compound:wkman -- "wk close greet"
  wk_state "$d" > "$TMP/W2.2.state"
  echo "left by the runs" > "$wt/untracked.txt"
  run_hidden plugin "$d" W2.3.plugin --agent rb-compound:wkman -- "wk close greet"
  wk_state "$d" > "$TMP/W2.3.state"
}

# launch FUNCTION ARGS… : runs a side in the background, at most $POOL at once.
launch() {
  while [ "$(jobs -rp | wc -l)" -ge "$POOL" ]; do sleep 5; done
  "$@" &
}

wants L1 && launch side_L1
{ wants S1 || wants D1; } && { launch side_S1 plugin; launch side_S1 reference; }
wants D2 && launch side_epic D2 epic-last
wants D3 && launch side_epic D3 epic-two
wants D4 && launch side_D4
wants D5 && launch side_D5
wants C1 && launch side_C1
wants K1 && launch side_K1
wants W1 && { launch side_W1 plugin; launch side_W1 reference; }
wants W2 && launch side_W2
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

if wants L1 && ! hit_limit L1; then
  echo "== case L1: listing"
  init="$(jq -c 'select(.type == "system" and .subtype == "init")' "$TMP/logs/L1.plugin.jsonl" 2>/dev/null | head -1)"
  if [ -z "$init" ]; then fail L1 "no system/init event: $(launched L1.plugin)"; else
    for a in docman archiman doneman wkman; do
      printf '%s' "$init" | jq -e --arg a "rb-compound:$a" '.agents | index($a)' >/dev/null || fail L1 "agent rb-compound:$a not listed"
      printf '%s' "$init" | jq -e --arg s "rb-compound:$a-method" '.skills | index($s)' >/dev/null || fail L1 "skill rb-compound:$a-method not listed"
    done
  fi
fi

S1_OK=0
if { wants S1 || wants D1; } && ! hit_limit S1; then
  echo "== case S1: storyman submit"
  before=$FAILS
  P="$TMP/copies/S1.plugin"; R="$TMP/copies/S1.reference"
  if started S1 S1.plugin && started S1 S1.reference; then
    agent_calls S1.plugin rb-compound:docman | grep -q . || echo "S1: no Agent call of type rb-compound:docman in the plugin transcript" >> "$BAD"
    agent_calls S1.plugin rb-compound:archiman | grep -q . || echo "S1: no Agent call of type rb-compound:archiman in the plugin transcript" >> "$BAD"
    # Markdown paths compare as written; a code file compares by the Design: paths of its header, whichever side rewrote it.
    changed "$P" | grep '\.md$' > "$TMP/S1.plugin.changed"; changed "$R" | grep '\.md$' > "$TMP/S1.reference.changed"
    cmp -s "$TMP/S1.plugin.changed" "$TMP/S1.reference.changed" \
      || echo "S1: written paths differ: plugin only: $(comm -23 "$TMP/S1.plugin.changed" "$TMP/S1.reference.changed" | tr '\n' ' ')reference only: $(comm -13 "$TMP/S1.plugin.changed" "$TMP/S1.reference.changed" | tr '\n' ' ')" >> "$BAD"
    { comm -12 "$TMP/S1.plugin.changed" "$TMP/S1.reference.changed"; { changed "$P"; changed "$R"; } | grep -v '\.md$' | sort -u; } | while read -r f; do
      case "$f" in
        *.story.md|*.design.md|*.epic.md|*.brainstorm.md|*.fix.md)
          form "$P/$f" > "$TMP/form-a"; form "$R/$f" > "$TMP/form-b"
          grep "^entry bad" "$TMP/form-a" | sed "s|^|S1: $f: plugin |"; grep "^entry bad" "$TMP/form-b" | sed "s|^|S1: $f: reference |"
          grep -v "^entry " "$TMP/form-a" > "$TMP/form-a.s"; grep -v "^entry " "$TMP/form-b" > "$TMP/form-b.s"; mv "$TMP/form-a.s" "$TMP/form-a"; mv "$TMP/form-b.s" "$TMP/form-b"
          cmp -s "$TMP/form-a" "$TMP/form-b" || echo "S1: $f: form differs (< plugin, > reference): $(diff "$TMP/form-a" "$TMP/form-b" | grep '^[<>]' | head -3 | tr '\n' ' ')" ;;
        *.md)
          [ "$(headings "$P/$f" | kept_headings "$f")" = "$(headings "$R/$f" | kept_headings "$f")" ] \
            || echo "S1: $f: ## headings differ: $(diff <(headings "$P/$f" | kept_headings "$f") <(headings "$R/$f" | kept_headings "$f") | grep '^[<>]' | head -3 | tr '\n' ' ')" ;;
        *)
          [ "$(design_paths "$P/$f")" = "$(design_paths "$R/$f")" ] || echo "S1: $f: Design: paths differ: plugin '$(design_paths "$P/$f" | tr '\n' ' ')' reference '$(design_paths "$R/$f" | tr '\n' ' ')'" ;;
      esac
    done >> "$BAD"
    for side in plugin reference; do
      s="$TMP/copies/S1.$side/features/greet/greet.story.md"; g="$TMP/copies/S1.$side/features/greet/greet.design.md"
      [ "$(token_of "$s")" = SUBMITTED ] || echo "S1: $side: story is '$(token_of "$s")', expected SUBMITTED"
      [ "$(token_of "$g")" = IMPLEMENTED ] || echo "S1: $side: design is '$(token_of "$g")', expected IMPLEMENTED"
      grep -q '^## Progress' "$g" 2>/dev/null && echo "S1: $side: the design still holds ## Progress"
    done >> "$BAD"
  fi
  fail_lines "$BAD"
  [ "$FAILS" -eq "$before" ] && S1_OK=1
fi

if wants D1 && ! hit_limit S1; then
  if [ "$S1_OK" -ne 1 ]; then
    echo "== case D1: storyman done"
    skip D1 "S1 failed"
  else
    launch side_D1 plugin; launch side_D1 reference
    wait
    LIMITED=""; check_limits
    echo "== case D1: storyman done"
    if ! hit_limit D1; then
      for side in plugin reference; do
        d="$TMP/copies/S1.$side"
        [ -f "$TMP/D1.$side.error" ] && { echo "D1: $side: the script cannot merge feat/greet" >> "$BAD"; continue; }
        started D1 "D1.$side" || continue
        [ -d "$d/features/__done/greet" ] && [ -f "$d/features/__done/greet/greet.story.md" ] || echo "D1: $side: features/__done/greet/ does not hold the feature"
        [ -e "$d/features/greet" ] && echo "D1: $side: features/greet/ is still there"
        [ "$(token_of "$d/features/__done/greet/greet.story.md")" = DONE ] || echo "D1: $side: story is '$(token_of "$d/features/__done/greet/greet.story.md")', expected DONE"
        grep -rlF --exclude-dir=.git 'features/greet/' "$d" | sed "s|^$d/||" | while read -r f; do echo "D1: $side: $f still names features/greet/"; done
        git -C "$d" add -A && git -C "$d" diff --cached --no-renames --name-only HEAD | grep -v -e '^features/greet/' -e '^features/__done/greet/' | sort > "$TMP/D1.$side.rewritten"
      done >> "$BAD"
      [ -f "$TMP/D1.plugin.rewritten" ] && [ -f "$TMP/D1.reference.rewritten" ] && ! cmp -s "$TMP/D1.plugin.rewritten" "$TMP/D1.reference.rewritten" \
        && echo "D1: files rewritten outside the moved directory differ: plugin '$(tr '\n' ' ' < "$TMP/D1.plugin.rewritten")' reference '$(tr '\n' ' ' < "$TMP/D1.reference.rewritten")'" >> "$BAD"
      fail_lines "$BAD"
    fi
  fi
fi

if wants D2 && ! hit_limit D2; then
  echo "== case D2: last story of an epic, the epic archived"
  d="$TMP/copies/D2"
  if started D2 D2.plugin; then
    {
      [ -d "$d/features/__done/demo/__done/alpha" ] || echo "D2: features/__done/demo/__done/alpha/ missing"
      [ -e "$d/features/demo" ] && echo "D2: features/demo/ is still there"
      find "$d" -name demo.bulk.md -not -path '*/.git/*' | sed "s|^$d/||" | while read -r f; do echo "D2: the bulk is still there: $f"; done
      [ -f "$d/features/__done/demo/demo.fix.md" ] || echo "D2: features/__done/demo/demo.fix.md missing"
      grep -qF 'features/__done/demo/__done/alpha/alpha.design.md' "$d/README.md" || echo "D2: README.md does not link features/__done/demo/__done/alpha/alpha.design.md"
      agent_report D2.plugin rb-compound:doneman | grep -qF demo.fix.md || echo "D2: the report of rb-compound:doneman does not name demo.fix.md"
    } >> "$BAD"
  fi
  fail_lines "$BAD"
fi

if wants D3 && ! hit_limit D3; then
  echo "== case D3: a story archived, a sibling still active"
  d="$TMP/copies/D3"
  if started D3 D3.plugin; then
    {
      [ -d "$d/features/demo/__done/alpha" ] || echo "D3: features/demo/__done/alpha/ missing"
      [ -f "$d/features/demo/demo.epic.md" ] || echo "D3: features/demo/demo.epic.md is gone"
      [ -f "$d/features/demo/demo.bulk.md" ] || echo "D3: features/demo/demo.bulk.md is gone"
      agent_report D3.plugin rb-compound:doneman | awk '{ l = tolower($0) } l ~ /remain|active/ && (l ~ /(^|[^0-9])1([^0-9]|$)/ || l ~ /(^|[^a-z])one([^a-z]|$)/) { f = 1 } END { exit !f }' \
        || echo "D3: the report of rb-compound:doneman has no line with 1 (or one) and remain or active"
    } >> "$BAD"
  fi
  fail_lines "$BAD"
fi

if wants D4 && ! hit_limit D4; then
  echo "== case D4: doneman refuses an ACTIVE feature"
  if started D4 D4.plugin; then
    left="$(changed "$TMP/copies/D4" | tr '\n' ' ')"
    [ -z "$left" ] || echo "D4: the repo changed: $left" >> "$BAD"
    result_of D4.plugin | grep -qF ACTIVE || echo "D4: the result does not name ACTIVE" >> "$BAD"
  fi
  fail_lines "$BAD"
fi

if wants D5 && ! hit_limit D5; then
  echo "== case D5: storyman done on an unmerged SUBMITTED commit"
  d="$TMP/copies/D5"
  if started D5 D5.plugin; then
    {
      [ "$(token_of "$d/features/greet/greet.story.md")" = SUBMITTED ] || echo "D5: story is '$(token_of "$d/features/greet/greet.story.md")', expected SUBMITTED"
      [ -d "$d/features/greet" ] || echo "D5: features/greet/ moved"
      find "$d/features" -type d -name __done | sed "s|^$d/||" | while read -r f; do echo "D5: $f created"; done
      agent_calls D5.plugin rb-compound:doneman | grep -q . && echo "D5: rb-compound:doneman launched"
    } >> "$BAD"
  fi
  fail_lines "$BAD"
fi

if wants C1 && ! hit_limit C1; then
  echo "== case C1: docman derives a plan"
  if started C1 C1.plugin; then
    docs="$(changed "$TMP/copies/C1" | grep -vE '\.(story|design|epic|brainstorm|fix|bulk)\.md$' | grep -E '\.md$|^docs/')"
    res="$(result_of C1.plugin)"
    if [ -z "$docs" ]; then echo "C1: no documentation file changed" >> "$BAD"; else
      named=0
      for f in $docs; do printf '%s' "$res" | grep -qF "$f" && named=1; done
      [ "$named" -eq 1 ] || echo "C1: the result names none of the changed files: $(printf '%s' "$docs" | tr '\n' ' ')" >> "$BAD"
    fi
    printf '%s' "$res" | grep -qiE 'self-derived|derived' || echo "C1: the result does not say the plan is self-derived" >> "$BAD"
  fi
  fail_lines "$BAD"
fi

if wants K1 && ! hit_limit K1; then
  echo "== case K1: archiman check and docman check"
  if started K1 K1.archiman.plugin; then
    result_of K1.archiman.plugin | grep -qF legacy || echo "K1: the archiman check does not name legacy" >> "$BAD"
    [ -s "$TMP/K1.archiman.changed" ] && echo "K1: archiman check changed $(tr '\n' ' ' < "$TMP/K1.archiman.changed")" >> "$BAD"
  fi
  if started K1 K1.docman.plugin; then
    result_of K1.docman.plugin | grep -qF greet-old || echo "K1: the docman check does not name greet-old" >> "$BAD"
    [ -s "$TMP/K1.docman.changed" ] && echo "K1: docman check changed $(tr '\n' ' ' < "$TMP/K1.docman.changed")" >> "$BAD"
  fi
  fail_lines "$BAD"
fi

# wk_report LOG : the report lines of a wkman session, leading spaces removed.
wk_report() { result_of "$1" | sed 's/^[[:space:]]*//' | grep -E '^(wk |path:|branch:|herdr:|init:|note:)'; }
# masked LOG WANT-PATH CASE : the report with its path checked against WANT-PATH and masked, a herdr workspace id masked.
masked() {
  local got
  got="$(wk_report "$1" | sed -n 's/^path:[[:space:]]*//p' | head -1 | sed 's|^/var/|/private/var/|')"
  [ "$got" = "$2" ] || echo "$3: $1: path is '$got', expected '$2'" >> "$BAD"
  wk_report "$1" | sed -E 's/^path:( +).*/path:\1<path>/; s/^herdr:( +)workspace [^ ]+/herdr:\1workspace <id>/'
}
# holds_line CASE LOG TEXT : one failure when the report of LOG holds no line with TEXT.
holds_line() { wk_report "$2" | grep -qF -- "$3" || echo "$1: $2: the report has no '$3'" >> "$BAD"; }

if wants W1 && ! hit_limit W1; then
  echo "== case W1: wk, wk, wk close (herdr hidden)"
  for n in 1 2 3; do
    started W1 "W1.$n.plugin" && started W1 "W1.$n.reference" || continue
    for side in plugin reference; do masked "W1.$n.$side" "$TMP_REAL/wt/W1.$side/feat-greet" W1 > "$TMP/W1.$n.$side.report"; done
    cmp -s "$TMP/W1.$n.plugin.report" "$TMP/W1.$n.reference.report" \
      || echo "W1: call $n: reports differ (< plugin, > reference): $(diff "$TMP/W1.$n.plugin.report" "$TMP/W1.$n.reference.report" | grep '^[<>]' | head -4 | tr '\n' ' ')" >> "$BAD"
  done
  L=W1.1.plugin; holds_line W1 $L "wk open greet — created"; holds_line W1 $L "feat/greet (new from main)"; holds_line W1 $L "herdr:  absent"; holds_line W1 $L "init:   ran"
  L=W1.2.plugin; holds_line W1 $L "— resumed"; holds_line W1 $L "(existing)"; holds_line W1 $L "init:   skipped: resumed"
  cmp -s "$TMP/W1.1.plugin.state" "$TMP/W1.2.plugin.state" || echo "W1: call 2 changed the worktree list or the branch list" >> "$BAD"
  L=W1.3.plugin; holds_line W1 $L "— closed"
  [ -e "$TMP_REAL/wt/W1.plugin/feat-greet" ] && echo "W1: plugin: the worktree directory is still there after close" >> "$BAD"
  grep -qx 'feat/greet' "$TMP/W1.3.plugin.state" 2>/dev/null || echo "W1: plugin: feat/greet is gone after close" >> "$BAD"
  grep "^W1\." "$TMP/leaks" 2>/dev/null | sed "s/^/W1: /" >> "$BAD"
  fail_lines "$BAD"
fi

if wants W2 && ! hit_limit W2; then
  echo "== case W2: wk close refusals (herdr hidden)"
  wt="$(cat "$TMP/W2.wt" 2>/dev/null)"
  if started W2 W2.1.plugin; then
    if [ -z "$wt" ]; then echo "W2: wk greet opened no worktree" >> "$BAD"; else
      for n in 2 3; do
        started W2 "W2.$n.plugin" || continue
        if [ "$n" = 2 ]; then r="refused: caller inside the worktree"; else r="refused: worktree dirty"; fi
        holds_line W2 "W2.$n.plugin" "$r"
        grep -qx "worktree $wt" "$TMP/W2.$n.state" && [ -d "$wt" ] || echo "W2: call $n: the worktree is gone" >> "$BAD"
        grep -qx 'feat/greet' "$TMP/W2.$n.state" || echo "W2: call $n: feat/greet is gone" >> "$BAD"
      done
    fi
  fi
  grep "^W2\." "$TMP/leaks" 2>/dev/null | sed "s/^/W2: /" >> "$BAD"
  fail_lines "$BAD"
fi

if wants E1; then
  echo "== case E1: skill loads, over every plugin run"
  skip E1 "guards reads under its repo root, now the checkout itself (compound-dogfood)"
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
echo "OK: rb-compound runs as role-skills-wrap"
exit 0

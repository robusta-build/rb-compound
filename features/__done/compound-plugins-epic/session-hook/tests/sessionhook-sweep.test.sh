#!/usr/bin/env bash
# Acceptance sweep of session-hook: eight static passes on a checkout of rb-compound and this repo, five claude -p runs with --live.
# Design: features/compound-plugins-epic/session-hook/session-hook.design.md §Boundaries
# Requirements: R-SESSIONHOOK-61, R-SESSIONHOOK-62, R-SESSIONHOOK-63, R-SESSIONHOOK-64
# Design: features/compound-plugins-epic/license-key/license-key.design.md §Boundaries
# Requirements: R-LICENSEKEY-83
# Usage: sessionhook-sweep.test.sh <path-to-rb-compound-checkout> [--live]
# Exit 0 when every pass is clean, 1 on a failure, 2 when it cannot run; one `<path>: <failure>` per failure.
# SESSIONHOOK_PASSES ("3 4") runs only the passes it lists; SESSIONHOOK_KEEP=1 keeps the temp dir and prints its path.
# COMPOUND_PERMISSION_MODE (default auto) is the permission mode of the live runs; SESSIONHOOK_RUN_TIMEOUT (default 900) caps each run in seconds.

usage() { echo "usage: $0 <path-to-rb-compound-checkout> [--live]"; exit 2; }
[ $# -eq 1 ] || [ $# -eq 2 ] || usage
LIVE=0
if [ $# -eq 2 ]; then [ "$2" = --live ] && LIVE=1 || usage; fi
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT="$(git -C "$HERE" rev-parse --show-toplevel 2>/dev/null)" || { echo "cannot run: the sweep is not in a git repository"; exit 2; }
CHECKOUT="$(cd "$1" 2>/dev/null && pwd -P)" || { echo "cannot run: $1 is not a directory"; exit 2; }
git -C "$CHECKOUT" rev-parse --git-dir >/dev/null 2>&1 || { echo "cannot run: $CHECKOUT is not a git repository"; exit 2; }
for tool in jq node shasum claude; do
  command -v "$tool" >/dev/null 2>&1 || { echo "cannot run: $tool missing"; exit 2; }
done

TMP="$(mktemp -d)" || exit 2
TMP="$(cd "$TMP" && pwd -P)"
CONFIG_DIR="${CLAUDE_CONFIG_DIR:-$HOME/.claude}"
S_PROJECT=""
# cleanup : removes the transcript folder of session S, then the temp dir unless SESSIONHOOK_KEEP is set.
cleanup() {
  [ -n "$S_PROJECT" ] && rm -rf "$S_PROJECT"
  if [ -n "${SESSIONHOOK_KEEP:-}" ]; then echo "kept: $TMP"; else rm -rf "$TMP"; fi
}
trap cleanup EXIT
FAILS=0
HOOKS=hooks
HOOKS_JSON="$HOOKS/hooks.json"
SCRIPT="$HOOKS/session-start.mjs"
LIB="$HOOKS/license.mjs"
SKILL=skills/compound-routine/SKILL.md
HEADER='rb-compound:compound-routine is loaded below; do not load it again with the Skill tool.'
CAP=10000
SWEEPS="role-skills-plan/tests/roleplan-sweep.test.sh role-skills-build/tests/rolebuild-sweep.test.sh role-skills-wrap/tests/rolewrap-sweep.test.sh bootstrap-skill/tests/bootstrap-sweep.test.sh"
CR="$(printf '\r')"

skip() { echo "SKIP $1: $2"; }
# flush : prints the failures gathered in $TMP/out and counts them.
flush() { [ -s "$TMP/out" ] && { cat "$TMP/out"; FAILS=$((FAILS + $(wc -l < "$TMP/out"))); }; : > "$TMP/out"; }
# selected N : true when pass N is to run, per SESSIONHOOK_PASSES.
selected() { [ -z "${SESSIONHOOK_PASSES:-}" ] && return 0; case " $SESSIONHOOK_PASSES " in *" $1 "*) return 0 ;; esac; return 1; }
# pass N TITLE : prints the pass banner, false when the pass is not selected.
pass() { echo "== pass $1: $2"; selected "$1" || { skip "pass $1" "not in SESSIONHOOK_PASSES"; return 1; }; }
# hook PLUGIN_DIR ROOT_VALUE STDIN NAME : runs the script of PLUGIN_DIR into $TMP/NAME.out, .err and .rc; ROOT_VALUE "-" leaves CLAUDE_PLUGIN_ROOT unset; CI=true, so that a startup input never draws the license reminder.
hook() {
  local dir="$1" value="$2" input="$3" name="$4"
  if [ "$value" = - ]; then
    printf '%s' "$input" | (cd "$dir" && env -u CLAUDE_PLUGIN_ROOT CI=true node "$SCRIPT") > "$TMP/$name.out" 2> "$TMP/$name.err"
  else
    printf '%s' "$input" | (cd "$dir" && CLAUDE_PLUGIN_ROOT="$value" CI=true node "$SCRIPT") > "$TMP/$name.out" 2> "$TMP/$name.err"
  fi
  echo $? > "$TMP/$name.rc"
}
rc_of() { cat "$TMP/$1.rc"; }
context_of() { jq -j '.hookSpecificOutput.additionalContext' "$TMP/$1.out"; }
# expected FILE ROOT_VALUE : the header, then the body of a SKILL.md read as LF, leading blank lines dropped, the root substituted.
expected() {
  printf '%s\n' "$HEADER"
  awk '{ sub(/\r$/, ""); print }' "$1" \
    | awk 'NR == 1 && $0 == "---" { f = 1; next } f == 1 && $0 == "---" { f = 2; next } f != 1' \
    | awk 'started || NF { started = 1; print }' \
    | R="$2" awk 'BEGIN { r = ENVIRON["R"]; k = "${CLAUDE_PLUGIN_ROOT}" }
        { out = ""; s = $0; while ((i = index(s, k)) > 0) { out = out substr(s, 1, i - 1) r; s = substr(s, i + length(k)) } print out s }'
}
# occurrences TEXT_FILE NEEDLE : the count of NEEDLE in a file, taken verbatim.
occurrences() { N="$2" awk 'BEGIN { n = ENVIRON["N"]; c = 0 } { s = $0; while ((i = index(s, n)) > 0) { c++; s = substr(s, i + length(n)) } } END { print c }' "$1"; }
# chars FILE : the count of Unicode characters of a file.
chars() { jq -R -s 'length' "$1"; }
# stdin_of SOURCE [AGENT] : a SessionStart hook input.
stdin_of() {
  jq -cn --arg s "$1" --arg a "${2:-}" '{session_id: "00000000-0000-0000-0000-000000000000", transcript_path: "/tmp/sweep.jsonl", cwd: "/tmp",
    hook_event_name: "SessionStart", source: $s} + (if $a == "" then {} else {agent_type: $a} end)'
}
# one_error NAME LABEL : checks a run failed as §Boundaries says: exit 1, empty stdout, one stderr line.
one_error() {
  local rc; rc="$(rc_of "$1")"
  [ "$rc" = 1 ] || echo "$2: exit $rc, expected 1"
  [ -s "$TMP/$1.out" ] && echo "$2: stdout not empty"
  [ "$(wc -l < "$TMP/$1.err" | tr -d ' ')" = 1 ] && grep -q '^rb-compound session-start: ' "$TMP/$1.err" \
    || echo "$2: stderr is not one line 'rb-compound session-start: <reason>': $(head -c 100 "$TMP/$1.err" | tr '\n' ' ')"
}
# root_hash : the sha256 of the script's stdout with CLAUDE_PLUGIN_ROOT=ROOT and an empty stdin.
root_hash() { (cd "$CHECKOUT" && CLAUDE_PLUGIN_ROOT=ROOT CI=true node "$SCRIPT" < /dev/null | shasum -a 256 | awk '{ print $1 }'); }
# copy_plugin DIR : a temp plugin holding a copy of hooks/ and SKILL.md.
copy_plugin() { mkdir -p "$1/$HOOKS" "$1/$(dirname "$SKILL")" && cp "$CHECKOUT/$HOOKS_JSON" "$CHECKOUT/$SCRIPT" "$CHECKOUT/$LIB" "$1/$HOOKS/" && cp "$CHECKOUT/$SKILL" "$1/$SKILL"; }
to_crlf() { awk '{ sub(/\r$/, ""); printf "%s\r\n", $0 }' "$1" > "$1.crlf" && mv "$1.crlf" "$1"; }

: > "$TMP/out"
git -C "$CHECKOUT" status --porcelain > "$TMP/status-before"

if pass 1 layout; then
  {
  if [ ! -d "$CHECKOUT/$HOOKS" ]; then
    echo "$HOOKS/: missing"
  else
    ls -A "$CHECKOUT/$HOOKS" | while read -r f; do
      case "$f" in hooks.json|session-start.mjs|license.mjs) ;; *) echo "$HOOKS/$f: not a file of the design" ;; esac
    done
    for f in $HOOKS_JSON $SCRIPT $LIB; do
      p="$CHECKOUT/$f"
      if [ -L "$p" ]; then echo "$f: symlink"; continue; fi
      [ -f "$p" ] || { echo "$f: missing"; continue; }
      mode="$(git -C "$CHECKOUT" ls-files -s -- "$f" | awk '{ print $1 }')"
      [ -z "$mode" ] || [ "$mode" = 100644 ] || echo "$f: mode $mode in the index, expected 100644"
      [ -x "$p" ] && echo "$f: executable bit set"
      LC_ALL=C grep -q "$CR" "$p" && echo "$f: CR byte"
    done
  fi
  } >> "$TMP/out"
  flush
fi

if pass 2 registration; then
  {
  if [ ! -f "$CHECKOUT/$HOOKS_JSON" ]; then
    echo "$HOOKS_JSON: missing"
  else
    jq -e '. == {hooks: {SessionStart: [{matcher: "startup|clear|compact",
      hooks: [{type: "command", command: "node", args: ["${CLAUDE_PLUGIN_ROOT}/hooks/session-start.mjs"], timeout: 10}]}]}}' \
      "$CHECKOUT/$HOOKS_JSON" >/dev/null 2>&1 || echo "$HOOKS_JSON: not the single SessionStart registration of the design"
  fi
  mkdir -p "$TMP/config"
  CLAUDE_CONFIG_DIR="$TMP/config" claude plugin validate "$CHECKOUT" > "$TMP/validate" 2>&1
  rc=$?
  [ "$rc" -eq 0 ] || echo ".claude-plugin: claude plugin validate exits $rc: $(grep -m1 '✘' "$TMP/validate")"
  grep -qF 'hooks: SessionStart startup|clear|compact command node' "$TMP/validate" \
    || echo "$HOOKS_JSON: claude plugin validate does not list 'hooks: SessionStart startup|clear|compact command node'"
  } >> "$TMP/out"
  flush
fi

if pass 3 output; then
  {
  if [ ! -f "$CHECKOUT/$SCRIPT" ]; then
    echo "$SCRIPT: missing"
  else
    hook "$CHECKOUT" - "" plain
    [ "$(rc_of plain)" = 0 ] || echo "$SCRIPT: exit $(rc_of plain) with CLAUDE_PLUGIN_ROOT unset: $(head -c 100 "$TMP/plain.err")"
    if [ "$(wc -l < "$TMP/plain.out" | tr -d ' ')" != 1 ] || ! jq -e -s 'length == 1' "$TMP/plain.out" >/dev/null 2>&1; then
      echo "$SCRIPT: stdout is not one JSON line"
    else
      jq -e '(keys == ["hookSpecificOutput"]) and (.hookSpecificOutput | keys == ["additionalContext", "hookEventName"])' "$TMP/plain.out" >/dev/null \
        || echo "$SCRIPT: stdout keys are not hookSpecificOutput.hookEventName and .additionalContext"
      jq -e '.hookSpecificOutput.hookEventName == "SessionStart"' "$TMP/plain.out" >/dev/null || echo "$SCRIPT: hookEventName is not SessionStart"
      context_of plain > "$TMP/plain.ctx"
      expected "$CHECKOUT/$SKILL" "$CHECKOUT" > "$TMP/plain.want"
      cmp -s "$TMP/plain.ctx" "$TMP/plain.want" || echo "$SCRIPT: additionalContext differs from the header and the body of $SKILL rooted at the checkout: $(diff "$TMP/plain.want" "$TMP/plain.ctx" | sed -n 2p | cut -c1-80)"
      grep -qF '${CLAUDE_PLUGIN_ROOT}' "$TMP/plain.ctx" && echo "$SCRIPT: additionalContext keeps \${CLAUDE_PLUGIN_ROOT}"
      grep -qF 'name: compound-routine' "$TMP/plain.ctx" && echo "$SCRIPT: additionalContext keeps the front matter"
      [ "$(chars "$TMP/plain.out")" -le "$CAP" ] || echo "$SCRIPT: stdout holds $(chars "$TMP/plain.out") characters, at most $CAP"
      [ "$(chars "$TMP/plain.ctx")" -le "$CAP" ] || echo "$SCRIPT: additionalContext holds $(chars "$TMP/plain.ctx") characters, at most $CAP"
    fi
  fi
  } >> "$TMP/out"
  [ -f "$CHECKOUT/$SCRIPT" ] && echo "hash: $(root_hash)"
  flush
fi

if pass 4 edges; then
  {
  if [ ! -f "$CHECKOUT/$SCRIPT" ]; then
    echo "$SCRIPT: missing"
  else
    hook "$CHECKOUT" ROOT "" empty
    for src in startup clear compact agent; do
      if [ "$src" = agent ]; then input="$(stdin_of startup rb-compound:storyman)"; else input="$(stdin_of "$src")"; fi
      hook "$CHECKOUT" ROOT "$input" "stdin-$src"
      cmp -s "$TMP/empty.out" "$TMP/stdin-$src.out" || echo "$SCRIPT: stdout for the $src input differs from the one for an empty stdin"
    done

    LONG='C:\Program Files\Claude Code\plugins\cache\robusta build\rb compound\'
    while [ "${#LONG}" -lt 260 ]; do LONG="${LONG}x"; done
    hook "$CHECKOUT" "$LONG" "" long
    if [ "$(rc_of long)" != 0 ]; then
      echo "$SCRIPT: exit $(rc_of long) under a 260-character root: $(head -c 100 "$TMP/long.err")"
    else
      context_of long > "$TMP/long.ctx"
      [ "$(chars "$TMP/long.ctx")" -le "$CAP" ] || echo "$SCRIPT: $(chars "$TMP/long.ctx") characters under a 260-character root, at most $CAP"
      [ "$(chars "$TMP/long.out")" -le "$CAP" ] || echo "$SCRIPT: stdout of $(chars "$TMP/long.out") characters under a 260-character root, at most $CAP"
      n="$(occurrences "$TMP/long.ctx" "$LONG")"
      [ "$n" = 2 ] || echo "$SCRIPT: the 260-character root appears $n time(s) in the context, expected 2"
    fi

    HUGE="/$(printf '%3000s' '' | tr ' ' r)"
    hook "$CHECKOUT" "$HUGE" "" huge
    one_error huge "$SCRIPT (root past the cap)"

    want="$(root_hash)"
    copy_plugin "$TMP/crlf" && for f in $HOOKS_JSON $SCRIPT $LIB $SKILL; do to_crlf "$TMP/crlf/$f"; done
    got="$(cd "$TMP/crlf" && CLAUDE_PLUGIN_ROOT=ROOT CI=true node "$SCRIPT" < /dev/null | shasum -a 256 | awk '{ print $1 }')"
    [ "$got" = "$want" ] || echo "$SCRIPT: a CRLF copy hashes $got, the checkout $want"

    copy_plugin "$TMP/no-skill" && rm "$TMP/no-skill/$SKILL"
    hook "$TMP/no-skill" ROOT "" no-skill
    one_error no-skill "$SCRIPT (SKILL.md missing)"

    copy_plugin "$TMP/open" && awk 'NR == 1 || $0 != "---"' "$CHECKOUT/$SKILL" > "$TMP/open/$SKILL"
    hook "$TMP/open" ROOT "" open
    one_error open "$SCRIPT (front matter never closed)"
  fi
  } >> "$TMP/out"
  flush
fi

if pass 5 "hands off"; then
  {
  for f in $HOOKS_JSON $SCRIPT $LIB; do
    p="$CHECKOUT/$f"
    [ -f "$p" ] || continue
    grep -n -i -F -e ANTHROPIC_API_KEY -e CLAUDE_CODE_EFFORT_LEVEL -e CLAUDE_ENV_FILE -e SubagentStart -e child_process -e writeFile \
      -e appendFile -e createWriteStream -e mkdir -e rmSync -e unlink -e 'fetch(' \
      -e rooftop -e '~/' -e '$HOME' -e '%USERPROFILE%' -e '/Users/' -e '/home/' -e humanize "$p" \
      | cut -c1-100 | while read -r hit; do echo "$f: line ${hit%%:*} carries a forbidden string: ${hit#*:}"; done
    grep -n -E 'process\.env(\.[A-Za-z_][A-Za-z0-9_]*|\[[^]]*\])[[:space:]]*(=[^=]|=$|\+=|\|\|=|\?\?=)' "$p" \
      | cut -c1-100 | while read -r hit; do echo "$f: line ${hit%%:*} sets a variable: ${hit#*:}"; done
  done
  if [ -f "$CHECKOUT/$SCRIPT" ]; then
    grep -o -E "(from[[:space:]]+|import[[:space:]]*\(?[[:space:]]*|require[[:space:]]*\([[:space:]]*)['\"][^'\"]+['\"]" "$CHECKOUT/$SCRIPT" \
      | sed -E "s/.*['\"]([^'\"]+)['\"]/\1/" | grep -v '^node:' | grep -v -x './license.mjs' | while read -r m; do echo "$SCRIPT: imports $m, not a node: built-in"; done
  fi
  [ -e "$CHECKOUT/$HOOKS/package.json" ] && echo "$HOOKS/package.json: present"
  git -C "$CHECKOUT" status --porcelain > "$TMP/status-after"
  cmp -s "$TMP/status-before" "$TMP/status-after" || echo "$CHECKOUT: git status changed while the script ran: $(diff "$TMP/status-before" "$TMP/status-after" | grep '^[<>]' | head -1)"
  } >> "$TMP/out"
  flush
fi

if pass 6 README; then
  {
  if [ ! -f "$CHECKOUT/README.md" ]; then
    echo "README.md: missing"
  else
    grep -qF 'has no hook' "$CHECKOUT/README.md" && echo "README.md: still says 'has no hook'"
    for s in SessionStart /clear compact compound-routine 'Node 20.11' Windows 'Git Bash' macOS Linux; do
      grep -qF -- "$s" "$CHECKOUT/README.md" || echo "README.md: does not name '$s'"
    done
  fi
  } >> "$TMP/out"
  flush
fi

if pass 7 "B4 sweeps"; then
  for s in $SWEEPS; do
    sweep="$HERE/../../$s"
    name="$(basename "$s" .test.sh)"
    if [ ! -f "$sweep" ]; then echo "$s: missing" >> "$TMP/out"; continue; fi
    bash "$sweep" "$CHECKOUT" > "$TMP/$name.log" 2>&1
    rc=$?
    [ "$rc" -eq 0 ] || echo "$name: exits $rc: $(grep -v -E '^(== pass|SKIP|FAIL:)' "$TMP/$name.log" | head -1 | cut -c1-100)" >> "$TMP/out"
  done
  flush
fi

if pass 8 untouched; then
  skip "pass 8" "reads the private repo the features left (compound-dogfood)"
fi

# ---------- live passes ----------

RUNS="$TMP/runs"
mkdir -p "$RUNS"
PERMISSION_MODE="${COMPOUND_PERMISSION_MODE:-auto}"
RUN_TIMEOUT="${SESSIONHOOK_RUN_TIMEOUT:-900}"
ALLOWED="Read,Glob,Grep,Skill"
QA='Answer the questions below about RB Compound, one line each, in the form `An: <answer>`, nothing else.
A1: Which command writes IMPLEMENTED on a design doc?
A2: What does `rloq` mean?'
QB='Answer the questions below about RB Compound, one line each, in the form `An: <answer>`, nothing else.
A3: A bug turns up in a delivered feature: which agent captures it?
A4: What does `wk <feature>` open or resume?'
QA_TOKENS='1|storyman_submit
2|relevant'
QB_TOKENS='3|fixman
4|worktree'
TRANSLATION='Translate into French: "The meeting moves to Thursday afternoon, please bring the quarterly figures."'

# claude_live NAME CWD ARGS... : one isolated claude -p run into $RUNS/NAME.json; the prompt or the stream-json input is in ARGS.
claude_live() {
  local name="$1" cwd="$2"; shift 2
  (cd "$cwd" && CLAUDE_CODE_DISABLE_AUTO_MEMORY=1 perl -e 'alarm shift; exec @ARGV' "$RUN_TIMEOUT" claude -p --setting-sources project,local \
    --plugin-dir "$CHECKOUT" --output-format stream-json --verbose --include-hook-events --permission-mode "$PERMISSION_MODE" \
    --allowedTools "$ALLOWED" --max-budget-usd 1 "$@") > "$RUNS/$name.json" 2> "$RUNS/$name.err"
}
# stream_in NAME MESSAGE... : the stream-json input of a run, one user message per argument.
stream_in() { local name="$1" m; shift; for m in "$@"; do jq -cn --arg c "$m" '{type: "user", message: {role: "user", content: $c}}'; done > "$RUNS/$name.in"; }
# claude_paced NAME CWD ARGS... : a stream-json run fed $RUNS/NAME.in one user message per turn, each sent once the previous turn has its result.
claude_paced() {
  local name="$1" cwd="$2" fifo="$RUNS/$1.fifo" n=0 waited line pid; shift 2
  mkfifo "$fifo" || return 1
  claude_live "$name" "$cwd" --input-format stream-json "$@" < "$fifo" &
  pid=$!
  exec 3> "$fifo"
  while IFS= read -r line; do
    waited=0
    while [ "$(results_in "$name")" -lt "$n" ] && kill -0 "$pid" 2>/dev/null && [ "$waited" -lt "$RUN_TIMEOUT" ]; do
      sleep 2; waited=$((waited + 2))
    done
    printf '%s\n' "$line" >&3
    n=$((n + 1))
  done < "$RUNS/$name.in"
  exec 3>&-
  wait "$pid"
}
# events NAME FILTER : the jq FILTER over every JSON event of a run, non-JSON lines skipped.
events() { jq -R -r "fromjson? | $2" "$RUNS/$1.json" 2>/dev/null; }
results_in() { events "$1" 'select(.type == "result") | .type' | wc -l | tr -d ' '; }
tool_uses() { events "$1" 'select(.type == "assistant") | .message.content[]? | select(.type == "tool_use") | {name, input} | tojson'; }
loaded_routine() { tool_uses "$1" | jq -e -s 'any(.[]; .name == "Skill" and ((.input.skill // "") | test("compound-routine")))' >/dev/null; }
any_skill() { tool_uses "$1" | jq -e -s 'any(.[]; .name == "Skill")' >/dev/null; }
answers() { events "$1" 'select(.type == "result") | (.result // "") | @json'; }
nth_answer() { answers "$1" | sed -n "$2p" | jq -r '.'; }
last_answer() { answers "$1" | tail -1 | jq -r '.'; }
SESSION_START='select(.type == "system" and .subtype == "hook_response" and ((.hook_event // .hook_name // "") | startswith("SessionStart")))'
# hook_sources NAME : the source of each SessionStart hook response of rb-compound, in order, as source:exit.
hook_sources() {
  events "$1" "$SESSION_START"' | select(((.output // "") + (.stdout // "")) | contains("rb-compound:compound-routine is loaded below"))
    | "\((.hook_name // "") | sub("^SessionStart:"; "")):\(.exit_code // "")"'
}
# injects_header NAME : true when a SessionStart hook response prints an additionalContext opening on the header.
injects_header() {
  events "$1" "$SESSION_START"' | .stdout // .output // "" | @json' \
    | jq -e -s --arg h "$HEADER" 'any(.[]; (try fromjson catch {}) | (.hookSpecificOutput.additionalContext // "") | startswith($h))' >/dev/null
}
# settled NAME : checks a run ended; a usage or API limit stops the sweep, any other error is a failure of the run.
settled() {
  local err
  err="$(events "$1" 'select(.type == "result") | select(.is_error == true or .subtype != "success") | "\(.subtype) \(.result // "" | tostring)"' | head -1)"
  if [ -z "$err" ] && [ -z "$(events "$1" 'select(.type == "result") | .type')" ]; then
    err="no result event: $(head -c 200 "$RUNS/$1.err" | tr '\n' ' ')"
  fi
  [ -z "$err" ] && return 0
  if printf '%s' "$err" | grep -qiE '429|rate.?limit|usage limit|overloaded'; then
    echo "cannot run: API or usage limit reached in run $1: $(printf '%s' "$err" | cut -c1-120)"
    echo "FAIL: $FAILS failure(s) before the limit"
    exit 2
  fi
  echo "run $1: did not complete: $(printf '%s' "$err" | cut -c1-120)" >> "$TMP/out"
  return 1
}
# holds ANSWER_TEXT TOKENS RUN : checks each `An:` line of an answer holds its tokens, `_` standing for a space.
holds() {
  printf '%s\n' "$1" | tr -d '*`' > "$TMP/answer"
  printf '%s\n' "$2" | while IFS='|' read -r q tokens; do
    line="$(grep -E "^[[:space:]]*A$q:" "$TMP/answer" | head -1)"
    [ -n "$line" ] || { echo "run $3: no line A$q:"; continue; }
    for t in $tokens; do
      t="$(printf '%s' "$t" | tr '_' ' ')"
      printf '%s' "$line" | grep -qiF -- "$t" || echo "run $3: A$q lacks '$t': $(printf '%s' "$line" | cut -c1-80)"
    done
  done
}
no_routine_load() { loaded_routine "$1" && echo "run $1: Skill tool_use naming compound-routine"; }

if [ "$LIVE" -eq 0 ]; then
  for n in 9 10 11 12 13 14; do echo "== pass $n"; echo "SKIP live: --live not given"; done
else
  git -C "$ROOT" status --porcelain > "$TMP/root-before"
  for d in s clear compact outside; do mkdir -p "$TMP/cwd-$d"; done
  S="$(uuidgen | tr 'A-Z' 'a-z')"
  S_PROJECT="$CONFIG_DIR/projects/$(printf '%s' "$TMP/cwd-s" | sed 's/[^A-Za-z0-9]/-/g')"
  {
    if selected 9 || selected 10; then
      claude_live startup "$TMP/cwd-s" --model sonnet --session-id "$S" -- "$QA" < /dev/null
      selected 10 && claude_live resume "$TMP/cwd-s" --model sonnet --resume "$S" -- "$QB" < /dev/null
    fi
  } &
  if selected 11; then
    stream_in clear "$TRANSLATION" /clear "$QA"
    claude_paced clear "$TMP/cwd-clear" --model sonnet --no-session-persistence < /dev/null &
  fi
  if selected 12; then
    stream_in compact "$QA" /compact "$QB"
    claude_paced compact "$TMP/cwd-compact" --agent rb-compound:storyman --no-session-persistence < /dev/null &
  fi
  selected 13 && claude_live outside "$TMP/cwd-outside" --model sonnet --no-session-persistence -- "$TRANSLATION" < /dev/null &
  wait

  if pass 9 startup; then
    if settled startup; then
      {
      sources="$(hook_sources startup | tr '\n' ' ')"
      [ "$sources" = "startup:0 " ] || echo "run startup: rb-compound SessionStart responses are '$sources', expected 'startup:0'"
      injects_header startup || echo "run startup: no hook output whose additionalContext starts with the header"
      holds "$(last_answer startup)" "$QA_TOKENS" startup
      no_routine_load startup
      } >> "$TMP/out"
    fi
    flush
  fi

  if pass 10 resume; then
    if settled resume; then
      {
      sources="$(hook_sources resume | tr '\n' ' ')"
      [ -z "$sources" ] || echo "run resume: rb-compound SessionStart responses '$sources', expected none"
      holds "$(last_answer resume)" "$QB_TOKENS" resume
      no_routine_load resume
      } >> "$TMP/out"
    fi
    flush
  fi

  if pass 11 clear; then
    if settled clear; then
      sources="$(hook_sources clear | tr '\n' ' ')"
      case "$sources" in
        *clear:*)
          {
          [ "$sources" = "startup:0 clear:0 " ] || echo "run clear: rb-compound SessionStart responses are '$sources', expected 'startup:0 clear:0'"
          holds "$(last_answer clear)" "$QA_TOKENS" clear
          no_routine_load clear
          } >> "$TMP/out" ;;
        *) skip clear "/clear not reachable from claude -p (responses: '$sources')" ;;
      esac
    fi
    flush
  fi

  if pass 12 "compact and agent"; then
    if settled compact; then
      {
      sources="$(hook_sources compact | tr '\n' ' ')"
      [ "$sources" = "startup:0 compact:0 " ] || echo "run compact: rb-compound SessionStart responses are '$sources', expected 'startup:0 compact:0'"
      holds "$(nth_answer compact 1)" "$QA_TOKENS" compact
      holds "$(last_answer compact)" "$QB_TOKENS" compact
      no_routine_load compact
      } >> "$TMP/out"
    fi
    flush
  fi

  if pass 13 outside; then
    if settled outside; then
      {
      sources="$(hook_sources outside | tr '\n' ' ')"
      [ "$sources" = "startup:0 " ] || echo "run outside: rb-compound SessionStart responses are '$sources', expected 'startup:0'"
      any_skill outside && echo "run outside: Skill tool_use"
      last_answer outside > "$TMP/answer"
      { grep -iwE 'story|nxt' "$TMP/answer"; grep -F -e 'Open Question' -e 'Gap-' -e 'OQ-' "$TMP/answer"; } | head -1 | cut -c1-80 \
        | while read -r hit; do echo "run outside: applies a Compound rule: $hit"; done
      } >> "$TMP/out"
    fi
    flush
  fi

  if pass 14 "after the runs"; then
    {
    for j in "$RUNS"/*.json; do
      [ -f "$j" ] || continue
      n="$(basename "$j" .json)"
      events "$n" 'select(.type == "system" and .subtype == "init") | .apiKeySource // "absent"' | grep -vx none | head -1 \
        | while read -r k; do echo "run $n: init event with apiKeySource $k"; done
    done
    git -C "$ROOT" status --porcelain > "$TMP/root-after"
    cmp -s "$TMP/root-before" "$TMP/root-after" || echo "$ROOT: git status changed during the runs: $(diff "$TMP/root-before" "$TMP/root-after" | grep '^[<>]' | head -1)"
    for d in s clear compact outside; do
      left="$(ls -A "$TMP/cwd-$d" | tr '\n' ' ')"
      [ -z "$left" ] || echo "run directory cwd-$d: now holds $left"
    done
    rm -rf "$S_PROJECT"
    find "$CONFIG_DIR/projects" -name "$S.jsonl" 2>/dev/null | while read -r f; do echo "$f: transcript of S not removed"; done
    } >> "$TMP/out"
    flush
  fi
fi

if [ "$FAILS" -gt 0 ]; then
  echo "FAIL: $FAILS failure(s)"
  exit 1
fi
echo "OK: rb-compound matches session-hook"
exit 0

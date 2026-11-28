#!/usr/bin/env bash
# Acceptance sweep of plugin-rollout: eight static passes on the checkouts of rb-compound and rb-business-rules and this repo, two live passes with --live.
# Design: features/compound-plugins-epic/plugin-rollout/plugin-rollout.design.md §Boundaries
# Requirements: R-PLUGINROLLOUT-81, R-PLUGINROLLOUT-82, R-PLUGINROLLOUT-83
# Design: features/compound-plugins-epic/agents-english/agents-english.design.md §Boundaries (B4–B6 sweeps), R-AGENTSENGLISH-81
# Usage: pluginrollout-sweep.test.sh <rb-compound-checkout> <rb-business-rules-checkout> [--live]
# Exit 0 when every pass is clean, 1 on a failure, 2 when it cannot run; one `<path>: <failure>` per failure.
# PLUGINROLLOUT_PASSES ("3 5") runs only the passes it lists; PLUGINROLLOUT_KEEP=1 keeps the temp dir and prints its path.
# COMPOUND_PERMISSION_MODE (default auto) is the permission mode of the live runs.

usage() { echo "usage: $0 <rb-compound-checkout> <rb-business-rules-checkout> [--live]"; exit 2; }
[ $# -eq 2 ] || [ $# -eq 3 ] || usage
LIVE=0
if [ $# -eq 3 ]; then [ "$3" = --live ] && LIVE=1 || usage; fi
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT="$(git -C "$HERE" rev-parse --show-toplevel 2>/dev/null)" || { echo "cannot run: the sweep is not in a git repository"; exit 2; }
CHECKOUT="$(cd "$1" 2>/dev/null && pwd -P)" || { echo "cannot run: $1 is not a directory"; exit 2; }
RULES="$(cd "$2" 2>/dev/null && pwd -P)" || { echo "cannot run: $2 is not a directory"; exit 2; }
for repo in "$CHECKOUT" "$RULES"; do
  git -C "$repo" rev-parse --git-dir >/dev/null 2>&1 || { echo "cannot run: $repo is not a git repository"; exit 2; }
done
for tool in jq claude; do
  command -v "$tool" >/dev/null 2>&1 || { echo "cannot run: $tool missing"; exit 2; }
done

TMP="$(mktemp -d)" || exit 2
TMP="$(cd "$TMP" && pwd -P)"
if [ -n "${PLUGINROLLOUT_KEEP:-}" ]; then trap 'echo "kept: $TMP"' EXIT; else trap 'rm -rf "$TMP"' EXIT; fi
FAILS=0
EPIC_DIR="features/compound-plugins-epic"
PLUGIN_BASE=c37d0c4
SKELETON_COMMIT=d98a16a
START=commands/start.md
SESSION_HOOK=hooks/session-start.mjs

skip() { echo "SKIP $1: $2"; }
# flush : prints the failures gathered in $TMP/out and counts them.
flush() { [ -s "$TMP/out" ] && { cat "$TMP/out"; FAILS=$((FAILS + $(wc -l < "$TMP/out"))); }; : > "$TMP/out"; }
# selected N : true when pass N is to run, per PLUGINROLLOUT_PASSES.
selected() { [ -z "${PLUGINROLLOUT_PASSES:-}" ] && return 0; case " $PLUGINROLLOUT_PASSES " in *" $1 "*) return 0 ;; esac; return 1; }
# pass N TITLE : prints the pass banner, false when the pass is not selected.
pass() { echo "== pass $1: $2"; selected "$1" || { skip "pass $1" "not in PLUGINROLLOUT_PASSES"; return 1; }; }
: > "$TMP/out"

if pass 1 start; then
  if [ ! -f "$CHECKOUT/$START" ] || [ ! -f "$CHECKOUT/$SESSION_HOOK" ]; then
    echo "$START or $SESSION_HOOK: missing" >> "$TMP/out"
  else
    HEADER="$(sed -n "s/^const HEADER = '\\(.*\\)';\$/\\1/p" "$CHECKOUT/$SESSION_HOOK" | head -1)"
    step2="$(grep -m1 '^2\. ' "$CHECKOUT/$START")"
    {
      [ -n "$HEADER" ] || echo "$SESSION_HOOK: no HEADER constant"
      [ -n "$HEADER" ] && ! printf '%s' "$step2" | grep -qF -- "$HEADER" && echo "$START: step 2 does not hold the HEADER of $SESSION_HOOK"
      printf '%s' "$step2" | grep -qF 'rb-compound:compound-routine' || echo "$START: step 2 does not name rb-compound:compound-routine"
      printf '%s' "$step2" | grep -qF 'Skill tool' || echo "$START: step 2 does not name the Skill tool"
      printf '%s' "$step2" | grep -qiE 'unless|only when|otherwise|does not hold|absent' || echo "$START: step 2 does not condition the Skill load"
      grep -qF 'Design: plugin-rollout' "$CHECKOUT/$START" || echo "$START: header comment lacks Design: plugin-rollout"
      grep -qF 'Requirements: R-PLUGINROLLOUT-01' "$CHECKOUT/$START" || echo "$START: header comment lacks Requirements: R-PLUGINROLLOUT-01"
      strip() { awk '/^<!--/ { c = 1 } c { if (/-->/) c = 0; next } /^2\. / { next } { print }'; }
      git -C "$CHECKOUT" show "$PLUGIN_BASE:$START" 2>/dev/null | strip > "$TMP/start.base"
      strip < "$CHECKOUT/$START" > "$TMP/start.now"
      cmp -s "$TMP/start.base" "$TMP/start.now" || echo "$START: differs from $PLUGIN_BASE outside step 2 and the header comment: $(diff "$TMP/start.base" "$TMP/start.now" | grep '^[<>]' | head -1 | cut -c1-80)"
    } >> "$TMP/out"
  fi
  flush
fi

if pass 2 plugin; then
  skip "pass 2" "reads the private repo the features left (compound-dogfood)"
fi

if pass 3 parity; then
  skip "pass 3" "reads the private repo the features left (compound-dogfood)"
fi

if pass 4 removal; then
  skip "pass 4" "reads the private repo the features left (compound-dogfood)"
fi

if pass 5 CLAUDE.md; then
  skip "pass 5" "reads the private repo the features left (compound-dogfood)"
fi

if pass 6 history; then
  skip "pass 6" "reads the private repo the features left (compound-dogfood)"
fi

if pass 7 kept; then
  skip "pass 7" "reads the private repo the features left (compound-dogfood)"
fi

if pass 8 "B1–B5 sweeps"; then
  SK="$TMP/skeleton-checkout"
  if git clone -q "$CHECKOUT" "$SK" 2>/dev/null && git -C "$SK" checkout -q "$SKELETON_COMMIT" 2>/dev/null; then
    skeleton_arg="$SK"
  else
    skeleton_arg=""
    echo "skeleton-sweep: cannot check out $SKELETON_COMMIT of the checkout" >> "$TMP/out"
  fi
  # sweep NAME PATH ARGS... : runs one sweep into $TMP/NAME.log and $TMP/NAME.rc.
  sweep() { local name="$1" path="$2"; shift 2; bash "$ROOT/$EPIC_DIR/$path" "$@" > "$TMP/$name.log" 2>&1; echo $? > "$TMP/$name.rc"; }
  sweep br-sweep business-rules-out/tests/br-sweep.test.sh &
  sweep inventory-sweep compound-inventory/tests/inventory-sweep.test.sh &
  [ -n "$skeleton_arg" ] && sweep skeleton-sweep plugin-skeleton/tests/skeleton-sweep.test.sh "$skeleton_arg" &
  sweep roleplan-sweep role-skills-plan/tests/roleplan-sweep.test.sh "$CHECKOUT" &
  sweep bootstrap-sweep bootstrap-skill/tests/bootstrap-sweep.test.sh "$CHECKOUT" &
  sweep rolebuild-sweep role-skills-build/tests/rolebuild-sweep.test.sh "$CHECKOUT" &
  sweep rolewrap-sweep role-skills-wrap/tests/rolewrap-sweep.test.sh "$CHECKOUT" &
  sweep rulesplugin-sweep rules-plugin-publish/tests/rulesplugin-sweep.test.sh "$RULES" &
  sweep sessionhook-sweep session-hook/tests/sessionhook-sweep.test.sh "$CHECKOUT" &
  sweep bossagent-sweep boss-agent/tests/bossagent-sweep.test.sh "$CHECKOUT" &
  wait
  for name in br-sweep inventory-sweep skeleton-sweep roleplan-sweep bootstrap-sweep rolebuild-sweep rolewrap-sweep rulesplugin-sweep sessionhook-sweep bossagent-sweep; do
    [ -f "$TMP/$name.rc" ] || continue
    rc="$(cat "$TMP/$name.rc")"
    [ "$rc" -eq 0 ] || echo "$name: exits $rc: $(grep -v -E '^(==|SKIP|FAIL:)' "$TMP/$name.log" | head -1 | cut -c1-100)" >> "$TMP/out"
  done
  flush
fi

# ---------- live passes ----------

RUNS="$TMP/runs"
mkdir -p "$RUNS"
PERMISSION_MODE="${COMPOUND_PERMISSION_MODE:-auto}"
events() { jq -R -r "fromjson? | $2" "$RUNS/$1.json" 2>/dev/null; }
tool_uses() { events "$1" 'select(.type == "assistant") | .message.content[]? | select(.type == "tool_use") | {name, input} | tojson'; }
loaded_routine() { tool_uses "$1" | jq -e -s 'any(.[]; .name == "Skill" and ((.input.skill // "") | test("compound-routine")))' >/dev/null; }
no_routine_load() { loaded_routine "$1" && echo "run $1: Skill tool_use naming compound-routine"; }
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

if [ "$LIVE" -eq 0 ]; then
  for n in 9 10; do echo "== pass $n"; echo "SKIP live: --live not given"; done
else
  if pass 9 "start with the hook"; then
    P="$TMP/project"
    mkdir -p "$P" && git -C "$P" init -q
    printf '# Fixture\n\nA project used to check /rb-compound:start.\n' > "$P/README.md"
    printf '# Ubiquitous Language\n\n- fixture — this project.\n' > "$P/ubiquitous-language.md"
    (cd "$P" && CLAUDE_CODE_DISABLE_AUTO_MEMORY=1 claude -p --setting-sources project,local --plugin-dir "$CHECKOUT" --no-session-persistence \
      --model sonnet --permission-mode "$PERMISSION_MODE" --output-format stream-json --verbose \
      --allowedTools "Read,Glob,Grep,Skill,Bash(git *)" --max-budget-usd 1 "/rb-compound:start") < /dev/null > "$RUNS/start.json" 2> "$RUNS/start.err"
    settled start && no_routine_load start >> "$TMP/out"
    flush
  fi
  if pass 10 "side by side"; then
    skip "pass 10" "reads the private repo the features left (compound-dogfood)"
  fi
fi

if [ "$FAILS" -gt 0 ]; then
  echo "FAIL: $FAILS failure(s)"
  exit 1
fi
echo "OK: plugin-rollout"
exit 0

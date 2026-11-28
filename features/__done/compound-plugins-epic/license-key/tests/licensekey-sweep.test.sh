#!/usr/bin/env bash
# Acceptance sweep of license-key: seven passes on the checkout of rb-compound, no claude -p run, no model call.
# Design: features/compound-plugins-epic/license-key/license-key.design.md §Boundaries
# Requirements: R-LICENSEKEY-81
# Usage: licensekey-sweep.test.sh <rb-compound-checkout>
# Exit 0 clean, 1 failure, 2 cannot run (missing argument, checkout not a git repository, jq, claude, node or perl missing).
# Last line `FAIL: <n> failure(s)` or `OK: license-key`; one `<path>: <failure>` per failure.
# LICENSEKEY_PASSES ("1 4") runs only the passes it lists; LICENSEKEY_KEEP=1 keeps the temp dir and prints its path;
# PLUGINPUBLISH_RULES is passed through to pass 7.
# Writes nothing in the checkout nor in <claude-config>, saves no option value: configs, marketplace copies and plugin copies live in mktemp -d.

usage() { echo "usage: $0 <rb-compound-checkout>"; exit 2; }
[ $# -eq 1 ] || usage
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
CHECKOUT="$(cd "$1" 2>/dev/null && pwd -P)" || { echo "cannot run: $1 is not a directory"; exit 2; }
git -C "$CHECKOUT" rev-parse --git-dir >/dev/null 2>&1 || { echo "cannot run: $CHECKOUT is not a git repository"; exit 2; }
for tool in jq claude node perl; do
  command -v "$tool" >/dev/null 2>&1 || { echo "cannot run: $tool missing"; exit 2; }
done

TMP="$(mktemp -d)" || exit 2
TMP="$(cd "$TMP" && pwd -P)"
if [ -n "${LICENSEKEY_KEEP:-}" ]; then trap 'echo "kept: $TMP"' EXIT; else trap 'rm -rf "$TMP"' EXIT; fi
FAILS=0
SWEEPS_DIR="$HERE/../.."
MANIFEST=.claude-plugin/plugin.json
SCRIPT=hooks/session-start.mjs
LIB=hooks/license.mjs
ABSENT_TEXT='rb-compound is the free version, for noncommercial use. Commercial license: https://robusta.build'
EXPECTED_OPTION='{"license_number":{"type":"string","title":"License number","description":"Commercial license number, RBC-XXXXX-XXXXX-XXXXX-C. Leave empty for noncommercial use.","sensitive":true}}'
LICENSE_SENTENCE='rb-compound is source-available under PolyForm Noncommercial 1.0.0: free for noncommercial use, paid for commercial use. Commercial license: https://robusta.build'
VALID='RBC-12345-ABCDE-6789Z-T'
HIT='data:text/javascript,Math.random=()=>0'
MISS='data:text/javascript,Math.random=()=>0.999'

skip() { echo "SKIP $1: $2"; }
# flush : prints the failures gathered in $TMP/out and counts them.
flush() { [ -s "$TMP/out" ] && { cat "$TMP/out"; FAILS=$((FAILS + $(wc -l < "$TMP/out"))); }; : > "$TMP/out"; }
# selected N : true when pass N is to run, per LICENSEKEY_PASSES.
selected() { [ -z "${LICENSEKEY_PASSES:-}" ] && return 0; case " $LICENSEKEY_PASSES " in *" $1 "*) return 0 ;; esac; return 1; }
# pass N TITLE : prints the pass banner, false when the pass is not selected.
pass() { echo "== pass $1: $2"; selected "$1" || { skip "pass $1" "not in LICENSEKEY_PASSES"; return 1; }; }
# at_base PATH : PATH at LK_BASE.
at_base() { git -C "$CHECKOUT" show "$LK_BASE:$1" 2>/dev/null; }
# snapshot DIR : the tracked and untracked files of the checkout copied into DIR.
snapshot() { mkdir -p "$1"; git -C "$CHECKOUT" ls-files -z --cached --others --exclude-standard | (cd "$CHECKOUT" && tar -cf - --null -T -) | tar -xf - -C "$1"; }
# sect FILE NAME : the lines of the section `## NAME` of FILE, header excluded.
sect() { awk -v h="## $2" '$0 == h { f = 1; next } /^## / { f = 0 } f' "$1"; }
# hook DIR NAME STDIN [NODE_IMPORT [VAR=value...]] : runs the script of DIR into $TMP/NAME.out, .err and .rc, from a clean environment.
hook() {
  local dir="$1" name="$2" input="$3" imp="${4:--}"; shift 4 2>/dev/null || shift $#
  local opts=(); [ "$imp" = - ] || opts=(--import "$imp")
  printf '%s' "$input" | (cd "$dir" && env -u CI -u CLAUDE_CODE_ENTRYPOINT -u CLAUDE_PLUGIN_OPTION_LICENSE_NUMBER CLAUDE_PLUGIN_ROOT="$dir" "$@" \
    node "${opts[@]}" "$SCRIPT") > "$TMP/$name.out" 2> "$TMP/$name.err"
  echo $? > "$TMP/$name.rc"
}
rc_of() { cat "$TMP/$1.rc"; }
# stdin_of SOURCE : a SessionStart hook input.
stdin_of() { jq -cn --arg s "$1" '{session_id: "00000000-0000-0000-0000-000000000000", transcript_path: "/tmp/sweep.jsonl", cwd: "/tmp", hook_event_name: "SessionStart", source: $s}'; }
# same_as_base NAME LABEL : checks the stdout of run NAME is byte-identical to the no-reminder run and exits 0.
same_as_base() {
  [ "$(rc_of "$1")" = 0 ] || echo "$SCRIPT: $2: exit $(rc_of "$1"), expected 0"
  cmp -s "$TMP/$1.out" "$TMP/base.out" || echo "$SCRIPT: $2: stdout differs from the run without reminder"
}
# copy_plugin DIR : a temp plugin holding a copy of hooks/ and SKILL.md.
copy_plugin() { mkdir -p "$1/hooks" "$1/skills/compound-routine" && cp "$CHECKOUT"/hooks/* "$1/hooks/" && cp "$CHECKOUT/skills/compound-routine/SKILL.md" "$1/skills/compound-routine/SKILL.md"; }

# LK_BASE : the parent of the oldest commit whose subject carries (license-key), else HEAD.
lk_commit="$(git -C "$CHECKOUT" log --format='%H%x09%s' | awk -F'\t' 'index($2, "(license-key)") { h = $1 } END { print h }')"
if [ -n "$lk_commit" ]; then LK_BASE="$(git -C "$CHECKOUT" rev-parse "$lk_commit^")"; else LK_BASE="$(git -C "$CHECKOUT" rev-parse HEAD)"; fi
: > "$TMP/out"

if pass 1 Manifest; then
  P="$CHECKOUT/$MANIFEST"
  if ! jq -e . "$P" >/dev/null 2>&1; then
    echo "$MANIFEST: not valid JSON" >> "$TMP/out"
  else
    [ "$(jq -S -c '.userConfig // null' "$P")" = "$(printf '%s' "$EXPECTED_OPTION" | jq -S -c .)" ] \
      && true || echo "$MANIFEST: userConfig is not the single license_number option of the design" >> "$TMP/out"
    at_base "$MANIFEST" > "$TMP/p.base"
    [ "$(jq -S -c 'del(.userConfig)' "$P")" = "$(jq -S -c 'del(.userConfig)' "$TMP/p.base")" ] || echo "$MANIFEST: keys other than userConfig differ from $LK_BASE" >> "$TMP/out"
    [ "$(jq '[.. | objects | select(has("version"))] | length' "$P")" = 0 ] || echo "$MANIFEST: a version key" >> "$TMP/out"
  fi
  mkdir -p "$TMP/cfg1"
  CLAUDE_CONFIG_DIR="$TMP/cfg1" claude plugin validate "$CHECKOUT" > "$TMP/validate.log" 2>&1 \
    || echo "$MANIFEST: claude plugin validate exits non-zero: $(grep -m1 '✘' "$TMP/validate.log" | cut -c1-100)" >> "$TMP/out"
  flush
fi

if pass 2 Install; then
  MK="$TMP/mkt2"; snapshot "$MK"
  jq '.plugins |= map(select(.name != "rb-business-rules"))' "$MK/.claude-plugin/marketplace.json" > "$MK/market.tmp" && mv "$MK/market.tmp" "$MK/.claude-plugin/marketplace.json"
  CF="$TMP/cfg2"; mkdir -p "$CF"
  cli() { ( cd "$TMP" && CLAUDE_CONFIG_DIR="$CF" GIT_TERMINAL_PROMPT=0 perl -e 'alarm shift; exec @ARGV' 120 claude plugin "$@" < /dev/null ); }
  if ! cli marketplace add "$MK" > "$TMP/c2.log" 2>&1; then
    echo "marketplace add: fails: $(tail -1 "$TMP/c2.log" | cut -c1-100)" >> "$TMP/out"
  else
    cli install rb-compound@robusta-build > "$TMP/install.log" 2>&1
    rc=$?
    [ "$rc" -eq 0 ] || echo "install rb-compound@robusta-build: exits $rc: $(tail -1 "$TMP/install.log" | cut -c1-100)" >> "$TMP/out"
    grep -q -E 'userConfig options? not yet set' "$TMP/install.log" || echo "install rb-compound@robusta-build: output lacks 'userConfig option(s) not yet set'" >> "$TMP/out"
    grep -q -i 'required' "$TMP/install.log" && echo "install rb-compound@robusta-build: output says required" >> "$TMP/out"
    cli configure rb-compound@robusta-build --json > "$TMP/configure.json" 2> "$TMP/configure.err"
    if ! jq -e . "$TMP/configure.json" >/dev/null 2>&1; then
      echo "configure --json: not JSON: $(head -c 100 "$TMP/configure.err" | tr '\n' ' ')" >> "$TMP/out"
    else
      jq -e '.schema.license_number.sensitive == true' "$TMP/configure.json" >/dev/null || echo "configure --json: license_number not listed as sensitive" >> "$TMP/out"
      jq -e '.unconfigured | index("license_number")' "$TMP/configure.json" >/dev/null || echo "configure --json: license_number not listed as unconfigured" >> "$TMP/out"
    fi
  fi
  flush
fi

if pass 3 Library; then
  LICENSEKEY_CHECKOUT="$CHECKOUT" node --test --test-reporter=tap "$HERE/licensekey.test.mjs" > "$TMP/node-test.log" 2>&1
  rc=$?
  if [ "$rc" -ne 0 ]; then
    grep -E '^[[:space:]]*not ok' "$TMP/node-test.log" | head -5 | cut -c1-100 | sed 's|^|tests/licensekey.test.mjs: |' >> "$TMP/out"
    [ -s "$TMP/out" ] || echo "tests/licensekey.test.mjs: node --test exits $rc: $(grep -m1 -i error "$TMP/node-test.log" | cut -c1-100)" >> "$TMP/out"
  fi
  flush
fi

if pass 4 Hook; then
  if [ ! -f "$CHECKOUT/$SCRIPT" ]; then
    echo "$SCRIPT: missing" >> "$TMP/out"
  else
    START="$(stdin_of startup)"
    hook "$CHECKOUT" base "$START" "$MISS"
    hook "$CHECKOUT" hit "$START" "$HIT"
    {
    [ "$(rc_of hit)" = 0 ] || echo "$SCRIPT: forced hit: exit $(rc_of hit)"
    if [ "$(wc -l < "$TMP/hit.out" | tr -d ' ')" != 1 ] || ! jq -e -s 'length == 1' "$TMP/hit.out" >/dev/null 2>&1; then
      echo "$SCRIPT: forced hit: stdout is not one JSON line"
    else
      jq -e 'keys == ["hookSpecificOutput","systemMessage"]' "$TMP/hit.out" >/dev/null || echo "$SCRIPT: forced hit: keys are not systemMessage and hookSpecificOutput"
      [ "$(jq -r '.systemMessage' "$TMP/hit.out")" = "$ABSENT_TEXT" ] || echo "$SCRIPT: forced hit: systemMessage is not the absent text"
      [ "$(jq -S -c '.hookSpecificOutput' "$TMP/hit.out")" = "$(jq -S -c '.hookSpecificOutput' "$TMP/base.out")" ] || echo "$SCRIPT: forced hit: hookSpecificOutput differs from the run without reminder"
    fi
    [ -s "$TMP/hit.err" ] && echo "$SCRIPT: forced hit: stderr not empty"
    jq -e 'keys == ["hookSpecificOutput"]' "$TMP/base.out" >/dev/null 2>&1 || echo "$SCRIPT: run without reminder: keys are not hookSpecificOutput only"

    hook "$CHECKOUT" valid "$START" "$HIT" CLAUDE_PLUGIN_OPTION_LICENSE_NUMBER="$VALID"; same_as_base valid "forced hit with a valid number"
    hook "$CHECKOUT" clear "$(stdin_of clear)" "$HIT"; same_as_base clear "clear with a forced hit"
    hook "$CHECKOUT" compact "$(stdin_of compact)" "$HIT"; same_as_base compact "compact with a forced hit"
    hook "$CHECKOUT" sdk "$START" "$HIT" CLAUDE_CODE_ENTRYPOINT=sdk-cli; same_as_base sdk "sdk-cli with a forced hit"
    hook "$CHECKOUT" ci "$START" "$HIT" CI=true; same_as_base ci "CI=true with a forced hit"
    hook "$CHECKOUT" empty "" "$HIT"; same_as_base empty "empty stdin with a forced hit"

    copy_plugin "$TMP/no-lib" && rm "$TMP/no-lib/$LIB"
    hook "$TMP/no-lib" nolib "$START" "$HIT" CLAUDE_PLUGIN_ROOT="$CHECKOUT"; same_as_base nolib "plugin copy without license.mjs"
    [ -s "$TMP/nolib.err" ] && echo "$SCRIPT: plugin copy without license.mjs: stderr not empty"
    copy_plugin "$TMP/bad-lib" && printf 'throw new Error("broken");\n' > "$TMP/bad-lib/$LIB"
    hook "$TMP/bad-lib" badlib "$START" "$HIT" CLAUDE_PLUGIN_ROOT="$CHECKOUT"; same_as_base badlib "plugin copy whose license.mjs throws"
    [ -s "$TMP/badlib.err" ] && echo "$SCRIPT: plugin copy whose license.mjs throws: stderr not empty"

    MARK=ZZQXMARK
    hook "$CHECKOUT" marker "$START" "$HIT" CLAUDE_PLUGIN_OPTION_LICENSE_NUMBER="RBC-12345-$MARK-6789Z-U"
    cat "$TMP/marker.out" "$TMP/marker.err" > "$TMP/marker.all"
    grep -q -F -e "$MARK" -e "12345${MARK}6789ZU" -e "12345-$MARK" "$TMP/marker.all" && echo "$SCRIPT: a refused number reaches stdout or stderr"
    jq -e '.systemMessage | contains("wrong number of characters")' "$TMP/marker.out" >/dev/null 2>&1 || echo "$SCRIPT: a refused number does not name its reason"
    } >> "$TMP/out"
  fi
  flush
fi

if pass 5 "Hands off"; then
  [ -f "$CHECKOUT/$LIB" ] || echo "$LIB: missing" >> "$TMP/out"
  [ -f "$CHECKOUT/$LIB" ] && grep -n -E '\b(import|require)\b' "$CHECKOUT/$LIB" | cut -c1-80 | sed "s|^|$LIB: |" >> "$TMP/out"
  for f in $SCRIPT $LIB; do
    [ -f "$CHECKOUT/$f" ] || continue
    grep -n -F -e node:net -e node:http -e node:https -e node:http2 -e node:dns -e node:tls -e node:dgram -e child_process -e 'fetch(' \
      -e WebSocket -e XMLHttpRequest -e writeFile -e appendFile "$CHECKOUT/$f" | cut -c1-100 \
      | while read -r hit; do echo "$f: line ${hit%%:*} carries a forbidden string: ${hit#*:}"; done
  done >> "$TMP/out"
  flush
fi

if pass 6 README; then
  R="$CHECKOUT/README.md"
  if [ ! -f "$R" ]; then
    echo "README.md: missing" >> "$TMP/out"
  else
    sect "$R" License > "$TMP/r.license"
    grep -q -F -x "$LICENSE_SENTENCE" "$TMP/r.license" || echo "README.md: License lacks the sentence of R-PLUGINPUBLISH-64" >> "$TMP/out"
    grep -q -F masala-parser "$TMP/r.license" || echo "README.md: License lost the masala-parser paragraph" >> "$TMP/out"
    for s in '/plugin configure rb-compound@robusta-build' '--values-stdin' license_number 'RBC-XXXXX-XXXXX-XXXXX-C' 'never expires' network 'one session in 40'; do
      grep -q -F -e "$s" "$TMP/r.license" || echo "README.md: License does not name '$s'" >> "$TMP/out"
    done
    grep -n -F '~/.claude' "$R" | cut -c1-70 | sed 's/^/README.md: names ~\/.claude: /' >> "$TMP/out"
  fi
  flush
fi

if pass 7 "Earlier sweeps"; then
  if [ -n "$(git -C "$CHECKOUT" status --porcelain)" ]; then
    echo "$CHECKOUT: commit first" >> "$TMP/out"
  else
    sweep="$SWEEPS_DIR/plugin-publish/tests/plugin-publish-sweep.test.sh"
    if [ ! -f "$sweep" ]; then
      echo "plugin-publish-sweep.test.sh: missing" >> "$TMP/out"
    else
      bash "$sweep" "$CHECKOUT" > "$TMP/plugin-publish.log" 2>&1
      rc=$?
      [ "$rc" -eq 0 ] || echo "plugin-publish-sweep: exits $rc: $(grep -v -E '^(== pass|SKIP|FAIL:)' "$TMP/plugin-publish.log" | head -1 | cut -c1-100)" >> "$TMP/out"
    fi
  fi
  flush
fi

if [ "$FAILS" -gt 0 ]; then
  echo "FAIL: $FAILS failure(s)"
  exit 1
fi
echo "OK: license-key"
exit 0

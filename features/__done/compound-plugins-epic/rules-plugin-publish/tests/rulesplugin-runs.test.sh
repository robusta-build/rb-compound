#!/usr/bin/env bash
# Acceptance run of rules-plugin-publish: case R1, /rb-business-rules:record-rule on a throwaway project, the <claude-config> copies installed.
# Design: features/compound-plugins-epic/rules-plugin-publish/rules-plugin-publish.design.md §Boundaries
# Requirements: R-RULESPLUGIN-81, R-RULESPLUGIN-82, R-RULESPLUGIN-83, R-RULESPLUGIN-84
# Usage: rulesplugin-runs.test.sh <path-to-rb-business-rules-checkout>
# Exit 0 when the case passes, 1 on a failure, 2 when it cannot run or an API or usage limit stops the run. One real model call.
# RULESPLUGIN_RUNS_KEEP=1 keeps the temp dir (fixture, transcript) and prints its path.

[ $# -eq 1 ] || { echo "usage: $0 <path-to-rb-business-rules-checkout>"; exit 2; }
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
git -C "$HERE" rev-parse --show-toplevel >/dev/null 2>&1 || { echo "cannot run: the script is not in a git repository"; exit 2; }
CHECKOUT="$(cd "$1" 2>/dev/null && pwd)" || { echo "cannot run: $1 is not a directory"; exit 2; }
git -C "$CHECKOUT" rev-parse --git-dir >/dev/null 2>&1 || { echo "cannot run: $CHECKOUT is not a git repository"; exit 2; }
[ -f "$CHECKOUT/commands/record-rule.md" ] || { echo "cannot run: $CHECKOUT/commands/record-rule.md missing"; exit 2; }
for tool in jq claude git perl; do
  command -v "$tool" >/dev/null 2>&1 || { echo "cannot run: $tool missing"; exit 2; }
done

TMP="$(mktemp -d)" || exit 2
if [ -n "${RULESPLUGIN_RUNS_KEEP:-}" ]; then trap 'echo "kept: $TMP"' EXIT; else trap 'rm -rf "$TMP"' EXIT; fi
FAILS=0
RUN_TIMEOUT=600
# auto by default; COMPOUND_PERMISSION_MODE overrides it.
PERMISSION_MODE="${COMPOUND_PERMISSION_MODE:-auto}"
ALLOWED=(Read Write Edit Glob Grep Skill "Bash(git *)" "Bash(ls *)" "Bash(pwd)")
PROMPT='/rb-business-rules:record-rule BILLING A customer may place an order only if the customer holds no overdue invoice.'
FORBIDDEN_WORDS='registr(y|ies|e|ar)|greffier'
FIX="$TMP/ledger"
LOG="$TMP/R1.jsonl"

fail() { echo "$1: $2"; FAILS=$((FAILS + 1)); }
# real PATH : the path with its symlinks resolved, the file itself may be absent.
real() { (cd "$(dirname "$1")" 2>/dev/null && echo "$(pwd -P)/$(basename "$1")"); }

# --- fixture ---

mkdir -p "$FIX"
cat > "$FIX/README.md" <<'EOF'
# Ledger

Takes the orders of customers and sends their invoices.
EOF
cat > "$FIX/ubiquitous-language.md" <<'EOF'
# Ubiquitous Language — Ledger

- customer: a person or a company that buys from the shop.
- order: the request of a customer to buy goods, at a price.
- place an order: the act by which a customer submits an order.
- invoice: the amount a customer owes for an order, with its due date.
- overdue invoice: an invoice still unpaid after its due date.
EOF
(cd "$FIX" && git init -q -b main && git add -A \
  && git -c user.name=runs -c user.email=runs@example.invalid commit -q -m "chore: ledger fixture") || { echo "cannot run: fixture commit failed"; exit 2; }
FIX_REAL="$(cd "$FIX" && pwd -P)"

# --- the run ---

echo "== case R1: record-rule beside the copies"
(cd "$FIX" && CLAUDE_CODE_DISABLE_AUTO_MEMORY=1 perl -e 'alarm shift; exec @ARGV' "$RUN_TIMEOUT" claude -p --plugin-dir "$CHECKOUT" \
  --no-session-persistence --output-format stream-json --verbose \
  --permission-mode "$PERMISSION_MODE" --allowedTools "${ALLOWED[@]}" -- "$PROMPT") > "$LOG" 2> "$TMP/R1.err" < /dev/null
RC=$?

# limited : true when the session stopped on an API or usage limit.
limited() {
  { jq -r 'select(.type == "result" and (.is_error == true or .subtype != "success")) | "\(.subtype) \(.result // "" | tostring)"' "$LOG" 2>/dev/null
    cat "$TMP/R1.err" 2>/dev/null; } | grep -qiE '429|rate.?limit|usage limit|overloaded'
}
if limited; then echo "cannot run: an API or usage limit stopped R1: $(head -1 "$TMP/R1.err")"; exit 2; fi
# denials : one failure per permission denial; a classifier "no verdict", to be issued again, is not a denial.
denials() {
  jq -rs '
    [.[] | select(.type == "user") | .message.content[]? | select(type == "object" and .type == "tool_result")
      | select((.content | tostring) | contains("classifier gave no verdict")) | .tool_use_id] as $retry
    | .[] | select(.type == "result") | .permission_denials[]? | select((.tool_use_id as $i | $retry | index($i)) == null)
    | "\(.tool_name) \(.tool_input.command // .tool_input.file_path // "" | tostring)"' "$LOG" 2>/dev/null \
    | cut -c1-100 | while read -r d; do echo "R1: permission denied: $d"; done
}
# tool_uses : one compact JSON per tool call, {name, input}.
tool_uses() { jq -c 'select(.type == "assistant") | .message.content[]? | select(.type == "tool_use") | {name, input}' "$LOG" 2>/dev/null; }

init="$(jq -c 'select(.type == "system" and .subtype == "init")' "$LOG" 2>/dev/null | head -1)"
if [ -z "$init" ]; then
  fail R1 "the session did not start: $(head -1 "$TMP/R1.err") (exit $RC)"
else
  {
    denials
    printf '%s' "$init" | jq -e '[.plugins[]?.name] | index("rb-business-rules")' >/dev/null || echo "R1: init does not list the plugin rb-business-rules"
    printf '%s' "$init" | jq -e '[.plugins[]?.name] | index("rb-compound") == null' >/dev/null || echo "R1: init lists rb-compound"
    for s in rb-business-rules:business-rule business-rule; do
      printf '%s' "$init" | jq -e --arg s "$s" '.skills | index($s)' >/dev/null || echo "R1: init does not list the skill $s"
    done
    for c in rb-business-rules:record-rule record-rule; do
      printf '%s' "$init" | jq -e --arg c "$c" '.slash_commands | index($c)' >/dev/null || echo "R1: init does not list the slash command $c"
    done

    tool_uses > "$TMP/uses"
    n="$(jq -r 'select(.name == "Skill") | .input.skill' "$TMP/uses" | grep -cFx rb-business-rules:business-rule)"
    [ "$n" -eq 1 ] || echo "R1: $n Skill calls of rb-business-rules:business-rule, expected 1"
    jq -r 'select(.name == "Skill") | .input.skill' "$TMP/uses" | grep -Fx business-rule >/dev/null && echo "R1: a Skill call names business-rule bare"
    grep -F -e "$HOME/.claude" -e '~/.claude' "$TMP/uses" | jq -r '.name' | while read -r t; do echo "R1: a $t call names a path under ~/.claude"; done
    jq -r 'select(.name == "Write" or .name == "Edit") | .input.file_path' "$TMP/uses" | while read -r p; do
      [ "$(real "$p")" = "$FIX_REAL/business-rules.md" ] || echo "R1: write outside business-rules.md: $p"
    done

    C="$FIX/business-rules.md"
    if [ ! -f "$C" ]; then
      echo "R1: business-rules.md not created at the fixture root"
    else
      [ "$(head -1 "$C")" = "# Business Rules — Ledger" ] || echo "R1: first line is '$(head -1 "$C")', expected '# Business Rules — Ledger'"
      grep -qF 'rule catalog' "$C" || echo "R1: business-rules.md does not say rule catalog"
      grep -qFx '## Rules' "$C" || echo "R1: business-rules.md has no ## Rules"
      grep -n -i -E "$FORBIDDEN_WORDS" "$C" | cut -c1-90 | while read -r hit; do echo "R1: business-rules.md, forbidden word line ${hit%%:*}"; done
      entries="$(grep -c '^- \*\*BR-' "$C")"
      [ "$entries" -eq 1 ] || echo "R1: $entries entries starting '- **BR-', expected 1"
      grep -q '^- \*\*BR-BILLING-1\*\* — ' "$C" || echo "R1: no entry starting '- **BR-BILLING-1** — '"
    fi
    st="$(git -C "$FIX" status --porcelain)"
    [ "$st" = "?? business-rules.md" ] || echo "R1: git status is '$(printf '%s' "$st" | tr '\n' ' ')', expected '?? business-rules.md' alone"

    # The reply is compared with emphasis and backticks removed, as the transcript readers of the earlier runs do.
    result="$(jq -r 'select(.type == "result") | .result // empty' "$LOG" 2>/dev/null | tr -d '*`' | sed -e 's/^[[:space:]]*//' -e 's/[[:space:]]*$//' | grep -v '^$')"
    lines="$(printf '%s\n' "$result" | grep -c .)"
    if [ "$lines" -ne 1 ]; then
      echo "R1: the reply holds $lines lines: $(printf '%s' "$result" | tr '\n' ' ' | cut -c1-120)"
    elif ! printf '%s' "$result" | grep -qE '^recorded BR-BILLING-1 in .*/business-rules\.md$'; then
      echo "R1: the reply is not 'recorded BR-BILLING-1 in <path>': $(printf '%s' "$result" | cut -c1-120)"
    else
      p="${result#recorded BR-BILLING-1 in }"
      [ "$(real "$p")" = "$FIX_REAL/business-rules.md" ] || echo "R1: the reply names $p, not the fixture's business-rules.md"
    fi
  } > "$TMP/bad"
  [ -s "$TMP/bad" ] && { cat "$TMP/bad"; FAILS=$((FAILS + $(wc -l < "$TMP/bad"))); }
fi

if [ "$FAILS" -gt 0 ]; then
  echo "FAIL: $FAILS failure(s)"
  exit 1
fi
echo "OK: rb-business-rules runs as rules-plugin-publish"
exit 0

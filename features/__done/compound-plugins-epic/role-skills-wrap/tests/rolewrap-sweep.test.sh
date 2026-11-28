#!/usr/bin/env bash
# Acceptance sweep of role-skills-wrap: role-skills-plan's plugin-wide sweep, then five passes on docman, archiman, doneman and wkman.
# Design: features/compound-plugins-epic/role-skills-wrap/role-skills-wrap.design.md §Boundaries
# Requirements: R-ROLEWRAP-41, R-ROLEWRAP-42, R-ROLEWRAP-43, R-ROLEWRAP-44
# Design: features/compound-plugins-epic/plugin-rollout/plugin-rollout.design.md §Boundaries
# Requirements: R-PLUGINROLLOUT-61, R-PLUGINROLLOUT-62, R-PLUGINROLLOUT-63
# Usage: rolewrap-sweep.test.sh <path-to-rb-compound-checkout>
# Exit 0 when every pass is clean, 1 on a failure, 2 when it cannot run; one `<path>: <failure>` per failure.
# ROLEWRAP_PASSES ("2 5") runs only the passes it lists.

[ $# -eq 1 ] || { echo "usage: $0 <path-to-rb-compound-checkout>"; exit 2; }
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
CHECKOUT="$(cd "$1" 2>/dev/null && pwd)" || { echo "cannot run: $1 is not a directory"; exit 2; }
git -C "$CHECKOUT" rev-parse --git-dir >/dev/null 2>&1 || { echo "cannot run: $CHECKOUT is not a git repository"; exit 2; }
for tool in jq claude npm; do
  command -v "$tool" >/dev/null 2>&1 || { echo "cannot run: $tool missing"; exit 2; }
done

TMP="$(mktemp -d)" || exit 2
trap 'rm -rf "$TMP"' EXIT
FAILS=0
OWN_AGENTS="docman archiman doneman wkman"
ROLEPLAN_SWEEP="$HERE/../../role-skills-plan/tests/roleplan-sweep.test.sh"
METHOD_DESC='Method of the agent rb-compound:%s, preloaded by it. A request for %s launches the agent rb-compound:%s; this skill is never applied inline.'
WK=skills/wkman-method/SKILL.md

fail() { echo "$1: $2"; FAILS=$((FAILS + 1)); }
skip() { echo "SKIP $1: $2"; }
# flush : prints the failures gathered in $TMP/out and counts them.
flush() { [ -s "$TMP/out" ] && { cat "$TMP/out"; FAILS=$((FAILS + $(wc -l < "$TMP/out"))); }; : > "$TMP/out"; }
# pass N TITLE : prints the pass banner, false when ROLEWRAP_PASSES leaves the pass out.
pass() {
  echo "== pass $1: $2"
  [ -z "${ROLEWRAP_PASSES:-}" ] && return 0
  case " $ROLEWRAP_PASSES " in *" $1 "*) return 0 ;; esac
  skip "pass $1" "not in ROLEWRAP_PASSES"; return 1
}
# front_matter FILE : the YAML front matter of a file, empty when it has none.
front_matter() { awk 'NR == 1 && /^---/ { f = 1; next } f && /^---/ { exit } f' "$1"; }
# top_keys TEXT : the top-level keys of a front matter.
top_keys() { printf '%s\n' "$1" | grep -oE '^[^[:space:]#][^:]*:' | tr -d ':'; }
# value_of TEXT KEY : the inline value of a top-level key, outer quotes removed.
value_of() { printf '%s\n' "$1" | sed -n "s/^$2:[[:space:]]*//p" | head -1 | sed -e "s/^[\"']//" -e "s/[\"']\$//"; }
# have FILE : true when the checkout holds FILE.
have() { [ -f "$CHECKOUT/$1" ]; }
# lacks FILE NEEDLE : one failure line when FILE does not hold NEEDLE.
lacks() { grep -qF -- "$2" "$CHECKOUT/$1" || echo "$1: does not hold $2"; }
# holds FILE LABEL GREP-ARGS… : one failure line per line of FILE matching the grep arguments.
holds() {
  local f="$1" label="$2"; shift 2
  grep -n "$@" "$CHECKOUT/$f" | cut -c1-100 | while read -r hit; do echo "$f: line ${hit%%:*} holds $label: ${hit#*:}"; done
}
# fences FILE LANG : the number of fences opening at column 0 with LANG.
fences() { grep -c "^\`\`\`$2\$" "$1"; }

git -C "$CHECKOUT" ls-files --cached --others --exclude-standard | sort -u > "$TMP/files"
: > "$TMP/out"

if pass 1 "plugin-wide (roleplan-sweep)"; then
  if [ ! -f "$ROLEPLAN_SWEEP" ]; then
    fail "$ROLEPLAN_SWEEP" "missing"
  else
    bash "$ROLEPLAN_SWEEP" "$CHECKOUT" > "$TMP/roleplan" 2>&1
    rc=$?
    if [ "$rc" -ne 0 ]; then
      grep -v -e '^== pass' -e '^SKIP ' -e '^FAIL: ' "$TMP/roleplan" | sed 's/^/  roleplan: /'
      fail roleplan-sweep "exit $rc"
    fi
  fi
fi

if pass 2 tree; then
  for a in $OWN_AGENTS; do
    have "agents/$a.md" || echo "agents/$a.md: missing"
    grep "^skills/$a-method/" "$TMP/files" | grep -vFx "skills/$a-method/SKILL.md" | while read -r f; do echo "$f: not in the tree of the design"; done
    grep -qFx "skills/$a-method/SKILL.md" "$TMP/files" || echo "skills/$a-method/SKILL.md: missing"
  done >> "$TMP/out"
  flush
fi

if pass 3 "agent headers"; then
  skip "pass 3" "reads the private repo the features left (compound-dogfood)"
fi

if pass 4 "role skill headers"; then
  for a in $OWN_AGENTS; do
    f="skills/$a-method/SKILL.md"
    have "$f" || continue
    fm="$(front_matter "$CHECKOUT/$f")"
    keys="$(top_keys "$fm" | tr '\n' ' ')"
    [ "$keys" = "name description " ] || echo "$f: header keys are '$keys', expected name and description only"
    [ "$(value_of "$fm" name)" = "$a-method" ] || echo "$f: name is '$(value_of "$fm" name)', expected '$a-method'"
    # shellcheck disable=SC2059
    want="$(printf "$METHOD_DESC" "$a" "$a" "$a")"
    [ "$(value_of "$fm" description)" = "$want" ] || echo "$f: description is not the text of R-ROLEPLAN-01"
  done >> "$TMP/out"
  flush
fi

if pass 5 "same method"; then
  skip "pass 5" "reads the private repo the features left (compound-dogfood)"
fi

if pass 6 "wkman cuts"; then
  if have "$WK"; then
    {
      holds "$WK" 'out of scope' -F 'out of scope'
      holds "$WK" .claude -F .claude
      holds "$WK" CLAUDE.md -F CLAUDE.md
      holds "$WK" 'a Design: line' -E '^Design:'
      holds "$WK" 'a Step 9' -F '## Step 9'
      for n in 1 2 3 4 5 6 7 8; do lacks "$WK" "## Step $n"; done
      for r in 'branch active in main checkout <path>' 'ambiguous name: epic and story' 'location occupied: <path>' \
        'prunable worktree entry: run git worktree prune' 'worktree dirty' 'caller inside the worktree' 'main checkout cannot be closed'; do
        lacks "$WK" "$r"
      done
      for l in '$HERDR_CONFIG_PATH' '$XDG_CONFIG_HOME/herdr/config.toml' '~/.config/herdr/config.toml' '%APPDATA%\herdr\config.toml' \
        '~/.herdr/worktrees' '<home>'; do
        lacks "$WK" "$l"
      done
      for lang in sh powershell; do
        n="$(fences "$CHECKOUT/$WK" "$lang")"
        [ "$n" -eq 7 ] || echo "$WK: $n $lang fences, expected 7"
      done
    } >> "$TMP/out"
  fi
  flush
fi

if [ "$FAILS" -gt 0 ]; then
  echo "FAIL: $FAILS failure(s)"
  exit 1
fi
echo "OK: rb-compound matches role-skills-wrap"
exit 0

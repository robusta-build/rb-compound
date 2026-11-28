#!/usr/bin/env bash
# Acceptance sweep of role-skills-build: role-skills-plan's plugin-wide sweep, then six passes on the paths of this story.
# Design: features/compound-plugins-epic/role-skills-build/role-skills-build.design.md §Boundaries
# Requirements: R-ROLEBUILD-81, R-ROLEBUILD-82, R-ROLEBUILD-83, R-ROLEBUILD-84
# Design: features/compound-plugins-epic/agents-english/agents-english.design.md §Boundaries (B4–B6 sweeps), R-AGENTSENGLISH-81
# Design: features/compound-plugins-epic/plugin-rollout/plugin-rollout.design.md §Boundaries
# Requirements: R-PLUGINROLLOUT-61, R-PLUGINROLLOUT-62, R-PLUGINROLLOUT-63
# Usage: rolebuild-sweep.test.sh <path-to-rb-compound-checkout>
# Exit 0 when every pass is clean, 1 on a failure, 2 when it cannot run; one `<path>: <failure>` per failure.
# ROLEBUILD_PASSES ("2 5") runs only the passes it lists; ROLEBUILD_KEEP=1 keeps the temp dir and prints its path.

[ $# -eq 1 ] || { echo "usage: $0 <path-to-rb-compound-checkout>"; exit 2; }
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
CHECKOUT="$(cd "$1" 2>/dev/null && pwd)" || { echo "cannot run: $1 is not a directory"; exit 2; }
git -C "$CHECKOUT" rev-parse --git-dir >/dev/null 2>&1 || { echo "cannot run: $CHECKOUT is not a git repository"; exit 2; }
for tool in jq claude; do
  command -v "$tool" >/dev/null 2>&1 || { echo "cannot run: $tool missing"; exit 2; }
done

TMP="$(mktemp -d)" || exit 2
if [ -n "${ROLEBUILD_KEEP:-}" ]; then trap 'echo "kept: $TMP"' EXIT; else trap 'rm -rf "$TMP"' EXIT; fi
FAILS=0
OWN_AGENTS="designman tddman codeman fixman"
ROLEPLAN_SWEEP="$HERE/../../role-skills-plan/tests/roleplan-sweep.test.sh"
CR_REFS=skills/compound-routine/references
METHOD_DESC='Method of the agent rb-compound:%s, preloaded by it. A request for %s launches the agent rb-compound:%s; this skill is never applied inline.'

fail() { echo "$1: $2"; FAILS=$((FAILS + 1)); }
skip() { echo "SKIP $1: $2"; }
# flush : prints the failures gathered in $TMP/out and counts them.
flush() { [ -s "$TMP/out" ] && { cat "$TMP/out"; FAILS=$((FAILS + $(wc -l < "$TMP/out"))); }; : > "$TMP/out"; }
# selected N : true when pass N is to run, per ROLEBUILD_PASSES.
selected() { [ -z "${ROLEBUILD_PASSES:-}" ] && return 0; case " $ROLEBUILD_PASSES " in *" $1 "*) return 0 ;; esac; return 1; }
# pass N TITLE : prints the pass banner, false when the pass is not selected.
pass() { echo "== pass $1: $2"; selected "$1" || { skip "pass $1" "not in ROLEBUILD_PASSES"; return 1; }; }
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
      fail roleplan-sweep.test.sh "exits $rc: $(tail -1 "$TMP/roleplan")"
    fi
  fi
fi

if pass 2 tree; then
  {
    for a in $OWN_AGENTS; do echo "agents/$a.md"; echo "skills/$a-method/SKILL.md"; done
    echo skills/designman-method/assets/design.template.md
    echo skills/designman-method/references/bulk.md
  } | sort > "$TMP/tree"
  grep -E '^(agents/(designman|tddman|codeman|fixman)\.md|skills/(designman|tddman|codeman|fixman)-method/)' "$TMP/files" > "$TMP/owned"
  {
    comm -23 "$TMP/tree" "$TMP/owned" | while read -r f; do echo "$f: missing"; done
    comm -13 "$TMP/tree" "$TMP/owned" | while read -r f; do echo "$f: not in the tree of the design"; done
    grep '^skills/bulk/' "$TMP/files" | while read -r f; do echo "$f: bulk is not a skill of the plugin"; done
    for f in "$CR_REFS/ubiquitous-language.md" "$CR_REFS/progress.md"; do have "$f" || echo "$f: missing"; done
  } >> "$TMP/out"
  flush
fi

if pass 3 headers; then
  for a in $OWN_AGENTS; do
    f="agents/$a.md"
    have "$f" || continue
    case "$a" in
      designman) model=opus; effort=high; tools="Read, Write, Edit, Glob, Grep, Bash, Skill" ;;  # Edit added by Nicolas
      fixman) model=sonnet; effort=medium; tools="Read, Write, Edit, Glob, Grep, Bash, Skill" ;;  # Edit beyond the design (D144 pattern)
      *) model=sonnet; effort=medium; tools="" ;;
    esac
    fm="$(front_matter "$CHECKOUT/$f")"
    [ "$(value_of "$fm" name)" = "$a" ] || echo "$f: name is '$(value_of "$fm" name)', expected '$a'"
    [ "$(value_of "$fm" model)" = "$model" ] || echo "$f: model is '$(value_of "$fm" model)', expected $model"
    [ "$(value_of "$fm" effort)" = "$effort" ] || echo "$f: effort is '$(value_of "$fm" effort)', expected $effort"
    if [ -z "$tools" ]; then
      printf '%s\n' "$fm" | grep -q '^tools:' && echo "$f: carries tools, expected none (every tool inherited)"
    else
      [ "$(value_of "$fm" tools)" = "$tools" ] || echo "$f: tools is '$(value_of "$fm" tools)', expected '$tools'"
    fi
    printf '%s\n' "$fm" | grep -q '^color:' && echo "$f: carries color"
    printf '%s\n' "$fm" | grep -qE "^[[:space:]]+-[[:space:]]*rb-compound:$a-method[[:space:]]*$" || echo "$f: skills does not list rb-compound:$a-method"
  done >> "$TMP/out"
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

if pass 4 cuts; then
  {
    for a in tddman codeman; do
      f="skills/$a-method/SKILL.md"
      have "$f" || continue
      holds "$f" roadmap -i -F roadmap
      holds "$f" 'Next:' -F 'Next:'
      holds "$f" cargo -F cargo
      lacks "$f" compound-routine/references/progress.md
      lacks "$f" 'Progress (counts'
      for n in '## Closing checklist' '1. `rb-compound:checker` was called with the Skill tool' \
        '2. `rb-compound:code-comments` was called with the Skill tool' '3. The header of the entry file of every touched package has a `Design:` line' \
        "4. Fix document, when the task holds" 'Status is computed, never kept'; do
        lacks "$f" "$n"
      done
    done
    D=skills/designman-method
    if have "$D/SKILL.md"; then
      holds "$D/SKILL.md" 'a gauge cell' -F '█'
      holds "$D/SKILL.md" 'the gauge arithmetic' -F 'floor('
      holds "$D/SKILL.md" 'rb-compound:bulk' -E 'rb-compound:bulk([^A-Za-z0-9_-]|$)'
      for n in assets/design.template.md references/bulk.md compound-routine/references/ubiquitous-language.md compound-routine/references/progress.md; do
        lacks "$D/SKILL.md" "$n"
      done
    fi
    have "$D/assets/design.template.md" && holds "$D/assets/design.template.md" 'the data contract' -i -F -e 'contrat de données' -e 'data contract'
    F=skills/fixman-method/SKILL.md
    if have "$F"; then
      lacks "$F" compound-routine/references/ubiquitous-language.md
      lacks "$F" rb-compound:schematic
    fi
  } >> "$TMP/out"
  flush
fi

if pass 5 copy; then
  skip "pass 5" "reads the private repo the features left (compound-dogfood)"
fi

if pass 6 untouched; then
  skip "pass 6" "reads the private repo the features left (compound-dogfood)"
fi

if pass 7 listing; then
  mkdir -p "$TMP/config"
  {
    CLAUDE_CONFIG_DIR="$TMP/config" claude plugin marketplace add "$CHECKOUT" > "$TMP/add" 2>&1 || echo "$CHECKOUT: claude plugin marketplace add exits $?"
    CLAUDE_CONFIG_DIR="$TMP/config" claude plugin install rb-compound@robusta-build > "$TMP/install" 2>&1 || echo "rb-compound@robusta-build: claude plugin install exits $?"
    CLAUDE_CONFIG_DIR="$TMP/config" claude plugin details rb-compound > "$TMP/details" 2>&1
    skills=" $(sed -n 's/^[[:space:]]*Skills ([0-9]*)[[:space:]]*//p' "$TMP/details" | tr -d ' ' | tr ',' ' ') "
    agents=" $(sed -n 's/^[[:space:]]*Agents ([0-9]*)[[:space:]]*//p' "$TMP/details" | tr -d ' ' | tr ',' ' ') "
    for a in $OWN_AGENTS; do
      case "$agents" in *" $a "*) ;; *) echo "rb-compound: details does not list the agent $a" ;; esac
      case "$skills" in *" $a-method "*) ;; *) echo "rb-compound: details does not list the skill $a-method" ;; esac
    done
  } >> "$TMP/out"
  flush
fi

if [ "$FAILS" -gt 0 ]; then
  echo "FAIL: $FAILS failure(s)"
  exit 1
fi
echo "OK: rb-compound matches role-skills-build"
exit 0

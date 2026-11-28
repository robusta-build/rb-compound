#!/usr/bin/env bash
# Acceptance sweep of role-skills-plan: six plugin-wide passes on a checkout of rb-compound, five passes on the paths of this story.
# Design: features/compound-plugins-epic/role-skills-plan/role-skills-plan.design.md §Boundaries
# Requirements: R-ROLEPLAN-81, R-ROLEPLAN-82, R-ROLEPLAN-83, R-ROLEPLAN-84
# Pass 6 drops `commit` from the names and ignores `boss` in agents/boss.md and under skills/boss-method/: R-BOSSAGENT-83 (boss-agent design).
# Design: features/compound-plugins-epic/plugin-rollout/plugin-rollout.design.md §Boundaries
# Requirements: R-PLUGINROLLOUT-61, R-PLUGINROLLOUT-62, R-PLUGINROLLOUT-63
# Usage: roleplan-sweep.test.sh <path-to-rb-compound-checkout>
# Exit 0 when every pass is clean, 1 on a failure, 2 when it cannot run; one `<path>: <failure>` per failure.

[ $# -eq 1 ] || { echo "usage: $0 <path-to-rb-compound-checkout>"; exit 2; }
CHECKOUT="$(cd "$1" 2>/dev/null && pwd)" || { echo "cannot run: $1 is not a directory"; exit 2; }
git -C "$CHECKOUT" rev-parse --git-dir >/dev/null 2>&1 || { echo "cannot run: $CHECKOUT is not a git repository"; exit 2; }
for tool in jq claude npm; do
  command -v "$tool" >/dev/null 2>&1 || { echo "cannot run: $tool missing"; exit 2; }
done

TMP="$(mktemp -d)" || exit 2
trap 'rm -rf "$TMP"' EXIT
FAILS=0
AGENTS_ALL="archiman boss bsman bulkman codeman designman docman doneman epicman fixman storyman tddman wkman"
OWN_AGENTS="epicman storyman bsman bulkman"
HEADER_KEYS="|name|description|license|compatibility|metadata|allowed-tools|"
AGENT_KEYS="|name|description|skills|model|effort|tools|"
CR="$(printf '\r')"

fail() { echo "$1: $2"; FAILS=$((FAILS + 1)); }
skip() { echo "SKIP $1: $2"; }
# flush : prints the failures gathered in $TMP/out and counts them.
flush() { [ -s "$TMP/out" ] && { cat "$TMP/out"; FAILS=$((FAILS + $(wc -l < "$TMP/out"))); }; : > "$TMP/out"; }
# front_matter FILE : the YAML front matter of a file, empty when it has none.
front_matter() { awk 'NR == 1 && /^---/ { f = 1; next } f && /^---/ { exit } f' "$1"; }
# body FILE : the lines after the front matter.
body() { awk 'NR == 1 && /^---/ { f = 1; next } f == 1 && /^---/ { f = 2; next } f != 1' "$1"; }
# top_keys TEXT : the top-level keys of a front matter.
top_keys() { printf '%s\n' "$1" | grep -oE '^[^[:space:]#][^:]*:' | tr -d ':'; }
# value_of TEXT KEY : the inline value of a top-level key, quotes removed.
value_of() { printf '%s\n' "$1" | sed -n "s/^$2:[[:space:]]*//p" | head -1 | tr -d "\"'"; }
# spans FILE : each backticked span of a file, then each line of its fenced blocks, one per line.
spans() {
  awk -F'`' '/^[[:space:]]*```/ { next } { for (i = 2; i <= NF; i += 2) if ($i != "") print $i }' "$1"
  awk '/^[[:space:]]*```/ { f = !f; next } f { sub(/^[[:space:]]+/, ""); print }' "$1"
}

git -C "$CHECKOUT" ls-files --cached --others --exclude-standard | sort -u > "$TMP/files"
: > "$TMP/out"

echo "== pass 1: files"
git -C "$CHECKOUT" ls-files -s -- . ':(exclude)features' | awk '$1 != "100644" { print $4 ": mode " $1 " in the index, expected 100644" }' >> "$TMP/out"
while read -r f; do
  p="$CHECKOUT/$f"
  if [ -L "$p" ]; then echo "$f: symlink"; continue; fi
  [ -f "$p" ] || continue
  [ -x "$p" ] && echo "$f: executable bit set"
  LC_ALL=C grep -q "$CR" "$p" && echo "$f: CR byte"
done < <(grep -v '^features/' "$TMP/files") >> "$TMP/out"
flush

echo "== pass 2: manifests"
for m in .claude-plugin/plugin.json .claude-plugin/marketplace.json; do
  [ -f "$CHECKOUT/$m" ] || { fail "$m" "missing"; continue; }
  jq -e '[paths | select(.[-1] == "version")] | length == 0' "$CHECKOUT/$m" >/dev/null 2>&1 || fail "$m" "version key present, or not valid JSON"
done
mkdir -p "$TMP/config"
CLAUDE_CONFIG_DIR="$TMP/config" claude plugin validate "$CHECKOUT" > "$TMP/validate" 2>&1
rc=$?
[ "$rc" -eq 0 ] || fail .claude-plugin "claude plugin validate exits $rc: $(grep -m1 '✘' "$TMP/validate")"

echo "== pass 3: skill headers"
grep -E '^skills/[^/]+/SKILL\.md$' "$TMP/files" | while read -r f; do
  [ -f "$CHECKOUT/$f" ] || continue
  fm="$(front_matter "$CHECKOUT/$f")"
  [ -n "$fm" ] || { echo "$f: no front matter"; continue; }
  top_keys "$fm" | while read -r key; do
    case "$HEADER_KEYS" in *"|$key|"*) ;; *) echo "$f: field $key is not a standard field" ;; esac
  done
  want="$(basename "$(dirname "$f")")"
  name="$(value_of "$fm" name)"
  [ "$name" = "$want" ] || echo "$f: name is '$name', expected '$want'"
  printf '%s\n' "$fm" | grep -q 'disable-model-invocation' && echo "$f: carries disable-model-invocation"
done >> "$TMP/out"
flush

echo "== pass 4: outside reads"
while read -r f; do
  [ -f "$CHECKOUT/$f" ] || continue
  case "$f" in
    agents/wkman.md|skills/wkman-method/*)
      sed -e 's|~/\.config/herdr/config\.toml||g' -e 's|~/\.herdr/worktrees||g' "$CHECKOUT/$f" > "$TMP/scan" ;;
    *) cp "$CHECKOUT/$f" "$TMP/scan" ;;
  esac
  grep -n -i -F -e '~/' -e '$HOME' -e '%USERPROFILE%' -e '/Users/' -e '/home/' -e 'rooftop' -e 'humanize' "$TMP/scan" \
    | cut -c1-100 | while read -r hit; do echo "$f: line ${hit%%:*} reads outside or names a forbidden string: ${hit#*:}"; done
done < <(grep -v '^features/' "$TMP/files") >> "$TMP/out"
flush

echo "== pass 5: thin agents"
grep -E '^agents/[^/]+\.md$' "$TMP/files" | while read -r f; do
  [ -f "$CHECKOUT/$f" ] || continue
  a="$(basename "$f" .md)"
  fm="$(front_matter "$CHECKOUT/$f")"
  [ -n "$fm" ] || { echo "$f: no front matter"; continue; }
  top_keys "$fm" | while read -r key; do
    case "$AGENT_KEYS" in *"|$key|"*) ;; *) echo "$f: key $key is not a thin agent key" ;; esac
  done
  listed="$(printf '%s\n' "$fm" | awk '/^skills:/ { s = 1; sub(/^skills:[[:space:]]*/, ""); if ($0 != "") print; next } s && /^[[:space:]]+-/ { sub(/^[[:space:]]+-[[:space:]]*/, ""); print; next } { s = 0 }' | tr -d "\"'[]" | tr ',' '\n' | sed 's/^[[:space:]]*//; s/[[:space:]]*$//' | grep -v '^$')"
  [ "$listed" = "rb-compound:$a-method" ] || echo "$f: skills is '$(printf '%s' "$listed" | tr '\n' ' ')', expected rb-compound:$a-method alone"
  in_files="$(grep -cFx "skills/$a-method/SKILL.md" "$TMP/files")"
  [ "$in_files" -eq 1 ] || echo "$f: skills/$a-method/SKILL.md missing"
  lines="$(body "$CHECKOUT/$f" | grep -c '[^[:space:]]')"
  [ "$lines" -le 2 ] || echo "$f: body holds $lines non-empty lines, at most 2"
  body "$CHECKOUT/$f" | grep -qF "rb-compound:$a-method" || echo "$f: body does not name rb-compound:$a-method"
done >> "$TMP/out"
flush

echo "== pass 6: full names"
# name_alt [EXCLUDED] : the Compound names as an extended-regex alternation, `commit` and EXCLUDED left out.
name_alt() { { ls -1 "$CHECKOUT/skills" 2>/dev/null; printf '%s\n' $AGENTS_ALL; } | grep -vx -e commit -e "${1:-commit}" | sort -u | tr '\n' '|' | sed 's/|$//; s/\./\\./g'; }
NAMES="$(name_alt)"
NAMES_BUT_BOSS="$(name_alt boss)"
grep -E '^(agents/[^/]+\.md|skills/[^/]+-method/.+\.md|skills/brainstorm/SKILL\.md)$' "$TMP/files" | while read -r f; do
  [ -f "$CHECKOUT/$f" ] || continue
  case "$f" in agents/boss.md|skills/boss-method/*) names="$NAMES_BUT_BOSS" ;; *) names="$NAMES" ;; esac
  spans "$CHECKOUT/$f" | grep -E "^($names)([^A-Za-z0-9_-]|$)" | cut -c1-80 \
    | while read -r hit; do echo "$f: Compound name without rb-compound: prefix: $hit"; done
done >> "$TMP/out"
flush

echo "== pass 7: tree"
{
  for a in $OWN_AGENTS; do echo "agents/$a.md"; echo "skills/$a-method/SKILL.md"; done
  printf '%s\n' skills/epicman-method/assets/epic.template.md skills/storyman-method/assets/story.template.md \
    skills/bulkman-method/scripts/bulker.mjs skills/bulkman-method/scripts/masala-parser/masala-parser.mjs \
    skills/bulkman-method/scripts/masala-parser/LICENSE skills/brainstorm/SKILL.md
} | sort > "$TMP/tree"
grep -E '^(agents/(epicman|storyman|bsman|bulkman)\.md|skills/(epicman|storyman|bsman|bulkman)-method/|skills/brainstorm/)' "$TMP/files" > "$TMP/owned"
{
  comm -23 "$TMP/tree" "$TMP/owned" | while read -r f; do echo "$f: missing"; done
  comm -13 "$TMP/tree" "$TMP/owned" | while read -r f; do echo "$f: not in the tree of the design"; done
  grep '^bulker/' "$TMP/files" | while read -r f; do
    case "$f" in
      */dist/*|*/node_modules/*|*.archi.md) echo "$f: forbidden in bulker/" ;;
      bulker/package.json|bulker/package-lock.json|bulker/.gitignore|bulker/vite.config.ts|bulker/tsconfig.json|bulker/README.md|bulker/src/*|bulker/test/*) ;;
      *) echo "$f: not an entry of bulker/" ;;
    esac
  done
  for e in package.json package-lock.json .gitignore vite.config.ts tsconfig.json README.md; do
    grep -qFx "bulker/$e" "$TMP/files" || echo "bulker/$e: missing"
  done
  for d in src test; do grep -q "^bulker/$d/" "$TMP/files" || echo "bulker/$d/: missing"; done
} >> "$TMP/out"
flush

echo "== pass 8: the four headers"
for a in $OWN_AGENTS; do
  f="agents/$a.md"
  [ -f "$CHECKOUT/$f" ] || continue
  case "$a" in
    epicman) want="Read, Write, Edit, Glob, Grep, Bash, Skill" ;;
    storyman) want="Read, Write, Edit, Glob, Grep, Bash, Skill, Agent" ;;  # Edit added by Nicolas
    bsman) want="Read, Write, Edit, Glob, Grep, Bash, Skill" ;;
    bulkman) want="Read, Glob, Grep, Bash, Skill" ;;
  esac
  fm="$(front_matter "$CHECKOUT/$f")"
  [ "$(value_of "$fm" model)" = sonnet ] || echo "$f: model is '$(value_of "$fm" model)', expected sonnet"
  [ "$(value_of "$fm" effort)" = medium ] || echo "$f: effort is '$(value_of "$fm" effort)', expected medium"
  [ "$(value_of "$fm" tools)" = "$want" ] || echo "$f: tools is '$(value_of "$fm" tools)', expected '$want'"
  printf '%s\n' "$fm" | grep -q '^color:' && echo "$f: carries color"
done >> "$TMP/out"
flush

echo "== pass 9: cuts and launches"
{
  SM=skills/storyman-method
  if [ -d "$CHECKOUT/$SM" ]; then
    for w in sht Task; do
      grep -rnw --include='*.md' "$w" "$CHECKOUT/$SM" | sed "s|^$CHECKOUT/||" | cut -c1-100 \
        | while read -r hit; do echo "${hit%%:*}: carries the word $w: ${hit#*:}"; done
    done
    for a in docman archiman epicman doneman storyman; do
      spans "$CHECKOUT/$SM/SKILL.md" 2>/dev/null | grep -qF "rb-compound:$a" || echo "$SM/SKILL.md: no backticked span nor fenced line names rb-compound:$a"
    done
  fi
  for t in skills/epicman-method/assets/epic.template.md skills/storyman-method/assets/story.template.md; do
    [ -f "$CHECKOUT/$t" ] || continue
    grep -n -i -e 'contrat de données' -e 'data contract' -e 'rooftop-parser' "$CHECKOUT/$t" | cut -c1-100 \
      | while read -r hit; do echo "$t: data-contract bullet: ${hit#*:}"; done
  done
  BM=skills/bulkman-method/SKILL.md
  if [ -f "$CHECKOUT/$BM" ]; then
    grep -qF 'node --version' "$CHECKOUT/$BM" || echo "$BM: does not name node --version"
    grep -qF '20.11' "$CHECKOUT/$BM" || echo "$BM: does not name 20.11"
    grep -nw npm "$CHECKOUT/$BM" | cut -c1-100 | while read -r hit; do echo "$BM: carries npm: ${hit#*:}"; done
    spans "$CHECKOUT/$BM" | grep -E '^bulker( |$)' | while read -r hit; do echo "$BM: command starting with bulker: $hit"; done
  fi
} >> "$TMP/out"
flush

echo "== pass 10: fresh build"
if grep -q '^bulker/' "$TMP/files"; then
  mkdir -p "$TMP/rebuild"
  grep '^bulker/' "$TMP/files" | while read -r f; do
    [ -f "$CHECKOUT/$f" ] || continue
    mkdir -p "$TMP/rebuild/$(dirname "$f")" && cp "$CHECKOUT/$f" "$TMP/rebuild/$f"
  done
  built=1
  for step in "ci --prefer-offline" "test" "run build"; do
    (cd "$TMP/rebuild/bulker" && npm $step) > "$TMP/npm.log" 2>&1 || {
      fail bulker "npm $step exits $? in a fresh copy: $(grep -m1 -iE 'error|fail' "$TMP/npm.log" | cut -c1-80)"; built=0; break; }
  done
  if [ "$built" -eq 1 ]; then
    S=skills/bulkman-method/scripts
    { (cd "$TMP/rebuild/$S" 2>/dev/null && find . -type f); (cd "$CHECKOUT/$S" 2>/dev/null && find . -type f); } | sed 's|^\./||' | sort -u \
      | while read -r f; do
          cmp -s "$TMP/rebuild/$S/$f" "$CHECKOUT/$S/$f" || echo "$S/$f: stale, differs from a rebuild of bulker/"
        done >> "$TMP/out"
    flush
  fi
else
  skip bulker/ "absent from the checkout"
fi

echo "== pass 11: untouched"
skip "pass 11" "reads the private repo the features left (compound-dogfood)"

if [ "$FAILS" -gt 0 ]; then
  echo "FAIL: $FAILS failure(s)"
  exit 1
fi
echo "OK: rb-compound matches role-skills-plan"
exit 0

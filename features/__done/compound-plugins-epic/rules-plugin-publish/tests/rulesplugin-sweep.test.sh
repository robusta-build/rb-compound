#!/usr/bin/env bash
# Acceptance sweep of rules-plugin-publish: eleven static passes on a checkout of rb-business-rules and rb-compound.
# Design: features/compound-plugins-epic/rules-plugin-publish/rules-plugin-publish.design.md §Boundaries
# Requirements: R-RULESPLUGIN-81, R-RULESPLUGIN-82, R-RULESPLUGIN-83, R-RULESPLUGIN-84
# Design: features/compound-plugins-epic/plugin-rollout/plugin-rollout.design.md §Boundaries
# Requirements: R-PLUGINROLLOUT-61, R-PLUGINROLLOUT-62, R-PLUGINROLLOUT-63
# Usage: rulesplugin-sweep.test.sh <path-to-rb-business-rules-checkout>
# Exit 0 when every pass is clean, 1 on a failure, 2 when it cannot run; one `<path>: <failure>` per failure.
# RULESPLUGIN_RB_COMPOUND names the rb-compound checkout, default the sibling folder rb-compound of the checkout.

[ $# -eq 1 ] || { echo "usage: $0 <path-to-rb-business-rules-checkout>"; exit 2; }
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
CHECKOUT="$(cd "$1" 2>/dev/null && pwd)" || { echo "cannot run: $1 is not a directory"; exit 2; }
git -C "$CHECKOUT" rev-parse --git-dir >/dev/null 2>&1 || { echo "cannot run: $CHECKOUT is not a git repository"; exit 2; }
for tool in jq claude; do
  command -v "$tool" >/dev/null 2>&1 || { echo "cannot run: $tool missing"; exit 2; }
done
RB_COMPOUND="${RULESPLUGIN_RB_COMPOUND:-$(dirname "$CHECKOUT")/rb-compound}"

TMP="$(mktemp -d)" || exit 2
trap 'rm -rf "$TMP"' EXIT
FAILS=0
DESIGN="$HERE/../rules-plugin-publish.design.md"
SKILL=skills/business-rule/SKILL.md
COMMAND=commands/record-rule.md
README=README.md
TREE=".claude-plugin/marketplace.json .claude-plugin/plugin.json $COMMAND $SKILL LICENSE"
FORBIDDEN_WORDS='registr(y|ies|e|ar)|greffier'
AGENT_WORDS="archiman boss bsman bulkman codeman designman docman doneman epicman fixman storyman tddman wkman"
UL_SENTENCE="Without \`ubiquitous-language.md\` at the project root, the vocabulary test rejects only code words — backticks, tokens, data structures, API and screen names — and a rule passing the other tests is recorded."
CR="$(printf '\r')"

fail() { echo "$1: $2"; FAILS=$((FAILS + 1)); }
skip() { echo "SKIP $1: $2"; }
# flush : prints the failures gathered in $TMP/out and counts them.
flush() { [ -s "$TMP/out" ] && { cat "$TMP/out"; FAILS=$((FAILS + $(wc -l < "$TMP/out"))); }; : > "$TMP/out"; }
# have FILE : true when the checkout holds FILE.
have() { [ -f "$CHECKOUT/$1" ]; }
# fence_after FILE HEADING : the lines of the first fenced block after a heading line.
fence_after() { awk -v h="$2" '$0 == h { s = 1; next } s && /^```/ { if (f) exit; f = 1; next } f' "$1"; }
# fence_starting FILE FIRST : the lines of the first fenced block whose first line is FIRST.
fence_starting() {
  awk -v first="$2" '/^```/ { if (f) { if (keep) exit; f = 0; n = 0; next } f = 1; n = 0; next }
    f { n++; if (n == 1) keep = ($0 == first); if (keep) print }' "$1"
}
# needs FILE TEXT : one failure when FILE does not hold TEXT as a fixed string.
needs() { grep -qF -- "$2" "$CHECKOUT/$1" || echo "$1: does not hold: $(printf '%s' "$2" | cut -c1-90)"; }

git -C "$CHECKOUT" ls-files --cached --others --exclude-standard | sort -u > "$TMP/files"
: > "$TMP/out"

echo "== pass 1: tree"
{
  printf '%s\n' $TREE | sort > "$TMP/tree"
  grep -vFx "$README" "$TMP/files" > "$TMP/present"
  comm -23 "$TMP/tree" "$TMP/present" | while read -r f; do echo "$f: missing"; done
  comm -13 "$TMP/tree" "$TMP/present" | while read -r f; do echo "$f: not a file of the app block"; done
  grep -qFx "$README" "$TMP/files" || skip "$README" "written by docman at submit" >&2
  grep -E '^(agents|hooks)/|bulker' "$TMP/files" | while read -r f; do echo "$f: forbidden path"; done
  git -C "$CHECKOUT" ls-files -s | awk '$1 != "100644" { print $4 ": mode " $1 " in the index, expected 100644" }'
  while read -r f; do
    p="$CHECKOUT/$f"
    if [ -L "$p" ]; then echo "$f: symlink"; continue; fi
    [ -f "$p" ] || continue
    [ -x "$p" ] && echo "$f: executable bit set"
    LC_ALL=C grep -q "$CR" "$p" && echo "$f: CR byte"
  done < "$TMP/files"
} 2>&1 >> "$TMP/out" | cat
flush

echo "== pass 2: manifests"
P=.claude-plugin/plugin.json
M=.claude-plugin/marketplace.json
for m in $P $M; do
  have "$m" || { fail "$m" "missing"; continue; }
  jq -e . "$CHECKOUT/$m" >/dev/null 2>&1 || { fail "$m" "not valid JSON"; continue; }
  jq -e '[paths | select(.[-1] == "version")] | length == 0' "$CHECKOUT/$m" >/dev/null || fail "$m" "version key present"
done
if have $P && jq -e . "$CHECKOUT/$P" >/dev/null 2>&1; then
  {
    DESC="$(jq -r '.description // ""' "$CHECKOUT/$P")"
    [ "$(jq -r '.name' "$CHECKOUT/$P")" = rb-business-rules ] || echo "$P: name is not rb-business-rules"
    [ "$(jq -r '.author.name' "$CHECKOUT/$P")" = "Robusta Build" ] || echo "$P: author.name is not Robusta Build"
    [ "$(jq -r '.license' "$CHECKOUT/$P")" = MIT ] || echo "$P: license is not MIT"
    case "$DESC" in *"rule catalog"*) ;; *) echo "$P: description does not name the rule catalog" ;; esac
    printf '%s' "$DESC" | grep -qE '\.$' && ! printf '%s' "$DESC" | grep -qE '[.!?] ' || echo "$P: description is not one sentence"
    if have $M && jq -e . "$CHECKOUT/$M" >/dev/null 2>&1; then
      [ "$(jq -r '.name' "$CHECKOUT/$M")" = rb-business-rules ] || echo "$M: name is not rb-business-rules"
      [ "$(jq -r '.owner.name' "$CHECKOUT/$M")" = "Robusta Build" ] || echo "$M: owner.name is not Robusta Build"
      [ "$(jq -r '.description' "$CHECKOUT/$M")" = "$DESC" ] || echo "$M: description differs from plugin.json"
      jq -e --arg d "$DESC" '.plugins | length == 1 and .[0].name == "rb-business-rules" and .[0].source == "./" and .[0].description == $d' \
        "$CHECKOUT/$M" >/dev/null || echo "$M: plugins is not the one plugin rb-business-rules, source ./, the same description"
    fi
  } >> "$TMP/out"
  flush
fi
mkdir -p "$TMP/config"
CLAUDE_CONFIG_DIR="$TMP/config" claude plugin validate "$CHECKOUT" > "$TMP/validate" 2>&1
rc=$?
[ "$rc" -eq 0 ] || fail .claude-plugin "claude plugin validate exits $rc: $(grep -m1 '✘' "$TMP/validate")"

echo "== pass 3: licence"
if have LICENSE; then
  {
    [ "$(head -1 "$CHECKOUT/LICENSE")" = "MIT License" ] || echo "LICENSE: first line is not MIT License"
    for t in "Copyright (c) 2026 Robusta Build" "Permission is hereby granted, free of charge, to any person obtaining a copy" \
      'THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND'; do
      needs LICENSE "$t"
    done
  } >> "$TMP/out"
  flush
else
  fail LICENSE missing
fi

echo "== pass 4: headers"
skip "pass 4" "reads the private repo the features left (compound-dogfood)"

echo "== pass 5: kept text"
skip "pass 5" "reads the private repo the features left (compound-dogfood)"

echo "== pass 6: edits"
{
  if have $SKILL; then
    needs $SKILL "$UL_SENTENCE"
    needs $SKILL 'The rule catalog: `business-rules.md` next to the project README, the single source.'
    needs $SKILL 'the user validates a rule; the rule curator, `/rb-business-rules:record-rule`, records it, assigns its number and rewords it, sole writer of `business-rules.md`'
    needs $SKILL 'stays out of the rule catalog'
    needs $SKILL '/rb-business-rules:record-rule BR-<INFIX>-<n> <rule>'
  fi
  if have $COMMAND; then
    for t in "$UL_SENTENCE" \
      'A new rule goes right after the last rule of its Infix, wherever that rule sits; a rule of an Infix absent from the file goes at the end of the file. No heading is added, and nothing else of the file moves.' \
      'Its number is 1 + the highest `<n>` of a `BR-<INFIX>-<n>` of its Infix in the file, whatever the form of the entry that carries it, 1 when none; a missing number stays free and is never reused.' \
      'A new or reworded entry reads `- **BR-<INFIX>-<n>** — <rule>`, whatever the form of the entries around it.' \
      'An existing catalog keeps its header, its headings and its other entries as written.' \
      'On a catalog that holds no rule, the rule replaces « None recorded to date. » and the paragraph that follows it.' \
      '`recorded BR-<INFIX>-<n> in <path>`' '`reworded BR-<INFIX>-<n> in <path>`' \
      '`not recorded: <INFIX> is not 5 to 15 uppercase letters`' '`not recorded: BR-<INFIX>-<n> is not in the rule catalog`' \
      '`not recorded: fails <test> — goes to <destination>`' \
      'Load the skill `rb-business-rules:business-rule` with the Skill tool' \
      '## Created rule catalog' 'the H1 of `README.md`' \
      '`/rb-business-rules:record-rule <INFIX> <rule>`' '`/rb-business-rules:record-rule BR-<INFIX>-<n> <rule>`'; do
      needs $COMMAND "$t"
    done
    fence_starting "$DESIGN" '# Business Rules — <project>' > "$TMP/header.design"
    fence_after "$CHECKOUT/$COMMAND" '## Created rule catalog' > "$TMP/header.command"
    if [ ! -s "$TMP/header.design" ]; then echo "$DESIGN: no fenced created header"
    else cmp -s "$TMP/header.design" "$TMP/header.command" || echo "$COMMAND: the created header differs from R-RULESPLUGIN-49"; fi
  fi
  for f in $SKILL $COMMAND $README; do
    have "$f" || continue
    grep -n -- '/record-rule' "$CHECKOUT/$f" | cut -c1-90 | while read -r hit; do echo "$f: /record-rule without rb-business-rules: prefix, line ${hit%%:*}"; done
  done
} >> "$TMP/out"
flush

echo "== pass 7: words"
{
  for f in $SKILL $COMMAND $README; do
    if ! have "$f"; then
      [ "$f" = $README ] && skip "$f" "written by docman at submit" >&2
      continue
    fi
    grep -n -i -E "$FORBIDDEN_WORDS" "$CHECKOUT/$f" | cut -c1-90 | while read -r hit; do echo "$f: forbidden word, line ${hit%%:*}: ${hit#*:}"; done
    for t in "rule catalog" "rule curator"; do grep -qF "$t" "$CHECKOUT/$f" || echo "$f: does not say $t"; done
    [ "$f" = $SKILL ] || grep -qF business-rules.md "$CHECKOUT/$f" || echo "$f: does not name business-rules.md"
  done
} 2>&1 >> "$TMP/out" | cat
flush

echo "== pass 8: isolation"
AGENT_RE="$(echo $AGENT_WORDS | tr ' ' '|')"
while read -r f; do
  [ -f "$CHECKOUT/$f" ] || continue
  {
    grep -n -i -F -e '~/' -e '$HOME' -e '%USERPROFILE%' -e '/Users/' -e '/home/' -e '.claude/' -e 'rooftop' -e 'nicolas' \
      -e 'bulker' -e 'rb-compound' -e 'rb compound' "$CHECKOUT/$f"
    grep -n -i -w -E "$AGENT_RE" "$CHECKOUT/$f"
    grep -n -F 'Route:' "$CHECKOUT/$f"
  } | cut -c1-90 | while read -r hit; do echo "$f: line ${hit%%:*} names a forbidden string: ${hit#*:}"; done
done < "$TMP/files" >> "$TMP/out"
flush

echo "== pass 9: coexistence"
if [ -d "$RB_COMPOUND" ]; then
  for p in skills commands agents hooks README.md; do
    [ -e "$RB_COMPOUND/$p" ] || continue
    grep -rn -F -e rb-business-rules -e record-rule "$RB_COMPOUND/$p" | grep -v -F ':/plugin install rb-business-rules@robusta-build' | sed "s|^$RB_COMPOUND/||" | cut -c1-90 \
      | while read -r hit; do echo "rb-compound/${hit%%:*}: names the other plugin: ${hit#*:}"; done
  done >> "$TMP/out"
  flush
else
  skip rb-compound "$RB_COMPOUND absent"
fi

echo "== pass 10: untouched"
skip "pass 10" "reads the private repo the features left (compound-dogfood)"

echo "== pass 11: listing"
mkdir -p "$TMP/listing"
{
  CLAUDE_CONFIG_DIR="$TMP/listing" claude plugin marketplace add "$CHECKOUT" > "$TMP/add" 2>&1 || echo "$CHECKOUT: claude plugin marketplace add exits $?"
  CLAUDE_CONFIG_DIR="$TMP/listing" claude plugin install rb-business-rules@rb-business-rules > "$TMP/install" 2>&1 || echo "rb-business-rules@rb-business-rules: claude plugin install exits $?"
  CLAUDE_CONFIG_DIR="$TMP/listing" claude plugin details rb-business-rules > "$TMP/details" 2>&1
  skills=" $(sed -n 's/^[[:space:]]*Skills ([0-9]*)[[:space:]]*//p' "$TMP/details" | tr -d ' ' | tr ',' ' ') "
  commands=" $(sed -n 's/^[[:space:]]*Commands ([0-9]*)[[:space:]]*//p' "$TMP/details" | tr -d ' ' | tr ',' ' ') "
  case "$skills" in *" business-rule "*) ;; *) echo "rb-business-rules: details does not list the skill business-rule" ;; esac
  case "$skills$commands" in *" record-rule "*) ;; *) echo "rb-business-rules: details does not list the command record-rule" ;; esac
  grep -E '^[[:space:]]*(Agents|Hooks) \([1-9]' "$TMP/details" | while read -r l; do echo "rb-business-rules: details lists $l"; done
} >> "$TMP/out"
flush

if [ "$FAILS" -gt 0 ]; then
  echo "FAIL: $FAILS failure(s)"
  exit 1
fi
echo "OK: rb-business-rules matches rules-plugin-publish"
exit 0

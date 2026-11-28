#!/usr/bin/env bash
# Acceptance sweep of plugin-skeleton: checks a checkout of rb-compound.
# Design: features/compound-plugins-epic/plugin-skeleton/plugin-skeleton.design.md §Boundaries
# Requirements: R-SKELETON-101, R-SKELETON-102, R-SKELETON-103
# Design: features/compound-plugins-epic/plugin-rollout/plugin-rollout.design.md §Boundaries
# Requirements: R-PLUGINROLLOUT-61, R-PLUGINROLLOUT-62, R-PLUGINROLLOUT-63
# Usage: skeleton-sweep.test.sh <path-to-rb-compound-checkout>
# Exit 0 when the ten passes are clean, 1 on a failure, 2 when it cannot run; one `<path>: <failure>` per failure.

[ $# -eq 1 ] || { echo "usage: $0 <path-to-rb-compound-checkout>"; exit 2; }
CHECKOUT="$(cd "$1" 2>/dev/null && pwd)" || { echo "cannot run: $1 is not a directory"; exit 2; }
git -C "$CHECKOUT" rev-parse --git-dir >/dev/null 2>&1 || { echo "cannot run: $CHECKOUT is not a git repository"; exit 2; }
command -v jq >/dev/null 2>&1 || { echo "cannot run: jq missing"; exit 2; }
command -v claude >/dev/null 2>&1 || { echo "cannot run: claude missing"; exit 2; }

TMP="$(mktemp -d)" || exit 2
trap 'rm -rf "$TMP"' EXIT
FAILS=0
SKILLS="boundaries checker code-comments deslop open-question relevant-oq schematic"
HEADER_KEYS="|name|description|license|compatibility|metadata|allowed-tools|"
CR="$(printf '\r')"

fail() { echo "$1: $2"; FAILS=$((FAILS + 1)); }
skip() { echo "SKIP $1: $2"; }
in_plugin() { grep -qFx "$1" "$TMP/files"; }
# claude_tmp ARGS : the claude CLI on the throwaway config dir, never the user's own.
claude_tmp() { CLAUDE_CONFIG_DIR="$TMP/config" claude "$@"; }

git -C "$CHECKOUT" ls-files --cached --others --exclude-standard | sort -u > "$TMP/files"
{
  printf '%s\n' .claude-plugin/plugin.json .claude-plugin/marketplace.json LICENSE
  for s in $SKILLS; do echo "skills/$s/SKILL.md"; done
  echo skills/schematic/references/patterns.md
} | sort > "$TMP/tree"

echo "== pass 1: layout"
comm -23 "$TMP/tree" "$TMP/files" | while read -r f; do echo "$f: missing"; done > "$TMP/out"
comm -13 "$TMP/tree" "$TMP/files" | grep -vFx README.md | while read -r f; do
  case "$f" in
    agents/*|hooks/*|commands/*) echo "$f: ${f%%/*}/ is forbidden in the plugin" ;;
    *) echo "$f: not in the tree of the design" ;;
  esac
done >> "$TMP/out"
git -C "$CHECKOUT" ls-files -s | awk '$1 != "100644" { print $4 ": mode " $1 " in the index, expected 100644" }' >> "$TMP/out"
while read -r f; do
  p="$CHECKOUT/$f"
  if [ -L "$p" ]; then echo "$f: symlink"; continue; fi
  [ -f "$p" ] || continue
  [ -x "$p" ] && echo "$f: executable bit set"
  LC_ALL=C grep -q "$CR" "$p" && echo "$f: CR byte"
done < "$TMP/files" >> "$TMP/out"
[ -s "$TMP/out" ] && { cat "$TMP/out"; FAILS=$((FAILS + $(wc -l < "$TMP/out"))); }

echo "== pass 2: manifests"
PLUGIN="$CHECKOUT/.claude-plugin/plugin.json"
MARKET="$CHECKOUT/.claude-plugin/marketplace.json"
# expect FILE LABEL JQ-FILTER [JQ-ARGS] : one failure when the filter is not true on the manifest.
expect() {
  local file="$1" label="$2" filter="$3"; shift 3
  jq -e "$@" "$filter" "$CHECKOUT/$file" >/dev/null 2>&1 || fail "$file" "$label"
}
NO_VERSION='[paths | select(.[-1] == "version")] | length == 0'
if [ -f "$PLUGIN" ] && jq empty "$PLUGIN" 2>/dev/null; then
  expect .claude-plugin/plugin.json 'name is not rb-compound' '.name == "rb-compound"'
  expect .claude-plugin/plugin.json 'description missing' '.description | type == "string" and length > 0'
  expect .claude-plugin/plugin.json 'author is not {"name": "Robusta Build"}' '.author == {"name": "Robusta Build"}'
  expect .claude-plugin/plugin.json 'license is not PolyForm-Noncommercial-1.0.0' '.license == "PolyForm-Noncommercial-1.0.0"'
  expect .claude-plugin/plugin.json 'keys beyond name, description, author, license' 'keys - ["name", "description", "author", "license"] | length == 0'
  expect .claude-plugin/plugin.json 'version key present' "$NO_VERSION"
else
  [ -f "$PLUGIN" ] && fail .claude-plugin/plugin.json "not valid JSON"
fi
if [ -f "$MARKET" ] && jq empty "$MARKET" 2>/dev/null; then
  DESC="$(jq -r '.description // empty' "$PLUGIN" 2>/dev/null)"
  expect .claude-plugin/marketplace.json 'name is not robusta-build' '.name == "robusta-build"'
  expect .claude-plugin/marketplace.json 'description missing' '.description | type == "string" and length > 0'
  expect .claude-plugin/marketplace.json 'owner is not {"name": "Robusta Build"}' '.owner == {"name": "Robusta Build"}'
  expect .claude-plugin/marketplace.json 'plugins is not one entry rb-compound of source ./' \
    '.plugins | length == 1 and .[0].name == "rb-compound" and .[0].source == "./"'
  expect .claude-plugin/marketplace.json 'entry description differs from plugin.json' '.plugins[0].description == $d' --arg d "$DESC"
  expect .claude-plugin/marketplace.json 'version key present' "$NO_VERSION"
else
  [ -f "$MARKET" ] && fail .claude-plugin/marketplace.json "not valid JSON"
fi
mkdir -p "$TMP/config"
claude_tmp plugin validate "$CHECKOUT" > "$TMP/validate" 2>&1
rc=$?
[ "$rc" -eq 0 ] || fail .claude-plugin "claude plugin validate exits $rc: $(grep -m1 '✘' "$TMP/validate")"

echo "== pass 3: license"
LICENSE="$CHECKOUT/LICENSE"
if [ -f "$LICENSE" ]; then
  [ "$(head -1 "$LICENSE")" = "Required Notice: Copyright 2026 Robusta Build" ] || fail LICENSE "line 1 is not the Required Notice of Robusta Build"
  grep -qFx '# PolyForm Noncommercial License 1.0.0' "$LICENSE" || fail LICENSE "no line '# PolyForm Noncommercial License 1.0.0'"
  grep -qF 'MIT License' "$LICENSE" && fail LICENSE "carries 'MIT License'"
  grep -qF 'Permission is hereby granted' "$LICENSE" && fail LICENSE "carries 'Permission is hereby granted'"
fi

echo "== pass 4: outside reads"
while read -r f; do
  [ -f "$CHECKOUT/$f" ] || continue
  grep -n -i -F -e '~/' -e '$HOME' -e '%USERPROFILE%' -e '/Users/' -e '/home/' -e 'rooftop' "$CHECKOUT/$f" \
    | cut -c1-100 | while read -r hit; do echo "$f: line ${hit%%:*} reads outside or names Rooftop: ${hit#*:}"; done
done < "$TMP/files" > "$TMP/out"
[ -s "$TMP/out" ] && { cat "$TMP/out"; FAILS=$((FAILS + $(wc -l < "$TMP/out"))); }

echo "== pass 5: copies"
skip "pass 5" "reads the private repo the features left (compound-dogfood)"

# front_matter FILE : the YAML front matter of a file, empty when it has none.
front_matter() { awk 'NR == 1 && /^---/ { f = 1; next } f && /^---/ { exit } f' "$1"; }
# check_header FILE LABEL NAME : the standard keys only, and `name` equal to NAME.
check_header() {
  local fm key name
  fm="$(front_matter "$1")"
  [ -n "$fm" ] || { echo "$2: no front matter"; return; }
  printf '%s\n' "$fm" | grep -oE '^[^[:space:]#][^:]*:' | tr -d ':' | while read -r key; do
    case "$HEADER_KEYS" in *"|$key|"*) ;; *) echo "$2: field $key is not a standard field" ;; esac
  done
  name="$(printf '%s\n' "$fm" | sed -n 's/^name:[[:space:]]*//p' | head -1 | tr -d "\"'")"
  [ "$name" = "$3" ] || echo "$2: name is '$name', expected '$3'"
}

echo "== pass 6: headers"
grep -E '^skills/[^/]+/SKILL\.md$' "$TMP/files" | while read -r f; do
  [ -f "$CHECKOUT/$f" ] && check_header "$CHECKOUT/$f" "$f" "$(basename "$(dirname "$f")")"
done > "$TMP/out"
[ -s "$TMP/out" ] && { cat "$TMP/out"; FAILS=$((FAILS + $(wc -l < "$TMP/out"))); }

echo "== pass 7: humanize"
skip "pass 7" "reads the private repo the features left (compound-dogfood)"

echo "== pass 8: untouched"
skip "pass 8" "reads the private repo the features left (compound-dogfood)"

echo "== pass 9: install"
{
  claude_tmp plugin marketplace add "$CHECKOUT" > "$TMP/add" 2>&1 || echo "$CHECKOUT: claude plugin marketplace add exits $?"
  claude_tmp plugin install rb-compound@robusta-build > "$TMP/install" 2>&1 || echo "rb-compound@robusta-build: claude plugin install exits $?"
  folder="$(claude_tmp plugin list --json 2>/dev/null | jq -r '.[] | select(.id == "rb-compound@robusta-build") | .readFromFolder')"
  [ "$folder" = "$CHECKOUT" ] || [ "$folder" = "$(cd "$CHECKOUT" && pwd -P)" ] \
    || echo "rb-compound@robusta-build: readFromFolder is '$folder', expected $CHECKOUT"
  claude_tmp plugin details rb-compound > "$TMP/details" 2>&1
  listed="$(sed -n 's/^[[:space:]]*Skills (7)[[:space:]]*//p' "$TMP/details" | tr -d ' ' | tr ',' '\n' | sort | tr '\n' ' ')"
  [ "$listed" = "$(printf '%s\n' $SKILLS | sort | tr '\n' ' ')" ] || echo "rb-compound: details lists skills '$listed', expected the seven"
  grep -qE '^[[:space:]]*Agents \(0\)' "$TMP/details" || echo "rb-compound: details does not read Agents (0)"
  grep -qE '^[[:space:]]*Hooks \(0\)' "$TMP/details" || echo "rb-compound: details does not read Hooks (0)"
} > "$TMP/out"
[ -s "$TMP/out" ] && { cat "$TMP/out"; FAILS=$((FAILS + $(wc -l < "$TMP/out"))); }

echo "== pass 10: README"
README="$CHECKOUT/README.md"
if [ ! -f "$README" ]; then
  skip README.md "absent, docman writes it at submit"
else
  for needle in '/plugin marketplace add robusta-build/rb-compound' '/plugin install rb-compound@robusta-build' \
                '/plugin marketplace update robusta-build' 'gh auth login' 'gh auth setup-git' \
                'CLAUDE_CODE_PLUGIN_PREFER_HTTPS=1' '--plugin-dir' 'PolyForm Noncommercial'; do
    grep -qF -e "$needle" "$README" || fail README.md "does not contain '$needle'"
  done
fi

if [ "$FAILS" -gt 0 ]; then
  echo "FAIL: $FAILS failure(s)"
  exit 1
fi
echo "OK: rb-compound matches plugin-skeleton"
exit 0

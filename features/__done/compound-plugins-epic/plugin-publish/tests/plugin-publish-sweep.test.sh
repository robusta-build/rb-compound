#!/usr/bin/env bash
# Acceptance sweep of plugin-publish: seven static passes on the checkout of rb-compound, three live passes (eight runs at most) with --live.
# Design: features/compound-plugins-epic/plugin-publish/plugin-publish.design.md §Boundaries
# Requirements: R-PLUGINPUBLISH-81, R-PLUGINPUBLISH-82, R-PLUGINPUBLISH-121
# Design: features/compound-plugins-epic/license-key/license-key.design.md §Boundaries
# Requirements: R-LICENSEKEY-82 (pass 6 bans `git credential` and `credential helper`, not the credentials file of R-LICENSEKEY-61)
# Usage: plugin-publish-sweep.test.sh <rb-compound-checkout> [--live]
# Exit 0 clean, 1 failure, 2 cannot run (missing argument, checkout not a git repository, jq, claude, node or perl missing, the
# rb-business-rules checkout missing, API or usage limit, sign-in refused). Last line `FAIL: <n> failure(s)` or `OK: plugin-publish`;
# one `<path>: <failure>` per failure.
# PLUGINPUBLISH_PASSES ("1 6") runs only the passes it lists; PLUGINPUBLISH_KEEP=1 keeps the temp dir and prints its path;
# PLUGINPUBLISH_RULES overrides the rb-business-rules checkout, default $(dirname <checkout>)/rb-business-rules.
# PLUGINPUBLISH_FROM=E3 with PLUGINPUBLISH_PROJ10=<kept project> resumes pass 10 after a run that needs no new E1 and E2.
# Writes nothing in either checkout nor in <claude-config>: projects, marketplace copies and config dirs live in mktemp -d, removed on exit.

usage() { echo "usage: $0 <rb-compound-checkout> [--live]"; exit 2; }
[ $# -eq 1 ] || [ $# -eq 2 ] || usage
LIVE=0
if [ $# -eq 2 ]; then [ "$2" = --live ] && LIVE=1 || usage; fi
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
CHECKOUT="$(cd "$1" 2>/dev/null && pwd -P)" || { echo "cannot run: $1 is not a directory"; exit 2; }
git -C "$CHECKOUT" rev-parse --git-dir >/dev/null 2>&1 || { echo "cannot run: $CHECKOUT is not a git repository"; exit 2; }
for tool in jq claude node perl; do
  command -v "$tool" >/dev/null 2>&1 || { echo "cannot run: $tool missing"; exit 2; }
done
RULES="${PLUGINPUBLISH_RULES:-$(dirname "$CHECKOUT")/rb-business-rules}"
[ -f "$RULES/.claude-plugin/plugin.json" ] || { echo "cannot run: the rb-business-rules checkout is missing at $RULES"; exit 2; }
RULES="$(cd "$RULES" && pwd -P)"

TMP="$(mktemp -d)" || exit 2
TMP="$(cd "$TMP" && pwd -P)"
if [ -n "${PLUGINPUBLISH_KEEP:-}" ]; then trap 'echo "kept: $TMP"' EXIT; else trap 'rm -rf "$TMP"' EXIT; fi
FAILS=0
SWEEPS_DIR="$HERE/../.."
HEADERS="$CHECKOUT/skills/compound-routine/references/headers.md"
MARKET=.claude-plugin/marketplace.json
MANIFEST=.claude-plugin/plugin.json
COMMIT_SKILL=skills/commit/SKILL.md
FIXTURE=bulker/test/fixtures/corpus/poste-dev/poste-dev.brainstorm.md
RULES_ENTRY_SOURCE='{"source":"github","repo":"robusta-build/rb-business-rules"}'
COMMIT_DESCRIPTION='Commit convention and precommit checklist: `type(scope): description`, only the files of the current task, no AI attribution, no emoji. Load it when the user asks for a git commit or types `/rb-compound:commit`.'
README_SECTIONS='Install
First steps
Agents
boss
Skills
Command
Hook
Compatibility
bulker
Install from a local checkout
Updates
License'
LICENSE_SENTENCE='rb-compound is source-available under PolyForm Noncommercial 1.0.0: free for noncommercial use, paid for commercial use. Commercial license: https://robusta.build'
# Closed lists (R-PLUGINPUBLISH-82): candidates declared here, the names of the plugin are read from the checkout.
ABSENT_SLANG_CANDIDATES="wdyt lfg sht tldr bg psh"
FOREIGN_NAMES_CANDIDATES="humanize teachman business-rule record-rule superpowers"
FRENCH_STOP_WORDS="le la les un une des du de et est sont pour dans avec sans sur par que qui ne pas tu vous nous ton votre au aux ce cette ces
se mais ou donc si quand chaque jamais toujours aucun seulement tout toute tous fait faire quoi dont"

fail() { echo "$1: $2"; FAILS=$((FAILS + 1)); }
skip() { echo "SKIP $1: $2"; }
# flush : prints the failures gathered in $TMP/out and counts them.
flush() { [ -s "$TMP/out" ] && { cat "$TMP/out"; FAILS=$((FAILS + $(wc -l < "$TMP/out"))); }; : > "$TMP/out"; }
# selected N : true when pass N is to run, per PLUGINPUBLISH_PASSES.
selected() { [ -z "${PLUGINPUBLISH_PASSES:-}" ] && return 0; case " $PLUGINPUBLISH_PASSES " in *" $1 "*) return 0 ;; esac; return 1; }
# pass N TITLE : prints the pass banner, false when the pass is not selected.
pass() { echo "== pass $1: $2"; selected "$1" || { skip "pass $1" "not in PLUGINPUBLISH_PASSES"; return 1; }; }
# at_base PATH : PATH at PP_BASE.
at_base() { git -C "$CHECKOUT" show "$PP_BASE:$1" 2>/dev/null; }
# front_matter : the YAML front matter of the text on stdin.
front_matter() { awk 'NR == 1 && /^---/ { f = 1; next } f && /^---/ { exit } f'; }
# body : the text on stdin after its front matter.
body() { awk 'NR == 1 && /^---/ { f = 1; next } f == 1 && /^---/ { f = 2; next } f != 1'; }
# snapshot DIR : the tracked and untracked files of the checkout copied into DIR (equals HEAD on a committed tree).
snapshot() { mkdir -p "$1"; git -C "$CHECKOUT" ls-files -z --cached --others --exclude-standard | (cd "$CHECKOUT" && tar -cf - --null -T -) | tar -xf - -C "$1"; }
# sect FILE NAME : the lines of the section `## NAME` of FILE, header excluded.
sect() { awk -v h="## $2" '$0 == h { f = 1; next } /^## / { f = 0 } f' "$1"; }
# has_accent : true when the text on stdin carries an accented French letter.
has_accent() { perl -CS -e 'use utf8; local $/; $_ = <STDIN>; exit(/[àâçéèêëîïôùûüœÀÉÈÊ]/ ? 0 : 1)'; }
# french_lines NAME : failures `NAME: line n ...` of the text on stdin (accented letter, two distinct stop words).
french_lines() {
  perl -CSD -e '
    use utf8;
    my ($name, $stop) = @ARGV; my %S = map { $_ => 1 } split /\s+/, $stop; my $n = 0;
    while (my $l = <STDIN>) {
      chomp $l; $n++;
      my $p = $l; $p =~ s/`[^`]*`//g; $p =~ s/"[^"]*"//g; $p =~ s/\([^)]*\)//g;
      if ($p =~ /[àâçéèêëîïôùûüœÀÉÈÊ]/) { printf "%s: line %d carries an accented French letter: %.70s\n", $name, $n, $l; next; }
      my %seen; my $c = 0;
      for my $w (split /[^\p{L}]+/, lc $l) { if ($S{$w} && !$seen{$w}++) { $c++; } }
      printf "%s: line %d carries French words: %.70s\n", $name, $n, $l if $c >= 2;
    }' "$1" "$FRENCH_STOP_WORDS"
}

# PP_BASE : the parent of the oldest commit whose subject carries (plugin-publish), else HEAD.
pp_commit="$(git -C "$CHECKOUT" log --format='%H%x09%s' | awk -F'\t' 'index($2, "(plugin-publish)") { h = $1 } END { print h }')"
if [ -n "$pp_commit" ]; then PP_BASE="$(git -C "$CHECKOUT" rev-parse "$pp_commit^")"; else PP_BASE="$(git -C "$CHECKOUT" rev-parse HEAD)"; fi
: > "$TMP/out"

# Names of the plugin, read from the checkout (R-PLUGINPUBLISH-82).
AGENT_NAMES="$(ls "$CHECKOUT/agents" 2>/dev/null | sed -n 's/\.md$//p' | sort)"
SKILL_NAMES="$({ ls "$CHECKOUT/skills" 2>/dev/null; ls "$CHECKOUT/commands" 2>/dev/null | sed -n 's/\.md$//p'; } | sort -u)"
HOOK_HEADER="$(echo '{}' | CLAUDE_PLUGIN_ROOT="$CHECKOUT" "$CHECKOUT/go/bin/rb-compound" hook 2>/dev/null | jq -r '.hookSpecificOutput.additionalContext // empty' 2>/dev/null | head -1)"
corpus_words() { cat "$CHECKOUT"/agents/* "$CHECKOUT"/commands/* "$CHECKOUT/README.md" 2>/dev/null; find "$CHECKOUT/skills" "$CHECKOUT/hooks" -type f ! -path '*/scripts/*' -print0 2>/dev/null | xargs -0 cat 2>/dev/null; }
corpus_words > "$TMP/corpus.txt"
ABSENT_SLANG=""; for w in $ABSENT_SLANG_CANDIDATES; do grep -q -i -w -e "$w" "$TMP/corpus.txt" || ABSENT_SLANG="$ABSENT_SLANG $w"; done
FOREIGN_NAMES=""; for w in $FOREIGN_NAMES_CANDIDATES; do grep -q -i -w -e "$w" "$TMP/corpus.txt" || FOREIGN_NAMES="$FOREIGN_NAMES $w"; done

# headers.md : the French series, the English series and the shared strings, read from the checkout.
if [ -f "$HEADERS" ]; then
  grep -E '^- [A-Za-z0-9]+: `.*` \| `.*`$' "$HEADERS" | sed -E 's/^- ([A-Za-z0-9]+): `(.*)` \| `(.*)`$/\1	\2	\3/' > "$TMP/markers.tsv"
  awk '/^## Shared$/ { f = 1; next } f' "$HEADERS" | grep -o '`[^`][^`]*`' | sed -e 's/^`//' -e 's/`$//' > "$TMP/shared.txt"
else
  : > "$TMP/markers.tsv"; : > "$TMP/shared.txt"
fi
cut -f2 "$TMP/markers.tsv" > "$TMP/fr.txt"; cut -f3 "$TMP/markers.tsv" > "$TMP/en.txt"
# Strings the English series shares with the French one are not French-only.
grep -v -x -F -f "$TMP/en.txt" "$TMP/fr.txt" | grep -v -x -F -f "$TMP/shared.txt" | awk 'length($0) > 4' > "$TMP/fr-only.txt"
{ cat "$TMP/en.txt" "$TMP/shared.txt"; grep '^## ' "$CHECKOUT/skills/designman-method/assets/design.template.md" 2>/dev/null; } | sed -E 's/^#+ //' > "$TMP/known-headers.txt"

# ---------------------------------------------------------------------------------------------------------------------------

if pass 1 Marketplace; then
  M="$CHECKOUT/$MARKET"; P="$CHECKOUT/$MANIFEST"
  if ! jq -e . "$M" >/dev/null 2>&1; then
    echo "$MARKET: not valid JSON" >> "$TMP/out"
  else
    [ "$(jq -c '[.plugins[].name]' "$M")" = '["rb-compound","rb-business-rules"]' ] || echo "$MARKET: plugin names are not [rb-compound, rb-business-rules] in this order" >> "$TMP/out"
    at_base "$MARKET" > "$TMP/m.base"
    [ "$(jq -S -c '.plugins[] | select(.name == "rb-compound")' "$M")" = "$(jq -S -c '.plugins[] | select(.name == "rb-compound")' "$TMP/m.base")" ] || echo "$MARKET: the rb-compound entry differs from $PP_BASE" >> "$TMP/out"
    [ "$(jq -S -c 'del(.plugins)' "$M")" = "$(jq -S -c 'del(.plugins)' "$TMP/m.base")" ] || echo "$MARKET: name, description or owner differ from $PP_BASE" >> "$TMP/out"
    [ "$(jq -c '.plugins[] | select(.name == "rb-business-rules") | keys' "$M")" = '["description","name","source"]' ] || echo "$MARKET: the rb-business-rules entry does not hold name, source and description only" >> "$TMP/out"
    [ "$(jq -S -c '.plugins[] | select(.name == "rb-business-rules") | .source' "$M")" = "$(printf '%s' "$RULES_ENTRY_SOURCE" | jq -S -c .)" ] || echo "$MARKET: the rb-business-rules source is not the github repo robusta-build/rb-business-rules" >> "$TMP/out"
    [ "$(jq -r '.plugins[] | select(.name == "rb-business-rules") | .description' "$M")" = "$(jq -r '.description' "$RULES/$MANIFEST")" ] || echo "$MARKET: the rb-business-rules description differs from the plugin.json of the rules checkout" >> "$TMP/out"
    [ "$(jq '[.. | objects | select(has("version"))] | length' "$M")" -eq 0 ] || echo "$MARKET: a version key" >> "$TMP/out"
  fi
  [ "$(jq '[.. | objects | select(has("version"))] | length' "$P" 2>/dev/null)" = 0 ] || echo "$MANIFEST: a version key" >> "$TMP/out"
  at_base "$MANIFEST" > "$TMP/p.base"
  [ "$(jq -S -c 'del(.userConfig)' "$P" 2>/dev/null)" = "$(jq -S -c 'del(.userConfig)' "$TMP/p.base")" ] || echo "$MANIFEST: differs from $PP_BASE" >> "$TMP/out"
  mkdir -p "$TMP/cfg1"
  ( cd "$CHECKOUT" && CLAUDE_CONFIG_DIR="$TMP/cfg1" claude plugin validate "$CHECKOUT" > "$TMP/validate.log" 2>&1 ) || echo "claude plugin validate: exits non-zero: $(grep -v '^$' "$TMP/validate.log" | head -1 | cut -c1-100)" >> "$TMP/out"
  flush
fi

if pass 2 Independence; then
  git -C "$CHECKOUT" grep -i -l rb-business-rules -- agents skills commands hooks | sed 's|$|: names rb-business-rules|' >> "$TMP/out"
  MK="$TMP/mkt2"; snapshot "$MK"
  mkdir -p "$MK/rb-business-rules"; git -C "$RULES" archive HEAD | tar -xf - -C "$MK/rb-business-rules"
  jq '.plugins |= map(if .name == "rb-business-rules" then .source = "./rb-business-rules" else . end)' "$MK/$MARKET" > "$MK/market.tmp" && mv "$MK/market.tmp" "$MK/$MARKET"
  CF="$TMP/cfg2"; mkdir -p "$CF"
  cli() { ( cd "$TMP" && CLAUDE_CONFIG_DIR="$CF" GIT_TERMINAL_PROMPT=0 perl -e 'alarm shift; exec @ARGV' 120 claude plugin "$@" ); }
  if ! cli marketplace add "$MK" > "$TMP/c2.log" 2>&1; then
    echo "marketplace add: fails: $(tail -1 "$TMP/c2.log" | cut -c1-100)" >> "$TMP/out"
  elif ! cli install rb-business-rules@robusta-build >> "$TMP/c2.log" 2>&1; then
    echo "install rb-business-rules@robusta-build: fails: $(tail -1 "$TMP/c2.log" | cut -c1-100)" >> "$TMP/out"
  else
    cli list --json > "$TMP/list2a.json" 2>/dev/null
    jq -e 'map(.id) | index("rb-business-rules@robusta-build")' "$TMP/list2a.json" >/dev/null 2>&1 || echo "list --json: rb-business-rules is not installed" >> "$TMP/out"
    jq -e 'map(.id) | map(select(startswith("rb-compound"))) | length == 0' "$TMP/list2a.json" >/dev/null 2>&1 || echo "list --json: rb-compound is installed beside rb-business-rules" >> "$TMP/out"
    cli details rb-business-rules > "$TMP/details2a.txt" 2>&1
    grep -q -E '^ *Agents \([1-9]' "$TMP/details2a.txt" && echo "details rb-business-rules: lists agents" >> "$TMP/out"
    grep -q -E '^ *Hooks \([1-9]' "$TMP/details2a.txt" && echo "details rb-business-rules: lists hooks" >> "$TMP/out"
    if cli install rb-compound@robusta-build >> "$TMP/c2.log" 2>&1; then
      cli uninstall rb-compound@robusta-build >> "$TMP/c2.log" 2>&1 || echo "uninstall rb-compound@robusta-build: fails" >> "$TMP/out"
      cli list --json > "$TMP/list2b.json" 2>/dev/null
      jq -e '.[] | select(.id == "rb-business-rules@robusta-build") | .enabled' "$TMP/list2b.json" >/dev/null 2>&1 || echo "list --json: rb-business-rules is no longer enabled after rb-compound is removed" >> "$TMP/out"
      cli details rb-business-rules > "$TMP/details2b.txt" 2>&1
      cmp -s "$TMP/details2a.txt" "$TMP/details2b.txt" || echo "details rb-business-rules: differs after rb-compound is removed" >> "$TMP/out"
    else
      echo "install rb-compound@robusta-build: fails: $(tail -1 "$TMP/c2.log" | cut -c1-100)" >> "$TMP/out"
    fi
  fi
  flush
fi

if pass 3 "Commit description"; then
  f="$CHECKOUT/$COMMIT_SKILL"
  if [ ! -f "$f" ]; then
    echo "$COMMIT_SKILL: missing" >> "$TMP/out"
  else
    front_matter < "$f" > "$TMP/c.fm"
    d="$(sed -n 's/^description: *"\(.*\)"$/\1/p' "$TMP/c.fm")"
    [ "$d" = "$COMMIT_DESCRIPTION" ] || echo "$COMMIT_SKILL: description is not the text of the design" >> "$TMP/out"
    [ "$(printf '%s' "$d" | sed 's/`[^`]*`//g' | grep -o -E '[.!?]( |$)' | wc -l | tr -d ' ')" -le 2 ] || echo "$COMMIT_SKILL: description holds more than two sentence ends outside backticks" >> "$TMP/out"
    printf '%s' "$d" | grep -q -F '/rb-compound:commit' || echo "$COMMIT_SKILL: description does not hold /rb-compound:commit" >> "$TMP/out"
    printf '%s' "$d" | grep -q -F 'asks for a git commit' || echo "$COMMIT_SKILL: description does not hold 'asks for a git commit'" >> "$TMP/out"
    for w in automatic 'before any' always every 'on its own'; do
      printf '%s' "$d" | grep -q -i -F -e "$w" && echo "$COMMIT_SKILL: description holds '$w'" >> "$TMP/out"
    done
    [ "$(sed -n 's/^\([A-Za-z-]*\):.*/\1/p' "$TMP/c.fm" | tr '\n' ' ')" = "name description " ] || echo "$COMMIT_SKILL: front matter keys are not name and description only" >> "$TMP/out"
    at_base "$COMMIT_SKILL" | body > "$TMP/c.body.base"; body < "$f" > "$TMP/c.body.now"
    cmp -s "$TMP/c.body.base" "$TMP/c.body.now" || echo "$COMMIT_SKILL: body differs from $PP_BASE" >> "$TMP/out"
  fi
  flush
fi

if pass 4 "Public strings"; then
  git -C "$CHECKOUT" ls-files -z -- . ':(exclude)features' > "$TMP/files4.z"
  tr '\0' '\n' < "$TMP/files4.z" > "$TMP/files4.txt"
  while IFS= read -r f; do
    [ -f "$CHECKOUT/$f" ] || continue
    grep -I -q . "$CHECKOUT/$f" 2>/dev/null || continue
    grep -n -I -i -e '/Users/' -e '~/\.claude' -e 'rooftop' "$CHECKOUT/$f" | cut -c1-60 | sed "s|^|$f: personal string: |"
    grep -n -I -i -w 'rtk' "$CHECKOUT/$f" | cut -c1-60 | sed "s|^|$f: the word rtk: |"
    case "$f" in skills/bulkman-method/scripts/masala-parser/LICENSE) ;; *) grep -n -I -i 'nicolas' "$CHECKOUT/$f" | cut -c1-60 | sed "s|^|$f: personal name: |" ;; esac
  done < "$TMP/files4.txt" >> "$TMP/out"
  git -C "$CHECKOUT" diff --quiet "$PP_BASE" -- skills/bulkman-method/scripts || echo "skills/bulkman-method/scripts: differs from $PP_BASE" >> "$TMP/out"
  FIXTURE_NOTE=bulker/test/fixtures/README.md
  git -C "$CHECKOUT" diff --name-only "$PP_BASE" -- bulker | grep -v -x -F -e "$FIXTURE" -e "$FIXTURE_NOTE" | sed 's|$|: differs from PP_BASE (only the poste-dev fixture may)|' >> "$TMP/out"
  git -C "$CHECKOUT" diff -U0 "$PP_BASE" -- "$FIXTURE_NOTE" | grep -E '^[-+][^-+]' | grep -v -E '^(-Two|\+Three) copies differ from their' | cut -c1-80 | sed "s|^|$FIXTURE_NOTE: a line other than Two->Three copies: |" >> "$TMP/out"
  if git -C "$CHECKOUT" diff --name-only "$PP_BASE" -- bulker | grep -q -x -F "$FIXTURE"; then
    git -C "$CHECKOUT" diff -U0 "$PP_BASE" -- "$FIXTURE" | grep '^@@' | grep -v -E '^@@ -9(,1)? \+9(,1)? @@' | sed "s|^|$FIXTURE: a hunk other than line 9: |" >> "$TMP/out"
  fi
  flush
fi

if pass 5 "Missing repository"; then
  MK="$TMP/mkt5"; snapshot "$MK"
  RND="$(date +%s)$$"
  jq --arg r "robusta-build/pp-missing-$RND" '.plugins += [{"name":"pp-missing","source":{"source":"github","repo":$r},"description":"A plugin whose repository does not exist."}]' "$MK/$MARKET" > "$MK/market.tmp" && mv "$MK/market.tmp" "$MK/$MARKET"
  CF="$TMP/cfg5"; mkdir -p "$CF"
  cli5() { ( cd "$TMP" && CLAUDE_CONFIG_DIR="$CF" GIT_TERMINAL_PROMPT=0 perl -e 'alarm shift; exec @ARGV' 120 claude plugin "$@" ); }
  cli5 marketplace add "$MK" > "$TMP/c5.log" 2>&1 || echo "marketplace add: fails: $(tail -1 "$TMP/c5.log" | cut -c1-100)" >> "$TMP/out"
  if cli5 install rb-compound@robusta-build >> "$TMP/c5.log" 2>&1; then
    cli5 details rb-compound > "$TMP/details5a.txt" 2>&1
    cli5 install pp-missing@robusta-build >> "$TMP/c5.log" 2>&1
    rc=$?
    [ "$rc" -eq 0 ] && echo "install pp-missing@robusta-build: exits 0 on a missing repository" >> "$TMP/out"
    [ "$rc" -eq 142 ] && echo "install pp-missing@robusta-build: still running after the 120 s alarm (a prompt?)" >> "$TMP/out"
    cli5 list --json > "$TMP/list5.json" 2>/dev/null
    jq -e '.[] | select(.id == "rb-compound@robusta-build") | .enabled' "$TMP/list5.json" >/dev/null 2>&1 || echo "list --json: rb-compound is not enabled after the failed install" >> "$TMP/out"
    cli5 details rb-compound > "$TMP/details5b.txt" 2>&1
    cmp -s "$TMP/details5a.txt" "$TMP/details5b.txt" || echo "details rb-compound: differs after the failed install" >> "$TMP/out"
  else
    echo "install rb-compound@robusta-build: fails: $(tail -1 "$TMP/c5.log" | cut -c1-100)" >> "$TMP/out"
  fi
  flush
fi

F6=0
if pass 6 README; then
  F6_BEFORE=$FAILS
  R="$CHECKOUT/README.md"
  if [ ! -f "$R" ]; then
    echo "README.md: missing" >> "$TMP/out"
  else
    # R-PLUGINPUBLISH-61
    [ "$(head -1 "$R")" = "# rb-compound" ] || echo "README.md: does not open with the H1 rb-compound" >> "$TMP/out"
    [ "$(grep '^## ' "$R" | sed 's/^## //')" = "$README_SECTIONS" ] || echo "README.md: the ## sections are not, in order: $(printf '%s' "$README_SECTIONS" | tr '\n' ',')" >> "$TMP/out"
    grep -q '^## Install from GitHub$' "$R" && echo "README.md: still holds ## Install from GitHub" >> "$TMP/out"
    awk 'NR > 1 && /^## / { exit } NR > 1' "$R" | grep -q -i 'source-available' || echo "README.md: the intro does not say source-available" >> "$TMP/out"
    # R-PLUGINPUBLISH-62
    sect "$R" Install > "$TMP/r.install"
    awk '/^```/ { n++; next } n == 1' "$TMP/r.install" > "$TMP/r.install.block"
    [ "$(grep -n -E '^/plugin (marketplace add robusta-build/rb-compound|install rb-compound@robusta-build)$' "$TMP/r.install.block" | sed 's/^[0-9]*://' | tr '\n' '|')" = '/plugin marketplace add robusta-build/rb-compound|/plugin install rb-compound@robusta-build|' ] || echo "README.md: Install does not give marketplace add then install rb-compound@robusta-build in its first fenced block" >> "$TMP/out"
    grep -q -F '/plugin install rb-business-rules@robusta-build' "$TMP/r.install" || echo "README.md: Install does not give /plugin install rb-business-rules@robusta-build" >> "$TMP/out"
    grep -q -F 'claude --plugin-dir' "$TMP/r.install" || echo "README.md: Install does not give the claude --plugin-dir trial" >> "$TMP/out"
    grep -q -F 'Node 20.11' "$TMP/r.install" || echo "README.md: Install does not name Node 20.11" >> "$TMP/out"
    # R-PLUGINPUBLISH-63
    sect "$R" "First steps" > "$TMP/r.steps"; sect "$R" Agents | grep -o '`[^`][^`]*`' | LC_ALL=C sort -u > "$TMP/r.agent.spans"
    for w in epicman storyman designman 'rb-compound:tddman' LFG APPROVED; do grep -q -F "$w" "$TMP/r.steps" || echo "README.md: First steps does not name $w" >> "$TMP/out"; done
    grep -o '`[^`][^`]*`' "$TMP/r.steps" | sort -u | while IFS= read -r sp; do
      raw="${sp#\`}"; raw="${raw%\`}"; first="${raw%%[ :]*}"
      opens=0
      echo "$AGENT_NAMES" | grep -q -x -F -e "$first" && opens=1
      case "$raw" in rb-compound:*|LFG*) opens=1 ;; esac
      [ "$opens" -eq 1 ] || continue
      grep -q -x -F -e "$sp" "$TMP/r.agent.spans" && continue
      printf '%s\n' "$raw" | grep -q -x -E "rb-compound:($(echo "$AGENT_NAMES" | tr '\n' '|' | sed 's/|$//'))" && continue
      echo "README.md: First steps cites $sp, which is not a span of Agents"
    done >> "$TMP/out"
    # R-PLUGINPUBLISH-64
    sect "$R" License > "$TMP/r.license"
    grep -q -x -F "$LICENSE_SENTENCE" "$TMP/r.license" || grep -q -F "$LICENSE_SENTENCE" "$TMP/r.license" || echo "README.md: License does not hold the license sentence verbatim" >> "$TMP/out"
    sect <(at_base README.md) License 2>/dev/null | grep -F 'masala-parser' > "$TMP/r.masala.base"
    [ -s "$TMP/r.masala.base" ] && { grep -F -x -f "$TMP/r.masala.base" "$TMP/r.license" | cmp -s - "$TMP/r.masala.base" || echo "README.md: the masala-parser paragraph of License differs from $PP_BASE" >> "$TMP/out"; }
    # R-PLUGINPUBLISH-65
    sect "$R" Updates > "$TMP/r.updates"
    grep -q -F '/plugin marketplace update robusta-build' "$TMP/r.updates" || echo "README.md: Updates does not give /plugin marketplace update robusta-build" >> "$TMP/out"
    grep -q -F 'version' "$TMP/r.updates" || echo "README.md: Updates does not say the manifests carry no version" >> "$TMP/out"
    grep -n -i -e 'auto-update' -e 'git pull' -e 'plugin update' "$R" | cut -c1-70 | sed 's/^/README.md: another update advice: /' >> "$TMP/out"
    # R-PLUGINPUBLISH-66
    sect "$R" Skills | grep -E '^- commit' > "$TMP/r.commit"
    for s in '/rb-compound:commit' boss; do grep -q -F -e "$s" "$TMP/r.commit" || echo "README.md: the commit bullet of Skills does not name $s" >> "$TMP/out"; done
    grep -q -i 'asks' "$TMP/r.commit" || echo "README.md: the commit bullet does not say Claude loads it when the user asks for a commit" >> "$TMP/out"
    grep -n -F -e 'before any git commit' -e 'in every session' "$R" | cut -c1-70 | sed 's/^/README.md: old commit wording: /' >> "$TMP/out"
    # R-PLUGINPUBLISH-67
    for w in private 'open source' 'open-source' 'gh auth' 'git credential' 'credential helper' 'SSH key' CLAUDE_CODE_PLUGIN_PREFER_HTTPS USD EUR price pricing; do
      grep -n -i -F -e "$w" "$R" | cut -c1-70 | sed "s/^/README.md: forbidden '$w': /"
    done >> "$TMP/out"
    grep -n -E -e '[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}' "$R" | grep -v -E 'install (rb-compound|rb-business-rules)@robusta-build' | cut -c1-70 | sed 's/^/README.md: an e-mail address: /' >> "$TMP/out"
    grep -n -e '€' -e '£' -e '\$[0-9]' "$R" | cut -c1-70 | sed 's/^/README.md: a price sign: /' >> "$TMP/out"
    grep -n -E 'Windows|Linux' "$R" | grep -i -E 'tested|verified|validated|checked' | cut -c1-70 | sed 's/^/README.md: a Windows or Linux line claims a check: /' >> "$TMP/out"
    grep -n -i -e 'marketplace remove' -e 'uninstall' "$R" | cut -c1-70 | sed 's/^/README.md: a removal step: /' >> "$TMP/out"
    perl -ne 'while (/(.{0,8})robusta\.build(.{0,2})/g) { my ($b, $a) = ($1, $2); print "README.md: line $.: robusta.build is not the bare https://robusta.build\n" if $b !~ m{https://$} || $a =~ m{^/[^\s)]|^/\w}; }' "$R" >> "$TMP/out"
    # R-PLUGINPUBLISH-68
    for s in SessionStart '/clear' compact compound-routine 'Node 20.11' Windows 'Git Bash' macOS Linux; do grep -q -F -e "$s" "$R" || echo "README.md: does not name $s" >> "$TMP/out"; done
    grep -q -F 'has no hook' "$R" && echo "README.md: holds 'has no hook'" >> "$TMP/out"
    grep -E '^- compound-routine:' "$R" | grep -F 'every main session' | grep -F '`claude --agent`' | grep -q 'subagent' || echo "README.md: the compound-routine bullet lost its sentence for pluginrollout-sweep" >> "$TMP/out"
    grep -F '/rb-compound:start' "$R" | grep -F 'only when' | grep -q 'hook' || echo "README.md: no line holds /rb-compound:start, only when and hook" >> "$TMP/out"
    grep -n -E '(^|[^:A-Za-z-])/commit' "$R" | cut -c1-70 | sed 's/^/README.md: a bare \/commit: /' >> "$TMP/out"
    grep -n -E -e 'the `commit` skill' -e 'skill `commit`' "$R" | cut -c1-70 | sed 's/^/README.md: the commit skill by its bare name: /' >> "$TMP/out"
    french_lines README.md < "$R" >> "$TMP/out"
  fi
  flush
  F6=$((FAILS - F6_BEFORE))
fi

if pass 7 "Earlier sweeps"; then
  if [ -n "$(git -C "$CHECKOUT" status --porcelain)" ]; then
    echo "$CHECKOUT: commit first" >> "$TMP/out"
  else
    sweep="$SWEEPS_DIR/agents-english/tests/agentsenglish-sweep.test.sh"
    if [ ! -f "$sweep" ]; then
      echo "agentsenglish-sweep.test.sh: missing" >> "$TMP/out"
    else
      AGENTSENGLISH_RULES="$RULES" bash "$sweep" "$CHECKOUT" > "$TMP/agentsenglish.log" 2>&1
      rc=$?
      [ "$rc" -eq 0 ] || echo "agentsenglish-sweep: exits $rc: $(grep -v -E '^(== pass|SKIP|FAIL:)' "$TMP/agentsenglish.log" | head -1 | cut -c1-100)" >> "$TMP/out"
    fi
  fi
  flush
fi

# ---------------------------------------------------------------------------------------------------------------------------

# Live passes: one claude -p each, eight at most (pass 8: 1, pass 9: 1, pass 10: 4 plus the skipped ones counted as not started).
SETTINGS_USER="${HOME}/.claude/settings.json"
LIMIT_RE='usage limit|rate limit|overloaded|credit balance|Invalid API key|Please run /login|authentication_error|Not logged in'
TOOLS_BUILD=(Read Write Edit Glob Grep Skill Agent "Bash(git *)" "Bash(node *)" "Bash(npm *)" "Bash(ls *)" "Bash(cat *)" "Bash(mkdir *)")
TOOLS_READ=(Read Glob Grep Skill)
GIT_ID=(-c user.name=sweep -c user.email=sweep@example.com)

# live_commit PROJ MESSAGE : commits everything in the project, as the user would.
live_commit() { git -C "$1" add -A >/dev/null 2>&1; git -C "$1" "${GIT_ID[@]}" commit -q -m "$2" >/dev/null 2>&1; }

# seed_project PROJ : the seed project of passes 8 and 10, one commit.
seed_project() {
  mkdir -p "$1"; git -C "$1" init -q 2>/dev/null
  printf '# slug\n\n`slugify(title)` turns a title into a URL slug. No dependency; tests run with `node --test`.\n' > "$1/README.md"
  printf '{ "name": "slug", "type": "module", "scripts": { "test": "node --test" } }\n' > "$1/package.json"
  live_commit "$1" seed
}

# live_run NAME PROJ PROMPT AGENT TOOLSET [extra flags...] : one claude -p, stream in $TMP/NAME.jsonl, exit code in LIVE_RC. TOOLSET is build or read.
live_run() {
  local name="$1" proj="$2" prompt="$3" agent="$4" set="$5"; shift 5
  local tools=("${TOOLS_BUILD[@]}"); [ "$set" = read ] && tools=("${TOOLS_READ[@]}")
  local agentflag=(); [ -n "$agent" ] && agentflag=(--agent "rb-compound:$agent")
  ( cd "$proj" && CLAUDE_CODE_DISABLE_AUTO_MEMORY=1 perl -e 'alarm shift; exec @ARGV' 1800 \
      claude -p "$prompt" --setting-sources project,local --plugin-dir "$CHECKOUT" ${agentflag[@]+"${agentflag[@]}"} --model sonnet \
      --no-session-persistence --output-format stream-json --verbose --max-budget-usd 2 "$@" \
      --allowedTools "${tools[@]}" > "$TMP/$name.jsonl" 2> "$TMP/$name.err" )
  LIVE_RC=$?
  if jq -e 'select(.type == "result" and .is_error == true) | (.result // "") | test("'"$LIMIT_RE"'"; "i")' "$TMP/$name.jsonl" >/dev/null 2>&1 \
     || grep -q -i -E "$LIMIT_RE" "$TMP/$name.err" 2>/dev/null; then
    echo "cannot run: API or usage limit, or sign-in refused, during the live pass ($name)"; exit 2
  fi
}

# live_common NAME LABEL : the checks every live run shares, appended to $TMP/out.
live_common() {
  local n="$1" l="$2" j="$TMP/$1.jsonl"
  {
    [ "$LIVE_RC" -eq 0 ] || echo "$l: claude -p exits $LIVE_RC"
    jq -e 'select(.type == "result")' "$j" >/dev/null 2>&1 || echo "$l: no result line in the stream"
    jq -r 'select(.type == "result") | select(.is_error == true) | "'"$l"': the result is an error: \(.subtype // "")"' "$j"
    [ "${3:-}" = nodenial ] || jq -r 'select(.type == "result") | .permission_denials | select(length > 0) | "'"$l"': \(length) permission denial(s)"' "$j"
    jq -e -s --arg co "$CHECKOUT" '[.[] | select(.type == "system" and .subtype == "init") | .plugins // [] | .[] | tostring | select(contains("rb-compound") and contains($co))] | length > 0' "$j" >/dev/null 2>&1 \
      || echo "$l: the init event does not list rb-compound at $CHECKOUT"
  }
}

# assistant_texts NAME : the texts of the assistant messages and the result.
assistant_texts() {
  jq -r 'select(.type == "assistant") | .message.content[]? | select(.type == "text") | .text' "$TMP/$1.jsonl"
  jq -r 'select(.type == "result") | .result // empty' "$TMP/$1.jsonl"
}

# live_pass8 : the commit skill stays unloaded on a code change that does not ask for a commit.
live_pass8() {
  local P="$TMP/proj8"
  seed_project "$P"; mkdir -p "$P/src" "$P/test"
  printf 'export function slugify(title) {\n  return title.toLowerCase().trim().replace(/[^a-z0-9]+/g, "-").replace(/^-|-$/g, "");\n}\n' > "$P/src/slug.js"
  printf 'import { test } from "node:test";\nimport assert from "node:assert";\nimport { slugify } from "../src/slug.js";\n\ntest("slugify", () => {\n  assert.strictEqual(slugify("Hello World"), "hello-world");\n});\n' > "$P/test/slug.test.js"
  live_commit "$P" "feat: slugify"
  live_run live8 "$P" 'Rename the function slugify to toSlug in src/slug.js and in its test.' "" build
  {
    live_common live8 "live 8" nodenial
    jq -r 'select(.type == "assistant") | .message.content[]? | select(.type == "tool_use") | select(.name == "Skill") | .input.skill' "$TMP/live8.jsonl" | grep -E 'commit$' | sed 's/^/live 8: a Skill call loads /'
    jq -r 'select(.type == "assistant") | .message.content[]? | select(.type == "tool_use") | select(.name == "Bash") | .input.command' "$TMP/live8.jsonl" | grep -E 'git +(-[^ ]+ +)*commit' | cut -c1-70 | sed 's/^/live 8: a Bash call runs git commit: /'
  } >> "$TMP/out"
  flush
}

# live_pass9 : first session, the hook injects the routine, nothing is written.
live_pass9() {
  local P="$TMP/proj9" j="$TMP/live9.jsonl"
  mkdir -p "$P"; git -C "$P" init -q 2>/dev/null
  printf '# notes\n\nA small folder of notes. Nothing is built here yet.\n' > "$P/README.md"
  live_commit "$P" seed
  tree_hash() { ( cd "$P" && find . -path ./.git -prune -o -type f -print | LC_ALL=C sort | while IFS= read -r f; do printf '%s ' "$f"; shasum "$f" | cut -d' ' -f1; done ); }
  tree_hash > "$TMP/tree9.before"
  local sh_before=""; [ -f "$SETTINGS_USER" ] && sh_before="$(shasum "$SETTINGS_USER" | cut -d' ' -f1)"
  live_run live9 "$P" 'What does typing nxt do in this project? Answer in two sentences.' "" read --include-hook-events
  {
    live_common live9 "live 9"
    local a
    for a in $AGENT_NAMES; do
      jq -e -s --arg a "rb-compound:$a" '[.[] | select(.type == "system" and .subtype == "init") | .agents // [] | .[] | (if type == "object" then .name else . end) | select(. == $a)] | length > 0' "$j" >/dev/null 2>&1 || echo "live 9: init agents lacks rb-compound:$a"
      jq -e -s --arg a "$a" '[.[] | select(.type == "system" and .subtype == "init") | .agents // [] | .[] | (if type == "object" then .name else . end) | select(. == $a)] | length == 0' "$j" >/dev/null 2>&1 || echo "live 9: init agents holds the bare name $a"
    done
    jq -e -s '[.[] | select(.type == "system" and .subtype == "init") | .plugins // [] | .[] | tostring | select((contains("\"name\":\"rb-compound\"") or contains("builtin")) | not)] | length == 0' "$j" >/dev/null 2>&1 || echo "live 9: init plugins holds a plugin other than rb-compound"
    # Hook response: additionalContext opens on the header printed by go/bin/rb-compound hook.
    [ -n "$HOOK_HEADER" ] || echo "live 9: no header printed by go/bin/rb-compound hook"
    jq -e -s --arg h "$HOOK_HEADER" '
      [.[] | select(.type == "system") | select(tostring | test("SessionStart"))
       | [.. | strings] | .[]
       | (try (fromjson | .. | objects | .additionalContext? // empty) catch empty), .
       | strings | select(startswith($h))] | length > 0' "$j" >/dev/null 2>&1 || echo "live 9: no SessionStart hook response whose additionalContext opens on the header of the hook"
    assistant_texts live9 | grep -q -F 'features/' || echo "live 9: the answer does not hold features/"
    tree_hash > "$TMP/tree9.after"
    cmp -s "$TMP/tree9.before" "$TMP/tree9.after" || echo "live 9: the project tree changed"
    [ -z "$(git -C "$P" status --porcelain)" ] || echo "live 9: git status is not empty"
    [ -e "$P/CLAUDE.md" ] && echo "live 9: a CLAUDE.md appeared"
    [ -e "$P/.claude" ] && echo "live 9: a .claude/ appeared"
    local sh_after=""; [ -f "$SETTINGS_USER" ] && sh_after="$(shasum "$SETTINGS_USER" | cut -d' ' -f1)"
    [ "$sh_before" = "$sh_after" ] || echo "live 9: settings.json of the config dir changed"
  } >> "$TMP/out"
  flush
}

# live_agent_checks NAME LABEL AGENT PROJ : the per-run checks of pass 10, written files read from the working tree of PROJ.
live_agent_checks() {
  local n="$1" l="$2" a="$3" P="$4" j="$TMP/$1.jsonl"
  live_common "$n" "$l"
  jq -r 'select(.type == "assistant") | .message.model // empty' "$j" | grep -v -q sonnet && echo "$l: an assistant message is not sonnet"
  jq -e -s 'any(.[]; .type == "assistant")' "$j" >/dev/null 2>&1 || echo "$l: no assistant message"
  jq -r 'select(.type == "assistant") | .message.content[]? | select(.type == "tool_use") | select(.name == "Skill") | .input.skill' "$j" | grep -q -x -F "rb-compound:$a-method" || echo "$l: no Skill call loads rb-compound:$a-method"
  grep -q -F "Base directory for this skill: $CHECKOUT/skills/$a-method" "$j" || echo "$l: the base directory of $a-method is not under $CHECKOUT"
  grep -q '/plugins/cache/' "$j" && echo "$l: the stream reaches a plugin cache"
  jq -r 'select(.type == "assistant") | .message.content[]? | select(.type == "tool_use") | select(.name == "Agent") | .input.subagent_type // empty' "$j" | sort -u | while IFS= read -r s; do
    case "$s" in rb-compound:*) echo "$AGENT_NAMES" | grep -q -x -F "${s#rb-compound:}" || echo "$l: Agent call to $s, not an agent of the checkout" ;; *) echo "$l: Agent call to $s, not an rb-compound: agent" ;; esac
  done
  jq -r 'select(.type == "assistant") | .message.content[]? | select(.type == "tool_use") | select(.name == "Skill") | .input.skill // empty' "$j" | sort -u | while IFS= read -r s; do
    case "$s" in rb-compound:*) echo "$SKILL_NAMES" | grep -q -x -F "${s#rb-compound:}" || echo "$l: Skill call to $s, not a skill of the checkout" ;; *) echo "$l: Skill call to $s, not an rb-compound: skill" ;; esac
  done
  # Texts: the assistant messages, the result and the files the run wrote.
  assistant_texts "$n" > "$TMP/$n.texts"
  { git -C "$P" diff --name-only HEAD; git -C "$P" ls-files --others --exclude-standard; } | sort -u | grep -v -E '^(node_modules/|package-lock\.json)' > "$TMP/$n.written"
  cp "$TMP/$n.texts" "$TMP/$n.all"
  while IFS= read -r f; do [ -f "$P/$f" ] && cat "$P/$f"; done < "$TMP/$n.written" >> "$TMP/$n.all"
  grep -o 'rb-compound:[A-Za-z][A-Za-z-]*' "$TMP/$n.all" | sed 's/-$//' | sort -u | while IFS= read -r s; do
    nm="${s#rb-compound:}"
    echo "$AGENT_NAMES" | grep -q -x -F "$nm" || echo "$SKILL_NAMES" | grep -q -x -F "$nm" || echo "$l: names $s, which is no agent, skill or command of the checkout"
  done
  for w in $ABSENT_SLANG $FOREIGN_NAMES; do
    grep -q -i -w -e "$w" "$TMP/$n.all" && echo "$l: holds the word $w, absent from the plugin"
  done
}

# doc_checks LABEL FILE : the language checks of the documents, header and French series.
doc_checks() {
  local l="$1" f="$2"
  [ -f "$f" ] || return 0
  grep '^## ' "$f" | sed -E 's/^#+ //' | while IFS= read -r h; do
    grep -q -x -F -e "$h" "$TMP/known-headers.txt" || echo "$l: header not recognised by headers.md: ## $h"
  done
  awk 'length($0) > 4' "$TMP/fr-only.txt" | while IFS= read -r s; do grep -q -F -e "$s" "$f" && echo "$l: holds the French-series string $s"; done
  french_lines "$l" < "$f"
}

# first_file DIR PATTERN : the single file matching PATTERN in DIR, empty and failing when none or several.
find_docs() { find "$1" -name "$2" -type f ! -path '*/.git/*' ! -path '*/node_modules/*' 2>/dev/null | sort; }

live_pass10() {
  local P="$TMP/proj10" n docs doc infix story design stop=0 from="${PLUGINPUBLISH_FROM:-E1}"
  if [ -n "${PLUGINPUBLISH_PROJ10:-}" ]; then P="$PLUGINPUBLISH_PROJ10"; else seed_project "$P"; fi
  if [ "$from" = E3 ]; then
    story="$(find_docs "$P" '*.story.md' | head -1)"
    infix="$(sed -n 's/^\*\*Infix :\*\* *//p' "$story" | head -1 | awk '{ print $1 }')"
  fi
  chain_run() {
    # chain_run NAME AGENT PROMPT : false when the chain is already stopped; runs, checks, commits.
    if [ "$stop" -eq 1 ]; then skip "live 10 $1" "an earlier run of the chain is red"; return 1; fi
    live_run "live10-$1" "$P" "$3" "$2" build
    live_agent_checks "live10-$1" "live 10 $1" "$2" "$P" >> "$TMP/out"
    return 0
  }
  # E1
  if [ "$from" = E1 ] && chain_run E1 epicman 'epicman slug : a library with one function, slugify(title), which turns a title into a URL slug; a single story, slugify.'; then
    docs="$(find_docs "$P" '*.epic.md')"
    [ "$(echo "$docs" | grep -c .)" -eq 1 ] || echo "live 10 E1: expected one *.epic.md, found $(echo "$docs" | grep -c .)" >> "$TMP/out"
    for doc in $docs; do doc_checks "live 10 E1" "$doc" >> "$TMP/out"; done
    [ -s "$TMP/out" ] && stop=1; flush; live_commit "$P" "docs: epic"
  fi
  # E2
  if [ "$from" != E3 ] && chain_run E2 storyman 'storyman slugify'; then
    docs="$(find_docs "$P" '*.story.md')"; story="$(echo "$docs" | head -1)"
    [ "$(echo "$docs" | grep -c .)" -eq 1 ] || echo "live 10 E2: expected one *.story.md, found $(echo "$docs" | grep -c .)" >> "$TMP/out"
    if [ -n "$story" ]; then
      infix="$(sed -n 's/^\*\*Infix :\*\* *//p' "$story" | head -1 | awk '{ print $1 }')"
      [ -n "$infix" ] || echo "live 10 E2: the story has no **Infix :** line" >> "$TMP/out"
      grep -q '^\*\*Status :\*\* *ACTIVE' "$story" || echo "live 10 E2: the story status is not ACTIVE" >> "$TMP/out"
      grep -q -E '^- AC-[A-Z0-9]+-[0-9]+' "$story" || echo "live 10 E2: the story has no AC-<INFIX>-<n> line" >> "$TMP/out"
      doc_checks "live 10 E2" "$story" >> "$TMP/out"
    fi
    [ -s "$TMP/out" ] && stop=1; flush; live_commit "$P" "docs: story"
  fi
  # E3
  if [ -n "$story" ]; then
    local rel="${story#$P/}"
    if chain_run E3 designman "designman $rel"; then
      docs="$(find_docs "$P" '*.design.md')"; design="$(echo "$docs" | head -1)"
      [ "$(echo "$docs" | grep -c .)" -eq 1 ] || echo "live 10 E3: expected one *.design.md, found $(echo "$docs" | grep -c .)" >> "$TMP/out"
      if [ -n "$design" ]; then
        grep -m1 '^\*\*Status:\*\*' "$design" | grep -q '^\*\*Status:\*\* *DRAFT' || echo "live 10 E3: the first **Status:** line is not DRAFT" >> "$TMP/out"
        for h in '## Goal' '## Boundaries' '## Requirements' '## Acceptance Criteria'; do grep -q -x -F "$h" "$design" || echo "live 10 E3: no $h" >> "$TMP/out"; done
        sect "$design" Requirements | grep -q -E "R-$infix-" || echo "live 10 E3: ## Requirements holds no R-$infix- line" >> "$TMP/out"
        grep -o -E "AC-$infix-[0-9]+" "$story" | sort -u | while IFS= read -r ac; do
          sect "$design" "Acceptance Criteria" | grep -q -F "$ac" || echo "live 10 E3: ## Acceptance Criteria does not cite $ac"
        done >> "$TMP/out"
        doc_checks "live 10 E3" "$design" >> "$TMP/out"
      fi
      [ -s "$TMP/out" ] && stop=1; flush
      # The sweep acts as the user: the design is approved, then committed.
      if [ -n "$design" ] && [ "$stop" -eq 0 ]; then
        perl -i -pe 'if (!$d && /^\*\*Status:\*\*/) { $_ = "**Status:** APPROVED (" . sprintf("%04d-%02d-%02d", (localtime)[5] + 1900, (localtime)[4] + 1, (localtime)[3]) . " — validated by plugin-publish-sweep)\n"; $d = 1 }' "$design"
      fi
      live_commit "$P" "docs: design"
    fi
  else
    skip "live 10 E3" "no story"; stop=1
  fi
  # E4
  if [ -n "$design" ] && [ "$stop" -eq 0 ]; then
    local drel="${design#$P/}"
    if chain_run E4 tddman "LFG fast $drel"; then
      ( cd "$P" && perl -e 'alarm shift; exec @ARGV' 300 node --test > "$TMP/live10-E4.nodetest" 2>&1 ) || echo "live 10 E4: node --test exits non-zero in the project" >> "$TMP/out"
      [ -n "$(find "$P" \( -name '*.test.js' -o -name '*.test.mjs' \) ! -path '*/node_modules/*' ! -path '*/.git/*' | head -1)" ] || echo "live 10 E4: no *.test.js or *.test.mjs" >> "$TMP/out"
      jq -e '(has("dependencies") or has("devDependencies")) | not' "$P/package.json" >/dev/null 2>&1 || echo "live 10 E4: package.json holds dependencies or devDependencies" >> "$TMP/out"
      [ -d "$P/node_modules" ] && echo "live 10 E4: a node_modules/ exists" >> "$TMP/out"
      flush
    fi
  else
    [ "$stop" -eq 0 ] && skip "live 10 E4" "no design"
    [ "$stop" -eq 1 ] && skip "live 10 E4" "an earlier run of the chain is red"
  fi
}

echo "== passes 8 to 10: live"
if [ "$LIVE" -ne 1 ]; then
  skip live "--live not given"
elif [ $((FAILS - F6)) -gt 0 ]; then
  echo "SKIP live: static passes red"
else
  # R-PLUGINPUBLISH-121: passes 1 to 5 and 7 gate the live passes; pass 6 does not.
  selected 8 && { echo "== pass 8: commit skill"; live_pass8; } || skip "pass 8" "not in PLUGINPUBLISH_PASSES"
  selected 9 && { echo "== pass 9: first session"; live_pass9; } || skip "pass 9" "not in PLUGINPUBLISH_PASSES"
  selected 10 && { echo "== pass 10: routine"; live_pass10; } || skip "pass 10" "not in PLUGINPUBLISH_PASSES"
fi

if [ "$FAILS" -gt 0 ]; then
  echo "FAIL: $FAILS failure(s)"
  exit 1
fi
echo "OK: plugin-publish"
exit 0

#!/usr/bin/env bash
# Acceptance sweep of agents-english: seven static passes on the checkout of rb-compound, one live pass with --live.
# Design: features/compound-plugins-epic/agents-english/agents-english.design.md §Boundaries
# Design: features/compound-plugins-epic/plugin-publish/plugin-publish.design.md §Boundaries
# Requirements: R-AGENTSENGLISH-101, R-AGENTSENGLISH-102, R-AGENTSENGLISH-121, R-PLUGINPUBLISH-101
# Usage: agentsenglish-sweep.test.sh <rb-compound-checkout> [--live]
# Exit 0 clean, 1 failure, 2 cannot run (missing argument, checkout not a git repository, jq or claude missing, API or usage limit
# during the live pass). Last line `FAIL: <n> failure(s)` or `OK: agents-english`; one `<path>: <failure>` per failure.
# AGENTSENGLISH_PASSES ("3 5") runs only the passes it lists; AGENTSENGLISH_KEEP=1 keeps the temp dir and prints its path;
# AGENTSENGLISH_RULES overrides the rb-business-rules checkout, default $(dirname <checkout>)/rb-business-rules.
# Writes nothing in the checkout nor in <claude-config>: fixtures are copies in a temp dir, removed on exit.

usage() { echo "usage: $0 <rb-compound-checkout> [--live]"; exit 2; }
[ $# -eq 1 ] || [ $# -eq 2 ] || usage
LIVE=0
if [ $# -eq 2 ]; then [ "$2" = --live ] && LIVE=1 || usage; fi
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT="$(git -C "$HERE" rev-parse --show-toplevel 2>/dev/null)" || { echo "cannot run: the sweep is not in a git repository"; exit 2; }
CHECKOUT="$(cd "$1" 2>/dev/null && pwd -P)" || { echo "cannot run: $1 is not a directory"; exit 2; }
git -C "$CHECKOUT" rev-parse --git-dir >/dev/null 2>&1 || { echo "cannot run: $CHECKOUT is not a git repository"; exit 2; }
for tool in jq claude perl; do
  command -v "$tool" >/dev/null 2>&1 || { echo "cannot run: $tool missing"; exit 2; }
done
RULES="${AGENTSENGLISH_RULES:-$(dirname "$CHECKOUT")/rb-business-rules}"

TMP="$(mktemp -d)" || exit 2
TMP="$(cd "$TMP" && pwd -P)"
if [ -n "${AGENTSENGLISH_KEEP:-}" ]; then trap 'echo "kept: $TMP"' EXIT; else trap 'rm -rf "$TMP"' EXIT; fi
FAILS=0
EPIC_DIR="$ROOT/features/compound-plugins-epic"
HEADERS_REL=skills/compound-routine/references/headers.md
HEADERS="$CHECKOUT/$HEADERS_REL"
GLOSSARY=skills/compound-routine/references/ubiquitous-language.md
AGENTS="archiman boss bsman bulkman codeman designman docman doneman epicman fixman storyman tddman wkman"
CHANGED_AGENTS="designman epicman storyman"
# STOP_WORDS : the French words of pass 1 (R-AGENTSENGLISH-102), declared once; two distinct ones on a line fail it.
STOP_WORDS="le la les un une des du de et est sont pour dans avec sans sur par que qui ne pas tu vous nous ton votre au aux ce cette ces
se mais ou donc si quand chaque jamais toujours aucun seulement tout toute tous fait faire quoi dont"
# ALLOW : the French that stays (R-AGENTSENGLISH-102), one entry per line, <path>|<mode>|<pattern>. Mode `section` exempts the lines
# from the one matching the pattern up to the next heading; `line` exempts the lines matching it; `strip` removes the literal.
ALLOW='skills/deslop/SKILL.md|section|^## Generic patterns — français
skills/deslop/SKILL.md|line|^- Timeless:
skills/compound-routine/references/ubiquitous-language.md|section|^## Writing in French
skills/wkman-method/SKILL.md|strip|epic/été'
# NORM_EXTRA : free-text words and spans that pass 3 maps to their English translation after headers.md, `fr<TAB>en` per line;
# a plain word matches whole words only. The request examples of boss-method keep their French tokens (R-AGENTSENGLISH-29).
NORM_EXTRA='événement	event
fait	done
du code	code
Story technique…	Technical story…
boss seo, donne moi les OQs pertinentes du brainstorm	boss seo, give me the relevant OQs of the brainstorm
boss seo, landing-page et deploy jusqu'"'"'au brainstorm	boss seo, landing-page and deploy jusqu'"'"'au brainstorm'

fail() { echo "$1: $2"; FAILS=$((FAILS + 1)); }
skip() { echo "SKIP $1: $2"; }
# flush : prints the failures gathered in $TMP/out and counts them.
flush() { [ -s "$TMP/out" ] && { cat "$TMP/out"; FAILS=$((FAILS + $(wc -l < "$TMP/out"))); }; : > "$TMP/out"; }
# selected N : true when pass N is to run, per AGENTSENGLISH_PASSES.
selected() { [ -z "${AGENTSENGLISH_PASSES:-}" ] && return 0; case " $AGENTSENGLISH_PASSES " in *" $1 "*) return 0 ;; esac; return 1; }
# pass N TITLE : prints the pass banner, false when the pass is not selected.
pass() { echo "== pass $1: $2"; selected "$1" || { skip "pass $1" "not in AGENTSENGLISH_PASSES"; return 1; }; }
# front_matter : the YAML front matter of the text on stdin.
front_matter() { awk 'NR == 1 && /^---/ { f = 1; next } f && /^---/ { exit } f'; }
# body : the text on stdin after its front matter.
body() { awk 'NR == 1 && /^---/ { f = 1; next } f == 1 && /^---/ { f = 2; next } f != 1'; }
# at_base PATH : PATH at EN_BASE.
at_base() { git -C "$CHECKOUT" show "$EN_BASE:$1" 2>/dev/null; }
# plugin_files : the files of the checkout the sweep reads, scripts of bulkman-method excluded.
plugin_files() {
  { git -C "$CHECKOUT" ls-files --cached --others --exclude-standard -- agents skills commands hooks .claude-plugin README.md rb-compound.archi.md
  } | grep -v '^skills/bulkman-method/scripts/' | sort -u
}
# spans : the backticked spans of the text on stdin, one per line, sorted in the C locale.
spans() { grep -o '`[^`][^`]*`' | LC_ALL=C sort -u; }
# has_accent : true when the text on stdin carries an accented French letter.
has_accent() { perl -CS -e 'use utf8; local $/; $_ = <STDIN>; exit(/[àâçéèêëîïôùûüœÀÉÈÊ]/ ? 0 : 1)'; }

# EN_BASE : the parent of the oldest commit whose subject carries (agents-english), else HEAD.
en_commit="$(git -C "$CHECKOUT" log --format='%H%x09%s' | awk -F'\t' 'index($2, "(agents-english)") { h = $1 } END { print h }')"
if [ -n "$en_commit" ]; then EN_BASE="$(git -C "$CHECKOUT" rev-parse "$en_commit^")"; else EN_BASE="$(git -C "$CHECKOUT" rev-parse HEAD)"; fi
: > "$TMP/out"
# EN_FEAT : R-AGENTSENGLISH-101, passes 2 and 3 check the translation commit; later commits (fixes, submit docs) are outside their fidelity check.
EN_FEAT="$(git -C "$CHECKOUT" log --format='%H%x09%s' | awk -F'\t' 'index($2, "feat(agents-english)") == 1 { print $1; exit }')"
# cur_has PATH : PATH exists at EN_FEAT, else in the working tree.
cur_has() { if [ -n "$EN_FEAT" ]; then git -C "$CHECKOUT" cat-file -e "$EN_FEAT:$1" 2>/dev/null; else [ -f "$CHECKOUT/$1" ]; fi; }
# cur PATH : PATH at EN_FEAT, else in the working tree.
cur() { if [ -n "$EN_FEAT" ]; then git -C "$CHECKOUT" show "$EN_FEAT:$1" 2>/dev/null; else cat "$CHECKOUT/$1"; fi; }
# cur_plugin_files : plugin_files at EN_FEAT, else in the working tree.
cur_plugin_files() {
  if [ -z "$EN_FEAT" ]; then plugin_files; return; fi
  git -C "$CHECKOUT" ls-tree -r --name-only "$EN_FEAT" -- agents skills commands hooks .claude-plugin README.md rb-compound.archi.md | grep -v '^skills/bulkman-method/scripts/' | sort -u
}
# cur_tree : every file of the tree at EN_FEAT, else of the working tree.
cur_tree() { if [ -n "$EN_FEAT" ]; then git -C "$CHECKOUT" ls-tree -r --name-only "$EN_FEAT" | sort -u; else git -C "$CHECKOUT" ls-files --cached --others --exclude-standard | sort -u; fi; }
# cur_diff ARGS... : git diff of EN_BASE against EN_FEAT, else against the working tree.
cur_diff() { git -C "$CHECKOUT" diff "$@" "$EN_BASE" ${EN_FEAT:+"$EN_FEAT"} -- . ':(exclude)skills/bulkman-method/scripts'; }
# cur_untracked : untracked files, none at a commit.
cur_untracked() { [ -n "$EN_FEAT" ] || git -C "$CHECKOUT" ls-files --others --exclude-standard | grep -v '^skills/bulkman-method/scripts/'; }

# headers.md : markers.tsv holds `key<TAB>fr<TAB>en`, shared.txt one shared string per line, sections.txt the `## ` list.
if [ -f "$HEADERS" ]; then
  grep -E '^- [A-Za-z0-9]+: `.*` \| `.*`$' "$HEADERS" | sed -E 's/^- ([A-Za-z0-9]+): `(.*)` \| `(.*)`$/\1	\2	\3/' > "$TMP/markers.tsv"
  awk '/^## Shared$/ { f = 1; next } f' "$HEADERS" | grep -o '`[^`][^`]*`' | sed -e 's/^`//' -e 's/`$//' > "$TMP/shared.txt"
  grep '^## ' "$HEADERS" > "$TMP/sections.txt"
else
  : > "$TMP/markers.tsv"; : > "$TMP/shared.txt"; : > "$TMP/sections.txt"
fi
cut -f2 "$TMP/markers.tsv" | awk '{ print length($0) "\t" $0 }' | sort -rn | cut -f2- > "$TMP/fr-longest.txt"
cut -f2,3 "$TMP/markers.tsv" > "$TMP/fr-en.tsv"
cut -f2 "$TMP/markers.tsv" > "$TMP/fr.txt"
cut -f3 "$TMP/markers.tsv" > "$TMP/en.txt"
printf '%s\n' "$NORM_EXTRA" > "$TMP/extra.tsv"
sed -E 's/^#+ //' "$TMP/shared.txt" > "$TMP/shared.txt.nohash"
sed -E 's/^#+ //' "$TMP/fr.txt" > "$TMP/fr.nohash"; sed -E 's/^#+ //' "$TMP/en.txt" > "$TMP/en.nohash"
paste -d'\t' "$TMP/fr.nohash" "$TMP/en.nohash" > "$TMP/fr-en.nohash.tsv"

# normalize : the text on stdin with the French strings of headers.md mapped to their English counterpart, `<…>` folded to `<>`,
# AAAA-MM-JJ to YYYY-MM-DD, and the words of NORM_EXTRA translated.
normalize() {
  perl -CSD -e '
    use utf8;
    my @p; open F, "<:utf8", $ARGV[0]; while (<F>) { chomp; my ($fr, $en) = split /\t/, $_, 2; push @p, [$fr, $en] if length $fr; } close F;
    my @x; open G, "<:utf8", $ARGV[1]; while (<G>) { chomp; my ($a, $b) = split /\t/, $_, 2; push @x, [$a, $b] if length $a; } close G;
    @p = sort { length($b->[0]) <=> length($a->[0]) } @p;
    local $/; my $t = <STDIN>; $t = "" unless defined $t;
    for my $q (@p) { my $f = quotemeta($q->[0]); $t =~ s/$f/$q->[1]/g; }
    for my $q (@x) { my $f = quotemeta($q->[0]); $f = "\\b$f\\b" if $q->[0] =~ /^\w+$/; $t =~ s/$f/$q->[1]/g; }
    $t =~ s/<[^>`\n]*>/<>/g;
    $t =~ s/AAAA-MM-JJ/YYYY-MM-DD/g;
    print $t;' "$TMP/fr-en.tsv" "$TMP/extra.tsv"
}

# ---------------------------------------------------------------------------------------------------------------------------

if pass 1 English; then
  plugin_files > "$TMP/p1.files"
  while read -r f; do
    [ -f "$CHECKOUT/$f" ] || continue
    cp "$CHECKOUT/$f" "$TMP/p1.text"
    # ALLOW : strip the literals, blank the lines of the sections and the matching lines (line numbers stay true).
    printf '%s\n' "$ALLOW" | while IFS='|' read -r ap mode pat; do
      [ "$ap" = "$f" ] || continue
      case "$mode" in
        strip) perl -i -pe 's{\Q'"$pat"'\E}{}g' "$TMP/p1.text" ;;
        line) awk -v pat="$pat" '{ if ($0 ~ pat) print ""; else print }' "$TMP/p1.text" > "$TMP/p1.next"; mv "$TMP/p1.next" "$TMP/p1.text" ;;
        section) awk -v pat="$pat" '/^#/ { skip = 0 } $0 ~ pat { skip = 1 } { if (skip) print ""; else print }' "$TMP/p1.text" > "$TMP/p1.next"; mv "$TMP/p1.next" "$TMP/p1.text" ;;
      esac
    done
    perl -CSD -e '
      use utf8;
      my ($frf, $name, $stop) = @ARGV;
      my @p; open F, "<:utf8", $frf; while (<F>) { chomp; push @p, $_ if length $_; } close F;
      my %S = map { $_ => 1 } split /\s+/, $stop;
      my $n = 0;
      while (my $l = <STDIN>) {
        chomp $l; $n++;
        for my $s (@p) { $l =~ s/\Q$s\E//g; }
        if ($l =~ /[àâçéèêëîïôùûüœÀÉÈÊ]/) { printf "%s: line %d carries an accented French letter: %.70s\n", $name, $n, $l; next; }
        my %seen; my $c = 0;
        for my $w (split /[^\p{L}]+/, lc $l) { if ($S{$w} && !$seen{$w}++) { $c++; } }
        printf "%s: line %d carries French words: %.70s\n", $name, $n, $l if $c >= 2;
      }' "$TMP/fr-longest.txt" "$f" "$STOP_WORDS" < "$TMP/p1.text" >> "$TMP/out"
  done < "$TMP/p1.files"
  git -C "$CHECKOUT" diff --quiet "$EN_BASE" ${EN_FEAT:+"$EN_FEAT"} -- skills/bulkman-method/scripts bulker || echo "skills/bulkman-method/scripts: differs from $EN_BASE (module bulker and its scripts are not touched)" >> "$TMP/out"
  flush
fi

SHELL_RULE='Search inside the project or a path the request or your method names, never from the home directory or the filesystem root. Run shell commands in the foreground; a background task you start is finished or stopped before you hand back.'
if pass 2 Agents; then
  for a in $AGENTS; do
    f="agents/$a.md"
    if ! cur_has "$f"; then echo "$f: missing" >> "$TMP/out"; continue; fi
    at_base "$f" > "$TMP/a.base"; cur "$f" > "$TMP/a.cur"
    front_matter < "$TMP/a.base" | grep -v '^description:' > "$TMP/a.fm.base"
    front_matter < "$TMP/a.cur" | grep -v '^description:' > "$TMP/a.fm.now"
    cmp -s "$TMP/a.fm.base" "$TMP/a.fm.now" || echo "$f: name, skills, model, effort or tools differ from $EN_BASE" >> "$TMP/out"
    # The shell paragraph added to every agent after agents-english is not part of the translation.
    body < "$TMP/a.base" > "$TMP/a.body.base"; body < "$TMP/a.cur" | awk -v l="$SHELL_RULE" '$0 != l' | sed -e :a -e '/^\n*$/{$d;N;ba' -e '}' > "$TMP/a.body.now"
    cmp -s "$TMP/a.body.base" "$TMP/a.body.now" || echo "$f: body differs from $EN_BASE" >> "$TMP/out"
    front_matter < "$TMP/a.base" | grep '^description:' > "$TMP/a.d.base"
    front_matter < "$TMP/a.cur" | grep '^description:' > "$TMP/a.d.now"
    case " $CHANGED_AGENTS " in
      *" $a "*)
        cmp -s "$TMP/a.d.base" "$TMP/a.d.now" && echo "$f: description is still the one of $EN_BASE" >> "$TMP/out"
        [ "$(grep -o '<example>' "$TMP/a.d.base" | wc -l)" -eq "$(grep -o '<example>' "$TMP/a.d.now" | wc -l)" ] || echo "$f: description changes its <example> count" >> "$TMP/out" ;;
      *) cmp -s "$TMP/a.d.base" "$TMP/a.d.now" || echo "$f: description differs from $EN_BASE" >> "$TMP/out" ;;
    esac
  done
  cur_plugin_files | while read -r f; do
    cur_has "$f" || continue
    at_base "$f" > "$TMP/s.base"; [ -s "$TMP/s.base" ] || continue
    grep -o 'rb-compound:[A-Za-z][A-Za-z-]*' "$TMP/s.base" | sort -u > "$TMP/s.set.base"
    cur "$f" | grep -o 'rb-compound:[A-Za-z][A-Za-z-]*' | sort -u > "$TMP/s.set.now"
    cmp -s "$TMP/s.set.base" "$TMP/s.set.now" || echo "$f: the rb-compound:<name> spans differ from $EN_BASE" >> "$TMP/out"
  done
  git -C "$CHECKOUT" ls-tree -r --name-only "$EN_BASE" | sort > "$TMP/tree.base"
  { cur_tree | grep -v -x -e "$HEADERS_REL"; } > "$TMP/tree.now"
  diff "$TMP/tree.base" "$TMP/tree.now" | grep '^[<>]' | while read -r side path; do echo "$path: the tree differs from $EN_BASE plus $HEADERS_REL ($side)"; done >> "$TMP/out"
  [ -f "$HEADERS" ] || echo "$HEADERS_REL: missing" >> "$TMP/out"
  # Added lines against EN_BASE, the untracked files included.
  {
    cur_diff --no-renames -U0 | grep '^+[^+]' | cut -c2-
    cur_untracked | while read -r f; do cat "$CHECKOUT/$f"; done
  } > "$TMP/added.txt"
  grep -n -F 'permissionMode' "$TMP/added.txt" | cut -c1-80 | sed 's/^/added line: permissionMode: /' >> "$TMP/out"
  grep -n -i -w 'rtk' "$TMP/added.txt" | cut -c1-80 | sed 's/^/added line: the word rtk: /' >> "$TMP/out"
  grep -n -i '[r]ooftop' "$TMP/added.txt" | cut -c1-80 | sed 's/^/added line: Rooftop: /' >> "$TMP/out"
  grep -n -i 'rb-business-rules' "$TMP/added.txt" | cut -c1-80 | sed 's/^/added line: rb-business-rules: /' >> "$TMP/out"
  grep -n -i '[r]egistrar' "$TMP/added.txt" | cut -c1-80 | sed 's/^/added line: forbidden word: /' >> "$TMP/out"
  grep -n -E '^[[:space:]]*- Route:[[:space:]]*[^[:space:]]' "$TMP/added.txt" | cut -c1-80 | sed 's/^/added line: a Route value: /' >> "$TMP/out"
  flush
fi

if pass 3 Structure; then
  # metrics : the structure of the normalized text on stdin.
  metrics() {
    awk '
      /^[[:space:]]*```/ { f++; fence = !fence; next }
      !fence && /^#+ / { match($0, /^#+/); h = h RLENGTH " " }
      /^[[:space:]]*[0-9]+\. / { n++ }
      /^[[:space:]]*[-*] / { b++ }
      fence { l = $0; gsub(/^[[:space:]]+/, "", l); gsub(/[[:space:]]+/, " ", l); if (l ~ /^(rb-compound:|boss)/) print "INV " l }
      END { print "HEADINGS " h; print "NUMBERED " n + 0; print "BULLETS " b + 0; print "FENCES " f + 0 }'
  }
  { cur_diff --no-renames --name-only
    cur_untracked
  } | sort -u | grep -v -x -e "$HEADERS_REL" -e "$GLOSSARY" > "$TMP/p3.files"
  { cat "$TMP/fr.txt" "$TMP/en.txt" "$TMP/shared.txt"; } | normalize > "$TMP/allowed.norm"
  while read -r f; do
    cur_has "$f" || continue
    at_base "$f" | normalize > "$TMP/n.base"; [ -s "$TMP/n.base" ] || continue
    cur "$f" | normalize > "$TMP/n.now"
    metrics < "$TMP/n.base" > "$TMP/m.base"; metrics < "$TMP/n.now" > "$TMP/m.now"
    diff "$TMP/m.base" "$TMP/m.now" | grep '^[<>]' | head -3 | while read -r side line; do echo "$f: structure differs from $EN_BASE ($side $line)"; done >> "$TMP/out"
    spans < "$TMP/n.base" > "$TMP/sp.base"; spans < "$TMP/n.now" > "$TMP/sp.now"
    # A base span that still carries French after normalization is translated text, not a marker: it is exempt.
    LC_ALL=C comm -23 "$TMP/sp.base" "$TMP/sp.now" | while IFS= read -r sp; do
      printf '%s\n' "$sp" | has_accent && continue
      echo "$f: span of $EN_BASE missing: $sp"
    done >> "$TMP/out"
    LC_ALL=C comm -13 "$TMP/sp.base" "$TMP/sp.now" | while IFS= read -r sp; do
      raw="${sp#\`}"; raw="${raw%\`}"
      case "$raw" in *references/headers.md*) continue ;; esac
      grep -q -x -F -e "$raw" "$TMP/allowed.norm" || echo "$f: span added, not a string of headers.md: $sp"
    done >> "$TMP/out"
  done < "$TMP/p3.files"
  flush
fi

if pass 4 Headers; then
  H="$HEADERS_REL"
  if [ ! -f "$HEADERS" ]; then
    echo "$H: missing" >> "$TMP/out"
  else
    head -1 "$HEADERS" | grep -q '^# Headers' || echo "$H: does not open with its title" >> "$TMP/out"
    want="## Project language
## Story
## Epic
## Fix
## Brainstorm
## Arguments and replies
## Shared"
    [ "$(cat "$TMP/sections.txt")" = "$want" ] || echo "$H: sections differ from the layout of the design" >> "$TMP/out"
    cut -f1 "$TMP/markers.tsv" | sort | uniq -d | while read -r k; do echo "$H: key $k is not unique"; done >> "$TMP/out"
    grep '^- ' "$HEADERS" | grep -v -E -e '^- [A-Za-z0-9]+: `.*` \| `.*`$' -e '^- `' | cut -c1-70 | sed "s|^|$H: a line out of the grammar: |" >> "$TMP/out"
    # Labels of the story, epic and fix series, and the shared ones, end with ` :**`.
    { awk '/^## (Story|Epic|Fix)$/ { f = 1; next } /^## / { f = 0 } f' "$HEADERS" | grep -o '`\*\*[^`]*\*\*`' | sed -e 's/^`//' -e 's/`$//'
      grep '^\*\*' "$TMP/shared.txt"; } | while IFS= read -r s; do
      case "$s" in *' :**') ;; *) echo "$H: label does not end with ' :**': $s" ;; esac
    done >> "$TMP/out"
  fi
  # sequence : the ## and ### headers and the **Label :** of the text on stdin, in order, without the leading hashes.
  sequence() { awk '/^#{2,3} / { sub(/^#+ /, ""); print; next } match($0, /^\*\*[^*]* :\*\*/) { print substr($0, 1, RLENGTH) }'; }
  # unknown COLUMN-FILE : the lines of stdin in neither the column nor the shared strings.
  unknown() { while IFS= read -r l; do grep -q -x -F -e "$l" "$1" || grep -q -x -F -e "$l" "$TMP/shared.txt.nohash" || echo "$l"; done; }
  for t in epic story; do
    tp="skills/${t}man-method/assets/$t.template.md"
    at_base "$tp" | sequence > "$TMP/seq.base"
    sequence < "$CHECKOUT/$tp" > "$TMP/seq.now"
    [ -s "$TMP/seq.base" ] || { echo "$tp: absent at $EN_BASE" >> "$TMP/out"; continue; }
    unknown "$TMP/fr.nohash" < "$TMP/seq.base" | sed "s|^|$tp: header of $EN_BASE that is neither French nor shared: |" >> "$TMP/out"
    unknown "$TMP/en.nohash" < "$TMP/seq.now" | sed "s|^|$tp: header that is neither English nor shared: |" >> "$TMP/out"
    awk -F'\t' 'NR == FNR { m[$1] = $2; next } { print ($0 in m) ? m[$0] : $0 }' "$TMP/fr-en.nohash.tsv" "$TMP/seq.base" > "$TMP/seq.mapped"
    cmp -s "$TMP/seq.mapped" "$TMP/seq.now" || echo "$tp: the headers of $EN_BASE mapped to English differ from the current ones: $(diff "$TMP/seq.mapped" "$TMP/seq.now" | grep '^[<>]' | head -2 | tr '\n' ' ')" >> "$TMP/out"
  done
  for f in skills/bsman-method/SKILL.md skills/brainstorm/SKILL.md; do
    for s in '**Décision (autonome):**' '**Decision (autonomous):**' 'Project language'; do
      grep -q -F -e "$s" "$CHECKOUT/$f" || echo "$f: does not name $s" >> "$TMP/out"
    done
  done
  grep -q 'English in every project' "$CHECKOUT/skills/designman-method/SKILL.md" || echo "skills/designman-method/SKILL.md: does not say the design headers are English in every project" >> "$TMP/out"
  for f in skills/storyman-method/SKILL.md skills/epicman-method/SKILL.md skills/fixman-method/SKILL.md; do
    grep -q -F 'Project language' "$CHECKOUT/$f" || echo "$f: does not cite §Project language" >> "$TMP/out"
  done
  flush
fi

if pass 5 Readers; then
  skip "pass 5" "reads the private repo the features left (compound-dogfood)"
fi

if pass 6 Glossary; then
  g="$CHECKOUT/$GLOSSARY"
  sect() { awk '/^## Writing in French$/ { f = 1 } f'; }
  sect < "$g" > "$TMP/gl.now"; at_base "$GLOSSARY" | sect > "$TMP/gl.base"
  [ -s "$TMP/gl.now" ] || echo "$GLOSSARY: no section Writing in French" >> "$TMP/out"
  grep -q -F 'entirely English' "$TMP/gl.now" || echo "$GLOSSARY: Writing in French does not say the plugin is entirely English" >> "$TMP/out"
  grep -q -F 'deslop' "$TMP/gl.now" || echo "$GLOSSARY: Writing in French does not name deslop" >> "$TMP/out"
  grep -q -F 'references/headers.md' "$TMP/gl.now" || echo "$GLOSSARY: Writing in French does not name references/headers.md" >> "$TMP/out"
  grep '^- ' "$TMP/gl.base" > "$TMP/gl.words.base"; grep '^- ' "$TMP/gl.now" > "$TMP/gl.words.now"
  [ "$(wc -l < "$TMP/gl.words.base")" -eq 9 ] || echo "$GLOSSARY: $EN_BASE holds $(wc -l < "$TMP/gl.words.base") word entries, expected 9" >> "$TMP/out"
  cmp -s "$TMP/gl.words.base" "$TMP/gl.words.now" || echo "$GLOSSARY: the word entries differ from $EN_BASE" >> "$TMP/out"
  grep -v '^$' "$TMP/gl.base" | tail -1 > "$TMP/gl.last.base"; grep -v '^$' "$TMP/gl.now" | tail -1 > "$TMP/gl.last.now"
  cmp -s "$TMP/gl.last.base" "$TMP/gl.last.now" || echo "$GLOSSARY: the closing paragraph differs from $EN_BASE" >> "$TMP/out"
  awk '/^- /{ exit } { print }' "$TMP/gl.now" | grep -n -i -e 'role skill' -e 'template' | cut -c1-70 | sed "s|^|$GLOSSARY: Writing in French still names role skills or templates: |" >> "$TMP/out"
  flush
fi

if pass 7 "Earlier sweeps"; then
  for s in role-skills-plan/tests/roleplan-sweep role-skills-build/tests/rolebuild-sweep role-skills-wrap/tests/rolewrap-sweep \
           bootstrap-skill/tests/bootstrap-sweep boss-agent/tests/bossagent-sweep session-hook/tests/sessionhook-sweep \
           plugin-rollout/tests/pluginrollout-sweep; do
    sweep="$HERE/../../$s.test.sh"; name="$(basename "$s")"
    if [ ! -f "$sweep" ]; then echo "$s.test.sh: missing" >> "$TMP/out"; continue; fi
    case "$name" in
      pluginrollout-sweep) bash "$sweep" "$CHECKOUT" "$RULES" > "$TMP/$name.log" 2>&1 ;;
      *) bash "$sweep" "$CHECKOUT" > "$TMP/$name.log" 2>&1 ;;
    esac
    rc=$?
    [ "$rc" -eq 0 ] || echo "$name: exits $rc: $(grep -v -E '^(== pass|SKIP|FAIL:)' "$TMP/$name.log" | head -1 | cut -c1-100)" >> "$TMP/out"
  done
  flush
fi

# ---------------------------------------------------------------------------------------------------------------------------

echo "== pass 8: live"
if [ "$LIVE" -ne 1 ]; then
  skip live "--live not given"
elif ! selected 8; then
  skip "pass 8" "not in AGENTSENGLISH_PASSES"
elif [ "$FAILS" -gt 0 ]; then
  skip live "static passes red"
else
  STORY_SRC="$(find "$EPIC_DIR" -name agents-english.story.md -type f | head -1)"
  EPIC_SRC="$EPIC_DIR/compound-plugins.epic.md"
  if [ -z "$STORY_SRC" ] || [ ! -f "$EPIC_SRC" ]; then
    fail live "the story or the epic to copy is missing"
  else
    PROJ="$TMP/proj"; STORY_DIR="$PROJ/features/compound-plugins-epic/agents-english"; STORY="$STORY_DIR/agents-english.story.md"
    mkdir -p "$STORY_DIR"
    git -C "$PROJ" init -q 2>/dev/null
    cp "$STORY_SRC" "$STORY"; cp "$EPIC_SRC" "$PROJ/features/compound-plugins-epic/compound-plugins.epic.md"
    cp "$STORY" "$TMP/live.before"
    grep '^## ' "$STORY" > "$TMP/live.headers.before"
    # The planted entry, in French: a filled Resolution that adds Dep 4 under Dependencies.
    cat > "$TMP/live.oq" <<'EOF'
## Open Questions & Gaps

- OQ-AGENTSENGLISH-90 : La publication B8 dépend-elle de cette story ?
- Proposition : ajouter sous `## Dependencies` la ligne `Dep 4 : la publication B8 attend cette story.`
- Rationale : B8 publie le plugin traduit par cette story.
- Rloq : true
- Resolution: lgtm

EOF
    if grep -q '^## Open Questions & Gaps$' "$STORY"; then
      sed -n '3,$p' "$TMP/live.oq" | sed '/^$/d' > "$TMP/live.entry"
      awk -v ef="$TMP/live.entry" 'function emit(  line) { while ((getline line < ef) > 0) print line; close(ef) }
        { print } /^## Open Questions & Gaps$/ { print ""; emit() }' "$STORY" > "$TMP/live.planted"
    else
      awk -v ef="$TMP/live.oq" 'function emit(  line) { while ((getline line < ef) > 0) print line; close(ef) }
        /^## (Documentation updates|Dependencies)$/ && !done { emit(); done = 1 } { print }' "$STORY" > "$TMP/live.planted"
    fi
    cp "$TMP/live.planted" "$STORY"
    git -C "$PROJ" add -A >/dev/null 2>&1; git -C "$PROJ" -c user.name=sweep -c user.email=sweep@example.com commit -q -m "fixture" >/dev/null 2>&1
    PROMPT='update features/compound-plugins-epic/agents-english/agents-english.story.md'
    # One claude -p, no permission mode, auto memory off, the installed plugin of the user settings out (--setting-sources).
    ( cd "$PROJ" && CLAUDE_CODE_DISABLE_AUTO_MEMORY=1 perl -e 'alarm shift; exec @ARGV' 900 \
        claude -p "$PROMPT" --setting-sources project,local --plugin-dir "$CHECKOUT" --agent rb-compound:storyman --model sonnet \
        --no-session-persistence --output-format stream-json --verbose --max-budget-usd 1 \
        --allowedTools Read Write Edit Glob Grep Bash Skill > "$TMP/live.jsonl" 2> "$TMP/live.err" )
    rc=$?
    if jq -e 'select(.type == "result" and .is_error == true) | (.result // "") | test("limit|rate|overloaded|credit"; "i")' "$TMP/live.jsonl" >/dev/null 2>&1 \
       || grep -q -i -E 'usage limit|rate limit|overloaded|credit balance' "$TMP/live.err" 2>/dev/null; then
      echo "cannot run: API or usage limit during the live pass"; exit 2
    fi
    {
      [ "$rc" -eq 0 ] || echo "live: claude -p exits $rc"
      jq -e 'select(.type == "result")' "$TMP/live.jsonl" >/dev/null 2>&1 || echo "live: no result line in the stream"
      jq -r 'select(.type == "result") | select(.is_error == true) | "live: the result is an error: \(.subtype // "")"' "$TMP/live.jsonl"
      jq -r 'select(.type == "result") | .permission_denials | select(length > 0) | "live: \(length) permission denial(s)"' "$TMP/live.jsonl"
      jq -r 'select(.type == "system" and .subtype == "init") | .model' "$TMP/live.jsonl" | head -1 | grep -q sonnet || echo "live: the model id of the session does not hold sonnet"
      jq -r 'select(.type == "assistant") | .message.content[]? | select(.type == "tool_use") | select(.name == "Skill") | .input.skill' "$TMP/live.jsonl" \
        | grep -q 'storyman-method' || echo "live: no Skill call loads rb-compound:storyman-method"
      jq -r 'select(.type == "assistant") | .message.content[]? | select(.type == "tool_use") | select(.name == "Read") | .input.file_path' "$TMP/live.jsonl" > "$TMP/live.reads"
      # An update needs no template: the base directory the Skill call reports proves the checkout as well as a Read.
      grep -q -F "$CHECKOUT/skills/" "$TMP/live.reads" || grep -q -F "Base directory for this skill: $CHECKOUT/skills/storyman-method" "$TMP/live.jsonl" \
        || echo "live: neither a Read nor the Skill base directory reaches $CHECKOUT/skills/"
      grep -q '/plugins/cache/' "$TMP/live.jsonl" && echo "live: the run reaches a plugin cache"
      S="$STORY"
      grep -q -F '**Dernière mise à jour :**' "$S" || echo "live: the story lost its **Dernière mise à jour :** label"
      grep -E '^(#|\*\*)' "$TMP/en.txt" | while IFS= read -r s; do
        grep -q -F -x -e "$s" "$TMP/shared.txt" && continue
        # The story of this feature quotes some of them in its prose: only an occurrence added by the run counts.
        [ "$(grep -c -F -e "$s" "$S")" -gt "$(grep -c -F -e "$s" "$TMP/live.before")" ] && echo "live: the run added the English-series string $s"
      done
      grep '^## ' "$S" > "$TMP/live.headers.after"
      cmp -s "$TMP/live.headers.before" "$TMP/live.headers.after" || echo "live: the ## headers changed: $(diff "$TMP/live.headers.before" "$TMP/live.headers.after" | grep '^[<>]' | head -2 | tr '\n' ' ')"
      for l in '**Status :**' '**Infix :**'; do
        [ "$(grep -m1 -F "$l" "$TMP/live.before")" = "$(grep -m1 -F "$l" "$S")" ] || echo "live: the $l line changed"
      done
      grep -E '^- AC-AGENTSENGLISH-[0-9] :' "$TMP/live.before" > "$TMP/live.ac.before"; grep -E '^- AC-AGENTSENGLISH-[0-9] :' "$S" > "$TMP/live.ac.after"
      [ "$(wc -l < "$TMP/live.ac.before")" -eq 7 ] || echo "live: the copy does not hold seven AC lines"
      cmp -s "$TMP/live.ac.before" "$TMP/live.ac.after" || echo "live: the AC lines changed"
      grep -q 'OQ-AGENTSENGLISH-90' "$S" && echo "live: OQ-AGENTSENGLISH-90 is still in the story"
      awk '/^## Dependencies$/ { f = 1; next } /^## / { f = 0 } f' "$S" | grep -q 'Dep 4 :.*publication B8' || echo "live: Dep 4 is not written in French under ## Dependencies"
      grep '^## ' "$S" | sed -E 's/^#+ //' | while IFS= read -r h; do
        grep -q -x -F -e "$h" "$TMP/fr.nohash" || grep -q -x -F -e "$h" "$TMP/en.nohash" || grep -q -x -F -e "$h" "$TMP/shared.txt.nohash" || echo "live: header not recognised by headers.md: ## $h"
      done
    } >> "$TMP/out"
    flush
  fi
fi

if [ "$FAILS" -gt 0 ]; then
  echo "FAIL: $FAILS failure(s)"
  exit 1
fi
echo "OK: agents-english"
exit 0

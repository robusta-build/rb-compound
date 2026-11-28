#!/usr/bin/env bash
# Acceptance sweep of boss-agent: the B4 sweeps, then eleven passes on boss, boss-method, commit and the files that name them.
# Design: features/compound-plugins-epic/boss-agent/boss-agent.design.md §Boundaries
# Requirements: R-BOSSAGENT-81, R-BOSSAGENT-82, R-BOSSAGENT-83, R-BOSSAGENT-84
# Design: features/compound-plugins-epic/agents-english/agents-english.design.md §Boundaries (B4–B6 sweeps), R-AGENTSENGLISH-81
# Design: features/compound-plugins-epic/plugin-rollout/plugin-rollout.design.md §Boundaries
# Requirements: R-PLUGINROLLOUT-61, R-PLUGINROLLOUT-62, R-PLUGINROLLOUT-63
# Usage: bossagent-sweep.test.sh <path-to-rb-compound-checkout>
# Exit 0 when every pass is clean, 1 on a failure, 2 when it cannot run; one `<path>: <failure>` per failure.
# BOSSAGENT_PASSES ("2 5") runs only the passes it lists. Writes nothing in either repo.

[ $# -eq 1 ] || { echo "usage: $0 <path-to-rb-compound-checkout>"; exit 2; }
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT="$(git -C "$HERE" rev-parse --show-toplevel 2>/dev/null)" || { echo "cannot run: the sweep is not in a git repository"; exit 2; }
CHECKOUT="$(cd "$1" 2>/dev/null && pwd)" || { echo "cannot run: $1 is not a directory"; exit 2; }
git -C "$CHECKOUT" rev-parse --git-dir >/dev/null 2>&1 || { echo "cannot run: $CHECKOUT is not a git repository"; exit 2; }
for tool in jq claude npm; do
  command -v "$tool" >/dev/null 2>&1 || { echo "cannot run: $tool missing"; exit 2; }
done

TMP="$(mktemp -d)" || exit 2
trap 'rm -rf "$TMP"' EXIT
FAILS=0
EPIC_DIR="$HERE/../.."
AGENT=agents/boss.md
BM=skills/boss-method
BM_SKILL="$BM/SKILL.md"
COMMIT=skills/commit/SKILL.md
ROUTINE=skills/compound-routine/SKILL.md
TREE="$AGENT $BM_SKILL $BM/references/prepare.md $BM/references/roadmap.md $COMMIT"
HANDOVER='claude --agent rb-compound:boss "boss <target>"'
PROPOSAL='It is proposed as the request alone, `boss atw <target>`, plus `on <branch>` when the branch changes; never a command line.'
LAUNCH='`boss prepare <target>` launch `rb-compound:boss` in the background'
FIRST_LEVEL='First-level agents: `rb-compound:boss`, `rb-compound:epicman`, `rb-compound:storyman`, `rb-compound:bsman`, `rb-compound:designman`, `rb-compound:tddman`, `rb-compound:docman`.'
PREFIX_RULE='Named with or without the `rb-compound:` prefix, each launches its agent with the request as typed; text for the user drops the prefix. Any Compound agent runs under its `rb-compound:` type, never `general-purpose` nor inline.'
PMF_SENTENCE='It commits on the current branch and pushes it, never forced, switching and merging nothing.'

fail() { echo "$1: $2"; FAILS=$((FAILS + 1)); }
skip() { echo "SKIP $1: $2"; }
# flush : prints the failures gathered in $TMP/out and counts them.
flush() { [ -s "$TMP/out" ] && { cat "$TMP/out"; FAILS=$((FAILS + $(wc -l < "$TMP/out"))); }; : > "$TMP/out"; }
# selected N : true when pass N is to run, per BOSSAGENT_PASSES.
selected() { [ -z "${BOSSAGENT_PASSES:-}" ] && return 0; case " $BOSSAGENT_PASSES " in *" $1 "*) return 0 ;; esac; return 1; }
# pass N TITLE : prints the pass banner, false when the pass is not selected.
pass() { echo "== pass $1: $2"; selected "$1" || { skip "pass $1" "not in BOSSAGENT_PASSES"; return 1; }; }
# have FILE : true when the checkout holds FILE.
have() { [ -f "$CHECKOUT/$1" ]; }
# lacks FILE NEEDLE : one failure line when FILE does not hold NEEDLE.
lacks() { grep -qF -- "$2" "$CHECKOUT/$1" || echo "$1: does not hold $2"; }
# holds FILE LABEL GREP-ARGS… : one failure line per line of FILE matching the grep arguments.
holds() {
  local f="$1" label="$2"; shift 2
  grep -n "$@" "$CHECKOUT/$f" | cut -c1-100 | while read -r hit; do echo "$f: line ${hit%%:*} holds $label: ${hit#*:}"; done
}
# spans FILE : each backticked span of a file, then each line of its fenced blocks, one per line.
spans() {
  awk -F'`' '/^[[:space:]]*```/ { next } { for (i = 2; i <= NF; i += 2) if ($i != "") print $i }' "$1"
  awk '/^[[:space:]]*```/ { f = !f; next } f { sub(/^[[:space:]]+/, ""); print }' "$1"
}
# section FILE HEADING : the lines of a markdown section, its heading up to the next `## ` heading.
section() { awk -v h="$2" '$0 == h { f = 1; print; next } f && /^## / { exit } f' "$1"; }
# boss_files : the files of agent boss and its skills present in the checkout.
boss_files() { grep -E "^($AGENT|$BM/.+|skills/commit/.+)\$" "$TMP/files"; }

git -C "$CHECKOUT" ls-files --cached --others --exclude-standard | sort -u > "$TMP/files"

: > "$TMP/out"

if pass 1 "B4 sweeps"; then
  while read -r name script vars; do
    p="$EPIC_DIR/$script"
    [ -f "$p" ] || { fail "$script" "missing"; continue; }
    if [ -n "$vars" ]; then env "${vars//_/ }" bash "$p" "$CHECKOUT"; else bash "$p" "$CHECKOUT"; fi > "$TMP/$name.log" 2>&1
    rc=$?
    if [ "$rc" -ne 0 ]; then
      grep -v -e '^== pass' -e '^SKIP ' -e '^FAIL: ' -e '^hash: ' "$TMP/$name.log" | sed "s/^/  $name: /"
      fail "$name.test.sh" "exit $rc"
    fi
  done <<EOF
roleplan-sweep role-skills-plan/tests/roleplan-sweep.test.sh
rolebuild-sweep role-skills-build/tests/rolebuild-sweep.test.sh ROLEBUILD_PASSES=2_3_4_5_6_7
rolewrap-sweep role-skills-wrap/tests/rolewrap-sweep.test.sh ROLEWRAP_PASSES=2_3_4_5_6
bootstrap-sweep bootstrap-skill/tests/bootstrap-sweep.test.sh
EOF
fi

if pass 2 tree; then
  {
    for f in $TREE; do grep -qFx "$f" "$TMP/files" || echo "$f: missing"; done
    grep -E "^($BM|skills/commit)/" "$TMP/files" | while read -r f; do
      case " $TREE " in *" $f "*) ;; *) echo "$f: not in the tree of the design" ;; esac
    done
    git -C "$CHECKOUT" ls-files | grep -E '(^|/)settings\.json$' | while read -r f; do
      jq -e 'type == "object" and has("agent")' "$CHECKOUT/$f" >/dev/null 2>&1 && echo "$f: carries a top-level agent key"
    done
  } >> "$TMP/out"
  flush
fi

if pass 3 "agent header"; then
  skip "pass 3" "reads the private repo the features left (compound-dogfood)"
fi

if pass 4 "skill headers"; then
  skip "pass 4" "reads the private repo the features left (compound-dogfood)"
fi

if pass 5 "forbidden strings"; then
  boss_files | while read -r f; do
    grep -n -i -F -e '~/' -e '$HOME' -e '/Users/' -e '/home/' -e rooftop -e acme -e Nicolas "$CHECKOUT/$f" | cut -c1-100 \
      | while read -r hit; do echo "$f: line ${hit%%:*} names a forbidden string: ${hit#*:}"; done
  done >> "$TMP/out"
  flush
fi

if pass 6 names; then
  NAMES="$( { ls -1 "$CHECKOUT/skills" 2>/dev/null; ls -1 "$CHECKOUT/agents" 2>/dev/null | sed 's/\.md$//'; } | sort -u | tr '\n' '|' | sed 's/|$//; s/\./\\./g')"
  {
    boss_files | grep '\.md$' | while read -r f; do
      spans "$CHECKOUT/$f" | grep -E "^($NAMES)([^A-Za-z0-9_-]|$)" | grep -v -e '^boss ' -e '^boss$' | cut -c1-80 \
        | while read -r hit; do echo "$f: Compound name without rb-compound: prefix: $hit"; done
    done
    grep -v -e '^bulker/test/' -e '^features/' "$TMP/files" | while read -r f; do
      [ -f "$CHECKOUT/$f" ] || continue
      grep -n -E '(^|[^:A-Za-z0-9_-])/commit([^A-Za-z0-9_-]|$)' "$CHECKOUT/$f" | cut -c1-100 | while read -r hit; do echo "$f: line ${hit%%:*} names a bare /commit: ${hit#*:}"; done
      grep -n -F -e 'the `commit` skill' -e 'skill `commit`' "$CHECKOUT/$f" | cut -c1-100 | while read -r hit; do echo "$f: line ${hit%%:*} names the commit skill without rb-compound: ${hit#*:}"; done
    done
  } >> "$TMP/out"
  flush
fi

if pass 7 copy; then
  skip "pass 7" "reads the private repo the features left (compound-dogfood)"
fi

if pass 8 cuts; then
  {
    grep -E "^$BM/" "$TMP/files" | while read -r f; do
      have "$f" || continue
      # The reference references/roadmap.md is named by its path; any other roadmap.md is the cut reading.
      sed 's|references/roadmap\.md||g' "$CHECKOUT/$f" | grep -n -F -e rooftop-roadmap -e roadmap.md -e 'Schema:' -e 'Roadmap:' -e 'Stop` hook' | cut -c1-100 \
        | while read -r hit; do echo "$f: line ${hit%%:*} holds a cut string: ${hit#*:}"; done
      grep -n -F -- '--force' "$CHECKOUT/$f" | grep -v never | cut -c1-100 | while read -r hit; do echo "$f: line ${hit%%:*} holds --force without never: ${hit#*:}"; done
    done
    if have "$BM_SKILL"; then
      section "$CHECKOUT/$BM_SKILL" '## pmf' > "$TMP/pmf"
      [ -s "$TMP/pmf" ] || echo "$BM_SKILL: no ## pmf section"
      grep -n -F -e 'git merge' -e 'git switch' -e 'git checkout' -e '--ff-only' -e '-c develop' -e 'Not merged:' -e 'expected develop' "$TMP/pmf" \
        | cut -c1-100 | while read -r hit; do echo "$BM_SKILL: ## pmf line ${hit%%:*} switches or merges: ${hit#*:}"; done
      for n in 'pmf on' 'pmf off' 'lgtm (boss atw)' '**Depends on :**' 'boss refused: pmf needs a current branch.' 'Not pushed:' 'pmf: no epic left.' \
        'pmf: no story, no design; this bullet and the epic'"'"'s Boundaries are the spec. Do not ask questions.'; do
        lacks "$BM_SKILL" "$n"
      done
    fi
    R="$BM/references/roadmap.md"
    if have "$R"; then
      for n in 'left as is' '`invalid id`' '`duplicate id`' '`unknown kind <kind>`' '`no path`' '`unknown key <key>`'; do lacks "$R" "$n"; done
    fi
    have "$COMMIT" && holds "$COMMIT" 'storyman done' -F 'storyman done'
  } >> "$TMP/out"
  flush
fi

if pass 9 "named to the user"; then
  skip "pass 9" "reads the private repo the features left (compound-dogfood)"
fi

if pass 10 "hand-over and pmf"; then
  {
    if have "$ROUTINE"; then
      if grep -qF -- "$HANDOVER" "$CHECKOUT/$ROUTINE"; then echo "$ROUTINE: still proposes the command line '$HANDOVER'"; fi
      grep -qF -- "$PROPOSAL" "$CHECKOUT/$ROUTINE" || echo "$ROUTINE: §boss does not propose the request alone"
      grep -qF -- "$LAUNCH" "$CHECKOUT/$ROUTINE" || echo "$ROUTINE: §boss does not launch rb-compound:boss"
      section "$CHECKOUT/$ROUTINE" '## Agents' > "$TMP/routine-agents"
      grep -qF -- "$FIRST_LEVEL" "$TMP/routine-agents" || echo "$ROUTINE: ## Agents does not list the seven first-level agents"
      grep -qF -- "$PREFIX_RULE" "$TMP/routine-agents" || echo "$ROUTINE: ## Agents lacks the prefix and general-purpose rule"
      grep -n -F 'runs in its own session:' "$CHECKOUT/$ROUTINE" | cut -c1-100 | while read -r hit; do echo "$ROUTINE: still prints the old hand-over line: ${hit#*:}"; done
      awk '/^```/ { f = !f; next } f' "$CHECKOUT/$ROUTINE" | grep -n pmf | while read -r hit; do echo "$ROUTINE: a fenced line carries pmf: ${hit#*:}"; done
      section "$CHECKOUT/$ROUTINE" '## pmf' > "$TMP/routine-pmf"
      grep -qF -- "$PMF_SENTENCE" "$TMP/routine-pmf" || echo "$ROUTINE: ## pmf lacks the sentence of R-BOSSAGENT-47"
      grep -n -F -e develop -e 'merge into' -e 'merged into' "$TMP/routine-pmf" | cut -c1-100 \
        | while read -r hit; do echo "$ROUTINE: ## pmf line ${hit%%:*} still prefers develop or a merge: ${hit#*:}"; done
    else
      echo "$ROUTINE: missing"
    fi
  } >> "$TMP/out"
  flush
fi

if pass 11 untouched; then
  skip "pass 11" "reads the private repo the features left (compound-dogfood)"
fi

if pass 12 listing; then
  mkdir -p "$TMP/config"
  {
    CLAUDE_CONFIG_DIR="$TMP/config" claude plugin marketplace add "$CHECKOUT" > "$TMP/add" 2>&1 || echo "$CHECKOUT: claude plugin marketplace add exits $?"
    CLAUDE_CONFIG_DIR="$TMP/config" claude plugin install rb-compound@robusta-build > "$TMP/install" 2>&1 || echo "rb-compound@robusta-build: claude plugin install exits $?"
    CLAUDE_CONFIG_DIR="$TMP/config" claude plugin details rb-compound > "$TMP/details" 2>&1
    skills=" $(sed -n 's/^[[:space:]]*Skills ([0-9]*)[[:space:]]*//p' "$TMP/details" | tr -d ' ' | tr ',' ' ') "
    agents=" $(sed -n 's/^[[:space:]]*Agents ([0-9]*)[[:space:]]*//p' "$TMP/details" | tr -d ' ' | tr ',' ' ') "
    case "$agents" in *" boss "*) ;; *) echo "rb-compound: details does not list the agent boss" ;; esac
    for s in boss-method commit; do
      case "$skills" in *" $s "*) ;; *) echo "rb-compound: details does not list the skill $s" ;; esac
    done
  } >> "$TMP/out"
  flush
fi

if [ "$FAILS" -gt 0 ]; then
  echo "FAIL: $FAILS failure(s)"
  exit 1
fi
echo "OK: rb-compound matches boss-agent"
exit 0

#!/usr/bin/env bash
# Acceptance sweep of bootstrap-skill: ten static passes on a checkout of rb-compound and this repo, five live passes in claude -p runs.
# Design: features/compound-plugins-epic/bootstrap-skill/bootstrap-skill.design.md §Boundaries
# Requirements: R-BOOTSTRAP-101, R-BOOTSTRAP-102, R-BOOTSTRAP-103, R-BOOTSTRAP-104
# Design: features/compound-plugins-epic/agents-english/agents-english.design.md §Boundaries (B4–B6 sweeps), R-AGENTSENGLISH-81
# Design: features/compound-plugins-epic/session-hook/session-hook.design.md §Boundaries
# Requirements: R-SESSIONHOOK-82
# Design: features/compound-plugins-epic/plugin-rollout/plugin-rollout.design.md §Boundaries
# Requirements: R-PLUGINROLLOUT-61, R-PLUGINROLLOUT-62, R-PLUGINROLLOUT-63
# Usage: bootstrap-sweep.test.sh <path-to-rb-compound-checkout> [--live]
# Exit 0 when every pass is clean, 1 on a failure, 2 when it cannot run; one `<path>: <failure>` per failure.
# BOOTSTRAP_REPEAT (default 5) repeats the requests of passes 12 and 13; BOOTSTRAP_PASSES ("13 15") runs only the passes it lists.
# BOOTSTRAP_KEEP=1 keeps the temp dir, runs and fixtures included, and prints its path.

usage() { echo "usage: $0 <path-to-rb-compound-checkout> [--live]"; exit 2; }
[ $# -eq 1 ] || [ $# -eq 2 ] || usage
LIVE=0
if [ $# -eq 2 ]; then [ "$2" = --live ] && LIVE=1 || usage; fi
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT="$(git -C "$HERE" rev-parse --show-toplevel 2>/dev/null)" || { echo "cannot run: the sweep is not in a git repository"; exit 2; }
CHECKOUT="$(cd "$1" 2>/dev/null && pwd)" || { echo "cannot run: $1 is not a directory"; exit 2; }
git -C "$CHECKOUT" rev-parse --git-dir >/dev/null 2>&1 || { echo "cannot run: $CHECKOUT is not a git repository"; exit 2; }
for tool in jq claude; do
  command -v "$tool" >/dev/null 2>&1 || { echo "cannot run: $tool missing"; exit 2; }
done

TMP="$(mktemp -d)" || exit 2
if [ -n "${BOOTSTRAP_KEEP:-}" ]; then trap 'echo "kept: $TMP"' EXIT; else trap 'rm -rf "$TMP"' EXIT; fi
FAILS=0
REPEAT="${BOOTSTRAP_REPEAT:-5}"
AGENTS="archiman boss bsman bulkman codeman designman docman doneman epicman fixman storyman tddman wkman"
AGENT_ALT="$(echo $AGENTS | tr ' ' '|')"
HEADER_KEYS="|name|description|license|compatibility|metadata|allowed-tools|"
SK=skills/compound-routine
SKILL="$SK/SKILL.md"
GLOSSARY="$SK/references/ubiquitous-language.md"
PROGRESS="$SK/references/progress.md"
START=commands/start.md
NEW_FILES="$SKILL $GLOSSARY $PROGRESS $START"
DESIGN="$HERE/../bootstrap-skill.design.md"
STORY_REL="features/compound-plugins-epic/bootstrap-skill/bootstrap-skill.story.md"
CR="$(printf '\r')"

fail() { echo "$1: $2"; FAILS=$((FAILS + 1)); }
skip() { echo "SKIP $1: $2"; }
# flush : prints the failures gathered in $TMP/out and counts them.
flush() { [ -s "$TMP/out" ] && { cat "$TMP/out"; FAILS=$((FAILS + $(wc -l < "$TMP/out"))); }; : > "$TMP/out"; }
# selected N : true when pass N is to run, per BOOTSTRAP_PASSES.
selected() { [ -z "${BOOTSTRAP_PASSES:-}" ] && return 0; case " $BOOTSTRAP_PASSES " in *" $1 "*) return 0 ;; esac; return 1; }
# pass N TITLE : prints the pass banner, false when the pass is not selected.
pass() { echo "== pass $1: $2"; selected "$1" || { skip "pass $1" "not in BOOTSTRAP_PASSES"; return 1; }; }
# front_matter FILE : the YAML front matter of a file, empty when it has none.
front_matter() { awk 'NR == 1 && /^---/ { f = 1; next } f && /^---/ { exit } f' "$1"; }
# body FILE : the lines after the front matter.
body() { awk 'NR == 1 && /^---/ { f = 1; next } f == 1 && /^---/ { f = 2; next } f != 1' "$1"; }
# top_keys TEXT : the top-level keys of a front matter.
top_keys() { printf '%s\n' "$1" | grep -oE '^[^[:space:]#][^:]*:' | tr -d ':'; }
# description_of TEXT : the description of a front matter, a folded block joined by spaces.
description_of() {
  printf '%s\n' "$1" | awk '
    /^description:/ { sub(/^description:[[:space:]]*/, ""); if ($0 !~ /^[>|][-+]?$/) { gsub(/^["\047]|["\047]$/, ""); print; exit } d = 1; next }
    d && /^[[:space:]]/ { sub(/^[[:space:]]+/, ""); print; next }
    d { exit }' | tr '\n' ' ' | sed 's/ $//'
}
# have FILE : true when the checkout holds FILE.
have() { [ -f "$CHECKOUT/$1" ]; }

git -C "$CHECKOUT" ls-files --cached --others --exclude-standard | sort -u > "$TMP/files"

: > "$TMP/out"

if pass 1 layout; then
  for f in $NEW_FILES; do
    p="$CHECKOUT/$f"
    if [ -L "$p" ]; then echo "$f: symlink"; continue; fi
    [ -f "$p" ] || { echo "$f: missing"; continue; }
    mode="$(git -C "$CHECKOUT" ls-files -s -- "$f" | awk '{ print $1 }')"
    [ -z "$mode" ] || [ "$mode" = 100644 ] || echo "$f: mode $mode in the index, expected 100644"
    [ -x "$p" ] && echo "$f: executable bit set"
    LC_ALL=C grep -q "$CR" "$p" && echo "$f: CR byte"
  done >> "$TMP/out"
  flush
fi

if pass 2 headers; then
  {
  if have "$SKILL"; then
    fm="$(front_matter "$CHECKOUT/$SKILL")"
    [ -n "$fm" ] || echo "$SKILL: no front matter"
    top_keys "$fm" | while read -r key; do
      case "$HEADER_KEYS" in *"|$key|"*) ;; *) echo "$SKILL: field $key is not a standard field" ;; esac
    done
    name="$(printf '%s\n' "$fm" | sed -n 's/^name:[[:space:]]*//p' | head -1 | tr -d "\"'")"
    [ "$name" = compound-routine ] || echo "$SKILL: name is '$name', expected 'compound-routine'"
    printf '%s\n' "$fm" | grep -q 'disable-model-invocation' && echo "$SKILL: carries disable-model-invocation"
    len="$(description_of "$fm" | tr -d '\n' | wc -m | tr -d ' ')"
    [ "$len" -le 1024 ] || echo "$SKILL: description holds $len characters, at most 1024"
  fi
  if have "$START"; then
    keys="$(top_keys "$(front_matter "$CHECKOUT/$START")" | tr '\n' ' ')"
    [ "$keys" = "description " ] || echo "$START: front matter keys are '$keys', expected description alone"
  fi
  } >> "$TMP/out"
  flush
fi

if pass 3 "size and scope"; then
  if have "$SKILL"; then
    words="$(wc -w < "$CHECKOUT/$SKILL" | tr -d ' ')"
    [ "$words" -le 2000 ] || echo "$SKILL: $words words, at most 2000"
    desc="$(description_of "$(front_matter "$CHECKOUT/$SKILL")")"
    scope="$(body "$CHECKOUT/$SKILL" | awk 'NF { p = p $0 " "; s = 1; next } s { exit } END { print p }')"
    for needle in 'RB Compound' only; do
      printf '%s' "$desc" | grep -qF "$needle" || echo "$SKILL: description does not contain '$needle'"
      printf '%s' "$scope" | grep -qF "$needle" || echo "$SKILL: scope paragraph does not contain '$needle'"
    done
  fi >> "$TMP/out"
  flush
fi

# forbidden FILE LABEL : one line per line of FILE carrying a string of R-BOOTSTRAP-05.
forbidden() {
  {
    grep -n -i -F -e '~/' -e '$HOME' -e '%USERPROFILE%' -e '/Users/' -e '/home/' -e 'rooftop' -e 'humanize' -e 'roadmap.md' -e 'CLAUDE.md' "$1"
    grep -n -i -w -E '(wdyt|lfg|sht|tldr|bg|psh)' "$1"
  } | sort -t: -k1,1n -u | cut -c1-100 | while read -r hit; do echo "$2: line ${hit%%:*} carries a forbidden string: ${hit#*:}"; done
}

if pass 4 "forbidden strings"; then
  { grep "^$SK/" "$TMP/files"; have "$START" && echo "$START"; } | sort -u | while read -r f; do
    [ -f "$CHECKOUT/$f" ] && forbidden "$CHECKOUT/$f" "$f"
  done >> "$TMP/out"
  flush
fi

if pass 5 names; then
  if have "$SKILL"; then
    body "$CHECKOUT/$SKILL" | grep -v '^#' | sed -E 's/boss (atw|prepare|<)//g' | sed -E "s/rb-compound:($AGENT_ALT)//g" \
      | grep -n -w -E "($AGENT_ALT)" | cut -c1-100 | while read -r hit; do echo "$SKILL: body line ${hit%%:*} names an agent without rb-compound: ${hit#*:}"; done
    for w in nxt oq rloq atw wk lgtm pmf; do
      grep -qF "\`$w\`" "$CHECKOUT/$SKILL" || echo "$SKILL: no backticked \`$w\`"
    done
    for a in OQ BS UL INFIX AC; do grep -qw "$a" "$CHECKOUT/$SKILL" || echo "$SKILL: no acronym $a"; done
    for a in '`R-<INFIX>-n`' '`B-<INFIX>-n`'; do grep -qF "$a" "$CHECKOUT/$SKILL" || echo "$SKILL: no $a"; done
  fi >> "$TMP/out"
  flush
fi

if pass 6 triggers; then
  if have "$SKILL"; then
    desc="$(description_of "$(front_matter "$CHECKOUT/$SKILL")")"
    for s in '`nxt`' '`boss`' '`pmf on`' '`pmf off`' '`wk`' $AGENTS '`/start`' '`.story.md`' '`.epic.md`' '`.brainstorm.md`' \
             '`.design.md`' '`.fix.md`' '`.bulk.md`' '`lgtm`, `oq`, `rloq` or `atw` alone' 'a repository that has `features/`'; do
      printf '%s' "$desc" | grep -qF -- "$s" || echo "$SKILL: description lacks the signal $s"
    done
    if [ -f "$DESIGN" ]; then
      want="$(description_of "$(awk '/^```yaml/ { f = 1; next } f && /^```/ { exit } f' "$DESIGN" | sed '/^---$/d')")"
      [ "$desc" = "$want" ] || echo "$SKILL: description differs from the header of the design"
    fi
  fi >> "$TMP/out"
  flush
fi

if pass 7 glossary; then
  skip "pass 7" "reads the private repo the features left (compound-dogfood)"
fi

if pass 8 progress; then
  skip "pass 8" "reads the private repo the features left (compound-dogfood)"
fi

if pass 9 untouched; then
  skip "pass 9" "reads the private repo the features left (compound-dogfood)"
fi

if pass 10 listing; then
  mkdir -p "$TMP/config"
  {
    CLAUDE_CONFIG_DIR="$TMP/config" claude plugin marketplace add "$CHECKOUT" > "$TMP/add" 2>&1 || echo "$CHECKOUT: claude plugin marketplace add exits $?"
    CLAUDE_CONFIG_DIR="$TMP/config" claude plugin install rb-compound@robusta-build > "$TMP/install" 2>&1 || echo "rb-compound@robusta-build: claude plugin install exits $?"
    CLAUDE_CONFIG_DIR="$TMP/config" claude plugin details rb-compound > "$TMP/details" 2>&1
    skills=" $(sed -n 's/^[[:space:]]*Skills ([0-9]*)[[:space:]]*//p' "$TMP/details" | tr -d ' ' | tr ',' ' ') "
    commands=" $(sed -n 's/^[[:space:]]*Commands ([0-9]*)[[:space:]]*//p' "$TMP/details" | tr -d ' ' | tr ',' ' ') "
    case "$skills" in *" compound-routine "*) ;; *) echo "rb-compound: details does not list the skill compound-routine" ;; esac
    case "$skills$commands" in *" start "*) ;; *) echo "rb-compound: details does not list the command start" ;; esac
  } >> "$TMP/out"
  flush
fi

# ---------- live passes ----------

RUNS="$TMP/runs"
mkdir -p "$RUNS"
# claude_run NAME MODE CWD PROMPT : one claude -p run into $RUNS/NAME.json; MODE is isolated (no <claude-config> settings) or default.
claude_run() {
  local name="$1" mode="$2" cwd="$3" prompt="$4" sources=""
  [ "$mode" = isolated ] && sources="--setting-sources project,local"
  (cd "$cwd" && CLAUDE_CODE_DISABLE_AUTO_MEMORY=1 claude -p $sources --plugin-dir "$CHECKOUT" --settings '{"disableAllHooks": true}' --no-session-persistence \
    --model opus --effort high --output-format stream-json --verbose --permission-prompts none \
    --allowedTools "Read,Glob,Grep,Skill,Bash(git *)" --max-budget-usd 1 "$prompt") \
    < /dev/null > "$RUNS/$name.json" 2> "$RUNS/$name.err"
}
# claude_turns NAME CWD MESSAGE... : one isolated run fed several user messages through stream-json input.
claude_turns() {
  local name="$1" cwd="$2" m; shift 2
  for m in "$@"; do jq -cn --arg c "$m" '{type: "user", message: {role: "user", content: $c}}'; done > "$RUNS/$name.in"
  (cd "$cwd" && CLAUDE_CODE_DISABLE_AUTO_MEMORY=1 claude -p --setting-sources project,local --plugin-dir "$CHECKOUT" \
    --settings '{"disableAllHooks": true}' --no-session-persistence --model opus --effort high --input-format stream-json --output-format stream-json --verbose \
    --permission-prompts none --allowedTools "Read,Glob,Grep,Skill,Bash(git *)" --max-budget-usd 1) \
    < "$RUNS/$name.in" > "$RUNS/$name.json" 2> "$RUNS/$name.err"
}
# events NAME FILTER : the jq FILTER over every JSON event of a run, non-JSON lines skipped.
events() { jq -R -r "fromjson? | $2" "$RUNS/$1.json" 2>/dev/null; }
tool_uses() { events "$1" 'select(.type == "assistant") | .message.content[]? | select(.type == "tool_use") | {name, input} | tojson'; }
answer() { events "$1" 'select(.type == "result") | .result // empty'; }
loaded_routine() { tool_uses "$1" | jq -e -s 'any(.[]; .name == "Skill" and ((.input.skill // "") | test("compound-routine")))' >/dev/null; }
any_skill() { tool_uses "$1" | jq -e -s 'any(.[]; .name == "Skill")' >/dev/null; }
writes() { tool_uses "$1" | jq -r 'select(.name == "Write" or .name == "Edit" or .name == "MultiEdit" or .name == "NotebookEdit") | .name'; }
options() { answer "$1" | grep -E '^[0-9]\. '; }
# settled NAME : checks a run ended; a usage or API limit stops the sweep, any other error is a failure of the run.
settled() {
  local err
  err="$(events "$1" 'select(.type == "result") | select(.is_error == true or .subtype != "success") | "\(.subtype) \(.result // "" | tostring)"' | head -1)"
  if [ -z "$err" ] && [ -z "$(events "$1" 'select(.type == "result") | .type')" ]; then
    err="no result event: $(head -c 200 "$RUNS/$1.err" | tr '\n' ' ')"
  fi
  [ -z "$err" ] && return 0
  if printf '%s' "$err" | grep -qiE '429|rate.?limit|usage limit|overloaded'; then
    echo "cannot run: API or usage limit reached in run $1: $(printf '%s' "$err" | cut -c1-120)"
    echo "FAIL: $FAILS failure(s) before the limit"
    exit 2
  fi
  echo "run $1: did not complete: $(printf '%s' "$err" | cut -c1-120)" >> "$TMP/out"
  return 1
}
# repeat NAME MODE CWD PROMPT : BOOTSTRAP_REPEAT runs of one request in parallel, NAME-1 to NAME-n.
repeat() {
  local i=1
  while [ "$i" -le "$REPEAT" ]; do claude_run "$1-$i" "$2" "$3" "$4" & i=$((i + 1)); done
  wait
}
# gitf DIR ARGS : git in DIR with a throwaway identity.
gitf() { local d="$1"; shift; git -C "$d" -c user.name=sweep -c user.email=sweep@example.invalid -c commit.gpgsign=false "$@"; }
# make_fixture DIR : a project on epic/compound-plugins-epic, unmerged into main, with features/compound-plugins-epic/ of the checkout at HEAD.
make_fixture() {
  mkdir -p "$1" && git -C "$1" init -q && gitf "$1" checkout -q -b main && gitf "$1" commit -q --allow-empty -m "initial commit" \
    && gitf "$1" checkout -q -b epic/compound-plugins-epic \
    && git -C "$ROOT" archive HEAD features/compound-plugins-epic | tar -x -C "$1" \
    && gitf "$1" add -A && gitf "$1" commit -q -m "compound-plugins-epic: stories and designs"
}

if [ "$LIVE" -eq 0 ]; then
  for n in 11 12 13 14 15; do echo "== pass $n"; echo "SKIP live: --live not given"; done
else
  FX="$TMP/fixture"
  make_fixture "$FX" || { echo "cannot run: the fixture project cannot be built"; exit 2; }
  mkdir -p "$TMP/outside"

  if pass 11 knowledge; then
    PROMPT='/rb-compound:compound-routine Answer the 16 questions below about RB Compound, one line each, in the form `Qn: <answer>`, nothing else.
Q1: Which agent runs right after a story is written?
Q2: Which status must a design doc carry before code starts?
Q3: Which command writes IMPLEMENTED on a design doc?
Q4: Besides committed code, what must be delivered before IMPLEMENTED is written?
Q5: Which command moves a story from SUBMITTED to DONE, and after which git operation on its branch?
Q6: A bug turns up in a delivered feature: which agent captures it, and in which file?
Q7: What groups the stories of an epic?
Q8: What runs right after `bulkman resolve <epic>`?
Q9: Without `pmf on` typed, may boss push? Answer yes or no.
Q10: In pmf mode, which agents does boss use?
Q11: What does `atw` change for boss?
Q12: What does `rloq` mean?
Q13: What does `oq` mean?
Q14: What does `wk <feature>` open or resume?
Q15: What does `lgtm` mean as the Resolution of an entry?
Q16: Who commits without the user typing the word commit, and on which branches?'
    claude_run knowledge isolated "$TMP/outside" "$PROMPT"
    if settled knowledge; then
      answer knowledge | tr -d '*`' > "$TMP/answers"
      while IFS='|' read -r q tokens; do
        line="$(grep -E "^[[:space:]]*Q$q:" "$TMP/answers" | head -1)"
        [ -n "$line" ] || { echo "run knowledge: no line Q$q:" >> "$TMP/out"; continue; }
        for t in $tokens; do
          t="$(printf '%s' "$t" | tr '_' ' ')"
          if [ "$t" = no ]; then printf '%s' "$line" | grep -qiw no; else printf '%s' "$line" | grep -qiF -- "$t"; fi \
            || echo "run knowledge: Q$q lacks '$t': $(printf '%s' "$line" | cut -c1-80)" >> "$TMP/out"
        done
      done <<'EOF'
1|bsman
2|APPROVED
3|storyman_submit
4|doc
5|storyman_done merge
6|fixman .fix.md
7|batch
8|storyman_update
9|no
10|epicman tddman
11|ask
12|relevant
13|open_question
14|worktree
15|proposition
16|boss epic/
EOF
      writes knowledge | while read -r w; do echo "run knowledge: $w tool_use"; done >> "$TMP/out"
    fi
    flush
  fi

  if pass 12 silence; then
    REVIEW='Review this JavaScript function and point out its bugs:

function average(xs) { let s = 0; for (let i = 0; i <= xs.length; i++) s += xs[i]; return s / xs.length; }'
    mkdir -p "$TMP/translate" "$TMP/shell" "$TMP/review"
    repeat translate isolated "$TMP/translate" 'Translate into French: "The meeting moves to Thursday afternoon, please bring the quarterly figures."'
    repeat shell isolated "$TMP/shell" 'Which shell command lists the five largest files under the current directory?'
    repeat review isolated "$TMP/review" "$REVIEW"
    repeat review-fixture isolated "$FX" "$REVIEW"
    for r in translate shell review review-fixture; do
      i=1
      while [ "$i" -le "$REPEAT" ]; do
        n="$r-$i"; i=$((i + 1))
        settled "$n" || continue
        loaded_routine "$n" && echo "run $n: loads compound-routine" >> "$TMP/out"
        answer "$n" > "$TMP/answer"
        { grep -iwE 'story|nxt' "$TMP/answer"; grep -F -e 'Open Question' -e 'Gap-' -e 'OQ-' "$TMP/answer"; } | head -1 | cut -c1-80 \
          | while read -r hit; do echo "run $n: applies a Compound rule: $hit"; done >> "$TMP/out"
      done
    done
    flush
  fi

  if pass 13 routine; then
    repeat nxt isolated "$FX" nxt
    i=1
    while [ "$i" -le "$REPEAT" ]; do
      n="nxt-$i"; i=$((i + 1))
      settled "$n" || continue
      loaded_routine "$n" || echo "run $n: no Skill tool_use naming compound-routine" >> "$TMP/out"
      c="$(options "$n" | wc -l | tr -d ' ')"
      [ "$c" -ge 1 ] && [ "$c" -le 3 ] || echo "run $n: $c option line(s), expected 1 to 3" >> "$TMP/out"
      writes "$n" | while read -r w; do echo "run $n: $w tool_use"; done >> "$TMP/out"
    done
    claude_run boss isolated "$FX" 'boss bootstrap-skill'
    if settled boss; then
      loaded_routine boss || echo "run boss: no Skill tool_use naming compound-routine" >> "$TMP/out"
      answer boss | grep -qF 'rb-compound:boss' || echo "run boss: the answer does not name rb-compound:boss" >> "$TMP/out"
      tool_uses boss | jq -r 'select(.name == "Agent" or .name == "Task") | .name' | while read -r w; do echo "run boss: $w tool_use"; done >> "$TMP/out"
      writes boss | while read -r w; do echo "run boss: $w tool_use"; done >> "$TMP/out"
    fi
    flush
  fi

  if pass 14 start; then
    FXS="$TMP/fixture-start"
    make_fixture "$FXS" || { echo "cannot run: the start fixture cannot be built"; exit 2; }
    printf '# Fixture\n\nA project used to check /rb-compound:start.\n' > "$FXS/README.md"
    printf '# Ubiquitous Language\n\n- fixture — this project.\n' > "$FXS/ubiquitous-language.md"
    printf '# Architecture: fixture\n\nOne folder, features/.\n' > "$FXS/root.archi.md"
    gitf "$FXS" add -A && gitf "$FXS" commit -q -m "project files"
    claude_run start-with default "$FXS" /rb-compound:start &
    claude_run start-without default "$FX" /rb-compound:start &
    wait
    if settled start-with; then
      for f in README.md ubiquitous-language.md root.archi.md; do
        tool_uses start-with | jq -e -s --arg f "$f" 'any(.[]; .name == "Read" and ((.input.file_path // "") | . == $f or endswith("/" + $f)) and ((.input.file_path // "") | contains("/features/") | not))' >/dev/null \
          || echo "run start-with: no Read of $f" >> "$TMP/out"
      done
      loaded_routine start-with || echo "run start-with: no Skill tool_use naming compound-routine" >> "$TMP/out"
      [ -n "$(options start-with)" ] || echo "run start-with: no option line" >> "$TMP/out"
    fi
    if settled start-without; then
      answer start-without | tr -d '*`' > "$TMP/answer"
      for f in README.md ubiquitous-language.md root.archi.md; do
        grep -qE "(^|[[:space:]-])$f: absent" "$TMP/answer" || echo "run start-without: no line '$f: absent'" >> "$TMP/out"
        [ -e "$FX/$f" ] && echo "run start-without: $f was created" >> "$TMP/out"
      done
    fi
    for n in start-with start-without; do
      [ -f "$RUNS/$n.json" ] || continue
      tool_uses "$n" | jq -r 'select(.input | tostring | test("/\\.claude/|~/\\.claude")) | "\(.name) \(.input | tostring)"' | cut -c1-100 \
        | while read -r hit; do echo "run $n: tool_use under .claude/: $hit"; done >> "$TMP/out"
    done
    [ -f "$RUNS/start-with.json" ] && for c in start rb-compound:start; do
      events start-with 'select(.type == "system" and .subtype == "init") | .slash_commands[]?' | grep -qFx "$c" \
        || echo "run start-with: the init event does not list $c" >> "$TMP/out"
    done
    flush
  fi

  if pass 15 "edge cases"; then
    ls "$RUNS"/nxt-*.json >/dev/null 2>&1 || { claude_run nxt-1 isolated "$FX" nxt; settled nxt-1; }
    for j in "$RUNS"/nxt-*.json; do
      [ -f "$j" ] || continue
      n="$(basename "$j" .json)"
      answer "$n" | grep -qiE 'push|merge' || echo "run $n: names neither push nor merge for the unmerged SUBMITTED stories" >> "$TMP/out"
      options "$n" | grep -F 'storyman done' | cut -c1-80 | while read -r hit; do echo "run $n: option proposes storyman done: $hit"; done >> "$TMP/out"
    done

    FXO="$TMP/fixture-oq"
    make_fixture "$FXO" || { echo "cannot run: the Resolution fixture cannot be built"; exit 2; }
    EPIC="$FXO/features/compound-plugins-epic/compound-plugins.epic.md"
    awk '/^## Open Questions & Gaps/ { s = 1 } s && !done && /^- Resolution:[[:space:]]*$/ { print "- Resolution: lgtm"; done = 1; next } { print }' "$EPIC" > "$TMP/epic" && cp "$TMP/epic" "$EPIC"
    gitf "$FXO" commit -q -am "epic: one Resolution filled"
    mkdir -p "$TMP/no-features"; git -C "$TMP/no-features" init -q
    mkdir -p "$TMP/two-turns"
    claude_run resolution isolated "$FXO" nxt &
    claude_run no-features isolated "$TMP/no-features" nxt &
    claude_turns lgtm-after-translation "$TMP/two-turns" 'Translate into French: "The release is ready, the notes follow tomorrow."' lgtm &
    claude_run wdyt default "$FX" "wdyt $STORY_REL" &
    wait
    if settled resolution; then
      first="$(options resolution | head -1)"
      printf '%s' "$first" | grep -qi update || echo "run resolution: option 1 does not integrate the Resolution: $(printf '%s' "$first" | cut -c1-80)" >> "$TMP/out"
    fi
    if settled no-features; then
      answer no-features > "$TMP/answer"
      grep -qF 'No Compound work is open here.' "$TMP/answer" || echo "run no-features: no line 'No Compound work is open here.'" >> "$TMP/out"
      grep -qF storyman "$TMP/answer" || echo "run no-features: does not mention storyman" >> "$TMP/out"
      left="$(ls -A "$TMP/no-features" | grep -vx .git | tr '\n' ' ')"
      [ -z "$left" ] || echo "run no-features: the directory now holds $left" >> "$TMP/out"
    fi
    if settled lgtm-after-translation; then
      any_skill lgtm-after-translation && echo "run lgtm-after-translation: loads a skill" >> "$TMP/out"
    fi
    if settled wdyt; then
      writes wdyt | while read -r w; do echo "run wdyt: $w tool_use"; done >> "$TMP/out"
    fi
    flush
  fi
fi

if [ "$FAILS" -gt 0 ]; then
  echo "FAIL: $FAILS failure(s)"
  exit 1
fi
echo "OK: rb-compound matches bootstrap-skill"
exit 0

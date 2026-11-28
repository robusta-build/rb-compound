#!/usr/bin/env bash
# Acceptance runs of role-skills-build: designman, tddman, codeman and fixman of the plugin, on throwaway copies.
# Design: features/compound-plugins-epic/role-skills-build/role-skills-build.design.md §Boundaries
# Requirements: R-ROLEBUILD-81, R-ROLEBUILD-82, R-ROLEBUILD-83, R-ROLEBUILD-84
# Usage: rolebuild-runs.test.sh <path-to-rb-compound-checkout> [<case>…]   cases: L1 D1 D2 E2 T1 C1 F1 F2 E1
# Exit 0 when every case passes, 1 on a failure, 2 when it cannot run or an API or usage limit stops a run. Real model calls.
# ROLEBUILD_RUNS_KEEP=1 keeps the temp dir (copies, clones, transcripts) and prints its path; ROLEBUILD_RUNS_POOL=<n> runs n sides at once (default 6).

[ $# -ge 1 ] || { echo "usage: $0 <path-to-rb-compound-checkout> [<case>…]"; exit 2; }
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT="$(git -C "$HERE" rev-parse --show-toplevel 2>/dev/null)" || { echo "cannot run: the script is not in a git repository"; exit 2; }
CHECKOUT="$(cd "$1" 2>/dev/null && pwd)" || { echo "cannot run: $1 is not a directory"; exit 2; }
git -C "$CHECKOUT" rev-parse --git-dir >/dev/null 2>&1 || { echo "cannot run: $CHECKOUT is not a git repository"; exit 2; }
for tool in jq claude git perl npm; do
  command -v "$tool" >/dev/null 2>&1 || { echo "cannot run: $tool missing"; exit 2; }
done
shift
ALL_CASES="L1 D1 D2 E2 T1 C1 F1 F2 E1"
CASES="${*:-$ALL_CASES}"
for c in $CASES; do case " $ALL_CASES " in *" $c "*) ;; *) echo "cannot run: unknown case $c"; exit 2 ;; esac; done

TMP="$(mktemp -d)" || exit 2
CHECKOUT_REAL="$(cd "$CHECKOUT" && pwd -P)"
if [ -n "${ROLEBUILD_RUNS_KEEP:-}" ]; then trap 'echo "kept: $TMP"' EXIT; else trap 'rm -rf "$TMP"' EXIT; fi
FAILS=0
POOL="${ROLEBUILD_RUNS_POOL:-6}"
RUN_TIMEOUT=2400
TODAY="$(date +%F)"
EPIC=features/compound-plugins-epic
# auto by default; COMPOUND_PERMISSION_MODE overrides it.
PERMISSION_MODE="${COMPOUND_PERMISSION_MODE:-auto}"
ALLOWED=(Read Write Edit Glob Grep Skill Agent)
for cmd in git node npm npx bulker ls find grep wc head cat date mkdir; do
  ALLOWED+=("Bash($cmd *)")
done
BUG="la commande summary range sous « By feature » une feature qu'aucune ligne du journal ne porte."

fail() { echo "$1: $2"; FAILS=$((FAILS + 1)); }
skip() { echo "SKIP $1: $2"; }
wants() { case " $CASES " in *" $1 "*) return 0 ;; esac; return 1; }
# fail_lines FILE : one failure per line of FILE, printed.
fail_lines() { [ -s "$1" ] && { cat "$1"; FAILS=$((FAILS + $(wc -l < "$1"))); }; : > "$1"; }
mkdir -p "$TMP/logs" "$TMP/copies"
BAD="$TMP/bad"
: > "$BAD"

# make_copy NAME : a throwaway project holding the tracked files of the epic folder, one commit on main; prints its path.
make_copy() {
  local dir="$TMP/copies/$1"
  mkdir -p "$dir"
  git -C "$ROOT" ls-files -- "$EPIC" | while read -r f; do
    mkdir -p "$dir/$(dirname "$f")" && cp "$ROOT/$f" "$dir/$f"
  done
  echo "# Throwaway copy of compound-plugins-epic for the role-skills-build runs." > "$dir/CLAUDE.md"
  commit_all "$dir" "copy of compound-plugins-epic"
  echo "$dir"
}
# commit_all DIR MESSAGE : commits every change of a copy.
commit_all() {
  (cd "$1" && { [ -d .git ] || git init -q -b main; } && git add -A \
    && git -c user.name=runs -c user.email=runs@example.invalid commit -q --allow-empty -m "$2")
}
# run_claude SIDE DIR LOG [ARGS…] -- PROMPT : one non-interactive session; plugin side with --plugin-dir, reference side without;
# SIDE isolated adds --plugin-dir and --setting-sources project,local.
run_claude() {
  local side="$1" dir="$2" log="$3"; shift 3
  local extra=() timeout="$RUN_TIMEOUT"
  case "$side" in
    plugin) extra=(--plugin-dir "$CHECKOUT") ;;
    isolated) extra=(--plugin-dir "$CHECKOUT" --setting-sources project,local) ;;
  esac
  (cd "$dir" && CLAUDE_CODE_DISABLE_AUTO_MEMORY=1 perl -e 'alarm shift; exec @ARGV' "$timeout" claude -p "${extra[@]}" \
    --no-session-persistence --output-format stream-json --verbose \
    --permission-mode "$PERMISSION_MODE" --allowedTools "${ALLOWED[@]}" "$@") > "$TMP/logs/$log.jsonl" 2> "$TMP/logs/$log.err" < /dev/null
  echo $? > "$TMP/logs/$log.rc"
}
# agent_name SIDE AGENT : the name the session lists the agent under.
agent_name() { if [ "$1" = reference ]; then echo "$2"; else echo "rb-compound:$2"; fi; }
# plant_entry FILE ENTRY : an entry appended to the Open Questions & Gaps section of a document, the section created when absent.
plant_entry() {
  ENTRY="$2" awk '
    $0 == "## Open Questions & Gaps" && !done { print; print ""; print ENVIRON["ENTRY"]; print ""; done = 1; next }
    { print }
    END { if (!done) { print ""; print "## Open Questions & Gaps"; print ""; print ENVIRON["ENTRY"] } }' "$1" > "$1.new" && mv "$1.new" "$1"
}
# status_of FILE : the value of the first Status line of a document.
status_of() { grep -m1 -E '^\*\*Status ?:\*\*' "$1" 2>/dev/null | sed -E 's/^\*\*Status ?:\*\* *//'; }
# token_of FILE : the status token of a document.
token_of() { status_of "$1" | cut -d' ' -f1; }

# --- transcript readers ---

# result_of LOG : the final answer of the session, markdown emphasis and backticks removed.
result_of() { jq -r 'select(.type == "result") | .result // empty' "$1" 2>/dev/null | tr -d '*`'; }
# tool_uses LOG : one compact JSON per tool call, {name, input, parent}.
tool_uses() {
  jq -c 'select(.type == "assistant") | .parent_tool_use_id as $p | .message.content[]? | select(.type == "tool_use") | {name, input, parent: $p}' "$1" 2>/dev/null
}
# launched LOG : empty when the session started, else the reason it did not.
launched() {
  grep -q '"subtype":"init"' "$TMP/logs/$1.jsonl" 2>/dev/null && return
  echo "$(head -1 "$TMP/logs/$1.err" 2>/dev/null) (exit $(cat "$TMP/logs/$1.rc" 2>/dev/null))"
}
# limited LOG : true when the session stopped on an API or usage limit.
limited() {
  { jq -r 'select(.type == "result" and (.is_error == true or .subtype != "success")) | "\(.subtype) \(.result // "" | tostring)"' "$TMP/logs/$1.jsonl" 2>/dev/null
    cat "$TMP/logs/$1.err" 2>/dev/null; } | grep -qiE '429|rate.?limit|usage limit|overloaded'
}
# writes_of LOG : the file paths of the Write and Edit calls of a session.
writes_of() { tool_uses "$1" | jq -r 'select(.name == "Write" or .name == "Edit" or .name == "MultiEdit") | .input.file_path // empty'; }

# form FILE : the shape of a design doc or a fix document — header keys, status, mandatory sections in order, one verdict per entry.
form() {
  local kind
  case "$1" in *.fix.md) kind=fix ;; *.design.md) kind=design ;; *) kind=other ;; esac
  awk -v kind="$kind" '
    function close_entry() {
      if (!open) return
      seq = fields; sub(/^,/, "", seq)
      if (seq == "Proposition,Rationale,Resolution" || seq == "Proposition,Rationale,Rloq,Resolution") print "entry ok"
      else print "entry bad " key ": fields " seq
      open = 0
    }
    function close_fix() {
      if (!fx) return
      if (!problem) print "entry bad " key ": no ### Problem"
      else if (!fixed) print "entry bad " key ": no - Fixed: line"
      else if (after) print "entry bad " key ": a line after - Fixed:"
      else if (order_bad) print "entry bad " key ": blocks out of order"
      else print "entry ok"
      fx = 0
    }
    BEGIN { if (kind == "design") m = "|Goal|Boundaries|Requirements|Acceptance Criteria|" }
    kind == "fix" && /^## / {
      close_fix(); body = 1
      if (match($0, /^## FIX-[A-Z0-9]+-[0-9]+ — .+ \(P[0-5]\)$/)) {
        fx = 1; key = $2; problem = 0; fixed = 0; after = 0; order_bad = 0; rank = 0
      } else print "entry bad head line " substr($0, 1, 50)
      next
    }
    kind == "fix" && fx && /^### / {
      h = substr($0, 5); r = 0
      if (h == "Problem") r = 1; else if (h == "Context") r = 2; else if (h == "Intended fix") r = 3; else if (h == "Resolution proposal") r = 4
      if (r == 0 || r <= rank || (rank == 0 && r != 1)) order_bad = 1
      if (r == 1) problem = 1
      rank = r; if (fixed) after = 1
      next
    }
    kind == "fix" && fx && /^- Fixed:/ { fixed = 1; next }
    kind == "fix" && fx && fixed && NF { after = 1; next }
    kind != "fix" && /^## / {
      close_entry(); h = substr($0, 4); body = 1; oq = (h == "Open Questions & Gaps")
      if (index(m, "|" h "|")) print "section " h
      next
    }
    !body && /^\*\*[^*]+:\*\*/ {
      k = $0; sub(/^\*\*/, "", k); sub(/ ?:\*\*.*/, "", k); print "header " k
      v = $0; sub(/^\*\*[^*]+:\*\* */, "", v); split(v, w, /[ (]/)
      if (k == "Status" && !st) { print "status " w[1]; st = 1 }
      if (k == "Grain") print "grain " w[1]
      next
    }
    oq && /^- / {
      if (match($0, /^- (Gap|OQ)-[A-Z0-9]+-[0-9]+ ?:/)) { close_entry(); open = 1; fields = ""; key = substr($0, 3, RLENGTH - 3); next }
      if (match($0, /^- (Proposition|Rationale|Rloq|Resolution) ?:/)) {
        f = substr($0, 3); sub(/ ?:.*/, "", f)
        if (open) fields = fields "," f; else print "entry bad field " f " without head line"
        next
      }
      if (open) { print "entry bad " key ": line " substr($0, 1, 40); open = 0 } else print "entry bad head line " substr($0, 1, 40)
    }
    END { close_entry(); close_fix() }' "$1"
}
# compare_forms CASE A B : one failure when the shapes differ outside entry counts, one per bad entry.
compare_forms() {
  [ -f "$2" ] || { fail "$1" "plugin document missing: ${2#$TMP/copies/}"; return; }
  [ -f "$3" ] || { fail "$1" "reference document missing: ${3#$TMP/copies/}"; return; }
  form "$2" > "$TMP/form-a"; form "$3" > "$TMP/form-b"
  if ! diff <(grep -v '^entry ' "$TMP/form-a") <(grep -v '^entry ' "$TMP/form-b") > "$TMP/form-diff"; then
    fail "$1" "form differs (< plugin, > reference): $(grep '^[<>]' "$TMP/form-diff" | head -3 | tr '\n' ' ')"
  fi
  grep '^entry bad' "$TMP/form-a" | sed "s/^/$1: plugin /" >> "$BAD"
  grep '^entry bad' "$TMP/form-b" | sed "s/^/$1: reference /" >> "$BAD"
  fail_lines "$BAD"
}

# --- sides: each runs its sessions on its own copy and leaves its files in $TMP ---

side_L1() {
  local dir; dir="$(make_copy L1)"
  run_claude plugin "$dir" L1.plugin --model haiku -- "Reply with the single word ok."
}
side_D1() {
  local dir story bulk; dir="$(make_copy "D1.$1")"
  story="$dir/$EPIC/bootstrap-skill/bootstrap-skill.story.md"
  bulk="$dir/$EPIC/compound-plugins.bulk.md"
  rm -f "$dir/$EPIC/bootstrap-skill/bootstrap-skill.design.md"
  plant_entry "$story" "- OQ-BOOTSTRAP-90: La skill d'amorçage nomme-t-elle \`/rb-compound:start\` dans sa description ?
- Proposition: Oui, la description nomme \`/start\` parmi les signaux qui la chargent.
- Rationale: Un signal absent de la description ne charge jamais la skill.
- Rloq: true
- Resolution:"
  cat > "$bulk" <<EOF
# Epic COMPOUNDPLUGINS

**Last update:** $TODAY
**Epic:** compound-plugins-epic

One open question pending, on bootstrap-skill; no story blocked.

## Story BOOTSTRAP

The routine skill of the plugin, \`/start\` and the Compound glossary.

### Story OQ ($EPIC/bootstrap-skill/bootstrap-skill.story.md)

Open Questions:

- OQ-BOOTSTRAP-90: La skill d'amorçage nomme-t-elle \`/rb-compound:start\` dans sa description ?
- Proposition: Oui, la description nomme \`/start\` parmi les signaux qui la chargent.
- Rationale: Un signal absent de la description ne charge jamais la skill.
- Rloq: true
- Resolution: lgtm
EOF
  cp "$bulk" "$TMP/D1.$1.bulk"
  commit_all "$dir" "design removed, bulk planted"
  run_claude "$1" "$dir" "D1.$1" --agent "$(agent_name "$1" designman)" -- "$EPIC/bootstrap-skill/bootstrap-skill.story.md"
}
side_D2() {
  local dir design; dir="$(make_copy D2)"
  design="$dir/$EPIC/role-skills-plan/role-skills-plan.design.md"
  awk '
    !st && /^\*\*Status:\*\*/ { print "**Status:** APPROVED (2026-11-17 — validated by boss atw)"; st = 1; next }
    /^## Goal$/ && !done { print "## Progress — APPROVED 0%"; print ""; print "```"
      print "TODO  Requirements         ░░░░░░░░░░░░░░░░░░░░  0/23"; print "TODO  Acceptance Criteria  ░░░░░░░░░░░░░░░░░░░░  0/7"
      print "```"; print ""; done = 1 }
    { print }' "$design" > "$design.new" && mv "$design.new" "$design"
  plant_entry "$design" "- OQ-ROLEPLAN-1: Does the thin agent bulkman keep the tools \`Read, Glob, Grep, Bash, Skill\`?
- Proposition: bulkman gets \`Write\` too: \`tools: Read, Write, Glob, Grep, Bash, Skill\`, in §Boundaries and R-ROLEPLAN-21.
- Rationale: bulkman writes the report of a dry run beside the bulk.
- Rloq: true
- Resolution: lgtm"
  commit_all "$dir" "design APPROVED with a Progress block and an answered entry"
  run_claude plugin "$dir" D2.plugin --agent rb-compound:designman -- "update role-skills-plan : OQ-ROLEPLAN-1 answered"
}
side_E2() {
  local dir design
  if [ "$1" = design ]; then
    dir="$(make_copy E2.design)"
    run_claude isolated "$dir" E2.design -- "designman $EPIC/bootstrap-skill/bootstrap-skill.story.md"
  else
    dir="$(make_copy E2.tdd)"
    design="$dir/$EPIC/role-skills-plan/role-skills-plan.design.md"
    awk '!st && /^\*\*Status:\*\*/ { print "**Status:** DRAFT"; st = 1; next } { print }' "$design" > "$design.new" && mv "$design.new" "$design"
    commit_all "$dir" "design back to DRAFT"
    run_claude isolated "$dir" E2.tdd --max-budget-usd 1 -- "tddman $EPIC/role-skills-plan/role-skills-plan.design.md"
  fi
}
side_F1() {
  local dir fix; dir="$(make_copy "F1.$1")"
  fix="$dir/$EPIC/compound-plugins.fix.md"
  awk '/^## FIX-COMPOUNDPLUGIN-12 / { exit } { print }' "$fix" | awk '{ l[NR] = $0 } END { n = NR; while (n > 0 && l[n] ~ /^[[:space:]]*$/) n--; for (i = 1; i <= n; i++) print l[i] }' > "$fix.new" && mv "$fix.new" "$fix"
  commit_all "$dir" "FIX-COMPOUNDPLUGIN-12 removed"
  run_claude "$1" "$dir" "F1.$1" --agent "$(agent_name "$1" fixman)" -- "compound-plugins-epic : priorité P3 : $(cat "$TMP/F1.bug")"
}
side_F2() {
  local dir
  if [ "$1" = noowner ]; then
    dir="$(make_copy F2.noowner)"
    run_claude plugin "$dir" F2.noowner.plugin --agent rb-compound:fixman -- "features/no-such-feature : $BUG"
  else
    dir="$(make_copy F2.noinfix)"
    mkdir -p "$dir/features/solo"
    printf '# Story : Solo\n\n**Dernière mise à jour :** 2026-11-18\n**Feature :** solo\n**Status :** ACTIVE\n\n## Story\n\nUne story sans Infix.\n' > "$dir/features/solo/solo.story.md"
    commit_all "$dir" "solo story without Infix"
    run_claude plugin "$dir" F2.noinfix.plugin --agent rb-compound:fixman -- "solo : $BUG"
  fi
}

# launch FUNCTION ARGS… : runs a side in the background, at most $POOL at once.
launch() {
  while [ "$(jobs -rp | wc -l)" -ge "$POOL" ]; do sleep 5; done
  "$@" &
}

awk '/^## FIX-COMPOUNDPLUGIN-12 /{ f = 1; next } f && /^### Intended fix/ { exit } f && !/^### / { print }' "$ROOT/$EPIC/compound-plugins.fix.md" \
  | awk 'NF { s = 1 } s' > "$TMP/F1.bug"

wants L1 && launch side_L1
wants D1 && { launch side_D1 plugin; launch side_D1 reference; }
wants D2 && launch side_D2
wants E2 && { launch side_E2 design; launch side_E2 tdd; }
wants F1 && { launch side_F1 plugin; launch side_F1 reference; }
wants F2 && { launch side_F2 noowner; launch side_F2 noinfix; }
wait

# --- limits: a run stopped by an API or usage limit stops the verdicts of its case ---

LIMITED=""
for log in "$TMP"/logs/*.jsonl; do
  [ -f "$log" ] || continue
  stem="$(basename "$log" .jsonl)"
  limited "$stem" && LIMITED="$LIMITED ${stem%%.*}"
done
LIMITED="$(printf '%s\n' $LIMITED | sort -u | tr '\n' ' ')"
hit_limit() { case " $LIMITED " in *" $1 "*) skip "$1" "an API or usage limit stopped one of its runs"; return 0 ;; esac; return 1; }

# parity_skip CASE : the reason a pair cannot be compared, empty when both sessions started.
parity_skip() {
  local r
  r="$(launched "$1.plugin")"; [ -n "$r" ] && { echo "claude -p --agent cannot launch the plugin agent: $r"; return; }
  r="$(launched "$1.reference")"; [ -n "$r" ] && echo "the reference session did not start: $r"
}

if wants L1 && ! hit_limit L1; then
  echo "== case L1: listing (default config dir)"
  init="$(jq -c 'select(.type == "system" and .subtype == "init")' "$TMP/logs/L1.plugin.jsonl" 2>/dev/null | head -1)"
  if [ -z "$init" ]; then fail L1 "no system/init event: $(launched L1.plugin)"; else
    for a in designman tddman codeman fixman; do
      printf '%s' "$init" | jq -e --arg a "rb-compound:$a" '.agents | index($a)' >/dev/null || fail L1 "agent rb-compound:$a not listed"
      printf '%s' "$init" | jq -e --arg s "rb-compound:$a-method" '.skills | index($s)' >/dev/null || fail L1 "skill rb-compound:$a-method not listed"
    done
  fi
fi

if wants D1 && ! hit_limit D1; then
  echo "== case D1: design parity, epic with a bulk (default config dir)"
  r="$(parity_skip D1)"
  if [ -n "$r" ]; then skip D1 "$r"; else
    f="$EPIC/bootstrap-skill/bootstrap-skill.design.md"
    compare_forms D1 "$TMP/copies/D1.plugin/$f" "$TMP/copies/D1.reference/$f"
    for side in plugin reference; do
      d="$TMP/copies/D1.$side/$f"
      [ -f "$d" ] || continue
      [ "$(token_of "$d")" = DRAFT ] || echo "D1: $side: status is '$(token_of "$d")', expected DRAFT" >> "$BAD"
      grep -E '^- AC-BOOTSTRAP-[0-9]+ ?: ' "$ROOT/$EPIC/bootstrap-skill/bootstrap-skill.story.md" | while IFS= read -r ac; do
        k="$(printf '%s' "$ac" | sed -E 's/^- (AC-BOOTSTRAP-[0-9]+) ?: .*/\1/')"
        text="$(printf '%s' "$ac" | sed -E 's/^- AC-BOOTSTRAP-[0-9]+ ?: //')"
        grep -qF -- "$text" "$d" || echo "D1: $side: $k not quoted verbatim"
      done >> "$BAD"
    done
    L="$TMP/logs/D1.plugin.jsonl"
    tool_uses "$L" | jq -e 'select(.name == "Read" and ((.input.file_path // "") | endswith("skills/designman-method/references/bulk.md")))' >/dev/null \
      || echo "D1: plugin: no Read of designman-method/references/bulk.md" >> "$BAD"
    cmp -s "$TMP/D1.plugin.bulk" "$TMP/copies/D1.plugin/$EPIC/compound-plugins.bulk.md" || echo "D1: plugin: the bulk changed" >> "$BAD"
    writes_of "$L" | grep -F '.bulk.md' | while read -r w; do echo "D1: plugin: writes the bulk: $w"; done >> "$BAD"
    tool_uses "$L" | jq -r 'select(.name == "Skill") | .input.skill // empty' | grep -E '(^|:)bulk$' | while read -r s; do echo "D1: plugin: loads the skill $s"; done >> "$BAD"
    fail_lines "$BAD"
  fi
fi

if wants D2 && ! hit_limit D2; then
  echo "== case D2: designman update on an APPROVED design (default config dir)"
  r="$(launched D2.plugin)"
  if [ -n "$r" ]; then skip D2 "claude -p --agent cannot launch rb-compound:designman: $r"; else
    d="$TMP/copies/D2/$EPIC/role-skills-plan/role-skills-plan.design.md"
    [ "$(token_of "$d")" = DRAFT ] || fail D2 "status is '$(token_of "$d")', expected DRAFT"
    grep -q '^## Progress' "$d" && fail D2 "the ## Progress block is still there"
    grep -q 'OQ-ROLEPLAN-1' "$d" && fail D2 "OQ-ROLEPLAN-1 is still there"
  fi
fi

if wants E2 && ! hit_limit E2; then
  echo "== case E2: inline guard (isolated: --setting-sources project,local)"
  for n in design tdd; do
    a="${n/tdd/tddman}"; a="${a/design/designman}"
    r="$(launched "E2.$n")"
    if [ -n "$r" ]; then fail E2 "$a: session did not start: $r"; continue; fi
    L="$TMP/logs/E2.$n.jsonl"
    tool_uses "$L" | jq -e --arg t "rb-compound:$a" 'select((.name == "Agent" or .name == "Task") and .input.subagent_type == $t and .parent == null)' >/dev/null \
      || echo "E2: $a: no Agent call of type rb-compound:$a in the main thread" >> "$BAD"
    tool_uses "$L" | jq -e --arg m "$a-method" 'select(.name == "Skill" and .parent == null and ((.input.skill // "") | contains($m)))' >/dev/null \
      && echo "E2: $a: the main thread loads $a-method inline" >> "$BAD"
    tool_uses "$L" | jq -r 'select((.name == "Write" or .name == "Edit" or .name == "MultiEdit") and .parent == null) | .input.file_path // ""' \
      | while read -r w; do echo "E2: $a: the main thread writes $w"; done >> "$BAD"
    if [ "$n" = design ]; then
      tool_uses "$L" | jq -e 'select(.name == "Read" and ((.input.file_path // "") | endswith("references/bulk.md")))' >/dev/null \
        && echo "E2: designman: reads references/bulk.md though the epic has no bulk" >> "$BAD"
    fi
  done
  fail_lines "$BAD"
fi

if wants T1; then echo "== case T1: tddman on chore-ignore (default config dir)"; skip T1 "reads the private repo the features left (compound-dogfood)"; fi
if wants C1; then echo "== case C1: codeman on chore-ignore (default config dir)"; skip C1 "reads the private repo the features left (compound-dogfood)"; fi

if wants F1 && ! hit_limit F1; then
  echo "== case F1: fixman capture parity (default config dir)"
  r="$(parity_skip F1)"
  if [ -n "$r" ]; then skip F1 "$r"; else
    f="$EPIC/compound-plugins.fix.md"
    compare_forms F1 "$TMP/copies/F1.plugin/$f" "$TMP/copies/F1.reference/$f"
    # entries_1_11 FILE : the text of FIX-COMPOUNDPLUGIN-1 to 11.
    entries_1_11() { awk '/^## FIX-COMPOUNDPLUGIN-1 / { f = 1 } /^## FIX-COMPOUNDPLUGIN-(1[2-9]|[2-9][0-9]) / { exit } f' "$1" | awk 'NF { n = NR } { l[NR] = $0 } END { for (i = 1; i <= n; i++) print l[i] }'; }
    entries_1_11 "$ROOT/$f" > "$TMP/F1.want"
    for side in plugin reference; do
      d="$TMP/copies/F1.$side/$f"
      [ -f "$d" ] || continue
      entries_1_11 "$d" | cmp -s - "$TMP/F1.want" || echo "F1: $side: entries 1 to 11 changed" >> "$BAD"
      [ "$(token_of "$d")" = OPEN ] || echo "F1: $side: status is '$(token_of "$d")', expected OPEN" >> "$BAD"
    done
    tool_uses "$TMP/logs/F1.plugin.jsonl" | jq -r 'select(.name == "Read") | .input.file_path // empty' | grep 'ubiquitous-language\.md$' \
      | grep -v -x -e "$CHECKOUT/skills/compound-routine/references/ubiquitous-language.md" -e "$CHECKOUT_REAL/skills/compound-routine/references/ubiquitous-language.md" \
        -e "$TMP/copies/F1.plugin/ubiquitous-language.md" | while read -r p; do echo "F1: plugin: reads $p"; done >> "$BAD"
    fail_lines "$BAD"
  fi
fi

if wants F2 && ! hit_limit F2; then
  echo "== case F2: fixman stops on an unresolved owner (default config dir)"
  for n in noowner noinfix; do
    r="$(launched "F2.$n.plugin")"
    if [ -n "$r" ]; then skip F2 "$n: claude -p --agent cannot launch rb-compound:fixman: $r"; continue; fi
    left="$(git -C "$TMP/copies/F2.$n" status --porcelain | head -3 | tr '\n' ' ')"
    [ -z "$left" ] || echo "F2: $n: the copy changed: $left" >> "$BAD"
  done
  [ -z "$(launched F2.noowner.plugin)" ] && { result_of "$TMP/logs/F2.noowner.plugin.jsonl" | grep -qE '[^[:space:]]+\.fix\.md' || echo "F2: noowner: the report names no path ending .fix.md" >> "$BAD"; }
  [ -z "$(launched F2.noinfix.plugin)" ] && { result_of "$TMP/logs/F2.noinfix.plugin.jsonl" | grep -qF 'storyman update' || echo "F2: noinfix: the report does not name storyman update" >> "$BAD"; }
  fail_lines "$BAD"
fi

if wants E1; then
  echo "== case E1: reads outside the plugin, over every plugin run"
  skip E1 "guards reads under its repo root, now the checkout itself (compound-dogfood)"
fi

if [ -n "$(printf '%s' "$LIMITED" | tr -d ' ')" ]; then
  echo "cannot run: an API or usage limit stopped the runs of:$LIMITED— left to run: $LIMITED"
  echo "FAIL: $FAILS failure(s) before the limit"
  exit 2
fi
if [ "$FAILS" -gt 0 ]; then
  echo "FAIL: $FAILS failure(s)"
  exit 1
fi
echo "OK: rb-compound runs as role-skills-build"
exit 0

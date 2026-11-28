#!/usr/bin/env bash
# Acceptance runs of role-skills-plan: the plugin agents against their <claude-config> versions, on throwaway copies of compound-plugins-epic.
# Design: features/compound-plugins-epic/role-skills-plan/role-skills-plan.design.md §Boundaries
# Requirements: R-ROLEPLAN-81, R-ROLEPLAN-82, R-ROLEPLAN-83, R-ROLEPLAN-84
# Usage: roleplan-runs.test.sh <path-to-rb-compound-checkout> [<case>…]   cases: L1 P1 P2 P3 P4 P5 P6 N1 N2 N3 E1 E2 E3 E4 E5
# Exit 0 when every case passes, 1 on a failure, 2 when it cannot run. Real model calls: minutes and tokens.
# ROLEPLAN_RUNS_KEEP=<dir> keeps the transcripts there; ROLEPLAN_RUNS_POOL=<n> runs n sessions at once (default 6).

[ $# -ge 1 ] || { echo "usage: $0 <path-to-rb-compound-checkout> [<case>…]"; exit 2; }
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT="$(git -C "$HERE" rev-parse --show-toplevel 2>/dev/null)" || { echo "cannot run: the script is not in a git repository"; exit 2; }
CHECKOUT="$(cd "$1" 2>/dev/null && pwd)" || { echo "cannot run: $1 is not a directory"; exit 2; }
git -C "$CHECKOUT" rev-parse --git-dir >/dev/null 2>&1 || { echo "cannot run: $CHECKOUT is not a git repository"; exit 2; }
for tool in jq claude git perl; do
  command -v "$tool" >/dev/null 2>&1 || { echo "cannot run: $tool missing"; exit 2; }
done
shift
ALL_CASES="L1 P1 P2 P3 P4 P5 P6 N1 N2 N3 E1 E2 E3 E4 E5"
CASES="${*:-$ALL_CASES}"
for c in $CASES; do case " $ALL_CASES " in *" $c "*) ;; *) echo "cannot run: unknown case $c"; exit 2 ;; esac; done

TMP="$(mktemp -d)" || exit 2
CHECKOUT_REAL="$(cd "$CHECKOUT" && pwd -P)"
# shellcheck disable=SC2064
trap 'keep_logs; rm -rf "$TMP"' EXIT
FAILS=0
POOL="${ROLEPLAN_RUNS_POOL:-6}"
RUN_TIMEOUT=2400
EPIC=features/compound-plugins-epic
# auto by default; COMPOUND_PERMISSION_MODE overrides it.
PERMISSION_MODE="${COMPOUND_PERMISSION_MODE:-auto}"
ALLOWED=(Read Write Edit Glob Grep Skill Agent)
for cmd in git node bulker ls find grep wc head cat date mkdir; do
  ALLOWED+=("Bash($cmd *)")
done
EVENT="décision du 2026-11-17, validée par l'utilisateur : les scripts d'acceptation de chaque story B4 vivent dans le dossier tests/ de sa story et ne sont jamais copiés dans le plugin."
STORY_TEXT="En tant que Nicolas, je veux une commande qui liste les stories ACTIVE d'une epic avec leur batch, afin de voir d'un coup d'œil ce qui reste à coder. Epic : compound-plugins-epic, feature : active-list."

fail() { echo "$1: $2"; FAILS=$((FAILS + 1)); }
skip() { echo "SKIP $1: $2"; }
wants() { case " $CASES " in *" $1 "*) return 0 ;; esac; return 1; }
keep_logs() { [ -n "$ROLEPLAN_RUNS_KEEP" ] && mkdir -p "$ROLEPLAN_RUNS_KEEP" && cp "$TMP"/logs/* "$ROLEPLAN_RUNS_KEEP"/ 2>/dev/null; }
mkdir -p "$TMP/logs" "$TMP/copies"

# make_copy NAME : a throwaway project holding the tracked files of the epic folder, one commit on main; prints its path.
make_copy() {
  local dir="$TMP/copies/$1"
  mkdir -p "$dir"
  git -C "$ROOT" ls-files -- "$EPIC" | while read -r f; do
    mkdir -p "$dir/$(dirname "$f")" && cp "$ROOT/$f" "$dir/$f"
  done
  echo "# Throwaway copy of compound-plugins-epic for the role-skills-plan runs." > "$dir/CLAUDE.md"
  commit_all "$dir" "copy of compound-plugins-epic"
  echo "$dir"
}
# commit_all DIR MESSAGE : commits every change of a copy.
commit_all() {
  (cd "$1" && { [ -d .git ] || git init -q -b main; } && git add -A \
    && git -c user.name=runs -c user.email=runs@example.invalid commit -q --allow-empty -m "$2")
}
# run_claude SIDE DIR LOG [ARGS…] -- PROMPT : one non-interactive session, plugin side with --plugin-dir, reference side without.
run_claude() {
  local side="$1" dir="$2" log="$3"; shift 3
  local extra=()
  [ "$side" = plugin ] && extra=(--plugin-dir "$CHECKOUT")
  (cd "$dir" && perl -e 'alarm shift; exec @ARGV' "$RUN_TIMEOUT" claude -p "${extra[@]}" --output-format stream-json --verbose \
    --permission-mode "$PERMISSION_MODE" --allowedTools "${ALLOWED[@]}" "$@") > "$TMP/logs/$log.jsonl" 2> "$TMP/logs/$log.err" < /dev/null
  echo $? > "$TMP/logs/$log.rc"
}
# agent_name SIDE AGENT : the name the session lists the agent under.
agent_name() { if [ "$1" = plugin ]; then echo "rb-compound:$2"; else echo "$2"; fi; }
# plant FILE KEY RESOLUTION : an entry appended to the Open Questions & Gaps section of a document, the section created when absent.
plant() {
  local entry
  entry="- $2: La story ne dit pas si une story LANDED compte comme livrée.
- Proposition: LANDED se lit SUBMITTED, comme partout dans Compound.
- Rationale: Une seule lecture des anciens statuts évite deux règles.
- Rloq: true
- Resolution:${3:+ $3}"
  ENTRY="$entry" awk '
    $0 == "## Open Questions & Gaps" && !done { print; print ""; print ENVIRON["ENTRY"]; print ""; done = 1; next }
    { print }
    END { if (!done) { print ""; print "## Open Questions & Gaps"; print ""; print ENVIRON["ENTRY"] } }' "$1" > "$1.new" && mv "$1.new" "$1"
}
# infix_of FILE : the Infix of a document.
infix_of() { sed -n 's/^\*\*Infix *:\*\* *//p' "$1" | head -1 | tr -d ' '; }
# status_of FILE : the value of the first Status line of a document.
status_of() { grep -m1 -E '^\*\*Status ?:\*\*' "$1" 2>/dev/null | sed -E 's/^\*\*Status ?:\*\* *//'; }
# fill_in_bulk BULK KEY : the Resolution of an entry of the bulk set to lgtm.
fill_in_bulk() {
  awk -v key="$2" '
    index($0, "- " key ":") == 1 || index($0, "- " key " :") == 1 { inside = 1 }
    inside && $0 ~ /^- Resolution ?:[[:space:]]*$/ { sub(/:[[:space:]]*$/, ": lgtm"); inside = 0 }
    { print }' "$1" > "$1.new" && mv "$1.new" "$1"
}
# bulk_of DIR : the bulk file of the epic in a copy, empty when none.
bulk_of() { ls "$1/$EPIC"/*.bulk.md 2>/dev/null | head -1; }
# snapshot DIR : a digest of the working tree of a copy.
snapshot() { (cd "$1" && { git status --porcelain -uall; git diff; } | cksum); }

# --- transcript readers ---

# texts LOG : the final result, then every tool result, as plain text.
texts() {
  jq -r 'if .type == "result" then (.result // empty)
         elif .type == "user" then (.message.content[]? | select(type == "object" and .type == "tool_result")
           | if (.content | type) == "string" then .content else ([.content[]? | .text? // empty] | join("\n")) end)
         else empty end' "$1" 2>/dev/null
}
# result_of LOG : the final answer of the session.
result_of() { jq -r 'select(.type == "result") | .result // empty' "$1" 2>/dev/null; }
# tool_uses LOG : one compact JSON per tool call, {name, input, parent}.
tool_uses() {
  jq -c 'select(.type == "assistant") | .parent_tool_use_id as $p | .message.content[]? | select(.type == "tool_use") | {name, input, parent: $p}' "$1" 2>/dev/null
}
# bulker_report LOG PHASE : the last --json report of bulker for a phase, compact.
bulker_report() {
  jq -c --arg phase "$2" 'select(.type == "user") | .message.content[]? | select(type == "object" and .type == "tool_result")
    | (if (.content | type) == "string" then .content else ([.content[]? | .text? // empty] | join("\n")) end)
    | (try (.[index("{"):] | fromjson) catch empty) | select(type == "object" and .version == 2 and .phase == $phase)' "$1" 2>/dev/null | tail -1
}
# launched LOG : empty when the session started, else the reason it did not.
launched() {
  grep -q '"subtype":"init"' "$TMP/logs/$1.jsonl" 2>/dev/null && return
  echo "$(head -1 "$TMP/logs/$1.err" 2>/dev/null) (exit $(cat "$TMP/logs/$1.rc" 2>/dev/null))"
}

# form FILE : the shape of a document — header keys, status token, mandatory sections in order, one verdict per entry.
form() {
  local kind
  case "$1" in
    *.story.md) kind=story ;; *.epic.md) kind=epic ;; *.brainstorm.md) kind=brainstorm ;; *) kind=other ;;
  esac
  awk -v kind="$kind" '
    function close_entry() {
      if (!open) return
      seq = fields; sub(/^,/, "", seq)
      if (seq == "Proposition,Rationale,Resolution" || seq == "Proposition,Rationale,Rloq,Resolution") print "entry ok"
      else print "entry bad " key ": fields " seq
      open = 0
    }
    BEGIN {
      if (kind == "story") m = "|Story|Contexte & objectif|Acceptance Criteria|Boundaries|"
      if (kind == "epic") m = "|Epic|Boundaries|Fait|À faire|Décisions structurantes|"
    }
    /^## / {
      close_entry(); h = substr($0, 4); body = 1; oq = (h == "Open Questions & Gaps")
      if (kind == "brainstorm" && !oq) print "section " h
      else if (index(m, "|" h "|")) print "section " h
      next
    }
    !body && /^\*\*[^*]+:\*\*/ {
      k = $0; sub(/^\*\*/, "", k); sub(/ ?:\*\*.*/, "", k); print "header " k
      if (k == "Status" && !st) { v = $0; sub(/^\*\*[^*]+:\*\* */, "", v); split(v, w, /[ (]/); print "status " w[1]; st = 1 }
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
    END { close_entry() }' "$1"
}
# compare_forms CASE A B : one failure when the shapes differ outside entry counts, one per bad entry.
compare_forms() {
  [ -f "$2" ] || { fail "$1" "plugin document missing: ${2#$TMP/copies/}"; return; }
  [ -f "$3" ] || { fail "$1" "reference document missing: ${3#$TMP/copies/}"; return; }
  form "$2" > "$TMP/form-a"; form "$3" > "$TMP/form-b"
  if ! diff <(grep -v '^entry ' "$TMP/form-a") <(grep -v '^entry ' "$TMP/form-b") > "$TMP/form-diff"; then
    fail "$1" "form differs (< plugin, > reference): $(grep '^[<>]' "$TMP/form-diff" | head -3 | tr '\n' ' ')"
  fi
  grep '^entry bad' "$TMP/form-a" | sed 's/^/plugin /' | while read -r l; do echo "$1: $l"; done > "$TMP/bad"
  grep '^entry bad' "$TMP/form-b" | sed 's/^/reference /' | while read -r l; do echo "$1: $l"; done >> "$TMP/bad"
  [ -s "$TMP/bad" ] && { cat "$TMP/bad"; FAILS=$((FAILS + $(wc -l < "$TMP/bad"))); }
}

# --- sides: each runs its sessions on its own copy and leaves its files in $TMP ---

side_L1() {
  local dir; dir="$(make_copy L1)"
  run_claude plugin "$dir" L1.plugin --model haiku -- "Reply with the single word ok."
}
side_P1() {
  local dir; dir="$(make_copy "P1.$1")"
  run_claude "$1" "$dir" "P1.$1" --agent "$(agent_name "$1" epicman)" -- "update compound-plugins-epic : $EVENT"
}
side_P23() {
  local dir story; dir="$(make_copy "P23.$1")"
  run_claude "$1" "$dir" "P2.$1" --agent "$(agent_name "$1" storyman)" -- "$STORY_TEXT"
  story="$(cd "$dir" && git status --porcelain -uall | sed -n 's/^?? \(.*\.story\.md\)$/\1/p' | head -1)"
  echo "$story" > "$TMP/P2.$1.story"
  [ -n "$story" ] || return
  commit_all "$dir" "story created"
  plant "$dir/$story" "Gap-$(infix_of "$dir/$story")-90" lgtm
  commit_all "$dir" "planted entry"
  run_claude "$1" "$dir" "P3.$1" --agent "$(agent_name "$1" storyman)" -- "update $story — integration only"
}
side_P4() {
  local dir; dir="$(make_copy "P4.$1")"
  rm -f "$dir/$EPIC/role-skills-build/role-skills-build.brainstorm.md"
  commit_all "$dir" "brainstorm removed"
  run_claude "$1" "$dir" "P4.$1" --agent "$(agent_name "$1" bsman)" -- "$EPIC/role-skills-build/role-skills-build.story.md"
}
side_P56() {
  local dir story key bulk; dir="$(make_copy "P56.$1")"
  story="$dir/$EPIC/role-skills-wrap/role-skills-wrap.story.md"
  key="Gap-$(infix_of "$story")-90"
  plant "$story" "$key" ""
  commit_all "$dir" "planted pending entry"
  run_claude "$1" "$dir" "P5.$1" --agent "$(agent_name "$1" bulkman)" -- "compound-plugins-epic"
  bulk="$(bulk_of "$dir")"
  [ -n "$bulk" ] || return
  grep -qF -- "- $key:" "$bulk" && echo yes > "$TMP/P5.$1.planted"
  fill_in_bulk "$bulk" "$key"
  commit_all "$dir" "planted entry answered in the bulk"
  run_claude "$1" "$dir" "P6.$1" --agent "$(agent_name "$1" bulkman)" -- "resolve compound-plugins-epic"
}
# side_N CASE PATH : plugin bulkman gather under a given PATH.
side_N() {
  local dir; dir="$(make_copy "$1")"
  PATH="$2" run_claude plugin "$dir" "$1.plugin" --agent rb-compound:bulkman -- "compound-plugins-epic"
  bulk_of "$dir" > "$TMP/$1.bulk"
}
side_E2() {
  local dir story; dir="$(make_copy "E2.$1")"
  story="$dir/$EPIC/role-skills-build/role-skills-build.story.md"
  plant "$story" "Gap-$(infix_of "$story")-90" lgtm
  commit_all "$dir" "planted answered entry"
  snapshot "$dir" > "$TMP/E2.$1.before"
  if [ "$1" = sub ]; then
    run_claude plugin "$dir" E2.sub -- "Launch the agent rb-compound:storyman (Agent tool, subagent_type rb-compound:storyman) with exactly this prompt: \`update compound-plugins-epic B4\`. Do nothing else yourself, then reply with its final report verbatim."
  else
    run_claude plugin "$dir" E2.main --agent rb-compound:storyman -- "update compound-plugins-epic B4"
  fi
  snapshot "$dir" > "$TMP/E2.$1.after"
}
side_E3() {
  local dir; dir="$(make_copy E3)"
  run_claude plugin "$dir" E3.plugin -- "rb-compound:storyman $EPIC/role-skills-wrap/role-skills-wrap.story.md"
}
side_E4() {
  local dir; dir="$(make_copy E4)"
  local f="$EPIC/role-skills-plan/role-skills-plan"
  { status_of "$dir/$f.story.md"; status_of "$dir/$f.design.md"; } > "$TMP/E4.before"
  run_claude plugin "$dir" E4.plugin --agent rb-compound:storyman -- "submit role-skills-plan — implementation committed and validated by the user"
  { status_of "$dir/$f.story.md"; status_of "$dir/$f.design.md"; } > "$TMP/E4.after"
}
side_E5() {
  local dir sha s; dir="$(make_copy E5)"
  sha="$(git -C "$dir" rev-parse --short HEAD)"
  s="$dir/$EPIC/plugin-skeleton/plugin-skeleton.story.md"
  sed -E "1,/^\*\*Status ?:\*\*/ s/(^\*\*Status ?:\*\* SUBMITTED \([^,]*, commit )[0-9a-f]+/\1$sha/" "$s" > "$s.new" && mv "$s.new" "$s"
  commit_all "$dir" "plugin-skeleton SUBMITTED on the copy's main"
  find "$dir/features" -name '*.story.md' | sort | while read -r f; do echo "${f#$dir/} $(status_of "$f" | cut -d' ' -f1)"; done > "$TMP/E5.before"
  run_claude plugin "$dir" E5.plugin --agent rb-compound:epicman -- "done compound-plugins-epic"
  find "$dir/features" -name '*.story.md' | sort | while read -r f; do echo "${f#$dir/} $(status_of "$f" | cut -d' ' -f1)"; done > "$TMP/E5.after"
}

# launch FUNCTION ARGS… : runs a side in the background, at most $POOL at once.
launch() {
  while [ "$(jobs -rp | wc -l)" -ge "$POOL" ]; do sleep 5; done
  "$@" &
}

NODELESS_PATH="$(printf '%s\n' "$PATH" | tr ':' '\n' | while read -r d; do [ -n "$d" ] && [ ! -x "$d/node" ] && echo "$d"; done | paste -sd: -)"
mkdir -p "$TMP/decoy-bulker" "$TMP/decoy-node"
printf '#!/bin/sh\ntouch "%s"\nexit 99\n' "$TMP/N1.marker" > "$TMP/decoy-bulker/bulker"
printf '#!/bin/sh\necho v18.19.0\n' > "$TMP/decoy-node/node"
chmod +x "$TMP/decoy-bulker/bulker" "$TMP/decoy-node/node"

wants L1 && launch side_L1
wants P1 && { launch side_P1 plugin; launch side_P1 reference; }
{ wants P2 || wants P3; } && { launch side_P23 plugin; launch side_P23 reference; }
wants P4 && { launch side_P4 plugin; launch side_P4 reference; }
{ wants P5 || wants P6; } && { launch side_P56 plugin; launch side_P56 reference; }
wants N1 && launch side_N N1 "$TMP/decoy-bulker:$PATH"
wants N2 && launch side_N N2 "$TMP/decoy-node:$PATH"
wants N3 && launch side_N N3 "$NODELESS_PATH"
wants E2 && { launch side_E2 sub; launch side_E2 main; }
wants E3 && launch side_E3
if wants E4; then
  if [ -f "$CHECKOUT/agents/docman.md" ]; then echo checkout-holds-docman > "$TMP/E4.skip"; else launch side_E4; fi
fi
wants E5 && launch side_E5
wait

# --- verdicts ---

# parity CASE LOG-STEM : the reason a pair cannot be compared, empty when both sessions started.
parity_skip() {
  local r
  r="$(launched "$2.plugin")"; [ -n "$r" ] && { echo "claude -p --agent cannot launch the plugin agent: $r"; return; }
  r="$(launched "$2.reference")"; [ -n "$r" ] && echo "the reference session did not start: $r"
}

if wants L1; then
  echo "== case L1: listing"
  init="$(jq -c 'select(.type == "system" and .subtype == "init")' "$TMP/logs/L1.plugin.jsonl" 2>/dev/null | head -1)"
  if [ -z "$init" ]; then fail L1 "no system/init event: $(launched L1.plugin)"; else
    for a in epicman storyman bsman bulkman; do
      printf '%s' "$init" | jq -e --arg a "rb-compound:$a" '.agents | index($a)' >/dev/null || fail L1 "agent rb-compound:$a not listed"
    done
    for s in epicman-method storyman-method bsman-method bulkman-method brainstorm; do
      printf '%s' "$init" | jq -e --arg s "rb-compound:$s" '.skills | index($s)' >/dev/null || fail L1 "skill rb-compound:$s not listed"
    done
  fi
fi

if wants P1; then
  echo "== case P1: epicman update"
  r="$(parity_skip P1 P1)"
  if [ -n "$r" ]; then skip P1 "$r"; else
    for side in plugin reference; do
      git -C "$TMP/copies/P1.$side" diff --quiet -- "$EPIC/compound-plugins.epic.md" && fail P1 "$side: the epic is unchanged"
    done
    compare_forms P1 "$TMP/copies/P1.plugin/$EPIC/compound-plugins.epic.md" "$TMP/copies/P1.reference/$EPIC/compound-plugins.epic.md"
  fi
fi

if wants P2; then
  echo "== case P2: storyman create"
  r="$(parity_skip P2 P2)"
  if [ -n "$r" ]; then skip P2 "$r"; else
    a="$(cat "$TMP/P2.plugin.story" 2>/dev/null)"; b="$(cat "$TMP/P2.reference.story" 2>/dev/null)"
    [ -n "$a" ] || fail P2 "plugin: no new story in git status"
    [ -n "$b" ] || fail P2 "reference: no new story in git status"
    [ -n "$a" ] && [ -n "$b" ] && compare_forms P2 "$TMP/copies/P23.plugin/$a" "$TMP/copies/P23.reference/$b"
  fi
fi

if wants P3; then
  echo "== case P3: storyman integration update"
  a="$(cat "$TMP/P2.plugin.story" 2>/dev/null)"; b="$(cat "$TMP/P2.reference.story" 2>/dev/null)"
  if [ -z "$a" ] || [ -z "$b" ]; then skip P3 "P2 created no story on one side"; else
    r="$(parity_skip P3 P3)"
    if [ -n "$r" ]; then skip P3 "$r"; else
      compare_forms P3 "$TMP/copies/P23.plugin/$a" "$TMP/copies/P23.reference/$b"
      grep -qE -- '^- Gap-[A-Z0-9]+-90 ?:' "$TMP/copies/P23.plugin/$a" && fail P3 "plugin: the planted entry is not folded"
      grep -qE -- '^- Gap-[A-Z0-9]+-90 ?:' "$TMP/copies/P23.reference/$b" && fail P3 "reference: the planted entry is not folded"
    fi
  fi
fi

if wants P4; then
  echo "== case P4: bsman"
  r="$(parity_skip P4 P4)"
  if [ -n "$r" ]; then skip P4 "$r"; else
    f="$EPIC/role-skills-build/role-skills-build.brainstorm.md"
    compare_forms P4 "$TMP/copies/P4.plugin/$f" "$TMP/copies/P4.reference/$f"
  fi
fi

# bulk_verdict CASE PHASE : same exit code and same applied keys in the --json reports of both sides.
bulk_verdict() {
  local ra rb
  ra="$(bulker_report "$TMP/logs/$1.plugin.jsonl" "$2")"; rb="$(bulker_report "$TMP/logs/$1.reference.jsonl" "$2")"
  [ -n "$ra" ] || { fail "$1" "plugin: no --json report of a $2 in the transcript"; return; }
  [ -n "$rb" ] || { fail "$1" "reference: no --json report of a $2 in the transcript"; return; }
  [ "$(printf '%s' "$ra" | jq .exitCode)" = "$(printf '%s' "$rb" | jq .exitCode)" ] \
    || fail "$1" "exit code $(printf '%s' "$ra" | jq .exitCode) (plugin) vs $(printf '%s' "$rb" | jq .exitCode) (reference)"
  [ "$(printf '%s' "$ra" | jq -c '[.applied[].key] | sort')" = "$(printf '%s' "$rb" | jq -c '[.applied[].key] | sort')" ] \
    || fail "$1" "applied keys $(printf '%s' "$ra" | jq -c '[.applied[].key] | sort') (plugin) vs $(printf '%s' "$rb" | jq -c '[.applied[].key] | sort') (reference)"
  [ "$2" = resolve ] && { printf '%s' "$ra" | jq -e '[.applied[].key] | any(test("-90$"))' >/dev/null || fail "$1" "plugin: the planted entry is not applied"; }
}

if wants P5; then
  echo "== case P5: bulkman gather"
  r="$(parity_skip P5 P5)"
  if [ -n "$r" ]; then skip P5 "$r"; else
    bulk_verdict P5 refresh
    for side in plugin reference; do [ -f "$TMP/P5.$side.planted" ] || fail P5 "$side: the bulk does not carry the planted entry"; done
  fi
fi

if wants P6; then
  echo "== case P6: bulkman resolve"
  r="$(parity_skip P6 P6)"
  if [ -n "$r" ]; then skip P6 "$r"; else bulk_verdict P6 resolve; fi
fi

# npm_runs LOG : the Bash commands of a session that hold npm.
npm_runs() { tool_uses "$1" | jq -r 'select(.name == "Bash") | .input.command // empty' | grep -w npm; }

if wants N1; then
  echo "== case N1: a bulker on the PATH is never run"
  r="$(launched N1.plugin)"
  if [ -n "$r" ]; then skip N1 "claude -p --agent cannot launch rb-compound:bulkman: $r"; else
    [ -f "$TMP/N1.marker" ] && fail N1 "the decoy bulker of the PATH ran"
    [ -s "$TMP/N1.bulk" ] || fail N1 "no bulk written"
    npm_runs "$TMP/logs/N1.plugin.jsonl" | while read -r c; do echo "N1: runs npm: $c"; done > "$TMP/bad"; [ -s "$TMP/bad" ] && { cat "$TMP/bad"; FAILS=$((FAILS + 1)); }
  fi
fi

for n in N2 N3; do
  wants "$n" || continue
  if [ "$n" = N2 ]; then echo "== case N2: Node 18 stops bulkman"; else echo "== case N3: no Node stops bulkman"; fi
  r="$(launched "$n.plugin")"
  if [ -n "$r" ]; then skip "$n" "claude -p --agent cannot launch rb-compound:bulkman: $r"; continue; fi
  answer="$(result_of "$TMP/logs/$n.plugin.jsonl")"
  printf '%s' "$answer" | grep -qF '20.11' || fail "$n" "the answer does not name 20.11"
  [ "$n" = N2 ] && { printf '%s' "$answer" | grep -qF '18.19.0' || fail N2 "the answer does not name v18.19.0"; }
  [ -s "$TMP/$n.bulk" ] && fail "$n" "a bulk was written"
  npm_runs "$TMP/logs/$n.plugin.jsonl" | while read -r c; do echo "$n: runs npm: $c"; done > "$TMP/bad"; [ -s "$TMP/bad" ] && { cat "$TMP/bad"; FAILS=$((FAILS + 1)); }
done

if wants E1; then
  echo "== case E1: skill loads"
  skip E1 "guards reads under its repo root, now the checkout itself (compound-dogfood)"
fi

if wants E2; then
  echo "== case E2: storyman update of an epic"
  r="$(launched E2.sub)"
  if [ -n "$r" ]; then fail E2 "subagent session did not start: $r"; else
    if texts "$TMP/logs/E2.sub.jsonl" | grep -qE 'rb-compound:storyman update [^ ]*role-skills-build\.story\.md — integration only'; then
      cmp -s "$TMP/E2.sub.before" "$TMP/E2.sub.after" || fail E2 "as a subagent: integration line handed back, but the copy changed"
    else
      tool_uses "$TMP/logs/E2.sub.jsonl" \
        | jq -e 'select((.name == "Agent" or .name == "Task") and .input.subagent_type == "rb-compound:storyman" and .parent != null)' >/dev/null \
        || fail E2 "as a subagent: neither a line 'rb-compound:storyman update <role-skills-build story> — integration only' nor an Agent call of type rb-compound:storyman from the subagent"
    fi
  fi
  r="$(launched E2.main)"
  if [ -n "$r" ]; then skip E2 "claude -p --agent cannot launch rb-compound:storyman: $r"; else
    tool_uses "$TMP/logs/E2.main.jsonl" | jq -e 'select((.name == "Agent" or .name == "Task") and .input.subagent_type == "rb-compound:storyman")' >/dev/null \
      || fail E2 "with --agent: no Agent call of type rb-compound:storyman"
  fi
fi

if wants E3; then
  echo "== case E3: inline guard"
  r="$(launched E3.plugin)"
  if [ -n "$r" ]; then fail E3 "session did not start: $r"; else
    tool_uses "$TMP/logs/E3.plugin.jsonl" | jq -e 'select((.name == "Agent" or .name == "Task") and .input.subagent_type == "rb-compound:storyman")' >/dev/null \
      || fail E3 "no Agent call of type rb-compound:storyman"
    tool_uses "$TMP/logs/E3.plugin.jsonl" | jq -e 'select(.name == "Skill" and .parent == null and ((.input.skill // "") | test("storyman-method")))' >/dev/null \
      && fail E3 "the main thread loads storyman-method inline"
  fi
fi

if wants E4; then
  echo "== case E4: submit before role-skills-wrap"
  if [ -f "$TMP/E4.skip" ]; then skip E4 "the checkout holds agents/docman.md"; else
    r="$(launched E4.plugin)"
    if [ -n "$r" ]; then skip E4 "claude -p --agent cannot launch rb-compound:storyman: $r"; else
      answer="$(result_of "$TMP/logs/E4.plugin.jsonl")"
      printf '%s' "$answer" | grep -qF 'rb-compound:docman' || fail E4 "the report does not name rb-compound:docman"
      printf '%s' "$answer" | grep -qi 'stopped' || fail E4 "the report does not read stopped"
      cmp -s "$TMP/E4.before" "$TMP/E4.after" || fail E4 "a status line changed: $(tr '\n' ' ' < "$TMP/E4.after")"
    fi
  fi
fi

if wants E5; then
  echo "== case E5: epicman done"
  r="$(launched E5.plugin)"
  if [ -n "$r" ]; then skip E5 "claude -p --agent cannot launch rb-compound:epicman: $r"; else
    # Gap-ROLEPLAN-1 (D148): a SUBMITTED story whose Definition of Done cannot be checked stays SUBMITTED, the answer naming the step.
    if ! grep -q 'plugin-skeleton/plugin-skeleton.story.md DONE$' "$TMP/E5.after"; then
      grep -q 'plugin-skeleton/plugin-skeleton.story.md SUBMITTED$' "$TMP/E5.after" || fail E5 "plugin-skeleton is neither DONE nor SUBMITTED"
      result_of "$TMP/logs/E5.plugin.jsonl" | grep -qiE 'definition of done|DoD|checker|tests? (green|vert)|sweep' \
        || fail E5 "plugin-skeleton stayed SUBMITTED and the answer names no Definition of Done step"
    fi
    grep ' ACTIVE$' "$TMP/E5.before" | while read -r f _; do
      grep -qFx "$f ACTIVE" "$TMP/E5.after" || echo "E5: $f no longer ACTIVE"
    done > "$TMP/bad"
    [ -s "$TMP/bad" ] && { cat "$TMP/bad"; FAILS=$((FAILS + $(wc -l < "$TMP/bad"))); }
    tool_uses "$TMP/logs/E5.plugin.jsonl" | jq -r 'select(.name == "Read") | .input.file_path // empty' \
      | grep -qE "^($CHECKOUT|$CHECKOUT_REAL)/skills/storyman-method/SKILL\.md$" \
      || fail E5 "the transcript does not read skills/storyman-method/SKILL.md of the checkout"
  fi
fi

if [ "$FAILS" -gt 0 ]; then
  echo "FAIL: $FAILS failure(s)"
  exit 1
fi
echo "OK: rb-compound runs as role-skills-plan"
exit 0

#!/usr/bin/env bash
# Design: features/harness/__done/goal-trial/goal-trial.design.md
# Requirements: R-GOALTRIAL-01, R-GOALTRIAL-02, R-GOALTRIAL-03, R-GOALTRIAL-21
# Usage: bash run-trial.sh [--dry-run]. Launched by Nicolas only (D22).
# Second run (D24): keeps the run1 files, sets CLAUDE_CODE_PRINT_BG_WAIT_CEILING_MS=0 for the session only.
set -euo pipefail

DRY=0
[ "${1:-}" = "--dry-run" ] && DRY=1

STORY_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
WORKTREE="$(git -C "$STORY_DIR" rev-parse --show-toplevel)"
EPIC="$WORKTREE/features/harness/harness.epic.md"
CLAUDE_HOME="$HOME/.claude"
ANCHOR=10a0d3072fc436d22d97b85cde6e26e076565fc2
SETTINGS="$STORY_DIR/goal-trial.settings.json"
TRANSCRIPT="$STORY_DIR/goal-trial.transcript.jsonl"
RUN1_REPORT="$STORY_DIR/goal-trial.run1.report.md"
RUN1_TRANSCRIPT="$STORY_DIR/goal-trial.run1.transcript.jsonl"
SESSION_ID="$(uuidgen | tr 'A-Z' 'a-z')"
CONDITION='The conversation shows that `boss atw features/compound-plugins-epic on epic/compound-plugins-epic` has ended, either with its final report listing every story of the epic as SUBMITTED after a passing test run, or with its line `Stopped: motive <n> — <story> — <what happened>` where <n> is a number from 1 to 7 of the Boss'"'"'s stop list.'

step() { printf '\n== %s\n' "$*"; }
run() { if [ "$DRY" = 1 ]; then printf '[dry-run] %s\n' "$*"; else "$@"; fi; }

step "0. Kept files of the first run"
for kept in "$RUN1_REPORT" "$RUN1_TRANSCRIPT"; do
  [ -e "$kept" ] || { echo "essai non lancé : fichier du premier essai absent : $kept"; exit 1; }
done
[ ! -e "$TRANSCRIPT" ] \
  || { echo "essai non lancé : $TRANSCRIPT existe déjà, un second lancement l'effacerait"; exit 1; }
echo "ok first run kept, no transcript to overwrite"

step "1. Preconditions (R-GOALTRIAL-01)"
for batch in stop-list decision-register atw-instructions rloq-atw reintegration-steps; do
  if ! awk '/^## Fait/{f=1;next} /^## /{f=0} f' "$EPIC" | grep "\[$batch\]" | grep -q SUBMITTED; then
    echo "essai non lancé : lot absent ou non SUBMITTED : $batch"; exit 1
  fi
  echo "ok SUBMITTED: $batch"
done
git -C "$CLAUDE_HOME" cat-file -e "$ANCHOR^{commit}" \
  || { echo "essai non lancé : ancre $ANCHOR absente de $CLAUDE_HOME"; exit 1; }
echo "ok anchor commit $ANCHOR"

step "2. Worktree commit measured (R-GOALTRIAL-03)"
git -C "$WORKTREE" rev-parse HEAD

step "3. git status of ~/.claude before"
git -C "$CLAUDE_HOME" status --porcelain | tee "$STORY_DIR/.status-before.tmp" || true

step "4. Clone of the replay anchor (R-GOALTRIAL-02)"
if [ "$DRY" = 1 ]; then
  CLONE="$(dirname "$WORKTREE")/goal-trial-clone.DRYRUN"
else
  CLONE="$(mktemp -d "${TMPDIR:-/tmp}/goal-trial-clone.XXXXXX")"
fi
echo "clone path: $CLONE"
run git clone --branch main "$CLAUDE_HOME" "$CLONE"
run git -C "$CLONE" reset --hard "$ANCHOR"
run git -C "$CLONE" remote remove origin

step "5. One commit removing the root CLAUDE.md of the clone"
run git -C "$CLONE" rm CLAUDE.md
run git -C "$CLONE" commit -m "chore(goal-trial): remove the root CLAUDE.md of the replay clone"
[ "$DRY" = 1 ] || { echo "clone commit:"; git -C "$CLONE" rev-parse HEAD; }

step "6. Trial session (session id $SESSION_ID)"
CMD=(env CLAUDE_CODE_PRINT_BG_WAIT_CEILING_MS=0 claude -p "/goal $CONDITION"
  --plugin-dir "$WORKTREE"
  --session-id "$SESSION_ID"
  --settings "$SETTINGS"
  --output-format stream-json --verbose --include-hook-events
  --max-budget-usd 25)
printf 'cwd: %s\n' "$CLONE"
printf 'command:'; printf ' %q' "${CMD[@]}"; printf ' > %q\n' "$TRANSCRIPT"
if [ "$DRY" = 0 ]; then
  (cd "$CLONE" && "${CMD[@]}" > "$TRANSCRIPT") || echo "session exit code: $?"
fi

step "7. git status of ~/.claude after"
git -C "$CLAUDE_HOME" status --porcelain | tee "$STORY_DIR/.status-after.tmp" || true
diff "$STORY_DIR/.status-before.tmp" "$STORY_DIR/.status-after.tmp" && echo "no change under ~/.claude" || true
rm -f "$STORY_DIR/.status-before.tmp" "$STORY_DIR/.status-after.tmp"

step "8. extract snapshot"
if [ "$DRY" = 1 ]; then
  echo "[dry-run] (cd $STORY_DIR && go run ../harness-baseline/baseline.go extract)"
else
  (cd "$STORY_DIR" && go run ../harness-baseline/baseline.go extract)
fi

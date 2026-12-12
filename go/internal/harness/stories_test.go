package harness

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// Scenario of reference: epic "e" holds the stories a, b, c under features/e/<slug>/.
// Stories are written with a status and a dependsOn; the run is launched on the epic or on one story.

func storyDoc(status, dependsOn string) string {
	text := "---\nlastUpdate: 2026-12-01\nfeature: x\ninfix: X\nstatus: " + status + "\n"
	if dependsOn != "" {
		text += "dependsOn: " + dependsOn + "\n"
	}
	return text + "---\n\n# Story\n"
}

// putStory writes features/<dir>/<slug>/<slug>.story.md.
func putStory(t *testing.T, root, dir, slug, status, dependsOn string) {
	t.Helper()
	folder := filepath.Join(root, "features", filepath.FromSlash(dir), slug)
	mkdirs(t, folder)
	putFile(t, folder, slug+".story.md", storyDoc(status, dependsOn))
}

func putEpic(t *testing.T, root, slug string) {
	t.Helper()
	folder := filepath.Join(root, "features", slug)
	mkdirs(t, folder)
	putFile(t, folder, slug+".epic.md", "---\nlastUpdate: 2026-12-01\nepic: "+slug+"\ninfix: E\nversion: MVP\n---\n\n# Epic\n")
}

func storyRuns(t *testing.T, s StateStore) []StoryRun {
	t.Helper()
	st, err := s.Read()
	if err != nil {
		t.Fatal(err)
	}
	return st.Stories
}

func statusOf(runs []StoryRun) map[string]StoryStatus {
	out := map[string]StoryStatus{}
	for _, r := range runs {
		out[r.Story] = r.Status
	}
	return out
}

func causeOf(runs []StoryRun, story string) string {
	for _, r := range runs {
		if r.Story == story {
			return r.Cause
		}
	}
	return "?"
}

func epicRepo(t *testing.T) (*store, string) {
	t.Helper()
	s, dir := openRepo(t)
	putEpic(t, dir, "e")
	return s, dir
}

func TestEpicTargetListsActiveAndReadyStoriesInDiscoveryOrder(t *testing.T) {
	s, dir := epicRepo(t)
	putStory(t, dir, "e", "a", "ACTIVE", "")
	putStory(t, dir, "e", "b", "READY", "a")
	putStory(t, dir, "e", "c", "SUBMITTED", "")
	putStory(t, dir, "e", "d", "DONE", "")
	putStory(t, dir, "e", "draft", "WIP", "")
	putStory(t, dir, "e/__done", "old", "ACTIVE", "")
	putStory(t, dir, "e/__cancelled", "abandoned", "ACTIVE", "")
	putStory(t, dir, "e/__future", "later", "ACTIVE", "")
	putStory(t, dir, "e/__chore", "chore", "ACTIVE", "")
	putStory(t, dir, "other", "elsewhere", "ACTIVE", "")
	if l := launch(t, s, ATW, "e", false); l.Outcome != Fresh {
		t.Fatalf("got %+v", l)
	}
	got := storyRuns(t, s)
	want := []StoryRun{
		{Story: "a", DependsOn: []string{}, Status: StoryRunning},
		{Story: "b", DependsOn: []string{"a"}, Status: StoryRunning},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v", got)
	}
	if st, _ := s.Read(); st.Version != schemaVersion || st.Target != "e" {
		t.Fatalf("got %+v", st)
	}
}

func TestStoryTargetIsTheOnlyStoryOfTheRun(t *testing.T) {
	s, dir := epicRepo(t)
	putStory(t, dir, "e", "a", "ACTIVE", "")
	putStory(t, dir, "e", "b", "ACTIVE", "")
	launch(t, s, ATW, "b", false)
	if got := storyRuns(t, s); len(got) != 1 || got[0].Story != "b" {
		t.Fatalf("got %+v", got)
	}
}

func TestTargetLookupRefusals(t *testing.T) {
	s, dir := epicRepo(t)
	putStory(t, dir, "e", "a", "ACTIVE", "")
	putStory(t, dir, "e", "both", "ACTIVE", "")
	putEpic(t, dir, "both")
	putStory(t, dir, "e/__done", "archived", "DONE", "")
	putStory(t, dir, "e/__cancelled", "abandoned", "ACTIVE", "")
	for name, c := range map[string]struct {
		req    LaunchRequest
		reason string
	}{
		"unknown":        {LaunchRequest{Preset: ATW, Target: "nope"}, "no story or epic nope"},
		"empty":          {LaunchRequest{Preset: ATW}, "required"},
		"story and epic": {LaunchRequest{Preset: ATW, Target: "both"}, "both is a story and an epic"},
		"archived":       {LaunchRequest{Preset: ATW, Target: "archived"}, "no story or epic archived"},
		"cancelled":      {LaunchRequest{Preset: ATW, Target: "abandoned"}, "no story or epic abandoned"},
		"pmf on a story": {LaunchRequest{Preset: PMF, Target: "a"}, "pmf runs an epic"},
		"pmf on both":    {LaunchRequest{Preset: PMF, Target: "both"}, "both is a story and an epic"},
		"pmf unknown":    {LaunchRequest{Preset: PMF, Target: "nope"}, "no story or epic nope"},
		"unknown preset": {LaunchRequest{Preset: "x", Target: "e"}, "must be atw or pmf"},
	} {
		_, err := s.Launch(c.req)
		var fe *FieldError
		if !errors.As(err, &fe) || !strings.Contains(fe.Reason, c.reason) {
			t.Errorf("%s: got %v", name, err)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, StateFile)); err == nil {
		t.Error("a refusal wrote")
	}
}

func TestStateFileHoldingBatchIsRefusedUntilReset(t *testing.T) {
	s, dir := epicRepo(t)
	putStory(t, dir, "e", "a", "ACTIVE", "")
	putFile(t, dir, StateFile, `{"version":2,"presets":["atw"],"batch":"B1"}`)
	_, err := s.Launch(LaunchRequest{Preset: ATW, Target: "e"})
	var fe *FieldError
	if !errors.As(err, &fe) || fe.Field != "batch" {
		t.Fatalf("got %v", err)
	}
	if l := launch(t, s, ATW, "e", true); l.Outcome != Reset {
		t.Fatalf("got %+v", l)
	}
	if st, err := s.Read(); err != nil || st.Target != "e" || len(st.Stories) != 1 {
		t.Fatalf("got %+v %v", st, err)
	}
}

func TestResumeKeepsStoryStatusesAndAnotherTargetReplaces(t *testing.T) {
	s, dir := epicRepo(t)
	putStory(t, dir, "e", "a", "ACTIVE", "")
	putStory(t, dir, "e", "b", "ACTIVE", "a")
	putStory(t, dir, "e", "c", "ACTIVE", "")
	launch(t, s, ATW, "e", false)
	if err := s.StopStory("a", Stop{UndelegatedOutsideEffect, "pr"}); err == nil {
		t.Fatal("motive 3 is not a story stop")
	}
	if err := s.StopStory("a", Stop{BrokenPlan, "one story"}); err != nil {
		t.Fatal(err)
	}
	if err := s.Stop(Stop{UndelegatedOutsideEffect, "pr"}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Bump(HookRelaunches); err != nil {
		t.Fatal(err)
	}
	if l := launch(t, s, ATW, "e", false); l.Outcome != Resumed {
		t.Fatalf("got %+v", l)
	}
	st, _ := s.Read()
	if st.Stop != nil || st.Counters.HookRelaunches != 1 {
		t.Fatalf("run stop and counters: %+v", st)
	}
	if got := statusOf(st.Stories); got["a"] != StoryStopped || got["b"] != StorySkipped || got["c"] != StoryRunning {
		t.Fatalf("got %+v", st.Stories)
	}
	if st.Stories[0].Stop == nil || st.Stories[0].Stop.Motive != BrokenPlan {
		t.Fatalf("a stop lost: %+v", st.Stories[0])
	}
	l := launch(t, s, ATW, "c", false)
	if l.Outcome != Replaced || l.OldTarget != "e" {
		t.Fatalf("got %+v", l)
	}
	if got := storyRuns(t, s); len(got) != 1 || got[0].Story != "c" || got[0].Status != StoryRunning {
		t.Fatalf("got %+v", got)
	}
}

func TestResetRedoesNothingSubmittedAndClearsStops(t *testing.T) {
	s, dir := epicRepo(t)
	putStory(t, dir, "e", "a", "ACTIVE", "")
	putStory(t, dir, "e", "b", "ACTIVE", "")
	launch(t, s, ATW, "e", false)
	_ = s.StopStory("a", Stop{BrokenPlan, "x"})
	putStory(t, dir, "e", "b", "SUBMITTED", "")
	launch(t, s, ATW, "e", true)
	got := statusOf(storyRuns(t, s))
	if got["a"] != StoryRunning || len(got) != 1 {
		t.Fatalf("submitted b is not part of a fresh run, a runs again: %+v", got)
	}
}

func TestSyncAddsStoriesWrittenDuringTheRunAndReadsSubmittedFromTheFiles(t *testing.T) {
	s, dir := epicRepo(t)
	putStory(t, dir, "e", "a", "ACTIVE", "")
	putStory(t, dir, "e", "b", "ACTIVE", "")
	putStory(t, dir, "e", "c", "ACTIVE", "")
	putStory(t, dir, "e", "d", "ACTIVE", "")
	launch(t, s, ATW, "e", false)
	putStory(t, dir, "e", "a", "SUBMITTED", "")
	putStory(t, dir, "e", "b", "LANDED", "")
	putStory(t, dir, "e", "c", "DONE", "")
	if err := os.RemoveAll(filepath.Join(dir, "features", "e", "d")); err != nil {
		t.Fatal(err)
	}
	putStory(t, dir, "e/__done", "d", "DONE", "")
	putStory(t, dir, "e", "new", "ACTIVE", "a")
	st, err := s.Sync()
	if err != nil {
		t.Fatal(err)
	}
	got := statusOf(st.Stories)
	for _, name := range []string{"a", "b", "c", "d"} {
		if got[name] != StorySubmitted {
			t.Errorf("%s: %s", name, got[name])
		}
	}
	if got["new"] != StoryRunning || st.Stories[len(st.Stories)-1].Story != "new" {
		t.Errorf("new story: %+v", st.Stories)
	}
	if disk, _ := s.Read(); !reflect.DeepEqual(disk, st) {
		t.Errorf("Sync must write what it returns")
	}
}

func TestSyncReadsTheLegacyStatusMarker(t *testing.T) {
	s, dir := epicRepo(t)
	putStory(t, dir, "e", "a", "ACTIVE", "")
	launch(t, s, ATW, "e", false)
	putFile(t, filepath.Join(dir, "features", "e", "a"), "a.story.md", "# Story\n\n**Status :** SUBMITTED (2026-11-01)\n")
	st, _ := s.Sync()
	if st.Stories[0].Status != StorySubmitted {
		t.Fatalf("got %+v", st.Stories)
	}
}

func TestSyncWithoutAStateFileIsAbsent(t *testing.T) {
	s, _ := epicRepo(t)
	if _, err := s.Sync(); !errors.Is(err, ErrAbsent) {
		t.Fatalf("got %v", err)
	}
}

func TestSyncStopsAStoryWithAnUnknownDependency(t *testing.T) {
	s, dir := epicRepo(t)
	putStory(t, dir, "e", "a", "ACTIVE", "ghost")
	putStory(t, dir, "e", "b", "ACTIVE", "")
	putStory(t, dir, "e", "twin", "SUBMITTED", "")
	putStory(t, dir, "elsewhere", "twin", "SUBMITTED", "")
	putStory(t, dir, "e", "c", "ACTIVE", "twin")
	launch(t, s, ATW, "e", false)
	st, _ := s.Sync()
	if st.Stories[0].Status != StoryStopped || st.Stories[0].Stop == nil ||
		st.Stories[0].Stop.Motive != BrokenPlan || st.Stories[0].Stop.Detail != "dependsOn unknown: ghost" {
		t.Fatalf("a: %+v", st.Stories[0])
	}
	if got := statusOf(st.Stories); got["b"] != StoryRunning {
		t.Errorf("b: %+v", got)
	}
	if c := st.Stories[2]; c.Status != StoryStopped || c.Stop.Detail != "dependsOn unknown: twin" {
		t.Errorf("c: %+v", c)
	}
}

func TestSyncKnowsACancelledStoryAsADependency(t *testing.T) {
	s, dir := epicRepo(t)
	putStory(t, dir, "e/__cancelled", "gone", "cancelled", "")
	putStory(t, dir, "e", "a", "ACTIVE", "gone")
	launch(t, s, ATW, "e", false)
	st, _ := s.Sync()
	if st.Stories[0].Stop != nil {
		t.Fatalf("a: %+v", st.Stories[0])
	}
}

func TestSyncStopsEachStoryOfACycleAndASelfDependency(t *testing.T) {
	s, dir := epicRepo(t)
	putStory(t, dir, "e", "self", "ACTIVE", "self")
	putStory(t, dir, "e", "x", "ACTIVE", "y")
	putStory(t, dir, "e", "y", "ACTIVE", "x")
	putStory(t, dir, "e", "z", "ACTIVE", "x")
	putStory(t, dir, "e", "free", "ACTIVE", "")
	launch(t, s, ATW, "e", false)
	st, _ := s.Sync()
	got := statusOf(st.Stories)
	for _, name := range []string{"self", "x", "y"} {
		if got[name] != StoryStopped {
			t.Errorf("%s: %s", name, got[name])
		}
	}
	if got["z"] != StorySkipped || causeOf(st.Stories, "z") != "x" || got["free"] != StoryRunning {
		t.Errorf("got %+v", st.Stories)
	}
	for _, r := range st.Stories {
		if r.Story == "x" && !strings.HasPrefix(r.Stop.Detail, "dependsOn cycle: ") {
			t.Errorf("x: %+v", r.Stop)
		}
		if r.Story == "self" && r.Stop.Motive != BrokenPlan {
			t.Errorf("self: %+v", r.Stop)
		}
	}
}

func TestSkippedFollowsTheRootCause(t *testing.T) {
	s, dir := epicRepo(t)
	putStory(t, dir, "e", "a", "ACTIVE", "")
	putStory(t, dir, "e", "b", "ACTIVE", "a, c")
	putStory(t, dir, "e", "c", "SUBMITTED", "")
	putStory(t, dir, "e", "d", "ACTIVE", "b")
	putStory(t, dir, "e", "f", "ACTIVE", "")
	launch(t, s, ATW, "e", false)
	if err := s.StopStory("a", Stop{BrokenPlan, "x"}); err != nil {
		t.Fatal(err)
	}
	st, _ := s.Read()
	got := statusOf(st.Stories)
	if got["a"] != StoryStopped || got["b"] != StorySkipped || got["d"] != StorySkipped || got["f"] != StoryRunning {
		t.Fatalf("got %+v", st.Stories)
	}
	if causeOf(st.Stories, "b") != "a" || causeOf(st.Stories, "d") != "a" {
		t.Errorf("causes %+v", st.Stories)
	}
	for _, r := range st.Stories {
		if (r.Story == "a") != (r.Stop != nil) || (r.Story == "b" || r.Story == "d") != (r.Cause != "") {
			t.Errorf("stop and cause only where they belong: %+v", r)
		}
	}
}

func TestDependencyOutsideTheRunSkipsWithoutStopping(t *testing.T) {
	s, dir := epicRepo(t)
	putStory(t, dir, "other", "far", "ACTIVE", "")
	putStory(t, dir, "e", "a", "ACTIVE", "far")
	putStory(t, dir, "e", "b", "ACTIVE", "")
	launch(t, s, ATW, "e", false)
	st, _ := s.Read()
	if got := statusOf(st.Stories); got["a"] != StorySkipped || causeOf(st.Stories, "a") != "far" || st.Stop != nil {
		t.Fatalf("got %+v", st)
	}
	if RunOver(st) {
		t.Error("b still runs")
	}
	putStory(t, dir, "other", "far", "SUBMITTED", "")
	st, _ = s.Sync()
	if got := statusOf(st.Stories); got["a"] != StoryRunning || st.Stories[0].Cause != "" {
		t.Fatalf("a must run once far is delivered: %+v", st.Stories)
	}
}

func TestArchivedAndSubmittedDependenciesAreDelivered(t *testing.T) {
	s, dir := epicRepo(t)
	putStory(t, dir, "other/__done", "old", "DONE", "")
	putStory(t, dir, "other", "fixed", "SUBMITTED", "")
	putStory(t, dir, "other/__done", "both", "DONE", "")
	putStory(t, dir, "other", "both", "ACTIVE", "")
	putStory(t, dir, "e", "a", "ACTIVE", "old, fixed")
	putStory(t, dir, "e", "b", "ACTIVE", "both")
	launch(t, s, ATW, "e", false)
	st, _ := s.Read()
	got := statusOf(st.Stories)
	if got["a"] != StoryRunning || got["b"] != StorySkipped || causeOf(st.Stories, "b") != "both" {
		t.Fatalf("a story outside __done wins over the archived one: %+v", st.Stories)
	}
}

func TestStopStoryRefusals(t *testing.T) {
	s, dir := epicRepo(t)
	putStory(t, dir, "e", "a", "ACTIVE", "")
	launch(t, s, ATW, "e", false)
	before := readFile(t, dir)
	for name, c := range map[string]struct {
		story string
		stop  Stop
		field string
	}{
		"not in the run": {"zz", Stop{BrokenPlan, "x"}, "stop.story"},
		"motive":         {"a", Stop{UndelegatedOutsideEffect, "x"}, "stop.motive"},
		"no detail":      {"a", Stop{BrokenPlan, " "}, "stop.detail"},
	} {
		err := s.StopStory(c.story, c.stop)
		var fe *FieldError
		if !errors.As(err, &fe) || fe.Field != c.field {
			t.Errorf("%s: got %v", name, err)
		}
	}
	if string(readFile(t, dir)) != string(before) {
		t.Error("a refusal wrote")
	}
	if err := s.StopStory("a", Stop{EscalationBudgetExhausted, "x"}); err != nil {
		t.Errorf("motive 7: %v", err)
	}
}

func TestRunOver(t *testing.T) {
	stop := &Stop{BrokenPlan, "x"}
	cases := map[string]struct {
		state State
		want  bool
	}{
		"finished":         {State{Finished: true}, true},
		"valid run stop":   {State{Stop: stop}, true},
		"invalid run stop": {State{Stop: &Stop{9, "x"}, Stories: []StoryRun{{Status: StoryRunning}}}, false},
		"no story":         {State{}, false},
		"one running":      {State{Stories: []StoryRun{{Status: StorySubmitted}, {Status: StoryRunning}}}, false},
		"none running":     {State{Stories: []StoryRun{{Status: StorySubmitted}, {Status: StoryStopped}, {Status: StorySkipped}}}, true},
		"empty detail":     {State{Stop: &Stop{BrokenPlan, " "}}, false},
	}
	for name, c := range cases {
		if got := RunOver(c.state); got != c.want {
			t.Errorf("%s: %v", name, got)
		}
	}
}

package harness

import (
	"strconv"

	"github.com/robusta-build/rb-compound/go/internal/config"
)

// applyConfig sets settings, delivery.merge, delivery.tidy and budgets: built-in default, overridden by rbc.yaml.
func applyConfig(s *State, c config.Config) {
	d := defaults()
	s.Settings, s.Delivery.Merge, s.Delivery.Tidy, s.Budgets = d.Settings, d.Delivery.Merge, d.Delivery.Tidy, d.Budgets
	set := &s.Settings
	pick(&set.RloqAnswer, c.Settings.RloqAnswer)
	pick(&set.StopRight, c.Settings.StopRight)
	pick(&set.WorkBranch, c.Settings.WorkBranch)
	pick(&set.PullRequest, c.Settings.PullRequest)
	pick(&s.Delivery.Merge, c.Delivery.Merge)
	pick(&s.Delivery.Tidy, c.Delivery.Tidy)
	pick(&s.Budgets.FixRounds, c.Budgets.FixRounds)
	pick(&s.Budgets.HookRelaunches, c.Budgets.HookRelaunches)
	pick(&s.Budgets.Minutes, c.Budgets.Minutes)
}

func pick[T any](dst *T, override *T) {
	if override != nil {
		*dst = *override
	}
}

// Effective lists settings, delivery.merge, delivery.tidy, budgets and replay.budget in file order, source default or rbc.yaml, flags excluded.
func Effective(c config.Config) []config.Value {
	var out []config.Value
	add := func(key string, set bool, value string) {
		source := config.Default
		if set {
			source = config.FromFile
		}
		out = append(out, config.Value{Key: key, Source: source, Value: value})
	}
	var s State
	applyConfig(&s, c)
	add("settings.rloqAnswer", c.Settings.RloqAnswer != nil, s.Settings.RloqAnswer)
	add("settings.stopRight", c.Settings.StopRight != nil, s.Settings.StopRight)
	add("settings.workBranch", c.Settings.WorkBranch != nil, s.Settings.WorkBranch)
	add("settings.pullRequest", c.Settings.PullRequest != nil, strconv.FormatBool(s.Settings.PullRequest))
	add("delivery.merge", c.Delivery.Merge != nil, s.Delivery.Merge)
	add("delivery.tidy", c.Delivery.Tidy != nil, strconv.FormatBool(s.Delivery.Tidy))
	add("budgets.fixRounds", c.Budgets.FixRounds != nil, strconv.Itoa(s.Budgets.FixRounds))
	add("budgets.hookRelaunches", c.Budgets.HookRelaunches != nil, strconv.Itoa(s.Budgets.HookRelaunches))
	add("budgets.minutes", c.Budgets.Minutes != nil, strconv.Itoa(s.Budgets.Minutes))
	budget := replayDefaultBudget
	if c.Replay.Budget != nil {
		budget = *c.Replay.Budget
	}
	add("replay.budget", c.Replay.Budget != nil, strconv.FormatFloat(budget, 'f', -1, 64))
	return out
}

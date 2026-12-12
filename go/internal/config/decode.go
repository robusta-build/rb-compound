package config

import (
	"strconv"

	"github.com/robusta-build/rb-compound/go/internal/rbcversion"

	"go.yaml.in/yaml/v3"
)

func decode(top *yaml.Node) (Config, error) {
	c := Config{Agents: map[string]Level{}}
	sections, err := entries("", top)
	if err != nil {
		return Config{}, err
	}
	for _, s := range sections {
		var err error
		switch s.name {
		case rbcversion.Key:
			continue
		case "agents":
			err = decodeSection("agents", s.value, func(e entry) error { return c.decodeAgent(e) })
		case "settings":
			err = decodeSection("settings", s.value, c.decodeSetting)
		case "delivery":
			err = decodeSection("delivery", s.value, c.decodeDelivery)
		case "budgets":
			err = decodeSection("budgets", s.value, c.decodeBudget)
		case "replay":
			err = decodeSection("replay", s.value, c.decodeReplay)
		case "audit":
			err = setBool(&c.Audit, "audit", entry{s.name, s.key, s.value})
		case "stories":
			err = decodeSection("stories", s.value, c.decodeStory)
		default:
			err = &KeyError{s.name, written(s.value), "unknown key"}
		}
		if err != nil {
			return Config{}, err
		}
	}
	return c, nil
}

func decodeSection(name string, n *yaml.Node, each func(entry) error) error {
	if isNull(n) {
		return nil
	}
	if n.Kind != yaml.MappingNode {
		return &KeyError{name, written(n), "must be a mapping"}
	}
	es, err := entries(name, n)
	if err != nil {
		return err
	}
	for _, e := range es {
		if err := each(e); err != nil {
			return err
		}
	}
	return nil
}

func (c *Config) decodeAgent(e entry) error {
	key := "agents." + e.name
	if !knownAgent(e.name) {
		return &KeyError{key, written(e.value), "unknown agent"}
	}
	var level Level
	if e.value.Kind == yaml.MappingNode {
		fields, err := entries(key, e.value)
		if err != nil {
			return err
		}
		for _, f := range fields {
			switch {
			case f.name == "model" && oneOf(Models, f.value):
				level.Model = Model(f.value.Value)
			case f.name == "model":
				return &KeyError{key + ".model", written(f.value), mustBe(Models)}
			case f.name == "effort" && oneOf(Efforts, f.value):
				level.Effort = Effort(f.value.Value)
			case f.name == "effort":
				return &KeyError{key + ".effort", written(f.value), mustBe(Efforts)}
			default:
				return &KeyError{key + "." + f.name, written(f.value), "unknown key"}
			}
		}
	}
	if level == (Level{}) {
		return &KeyError{key, written(e.value), "must set model or effort"}
	}
	c.Agents[e.name] = level
	return nil
}

func setString(dst **string, key string, e entry, set []string) error {
	if !oneOf(set, e.value) {
		return &KeyError{key, written(e.value), mustBe(set)}
	}
	*dst = &e.value.Value
	return nil
}

func setBool(dst **bool, key string, e entry) error {
	if e.value.Kind != yaml.ScalarNode || e.value.Tag != "!!bool" {
		return &KeyError{key, written(e.value), "must be true or false"}
	}
	var b bool
	if err := e.value.Decode(&b); err != nil {
		return &KeyError{key, written(e.value), "must be true or false"}
	}
	*dst = &b
	return nil
}

func setCount(dst **int, key string, e entry) error {
	v, ok := intValue(e.value)
	if !ok {
		return &KeyError{key, written(e.value), "must be an integer >= 0"}
	}
	*dst = &v
	return nil
}

func (c *Config) decodeSetting(e entry) error {
	key := "settings." + e.name
	switch e.name {
	case "rloqAnswer":
		return setString(&c.Settings.RloqAnswer, key, e, RloqAnswers)
	case "stopRight":
		return setString(&c.Settings.StopRight, key, e, StopRights)
	case "pullRequest":
		return setBool(&c.Settings.PullRequest, key, e)
	}
	return &KeyError{key, written(e.value), "unknown key"}
}

func (c *Config) decodeDelivery(e entry) error {
	key := "delivery." + e.name
	switch e.name {
	case "merge":
		return setString(&c.Delivery.Merge, key, e, Merges)
	case "tidy":
		return setBool(&c.Delivery.Tidy, key, e)
	}
	return &KeyError{key, written(e.value), "unknown key"}
}

func (c *Config) decodeBudget(e entry) error {
	key := "budgets." + e.name
	switch e.name {
	case "fixRounds":
		return setCount(&c.Budgets.FixRounds, key, e)
	case "hookRelaunches":
		return setCount(&c.Budgets.HookRelaunches, key, e)
	case "minutes":
		return setCount(&c.Budgets.Minutes, key, e)
	}
	return &KeyError{key, written(e.value), "unknown key"}
}

func (c *Config) decodeReplay(e entry) error {
	if e.name != "budget" {
		return &KeyError{"replay." + e.name, written(e.value), "unknown key"}
	}
	n := e.value
	v, err := strconv.ParseFloat(n.Value, 64)
	if n.Kind != yaml.ScalarNode || (n.Tag != "!!int" && n.Tag != "!!float") || err != nil || v <= 0 || v != v || v > 1e12 {
		return &KeyError{"replay.budget", written(n), "must be a decimal > 0"}
	}
	c.Replay.Budget = &v
	return nil
}

func (c *Config) decodeStory(e entry) error {
	if e.name != "ticketRequired" {
		return &KeyError{"stories." + e.name, written(e.value), "unknown key"}
	}
	return setBool(&c.Stories.TicketRequired, "stories.ticketRequired", e)
}

package config

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/pelletier/go-toml/v2"
)

// Hooks is the host [hooks] table (ADR 030).
type Hooks struct {
	// Timeout is a Go duration (default 60s per job).
	Timeout string `toml:"timeout"`
	// Enable is host-wide job ids (optional; default nobody).
	Enable []string  `toml:"enable,omitempty"`
	Jobs   []HookJob `toml:"jobs"`
}

// HookJob is one [[hooks.jobs]] row.
type HookJob struct {
	ID  string   `toml:"id"`
	On  []string `toml:"on"`
	Run []string `toml:"run,omitempty"`
	Use string   `toml:"use,omitempty"`
}

// HookEvent names: <part>.<atom>.<phase> (ADR 030).
var HookEvents = map[string]struct{}{
	"project.ensure.pre":     {},
	"project.ensure.post":    {},
	"project.prepare.pre":    {},
	"project.prepare.post":   {},
	"project.unprepare.pre":  {},
	"project.unprepare.post": {},
	"project.destroy.pre":    {},
	"project.destroy.post":   {},
	"replica.create.pre":     {},
	"replica.create.post":    {},
	"replica.prepare.pre":    {},
	"replica.prepare.post":   {},
	"replica.unprepare.pre":  {},
	"replica.unprepare.post": {},
	"replica.destroy.pre":    {},
	"replica.destroy.post":   {},
}

const defaultHookTimeout = 60 * time.Second

// HookTimeout parses [hooks].timeout (empty → 60s).
func (h Hooks) HookTimeout() (time.Duration, error) {
	s := strings.TrimSpace(h.Timeout)
	if s == "" {
		return defaultHookTimeout, nil
	}
	d, err := time.ParseDuration(s)
	if err != nil {
		return 0, fmt.Errorf("config [hooks].timeout: %w", err)
	}
	if d <= 0 {
		return 0, fmt.Errorf("config [hooks].timeout must be positive")
	}
	return d, nil
}

// EnabledHookIDs is the additive union for one project:
// [hooks].enable ∪ [domain.<domain>].hooks ∪ matching [[projects]].hooks.
func (c Config) EnabledHookIDs(domain, name string) map[string]struct{} {
	out := map[string]struct{}{}
	add := func(ids []string) {
		for _, id := range ids {
			id = strings.TrimSpace(id)
			if id == "" {
				continue
			}
			out[id] = struct{}{}
		}
	}
	add(c.Hooks.Enable)
	domain = strings.TrimSpace(domain)
	name = strings.TrimSpace(name)
	if g, ok := c.Domain[domain]; ok {
		add(g.Hooks)
	}
	if hp, ok := c.FindHostProject(domain, name); ok {
		add(hp.Hooks)
	}
	return out
}

// ValidateHooks checks job schema and enablement ids (ADR 030).
func (c Config) ValidateHooks() error {
	if _, err := c.Hooks.HookTimeout(); err != nil {
		return err
	}
	seen := map[string]struct{}{}
	for i, job := range c.Hooks.Jobs {
		id := strings.TrimSpace(job.ID)
		label := id
		if label == "" {
			label = fmt.Sprintf("jobs[%d]", i)
		}
		if id == "" {
			return fmt.Errorf("config [[hooks.jobs]] %s: empty id", label)
		}
		if _, dup := seen[id]; dup {
			return fmt.Errorf("config [[hooks.jobs]]: duplicate id %q", id)
		}
		seen[id] = struct{}{}
		if len(job.On) == 0 {
			return fmt.Errorf("config [[hooks.jobs]] %q: empty on", id)
		}
		for _, ev := range job.On {
			ev = strings.TrimSpace(ev)
			if _, ok := HookEvents[ev]; !ok {
				return fmt.Errorf("config [[hooks.jobs]] %q: unknown event %q", id, ev)
			}
		}
		hasRun := len(job.Run) > 0
		hasUse := strings.TrimSpace(job.Use) != ""
		if hasRun == hasUse {
			return fmt.Errorf("config [[hooks.jobs]] %q: set exactly one of run or use", id)
		}
		if hasRun {
			if err := validateHookRun(job.Run); err != nil {
				return fmt.Errorf("config [[hooks.jobs]] %q: %w", id, err)
			}
		}
		if hasUse {
			if err := validateHookUse(job.Use); err != nil {
				return fmt.Errorf("config [[hooks.jobs]] %q: %w", id, err)
			}
		}
	}
	checkList := func(where string, ids []string) error {
		for _, id := range ids {
			id = strings.TrimSpace(id)
			if id == "" {
				return fmt.Errorf("%s: empty hook id", where)
			}
			if _, ok := seen[id]; !ok {
				return fmt.Errorf("%s: unknown hook id %q", where, id)
			}
		}
		return nil
	}
	if err := checkList("config [hooks].enable", c.Hooks.Enable); err != nil {
		return err
	}
	for domain, g := range c.Domain {
		if err := checkList(fmt.Sprintf("config [domain.%s].hooks", domain), g.Hooks); err != nil {
			return err
		}
	}
	for _, hp := range c.Projects {
		if err := checkList(fmt.Sprintf("config [[projects]] %q hooks", hp.ID()), hp.Hooks); err != nil {
			return err
		}
	}
	return nil
}

func validateHookRun(run []string) error {
	if strings.TrimSpace(run[0]) == "" {
		return fmt.Errorf("run[0] is empty")
	}
	name := run[0]
	if strings.ContainsAny(name, `/\`) || name == "." || name == ".." || strings.HasPrefix(name, ".") {
		return fmt.Errorf("run[0] must be a command name on PATH (got %q)", name)
	}
	return nil
}

func validateHookUse(use string) error {
	use = strings.TrimSpace(use)
	id := use
	switch {
	case strings.HasPrefix(use, "config:"):
		id = strings.TrimPrefix(use, "config:")
	case strings.HasPrefix(use, "data:"):
		id = strings.TrimPrefix(use, "data:")
	case strings.Contains(use, ":"):
		return fmt.Errorf("use prefix must be config: or data: (got %q)", use)
	}
	if !hookIDRe.MatchString(id) {
		return fmt.Errorf("use id %q must match [a-z0-9]+(-[a-z0-9]+)*", id)
	}
	return nil
}

var hookIDRe = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

func validateHooksTOML(data []byte) error {
	var top map[string]any
	if err := toml.Unmarshal(data, &top); err != nil {
		return err
	}
	raw, ok := top["hooks"]
	if !ok || raw == nil {
		return nil
	}
	table, ok := raw.(map[string]any)
	if !ok {
		return fmt.Errorf("config [hooks]: must be a table")
	}
	for k := range table {
		if k != "timeout" && k != "jobs" && k != "enable" {
			return fmt.Errorf("config [hooks]: unknown key %q", k)
		}
	}
	jobs, ok := table["jobs"]
	if !ok || jobs == nil {
		return nil
	}
	list, ok := jobs.([]any)
	if !ok {
		return fmt.Errorf("config [hooks].jobs: must be an array")
	}
	for i, item := range list {
		m, ok := item.(map[string]any)
		if !ok {
			return fmt.Errorf("config [[hooks.jobs]][%d]: must be a table", i)
		}
		for k := range m {
			switch k {
			case "id", "on", "run", "use":
			default:
				return fmt.Errorf("config [[hooks.jobs]][%d]: unknown key %q", i, k)
			}
		}
	}
	return nil
}

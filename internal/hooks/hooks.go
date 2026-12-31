// Package hooks runs ADR 030 lifecycle jobs.
package hooks

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/salotz/yerk/internal/config"
)

type ctxKey struct{}

// WithDisabled skips jobs for this context (--no-hooks).
func WithDisabled(ctx context.Context) context.Context {
	return context.WithValue(ctx, ctxKey{}, true)
}

func disabled(ctx context.Context) bool {
	if ctx != nil {
		if v, ok := ctx.Value(ctxKey{}).(bool); ok && v {
			return true
		}
	}
	return strings.TrimSpace(os.Getenv("YERK__HOOKS")) == "0"
}

// Request is one atom phase (pre or post).
type Request struct {
	Event   string
	Domain  string
	Project string
	Replica string
	Path    string
	URI     string
	From    string
	To      string
}

// DataDir is $XDG_DATA_HOME/yerk or YERK__DATA_DIR.
func DataDir() (string, error) {
	if v := strings.TrimSpace(os.Getenv("YERK__DATA_DIR")); v != "" {
		return v, nil
	}
	if v := strings.TrimSpace(os.Getenv("XDG_DATA_HOME")); v != "" {
		return filepath.Join(v, config.AppName), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve data home: %w", err)
	}
	return filepath.Join(home, ".local", "share", config.AppName), nil
}

// Run executes matching jobs for req.Event in TOML order.
func Run(ctx context.Context, cfg config.Config, req Request) error {
	if disabled(ctx) {
		return nil
	}
	if ctx == nil {
		ctx = context.Background()
	}
	timeout, err := cfg.Hooks.HookTimeout()
	if err != nil {
		return err
	}
	enabled := cfg.EnabledHookIDs(req.Domain, req.Project)
	for _, job := range cfg.Hooks.Jobs {
		if !jobMatches(job, req, enabled) {
			continue
		}
		jobCtx := ctx
		cancel := func() {}
		if timeout > 0 {
			jobCtx, cancel = context.WithTimeout(ctx, timeout)
		}
		err := runJob(jobCtx, cfg, job, req)
		cancel()
		if err != nil {
			return fmt.Errorf("hook %q (%s): %w", strings.TrimSpace(job.ID), req.Event, err)
		}
	}
	return nil
}

func jobMatches(job config.HookJob, req Request, enabled map[string]struct{}) bool {
	id := strings.TrimSpace(job.ID)
	if _, ok := enabled[id]; !ok {
		return false
	}
	for _, ev := range job.On {
		if strings.TrimSpace(ev) == req.Event {
			return true
		}
	}
	return false
}

func runJob(ctx context.Context, cfg config.Config, job config.HookJob, req Request) error {
	var argv []string
	switch {
	case len(job.Run) > 0:
		path, err := exec.LookPath(job.Run[0])
		if err != nil {
			return fmt.Errorf("run %q: %w", job.Run[0], err)
		}
		argv = append([]string{path}, job.Run[1:]...)
	default:
		path, err := resolveUse(cfg, job.Use)
		if err != nil {
			return err
		}
		argv = []string{path}
	}
	cmd := exec.CommandContext(ctx, argv[0], argv[1:]...)
	cmd.Dir = commandDir(req.Path)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Env = hookEnv(os.Environ(), req)
	if err := cmd.Run(); err != nil {
		return err
	}
	return nil
}

func commandDir(path string) string {
	path = strings.TrimSpace(path)
	if path == "" {
		return ""
	}
	if fi, err := os.Stat(path); err == nil && fi.IsDir() {
		return path
	}
	parent := filepath.Dir(path)
	if fi, err := os.Stat(parent); err == nil && fi.IsDir() {
		return parent
	}
	return ""
}

func hookEnv(base []string, req Request) []string {
	keys := map[string]string{
		"YERK_HOOK_EVENT":   req.Event,
		"YERK_HOOK_DOMAIN":  req.Domain,
		"YERK_HOOK_PROJECT": req.Project,
		"YERK_HOOK_REPLICA": req.Replica,
		"YERK_HOOK_PATH":    req.Path,
		"YERK_HOOK_URI":     req.URI,
		"YERK_HOOK_FROM":    req.From,
		"YERK_HOOK_TO":      req.To,
	}
	out := make([]string, 0, len(base)+len(keys))
	seen := map[string]struct{}{}
	for _, kv := range base {
		name, _, ok := strings.Cut(kv, "=")
		if !ok {
			out = append(out, kv)
			continue
		}
		if _, drop := keys[name]; drop {
			continue
		}
		out = append(out, kv)
		seen[name] = struct{}{}
	}
	for k, v := range keys {
		out = append(out, k+"="+v)
	}
	return out
}

func resolveUse(cfg config.Config, use string) (string, error) {
	use = strings.TrimSpace(use)
	prefix := ""
	id := use
	switch {
	case strings.HasPrefix(use, "config:"):
		prefix = "config"
		id = strings.TrimPrefix(use, "config:")
	case strings.HasPrefix(use, "data:"):
		prefix = "data"
		id = strings.TrimPrefix(use, "data:")
	}
	var roots []string
	if prefix == "config" || prefix == "" {
		cfgDir, err := config.Dir()
		if err != nil {
			return "", err
		}
		roots = append(roots, filepath.Join(cfgDir, "hooks"))
	}
	if prefix == "data" || prefix == "" {
		dataDir, err := DataDir()
		if err != nil {
			return "", err
		}
		roots = append(roots, filepath.Join(dataDir, "hooks"))
	}
	var tried []string
	for _, root := range roots {
		for _, cand := range []string{filepath.Join(root, id), filepath.Join(root, id+".sh")} {
			tried = append(tried, cand)
			st, err := os.Stat(cand)
			if err != nil {
				continue
			}
			if st.IsDir() {
				continue
			}
			if st.Mode()&0o111 == 0 {
				return "", fmt.Errorf("use %q: %s is not executable", use, cand)
			}
			return cand, nil
		}
	}
	return "", fmt.Errorf("use %q: not found (looked in %s)", use, strings.Join(tried, ", "))
}

package hooks_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/salotz/yerk/internal/config"
	"github.com/salotz/yerk/internal/hooks"
)

func TestRunExecutesAndSkip(t *testing.T) {
	dir := t.TempDir()
	marker := filepath.Join(dir, "ran")
	cfg := config.Config{
		Hooks: config.Hooks{
			Enable: []string{"touch"},
			Jobs: []config.HookJob{{
				ID:  "touch",
				On:  []string{"project.prepare.post"},
				Run: []string{"touch", marker},
			}},
		},
	}
	req := hooks.Request{
		Event:   "project.prepare.post",
		Domain:  "personal",
		Project: "yerk",
		Path:    dir,
	}
	if err := hooks.Run(context.Background(), cfg, req); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(marker); err != nil {
		t.Fatal(err)
	}

	if err := os.Remove(marker); err != nil {
		t.Fatal(err)
	}
	t.Setenv("YERK__HOOKS", "0")
	if err := hooks.Run(context.Background(), cfg, req); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Fatal("YERK__HOOKS=0 should skip")
	}

	t.Setenv("YERK__HOOKS", "")
	ctx := hooks.WithDisabled(context.Background())
	if err := hooks.Run(ctx, cfg, req); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Fatal("--no-hooks should skip")
	}
}

func TestRunUseConfigScript(t *testing.T) {
	cfgDir := t.TempDir()
	t.Setenv("YERK__CONFIG_DIR", cfgDir)
	t.Setenv("YERK__DATA_DIR", t.TempDir())
	hookDir := filepath.Join(cfgDir, "hooks")
	if err := os.MkdirAll(hookDir, 0o755); err != nil {
		t.Fatal(err)
	}
	script := filepath.Join(hookDir, "mark")
	body := "#!/bin/sh\necho \"$YERK_HOOK_EVENT\" > \"$YERK_HOOK_PATH/out\"\n"
	if err := os.WriteFile(script, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	ws := t.TempDir()
	cfg := config.Config{
		Hooks: config.Hooks{
			Enable: []string{"mark"},
			Jobs: []config.HookJob{{
				ID:  "mark",
				On:  []string{"project.prepare.post"},
				Use: "config:mark",
			}},
		},
	}
	req := hooks.Request{Event: "project.prepare.post", Path: ws, Domain: "personal", Project: "yerk"}
	if err := hooks.Run(context.Background(), cfg, req); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(ws, "out"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(string(got)) != "project.prepare.post" {
		t.Fatalf("got %q", got)
	}
}

func TestRunSkipsUnlessEnabled(t *testing.T) {
	dir := t.TempDir()
	marker := filepath.Join(dir, "ran")
	cfg := config.Config{
		Hooks: config.Hooks{Jobs: []config.HookJob{{
			ID:  "touch",
			On:  []string{"project.prepare.post"},
			Run: []string{"touch", marker},
		}}},
	}
	req := hooks.Request{Event: "project.prepare.post", Domain: "personal", Project: "yerk", Path: dir}
	if err := hooks.Run(context.Background(), cfg, req); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Fatal("undeclared enable should skip")
	}
}

func TestRunDomainEnable(t *testing.T) {
	dir := t.TempDir()
	marker := filepath.Join(dir, "ran")
	cfg := config.Config{
		Hooks: config.Hooks{Jobs: []config.HookJob{{
			ID:  "touch",
			On:  []string{"project.prepare.post"},
			Run: []string{"touch", marker},
		}}},
		Domain: map[string]config.OwnedHostStores{
			"examol": {Hooks: []string{"touch"}},
		},
	}
	req := hooks.Request{Event: "project.prepare.post", Domain: "personal", Project: "yerk", Path: dir}
	if err := hooks.Run(context.Background(), cfg, req); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Fatal("other domain should skip")
	}
	req.Domain = "examol"
	if err := hooks.Run(context.Background(), cfg, req); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(marker); err != nil {
		t.Fatal(err)
	}
}

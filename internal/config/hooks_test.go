package config_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/salotz/yerk/internal/config"
)

func TestLoadHooksJob(t *testing.T) {
	dir := t.TempDir()
	body := `
[workspace]
style = "workspace-dir"

[[hooks.jobs]]
id = "direnv"
on = ["replica.prepare.post"]
run = ["direnv", "allow"]
`
	if err := os.WriteFile(filepath.Join(dir, "config.toml"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("YERK__CONFIG_DIR", dir)
	t.Setenv("YERK__CONFIG", "")
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Hooks.Jobs) != 1 || cfg.Hooks.Jobs[0].ID != "direnv" {
		t.Fatalf("%+v", cfg.Hooks)
	}
}

func TestLoadHooksRejectsBothRunAndUse(t *testing.T) {
	dir := t.TempDir()
	body := `
[[hooks.jobs]]
id = "bad"
on = ["project.prepare.post"]
run = ["true"]
use = "nope"
`
	if err := os.WriteFile(filepath.Join(dir, "config.toml"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("YERK__CONFIG_DIR", dir)
	t.Setenv("YERK__CONFIG", "")
	_, err := config.Load()
	if err == nil || !strings.Contains(err.Error(), "exactly one") {
		t.Fatalf("got %v", err)
	}
}

func TestLoadHooksRejectsUnknownJobKey(t *testing.T) {
	dir := t.TempDir()
	body := `
[[hooks.jobs]]
id = "bad"
on = ["project.prepare.post"]
run = ["true"]
match = { domain = "examol" }
`
	if err := os.WriteFile(filepath.Join(dir, "config.toml"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("YERK__CONFIG_DIR", dir)
	t.Setenv("YERK__CONFIG", "")
	_, err := config.Load()
	if err == nil || !strings.Contains(err.Error(), "unknown key") {
		t.Fatalf("got %v", err)
	}
}

func TestLoadHooksRejectsPathRun(t *testing.T) {
	dir := t.TempDir()
	body := `
[[hooks.jobs]]
id = "bad"
on = ["project.prepare.post"]
run = ["/bin/true"]
`
	if err := os.WriteFile(filepath.Join(dir, "config.toml"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("YERK__CONFIG_DIR", dir)
	t.Setenv("YERK__CONFIG", "")
	_, err := config.Load()
	if err == nil || !strings.Contains(err.Error(), "command name") {
		t.Fatalf("got %v", err)
	}
}

func TestLoadHooksUnknownEnableID(t *testing.T) {
	dir := t.TempDir()
	body := `
[hooks]
enable = ["nope"]
`
	if err := os.WriteFile(filepath.Join(dir, "config.toml"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("YERK__CONFIG_DIR", dir)
	t.Setenv("YERK__CONFIG", "")
	_, err := config.Load()
	if err == nil || !strings.Contains(err.Error(), "unknown hook id") {
		t.Fatalf("got %v", err)
	}
}

package project_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/salotz/yerk/internal/config"
	"github.com/salotz/yerk/internal/gitcmd"
	"github.com/salotz/yerk/internal/project"
)

func TestDestroyReplicaRefusesDirtyWithoutForce(t *testing.T) {
	isolateState(t)
	root := t.TempDir()
	main := filepath.Join(root, "devel", "yerk", "main")
	if err := os.MkdirAll(filepath.Join(main, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{
		Workspace: config.Workspace{Style: "workspace-dir"},
		Projects:  hostProjects(root, "personal/yerk", "devel/yerk"),
	}
	r, err := project.NewResolver(cfg, fakeGit{
		probe: gitcmd.ProbeResult{Dirty: true, Branch: "main", NoUpstream: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	p := config.Project{Name: "yerk", Domain: "personal", Remote: "x", DefaultReplica: "main"}
	err = r.DestroyReplica(context.Background(), p, "main", project.DestroyOptions{})
	if err == nil {
		t.Fatal("expected refuse")
	}
	if !strings.Contains(err.Error(), "--force") {
		t.Fatalf("got %v", err)
	}
	if _, err := os.Stat(main); err != nil {
		t.Fatalf("should not have deleted: %v", err)
	}

	if err := r.DestroyReplica(context.Background(), p, "main", project.DestroyOptions{Force: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(main); !os.IsNotExist(err) {
		t.Fatalf("expected gone: %v", err)
	}
}

func TestDestroyWorkspaceOnlyRefusesLiveReplica(t *testing.T) {
	isolateState(t)
	root := t.TempDir()
	main := filepath.Join(root, "devel", "yerk", "main")
	if err := os.MkdirAll(filepath.Join(main, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{
		Workspace: config.Workspace{Style: "workspace-dir"},
		Projects:  hostProjects(root, "personal/yerk", "devel/yerk"),
	}
	r, err := project.NewResolver(cfg, fakeGit{
		probe: gitcmd.ProbeResult{Clean: true, Branch: "main"},
	})
	if err != nil {
		t.Fatal(err)
	}
	p := config.Project{Name: "yerk", Domain: "personal", Remote: "x", DefaultReplica: "main"}
	err = r.DestroyWorkspace(context.Background(), p, project.DestroyOptions{WorkspaceOnly: true})
	if err == nil || !strings.Contains(err.Error(), "--workspace-only") {
		t.Fatalf("got %v", err)
	}
}

func TestDestroyWorkspaceCascadesCleanReplica(t *testing.T) {
	isolateState(t)
	root := t.TempDir()
	ws := filepath.Join(root, "devel", "yerk")
	main := filepath.Join(ws, "main")
	if err := os.MkdirAll(filepath.Join(main, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{
		Workspace: config.Workspace{Style: "workspace-dir"},
		Projects:  hostProjects(root, "personal/yerk", "devel/yerk"),
	}
	r, err := project.NewResolver(cfg, fakeGit{
		probe: gitcmd.ProbeResult{Clean: true, Branch: "main"},
	})
	if err != nil {
		t.Fatal(err)
	}
	p := config.Project{Name: "yerk", Domain: "personal", Remote: "x", DefaultReplica: "main"}
	if err := r.DestroyWorkspace(context.Background(), p, project.DestroyOptions{}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(ws); !os.IsNotExist(err) {
		t.Fatalf("workspace still exists: %v", err)
	}
}

func TestPrepareWorkspaceRunsHook(t *testing.T) {
	isolateState(t)
	root := t.TempDir()
	ws := filepath.Join(root, "devel", "yerk")
	if err := os.MkdirAll(ws, 0o755); err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(ws, "hooked")
	cfg := config.Config{
		Workspace: config.Workspace{Style: "workspace-dir"},
		Locals:    config.Locals{Method: "copy"},
		Projects:  hostProjects(root, "personal/yerk", "devel/yerk"),
		Hooks: config.Hooks{
			Enable: []string{"mark"},
			Jobs: []config.HookJob{{
				ID:  "mark",
				On:  []string{"project.prepare.post"},
				Run: []string{"touch", marker},
			}},
		},
	}
	r, err := project.NewResolver(cfg, fakeGit{})
	if err != nil {
		t.Fatal(err)
	}
	p := config.Project{Name: "yerk", Domain: "personal"}
	if err := r.PrepareWorkspace(context.Background(), p, false); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(marker); err != nil {
		t.Fatal(err)
	}
}

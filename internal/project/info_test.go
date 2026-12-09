package project_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/salotz/yerk/internal/api"
	"github.com/salotz/yerk/internal/config"
	"github.com/salotz/yerk/internal/project"
)

func TestProjectAndReplicaInfo(t *testing.T) {
	t.Setenv("YERK__STATE_DIR", filepath.Join(t.TempDir(), "state"))
	root := t.TempDir()
	ws := filepath.Join(root, "devel", "yerk")
	rep := filepath.Join(ws, "main")
	if err := os.MkdirAll(filepath.Join(rep, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{
		Workspace: config.Workspace{Style: "workspace-dir"},
		Projects: hostProjects(root,
			"personal/yerk", "devel/yerk",
		),
	}
	r, err := project.NewResolver(cfg, fakeGit{})
	if err != nil {
		t.Fatal(err)
	}
	p := config.Project{
		Name: "yerk", Domain: "personal", Remote: "git@example.com:a/yerk.git",
		DefaultReplica: "main", Tags: []string{"devel"},
	}

	pi, err := r.ProjectInfo(p)
	if err != nil {
		t.Fatal(err)
	}
	if pi.Kind != api.KindProjectInfo || pi.APIVersion != api.APIVersion {
		t.Fatalf("meta: %+v", pi)
	}
	if pi.URI != "yerk://personal/yerk" {
		t.Fatalf("uri %q", pi.URI)
	}
	if pi.Workspace.Path != ws {
		t.Fatalf("ws %q want %q", pi.Workspace.Path, ws)
	}
	if pi.Workspace.Presence != api.PresencePresent {
		t.Fatalf("presence %q", pi.Workspace.Presence)
	}
	if pi.Workspace.Placement == nil || pi.Workspace.Placement.Style != "workspace-dir" {
		t.Fatalf("placement %+v", pi.Workspace.Placement)
	}

	ri, err := r.ReplicaInfo(p, "main")
	if err != nil {
		t.Fatal(err)
	}
	if ri.URI != "yerk://personal/yerk/main" || ri.Path != rep {
		t.Fatalf("replica %+v", ri)
	}
	if ri.Presence != api.PresencePresent {
		t.Fatalf("presence %q", ri.Presence)
	}
	if _, err := r.ReplicaInfo(p, ""); err == nil {
		t.Fatal("empty replica should error")
	}
}

func TestLookupPathWalkUp(t *testing.T) {
	t.Setenv("YERK__STATE_DIR", filepath.Join(t.TempDir(), "state"))
	root := t.TempDir()
	ws := filepath.Join(root, "devel", "yerk")
	rep := filepath.Join(ws, "main")
	deep := filepath.Join(rep, "internal", "cli")
	if err := os.MkdirAll(deep, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(rep, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	otherWS := filepath.Join(root, "devel", "other")
	if err := os.MkdirAll(otherWS, 0o755); err != nil {
		t.Fatal(err)
	}

	cfg := config.Config{
		Workspace: config.Workspace{Style: "workspace-dir"},
		Projects: hostProjects(root,
			"personal/yerk", "devel/yerk",
			"personal/other", "devel/other",
		),
	}
	r, err := project.NewResolver(cfg, fakeGit{})
	if err != nil {
		t.Fatal(err)
	}
	projects := []config.Project{
		{Name: "yerk", Domain: "personal", Remote: "x", DefaultReplica: "main"},
		{Name: "other", Domain: "personal", Remote: "y"},
	}

	// Deep path under replica → replica info.
	got, err := r.LookupPath(projects, deep, project.LookupAny)
	if err != nil {
		t.Fatal(err)
	}
	if got.Replica == nil || got.Project != nil {
		t.Fatalf("want replica: %+v", got)
	}
	if got.Replica.Replica != "main" || got.Replica.MatchedPath != deep {
		t.Fatalf("replica %+v", got.Replica)
	}

	// Workspace root → project info.
	got, err = r.LookupPath(projects, ws, project.LookupAny)
	if err != nil {
		t.Fatal(err)
	}
	if got.Project == nil || got.Replica != nil {
		t.Fatalf("want project: %+v", got)
	}
	if got.Project.Name != "yerk" {
		t.Fatalf("name %q", got.Project.Name)
	}

	// project lookup under replica still returns project.
	got, err = r.LookupPath(projects, deep, project.LookupProject)
	if err != nil {
		t.Fatal(err)
	}
	if got.Project == nil || got.Project.Name != "yerk" {
		t.Fatalf("project lookup: %+v", got)
	}

	// replica lookup on workspace root errors.
	if _, err := r.LookupPath(projects, ws, project.LookupReplica); err == nil {
		t.Fatal("replica lookup on workspace should error")
	} else if !strings.Contains(err.Error(), "not under a known replica") {
		t.Fatalf("got %v", err)
	}

	// Unknown path.
	if _, err := r.LookupPath(projects, filepath.Join(root, "nowhere"), project.LookupAny); err == nil {
		t.Fatal("unknown path should error")
	}
}

func TestLookupSymlinkReplicaLeaf(t *testing.T) {
	t.Setenv("YERK__STATE_DIR", filepath.Join(t.TempDir(), "state"))
	root := t.TempDir()
	ws := filepath.Join(root, "devel", "bimker")
	realMain := filepath.Join(root, "home", "bimker")
	leaf := filepath.Join(ws, "master")
	deep := filepath.Join(leaf, "lib", "configs")
	if err := os.MkdirAll(filepath.Join(realMain, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(realMain, "lib", "configs"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(ws, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(realMain, leaf); err != nil {
		t.Fatal(err)
	}

	cfg := config.Config{
		Workspace: config.Workspace{Style: "workspace-dir"},
		Projects:  hostProjects(root, "personal/bimker", "devel/bimker"),
	}
	r, err := project.NewResolver(cfg, fakeGit{})
	if err != nil {
		t.Fatal(err)
	}
	projects := []config.Project{
		{Name: "bimker", Domain: "personal", Remote: "x", DefaultReplica: "master"},
	}

	got, err := r.LookupPath(projects, deep, project.LookupAny)
	if err != nil {
		t.Fatal(err)
	}
	if got.Replica == nil || got.Replica.Replica != "master" {
		t.Fatalf("want replica master: %+v", got)
	}
	if got.Replica.Path != leaf {
		t.Fatalf("layout path %q want %q", got.Replica.Path, leaf)
	}

	// Canonical home path is not a yerk layout path.
	if _, err := r.LookupPath(projects, realMain, project.LookupAny); err == nil {
		t.Fatal("lookup of symlink target should miss")
	}
}

func TestLookupNameTags(t *testing.T) {
	t.Setenv("YERK__STATE_DIR", filepath.Join(t.TempDir(), "state"))
	root := t.TempDir()
	container := filepath.Join(root, "projects")
	main := filepath.Join(container, "wumpus")
	feat := filepath.Join(container, "wumpus__feat")
	deep := filepath.Join(feat, "src")
	if err := os.MkdirAll(filepath.Join(main, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(feat, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(deep, 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{
		Workspace: config.Workspace{Style: "name-tags"},
		Projects:  hostProjects(root, "personal/wumpus", "projects"),
	}
	// hostProjects joins root + relative — fix path to container
	cfg.Projects = []config.HostProject{{
		Domain: "personal", Name: "wumpus", Path: container,
		WorkspaceStyle: "name-tags",
		Style:          config.StyleSpec{Style: "name-tags"},
	}}
	r, err := project.NewResolver(cfg, fakeGit{})
	if err != nil {
		t.Fatal(err)
	}
	projects := []config.Project{{
		Name: "wumpus", Domain: "personal", Remote: "x", DefaultReplica: "main",
		WorkspaceStyle: "name-tags", Style: config.StyleSpec{Style: "name-tags"},
	}}

	got, err := r.LookupPath(projects, deep, project.LookupAny)
	if err != nil {
		t.Fatal(err)
	}
	if got.Replica == nil || got.Replica.Replica != "feat" {
		t.Fatalf("want feat replica: %+v", got)
	}

	got, err = r.LookupPath(projects, main, project.LookupAny)
	if err != nil {
		t.Fatal(err)
	}
	if got.Replica == nil || got.Replica.Replica != "main" {
		t.Fatalf("want main replica: %+v", got)
	}
}

func TestLookupLongestRootWins(t *testing.T) {
	t.Setenv("YERK__STATE_DIR", filepath.Join(t.TempDir(), "state"))
	root := t.TempDir()
	// Nested workspaces: outer and inner projects.
	outer := filepath.Join(root, "tree")
	inner := filepath.Join(outer, "inner")
	if err := os.MkdirAll(filepath.Join(inner, "main", "src"), 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{
		Workspace: config.Workspace{Style: "workspace-dir"},
		Projects: []config.HostProject{
			{Domain: "personal", Name: "outer", Path: outer},
			{Domain: "personal", Name: "inner", Path: inner},
		},
	}
	r, err := project.NewResolver(cfg, fakeGit{})
	if err != nil {
		t.Fatal(err)
	}
	projects := []config.Project{
		{Name: "outer", Domain: "personal"},
		{Name: "inner", Domain: "personal"},
	}
	path := filepath.Join(inner, "main", "src")
	got, err := r.LookupPath(projects, path, project.LookupAny)
	if err != nil {
		t.Fatal(err)
	}
	if got.Replica == nil || got.Replica.Name != "inner" {
		t.Fatalf("want inner replica, got %+v", got)
	}
}

func TestBuildIndexLiveOnlyOmitsMissingDefault(t *testing.T) {
	t.Setenv("YERK__STATE_DIR", filepath.Join(t.TempDir(), "state"))
	root := t.TempDir()
	ws := filepath.Join(root, "devel", "yerk")
	feat := filepath.Join(ws, "feat")
	if err := os.MkdirAll(filepath.Join(feat, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{
		Workspace: config.Workspace{Style: "workspace-dir"},
		Projects:  hostProjects(root, "personal/yerk", "devel/yerk"),
	}
	r, err := project.NewResolver(cfg, fakeGit{})
	if err != nil {
		t.Fatal(err)
	}
	p := config.Project{
		Name: "yerk", Domain: "personal", Remote: "x", DefaultReplica: "main",
	}
	idx, err := r.BuildIndex([]config.Project{p})
	if err != nil {
		t.Fatal(err)
	}
	if len(idx.Resource.Projects) != 1 {
		t.Fatalf("projects: %+v", idx.Resource.Projects)
	}
	if idx.Resource.Projects[0].Workspace.Path != ws {
		t.Fatalf("ws %q", idx.Resource.Projects[0].Workspace.Path)
	}
	if len(idx.Resource.Replicas) != 1 || idx.Resource.Replicas[0].Replica != "feat" {
		t.Fatalf("want live feat only, got %+v", idx.Resource.Replicas)
	}
}

func TestLookupNameTagsMainOutsideWorkspace(t *testing.T) {
	t.Setenv("YERK__STATE_DIR", filepath.Join(t.TempDir(), "state"))
	root := t.TempDir()
	container := filepath.Join(root, "sessions")
	main := filepath.Join(root, "home", "dots")
	feat := filepath.Join(container, "dots__feat")
	if err := os.MkdirAll(filepath.Join(main, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(feat, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(container, 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{
		Workspace: config.Workspace{Style: "name-tags"},
		Projects: []config.HostProject{{
			Domain: "personal", Name: "dots", Path: container,
			WorkspaceStyle: "name-tags",
			Style: config.StyleSpec{
				Style:      "name-tags",
				MainDir:    main,
				ReplicaDir: container,
			},
		}},
	}
	r, err := project.NewResolver(cfg, fakeGit{})
	if err != nil {
		t.Fatal(err)
	}
	projects := []config.Project{{
		Name: "dots", Domain: "personal", Remote: "x", DefaultReplica: "main",
		WorkspaceStyle: "name-tags",
		Style:          config.StyleSpec{Style: "name-tags", MainDir: main, ReplicaDir: container},
	}}

	got, err := r.LookupPath(projects, filepath.Join(main, "lib"), project.LookupAny)
	if err != nil {
		t.Fatal(err)
	}
	if got.Replica == nil || got.Replica.Replica != "main" {
		t.Fatalf("want main replica at outside main_dir: %+v", got)
	}
	if got.Replica.Path != main {
		t.Fatalf("path %q want %q", got.Replica.Path, main)
	}

	got, err = r.LookupPath(projects, feat, project.LookupAny)
	if err != nil {
		t.Fatal(err)
	}
	if got.Replica == nil || got.Replica.Replica != "feat" {
		t.Fatalf("want feat: %+v", got)
	}
}

func TestLookupProjectDirReplicaSibling(t *testing.T) {
	t.Setenv("YERK__STATE_DIR", filepath.Join(t.TempDir(), "state"))
	root := t.TempDir()
	ws := filepath.Join(root, "devel", "wumpus")
	rep := filepath.Join(root, "devel", "wumpus__main")
	if err := os.MkdirAll(ws, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(rep, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{
		Workspace: config.Workspace{Style: "project-dir"},
		Projects:  []config.HostProject{{Domain: "personal", Name: "wumpus", Path: ws, WorkspaceStyle: "project-dir"}},
	}
	r, err := project.NewResolver(cfg, fakeGit{})
	if err != nil {
		t.Fatal(err)
	}
	projects := []config.Project{{
		Name: "wumpus", Domain: "personal", Remote: "x", DefaultReplica: "main",
		WorkspaceStyle: "project-dir",
	}}
	got, err := r.LookupPath(projects, filepath.Join(rep, "src"), project.LookupAny)
	if err != nil {
		t.Fatal(err)
	}
	if got.Replica == nil || got.Replica.Replica != "main" {
		t.Fatalf("want project-dir sibling replica: %+v", got)
	}
}

func TestLookupPathsAllOrError(t *testing.T) {
	t.Setenv("YERK__STATE_DIR", filepath.Join(t.TempDir(), "state"))
	root := t.TempDir()
	ws := filepath.Join(root, "devel", "yerk")
	rep := filepath.Join(ws, "main")
	if err := os.MkdirAll(filepath.Join(rep, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{
		Workspace: config.Workspace{Style: "workspace-dir"},
		Projects:  hostProjects(root, "personal/yerk", "devel/yerk"),
	}
	r, err := project.NewResolver(cfg, fakeGit{})
	if err != nil {
		t.Fatal(err)
	}
	projects := []config.Project{{Name: "yerk", Domain: "personal", Remote: "x", DefaultReplica: "main"}}

	got, err := r.LookupPaths(projects, []string{rep, ws}, project.LookupAny)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Replica == nil || got[1].Project == nil {
		t.Fatalf("batch: %+v", got)
	}

	if _, err := r.LookupPaths(projects, []string{rep, filepath.Join(root, "nowhere")}, project.LookupAny); err == nil {
		t.Fatal("mixed hit/miss should error")
	}
}

package config_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/salotz/yerk/internal/config"
)

func TestLoadMissingFiles(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("YERK__CONFIG_DIR", dir)
	t.Setenv("YERK__CONFIG", "")
	t.Setenv("YERK__CATALOG", "")

	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Workspace.Style != "workspace-dir" {
		t.Fatalf("style: got %q", cfg.Workspace.Style)
	}

	cat, err := config.LoadCatalog()
	if err != nil {
		t.Fatal(err)
	}
	if len(cat.Projects) != 0 {
		t.Fatalf("expected empty catalog, got %d", len(cat.Projects))
	}
}

func TestLoadSplitFiles(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.toml")
	catPath := filepath.Join(dir, "catalog.toml")
	if err := os.WriteFile(cfgPath, []byte(`
[workspace]
style = "project-dir"

[domains]
personal = "/tree/personal/devel"

[[projects]]
name = "odd"
domain = "personal"
path = "/elsewhere/odd"
`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(catPath, []byte(`
domains = ["personal", "work", "scratch"]
tags = ["devel"]

[[projects]]
name = "yerk"
domain = "personal"
remote = "git@example.com:salotz/yerk.git"
tags = ["devel"]
`), 0o644); err != nil {
		t.Fatal(err)
	}

	t.Setenv("YERK__CONFIG_DIR", dir)
	t.Setenv("YERK__CONFIG", "")
	t.Setenv("YERK__CATALOG", "")
	t.Setenv("YERK__WORKSPACE_STYLE", "")

	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Workspace.Style != "project-dir" {
		t.Fatalf("config: %+v", cfg.Workspace)
	}
	if cfg.Domains["personal"] != "/tree/personal/devel" {
		t.Fatalf("domains: %+v", cfg.Domains)
	}
	if len(cfg.Projects) != 1 || cfg.Projects[0].Name != "odd" {
		t.Fatalf("host projects: %+v", cfg.Projects)
	}

	cat, err := config.LoadCatalog()
	if err != nil {
		t.Fatal(err)
	}
	if len(cat.Projects) != 1 || cat.Projects[0].Name != "yerk" {
		t.Fatalf("catalog: %+v", cat.Projects)
	}
	p, ok := cat.Find("yerk")
	if !ok || p.Domain != "personal" {
		t.Fatalf("find: %+v ok=%v", p, ok)
	}
}

func TestProjectWorkspacePath(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}

	// Default: domain root + name (no host row).
	cfg := config.Config{
		Domains: map[string]string{"personal": "~/tree/personal/devel"},
	}
	got, err := cfg.ProjectWorkspacePath("personal", "yerk")
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(home, "tree/personal/devel/yerk")
	if got != want {
		t.Fatalf("default join: got %q want %q", got, want)
	}

	// Absolute host path override (no domain root needed).
	cfg = config.Config{Projects: []config.HostProject{{
		Name: "yerk", Domain: "personal", Path: "~/tree/odd/yerk",
	}}}
	got, err = cfg.ProjectWorkspacePath("personal", "yerk")
	if err != nil {
		t.Fatal(err)
	}
	want = filepath.Join(home, "tree/odd/yerk")
	if got != want {
		t.Fatalf("abs override: got %q want %q", got, want)
	}

	// Relative host path under domain root.
	cfg = config.Config{
		Domains: map[string]string{"personal": "/tree/personal"},
		Projects: []config.HostProject{{
			Name: "yerk", Domain: "personal", Path: "devel/yerk",
		}},
	}
	got, err = cfg.ProjectWorkspacePath("personal", "yerk")
	if err != nil {
		t.Fatal(err)
	}
	if got != "/tree/personal/devel/yerk" {
		t.Fatalf("relative join: got %q", got)
	}

	// Missing everything.
	_, err = (config.Config{}).ProjectWorkspacePath("personal", "missing")
	if err == nil || !strings.Contains(err.Error(), "[domains.personal]") {
		t.Fatalf("missing: %v", err)
	}

	// Relative without domain root.
	_, err = (config.Config{Projects: []config.HostProject{{
		Name: "x", Domain: "personal", Path: "relative/x",
	}}}).ProjectWorkspacePath("personal", "x")
	if err == nil || !strings.Contains(err.Error(), "relative") {
		t.Fatalf("relative no root: %v", err)
	}
}

func TestDomainRoot(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{Domains: map[string]string{
		"personal": "~/tree/personal/devel",
	}}
	root, ok, err := cfg.DomainRoot("personal")
	if err != nil || !ok {
		t.Fatalf("DomainRoot: %v ok=%v", err, ok)
	}
	want := filepath.Join(home, "tree/personal/devel")
	if root != want {
		t.Fatalf("got %q want %q", root, want)
	}
	_, ok, err = cfg.DomainRoot("missing")
	if err != nil || ok {
		t.Fatalf("missing: err=%v ok=%v", err, ok)
	}
}

func TestEnvOverrides(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.toml")
	if err := os.WriteFile(cfgPath, []byte(`
[workspace]
style = "workspace-dir"
`), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("YERK__CONFIG_DIR", dir)
	t.Setenv("YERK__CONFIG", "")
	t.Setenv("YERK__WORKSPACE_STYLE", "project-dir")

	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Workspace.Style != "project-dir" {
		t.Fatalf("style env overlay: %+v", cfg.Workspace)
	}
}

func TestFilterTag(t *testing.T) {
	t.Parallel()
	cat := config.Catalog{
		Tags: []string{"devel", "work"},
		Projects: []config.Project{
			{Name: "a", Domain: "personal", Tags: []string{"devel"}},
			{Name: "b", Domain: "personal", Tags: []string{"work"}},
			{Name: "c", Domain: "personal", Tags: []string{"devel", "work"}},
		},
	}
	got := cat.FilterTag("devel")
	if len(got) != 2 {
		t.Fatalf("got %d", len(got))
	}

	sel, err := cat.SelectByTag("devel")
	if err != nil {
		t.Fatal(err)
	}
	if len(sel) != 2 {
		t.Fatalf("SelectByTag got %d", len(sel))
	}
	_, err = cat.SelectByTag("nope")
	if err == nil || !strings.Contains(err.Error(), "unknown tag") {
		t.Fatalf("SelectByTag unknown: %v", err)
	}
	_, err = cat.SelectByTag("")
	if err == nil {
		t.Fatal("empty tag should error")
	}
	lonely := config.Catalog{
		Tags:     []string{"lonely"},
		Projects: []config.Project{{Name: "a", Domain: "personal"}},
	}
	got, err = lonely.SelectByTag("lonely")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("expected empty match, got %+v", got)
	}
}

func TestFilterDomain(t *testing.T) {
	t.Parallel()
	cat := config.Catalog{
		Projects: []config.Project{
			{Name: "a", Domain: "personal"},
			{Name: "b", Domain: "work"},
			{Name: "c", Domain: "personal"},
		},
	}
	got := cat.FilterDomain("personal")
	if len(got) != 2 {
		t.Fatalf("FilterDomain personal got %d", len(got))
	}
	got = cat.FilterDomain("work")
	if len(got) != 1 || got[0].Name != "b" {
		t.Fatalf("FilterDomain work: %+v", got)
	}
	got = cat.FilterDomain("missing")
	if len(got) != 0 {
		t.Fatalf("expected empty domain match, got %+v", got)
	}
	got = cat.FilterDomain("")
	if len(got) != 3 {
		t.Fatalf("empty domain should return all, got %d", len(got))
	}

	sel, err := cat.SelectByDomain("personal")
	if err != nil {
		t.Fatal(err)
	}
	if len(sel) != 2 {
		t.Fatalf("SelectByDomain got %d", len(sel))
	}
	_, err = cat.SelectByDomain("")
	if err == nil {
		t.Fatal("empty domain should error")
	}
	sel, err = cat.SelectByDomain("nope")
	if err != nil {
		t.Fatal(err)
	}
	if len(sel) != 0 {
		t.Fatalf("unknown domain is empty match, got %+v", sel)
	}
}

func TestCatalogValidateTags(t *testing.T) {
	t.Parallel()

	ok := config.Catalog{
		Domains: []string{"personal"},
		Tags:    []string{"devel", "work"},
		Projects: []config.Project{
			{Name: "a", Domain: "personal", Tags: []string{"devel"}},
			{Name: "b", Domain: "personal"},
		},
	}
	if err := ok.Validate(); err != nil {
		t.Fatalf("valid catalog: %v", err)
	}

	emptyVocabOK := config.Catalog{
		Domains:  []string{"personal"},
		Tags:     nil,
		Projects: []config.Project{{Name: "a", Domain: "personal"}},
	}
	if err := emptyVocabOK.Validate(); err != nil {
		t.Fatalf("empty tags + untagged projects: %v", err)
	}

	cases := []struct {
		name string
		cat  config.Catalog
		want string
	}{
		{
			name: "undeclared project tag",
			cat: config.Catalog{
				Tags:     []string{"devel"},
				Projects: []config.Project{{Name: "a", Domain: "personal", Tags: []string{"work"}}},
			},
			want: "not declared",
		},
		{
			name: "empty vocab with project tag",
			cat: config.Catalog{
				Projects: []config.Project{{Name: "a", Domain: "personal", Tags: []string{"devel"}}},
			},
			want: "not declared",
		},
		{
			name: "duplicate catalog tag",
			cat:  config.Catalog{Tags: []string{"devel", "devel"}},
			want: "duplicate",
		},
		{
			name: "duplicate project tag",
			cat: config.Catalog{
				Domains:  []string{"personal"},
				Tags:     []string{"devel"},
				Projects: []config.Project{{Name: "a", Domain: "personal", Tags: []string{"devel", "devel"}}},
			},
			want: "duplicate",
		},
		{
			name: "blank catalog tag",
			cat:  config.Catalog{Tags: []string{"  "}},
			want: "empty tag",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.cat.Validate()
			if err == nil {
				t.Fatal("expected error")
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got %v want substring %q", err, tc.want)
			}
		})
	}
}

func TestLoadStyleSpecInlineTable(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.toml")
	catPath := filepath.Join(dir, "catalog.toml")
	if err := os.WriteFile(cfgPath, []byte(`
[workspace]
style = "workspace-dir"

[domains]
personal = "/tree/personal/devel"

[[projects]]
name = "bimker"
domain = "personal"
path = "/tree/personal/devel/bimker"
workspace_style = { style = "name-tags", main_dir = "/home/u/.bimker", replica_dir = "/tree/personal/devel/bimker" }
`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(catPath, []byte(`
domains = ["personal", "work", "scratch"]
tags = []

[[projects]]
name = "bimker"
domain = "personal"
remote = "x"
workspace_style = "name-tags"
`), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("YERK__CONFIG_DIR", dir)
	t.Setenv("YERK__CONFIG", "")
	t.Setenv("YERK__CATALOG", "")
	t.Setenv("YERK__WORKSPACE_STYLE", "")

	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Projects) != 1 {
		t.Fatalf("%+v", cfg.Projects)
	}
	hp := cfg.Projects[0]
	if hp.Style.Name() != "name-tags" || hp.Style.MainDir != "/home/u/.bimker" {
		t.Fatalf("host style: %+v", hp.Style)
	}
	if hp.WorkspaceStyle != "name-tags" {
		t.Fatalf("WorkspaceStyle mirror %q", hp.WorkspaceStyle)
	}

	cat, err := config.LoadCatalog()
	if err != nil {
		t.Fatal(err)
	}
	if cat.Projects[0].Style.Name() != "name-tags" || cat.Projects[0].WorkspaceStyle != "name-tags" {
		t.Fatalf("catalog style: %+v", cat.Projects[0])
	}
}

func TestLoadCatalogRejectsUndeclaredTag(t *testing.T) {
	dir := t.TempDir()
	catPath := filepath.Join(dir, "catalog.toml")
	if err := os.WriteFile(catPath, []byte(`
[[projects]]
name = "yerk"
domain = "personal"
remote = "git@example.com:salotz/yerk.git"
tags = ["devel"]
`), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("YERK__CONFIG_DIR", dir)
	t.Setenv("YERK__CATALOG", "")
	_, err := config.LoadCatalog()
	if err == nil {
		t.Fatal("expected load error for undeclared tag")
	}
	if !strings.Contains(err.Error(), "not declared") {
		t.Fatalf("got %v", err)
	}
}

func TestLoadCatalogRejectsLegacyPath(t *testing.T) {
	dir := t.TempDir()
	catPath := filepath.Join(dir, "catalog.toml")
	if err := os.WriteFile(catPath, []byte(`
[[projects]]
name = "yerk"
domain = "personal"
remote = "git@example.com:salotz/yerk.git"
path = "~/tree/personal/devel/yerk"
`), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("YERK__CONFIG_DIR", dir)
	t.Setenv("YERK__CATALOG", "")
	_, err := config.LoadCatalog()
	if err == nil {
		t.Fatal("expected load error for legacy path")
	}
	if !strings.Contains(err.Error(), "catalog path is not supported") {
		t.Fatalf("got %v", err)
	}
}

func TestCatalogValidateDomainRequired(t *testing.T) {
	t.Parallel()
	err := (config.Catalog{
		Projects: []config.Project{{Name: "yerk", Remote: "r"}},
	}).Validate()
	if err == nil || !strings.Contains(err.Error(), "domain is required") {
		t.Fatalf("got %v", err)
	}
}

func TestCatalogResolve(t *testing.T) {
	t.Parallel()
	cat := config.Catalog{
		Projects: []config.Project{
			{Name: "yerk", Domain: "personal", Remote: "r1"},
			{Name: "wumpus", Domain: "personal", Remote: "r2"},
			{Name: "wumpus", Domain: "work", Remote: "r3"},
		},
	}
	p, ref, err := cat.Resolve("yerk")
	if err != nil || p.Domain != "personal" || ref.URI() != "yerk://personal/yerk" {
		t.Fatalf("short: p=%+v ref=%+v err=%v", p, ref, err)
	}
	p, ref, err = cat.Resolve("yerk://personal/yerk/main")
	if err != nil || !ref.IsReplica() || ref.Replica != "main" {
		t.Fatalf("uri replica: %+v err=%v", ref, err)
	}
	_, _, err = cat.Resolve("wumpus")
	if err == nil || !strings.Contains(err.Error(), "ambiguous") {
		t.Fatalf("want ambiguous, got %v", err)
	}
	p, ref, err = cat.Resolve("work/wumpus")
	if err != nil || p.Domain != "work" {
		t.Fatalf("qualified: %+v %+v %v", p, ref, err)
	}
}

func TestEffectiveSentinelsDefault(t *testing.T) {
	t.Parallel()
	got := config.EmptyCatalog().EffectiveSentinels()
	if len(got) != 1 || got[0] != ".prjx-subproject.str" {
		t.Fatalf("got %v", got)
	}
}

func TestEffectiveSentinelsCatalogTOML(t *testing.T) {
	cases := []struct {
		name string
		body string
		want []string
	}{
		{
			name: "omit table",
			body: `
domains = ["scratch"]
[[projects]]
name = "demo"
domain = "scratch"
remote = "git@example.com:x/demo.git"
`,
			want: []string{".prjx-subproject.str"},
		},
		{
			name: "table without sentinels key",
			body: `
domains = ["scratch"]
[subproject]

[[projects]]
name = "demo"
domain = "scratch"
remote = "git@example.com:x/demo.git"
`,
			want: []string{".prjx-subproject.str"},
		},
		{
			name: "empty list disables",
			body: `
domains = ["scratch"]
[subproject]
sentinels = []

[[projects]]
name = "demo"
domain = "scratch"
remote = "git@example.com:x/demo.git"
`,
			want: nil,
		},
		{
			name: "explicit list replaces default",
			body: `
domains = ["scratch"]
[subproject]
sentinels = [".other-marker"]

[[projects]]
name = "demo"
domain = "scratch"
remote = "git@example.com:x/demo.git"
`,
			want: []string{".other-marker"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "catalog.toml")
			if err := os.WriteFile(path, []byte(tc.body), 0o644); err != nil {
				t.Fatal(err)
			}
			t.Setenv("YERK__CATALOG", path)
			t.Setenv("YERK__CONFIG_DIR", dir)
			cat, err := config.LoadCatalog()
			if err != nil {
				t.Fatal(err)
			}
			got := cat.EffectiveSentinels()
			if len(got) != len(tc.want) {
				t.Fatalf("got %v want %v", got, tc.want)
			}
			for i := range tc.want {
				if got[i] != tc.want[i] {
					t.Fatalf("got %v want %v", got, tc.want)
				}
			}
		})
	}
}

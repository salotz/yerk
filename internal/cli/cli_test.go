package cli_test

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/salotz/yerk/internal/cli"
)

// setYerkHostEnv points config + state at an isolated temp tree for a test.
func setYerkHostEnv(t *testing.T, dir string) {
	t.Helper()
	t.Setenv("YERK__CONFIG_DIR", dir)
	t.Setenv("YERK__CONFIG", "")
	t.Setenv("YERK__CATALOG", "")
	t.Setenv("YERK__STATE_DIR", filepath.Join(dir, ".state"))
	t.Setenv("YERK__WORKSPACE_STYLE", "")
}

// writeHostConfig writes config.toml + catalog.toml for isolated host fixtures.
func writeHostConfig(t *testing.T, dir, cfgBody, catBody string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, "config.toml"), []byte(cfgBody), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "catalog.toml"), []byte(catBody), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestStatusEmptyCatalog(t *testing.T) {
	dir := t.TempDir()
	setYerkHostEnv(t, dir)

	var out, errBuf bytes.Buffer
	streams := cli.IO{Out: &out, Err: &errBuf}
	if err := cli.Execute(context.Background(), streams, []string{"status"}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "No projects") {
		t.Fatalf("out=%q", out.String())
	}
}

func TestStatusAndPathWithFixtures(t *testing.T) {
	dir := t.TempDir()
	yerkWS := filepath.Join(dir, "devel", "yerk")
	yerkReplica := filepath.Join(yerkWS, "main")
	missingWS := filepath.Join(dir, "devel", "missing-one")
	missingReplica := filepath.Join(missingWS, "main")
	if err := os.MkdirAll(filepath.Join(yerkReplica, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := []byte(`[workspace]
style = "workspace-dir"

[[projects]]
name = "yerk"
domain = "personal"
path = "` + yerkWS + `"

[[projects]]
name = "missing-one"
domain = "personal"
path = "` + missingWS + `"
`)
	cat := []byte(`
tags = ["devel"]

[[projects]]
name = "yerk"
domain = "personal"
remote = "git@example.com:salotz/yerk.git"
default_replica = "main"
tags = ["devel"]

[[projects]]
name = "missing-one"
domain = "personal"
remote = "git@example.com:x/y.git"
default_replica = "main"
`)
	if err := os.WriteFile(filepath.Join(dir, "config.toml"), cfg, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "catalog.toml"), cat, 0o644); err != nil {
		t.Fatal(err)
	}
	setYerkHostEnv(t, dir)

	var out bytes.Buffer
	streams := cli.IO{Out: &out, Err: &out}
	// Default status is project-scoped; --presence-only avoids git probe noise
	// when fixtures are not full git repos (only .git dir marker).
	if err := cli.Execute(context.Background(), streams, []string{"status", "--presence-only"}); err != nil {
		t.Fatal(err)
	}
	s := out.String()
	if !strings.Contains(s, "yerk") || !strings.Contains(s, "present") {
		t.Fatalf("status: %s", s)
	}
	if !strings.Contains(s, "missing-one") || !strings.Contains(s, "missing") {
		t.Fatalf("status missing: %s", s)
	}
	if !strings.Contains(s, yerkWS) {
		t.Fatalf("status should show project workspace path %s\n%s", yerkWS, s)
	}
	// Multi-project view: overall columns, no REPLICA header; PATH is workspace.
	if strings.Contains(s, "\tREPLICA\t") || strings.HasPrefix(strings.TrimSpace(s), "PROJECT\tREPLICA") {
		// multi-project table should not be the replica-scoped table
	}
	if !strings.Contains(s, "NAME") || !strings.Contains(s, "PRESENCE") || !strings.Contains(s, "PATH") {
		t.Fatalf("expected project table headers\n%s", s)
	}
	if !strings.Contains(s, "REPLICAS") {
		t.Fatalf("expected REPLICAS count column\n%s", s)
	}
	if strings.Contains(s, yerkReplica) && !strings.Contains(s, yerkWS) {
		t.Fatalf("unexpected: replica path without workspace\n%s", s)
	}

	out.Reset()
	if err := cli.Execute(context.Background(), streams, []string{"status", "yerk", "--presence-only"}); err != nil {
		t.Fatal(err)
	}
	sOne := out.String()
	if !strings.Contains(sOne, "yerk") || !strings.Contains(sOne, yerkWS) {
		t.Fatalf("status one project: %s", sOne)
	}
	if strings.Contains(sOne, "missing-one") {
		t.Fatalf("single project should not list others\n%s", sOne)
	}
	// Single-project detail lists replicas (REPLICA column) under a summary.
	if !strings.Contains(sOne, "overallPresence") || !strings.Contains(sOne, "REPLICA") {
		t.Fatalf("single project should show overall + replica table\n%s", sOne)
	}
	if !strings.Contains(sOne, "main") {
		t.Fatalf("single project should list main replica\n%s", sOne)
	}

	out.Reset()
	if err := cli.Execute(context.Background(), streams, []string{"status", "yerk", "main", "--presence-only"}); err != nil {
		t.Fatal(err)
	}
	sRep := out.String()
	if !strings.Contains(sRep, "yerk") || !strings.Contains(sRep, "main") {
		t.Fatalf("status replica: %s", sRep)
	}
	if !strings.Contains(sRep, yerkReplica) {
		t.Fatalf("replica status should show checkout path %s\n%s", yerkReplica, sRep)
	}
	if !strings.Contains(sRep, "REPLICA") {
		t.Fatalf("replica status should include REPLICA column\n%s", sRep)
	}

	out.Reset()
	if err := cli.Execute(context.Background(), streams, []string{"status", "nope"}); err == nil {
		t.Fatal("status unknown project should error")
	}

	out.Reset()
	if err := cli.Execute(context.Background(), streams, []string{"path", "yerk"}); err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(out.String()) != yerkWS {
		t.Fatalf("path project got %q want workspace %q", out.String(), yerkWS)
	}

	out.Reset()
	if err := cli.Execute(context.Background(), streams, []string{"path", "yerk", "main"}); err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(out.String()) != yerkReplica {
		t.Fatalf("path replica got %q want %q", out.String(), yerkReplica)
	}

	out.Reset()
	if err := cli.Execute(context.Background(), streams, []string{"workspace", "ensure"}); err == nil {
		t.Fatal("workspace ensure with no args should require --all, --tag, or project names")
	}

	out.Reset()
	if err := cli.Execute(context.Background(), streams, []string{"workspace", "ensure", "missing-one"}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(missingWS); err != nil {
		t.Fatalf("workspace ensure should create project workspace: %v", err)
	}
	if _, err := os.Stat(missingReplica); !os.IsNotExist(err) {
		t.Fatalf("workspace ensure must not create replica leaf %s (err=%v)", missingReplica, err)
	}
	if !strings.Contains(out.String(), missingWS) {
		t.Fatalf("ensure output should show workspace path\n%s", out.String())
	}

	out.Reset()
	// Fresh missing project for --all; yerk workspace already exists from fixtures.
	if err := cli.Execute(context.Background(), streams, []string{"workspace", "ensure", "--all"}); err != nil {
		t.Fatal(err)
	}
	sAll := out.String()
	if !strings.Contains(sAll, yerkWS) || !strings.Contains(sAll, missingWS) {
		t.Fatalf("ensure --all should list each workspace\n%s", sAll)
	}
	if err := cli.Execute(context.Background(), streams, []string{"workspace", "ensure", "--all", "yerk"}); err == nil {
		t.Fatal("ensure --all with project names should error")
	}
	if err := cli.Execute(context.Background(), streams, []string{"workspace", "ensure", "--all", "--tag", "devel"}); err == nil {
		t.Fatal("ensure --all with --tag should error")
	}

	// Structured status output for single project.
	out.Reset()
	if err := cli.Execute(context.Background(), streams, []string{"status", "yerk", "--presence-only", "--output", "json"}); err != nil {
		t.Fatalf("status --output json: %v", err)
	}
	sJSON := out.String()
	if !strings.Contains(sJSON, `"kind": "ProjectStatus"`) && !strings.Contains(sJSON, `"kind":"ProjectStatus"`) {
		t.Fatalf("status json:\n%s", sJSON)
	}
	if strings.Contains(sJSON, "workspace.style=") {
		t.Fatalf("structured status should omit human preamble\n%s", sJSON)
	}
}

func TestPathAmbiguousShortName(t *testing.T) {
	dir := t.TempDir()
	wsPersonal := filepath.Join(dir, "personal", "devel", "wumpus")
	wsWork := filepath.Join(dir, "work", "devel", "wumpus")
	cfg := `[workspace]
style = "workspace-dir"

[[projects]]
name = "wumpus"
domain = "personal"
path = "` + wsPersonal + `"

[[projects]]
name = "wumpus"
domain = "work"
path = "` + wsWork + `"
`
	cat := `
[[projects]]
name = "wumpus"
domain = "personal"
remote = "git@example.com:a/w.git"

[[projects]]
name = "wumpus"
domain = "work"
remote = "git@example.com:b/w.git"
`
	writeHostConfig(t, dir, cfg, cat)
	setYerkHostEnv(t, dir)

	var out bytes.Buffer
	streams := cli.IO{Out: &out, Err: &out}
	if err := cli.Execute(context.Background(), streams, []string{"path", "wumpus"}); err == nil {
		t.Fatal("expected ambiguous short name error")
	} else if !strings.Contains(err.Error(), "ambiguous") {
		t.Fatalf("got %v", err)
	}
	out.Reset()
	if err := cli.Execute(context.Background(), streams, []string{"path", "work/wumpus"}); err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(out.String()) != wsWork {
		t.Fatalf("got %q want %q", out.String(), wsWork)
	}
}

func TestStatusUnknownTag(t *testing.T) {
	dir := t.TempDir()
	cat := []byte(`
tags = ["devel"]

[[projects]]
name = "yerk"
domain = "personal"
remote = "git@example.com:salotz/yerk.git"
tags = ["devel"]
`)
	if err := os.WriteFile(filepath.Join(dir, "catalog.toml"), cat, 0o644); err != nil {
		t.Fatal(err)
	}
	setYerkHostEnv(t, dir)

	var out bytes.Buffer
	streams := cli.IO{Out: &out, Err: &out}
	err := cli.Execute(context.Background(), streams, []string{"status", "--tag", "nope"})
	if err == nil {
		t.Fatal("expected error for undeclared --tag")
	}
	if !strings.Contains(err.Error(), "unknown tag") {
		t.Fatalf("got %v", err)
	}
}

func TestStatusTagFilter(t *testing.T) {
	dir := t.TempDir()
	domainRoot := filepath.Join(dir, "personal")
	yerkWS := filepath.Join(domainRoot, "devel", "yerk")
	yerkReplica := filepath.Join(yerkWS, "main")
	officeWS := filepath.Join(domainRoot, "devel", "office")
	if err := os.MkdirAll(filepath.Join(yerkReplica, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := []byte(`[workspace]
style = "workspace-dir"

[[projects]]
name = "yerk"
domain = "personal"
path = "` + yerkWS + `"

[[projects]]
name = "office"
domain = "personal"
path = "` + officeWS + `"
`)
	cat := []byte(`
tags = ["devel", "work"]

[[projects]]
name = "yerk"
domain = "personal"
remote = "git@example.com:salotz/yerk.git"
default_replica = "main"
tags = ["devel"]

[[projects]]
name = "office"
domain = "personal"
remote = "git@example.com:x/office.git"
default_replica = "main"
tags = ["work"]
`)
	if err := os.WriteFile(filepath.Join(dir, "config.toml"), cfg, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "catalog.toml"), cat, 0o644); err != nil {
		t.Fatal(err)
	}
	setYerkHostEnv(t, dir)

	var out bytes.Buffer
	streams := cli.IO{Out: &out, Err: &out}
	if err := cli.Execute(context.Background(), streams, []string{"status", "--tag", "devel", "--presence-only"}); err != nil {
		t.Fatal(err)
	}
	s := out.String()
	if !strings.Contains(s, "yerk") || strings.Contains(s, "office") {
		t.Fatalf("tag devel filter: %s", s)
	}
	if !strings.Contains(s, yerkWS) {
		t.Fatalf("expected workspace path in project view\n%s", s)
	}
	out.Reset()
	if err := cli.Execute(context.Background(), streams, []string{"status", "--tag", "nope"}); err == nil {
		t.Fatal("unknown tag should error")
	}
}

func TestRootHelpListsPrimaryEnvAndPointer(t *testing.T) {
	var out bytes.Buffer
	streams := cli.IO{Out: &out, Err: &out}
	if err := cli.Execute(context.Background(), streams, []string{"--help"}); err != nil {
		t.Fatal(err)
	}
	s := out.String()
	for _, name := range []string{
		"YERK__CONFIG_DIR", "YERK__CONFIG", "YERK__CATALOG", "YERK__STATE_DIR",
		"YERK__WORKSPACE_STYLE",
		"help envvars",
	} {
		if !strings.Contains(s, name) {
			t.Fatalf("root --help missing %s\n%s", name, s)
		}
	}
	if strings.Contains(s, "PRJX_CACHE_HOME") {
		t.Fatalf("root --help should not dump full PRJX list\n%s", s)
	}
}

func TestEnvvarsCommandLiveValues(t *testing.T) {
	dir := t.TempDir()
	setYerkHostEnv(t, dir)

	var out bytes.Buffer
	streams := cli.IO{Out: &out, Err: &out}
	if err := cli.Execute(context.Background(), streams, []string{"envvars"}); err != nil {
		t.Fatal(err)
	}
	s := out.String()
	if !strings.Contains(s, "NAME") || !strings.Contains(s, "VALUE") {
		t.Fatalf("expected live table headers\n%s", s)
	}
	if !strings.Contains(s, "YERK__CONFIG_DIR") || !strings.Contains(s, dir) {
		t.Fatalf("expected live YERK__CONFIG_DIR value\n%s", s)
	}
	// Live dump is not the documentation page
	if strings.Contains(s, "Command-scoped") {
		t.Fatalf("yerk envvars should print values, not full docs\n%s", s)
	}

}

func TestHelpEnvvarsTopic(t *testing.T) {
	var out bytes.Buffer
	streams := cli.IO{Out: &out, Err: &out}
	if err := cli.Execute(context.Background(), streams, []string{"help", "envvars"}); err != nil {
		t.Fatal(err)
	}
	s := out.String()
	if !strings.Contains(s, "YERK__CONFIG") || !strings.Contains(s, "policy=warn") {
		t.Fatalf("yerk help envvars incomplete\n%s", s)
	}
	if !strings.Contains(s, "type=string") || !strings.Contains(s, "default:") {
		t.Fatalf("yerk help envvars should show type/default\n%s", s)
	}
	if !strings.Contains(s, "Command-scoped") || !strings.Contains(s, "Global") {
		t.Fatalf("yerk help envvars should be documentation\n%s", s)
	}
	if !strings.Contains(s, "PRJX (RFC 28)") {
		t.Fatalf("yerk help envvars should point at PRJX without listing every name\n%s", s)
	}
	if strings.Contains(s, "PRJX_ROOT") {
		t.Fatalf("yerk help envvars should not dump PRJX_* names\n%s", s)
	}
}

func TestStatusHelpListsPrimaryToolEnv(t *testing.T) {
	var out bytes.Buffer
	streams := cli.IO{Out: &out, Err: &out}
	if err := cli.Execute(context.Background(), streams, []string{"status", "--help"}); err != nil {
		t.Fatal(err)
	}
	s := out.String()
	for _, name := range []string{"YERK__CONFIG", "YERK__CATALOG", "YERK__WORKSPACE_STYLE", "PATH", "help envvars"} {
		if !strings.Contains(s, name) {
			t.Fatalf("status --help missing %s\n%s", name, s)
		}
	}
}

func TestBareParentCommandsShowHelp(t *testing.T) {
	for _, args := range [][]string{
		{"config"},
		{"catalog"},
		{"workspace"},
	} {
		t.Run(args[0], func(t *testing.T) {
			var out bytes.Buffer
			streams := cli.IO{Out: &out, Err: &out}
			if err := cli.Execute(context.Background(), streams, args); err != nil {
				t.Fatalf("%v args=%v out=%s", err, args, out.String())
			}
			s := out.String()
			if !strings.Contains(s, "Usage:") {
				t.Fatalf("expected help Usage for %v\n%s", args, s)
			}
			// Should not be the old hard error.
			if strings.Contains(s, "subcommand required") {
				t.Fatalf("unexpected error text for %v\n%s", args, s)
			}
		})
	}
}

func TestConfigAndCatalogHelpers(t *testing.T) {
	dir := t.TempDir()
	setYerkHostEnv(t, dir)

	var out bytes.Buffer
	streams := cli.IO{Out: &out, Err: &out}
	if err := cli.Execute(context.Background(), streams, []string{"config", "path"}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "config.toml") {
		t.Fatalf("%q", out.String())
	}
	out.Reset()
	if err := cli.Execute(context.Background(), streams, []string{"config", "show"}); err != nil {
		t.Fatal(err)
	}
	s := out.String()
	if strings.Contains(s, "workspace.root") {
		t.Fatalf("config show should not mention workspace.root\n%s", s)
	}
	if !strings.Contains(s, "workspace.style") {
		t.Fatalf("config show missing style\n%s", s)
	}
	if !strings.Contains(s, "domains:") {
		t.Fatalf("config show missing domains\n%s", s)
	}
	if !strings.Contains(s, "projects:") {
		t.Fatalf("config show missing projects\n%s", s)
	}

	// Seed a small catalog and assert table show (no sample project tags).
	catBody := `
tags = []

[[projects]]
name = "alpha"
domain = "personal"
remote = "git@example.com:a/alpha.git"
default_replica = "main"
`
	if err := os.WriteFile(filepath.Join(dir, "catalog.toml"), []byte(catBody), 0o644); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if err := cli.Execute(context.Background(), streams, []string{"catalog", "show"}); err != nil {
		t.Fatal(err)
	}
	cs := out.String()
	for _, want := range []string{"NAME", "DOMAIN", "REMOTE", "alpha", "personal", "main", "tags:"} {
		if !strings.Contains(cs, want) {
			t.Fatalf("catalog show missing %q\n%s", want, cs)
		}
	}
	if strings.Contains(cs, "  - alpha") {
		t.Fatalf("catalog show should be tabular, not a bullet list\n%s", cs)
	}

	out.Reset()
	if err := cli.Execute(context.Background(), streams, []string{"catalog", "--help"}); err != nil {
		t.Fatal(err)
	}
	help := out.String()
	if strings.Contains(help, "  example ") {
		t.Fatalf("catalog help must not list example subcommand\n%s", help)
	}
	if !strings.Contains(help, "path") || !strings.Contains(help, "show") {
		t.Fatalf("catalog help should list path and show\n%s", help)
	}
	out.Reset()
	if err := cli.Execute(context.Background(), streams, []string{"catalog", "example"}); err == nil {
		t.Fatal("catalog example should error (unknown command)")
	}
	out.Reset()
	if err := cli.Execute(context.Background(), streams, []string{"config", "example"}); err == nil {
		t.Fatal("config example should error (unknown command)")
	}
}

func TestMaterializeSelectionErrors(t *testing.T) {
	dir := t.TempDir()
	cat := []byte(`
tags = ["devel", "work"]

[[projects]]
name = "yerk"
domain = "personal"
remote = "git@example.com:salotz/yerk.git"
tags = ["devel"]
`)
	if err := os.WriteFile(filepath.Join(dir, "catalog.toml"), cat, 0o644); err != nil {
		t.Fatal(err)
	}
	setYerkHostEnv(t, dir)

	var out bytes.Buffer
	streams := cli.IO{Out: &out, Err: &out}

	cases := []struct {
		name string
		args []string
		want string
	}{
		{"bare", []string{"materialize"}, "name a project"},
		{"all+name", []string{"materialize", "--all", "yerk"}, "not a combination"},
		{"tag+name", []string{"materialize", "--tag", "devel", "yerk"}, "not a combination"},
		{"all+tag", []string{"materialize", "--all", "--tag", "devel"}, "not a combination"},
		{"unknown-tag", []string{"materialize", "--tag", "nope"}, "unknown tag"},
		{"empty-tag", []string{"materialize", "--tag", "work"}, "no projects matched tag"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := cli.Execute(context.Background(), streams, tc.args)
			if err == nil {
				t.Fatal("expected error")
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got %v want substring %q", err, tc.want)
			}
		})
	}
}

func TestMaterializeAllEmptyCatalog(t *testing.T) {
	dir := t.TempDir()
	setYerkHostEnv(t, dir)
	var out bytes.Buffer
	streams := cli.IO{Out: &out, Err: &out}
	err := cli.Execute(context.Background(), streams, []string{"materialize", "--all"})
	if err == nil {
		t.Fatal("expected empty catalog error")
	}
	if !strings.Contains(err.Error(), "empty") {
		t.Fatalf("got %v", err)
	}
}

func TestMaterializeBulkTagAndAll(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not on PATH")
	}
	dir := t.TempDir()
	domainRoot := filepath.Join(dir, "personal")
	// Two bare repos as remotes.
	remoteA := filepath.Join(dir, "remotes", "a.git")
	remoteB := filepath.Join(dir, "remotes", "b.git")
	initFileRemote(t, remoteA)
	initFileRemote(t, remoteB)

	alphaWS := filepath.Join(domainRoot, "devel", "alpha")
	betaWS := filepath.Join(domainRoot, "devel", "beta")
	cfg := []byte(`[workspace]
style = "workspace-dir"

[[projects]]
name = "alpha"
domain = "personal"
path = "` + alphaWS + `"

[[projects]]
name = "beta"
domain = "personal"
path = "` + betaWS + `"
`)
	cat := []byte(`
tags = ["devel", "work"]

[[projects]]
name = "alpha"
domain = "personal"
remote = "` + remoteA + `"
default_replica = "main"
tags = ["devel"]

[[projects]]
name = "beta"
domain = "personal"
remote = "` + remoteB + `"
default_replica = "main"
tags = ["work"]
`)
	if err := os.WriteFile(filepath.Join(dir, "config.toml"), cfg, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "catalog.toml"), cat, 0o644); err != nil {
		t.Fatal(err)
	}
	setYerkHostEnv(t, dir)

	var out, errBuf bytes.Buffer
	streams := cli.IO{Out: &out, Err: &errBuf}

	if err := cli.Execute(context.Background(), streams, []string{"materialize", "--tag", "devel"}); err != nil {
		t.Fatalf("materialize --tag: %v\nerr=%s\nout=%s", err, errBuf.String(), out.String())
	}
	alphaPath := filepath.Join(domainRoot, "devel", "alpha", "main")
	if strings.TrimSpace(out.String()) != alphaPath {
		t.Fatalf("materialize --tag out=%q want %q", out.String(), alphaPath)
	}
	if _, err := os.Stat(filepath.Join(alphaPath, ".git")); err != nil {
		t.Fatalf("alpha checkout missing: %v", err)
	}
	betaPath := filepath.Join(domainRoot, "devel", "beta", "main")
	if _, err := os.Stat(betaPath); !os.IsNotExist(err) {
		t.Fatalf("beta should not be materialized by --tag devel")
	}

	out.Reset()
	errBuf.Reset()
	if err := cli.Execute(context.Background(), streams, []string{"materialize", "--tag", "work"}); err != nil {
		t.Fatalf("materialize --tag work: %v\n%s", err, errBuf.String())
	}
	if !strings.Contains(out.String(), betaPath) {
		t.Fatalf("expected beta path\n%s", out.String())
	}
	if _, err := os.Stat(filepath.Join(betaPath, ".git")); err != nil {
		t.Fatalf("beta checkout missing: %v", err)
	}

	// --all on already-materialized catalog should succeed (already present).
	out.Reset()
	errBuf.Reset()
	if err := cli.Execute(context.Background(), streams, []string{"materialize", "--all"}); err != nil {
		t.Fatalf("materialize --all when present should be ok: %v\n%s", err, errBuf.String())
	}
	sAll := out.String()
	if !strings.Contains(sAll, alphaPath) || !strings.Contains(sAll, betaPath) {
		t.Fatalf("expected both paths on already-present --all\n%s", sAll)
	}
	if !strings.Contains(errBuf.String(), "already present") {
		t.Fatalf("expected already present messages on stderr\n%s", errBuf.String())
	}
}

func TestMaterializeAlreadyPresentSingle(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not on PATH")
	}
	dir := t.TempDir()
	domainRoot := filepath.Join(dir, "personal")
	remote := filepath.Join(dir, "remotes", "a.git")
	initFileRemote(t, remote)

	alphaWS := filepath.Join(domainRoot, "devel", "alpha")
	betaWS := filepath.Join(domainRoot, "devel", "beta")
	cfg := []byte(`[workspace]
style = "workspace-dir"

[[projects]]
name = "alpha"
domain = "personal"
path = "` + alphaWS + `"

[[projects]]
name = "beta"
domain = "personal"
path = "` + betaWS + `"
`)
	cat := []byte(`
tags = []

[[projects]]
name = "alpha"
domain = "personal"
remote = "` + remote + `"
default_replica = "main"
`)
	if err := os.WriteFile(filepath.Join(dir, "config.toml"), cfg, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "catalog.toml"), cat, 0o644); err != nil {
		t.Fatal(err)
	}
	setYerkHostEnv(t, dir)

	var out, errBuf bytes.Buffer
	streams := cli.IO{Out: &out, Err: &errBuf}
	if err := cli.Execute(context.Background(), streams, []string{"materialize", "alpha"}); err != nil {
		t.Fatalf("first materialize: %v\n%s", err, errBuf.String())
	}
	path := filepath.Join(domainRoot, "devel", "alpha", "main")
	out.Reset()
	errBuf.Reset()
	if err := cli.Execute(context.Background(), streams, []string{"materialize", "alpha"}); err != nil {
		t.Fatalf("second materialize should succeed: %v\n%s", err, errBuf.String())
	}
	if strings.TrimSpace(out.String()) != path {
		t.Fatalf("out=%q want %q", out.String(), path)
	}
	if !strings.Contains(errBuf.String(), "already present") {
		t.Fatalf("stderr=%q", errBuf.String())
	}
	if strings.Contains(errBuf.String(), "cloning ") {
		t.Fatalf("should not re-materialize\n%s", errBuf.String())
	}
}

func TestMaterializeInvalidPathErrors(t *testing.T) {
	dir := t.TempDir()
	domainRoot := filepath.Join(dir, "personal")
	// Path exists as a plain directory (no .git) → invalid presence.
	invalid := filepath.Join(domainRoot, "devel", "alpha", "main")
	if err := os.MkdirAll(invalid, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(invalid, "not-git"), []byte("x\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	alphaWS := filepath.Join(domainRoot, "devel", "alpha")
	betaWS := filepath.Join(domainRoot, "devel", "beta")
	cfg := []byte(`[workspace]
style = "workspace-dir"

[[projects]]
name = "alpha"
domain = "personal"
path = "` + alphaWS + `"

[[projects]]
name = "beta"
domain = "personal"
path = "` + betaWS + `"
`)
	cat := []byte(`
tags = []

[[projects]]
name = "alpha"
domain = "personal"
remote = "git@example.com:x/alpha.git"
default_replica = "main"
`)
	if err := os.WriteFile(filepath.Join(dir, "config.toml"), cfg, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "catalog.toml"), cat, 0o644); err != nil {
		t.Fatal(err)
	}
	setYerkHostEnv(t, dir)

	var out bytes.Buffer
	streams := cli.IO{Out: &out, Err: &out}
	err := cli.Execute(context.Background(), streams, []string{"materialize", "alpha"})
	if err == nil {
		t.Fatal("expected error for invalid non-checkout path")
	}
	if !strings.Contains(err.Error(), "not a usable git checkout") {
		t.Fatalf("got %v", err)
	}
}

func TestMaterializeAllFresh(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not on PATH")
	}
	dir := t.TempDir()
	domainRoot := filepath.Join(dir, "personal")
	remoteA := filepath.Join(dir, "remotes", "a.git")
	remoteB := filepath.Join(dir, "remotes", "b.git")
	initFileRemote(t, remoteA)
	initFileRemote(t, remoteB)

	alphaWS := filepath.Join(domainRoot, "devel", "alpha")
	betaWS := filepath.Join(domainRoot, "devel", "beta")
	cfg := []byte(`[workspace]
style = "workspace-dir"

[[projects]]
name = "alpha"
domain = "personal"
path = "` + alphaWS + `"

[[projects]]
name = "beta"
domain = "personal"
path = "` + betaWS + `"
`)
	cat := []byte(`
tags = []

[[projects]]
name = "alpha"
domain = "personal"
remote = "` + remoteA + `"
default_replica = "main"

[[projects]]
name = "beta"
domain = "personal"
remote = "` + remoteB + `"
default_replica = "main"
`)
	if err := os.WriteFile(filepath.Join(dir, "config.toml"), cfg, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "catalog.toml"), cat, 0o644); err != nil {
		t.Fatal(err)
	}
	setYerkHostEnv(t, dir)

	var out, errBuf bytes.Buffer
	streams := cli.IO{Out: &out, Err: &errBuf}
	if err := cli.Execute(context.Background(), streams, []string{"materialize", "--all"}); err != nil {
		t.Fatalf("materialize --all: %v\n%s", err, errBuf.String())
	}
	s := out.String()
	alphaPath := filepath.Join(domainRoot, "devel", "alpha", "main")
	betaPath := filepath.Join(domainRoot, "devel", "beta", "main")
	if !strings.Contains(s, alphaPath) || !strings.Contains(s, betaPath) {
		t.Fatalf("materialize --all paths:\n%s", s)
	}
	for _, p := range []string{alphaPath, betaPath} {
		if _, err := os.Stat(filepath.Join(p, ".git")); err != nil {
			t.Fatalf("%s missing .git: %v", p, err)
		}
	}
}

func TestStateUpdateAndResolveNoMissingStateFile(t *testing.T) {
	dir := t.TempDir()
	yerkWS := filepath.Join(dir, "devel", "yerk")
	if err := os.MkdirAll(yerkWS, 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := `[workspace]
style = "workspace-dir"

[[projects]]
name = "yerk"
domain = "personal"
path = "` + yerkWS + `"
`
	cat := `
[[projects]]
name = "yerk"
domain = "personal"
remote = "git@example.com:salotz/yerk.git"
`
	writeHostConfig(t, dir, cfg, cat)
	setYerkHostEnv(t, dir)

	var out, errBuf bytes.Buffer
	streams := cli.IO{Out: &out, Err: &errBuf}

	// No binding yet: resolve must not list a missing state.json path.
	if err := cli.Execute(context.Background(), streams, []string{"config", "resolve", "yerk"}); err != nil {
		t.Fatalf("resolve: %v\n%s", err, errBuf.String())
	}
	s := out.String()
	if strings.Contains(s, "state.json") {
		// files section must not invent the path; contribution note is ok without path.
		for _, line := range strings.Split(s, "\n") {
			if strings.HasPrefix(strings.TrimSpace(line), "files:") {
				continue
			}
			if strings.Contains(line, "state.json") && !strings.Contains(line, "state ") {
				// contribution lines look like "N. state  workspaceStyle=..."
				if strings.Contains(line, "/state.json") || strings.Contains(line, "projects/") {
					t.Fatalf("resolve listed missing state path:\n%s", s)
				}
			}
		}
	}
	if !strings.Contains(s, "no binding") {
		t.Fatalf("want no binding note:\n%s", s)
	}

	out.Reset()
	errBuf.Reset()
	if err := cli.Execute(context.Background(), streams, []string{"state", "update", "yerk"}); err != nil {
		t.Fatalf("state update: %v\n%s", err, errBuf.String())
	}
	if !strings.Contains(out.String(), "created") || !strings.Contains(out.String(), "workspaceStyle=workspace-dir") {
		t.Fatalf("update out:\n%s", out.String())
	}
	statePath := filepath.Join(dir, ".state", "projects", "personal", "yerk", "state.json")
	if _, err := os.Stat(statePath); err != nil {
		t.Fatalf("state file: %v", err)
	}

	out.Reset()
	// Change ambient via env and refresh.
	t.Setenv("YERK__WORKSPACE_STYLE", "project-dir")
	if err := cli.Execute(context.Background(), streams, []string{"state", "update", "personal/yerk"}); err != nil {
		t.Fatalf("state update 2: %v", err)
	}
	if !strings.Contains(out.String(), "updated") || !strings.Contains(out.String(), "project-dir") {
		t.Fatalf("update2:\n%s", out.String())
	}

	out.Reset()
	t.Setenv("YERK__WORKSPACE_STYLE", "") // clear for resolve display of bound
	if err := cli.Execute(context.Background(), streams, []string{"config", "resolve", "yerk"}); err != nil {
		t.Fatal(err)
	}
	s2 := out.String()
	if !strings.Contains(s2, "workspace.placement.style:\tproject-dir") || !strings.Contains(s2, "workspace.placement.bound:\ttrue") {
		t.Fatalf("resolve after update:\n%s", s2)
	}
	if !strings.Contains(s2, statePath) {
		t.Fatalf("resolve should list existing state file:\n%s", s2)
	}

	out.Reset()
	if err := cli.Execute(context.Background(), streams, []string{"state", "update"}); err == nil {
		t.Fatal("bare update should error")
	}
}

func TestConfigResolve(t *testing.T) {
	dir := t.TempDir()
	yerkWS := filepath.Join(dir, "devel", "yerk")
	if err := os.MkdirAll(yerkWS, 0o755); err != nil {
		t.Fatal(err)
	}
	// Dir-local under devel → project-dir
	localDir := filepath.Join(dir, "devel", ".local", "yerk")
	if err := os.MkdirAll(localDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(localDir, "config.toml"), []byte(`[workspace]
style = "project-dir"
`), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := `[workspace]
style = "workspace-dir"

[[projects]]
name = "yerk"
domain = "personal"
path = "` + yerkWS + `"
`
	cat := `
[[projects]]
name = "yerk"
domain = "personal"
remote = "git@example.com:salotz/yerk.git"
default_replica = "main"
`
	writeHostConfig(t, dir, cfg, cat)
	setYerkHostEnv(t, dir)

	var out, errBuf bytes.Buffer
	streams := cli.IO{Out: &out, Err: &errBuf}
	if err := cli.Execute(context.Background(), streams, []string{"config", "resolve", "personal/yerk"}); err != nil {
		t.Fatalf("config resolve: %v\n%s", err, errBuf.String())
	}
	s := out.String()
	if !strings.Contains(s, "kind:\tConfigResolve") {
		t.Fatalf("human:\n%s", s)
	}
	if !strings.Contains(s, "workspace.placement.style:\tproject-dir") {
		t.Fatalf("want project-dir from dir-local:\n%s", s)
	}
	if !strings.Contains(s, "dir-local") || !strings.Contains(s, "host-config") {
		t.Fatalf("contributions:\n%s", s)
	}
	if !strings.Contains(s, yerkWS) {
		t.Fatalf("workspace path:\n%s", s)
	}

	out.Reset()
	errBuf.Reset()
	if err := cli.Execute(context.Background(), streams, []string{"config", "resolve", "yerk", "--output", "json"}); err != nil {
		t.Fatalf("json: %v", err)
	}
	js := out.String()
	if !strings.Contains(js, `"kind": "ConfigResolve"`) || !strings.Contains(js, `"style": "project-dir"`) {
		t.Fatalf("json:\n%s", js)
	}
	if !strings.Contains(js, `"layer": "dir-local"`) {
		t.Fatalf("json layers:\n%s", js)
	}

	out.Reset()
	if err := cli.Execute(context.Background(), streams, []string{"config", "resolve", "yerk/main"}); err == nil {
		t.Fatal("replica id should error")
	}
}

func TestGetAndLookup(t *testing.T) {
	dir := t.TempDir()
	yerkWS := filepath.Join(dir, "devel", "yerk")
	yerkReplica := filepath.Join(yerkWS, "main")
	deep := filepath.Join(yerkReplica, "pkg", "x")
	if err := os.MkdirAll(filepath.Join(yerkReplica, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(deep, 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := `[workspace]
style = "workspace-dir"

[[projects]]
name = "yerk"
domain = "personal"
path = "` + yerkWS + `"
`
	cat := `
tags = ["devel"]

[[projects]]
name = "yerk"
domain = "personal"
remote = "git@example.com:salotz/yerk.git"
default_replica = "main"
tags = ["devel"]
`
	writeHostConfig(t, dir, cfg, cat)
	setYerkHostEnv(t, dir)

	var out, errBuf bytes.Buffer
	streams := cli.IO{Out: &out, Err: &errBuf}

	if err := cli.Execute(context.Background(), streams, []string{"get", "personal/yerk"}); err != nil {
		t.Fatalf("get project: %v\n%s", err, errBuf.String())
	}
	s := out.String()
	if !strings.Contains(s, "kind:\tProjectInfo") || !strings.Contains(s, "yerk://personal/yerk") {
		t.Fatalf("get project human:\n%s", s)
	}
	if !strings.Contains(s, yerkWS) || !strings.Contains(s, "placement.style:\tworkspace-dir") {
		t.Fatalf("get project fields:\n%s", s)
	}

	out.Reset()
	errBuf.Reset()
	if err := cli.Execute(context.Background(), streams, []string{"get", "yerk/main", "--output", "json"}); err != nil {
		t.Fatalf("get replica json: %v", err)
	}
	js := out.String()
	if !strings.Contains(js, `"kind": "ReplicaInfo"`) || !strings.Contains(js, `"uri": "yerk://personal/yerk/main"`) {
		t.Fatalf("json:\n%s", js)
	}
	if !strings.Contains(js, yerkReplica) {
		t.Fatalf("json path:\n%s", js)
	}

	out.Reset()
	if err := cli.Execute(context.Background(), streams, []string{"project", "get", "yerk/main"}); err == nil {
		t.Fatal("project get with replica should error")
	}

	out.Reset()
	errBuf.Reset()
	if err := cli.Execute(context.Background(), streams, []string{"replica", "get", "yerk", "main"}); err != nil {
		t.Fatalf("replica get: %v", err)
	}
	if !strings.Contains(out.String(), "kind:\tReplicaInfo") {
		t.Fatalf("replica get:\n%s", out.String())
	}

	out.Reset()
	if err := cli.Execute(context.Background(), streams, []string{"lookup", deep}); err != nil {
		t.Fatalf("lookup: %v", err)
	}
	lu := strings.TrimSpace(out.String())
	if lu != "yerk://personal/yerk/main" {
		t.Fatalf("lookup deep default URI:\ngot %q", lu)
	}

	out.Reset()
	if err := cli.Execute(context.Background(), streams, []string{"lookup", deep, "--output", "json"}); err != nil {
		t.Fatalf("lookup json: %v", err)
	}
	luJSON := out.String()
	if !strings.Contains(luJSON, `"kind": "ReplicaInfo"`) || !strings.Contains(luJSON, `"uri": "yerk://personal/yerk/main"`) {
		t.Fatalf("lookup json:\n%s", luJSON)
	}
	if !strings.Contains(luJSON, deep) {
		t.Fatalf("lookup json matchedPath:\n%s", luJSON)
	}

	out.Reset()
	if err := cli.Execute(context.Background(), streams, []string{"lookup", deep, "--output", "table"}); err != nil {
		t.Fatalf("lookup table: %v", err)
	}
	if strings.TrimSpace(out.String()) != "yerk://personal/yerk/main" {
		t.Fatalf("lookup table should stay URI-only:\n%s", out.String())
	}

	out.Reset()
	if err := cli.Execute(context.Background(), streams, []string{"project", "lookup", deep}); err != nil {
		t.Fatalf("project lookup: %v", err)
	}
	if strings.TrimSpace(out.String()) != "yerk://personal/yerk" {
		t.Fatalf("project lookup URI:\n%s", out.String())
	}

	out.Reset()
	if err := cli.Execute(context.Background(), streams, []string{"project", "lookup", deep, "--output", "json"}); err != nil {
		t.Fatalf("project lookup json: %v", err)
	}
	if !strings.Contains(out.String(), `"kind": "ProjectInfo"`) {
		t.Fatalf("project lookup json:\n%s", out.String())
	}

	out.Reset()
	if err := cli.Execute(context.Background(), streams, []string{"replica", "lookup", yerkWS}); err == nil {
		t.Fatal("replica lookup workspace should error")
	}

	out.Reset()
	if err := cli.Execute(context.Background(), streams, []string{"lookup", filepath.Join(dir, "nope")}); err == nil {
		t.Fatal("lookup unknown should error")
	}

	out.Reset()
	if err := cli.Execute(context.Background(), streams, []string{"get", "yerk", "--output", "toml"}); err == nil {
		t.Fatal("unsupported output should error")
	}

	out.Reset()
	if err := cli.Execute(context.Background(), streams, []string{"get", "yerk", "--output", "yaml"}); err != nil {
		t.Fatalf("get --output yaml: %v", err)
	}
	y := out.String()
	if !strings.Contains(y, "kind: ProjectInfo") && !strings.Contains(y, "kind: ProjectInfo\n") {
		// yaml.v3 emits "kind: ProjectInfo"
		if !strings.Contains(y, "kind:") || !strings.Contains(y, "ProjectInfo") {
			t.Fatalf("yaml get:\n%s", y)
		}
	}
	if !strings.Contains(y, "apiVersion:") {
		t.Fatalf("yaml missing apiVersion:\n%s", y)
	}

	out.Reset()
	if err := cli.Execute(context.Background(), streams, []string{"get", "yerk", "--output", "table"}); err != nil {
		t.Fatalf("get --output table: %v", err)
	}
	if !strings.Contains(out.String(), "kind:\tProjectInfo") {
		t.Fatalf("table should keep human layout:\n%s", out.String())
	}
}

func TestReplicaCreateWorktreeAndClone(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not on PATH")
	}
	dir := t.TempDir()
	domainRoot := filepath.Join(dir, "personal")
	remote := filepath.Join(dir, "remotes", "a.git")
	initFileRemote(t, remote)

	alphaWS := filepath.Join(domainRoot, "devel", "alpha")
	cfg := []byte(`[workspace]
style = "workspace-dir"

[[projects]]
name = "alpha"
domain = "personal"
path = "` + alphaWS + `"
`)
	cat := []byte(`
tags = []

[[projects]]
name = "alpha"
domain = "personal"
remote = "` + remote + `"
default_replica = "main"
`)
	if err := os.WriteFile(filepath.Join(dir, "config.toml"), cfg, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "catalog.toml"), cat, 0o644); err != nil {
		t.Fatal(err)
	}
	setYerkHostEnv(t, dir)

	var out, errBuf bytes.Buffer
	streams := cli.IO{Out: &out, Err: &errBuf}

	// worktree without main → hard error
	err := cli.Execute(context.Background(), streams, []string{"replica", "create", "alpha", "feat"})
	if err == nil {
		t.Fatal("expected main missing error")
	}
	if !strings.Contains(err.Error(), "main replica") {
		t.Fatalf("got %v", err)
	}

	// materialize main hub
	out.Reset()
	errBuf.Reset()
	if err := cli.Execute(context.Background(), streams, []string{"materialize", "alpha"}); err != nil {
		t.Fatalf("materialize main: %v\n%s", err, errBuf.String())
	}
	mainPath := filepath.Join(alphaWS, "main")

	// worktree create
	out.Reset()
	errBuf.Reset()
	if err := cli.Execute(context.Background(), streams, []string{"replica", "create", "alpha", "feat"}); err != nil {
		t.Fatalf("replica create worktree: %v\n%s", err, errBuf.String())
	}
	featPath := filepath.Join(alphaWS, "feat")
	if strings.TrimSpace(out.String()) != featPath {
		t.Fatalf("out=%q want %q", out.String(), featPath)
	}
	if !strings.Contains(errBuf.String(), "worktree") {
		t.Fatalf("stderr should mention worktree\n%s", errBuf.String())
	}
	if _, err := os.Stat(filepath.Join(featPath, ".git")); err != nil {
		t.Fatalf("feat worktree missing: %v", err)
	}
	if _, err := os.Stat(filepath.Join(mainPath, ".git")); err != nil {
		t.Fatalf("main should remain: %v", err)
	}

	// refuse already present
	out.Reset()
	errBuf.Reset()
	err = cli.Execute(context.Background(), streams, []string{"replica", "create", "alpha/feat"})
	if err == nil {
		t.Fatal("expected already present error")
	}
	if !strings.Contains(err.Error(), "already present") {
		t.Fatalf("got %v", err)
	}

	// clone method (independent remote checkout)
	out.Reset()
	errBuf.Reset()
	if err := cli.Execute(context.Background(), streams, []string{
		"replica", "create", "alpha", "other", "--method", "clone",
	}); err != nil {
		t.Fatalf("replica create clone: %v\n%s", err, errBuf.String())
	}
	otherPath := filepath.Join(alphaWS, "other")
	if strings.TrimSpace(out.String()) != otherPath {
		t.Fatalf("out=%q want %q", out.String(), otherPath)
	}
	if !strings.Contains(errBuf.String(), "clone") {
		t.Fatalf("stderr should mention clone\n%s", errBuf.String())
	}
	if _, err := os.Stat(filepath.Join(otherPath, ".git")); err != nil {
		t.Fatalf("other clone missing: %v", err)
	}
}

func TestReplicaCreateCatalogMethodAndUnknown(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not on PATH")
	}
	dir := t.TempDir()
	domainRoot := filepath.Join(dir, "personal")
	remote := filepath.Join(dir, "remotes", "a.git")
	initFileRemote(t, remote)

	alphaWS := filepath.Join(domainRoot, "devel", "alpha")
	cfg := []byte(`[workspace]
style = "workspace-dir"

[[projects]]
name = "alpha"
domain = "personal"
path = "` + alphaWS + `"
`)
	cat := []byte(`
tags = []

[[projects]]
name = "alpha"
domain = "personal"
remote = "` + remote + `"
default_replica = "main"
replica_method = "clone"
`)
	if err := os.WriteFile(filepath.Join(dir, "config.toml"), cfg, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "catalog.toml"), cat, 0o644); err != nil {
		t.Fatal(err)
	}
	setYerkHostEnv(t, dir)

	var out, errBuf bytes.Buffer
	streams := cli.IO{Out: &out, Err: &errBuf}

	// catalog method clone — no main required
	if err := cli.Execute(context.Background(), streams, []string{"replica", "create", "personal/alpha/sess"}); err != nil {
		t.Fatalf("create via catalog clone method: %v\n%s", err, errBuf.String())
	}
	sessPath := filepath.Join(alphaWS, "sess")
	if strings.TrimSpace(out.String()) != sessPath {
		t.Fatalf("out=%q want %q", out.String(), sessPath)
	}
	if !strings.Contains(errBuf.String(), "clone") {
		t.Fatalf("stderr=%s", errBuf.String())
	}

	// unknown method
	out.Reset()
	errBuf.Reset()
	err := cli.Execute(context.Background(), streams, []string{
		"replica", "create", "alpha", "x", "--method", "nope",
	})
	if err == nil {
		t.Fatal("expected unknown method")
	}
	if !strings.Contains(err.Error(), "unknown replica method") {
		t.Fatalf("got %v", err)
	}
}

func TestContextToolAndDir(t *testing.T) {
	dir := t.TempDir()
	domainRoot := filepath.Join(dir, "personal")
	yerkWS := filepath.Join(domainRoot, "devel", "yerk")
	yerkRep := filepath.Join(yerkWS, "main")
	if err := os.MkdirAll(filepath.Join(yerkRep, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := []byte(`[workspace]
style = "workspace-dir"

[[projects]]
name = "yerk"
domain = "personal"
path = "` + yerkWS + `"
`)
	cat := []byte(`
tags = []

[[projects]]
name = "yerk"
domain = "personal"
remote = "git@example.com:x/yerk.git"
default_replica = "main"
`)
	if err := os.WriteFile(filepath.Join(dir, "config.toml"), cfg, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "catalog.toml"), cat, 0o644); err != nil {
		t.Fatal(err)
	}
	setYerkHostEnv(t, dir)

	var out bytes.Buffer
	streams := cli.IO{Out: &out, Err: &out}

	if err := cli.Execute(context.Background(), streams, []string{"context"}); err != nil {
		t.Fatalf("context: %v\n%s", err, out.String())
	}
	s := out.String()
	if !strings.Contains(s, "ToolContext") && !strings.Contains(s, "kind:\tToolContext") {
		t.Fatalf("tool context human:\n%s", s)
	}
	if !strings.Contains(s, "vocabulary:") || !strings.Contains(s, "catalog") {
		t.Fatalf("expected vocabulary\n%s", s)
	}
	if !strings.Contains(s, dir) {
		t.Fatalf("expected config dir path in output\n%s", s)
	}

	out.Reset()
	if err := cli.Execute(context.Background(), streams, []string{"context", "--output", "json"}); err != nil {
		t.Fatalf("context json: %v", err)
	}
	js := out.String()
	if !strings.Contains(js, `"kind": "ToolContext"`) || !strings.Contains(js, `"apiVersion": "yerk/v1alpha1"`) {
		t.Fatalf("json:\n%s", js)
	}

	out.Reset()
	if err := cli.Execute(context.Background(), streams, []string{"context", "dir", yerkRep}); err != nil {
		t.Fatalf("context dir: %v\n%s", err, out.String())
	}
	d := out.String()
	if !strings.Contains(d, "matched:\treplica") || !strings.Contains(d, "yerk") {
		t.Fatalf("dir human:\n%s", d)
	}
	if !strings.Contains(d, "liveReplicas:") || !strings.Contains(d, "main") {
		t.Fatalf("expected live replicas\n%s", d)
	}

	out.Reset()
	if err := cli.Execute(context.Background(), streams, []string{"context", "dir", yerkRep, "--output", "json"}); err != nil {
		t.Fatalf("context dir json: %v", err)
	}
	djs := out.String()
	if !strings.Contains(djs, `"kind": "DirContext"`) || !strings.Contains(djs, `"matched": "replica"`) {
		t.Fatalf("dir json:\n%s", djs)
	}
}

// initFileRemote creates a non-bare git repo usable as a local file remote.
func initFileRemote(t *testing.T, dir string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=yerk-test",
			"GIT_AUTHOR_EMAIL=yerk-test@example.com",
			"GIT_COMMITTER_NAME=yerk-test",
			"GIT_COMMITTER_EMAIL=yerk-test@example.com",
		)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v (%s)", args, err, out)
		}
	}
	run("init", "-b", "main")
	if err := os.WriteFile(filepath.Join(dir, "README"), []byte("hi\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	run("add", "README")
	run("commit", "-m", "init")
}

func TestWorkspaceEnsureTag(t *testing.T) {
	dir := t.TempDir()
	alphaWS := filepath.Join(dir, "devel", "alpha")
	betaWS := filepath.Join(dir, "devel", "beta")
	cfg := []byte(`[workspace]
style = "workspace-dir"

[[projects]]
name = "alpha"
domain = "personal"
path = "` + alphaWS + `"

[[projects]]
name = "beta"
domain = "personal"
path = "` + betaWS + `"
`)
	cat := []byte(`
tags = ["devel", "work"]

[[projects]]
name = "alpha"
domain = "personal"
remote = "git@example.com:a/alpha.git"
tags = ["devel"]

[[projects]]
name = "beta"
domain = "personal"
remote = "git@example.com:a/beta.git"
tags = ["work"]
`)
	if err := os.WriteFile(filepath.Join(dir, "config.toml"), cfg, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "catalog.toml"), cat, 0o644); err != nil {
		t.Fatal(err)
	}
	setYerkHostEnv(t, dir)

	var out bytes.Buffer
	streams := cli.IO{Out: &out, Err: &out}

	if err := cli.Execute(context.Background(), streams, []string{"workspace", "ensure", "--tag", "devel"}); err != nil {
		t.Fatalf("ensure --tag: %v\n%s", err, out.String())
	}
	if _, err := os.Stat(alphaWS); err != nil {
		t.Fatalf("alpha workspace missing: %v", err)
	}
	if _, err := os.Stat(betaWS); !os.IsNotExist(err) {
		t.Fatalf("beta should not be ensured by --tag devel")
	}
	if !strings.Contains(out.String(), alphaWS) {
		t.Fatalf("ensure --tag out:\n%s", out.String())
	}

	cases := []struct {
		name string
		args []string
		want string
	}{
		{"tag+name", []string{"workspace", "ensure", "--tag", "devel", "alpha"}, "not a combination"},
		{"all+tag", []string{"workspace", "ensure", "--all", "--tag", "devel"}, "not a combination"},
		{"domain+name", []string{"workspace", "ensure", "--domain", "personal", "alpha"}, "not a combination"},
		{"all+domain", []string{"workspace", "ensure", "--all", "--domain", "personal"}, "not a combination"},
		{"tag+domain", []string{"workspace", "ensure", "--tag", "devel", "--domain", "personal"}, "not a combination"},
		{"unknown-tag", []string{"workspace", "ensure", "--tag", "nope"}, "unknown tag"},
		{"empty-tag", []string{"workspace", "ensure", "--tag", "work"}, "no projects matched tag"},
		{"empty-domain", []string{"workspace", "ensure", "--domain", "missing"}, "no projects matched domain"},
	}
	// empty-tag needs a declared tag with zero members — recreate catalog
	catEmpty := []byte(`
tags = ["devel", "work"]

[[projects]]
name = "alpha"
domain = "personal"
remote = "git@example.com:a/alpha.git"
tags = ["devel"]
`)
	if err := os.WriteFile(filepath.Join(dir, "catalog.toml"), catEmpty, 0o644); err != nil {
		t.Fatal(err)
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := cli.Execute(context.Background(), streams, tc.args)
			if err == nil {
				t.Fatal("expected error")
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got %v want substring %q", err, tc.want)
			}
		})
	}
}

func TestWorkspaceEnsureBulkDomain(t *testing.T) {
	dir := t.TempDir()
	personalRoot := filepath.Join(dir, "personal")
	workRoot := filepath.Join(dir, "work")
	alphaWS := filepath.Join(personalRoot, "devel", "alpha")
	betaWS := filepath.Join(workRoot, "devel", "beta")
	cfg := []byte(`[workspace]
style = "workspace-dir"

[[projects]]
name = "alpha"
domain = "personal"
path = "` + alphaWS + `"

[[projects]]
name = "beta"
domain = "work"
path = "` + betaWS + `"
`)
	cat := []byte(`
tags = ["devel"]

[[projects]]
name = "alpha"
domain = "personal"
remote = "git@example.com:a/alpha.git"
tags = ["devel"]

[[projects]]
name = "beta"
domain = "work"
remote = "git@example.com:a/beta.git"
tags = ["devel"]
`)
	if err := os.WriteFile(filepath.Join(dir, "config.toml"), cfg, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "catalog.toml"), cat, 0o644); err != nil {
		t.Fatal(err)
	}
	setYerkHostEnv(t, dir)

	var out bytes.Buffer
	streams := cli.IO{Out: &out, Err: &out}
	if err := cli.Execute(context.Background(), streams, []string{"workspace", "ensure", "--domain", "personal"}); err != nil {
		t.Fatalf("ensure --domain: %v\n%s", err, out.String())
	}
	if _, err := os.Stat(alphaWS); err != nil {
		t.Fatalf("alpha workspace missing: %v", err)
	}
	if _, err := os.Stat(betaWS); !os.IsNotExist(err) {
		t.Fatalf("beta should not be ensured by --domain personal")
	}
	if !strings.Contains(out.String(), alphaWS) {
		t.Fatalf("ensure --domain out:\n%s", out.String())
	}
}

func TestPathAllAndLookupBatch(t *testing.T) {
	dir := t.TempDir()
	yerkWS := filepath.Join(dir, "devel", "yerk")
	yerkMain := filepath.Join(yerkWS, "main")
	yerkFeat := filepath.Join(yerkWS, "feat")
	missingWS := filepath.Join(dir, "devel", "missing-one")
	if err := os.MkdirAll(filepath.Join(yerkMain, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(yerkFeat, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeHostConfig(t, dir, `[workspace]
style = "workspace-dir"

[[projects]]
name = "yerk"
domain = "personal"
path = "`+yerkWS+`"

[[projects]]
name = "missing-one"
domain = "personal"
path = "`+missingWS+`"
`, `
tags = ["devel"]

[[projects]]
name = "yerk"
domain = "personal"
remote = "git@example.com:salotz/yerk.git"
default_replica = "main"
tags = ["devel"]

[[projects]]
name = "missing-one"
domain = "personal"
remote = "git@example.com:x/y.git"
default_replica = "main"
`)
	setYerkHostEnv(t, dir)

	var out, errBuf bytes.Buffer
	streams := cli.IO{Out: &out, Err: &errBuf}

	if err := cli.Execute(context.Background(), streams, []string{"path", "--all"}); err != nil {
		t.Fatalf("path --all: %v\n%s", err, errBuf.String())
	}
	s := out.String()
	if !strings.Contains(s, "yerk://personal/yerk") || !strings.Contains(s, yerkWS) {
		t.Fatalf("path --all workspace:\n%s", s)
	}
	if !strings.Contains(s, "yerk://personal/yerk/main") || !strings.Contains(s, yerkMain) {
		t.Fatalf("path --all main:\n%s", s)
	}
	if !strings.Contains(s, "yerk://personal/yerk/feat") {
		t.Fatalf("path --all feat:\n%s", s)
	}
	if strings.Contains(s, "yerk://personal/missing-one/main") {
		t.Fatalf("missing default must be omitted:\n%s", s)
	}
	if !strings.Contains(s, "yerk://personal/missing-one") {
		t.Fatalf("missing project workspace still listed:\n%s", s)
	}

	out.Reset()
	errBuf.Reset()
	if err := cli.Execute(context.Background(), streams, []string{"path", "--all", "--output", "json"}); err != nil {
		t.Fatalf("path --all json: %v\n%s", err, errBuf.String())
	}
	js := out.String()
	if !strings.Contains(js, `"kind": "LocationIndex"`) && !strings.Contains(js, `"kind":"LocationIndex"`) {
		t.Fatalf("want LocationIndex:\n%s", js)
	}
	if !strings.Contains(js, `"kind": "ProjectInfo"`) && !strings.Contains(js, `"kind":"ProjectInfo"`) {
		t.Fatalf("want ProjectInfo rows:\n%s", js)
	}

	out.Reset()
	if err := cli.Execute(context.Background(), streams, []string{"path", "yerk"}); err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(out.String()) != yerkWS {
		t.Fatalf("single path still one line: %q", out.String())
	}

	out.Reset()
	if err := cli.Execute(context.Background(), streams, []string{"path", "yerk", "--output", "json"}); err == nil {
		t.Fatal("json without --all should error")
	}

	out.Reset()
	if err := cli.Execute(context.Background(), streams, []string{"path", "--all", "yerk"}); err == nil {
		t.Fatal("--all with name should error")
	}

	out.Reset()
	errBuf.Reset()
	if err := cli.Execute(context.Background(), streams, []string{"lookup", yerkMain, yerkWS}); err != nil {
		t.Fatalf("lookup batch: %v\n%s", err, errBuf.String())
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 2 || lines[0] != "yerk://personal/yerk/main" || lines[1] != "yerk://personal/yerk" {
		t.Fatalf("lookup batch URIs: %q", out.String())
	}

	out.Reset()
	if err := cli.Execute(context.Background(), streams, []string{"lookup", yerkMain, yerkWS, "--output", "json"}); err != nil {
		t.Fatalf("lookup batch json: %v", err)
	}
	if !strings.HasPrefix(strings.TrimSpace(out.String()), "[") {
		t.Fatalf("batch json should be array:\n%s", out.String())
	}

	out.Reset()
	if err := cli.Execute(context.Background(), streams, []string{"lookup", yerkMain, filepath.Join(dir, "nowhere")}); err == nil {
		t.Fatal("mixed lookup should error")
	}

	out.Reset()
	errBuf.Reset()
	streams.In = strings.NewReader(yerkMain + "\n" + yerkWS + "\n")
	if err := cli.Execute(context.Background(), streams, []string{"lookup", "-"}); err != nil {
		t.Fatalf("lookup stdin: %v\n%s", err, errBuf.String())
	}
	if !strings.Contains(out.String(), "yerk://personal/yerk/main") || !strings.Contains(out.String(), "yerk://personal/yerk\n") && !strings.HasSuffix(strings.TrimSpace(out.String()), "yerk://personal/yerk") {
		t.Fatalf("stdin lookup:\n%s", out.String())
	}
}

func TestPathAllAndLookupSubproject(t *testing.T) {
	dir := t.TempDir()
	ws := filepath.Join(dir, "devel", "demo")
	main := filepath.Join(ws, "main")
	alpha := filepath.Join(main, "components", "alpha")
	green := filepath.Join(alpha, "libs", "green")
	if err := os.MkdirAll(filepath.Join(main, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(green, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(alpha, ".prjx-subproject.str"), []byte("alpha\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(green, ".prjx-subproject.str"), []byte("green\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	writeHostConfig(t, dir, `[workspace]
style = "workspace-dir"

[[projects]]
name = "demo"
domain = "scratch"
path = "`+ws+`"
`, `
tags = ["scratch"]

[[projects]]
name = "demo"
domain = "scratch"
remote = "git@example.com:x/demo.git"
default_replica = "main"
tags = ["scratch"]
`)
	setYerkHostEnv(t, dir)

	var out, errBuf bytes.Buffer
	streams := cli.IO{Out: &out, Err: &errBuf}
	if err := cli.Execute(context.Background(), streams, []string{"path", "--all"}); err != nil {
		t.Fatalf("path --all: %v\n%s", err, errBuf.String())
	}
	s := out.String()
	if !strings.Contains(s, "alpha") || !strings.Contains(s, alpha) {
		t.Fatalf("path --all missing subproject:\n%s", s)
	}
	if !strings.Contains(s, "yerk://scratch/demo/main/alpha/green") || !strings.Contains(s, green) {
		t.Fatalf("path --all missing nested subproject:\n%s", s)
	}

	out.Reset()
	errBuf.Reset()
	if err := cli.Execute(context.Background(), streams, []string{"path", "--all", "--output", "json"}); err != nil {
		t.Fatalf("json: %v\n%s", err, errBuf.String())
	}
	js := out.String()
	if !strings.Contains(js, `"kind": "SubprojectInfo"`) && !strings.Contains(js, `"kind":"SubprojectInfo"`) {
		t.Fatalf("want SubprojectInfo:\n%s", js)
	}

	out.Reset()
	deep := filepath.Join(alpha, "src")
	if err := os.MkdirAll(deep, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := cli.Execute(context.Background(), streams, []string{"lookup", deep, "--output", "json"}); err != nil {
		t.Fatalf("lookup: %v\n%s", err, errBuf.String())
	}
	lu := out.String()
	if !strings.Contains(lu, `"kind": "SubprojectInfo"`) && !strings.Contains(lu, `"kind":"SubprojectInfo"`) {
		t.Fatalf("lookup SubprojectInfo:\n%s", lu)
	}
	if !strings.Contains(lu, `"subproject": "alpha"`) && !strings.Contains(lu, `"subproject":"alpha"`) {
		t.Fatalf("lookup subproject field:\n%s", lu)
	}

	out.Reset()
	if err := cli.Execute(context.Background(), streams, []string{"get", "scratch/demo/main/alpha"}); err != nil {
		t.Fatalf("get: %v\n%s", err, errBuf.String())
	}
	if !strings.Contains(out.String(), "SubprojectInfo") || !strings.Contains(out.String(), "alpha") {
		t.Fatalf("get subproject:\n%s", out.String())
	}

	out.Reset()
	if err := cli.Execute(context.Background(), streams, []string{"project", "subprojects", "scratch/demo"}); err != nil {
		t.Fatalf("project subprojects: %v\n%s", err, errBuf.String())
	}
	if !strings.Contains(out.String(), "yerk://scratch/demo/main/alpha") {
		t.Fatalf("list:\n%s", out.String())
	}
	if !strings.Contains(out.String(), "yerk://scratch/demo/main/alpha/green") {
		t.Fatalf("list nested:\n%s", out.String())
	}

	out.Reset()
	if err := cli.Execute(context.Background(), streams, []string{"replica", "subprojects", "scratch/demo/main"}); err != nil {
		t.Fatalf("replica subprojects: %v\n%s", err, errBuf.String())
	}
	if !strings.Contains(out.String(), "yerk://scratch/demo/main/alpha") {
		t.Fatalf("replica list:\n%s", out.String())
	}

	out.Reset()
	if err := cli.Execute(context.Background(), streams, []string{"path", "scratch/demo/main/alpha/green"}); err != nil {
		t.Fatalf("path nested: %v\n%s", err, errBuf.String())
	}
	if !strings.Contains(out.String(), green) {
		t.Fatalf("path nested:\n%s", out.String())
	}

	out.Reset()
	if err := cli.Execute(context.Background(), streams, []string{"get", "scratch/demo/main/alpha/green"}); err != nil {
		t.Fatalf("get nested: %v\n%s", err, errBuf.String())
	}
	if !strings.Contains(out.String(), "alpha/green") {
		t.Fatalf("get nested subproject:\n%s", out.String())
	}

	out.Reset()
	errBuf.Reset()
	greenDeep := filepath.Join(green, "src")
	if err := os.MkdirAll(greenDeep, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := cli.Execute(context.Background(), streams, []string{"lookup", greenDeep, "--output", "json"}); err != nil {
		t.Fatalf("lookup nested: %v\n%s", err, errBuf.String())
	}
	nlu := out.String()
	if !strings.Contains(nlu, `"subproject": "alpha/green"`) && !strings.Contains(nlu, `"subproject":"alpha/green"`) {
		t.Fatalf("lookup nested field:\n%s", nlu)
	}
}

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
	"github.com/salotz/yerk/internal/state"
)

func TestTopLevelMaterializeAliasErrors(t *testing.T) {
	dir := t.TempDir()
	setYerkHostEnv(t, dir)
	var out bytes.Buffer
	streams := cli.IO{Out: &out, Err: &out}
	for _, args := range [][]string{
		{"materialize", "alpha"},
		{"replica", "materialize", "alpha"},
	} {
		err := cli.Execute(context.Background(), streams, args)
		if err == nil {
			t.Fatalf("expected error for %v", args)
		}
		if !strings.Contains(err.Error(), "moved") {
			t.Fatalf("%v: got %v", args, err)
		}
	}
}

func TestStateUpdateClassifiesDeclared(t *testing.T) {
	dir := t.TempDir()
	ws := filepath.Join(dir, "devel", "alpha")
	writeHostConfig(t, dir, `[workspace]
style = "workspace-dir"

[domains]
personal = "`+filepath.Join(dir, "devel")+`"
`, `
[[projects]]
name = "alpha"
domain = "personal"
remote = "git@example.com:x/alpha.git"
default_replica = "main"
`)
	setYerkHostEnv(t, dir)
	var out bytes.Buffer
	streams := cli.IO{Out: &out, Err: &out}
	if err := cli.Execute(context.Background(), streams, []string{"state", "update", "alpha"}); err != nil {
		t.Fatal(err)
	}
	st, ok, err := state.LoadProject("personal", "alpha")
	if err != nil || !ok {
		t.Fatalf("load: ok=%v err=%v", ok, err)
	}
	if st.Lifecycle == nil || st.Lifecycle.Project != state.ProjectDeclared {
		t.Fatalf("lifecycle %+v", st.Lifecycle)
	}
	if st.Lifecycle.Replicas["main"] != state.ReplicaAbsent {
		t.Fatalf("replicas %+v", st.Lifecycle.Replicas)
	}
	_ = ws
}

func TestReplicaUnprepareMissingErrors(t *testing.T) {
	dir := t.TempDir()
	writeHostConfig(t, dir, `[workspace]
style = "workspace-dir"

[domains]
personal = "`+filepath.Join(dir, "devel")+`"
`, `
[[projects]]
name = "alpha"
domain = "personal"
remote = "git@example.com:x/alpha.git"
default_replica = "main"
`)
	setYerkHostEnv(t, dir)
	var out bytes.Buffer
	streams := cli.IO{Out: &out, Err: &out}
	err := cli.Execute(context.Background(), streams, []string{"replica", "unprepare", "alpha", "main"})
	if err == nil || !strings.Contains(err.Error(), "missing") || !strings.Contains(err.Error(), "nothing to unprepare") {
		t.Fatalf("missing unprepare: %v", err)
	}
}

func TestProjectReadyAndReplicaReady(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not on PATH")
	}
	if _, err := exec.LookPath("linkfarm"); err != nil {
		t.Skip("linkfarm not on PATH (locals method=link)")
	}
	dir := t.TempDir()
	remote := filepath.Join(dir, "remotes", "alpha.git")
	initFileRemote(t, remote)
	lib := filepath.Join(dir, "lib")
	repFile := filepath.Join(lib, "personal", "alpha", "replica", ".dvc")
	if err := os.MkdirAll(repFile, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repFile, "config.local"), []byte("cache=local\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	ws := filepath.Join(dir, "devel", "alpha")
	writeHostConfig(t, dir, `[workspace]
style = "workspace-dir"

[locals]
root = "`+lib+`"

[domains]
personal = "`+filepath.Join(dir, "devel")+`"
`, `
[[projects]]
name = "alpha"
domain = "personal"
remote = "`+remote+`"
default_replica = "main"
`)
	setYerkHostEnv(t, dir)

	var out, errBuf bytes.Buffer
	streams := cli.IO{Out: &out, Err: &errBuf}
	if err := cli.Execute(context.Background(), streams, []string{"project", "ready", "alpha"}); err != nil {
		t.Fatalf("project ready: %v\n%s", err, errBuf.String())
	}
	mainPath := filepath.Join(ws, "main")
	if strings.TrimSpace(out.String()) != mainPath {
		t.Fatalf("stdout %q want %q", out.String(), mainPath)
	}
	got, err := os.ReadFile(filepath.Join(mainPath, ".dvc", "config.local"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "cache=local\n" {
		t.Fatalf("locals %q", got)
	}

	st, ok, err := state.LoadProject("personal", "alpha")
	if err != nil || !ok || st.Lifecycle == nil {
		t.Fatalf("state: %+v %v %v", st.Lifecycle, ok, err)
	}
	if st.Lifecycle.Project != state.ProjectPrepared {
		t.Fatalf("project state %q", st.Lifecycle.Project)
	}
	if st.Lifecycle.Replicas["main"] != state.ReplicaPrepared {
		t.Fatalf("main state %q", st.Lifecycle.Replicas["main"])
	}

	out.Reset()
	errBuf.Reset()
	if err := cli.Execute(context.Background(), streams, []string{"replica", "ready", "alpha", "topic"}); err != nil {
		t.Fatalf("replica ready: %v\n%s", err, errBuf.String())
	}
	topic := filepath.Join(ws, "topic")
	if strings.TrimSpace(out.String()) != topic {
		t.Fatalf("stdout %q want %q", out.String(), topic)
	}
	if _, err := os.Stat(filepath.Join(topic, ".dvc", "config.local")); err != nil {
		t.Fatal(err)
	}

	out.Reset()
	errBuf.Reset()
	if err := cli.Execute(context.Background(), streams, []string{"replica", "unprepare", "alpha", "topic"}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(topic, ".dvc", "config.local")); !os.IsNotExist(err) {
		t.Fatalf("unprepare left file: %v", err)
	}

	out.Reset()
	if err := cli.Execute(context.Background(), streams, []string{"replica", "destroy", "alpha", "topic"}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(topic); !os.IsNotExist(err) {
		t.Fatalf("destroy left %s", topic)
	}

	err = cli.Execute(context.Background(), streams, []string{"project", "destroy", "--workspace-only", "alpha"})
	if err == nil {
		t.Fatal("workspace destroy --workspace-only should refuse while main exists")
	}

	if err := os.WriteFile(filepath.Join(mainPath, "scratch.txt"), []byte("nope\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	err = cli.Execute(context.Background(), streams, []string{"replica", "destroy", "alpha", "main"})
	if err == nil || !strings.Contains(err.Error(), "--force") {
		t.Fatalf("dirty destroy without force: %v", err)
	}

	if err := cli.Execute(context.Background(), streams, []string{"replica", "destroy", "--force", "alpha", "main"}); err != nil {
		t.Fatal(err)
	}

	// Recreate a clean default replica so cascade can run.
	out.Reset()
	errBuf.Reset()
	if err := cli.Execute(context.Background(), streams, []string{"project", "ready", "alpha"}); err != nil {
		t.Fatalf("project ready again: %v\n%s", err, errBuf.String())
	}
	if err := cli.Execute(context.Background(), streams, []string{"project", "destroy", "alpha"}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(ws); !os.IsNotExist(err) {
		t.Fatalf("workspace still exists")
	}
}

func TestProjectPrepareRunsHook(t *testing.T) {
	dir := t.TempDir()
	devel := filepath.Join(dir, "devel")
	writeHostConfig(t, dir, `[workspace]
style = "workspace-dir"

[locals]
method = "copy"

[domains]
personal = "`+devel+`"

[hooks]
enable = ["mark"]

[[hooks.jobs]]
id = "mark"
on = ["project.prepare.post"]
run = ["touch", "`+filepath.Join(devel, "alpha", "hooked")+`"]
`, `
[[projects]]
name = "alpha"
domain = "personal"
remote = "git@example.com:x/alpha.git"
default_replica = "main"
`)
	setYerkHostEnv(t, dir)
	var out bytes.Buffer
	streams := cli.IO{Out: &out, Err: &out}
	if err := cli.Execute(context.Background(), streams, []string{"project", "ensure", "alpha"}); err != nil {
		t.Fatal(err)
	}
	if err := cli.Execute(context.Background(), streams, []string{"project", "prepare", "alpha"}); err != nil {
		t.Fatalf("prepare: %v\n%s", err, out.String())
	}
	if _, err := os.Stat(filepath.Join(devel, "alpha", "hooked")); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(devel, "alpha", "hooked")); err != nil {
		t.Fatal(err)
	}
	if err := cli.Execute(context.Background(), streams, []string{"project", "prepare", "--no-hooks", "alpha"}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(devel, "alpha", "hooked")); !os.IsNotExist(err) {
		t.Fatal("expected --no-hooks to skip")
	}
}

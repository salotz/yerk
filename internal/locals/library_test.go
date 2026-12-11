package locals_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/salotz/yerk/internal/config"
	"github.com/salotz/yerk/internal/locals"
)

func TestMethodDefaultIsLink(t *testing.T) {
	t.Parallel()
	got, err := locals.Method(config.Config{})
	if err != nil || got != locals.MethodLink {
		t.Fatalf("got %q %v", got, err)
	}
}

func TestInstallLink(t *testing.T) {
	lib := t.TempDir()
	dest := t.TempDir()
	srcDir := filepath.Join(lib, "examol", "demo", "replica")
	if err := os.MkdirAll(srcDir, 0o755); err != nil {
		t.Fatal(err)
	}
	src := filepath.Join(srcDir, "note.toml")
	if err := os.WriteFile(src, []byte("x=1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{Locals: config.Locals{Root: lib}}
	files, err := locals.Collect(cfg, "examol", "demo", "replica")
	if err != nil {
		t.Fatal(err)
	}
	if err := locals.Install(context.Background(), dest, files, false, locals.Options{}); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dest, "note.toml")
	got, err := os.Readlink(link)
	if err != nil {
		t.Fatal(err)
	}
	want, err := filepath.Abs(src)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("symlink %q want %q", got, want)
	}
}

func TestCollectMissingLibrary(t *testing.T) {
	t.Parallel()
	cfg := config.Config{Locals: config.Locals{Root: t.TempDir()}}
	files, err := locals.Collect(cfg, "examol", "demo", "replica")
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 0 {
		t.Fatalf("got %d files", len(files))
	}
}

func TestInstallCopyAndOverlay(t *testing.T) {
	lib := t.TempDir()
	dest := t.TempDir()
	common := filepath.Join(lib, "examol", "demo", "replica", ".dvc")
	host := filepath.Join(lib, "examol", "demo", "hosts", "mantis", "replica", ".dvc")
	if err := os.MkdirAll(common, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(host, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(common, "config.local"), []byte("common\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(host, "config.local"), []byte("overlay\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{
		Host:   config.Host{Name: "mantis"},
		Locals: config.Locals{Root: lib, Method: "copy"},
	}
	files, err := locals.Collect(cfg, "examol", "demo", "replica")
	if err != nil {
		t.Fatal(err)
	}
	if err := locals.Install(context.Background(), dest, files, false, locals.Options{Method: locals.MethodCopy}); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(dest, ".dvc", "config.local"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "overlay\n" {
		t.Fatalf("got %q", got)
	}
	ok, err := locals.AllExist(dest, files)
	if err != nil || !ok {
		t.Fatalf("all exist ok=%v err=%v", ok, err)
	}
	if err := locals.Uninstall(context.Background(), dest, files, false, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dest, ".dvc", "config.local")); !os.IsNotExist(err) {
		t.Fatalf("expected removed: %v", err)
	}
}

func TestDestEscapeAndPlacementRefuse(t *testing.T) {
	t.Parallel()
	if _, err := locals.DestPath("/tmp/ws", "../etc/passwd"); err == nil {
		t.Fatal("expected escape error")
	}
	if _, err := locals.DestPath("/tmp/ws", ".local/yerk/config.toml"); err == nil {
		t.Fatal("expected placement refuse")
	}
}

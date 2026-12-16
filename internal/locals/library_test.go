package locals_test

import (
	"context"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/pelletier/go-toml/v2"
	"github.com/salotz/yerk/internal/config"
	"github.com/salotz/yerk/internal/gitcmd"
	"github.com/salotz/yerk/internal/locals"
)

func stubApply(ctx context.Context, src, dest, mapFile string, overwrite bool) error {
	_ = ctx
	var doc struct {
		Ignores []string `toml:"ignores"`
	}
	if mapFile != "" {
		b, err := os.ReadFile(mapFile)
		if err != nil {
			return err
		}
		if err := toml.Unmarshal(b, &doc); err != nil {
			return err
		}
	}
	skip := map[string]struct{}{}
	for _, ig := range doc.Ignores {
		skip[filepath.ToSlash(ig)] = struct{}{}
	}
	return filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		if _, ok := skip[filepath.ToSlash(rel)]; ok {
			return nil
		}
		abs, err := filepath.Abs(path)
		if err != nil {
			return err
		}
		out := filepath.Join(dest, rel)
		if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
			return err
		}
		fi, err := os.Lstat(out)
		if err == nil {
			if fi.Mode()&os.ModeSymlink != 0 {
				cur, err := os.Readlink(out)
				if err == nil && cur == abs {
					return nil
				}
			}
			if !overwrite {
				return os.ErrExist
			}
			if err := os.Remove(out); err != nil {
				return err
			}
		} else if !os.IsNotExist(err) {
			return err
		}
		return os.Symlink(abs, out)
	})
}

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
	if err := locals.Install(context.Background(), dest, files, false, locals.Options{Apply: stubApply}); err != nil {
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

func TestInstallLinkOverlay(t *testing.T) {
	lib := t.TempDir()
	dest := t.TempDir()
	common := filepath.Join(lib, "examol", "demo", "replica")
	host := filepath.Join(lib, "examol", "demo", "hosts", "mantis", "replica")
	if err := os.MkdirAll(common, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(host, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(common, "shared.txt"), []byte("common\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(common, "only-common.txt"), []byte("c\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(host, "shared.txt"), []byte("overlay\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{
		Host:   config.Host{Name: "mantis"},
		Locals: config.Locals{Root: lib},
	}
	files, err := locals.Collect(cfg, "examol", "demo", "replica")
	if err != nil {
		t.Fatal(err)
	}
	if err := locals.Install(context.Background(), dest, files, false, locals.Options{Apply: stubApply}); err != nil {
		t.Fatal(err)
	}
	shared, err := os.Readlink(filepath.Join(dest, "shared.txt"))
	if err != nil {
		t.Fatal(err)
	}
	wantShared, err := filepath.Abs(filepath.Join(host, "shared.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if shared != wantShared {
		t.Fatalf("shared -> %q want overlay %q", shared, wantShared)
	}
	only, err := os.Readlink(filepath.Join(dest, "only-common.txt"))
	if err != nil {
		t.Fatal(err)
	}
	wantOnly, err := filepath.Abs(filepath.Join(common, "only-common.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if only != wantOnly {
		t.Fatalf("only-common -> %q want %q", only, wantOnly)
	}
}

func TestInstallLinkRefusesExisting(t *testing.T) {
	lib := t.TempDir()
	dest := t.TempDir()
	srcDir := filepath.Join(lib, "examol", "demo", "replica")
	if err := os.MkdirAll(srcDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(srcDir, "note.toml"), []byte("x=1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dest, "note.toml"), []byte("old\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{Locals: config.Locals{Root: lib}}
	files, err := locals.Collect(cfg, "examol", "demo", "replica")
	if err != nil {
		t.Fatal(err)
	}
	err = locals.Install(context.Background(), dest, files, false, locals.Options{Apply: stubApply})
	if err == nil {
		t.Fatal("expected existing dest error")
	}
	got, err := os.ReadFile(filepath.Join(dest, "note.toml"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "old\n" {
		t.Fatalf("dest mutated: %q", got)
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

func TestCollectOmitsPlacementConfig(t *testing.T) {
	lib := t.TempDir()
	srcDir := filepath.Join(lib, "examol", "demo", "replica", ".local", "yerk")
	if err := os.MkdirAll(srcDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(srcDir, "config.toml"), []byte("nope\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(srcDir, "other.toml"), []byte("ok\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{Locals: config.Locals{Root: lib}}
	files, err := locals.Collect(cfg, "examol", "demo", "replica")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		if f.Rel == ".local/yerk/config.toml" {
			t.Fatalf("placement file collected: %+v", files)
		}
	}
	if len(files) != 1 || files[0].Rel != ".local/yerk/other.toml" {
		t.Fatalf("files %+v", files)
	}
}

func TestInstallLinkSkipsPlacementConfig(t *testing.T) {
	lib := t.TempDir()
	dest := t.TempDir()
	srcDir := filepath.Join(lib, "examol", "demo", "replica")
	place := filepath.Join(srcDir, ".local", "yerk")
	if err := os.MkdirAll(place, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(place, "config.toml"), []byte("nope\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(srcDir, "note.toml"), []byte("x=1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{Locals: config.Locals{Root: lib}}
	files, err := locals.Collect(cfg, "examol", "demo", "replica")
	if err != nil {
		t.Fatal(err)
	}
	if err := locals.Install(context.Background(), dest, files, false, locals.Options{Apply: stubApply}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(filepath.Join(dest, ".local", "yerk", "config.toml")); !os.IsNotExist(err) {
		t.Fatalf("placement config planted: %v", err)
	}
	if _, err := os.Readlink(filepath.Join(dest, "note.toml")); err != nil {
		t.Fatal(err)
	}
}

func TestInstallLinkfarmBinary(t *testing.T) {
	if _, err := exec.LookPath("linkfarm"); err != nil {
		t.Skip("linkfarm not on PATH")
	}
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not on PATH")
	}

	lib := t.TempDir()
	dest := t.TempDir()
	common := filepath.Join(lib, "examol", "demo", "replica")
	host := filepath.Join(lib, "examol", "demo", "hosts", "mantis", "replica")
	place := filepath.Join(common, ".local", "yerk")
	if err := os.MkdirAll(host, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(place, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(common, "shared.txt"), []byte("common\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(common, "only-common.txt"), []byte("c\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(common, "TRACKED"), []byte("from-lib\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(host, "shared.txt"), []byte("overlay\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(place, "config.toml"), []byte("nope\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg := config.Config{
		Host:   config.Host{Name: "mantis"},
		Locals: config.Locals{Root: lib},
	}
	files, err := locals.Collect(cfg, "examol", "demo", "replica")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	// No Apply: this must exec linkfarm.
	if err := locals.Install(ctx, dest, files, false, locals.Options{}); err != nil {
		t.Fatal(err)
	}
	shared, err := os.Readlink(filepath.Join(dest, "shared.txt"))
	if err != nil {
		t.Fatal(err)
	}
	wantShared, err := filepath.Abs(filepath.Join(host, "shared.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if shared != wantShared {
		t.Fatalf("shared -> %q want overlay %q", shared, wantShared)
	}
	only, err := os.Readlink(filepath.Join(dest, "only-common.txt"))
	if err != nil {
		t.Fatal(err)
	}
	wantOnly, err := filepath.Abs(filepath.Join(common, "only-common.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if only != wantOnly {
		t.Fatalf("only-common -> %q want %q", only, wantOnly)
	}
	if _, err := os.Lstat(filepath.Join(dest, ".local", "yerk", "config.toml")); !os.IsNotExist(err) {
		t.Fatalf("placement config planted: %v", err)
	}
	if err := locals.Install(ctx, dest, files, false, locals.Options{}); err != nil {
		t.Fatalf("re-prepare: %v", err)
	}

	clash := filepath.Join(dest, "only-common.txt")
	if err := os.Remove(clash); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(clash, []byte("user-file\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	err = locals.Install(ctx, dest, files, false, locals.Options{})
	if err == nil || !strings.Contains(err.Error(), "--force") {
		t.Fatalf("clash: %v", err)
	}
	got, err := os.ReadFile(clash)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "user-file\n" {
		t.Fatalf("clash mutated dest: %q", got)
	}
	if err := locals.Install(ctx, dest, files, false, locals.Options{Force: true}); err != nil {
		t.Fatalf("force: %v", err)
	}
	if _, err := os.Readlink(clash); err != nil {
		t.Fatalf("force did not replace with symlink: %v", err)
	}

	repo := t.TempDir()
	gitRun(t, repo, "init", "-b", "main")
	if err := os.WriteFile(filepath.Join(repo, "TRACKED"), []byte("tracked\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitRun(t, repo, "add", "TRACKED")
	gitRun(t, repo, "commit", "-m", "tracked")
	err = locals.Install(ctx, repo, files, true, locals.Options{Force: true, Git: gitcmd.New()})
	if err == nil || !strings.Contains(err.Error(), "git-tracked") {
		t.Fatalf("tracked: %v", err)
	}
	got, err = os.ReadFile(filepath.Join(repo, "TRACKED"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "tracked\n" {
		t.Fatalf("tracked mutated: %q", got)
	}
	if _, err := os.Lstat(filepath.Join(repo, "only-common.txt")); !os.IsNotExist(err) {
		t.Fatalf("tracked refuse still planted: %v", err)
	}
}

func gitRun(t *testing.T, dir string, args ...string) {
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

func TestDestEscapeAndPlacementRefuse(t *testing.T) {
	t.Parallel()
	if _, err := locals.DestPath("/tmp/ws", "../etc/passwd"); err == nil {
		t.Fatal("expected escape error")
	}
	if _, err := locals.DestPath("/tmp/ws", ".local/yerk/config.toml"); err == nil {
		t.Fatal("expected placement refuse")
	}
}

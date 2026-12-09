package subproject_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/salotz/yerk/internal/subproject"
)

func TestScanReadsNameAndSkipsVendor(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	alpha := filepath.Join(root, "components", "alpha")
	vendored := filepath.Join(root, "vendor", "lib")
	if err := os.MkdirAll(alpha, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(vendored, 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(alpha, subproject.DefaultSentinel), "alpha\n")
	write(t, filepath.Join(vendored, subproject.DefaultSentinel), "nope\n")

	got, err := subproject.Scan(root, []string{subproject.DefaultSentinel})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Name != "alpha" || got[0].Path != alpha {
		t.Fatalf("got %+v", got)
	}
}

func TestScanNestsNamesAndSiblingUniqueness(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	alpha := filepath.Join(root, "components", "alpha")
	green := filepath.Join(alpha, "libs", "green")
	beta := filepath.Join(root, "projects", "beta")
	betaGreen := filepath.Join(beta, "extra", "green")
	dup := filepath.Join(alpha, "other", "green")
	if err := os.MkdirAll(green, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(betaGreen, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(dup, 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(alpha, subproject.DefaultSentinel), "alpha\n")
	write(t, filepath.Join(green, subproject.DefaultSentinel), "green\n")
	write(t, filepath.Join(beta, subproject.DefaultSentinel), "beta\n")
	write(t, filepath.Join(betaGreen, subproject.DefaultSentinel), "green\n")
	write(t, filepath.Join(dup, subproject.DefaultSentinel), "green\n")

	got, err := subproject.Scan(root, []string{subproject.DefaultSentinel})
	if err != nil {
		t.Fatal(err)
	}
	byName := map[string]string{}
	for _, r := range got {
		if _, dup := byName[r.Name]; dup {
			t.Fatalf("duplicate name %q in %+v", r.Name, got)
		}
		byName[r.Name] = r.Path
	}
	if byName["alpha"] != alpha {
		t.Fatalf("alpha: %+v", got)
	}
	if byName["alpha/green"] != green {
		t.Fatalf("alpha/green: %+v", got)
	}
	if byName["beta"] != beta {
		t.Fatalf("beta: %+v", got)
	}
	if byName["beta/green"] != betaGreen {
		t.Fatalf("beta/green: %+v", got)
	}
	if _, ok := byName["green"]; ok {
		t.Fatalf("bare green should be nested: %+v", got)
	}
	if len(got) != 4 {
		t.Fatalf("want 4 roots (dup alpha/green skipped), got %+v", got)
	}
}

func TestScanRejectsInvalidName(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, subproject.DefaultSentinel), []byte("has space\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := subproject.Scan(root, []string{subproject.DefaultSentinel})
	if err == nil {
		t.Fatal("expected invalid name")
	}
}

func TestScanMissingRoot(t *testing.T) {
	t.Parallel()
	got, err := subproject.Scan(filepath.Join(t.TempDir(), "missing"), []string{subproject.DefaultSentinel})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("got %+v", got)
	}
}

func write(t *testing.T, path, body string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

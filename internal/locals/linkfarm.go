package locals

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

const placementIgnore = ".local/yerk/config.toml"

// ApplyFunc plants one library directory onto dest (linkfarm apply).
type ApplyFunc func(ctx context.Context, src, dest, mapFile string, overwrite bool) error

func packageRoot(f File) string {
	rel := filepath.Clean(filepath.FromSlash(f.Rel))
	src := filepath.Clean(f.Source)
	root := strings.TrimSuffix(src, rel)
	return filepath.Clean(strings.TrimSuffix(root, string(filepath.Separator)))
}

func uniqueRoots(files []File) []string {
	seen := map[string]struct{}{}
	var dirs []string
	for _, f := range files {
		root := packageRoot(f)
		if root == "" || root == "." {
			continue
		}
		if _, ok := seen[root]; ok {
			continue
		}
		seen[root] = struct{}{}
		dirs = append(dirs, root)
	}
	sort.Slice(dirs, func(i, j int) bool {
		hi := strings.Contains(filepath.ToSlash(dirs[i]), "/hosts/")
		hj := strings.Contains(filepath.ToSlash(dirs[j]), "/hosts/")
		if hi != hj {
			return !hi
		}
		return dirs[i] < dirs[j]
	})
	return dirs
}

func ignoresForDir(dir string, files []File) []string {
	ignores := []string{placementIgnore}
	seen := map[string]struct{}{placementIgnore: {}}
	for _, f := range files {
		if packageRoot(f) == dir {
			continue
		}
		if _, ok := seen[f.Rel]; ok {
			continue
		}
		seen[f.Rel] = struct{}{}
		ignores = append(ignores, f.Rel)
	}
	return ignores
}

func writeIgnoreMap(path string, ignores []string) error {
	var b strings.Builder
	b.WriteString("ignores = [\n")
	for _, ig := range ignores {
		fmt.Fprintf(&b, "  %q,\n", ig)
	}
	b.WriteString("]\n")
	return os.WriteFile(path, []byte(b.String()), 0o600)
}

func plantWithLinkfarm(ctx context.Context, destRoot string, files []File, opts Options) error {
	apply := opts.Apply
	if apply == nil {
		apply = execLinkfarmApply(opts.Linkfarm)
	}
	overwrite := opts.Force
	for _, dir := range uniqueRoots(files) {
		mapFile, err := os.CreateTemp("", "yerk-linkfarm-*.toml")
		if err != nil {
			return err
		}
		mapPath := mapFile.Name()
		_ = mapFile.Close()
		if err := writeIgnoreMap(mapPath, ignoresForDir(dir, files)); err != nil {
			os.Remove(mapPath)
			return err
		}
		err = apply(ctx, dir, destRoot, mapPath, overwrite)
		os.Remove(mapPath)
		if err != nil {
			return err
		}
	}
	return nil
}

func execLinkfarmApply(bin string) ApplyFunc {
	return func(ctx context.Context, src, dest, mapFile string, overwrite bool) error {
		if strings.TrimSpace(bin) == "" {
			var err error
			bin, err = exec.LookPath("linkfarm")
			if err != nil {
				return fmt.Errorf("linkfarm not found on PATH (locals method=link): %w", err)
			}
		}
		args := []string{"apply", "--no-record", "-f", mapFile}
		if overwrite {
			args = append(args, "--overwrite")
		}
		args = append(args, src, dest)
		cmd := exec.CommandContext(ctx, bin, args...)
		cmd.Env = append(os.Environ(),
			"LINKFARM__CONFIG="+filepath.Join(os.TempDir(), "yerk-linkfarm-no-config.toml"),
		)
		var out bytes.Buffer
		cmd.Stdout = &out
		cmd.Stderr = &out
		if err := cmd.Run(); err != nil {
			msg := strings.TrimSpace(out.String())
			if msg == "" {
				return fmt.Errorf("linkfarm apply: %w", err)
			}
			return fmt.Errorf("linkfarm apply: %s", msg)
		}
		return nil
	}
}

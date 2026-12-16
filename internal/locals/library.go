// Package locals resolves and installs the host-local library (ADR 027).
package locals

import (
	"context"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/salotz/yerk/internal/config"
	"github.com/salotz/yerk/internal/gitcmd"
)

const (
	MethodCopy = "copy"
	MethodLink = "link"

	kindWorkspace = "workspace"
	kindReplica   = "replica"
)

// File is one library source mapped to a destination-relative path.
type File struct {
	Rel    string // relative dest path, slash-separated as on disk via filepath
	Source string // absolute library source
}

// Root returns the library root (env / config / default under config dir).
func Root(cfg config.Config) (string, error) {
	raw := strings.TrimSpace(cfg.Locals.Root)
	if raw == "" {
		dir, err := config.Dir()
		if err != nil {
			return "", err
		}
		return filepath.Join(dir, "projects"), nil
	}
	expanded, err := config.ExpandUser(raw)
	if err != nil {
		return "", fmt.Errorf("locals root: %w", err)
	}
	if !filepath.IsAbs(expanded) {
		return "", fmt.Errorf("locals root must be absolute or ~/… (got %q)", raw)
	}
	return filepath.Clean(expanded), nil
}

// Method returns copy or link.
func Method(cfg config.Config) (string, error) {
	m := strings.TrimSpace(cfg.Locals.Method)
	if m == "" {
		return MethodLink, nil
	}
	switch m {
	case MethodCopy, MethodLink:
		return m, nil
	default:
		return "", fmt.Errorf("unknown locals method %q (want copy or link)", m)
	}
}

// HostName is YERK__HOST / [host].name / short hostname.
func HostName(cfg config.Config) string {
	if v := strings.TrimSpace(cfg.Host.Name); v != "" {
		return v
	}
	h, err := os.Hostname()
	if err != nil {
		return ""
	}
	h = strings.TrimSpace(h)
	if i := strings.Index(h, "."); i >= 0 {
		h = h[:i]
	}
	return h
}

// Collect lists library files for domain/name and kind (workspace|replica).
// Missing library tree is success with no files. Host overlay wins per rel path.
func Collect(cfg config.Config, domain, name, kind string) ([]File, error) {
	kind = strings.TrimSpace(kind)
	if kind != kindWorkspace && kind != kindReplica {
		return nil, fmt.Errorf("locals kind %q", kind)
	}
	root, err := Root(cfg)
	if err != nil {
		return nil, err
	}
	base := filepath.Join(root, domain, name)
	common := filepath.Join(base, kind)
	merged := map[string]string{}
	if err := walkInto(common, merged); err != nil {
		return nil, err
	}
	host := HostName(cfg)
	if host != "" {
		overlay := filepath.Join(base, "hosts", host, kind)
		if err := walkInto(overlay, merged); err != nil {
			return nil, err
		}
	}
	out := make([]File, 0, len(merged))
	for rel, src := range merged {
		out = append(out, File{Rel: rel, Source: src})
	}
	return out, nil
}

func walkInto(dir string, into map[string]string) error {
	fi, err := os.Stat(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if !fi.IsDir() {
		return fmt.Errorf("library path is not a directory: %s", dir)
	}
	return filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if rel == "." || strings.HasPrefix(rel, "../") {
			return fmt.Errorf("library path escapes dest: %s", path)
		}
		// ADR 013 placement file is not an install target. linkfarm apply
		// still ignores it, because apply walks the package directory.
		if rel == placementIgnore {
			return nil
		}
		abs, err := filepath.Abs(path)
		if err != nil {
			return err
		}
		into[rel] = abs
		return nil
	})
}

// DestPath joins destRoot and rel, rejecting escape and placement config.
func DestPath(destRoot, rel string) (string, error) {
	rel = filepath.FromSlash(strings.TrimSpace(rel))
	if rel == "" || rel == "." {
		return "", fmt.Errorf("empty locals dest path")
	}
	if strings.Contains(rel, "..") {
		return "", fmt.Errorf("locals path must not contain ..: %s", rel)
	}
	root, err := filepath.Abs(destRoot)
	if err != nil {
		return "", err
	}
	dest := filepath.Join(root, rel)
	dest, err = filepath.Abs(dest)
	if err != nil {
		return "", err
	}
	sep := string(filepath.Separator)
	if dest != root && !strings.HasPrefix(dest, root+sep) {
		return "", fmt.Errorf("locals dest escapes root: %s", rel)
	}
	slash := filepath.ToSlash(rel)
	if slash == ".local/yerk/config.toml" {
		return "", fmt.Errorf("refusing to write %s (placement config; ADR 013)", slash)
	}
	return dest, nil
}

// AllExist reports whether every planned dest path exists (file or symlink).
func AllExist(destRoot string, files []File) (bool, error) {
	if len(files) == 0 {
		return true, nil
	}
	for _, f := range files {
		dest, err := DestPath(destRoot, f.Rel)
		if err != nil {
			return false, err
		}
		if _, err := os.Lstat(dest); err != nil {
			if os.IsNotExist(err) {
				return false, nil
			}
			return false, err
		}
	}
	return true, nil
}

// Options control install.
type Options struct {
	Method   string
	Force    bool
	Git      gitcmd.Runner // replica dest only; tracked-file check
	Linkfarm string        // linkfarm binary; empty → PATH
	Apply    ApplyFunc     // tests; empty → exec linkfarm
}

// Install copies or links files into destRoot.
// method=link plants each library directory with `linkfarm apply` (ADR 028).
func Install(ctx context.Context, destRoot string, files []File, replica bool, opts Options) error {
	method := strings.TrimSpace(opts.Method)
	if method == "" {
		method = MethodLink
	}
	if method != MethodCopy && method != MethodLink {
		return fmt.Errorf("unknown locals method %q", method)
	}
	if method == MethodLink {
		if err := preflightLink(ctx, destRoot, files, replica, opts); err != nil {
			return err
		}
		if len(files) == 0 {
			return nil
		}
		return plantWithLinkfarm(ctx, destRoot, files, opts)
	}
	for _, f := range files {
		if err := installOne(ctx, destRoot, f, replica, method, opts); err != nil {
			return err
		}
	}
	return nil
}

func preflightLink(ctx context.Context, destRoot string, files []File, replica bool, opts Options) error {
	for _, f := range files {
		dest, err := DestPath(destRoot, f.Rel)
		if err != nil {
			return err
		}
		if replica && opts.Git != nil {
			tracked, err := opts.Git.IsTracked(ctx, destRoot, f.Rel)
			if err != nil {
				return err
			}
			if tracked {
				return fmt.Errorf("refusing to overwrite git-tracked %s", f.Rel)
			}
		}
		fi, err := os.Lstat(dest)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return err
		}
		same, err := sameAsSource(dest, f.Source, MethodLink, fi)
		if err != nil {
			return err
		}
		if same {
			continue
		}
		if !opts.Force {
			return fmt.Errorf("locals dest exists and differs (use --force): %s", dest)
		}
	}
	return nil
}

func installOne(ctx context.Context, destRoot string, f File, replica bool, method string, opts Options) error {
	dest, err := DestPath(destRoot, f.Rel)
	if err != nil {
		return err
	}
	if replica && opts.Git != nil {
		tracked, err := opts.Git.IsTracked(ctx, destRoot, f.Rel)
		if err != nil {
			return err
		}
		if tracked {
			return fmt.Errorf("refusing to overwrite git-tracked %s", f.Rel)
		}
	}
	fi, err := os.Lstat(dest)
	if err == nil {
		same, err := sameAsSource(dest, f.Source, method, fi)
		if err != nil {
			return err
		}
		if same {
			return nil
		}
		if !opts.Force {
			return fmt.Errorf("locals dest exists and differs (use --force): %s", dest)
		}
		if err := os.Remove(dest); err != nil {
			return fmt.Errorf("replace dest %s: %w", dest, err)
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	switch method {
	case MethodLink:
		return os.Symlink(f.Source, dest)
	default:
		return copyFile(f.Source, dest)
	}
}

func sameAsSource(dest, source, method string, destInfo os.FileInfo) (bool, error) {
	if method == MethodLink {
		if destInfo.Mode()&os.ModeSymlink == 0 {
			return false, nil
		}
		target, err := os.Readlink(dest)
		if err != nil {
			return false, err
		}
		return target == source, nil
	}
	if destInfo.Mode()&os.ModeSymlink != 0 {
		return false, nil
	}
	if !destInfo.Mode().IsRegular() {
		return false, nil
	}
	a, err := os.ReadFile(source)
	if err != nil {
		return false, err
	}
	b, err := os.ReadFile(dest)
	if err != nil {
		return false, err
	}
	return string(a) == string(b), nil
}

func copyFile(src, dest string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	st, err := in.Stat()
	if err != nil {
		return err
	}
	out, err := os.OpenFile(dest, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, st.Mode().Perm())
	if err != nil {
		return err
	}
	defer out.Close()
	if _, err := io.Copy(out, in); err != nil {
		return err
	}
	return out.Close()
}

// Uninstall removes untracked dest files that the library maps.
func Uninstall(ctx context.Context, destRoot string, files []File, replica bool, git gitcmd.Runner) error {
	for _, f := range files {
		dest, err := DestPath(destRoot, f.Rel)
		if err != nil {
			return err
		}
		if _, err := os.Lstat(dest); err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return err
		}
		if replica && git != nil {
			tracked, err := git.IsTracked(ctx, destRoot, f.Rel)
			if err != nil {
				return err
			}
			if tracked {
				continue
			}
		}
		if err := os.Remove(dest); err != nil {
			return fmt.Errorf("unprepare %s: %w", dest, err)
		}
	}
	return nil
}

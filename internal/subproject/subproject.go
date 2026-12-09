// Package subproject finds in-replica subproject roots from sentinel files.
//
// Prototype sentinel: .prjx-subproject.str (name = first non-empty line).
// A later RFC may rename the file; yerk config can layer extra filenames.
package subproject

import (
	"bufio"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/salotz/yerk/internal/id"
)

// DefaultSentinel is the prototype naming file (contents = subproject name).
const DefaultSentinel = ".prjx-subproject.str"

// Root is one detected subproject directory.
// Name is the identity path (nested sentinel names joined with /).
type Root struct {
	Name string
	Path string
}

var skipDirNames = map[string]struct{}{
	".git":          {},
	".jj":           {},
	".hg":           {},
	".svn":          {},
	"node_modules":  {},
	"vendor":        {},
	"target":        {},
	"dist":          {},
	"build":         {},
	".local":        {},
	".direnv":       {},
	".venv":         {},
	"venv":          {},
	"__pycache__":   {},
	".tox":          {},
	".mypy_cache":   {},
	".pytest_cache": {},
}

// Scan walks root for sentinel basenames. Does not follow directory symlinks.
// Duplicate full identity paths after the first walk hit are omitted.
func Scan(root string, sentinels []string) ([]Root, error) {
	root = filepath.Clean(strings.TrimSpace(root))
	if root == "" {
		return nil, fmt.Errorf("subproject scan: empty root")
	}
	st, err := os.Stat(root)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("subproject scan %s: %w", root, err)
	}
	if !st.IsDir() {
		return nil, nil
	}

	want := sentinelSet(sentinels)
	if len(want) == 0 {
		return nil, nil
	}

	var hits []Root
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			if os.IsNotExist(err) {
				return nil
			}
			return err
		}
		if d.IsDir() {
			name := d.Name()
			if path != root {
				if _, skip := skipDirNames[name]; skip {
					return fs.SkipDir
				}
			}
			if d.Type()&os.ModeSymlink != 0 && path != root {
				return fs.SkipDir
			}
			return nil
		}
		if _, ok := want[d.Name()]; !ok {
			return nil
		}
		name, err := readName(path)
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		hits = append(hits, Root{Name: name, Path: filepath.Dir(path)})
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("subproject scan %s: %w", root, err)
	}
	return nestRoots(hits), nil
}

// nestRoots sets Name to the chain of enclosing sentinel names (ADR 026).
// Duplicate full paths: first walk hit wins.
func nestRoots(hits []Root) []Root {
	if len(hits) == 0 {
		return nil
	}
	full := make([]string, len(hits))
	var walk func(int) string
	walk = func(i int) string {
		if full[i] != "" {
			return full[i]
		}
		best := -1
		bestLen := -1
		child := filepath.Clean(hits[i].Path)
		for j := range hits {
			if j == i {
				continue
			}
			anc := filepath.Clean(hits[j].Path)
			if !dirContains(anc, child) {
				continue
			}
			if len(anc) > bestLen {
				best = j
				bestLen = len(anc)
			}
		}
		if best < 0 {
			full[i] = hits[i].Name
			return full[i]
		}
		full[i] = walk(best) + "/" + hits[i].Name
		return full[i]
	}
	seen := make(map[string]struct{}, len(hits))
	out := make([]Root, 0, len(hits))
	for i := range hits {
		name := walk(i)
		if _, dup := seen[name]; dup {
			continue
		}
		seen[name] = struct{}{}
		out = append(out, Root{Name: name, Path: filepath.Clean(hits[i].Path)})
	}
	return out
}

func dirContains(parent, child string) bool {
	parent = filepath.Clean(parent)
	child = filepath.Clean(child)
	if parent == child {
		return false
	}
	rel, err := filepath.Rel(parent, child)
	if err != nil {
		return false
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func sentinelSet(sentinels []string) map[string]struct{} {
	out := make(map[string]struct{}, len(sentinels))
	for _, s := range sentinels {
		s = strings.TrimSpace(s)
		if s == "" || strings.ContainsAny(s, `/\`) {
			continue
		}
		out[s] = struct{}{}
	}
	return out
}

func readName(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	// Names are one line; keep the buffer small.
	sc.Buffer(make([]byte, 0, 256), 4096)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.ContainsAny(line, "/\\") {
			return "", fmt.Errorf("subproject name %q must be a single segment", line)
		}
		ref, err := id.Parse(line)
		if err != nil || ref.Domain != "" || ref.Replica != "" || ref.Project != line {
			return "", fmt.Errorf("invalid subproject name %q (use letters, digits, '-', '_', '.')", line)
		}
		return line, nil
	}
	if err := sc.Err(); err != nil {
		return "", err
	}
	return "", fmt.Errorf("empty subproject name")
}

// Package id parses and formats yerk project/replica identifiers and URIs.
//
// Two spellings only (ADR 012):
//
//	bare:  personal/wumpus[/main]
//	URI:   yerk://personal/wumpus[/main]
//
// Short single-segment names expand against a catalog key list when unique.
// Identity URIs reject query and fragment. A closed store-selector query on
// project URIs is ParseStoreSelector (ADR 029).
package id

import (
	"fmt"
	"strings"
)

// Scheme is the canonical URI scheme (with hierarchical // form).
const Scheme = "yerk"

// Ref is a parsed project, replica, or subproject reference.
type Ref struct {
	Domain     string
	Project    string
	Replica    string // empty ⇒ project-only
	Subproject string // empty ⇒ not a subproject; requires Replica (ADR 026)
}

// IsReplica reports whether the ref is replica-only (third segment, no fourth).
func (r Ref) IsReplica() bool {
	return r.Replica != "" && r.Subproject == ""
}

// IsSubproject reports whether the ref includes a subproject (fourth segment).
func (r Ref) IsSubproject() bool {
	return r.Subproject != ""
}

// Bare returns the bare identifier (domain/project[/replica[/subproject]]).
func (r Ref) Bare() string {
	if r.Domain == "" || r.Project == "" {
		return ""
	}
	s := r.Domain + "/" + r.Project
	if r.Replica == "" {
		return s
	}
	s += "/" + r.Replica
	if r.Subproject != "" {
		s += "/" + r.Subproject
	}
	return s
}

// URI returns the canonical yerk:// URI for this ref.
func (r Ref) URI() string {
	b := r.Bare()
	if b == "" {
		return ""
	}
	return Scheme + "://" + b
}

// ProjectRef returns a copy without the replica segment.
func (r Ref) ProjectRef() Ref {
	return Ref{Domain: r.Domain, Project: r.Project}
}

// ProjectURI returns yerk://domain/project for domain+name.
func ProjectURI(domain, project string) string {
	return Ref{Domain: domain, Project: project}.URI()
}

// ReplicaURI returns yerk://domain/project/replica.
func ReplicaURI(domain, project, replica string) string {
	return Ref{Domain: domain, Project: project, Replica: replica}.URI()
}

// SubprojectURI returns yerk://domain/project/replica/subproject.
func SubprojectURI(domain, project, replica, subproject string) string {
	return Ref{Domain: domain, Project: project, Replica: replica, Subproject: subproject}.URI()
}

// ProjectKey is the minimum catalog identity needed to expand short names.
type ProjectKey struct {
	Domain string
	Name   string
}

// Parse parses a bare identifier or canonical URI without catalog expansion.
// Single-segment short names are returned with empty Domain (caller must Expand).
// Two or more segments: domain/project[/replica[/subproject…]] without expansion.
func Parse(s string) (Ref, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return Ref{}, fmt.Errorf("empty identifier")
	}
	if strings.ContainsAny(s, "?#") {
		return Ref{}, fmt.Errorf("identifier %q: query and fragment not allowed", s)
	}

	bare := s
	if strings.Contains(s, "://") {
		scheme, rest, ok := strings.Cut(s, "://")
		if !ok || scheme != Scheme {
			return Ref{}, fmt.Errorf("identifier %q: only %s:// URIs are accepted", s, Scheme)
		}
		if rest == "" {
			return Ref{}, fmt.Errorf("identifier %q: empty path after %s://", s, Scheme)
		}
		if strings.HasPrefix(rest, "/") {
			return Ref{}, fmt.Errorf("identifier %q: unexpected leading slash after %s://", s, Scheme)
		}
		bare = rest
	} else if strings.HasPrefix(s, Scheme+":") && !strings.HasPrefix(s, Scheme+"://") {
		return Ref{}, fmt.Errorf("identifier %q: use %s://… (opaque %s: form is not accepted)", s, Scheme, Scheme)
	}

	if strings.HasPrefix(bare, "/") || strings.HasSuffix(bare, "/") {
		return Ref{}, fmt.Errorf("identifier %q: leading/trailing slash not allowed", s)
	}
	if strings.Contains(bare, "//") {
		return Ref{}, fmt.Errorf("identifier %q: empty path segment", s)
	}

	parts := strings.Split(bare, "/")
	if len(parts) == 0 {
		return Ref{}, fmt.Errorf("identifier %q: empty path", s)
	}
	for i, p := range parts {
		if err := validateSegment(p); err != nil {
			return Ref{}, fmt.Errorf("identifier %q: segment %d: %w", s, i+1, err)
		}
	}

	switch len(parts) {
	case 1:
		return Ref{Project: parts[0]}, nil
	case 2:
		return Ref{Domain: parts[0], Project: parts[1]}, nil
	case 3:
		return Ref{Domain: parts[0], Project: parts[1], Replica: parts[2]}, nil
	default:
		return Ref{
			Domain:     parts[0],
			Project:    parts[1],
			Replica:    parts[2],
			Subproject: strings.Join(parts[3:], "/"),
		}, nil
	}
}

// Expand parses input and fills domain for short project names using keys.
//
// Forms:
//   - one segment: unique short project name → domain/name
//   - two segments: domain/project if that pair exists; else unique short
//     name + replica (e.g. wumpus/main when only one wumpus)
//   - three segments: domain/project/replica if the pair exists; else unique
//     short name + replica + subproject
//   - four or more: fully qualified nested subproject if the pair exists; else
//     unique short name + replica + remaining subproject path
func Expand(input string, keys []ProjectKey) (Ref, error) {
	ref, err := Parse(input)
	if err != nil {
		return Ref{}, err
	}

	if ref.Subproject != "" {
		if keys == nil || hasProject(keys, ref.Domain, ref.Project) {
			return ref, nil
		}
		shortName, replica := ref.Domain, ref.Project
		sub := ref.Replica + "/" + ref.Subproject
		expanded, err := expandShortProject(shortName, replica, sub, keys)
		if err == nil {
			return expanded, nil
		}
		matches := findByName(keys, shortName)
		if len(matches) == 0 {
			return Ref{}, fmt.Errorf("project %q not in catalog", shortName+"/"+replica)
		}
		return Ref{}, err
	}

	if ref.Domain != "" && ref.Replica != "" {
		if keys != nil && hasProject(keys, ref.Domain, ref.Project) {
			return ref, nil
		}
		shortName, replica, sub := ref.Domain, ref.Project, ref.Replica
		expanded, err := expandShortProject(shortName, replica, sub, keys)
		if err == nil {
			return expanded, nil
		}
		if keys != nil {
			matches := findByName(keys, shortName)
			if len(matches) == 0 {
				return Ref{}, fmt.Errorf("project %q not in catalog", shortName+"/"+replica)
			}
			return Ref{}, err
		}
		return ref, nil
	}

	if ref.Domain == "" {
		return expandShortProject(ref.Project, "", "", keys)
	}

	if keys != nil && hasProject(keys, ref.Domain, ref.Project) {
		return ref, nil
	}
	shortName, replica := ref.Domain, ref.Project
	expanded, err := expandShortProject(shortName, replica, "", keys)
	if err == nil {
		return expanded, nil
	}
	if keys != nil {
		matches := findByName(keys, shortName)
		if len(matches) == 0 {
			return Ref{}, fmt.Errorf("project %q not in catalog", shortName+"/"+replica)
		}
		return Ref{}, err
	}
	return ref, nil
}

func expandShortProject(name, replica, subproject string, keys []ProjectKey) (Ref, error) {
	matches := findByName(keys, name)
	switch len(matches) {
	case 0:
		return Ref{}, fmt.Errorf("project %q not in catalog", name)
	case 1:
		return Ref{
			Domain:     matches[0].Domain,
			Project:    matches[0].Name,
			Replica:    replica,
			Subproject: subproject,
		}, nil
	default:
		cands := make([]string, 0, len(matches))
		for _, m := range matches {
			cands = append(cands, m.Domain+"/"+m.Name)
		}
		return Ref{}, fmt.Errorf("ambiguous project name %q; candidates: %s", name, strings.Join(cands, ", "))
	}
}

// BareProject returns domain/project without replica.
func (r Ref) BareProject() string {
	if r.Domain == "" || r.Project == "" {
		return r.Project
	}
	return r.Domain + "/" + r.Project
}

func validateSegment(s string) error {
	if s == "" {
		return fmt.Errorf("empty")
	}
	if strings.TrimSpace(s) != s {
		return fmt.Errorf("%q has leading/trailing space", s)
	}
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z':
		case r >= 'A' && r <= 'Z':
		case r >= '0' && r <= '9':
		case r == '-' || r == '_' || r == '.':
		default:
			return fmt.Errorf("invalid character %q in %q", string(r), s)
		}
	}
	return nil
}

func findByName(keys []ProjectKey, name string) []ProjectKey {
	var out []ProjectKey
	for _, k := range keys {
		if k.Name == name {
			out = append(out, k)
		}
	}
	return out
}

func hasProject(keys []ProjectKey, domain, name string) bool {
	for _, k := range keys {
		if k.Domain == domain && k.Name == name {
			return true
		}
	}
	return false
}

package id

import (
	"fmt"
	"strings"
)

// StoreSelector is a project identity plus a store query (ADR 029).
// It is a selector, not a new identity; Project/Replica URIs stay query-free.
type StoreSelector struct {
	Domain     string
	Project    string
	Store      string
	Repository string // empty ⇒ store default_repository
}

// URI returns the canonical selector: yerk://domain/project?store=…[&repository=…].
func (s StoreSelector) URI() string {
	if s.Domain == "" || s.Project == "" || s.Store == "" {
		return ""
	}
	q := "store=" + s.Store
	if s.Repository != "" {
		q += "&repository=" + s.Repository
	}
	return ProjectURI(s.Domain, s.Project) + "?" + q
}

// ProjectID returns the bare project id domain/name.
func (s StoreSelector) ProjectID() string {
	if s.Domain == "" || s.Project == "" {
		return s.Project
	}
	return s.Domain + "/" + s.Project
}

// ParseStoreSelector parses a project yerk:// URI with a closed store query.
// Bare ids with "?" are invalid. Query is not allowed on replica or subproject URIs.
func ParseStoreSelector(s string) (StoreSelector, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return StoreSelector{}, fmt.Errorf("empty identifier")
	}
	if strings.Contains(s, "#") {
		return StoreSelector{}, fmt.Errorf("store selector %q: fragment not allowed", s)
	}
	if !strings.Contains(s, "?") {
		return StoreSelector{}, fmt.Errorf("store selector %q: missing store query", s)
	}
	if !strings.HasPrefix(s, Scheme+"://") {
		return StoreSelector{}, fmt.Errorf("store selector %q: query is only valid on %s:// project URIs", s, Scheme)
	}
	base, query, ok := strings.Cut(s, "?")
	if !ok || query == "" {
		return StoreSelector{}, fmt.Errorf("store selector %q: missing store query", s)
	}
	if strings.Contains(query, "?") {
		return StoreSelector{}, fmt.Errorf("store selector %q: invalid query", s)
	}

	ref, err := Parse(base)
	if err != nil {
		return StoreSelector{}, err
	}
	if ref.Domain == "" || ref.Project == "" {
		return StoreSelector{}, fmt.Errorf("store selector %q: project URI required", s)
	}
	if ref.Replica != "" || ref.Subproject != "" {
		return StoreSelector{}, fmt.Errorf("store selector %q: query is only valid on project URIs", s)
	}

	store, repo, err := parseStoreQuery(query)
	if err != nil {
		return StoreSelector{}, fmt.Errorf("store selector %q: %w", s, err)
	}
	return StoreSelector{
		Domain:     ref.Domain,
		Project:    ref.Project,
		Store:      store,
		Repository: repo,
	}, nil
}

func parseStoreQuery(q string) (store, repo string, err error) {
	seen := make(map[string]struct{})
	for _, part := range strings.Split(q, "&") {
		if part == "" {
			return "", "", fmt.Errorf("empty query parameter")
		}
		k, v, ok := strings.Cut(part, "=")
		if !ok {
			return "", "", fmt.Errorf("query parameter %q: missing value", part)
		}
		if k == "" {
			return "", "", fmt.Errorf("empty query key")
		}
		if v == "" {
			return "", "", fmt.Errorf("query %q: empty value", k)
		}
		if _, dup := seen[k]; dup {
			return "", "", fmt.Errorf("duplicate query key %q", k)
		}
		seen[k] = struct{}{}
		switch k {
		case "store":
			if err := validateSegment(v); err != nil {
				return "", "", fmt.Errorf("store: %w", err)
			}
			store = v
		case "repository":
			if err := validateSegment(v); err != nil {
				return "", "", fmt.Errorf("repository: %w", err)
			}
			repo = v
		default:
			return "", "", fmt.Errorf("unknown query key %q", k)
		}
	}
	if store == "" {
		return "", "", fmt.Errorf("store query key is required")
	}
	return store, repo, nil
}

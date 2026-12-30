package id

import (
	"fmt"
	"strings"
)

// Opaque kind URI schemes (not yerk://, not RFC 8141 urn:).
const (
	SchemeDomain = "yerk-domain"
	SchemeTag    = "yerk-tag"
)

const (
	KindDomain = "domain"
	KindTag    = "tag"
)

// KindRef is a domain or tag identity, optional store selector query.
type KindRef struct {
	Kind       string // domain | tag
	Name       string
	Store      string
	Repository string
}

// URI returns the canonical opaque id, with store query if set.
func (k KindRef) URI() string {
	if k.Name == "" {
		return ""
	}
	scheme := SchemeDomain
	if k.Kind == KindTag {
		scheme = SchemeTag
	}
	u := scheme + ":" + k.Name
	if k.Store == "" {
		return u
	}
	q := "store=" + k.Store
	if k.Repository != "" {
		q += "&repository=" + k.Repository
	}
	return u + "?" + q
}

// ParseKindRef parses yerk-domain:/yerk-tag: or short domain:/tag:.
// Optional ?store= / &repository= is allowed on both long and short forms.
func ParseKindRef(s string) (KindRef, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return KindRef{}, fmt.Errorf("empty identifier")
	}
	if strings.Contains(s, "#") {
		return KindRef{}, fmt.Errorf("kind id %q: fragment not allowed", s)
	}
	base, query, hasQuery := strings.Cut(s, "?")
	if hasQuery && query == "" {
		return KindRef{}, fmt.Errorf("kind id %q: missing store query", s)
	}

	kind, name, err := splitKindBase(base)
	if err != nil {
		return KindRef{}, err
	}
	if err := validateSegment(name); err != nil {
		return KindRef{}, fmt.Errorf("kind id %q: %w", s, err)
	}
	ref := KindRef{Kind: kind, Name: name}
	if hasQuery {
		store, repo, err := parseStoreQuery(query)
		if err != nil {
			return KindRef{}, fmt.Errorf("kind id %q: %w", s, err)
		}
		ref.Store = store
		ref.Repository = repo
	}
	return ref, nil
}

func splitKindBase(base string) (kind, name string, err error) {
	switch {
	case strings.HasPrefix(base, SchemeDomain+":"):
		return KindDomain, strings.TrimPrefix(base, SchemeDomain+":"), nil
	case strings.HasPrefix(base, SchemeTag+":"):
		return KindTag, strings.TrimPrefix(base, SchemeTag+":"), nil
	case strings.HasPrefix(base, "domain:"):
		return KindDomain, strings.TrimPrefix(base, "domain:"), nil
	case strings.HasPrefix(base, "tag:"):
		return KindTag, strings.TrimPrefix(base, "tag:"), nil
	default:
		return "", "", fmt.Errorf("not a domain/tag id")
	}
}

// IsKindID reports whether s looks like a domain/tag id (before full parse).
func IsKindID(s string) bool {
	s = strings.TrimSpace(s)
	base, _, _ := strings.Cut(s, "?")
	_, _, err := splitKindBase(base)
	return err == nil
}

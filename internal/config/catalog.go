package config

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/pelletier/go-toml/v2"

	"github.com/salotz/yerk/internal/id"
	"github.com/salotz/yerk/internal/subproject"
)

// Catalog is the host-global project registry.
type Catalog struct {
	// Domains is the closed vocabulary of project domains (ADR 029).
	Domains []string `toml:"domains,omitempty"`
	// Tags is the closed vocabulary of labels projects may use (ADR 010).
	// Declared at the top of catalog.toml; project tags must be members.
	Tags []string `toml:"tags,omitempty"`
	// Subproject is catalog-wide in-tree marker scanning (filenames only).
	// Omitted table or omitted sentinels key → hardcoded default.
	// sentinels = [] → scan nothing. Explicit list replaces the default.
	Subproject *CatalogSubproject `toml:"subproject,omitempty"`
	// Domain is [domain.<name>] owned stores (not config.toml [domains] roots).
	Domain map[string]OwnedStores `toml:"domain,omitempty"`
	// Tag is [tag.<name>] owned stores. Keys must be in Tags.
	Tag map[string]OwnedStores `toml:"tag,omitempty"`
	// Projects is the registered project list.
	Projects []Project `toml:"projects"`
}

// CatalogSubproject is the optional catalog.toml [subproject] table.
type CatalogSubproject struct {
	// Sentinels is a pointer so omitted vs empty array are distinct.
	Sentinels *[]string `toml:"sentinels"`
}

// Project is one registered software project.
type Project struct {
	// Name is the short project name (within Domain). Full bare id is domain/name.
	Name string `toml:"name"`
	// Domain is the required logical namespace for ids/URIs (ADR 012).
	// Not a filesystem root (ADR 014).
	Domain string `toml:"domain"`
	// Remote is the primary git remote URI (or path). MVP: one remote.
	Remote string `toml:"remote"`
	// DefaultReplica overrides remote HEAD branch short name when set (main replica).
	DefaultReplica string `toml:"default_replica,omitempty"`
	// WorkspaceStyle is an optional per-project ambient style name (ADR 013).
	// Prefer Style for name+params (ADR 018); this mirrors Style.Name for callers.
	WorkspaceStyle string `toml:"-"`
	// Style is the optional ambient style override (string or params; ADR 018).
	Style StyleSpec `toml:"-"`
	// ReplicaMethod is optional (worktree|clone); consumed by replica create (ADR 016).
	ReplicaMethod string `toml:"replica_method,omitempty"`
	// Tags group projects for bulk operations. Each entry must appear in
	// Catalog.Tags (closed vocabulary).
	Tags []string `toml:"tags,omitempty"`
	// Stores are project-owned store definitions (ADR 029).
	Stores map[string]CatalogStore `toml:"stores,omitempty"`
}

// ID returns the bare project identifier domain/name.
func (p Project) ID() string {
	return id.Ref{Domain: strings.TrimSpace(p.Domain), Project: strings.TrimSpace(p.Name)}.BareProject()
}

// URI returns the canonical project URI yerk://domain/name.
func (p Project) URI() string {
	return id.ProjectURI(strings.TrimSpace(p.Domain), strings.TrimSpace(p.Name))
}

// EmptyCatalog is a catalog with no projects.
func EmptyCatalog() Catalog {
	return Catalog{Projects: nil}
}

// EffectiveSentinels is the marker basenames to scan in live replicas.
//
//	[subproject] omitted, or sentinels key omitted → hardcoded default
//	sentinels = []                                 → none (no subprojects)
//	sentinels = ["…"]                              → those names only (replace)
func (c Catalog) EffectiveSentinels() []string {
	if c.Subproject == nil || c.Subproject.Sentinels == nil {
		return []string{subproject.DefaultSentinel}
	}
	return normalizeSentinelNames(*c.Subproject.Sentinels)
}

func normalizeSentinelNames(in []string) []string {
	seen := make(map[string]struct{}, len(in))
	out := make([]string, 0, len(in))
	for _, raw := range in {
		s := strings.TrimSpace(raw)
		if s == "" || strings.ContainsAny(s, `/\`) {
			continue
		}
		if _, ok := seen[s]; ok {
			continue
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	return out
}

// LoadCatalog reads catalog.toml if present, else returns an empty catalog.
// Non-empty catalogs are validated (declared tags; project tags ⊆ declared).
// Legacy project `path` fields are rejected (host paths belong in config.toml
// [[projects]] — ADR 014).
func LoadCatalog() (Catalog, error) {
	path, err := CatalogPath()
	if err != nil {
		return EmptyCatalog(), err
	}
	cat, err := loadCatalogFile(path, true)
	if err != nil {
		return EmptyCatalog(), err
	}
	if err := cat.Validate(); err != nil {
		return EmptyCatalog(), fmt.Errorf("catalog %s: %w", path, err)
	}
	return cat, nil
}

func loadCatalogFile(path string, missingOK bool) (Catalog, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if missingOK && errors.Is(err, os.ErrNotExist) {
			return EmptyCatalog(), nil
		}
		return EmptyCatalog(), fmt.Errorf("read catalog %s: %w", path, err)
	}
	if err := rejectLegacyProjectPaths(data); err != nil {
		return EmptyCatalog(), fmt.Errorf("catalog %s: %w", path, err)
	}
	var cat Catalog
	if err := toml.Unmarshal(data, &cat); err != nil {
		return EmptyCatalog(), fmt.Errorf("parse catalog %s: %w", path, err)
	}
	if err := applyCatalogStyleSpecs(data, &cat); err != nil {
		return EmptyCatalog(), fmt.Errorf("catalog %s: %w", path, err)
	}
	return cat, nil
}

// applyCatalogStyleSpecs fills Project.Style from flexible workspace_style values.
func applyCatalogStyleSpecs(data []byte, cat *Catalog) error {
	var raw struct {
		Projects []map[string]any `toml:"projects"`
	}
	if err := toml.Unmarshal(data, &raw); err != nil {
		return err
	}
	if len(raw.Projects) != len(cat.Projects) {
		// Fall through: still try by index when counts match only.
		return nil
	}
	for i := range cat.Projects {
		row := raw.Projects[i]
		v, ok := row["workspace_style"]
		if !ok {
			continue
		}
		spec, err := ParseStyleValue(v)
		if err != nil {
			return fmt.Errorf("project %q: %w", cat.Projects[i].ID(), err)
		}
		cat.Projects[i].Style = spec
		cat.Projects[i].WorkspaceStyle = spec.Name()
	}
	return nil
}

// rejectLegacyProjectPaths fails if any catalog [[projects]] row still sets path=
// (host workspace location moved to config.toml [[projects]], ADR 014).
func rejectLegacyProjectPaths(data []byte) error {
	var raw struct {
		Projects []map[string]any `toml:"projects"`
	}
	if err := toml.Unmarshal(data, &raw); err != nil {
		return nil // parse errors handled by main unmarshal
	}
	for i, row := range raw.Projects {
		if _, ok := row["path"]; !ok {
			continue
		}
		name, _ := row["name"].(string)
		domain, _ := row["domain"].(string)
		label := strings.TrimSpace(name)
		if d := strings.TrimSpace(domain); d != "" && label != "" {
			label = d + "/" + label
		}
		if label == "" {
			label = fmt.Sprintf("projects[%d]", i)
		}
		return fmt.Errorf("project %q: catalog path is not supported (ADR 014); set config.toml [domains] and/or [[projects]] path, then remove path from the catalog row", label)
	}
	return nil
}

// Validate checks identity fields, closed tag vocabulary, and project rows.
// Empty catalogs (no projects) are valid even with no declared tags.
func (c Catalog) Validate() error {
	allowed, err := tagSet(c.Tags, "catalog tags")
	if err != nil {
		return err
	}
	allowedDomains, err := tagSet(c.Domains, "catalog domains")
	if err != nil {
		return err
	}
	seenID := make(map[string]struct{}, len(c.Projects))
	for _, p := range c.Projects {
		name := strings.TrimSpace(p.Name)
		domain := strings.TrimSpace(p.Domain)
		label := name
		if label == "" {
			label = "(unnamed)"
		}
		if name == "" {
			return fmt.Errorf("project %q: empty name", label)
		}
		if domain == "" {
			return fmt.Errorf("project %q: domain is required (ADR 012)", name)
		}
		if err := validateIdentitySegment("domain", domain); err != nil {
			return fmt.Errorf("project %q: %w", name, err)
		}
		if _, ok := allowedDomains[domain]; !ok {
			return fmt.Errorf("project %q: domain %q not declared in catalog domains", name, domain)
		}
		if err := validateIdentitySegment("name", name); err != nil {
			return fmt.Errorf("project %q: %w", name, err)
		}
		pid := domain + "/" + name
		if _, dup := seenID[pid]; dup {
			return fmt.Errorf("duplicate project id %q", pid)
		}
		seenID[pid] = struct{}{}

		seen := make(map[string]struct{}, len(p.Tags))
		for _, raw := range p.Tags {
			t := strings.TrimSpace(raw)
			if t == "" {
				return fmt.Errorf("project %q: empty tag name", name)
			}
			if t != raw {
				return fmt.Errorf("project %q: tag %q has leading/trailing space", name, raw)
			}
			if _, ok := allowed[t]; !ok {
				return fmt.Errorf("project %q: tag %q not declared in catalog tags", name, t)
			}
			if _, dup := seen[t]; dup {
				return fmt.Errorf("project %q: duplicate tag %q", name, t)
			}
			seen[t] = struct{}{}
		}
	}
	if err := c.validateStores(allowedDomains, allowed); err != nil {
		return err
	}
	return nil
}

func validateIdentitySegment(what, s string) error {
	ref, err := id.Parse(s)
	if err != nil || ref.Domain != "" || ref.Replica != "" || ref.Project != s {
		return fmt.Errorf("invalid %s %q (use letters, digits, '-', '_', '.')", what, s)
	}
	return nil
}

// tagSet builds a set from a declared tag list; rejects empty and duplicate names.
func tagSet(tags []string, what string) (map[string]struct{}, error) {
	out := make(map[string]struct{}, len(tags))
	for _, raw := range tags {
		t := strings.TrimSpace(raw)
		if t == "" {
			return nil, fmt.Errorf("%s: empty tag name", what)
		}
		if t != raw {
			return nil, fmt.Errorf("%s: tag %q has leading/trailing space", what, raw)
		}
		if _, dup := out[t]; dup {
			return nil, fmt.Errorf("%s: duplicate %q", what, t)
		}
		out[t] = struct{}{}
	}
	return out, nil
}

// HasTag reports whether tag is in the catalog's declared vocabulary.
func (c Catalog) HasTag(tag string) bool {
	tag = strings.TrimSpace(tag)
	if tag == "" {
		return false
	}
	for _, t := range c.Tags {
		if t == tag {
			return true
		}
	}
	return false
}

// Find returns the project with the given short name, or false if missing.
// If multiple domains share the name, the first row wins — prefer Resolve
// for CLI/user input (ADR 012 ambiguity errors).
func (c Catalog) Find(name string) (Project, bool) {
	name = strings.TrimSpace(name)
	for _, p := range c.Projects {
		if p.Name == name {
			return p, true
		}
	}
	return Project{}, false
}

// FindID returns the project with bare id domain/name (or URI-equivalent pair).
func (c Catalog) FindID(domain, name string) (Project, bool) {
	domain = strings.TrimSpace(domain)
	name = strings.TrimSpace(name)
	for _, p := range c.Projects {
		if p.Domain == domain && p.Name == name {
			return p, true
		}
	}
	return Project{}, false
}

// ProjectKeys returns identity keys for id.Expand.
func (c Catalog) ProjectKeys() []id.ProjectKey {
	out := make([]id.ProjectKey, 0, len(c.Projects))
	for _, p := range c.Projects {
		out = append(out, id.ProjectKey{
			Domain: strings.TrimSpace(p.Domain),
			Name:   strings.TrimSpace(p.Name),
		})
	}
	return out
}

// Resolve expands a bare id, short name, or yerk:// URI to a catalog project
// and parsed ref. The ref may include a replica segment from the input.
func (c Catalog) Resolve(input string) (Project, id.Ref, error) {
	ref, err := id.Expand(input, c.ProjectKeys())
	if err != nil {
		return Project{}, id.Ref{}, err
	}
	p, ok := c.FindID(ref.Domain, ref.Project)
	if !ok {
		return Project{}, id.Ref{}, fmt.Errorf("project %q not in catalog", ref.BareProject())
	}
	return p, ref, nil
}

// FilterTag returns projects that include tag. Empty tag returns all.
// Does not validate that tag is declared; prefer SelectByTag for CLI filters.
func (c Catalog) FilterTag(tag string) []Project {
	if tag == "" {
		out := make([]Project, len(c.Projects))
		copy(out, c.Projects)
		return out
	}
	var out []Project
	for _, p := range c.Projects {
		for _, t := range p.Tags {
			if t == tag {
				out = append(out, p)
				break
			}
		}
	}
	return out
}

// SelectByTag returns projects that list tag. Tag must be non-empty and
// declared in the catalog vocabulary (ADR 010). An empty match set is not
// an error (declared tag with no projects yet).
func (c Catalog) SelectByTag(tag string) ([]Project, error) {
	tag = strings.TrimSpace(tag)
	if tag == "" {
		return nil, fmt.Errorf("tag required")
	}
	if !c.HasTag(tag) {
		return nil, fmt.Errorf("unknown tag %q (not in catalog tags)", tag)
	}
	return c.FilterTag(tag), nil
}

// FilterDomain returns projects whose Domain equals domain (exact match after
// trim). Empty domain returns a copy of all projects.
func (c Catalog) FilterDomain(domain string) []Project {
	domain = strings.TrimSpace(domain)
	if domain == "" {
		out := make([]Project, len(c.Projects))
		copy(out, c.Projects)
		return out
	}
	var out []Project
	for _, p := range c.Projects {
		if strings.TrimSpace(p.Domain) == domain {
			out = append(out, p)
		}
	}
	return out
}

// SelectByDomain returns projects in domain. Domain must be non-empty.
// Domains are not a closed vocabulary (unlike tags); an empty match set is
// not an error here (callers decide read vs mutate empty policy). ADR 022.
func (c Catalog) SelectByDomain(domain string) ([]Project, error) {
	domain = strings.TrimSpace(domain)
	if domain == "" {
		return nil, fmt.Errorf("domain required")
	}
	return c.FilterDomain(domain), nil
}

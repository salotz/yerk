package config

import (
	"fmt"
	"sort"
	"strings"
)

// RFC 34 repository location kinds (ADR 029).
const (
	RepositoryKindShare         = "share"
	RepositoryKindObjectStorage = "object-storage"

	StoreOwnerDomain  = "domain"
	StoreOwnerTag     = "tag"
	StoreOwnerProject = "project"
)

// OwnedStores is catalog [domain.<name>.stores.*] or [tag.<name>.stores.*].
type OwnedStores struct {
	Stores map[string]CatalogStore `toml:"stores"`
}

// OwnedHostStores is a config.toml overlay nest for domain- or tag-owned stores.
type OwnedHostStores struct {
	Stores map[string]HostStore `toml:"stores"`
	// Hooks are job ids enabled for every project in this domain (ADR 030).
	Hooks []string `toml:"hooks,omitempty"`
}

// CatalogStore is one owned store definition.
type CatalogStore struct {
	DefaultRepository string                       `toml:"default_repository"`
	Description       string                       `toml:"description,omitempty"`
	Repositories      map[string]CatalogRepository `toml:"repositories"`
}

// CatalogRepository is one catalog store location.
type CatalogRepository struct {
	Kind string `toml:"kind"`
	URL  string `toml:"url"`
}

// HostStore overlays locator fields; it cannot add stores or repositories.
type HostStore struct {
	DefaultRepository string                    `toml:"default_repository,omitempty"`
	Repositories      map[string]HostRepository `toml:"repositories"`
}

// HostRepository overlays locator fields.
type HostRepository struct {
	URL      string `toml:"url,omitempty"`
	Method   string `toml:"method,omitempty"`
	Endpoint string `toml:"endpoint,omitempty"`
	Remote   string `toml:"remote,omitempty"`
}

// EffectiveStore is a catalog store after host overlay.
type EffectiveStore struct {
	OwnerKind         string
	OwnerID           string
	Name              string
	Description       string
	DefaultRepository string
	Repositories      []EffectiveRepository
}

// EffectiveRepository is one location after overlay.
type EffectiveRepository struct {
	Name     string
	Kind     string
	URL      string
	Method   string
	Endpoint string
	Remote   string
}

func (c Catalog) validateStores(allowedDomains, allowedTags map[string]struct{}) error {
	for rawDomain, group := range c.Domain {
		domain := strings.TrimSpace(rawDomain)
		if domain == "" {
			return fmt.Errorf("catalog [domain]: empty domain name")
		}
		if domain != rawDomain {
			return fmt.Errorf("catalog [domain] %q: name has leading/trailing space", rawDomain)
		}
		if err := validateIdentitySegment("domain", domain); err != nil {
			return fmt.Errorf("catalog [domain] %q: %w", domain, err)
		}
		if _, ok := allowedDomains[domain]; !ok {
			return fmt.Errorf("catalog [domain.%s]: domain not declared in catalog domains", domain)
		}
		if err := validateOwnedStoreMap(group.Stores, fmt.Sprintf("catalog [domain.%s]", domain)); err != nil {
			return err
		}
	}
	for rawTag, group := range c.Tag {
		tag := strings.TrimSpace(rawTag)
		if tag == "" {
			return fmt.Errorf("catalog [tag]: empty tag name")
		}
		if tag != rawTag {
			return fmt.Errorf("catalog [tag] %q: name has leading/trailing space", rawTag)
		}
		if _, ok := allowedTags[tag]; !ok {
			return fmt.Errorf("catalog [tag.%s]: tag not declared in catalog tags", tag)
		}
		if err := validateOwnedStoreMap(group.Stores, fmt.Sprintf("catalog [tag.%s]", tag)); err != nil {
			return err
		}
	}
	for _, p := range c.Projects {
		label := p.ID()
		if err := validateOwnedStoreMap(p.Stores, fmt.Sprintf("project %q", label)); err != nil {
			return err
		}
		if err := c.validateProjectStoreUnion(p); err != nil {
			return err
		}
	}
	return nil
}

func (c Catalog) validateProjectStoreUnion(p Project) error {
	seen := map[string]string{}
	add := func(name, src string) error {
		if prev, ok := seen[name]; ok {
			return fmt.Errorf("project %q: store %q defined on both %s and %s", p.ID(), name, prev, src)
		}
		seen[name] = src
		return nil
	}
	if group, ok := c.Domain[strings.TrimSpace(p.Domain)]; ok {
		for name := range group.Stores {
			if err := add(name, "domain "+strings.TrimSpace(p.Domain)); err != nil {
				return err
			}
		}
	}
	for _, t := range p.Tags {
		tag := strings.TrimSpace(t)
		if group, ok := c.Tag[tag]; ok {
			for name := range group.Stores {
				if err := add(name, "tag "+tag); err != nil {
					return err
				}
			}
		}
	}
	for name := range p.Stores {
		if err := add(name, "the project"); err != nil {
			return err
		}
	}
	return nil
}

func validateOwnedStoreMap(stores map[string]CatalogStore, where string) error {
	for rawName, st := range stores {
		name := strings.TrimSpace(rawName)
		if name == "" {
			return fmt.Errorf("%s: empty store name", where)
		}
		if name != rawName {
			return fmt.Errorf("%s store %q: name has leading/trailing space", where, rawName)
		}
		if err := validateIdentitySegment("store", name); err != nil {
			return fmt.Errorf("%s store %q: %w", where, name, err)
		}
		if err := validateCatalogStore(where+" store "+name, name, st); err != nil {
			return err
		}
	}
	return nil
}

func validateCatalogStore(where, name string, st CatalogStore) error {
	def := strings.TrimSpace(st.DefaultRepository)
	if def == "" {
		return fmt.Errorf("%s: default_repository is required", where)
	}
	if err := validateIdentitySegment("repository", def); err != nil {
		return fmt.Errorf("%s: %w", where, err)
	}
	if len(st.Repositories) == 0 {
		return fmt.Errorf("%s: at least one repository is required", where)
	}
	if _, ok := st.Repositories[def]; !ok {
		return fmt.Errorf("%s: default_repository %q is not a repository of this store", where, def)
	}
	for rawRepo, repo := range st.Repositories {
		rname := strings.TrimSpace(rawRepo)
		if rname == "" {
			return fmt.Errorf("%s: empty repository name", where)
		}
		if rname != rawRepo {
			return fmt.Errorf("%s repository %q: name has leading/trailing space", where, rawRepo)
		}
		if err := validateIdentitySegment("repository", rname); err != nil {
			return fmt.Errorf("%s repository %q: %w", where, rname, err)
		}
		kind := strings.TrimSpace(repo.Kind)
		if !validRepositoryKind(kind) {
			return fmt.Errorf("%s repository %q: kind must be %q or %q", where, rname, RepositoryKindShare, RepositoryKindObjectStorage)
		}
		if strings.TrimSpace(repo.URL) == "" {
			return fmt.Errorf("%s repository %q: url is required", where, rname)
		}
	}
	_ = name
	return nil
}

func validRepositoryKind(kind string) bool {
	return kind == RepositoryKindShare || kind == RepositoryKindObjectStorage
}

func (c Config) validateStoreOverlayShape() error {
	for rawDomain, group := range c.Domain {
		domain := strings.TrimSpace(rawDomain)
		if domain == "" {
			return fmt.Errorf("config [domain]: empty domain name")
		}
		if err := validateIdentitySegment("domain", domain); err != nil {
			return fmt.Errorf("config [domain] %q: %w", domain, err)
		}
		if err := validateHostStoreMap(group.Stores, fmt.Sprintf("config [domain.%s]", domain)); err != nil {
			return err
		}
	}
	for rawTag, group := range c.Tag {
		tag := strings.TrimSpace(rawTag)
		if tag == "" {
			return fmt.Errorf("config [tag]: empty tag name")
		}
		if err := validateHostStoreMap(group.Stores, fmt.Sprintf("config [tag.%s]", tag)); err != nil {
			return err
		}
	}
	for _, hp := range c.Projects {
		if err := validateHostStoreMap(hp.Stores, fmt.Sprintf("config [[projects]] %q", hp.ID())); err != nil {
			return err
		}
	}
	return nil
}

func validateHostStoreMap(stores map[string]HostStore, where string) error {
	for rawName, overlay := range stores {
		name := strings.TrimSpace(rawName)
		if name == "" {
			return fmt.Errorf("%s: empty store name", where)
		}
		if name != rawName {
			return fmt.Errorf("%s store %q: name has leading/trailing space", where, rawName)
		}
		if err := validateIdentitySegment("store", name); err != nil {
			return fmt.Errorf("%s store %q: %w", where, name, err)
		}
		if def := strings.TrimSpace(overlay.DefaultRepository); def != "" {
			if err := validateIdentitySegment("repository", def); err != nil {
				return fmt.Errorf("%s store %q: %w", where, name, err)
			}
		}
		for rawRepo := range overlay.Repositories {
			rname := strings.TrimSpace(rawRepo)
			if rname == "" {
				return fmt.Errorf("%s store %q: empty repository name", where, name)
			}
			if err := validateIdentitySegment("repository", rname); err != nil {
				return fmt.Errorf("%s store %q repository %q: %w", where, name, rname, err)
			}
		}
	}
	return nil
}

// ValidateStoreOverlays checks that config overlays name catalog stores and repositories.
func (c Config) ValidateStoreOverlays(cat Catalog) error {
	if err := c.validateStoreOverlayShape(); err != nil {
		return err
	}
	for domain, group := range c.Domain {
		for name, overlay := range group.Stores {
			st, ok := cat.FindStore(StoreOwnerDomain, domain, name)
			if !ok {
				return fmt.Errorf("config [domain.%s] store %q: unknown store", domain, name)
			}
			if err := validateOverlayMatch(fmt.Sprintf("config [domain.%s] store %q", domain, name), st, overlay); err != nil {
				return err
			}
		}
	}
	for tag, group := range c.Tag {
		for name, overlay := range group.Stores {
			st, ok := cat.FindStore(StoreOwnerTag, tag, name)
			if !ok {
				return fmt.Errorf("config [tag.%s] store %q: unknown store", tag, name)
			}
			if err := validateOverlayMatch(fmt.Sprintf("config [tag.%s] store %q", tag, name), st, overlay); err != nil {
				return err
			}
		}
	}
	for _, hp := range c.Projects {
		for name, overlay := range hp.Stores {
			st, ok := cat.FindStore(StoreOwnerProject, hp.ID(), name)
			if !ok {
				return fmt.Errorf("config [[projects]] %q store %q: unknown store", hp.ID(), name)
			}
			if err := validateOverlayMatch(fmt.Sprintf("config [[projects]] %q store %q", hp.ID(), name), st, overlay); err != nil {
				return err
			}
		}
	}
	return nil
}

func validateOverlayMatch(where string, st CatalogStore, overlay HostStore) error {
	if def := strings.TrimSpace(overlay.DefaultRepository); def != "" {
		if _, ok := st.Repositories[def]; !ok {
			return fmt.Errorf("%s: default_repository %q is not a repository of this store", where, def)
		}
	}
	for rname := range overlay.Repositories {
		if _, ok := st.Repositories[rname]; !ok {
			return fmt.Errorf("%s repository %q: unknown repository", where, rname)
		}
	}
	return nil
}

// FindStore returns one owned catalog store.
func (c Catalog) FindStore(ownerKind, ownerID, name string) (CatalogStore, bool) {
	ownerKind = strings.TrimSpace(ownerKind)
	ownerID = strings.TrimSpace(ownerID)
	name = strings.TrimSpace(name)
	switch ownerKind {
	case StoreOwnerDomain:
		group, ok := c.Domain[ownerID]
		if !ok {
			return CatalogStore{}, false
		}
		st, ok := group.Stores[name]
		return st, ok
	case StoreOwnerTag:
		group, ok := c.Tag[ownerID]
		if !ok {
			return CatalogStore{}, false
		}
		st, ok := group.Stores[name]
		return st, ok
	case StoreOwnerProject:
		p, ok := c.findProjectID(ownerID)
		if !ok {
			return CatalogStore{}, false
		}
		st, ok := p.Stores[name]
		return st, ok
	default:
		return CatalogStore{}, false
	}
}

func (c Catalog) findProjectID(ownerID string) (Project, bool) {
	for _, p := range c.Projects {
		if p.ID() == ownerID {
			return p, true
		}
	}
	return Project{}, false
}

// AllOwnedStores lists every catalog store (domain, then tag, then project), names sorted per owner.
func (c Catalog) AllOwnedStores() []EffectiveStore {
	var out []EffectiveStore
	domains := sortedKeys(c.Domain)
	for _, domain := range domains {
		for _, name := range sortedStoreNames(c.Domain[domain].Stores) {
			st := c.Domain[domain].Stores[name]
			out = append(out, skeletonStore(StoreOwnerDomain, domain, name, st))
		}
	}
	tags := sortedKeys(c.Tag)
	for _, tag := range tags {
		for _, name := range sortedStoreNames(c.Tag[tag].Stores) {
			st := c.Tag[tag].Stores[name]
			out = append(out, skeletonStore(StoreOwnerTag, tag, name, st))
		}
	}
	for _, p := range c.Projects {
		for _, name := range sortedStoreNames(p.Stores) {
			st := p.Stores[name]
			out = append(out, skeletonStore(StoreOwnerProject, p.ID(), name, st))
		}
	}
	return out
}

func skeletonStore(kind, ownerID, name string, st CatalogStore) EffectiveStore {
	return EffectiveStore{
		OwnerKind:         kind,
		OwnerID:           ownerID,
		Name:              name,
		Description:       strings.TrimSpace(st.Description),
		DefaultRepository: strings.TrimSpace(st.DefaultRepository),
	}
}

// BoundStores returns stores a project sees, in union order (domain, tags, project).
func (c Catalog) BoundStores(p Project) []EffectiveStore {
	var out []EffectiveStore
	if group, ok := c.Domain[strings.TrimSpace(p.Domain)]; ok {
		for _, name := range sortedStoreNames(group.Stores) {
			st := group.Stores[name]
			out = append(out, skeletonStore(StoreOwnerDomain, strings.TrimSpace(p.Domain), name, st))
		}
	}
	for _, t := range p.Tags {
		tag := strings.TrimSpace(t)
		if group, ok := c.Tag[tag]; ok {
			for _, name := range sortedStoreNames(group.Stores) {
				st := group.Stores[name]
				out = append(out, skeletonStore(StoreOwnerTag, tag, name, st))
			}
		}
	}
	for _, name := range sortedStoreNames(p.Stores) {
		st := p.Stores[name]
		out = append(out, skeletonStore(StoreOwnerProject, p.ID(), name, st))
	}
	return out
}

// BoundStoreNames returns local store names a project sees, in union order.
func (c Catalog) BoundStoreNames(p Project) []string {
	bound := c.BoundStores(p)
	out := make([]string, 0, len(bound))
	for _, st := range bound {
		out = append(out, st.Name)
	}
	return out
}

func (c Config) overlayFor(ownerKind, ownerID, name string) (HostStore, bool) {
	switch ownerKind {
	case StoreOwnerDomain:
		group, ok := c.Domain[ownerID]
		if !ok {
			return HostStore{}, false
		}
		over, ok := group.Stores[name]
		return over, ok
	case StoreOwnerTag:
		group, ok := c.Tag[ownerID]
		if !ok {
			return HostStore{}, false
		}
		over, ok := group.Stores[name]
		return over, ok
	case StoreOwnerProject:
		hp, ok := c.findHostProjectID(ownerID)
		if !ok {
			return HostStore{}, false
		}
		over, ok := hp.Stores[name]
		return over, ok
	default:
		return HostStore{}, false
	}
}

func (c Config) findHostProjectID(ownerID string) (HostProject, bool) {
	for _, hp := range c.Projects {
		if hp.ID() == ownerID {
			return hp, true
		}
	}
	return HostProject{}, false
}

// OverlayStore applies a host overlay to one owned catalog store.
func (c Config) OverlayStore(ownerKind, ownerID, name string, st CatalogStore) (EffectiveStore, error) {
	name = strings.TrimSpace(name)
	where := fmt.Sprintf("%s %s store %q", ownerKind, ownerID, name)
	if err := validateCatalogStore(where, name, st); err != nil {
		return EffectiveStore{}, err
	}
	overlay, hasOverlay := c.overlayFor(ownerKind, ownerID, name)
	def := strings.TrimSpace(st.DefaultRepository)
	if hasOverlay {
		if odef := strings.TrimSpace(overlay.DefaultRepository); odef != "" {
			if _, ok := st.Repositories[odef]; !ok {
				return EffectiveStore{}, fmt.Errorf("config overlay %s: default_repository %q is not a repository of this store", where, odef)
			}
			def = odef
		}
	}

	repoNames := sortedStoreRepoNames(st.Repositories)
	repos := make([]EffectiveRepository, 0, len(repoNames))
	for _, rname := range repoNames {
		src := st.Repositories[rname]
		er := EffectiveRepository{
			Name: rname,
			Kind: strings.TrimSpace(src.Kind),
			URL:  strings.TrimSpace(src.URL),
		}
		if hasOverlay {
			if over, ok := overlay.Repositories[rname]; ok {
				if u := strings.TrimSpace(over.URL); u != "" {
					er.URL = u
				}
				er.Method = strings.TrimSpace(over.Method)
				er.Endpoint = strings.TrimSpace(over.Endpoint)
				er.Remote = strings.TrimSpace(over.Remote)
			}
		}
		repos = append(repos, er)
	}

	return EffectiveStore{
		OwnerKind:         ownerKind,
		OwnerID:           ownerID,
		Name:              name,
		Description:       strings.TrimSpace(st.Description),
		DefaultRepository: def,
		Repositories:      repos,
	}, nil
}

// OverlayStores returns every owned catalog store after host overlay.
func (c Config) OverlayStores(cat Catalog) ([]EffectiveStore, error) {
	owned := cat.AllOwnedStores()
	out := make([]EffectiveStore, 0, len(owned))
	for _, sk := range owned {
		st, ok := cat.FindStore(sk.OwnerKind, sk.OwnerID, sk.Name)
		if !ok {
			return nil, fmt.Errorf("unknown store %s %s %q", sk.OwnerKind, sk.OwnerID, sk.Name)
		}
		es, err := c.OverlayStore(sk.OwnerKind, sk.OwnerID, sk.Name, st)
		if err != nil {
			return nil, err
		}
		out = append(out, es)
	}
	return out, nil
}

// OverlayStoresFor returns effective stores a project sees, in union order.
func (c Config) OverlayStoresFor(cat Catalog, p Project) ([]EffectiveStore, error) {
	bound := cat.BoundStores(p)
	out := make([]EffectiveStore, 0, len(bound))
	for _, sk := range bound {
		st, ok := cat.FindStore(sk.OwnerKind, sk.OwnerID, sk.Name)
		if !ok {
			return nil, fmt.Errorf("unknown store %s %s %q", sk.OwnerKind, sk.OwnerID, sk.Name)
		}
		es, err := c.OverlayStore(sk.OwnerKind, sk.OwnerID, sk.Name, st)
		if err != nil {
			return nil, err
		}
		out = append(out, es)
	}
	return out, nil
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func sortedStoreNames(m map[string]CatalogStore) []string {
	return sortedKeys(m)
}

func sortedStoreRepoNames(m map[string]CatalogRepository) []string {
	return sortedKeys(m)
}

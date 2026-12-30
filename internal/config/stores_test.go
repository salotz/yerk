package config_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/salotz/yerk/internal/config"
)

const nestedStoresCatalogTOML = `
domains = ["personal"]
tags = ["science", "mool"]

[domain.personal.stores.private]
default_repository = "local"

[domain.personal.stores.private.repositories.local]
kind = "share"
url = "~/.local/store/personal-private"

[tag.mool.stores.dvc]
default_repository = "cas"

[tag.mool.stores.dvc.repositories.cas]
kind = "object-storage"
url = "s3://mool-dvc"

[[projects]]
name = "wepy"
domain = "personal"
remote = "git@example.com:example/wepy.git"
tags = ["science", "mool"]

[projects.stores.data]
default_repository = "local"

[projects.stores.data.repositories.local]
kind = "share"
url = "~/.local/store/wepy/data"
`

const nestedStoresConfigTOML = `
[workspace]
style = "workspace-dir"

[domain.personal.stores.private]
default_repository = "local"

[domain.personal.stores.private.repositories.local]
method = "file"
`

func TestLoadCatalogNestedStores(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "catalog.toml"), []byte(nestedStoresCatalogTOML), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("YERK__CONFIG_DIR", dir)
	t.Setenv("YERK__CATALOG", "")

	cat, err := config.LoadCatalog()
	if err != nil {
		t.Fatal(err)
	}
	st, ok := cat.FindStore(config.StoreOwnerDomain, "personal", "private")
	if !ok || st.DefaultRepository != "local" {
		t.Fatalf("domain store: ok=%v %+v", ok, st)
	}
	p := cat.Projects[0]
	got := cat.BoundStoreNames(p)
	want := []string{"private", "dvc", "data"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("bound: got %v want %v", got, want)
	}
}

func TestLoadNestedStoreOverlay(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "catalog.toml"), []byte(nestedStoresCatalogTOML), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "config.toml"), []byte(nestedStoresConfigTOML), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("YERK__CONFIG_DIR", dir)
	t.Setenv("YERK__CONFIG", "")
	t.Setenv("YERK__CATALOG", "")
	t.Setenv("YERK__WORKSPACE_STYLE", "")

	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	cat, err := config.LoadCatalog()
	if err != nil {
		t.Fatal(err)
	}
	if err := cfg.ValidateStoreOverlays(cat); err != nil {
		t.Fatal(err)
	}
	st, ok := cat.FindStore(config.StoreOwnerDomain, "personal", "private")
	if !ok {
		t.Fatal("missing domain store")
	}
	es, err := cfg.OverlayStore(config.StoreOwnerDomain, "personal", "private", st)
	if err != nil {
		t.Fatal(err)
	}
	if es.Repositories[0].Method != "file" {
		t.Fatalf("overlay method: %+v", es.Repositories)
	}
}

func TestCatalogValidateNestedStores(t *testing.T) {
	t.Parallel()
	okStore := config.CatalogStore{
		DefaultRepository: "local",
		Repositories: map[string]config.CatalogRepository{
			"local": {Kind: config.RepositoryKindShare, URL: "~/x"},
		},
	}
	ok := config.Catalog{
		Domains: []string{"personal"},
		Domain: map[string]config.OwnedStores{
			"personal": {Stores: map[string]config.CatalogStore{"private": okStore}},
		},
		Projects: []config.Project{{Name: "wepy", Domain: "personal"}},
	}
	if err := ok.Validate(); err != nil {
		t.Fatal(err)
	}

	err := (config.Catalog{
		Domains:  []string{"personal"},
		Projects: []config.Project{{Name: "wepy", Domain: "work"}},
	}).Validate()
	if err == nil || !strings.Contains(err.Error(), "not declared in catalog domains") {
		t.Fatalf("undeclared domain: %v", err)
	}

	err = (config.Catalog{
		Domains: []string{"personal"},
		Domain: map[string]config.OwnedStores{
			"personal": {Stores: map[string]config.CatalogStore{"data": okStore}},
		},
		Projects: []config.Project{{
			Name: "wepy", Domain: "personal",
			Stores: map[string]config.CatalogStore{"data": okStore},
		}},
	}).Validate()
	if err == nil || !strings.Contains(err.Error(), "defined on both") {
		t.Fatalf("duplicate local name: %v", err)
	}
}

func TestValidateStoreOverlaysNested(t *testing.T) {
	t.Parallel()
	cat := config.Catalog{
		Domains: []string{"personal"},
		Domain: map[string]config.OwnedStores{
			"personal": {Stores: map[string]config.CatalogStore{
				"private": {
					DefaultRepository: "local",
					Repositories: map[string]config.CatalogRepository{
						"local": {Kind: config.RepositoryKindShare, URL: "~/x"},
					},
				},
			}},
		},
		Projects: []config.Project{{Name: "wepy", Domain: "personal"}},
	}
	ok := config.Config{
		Domain: map[string]config.OwnedHostStores{
			"personal": {Stores: map[string]config.HostStore{
				"private": {Repositories: map[string]config.HostRepository{"local": {Method: "file"}}},
			}},
		},
	}
	if err := ok.ValidateStoreOverlays(cat); err != nil {
		t.Fatal(err)
	}
	bad := config.Config{
		Domain: map[string]config.OwnedHostStores{
			"personal": {Stores: map[string]config.HostStore{"nope": {}}},
		},
	}
	err := bad.ValidateStoreOverlays(cat)
	if err == nil || !strings.Contains(err.Error(), "unknown store") {
		t.Fatalf("unknown overlay: %v", err)
	}
}

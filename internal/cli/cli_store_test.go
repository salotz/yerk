package cli_test

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/salotz/yerk/internal/cli"
)

const nestedStoreCat = `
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

const nestedStoreCfg = `
[workspace]
style = "workspace-dir"

[domains]
personal = "/tmp/yerk-test-personal"
`

func setupNestedStoreHost(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	setYerkHostEnv(t, dir)
	writeHostConfig(t, dir, nestedStoreCfg, nestedStoreCat)
}

func runYerk(t *testing.T, args ...string) (string, error) {
	t.Helper()
	var out, errBuf bytes.Buffer
	streams := cli.IO{Out: &out, Err: &errBuf}
	err := cli.Execute(context.Background(), streams, args)
	return out.String(), err
}

func TestStoreListAndGetNested(t *testing.T) {
	setupNestedStoreHost(t)

	out, err := runYerk(t, "store", "list", "--output", "json")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, `"kind": "StoreList"`) || !strings.Contains(out, `"private"`) {
		t.Fatalf("list json: %s", out)
	}

	out, err = runYerk(t, "store", "get", "domain:personal", "private", "--output", "json")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, `"kind": "Store"`) || !strings.Contains(out, `"domain"`) {
		t.Fatalf("get json: %s", out)
	}

	out, err = runYerk(t, "store", "get", "personal/wepy", "data", "--output", "json")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, `"personal/wepy"`) {
		t.Fatalf("project get: %s", out)
	}

	_, err = runYerk(t, "store", "get", "domain:personal", "missing")
	if err == nil {
		t.Fatal("expected missing store")
	}
}

func TestProjectStoreListResolveNested(t *testing.T) {
	setupNestedStoreHost(t)

	out, err := runYerk(t, "project", "store", "list", "personal/wepy")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "private") || !strings.Contains(out, "dvc") || !strings.Contains(out, "data") {
		t.Fatalf("list names: %s", out)
	}

	out, err = runYerk(t, "project", "store", "resolve", "personal/wepy", "data", "--output", "json")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, `"kind": "StoreResolve"`) {
		t.Fatalf("resolve json: %s", out)
	}
	if !strings.Contains(out, `"selectorURI": "yerk://personal/wepy?store=data"`) {
		t.Fatalf("selector: %s", out)
	}

	out, err = runYerk(t, "get", "yerk://personal/wepy?store=data", "--output", "json")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, `"kind": "StoreResolve"`) {
		t.Fatalf("get selector: %s", out)
	}
}

func TestGetDomainAndTag(t *testing.T) {
	setupNestedStoreHost(t)

	out, err := runYerk(t, "get", "domain:personal", "--output", "json")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, `"kind": "Domain"`) || !strings.Contains(out, `"yerk-domain:personal"`) {
		t.Fatalf("get domain: %s", out)
	}

	out, err = runYerk(t, "get", "yerk-domain:personal?store=private", "--output", "json")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, `"kind": "Store"`) {
		t.Fatalf("get domain store: %s", out)
	}

	out, err = runYerk(t, "get", "tag:mool", "--output", "json")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, `"kind": "Tag"`) || !strings.Contains(out, `"yerk-tag:mool"`) {
		t.Fatalf("get tag: %s", out)
	}

	out, err = runYerk(t, "get", "personal/wepy", "--output", "json")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, `"kind": "ProjectInfo"`) || !strings.Contains(out, `"private"`) {
		t.Fatalf("projectinfo stores: %s", out)
	}
}

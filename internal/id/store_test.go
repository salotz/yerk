package id_test

import (
	"strings"
	"testing"

	"github.com/salotz/yerk/internal/id"
)

func TestParseStoreSelector(t *testing.T) {
	t.Parallel()
	sel, err := id.ParseStoreSelector("yerk://personal/wepy?store=personal-sidecar")
	if err != nil {
		t.Fatal(err)
	}
	if sel.Domain != "personal" || sel.Project != "wepy" || sel.Store != "personal-sidecar" || sel.Repository != "" {
		t.Fatalf("%+v", sel)
	}
	if sel.URI() != "yerk://personal/wepy?store=personal-sidecar" {
		t.Fatalf("URI: %q", sel.URI())
	}

	sel, err = id.ParseStoreSelector("yerk://personal/wepy?repository=tigris&store=personal-sidecar")
	if err != nil {
		t.Fatal(err)
	}
	if sel.Store != "personal-sidecar" || sel.Repository != "tigris" {
		t.Fatalf("%+v", sel)
	}
	if sel.URI() != "yerk://personal/wepy?store=personal-sidecar&repository=tigris" {
		t.Fatalf("canonical URI: %q", sel.URI())
	}
}

func TestParseStoreSelectorErrors(t *testing.T) {
	t.Parallel()
	bads := []string{
		"",
		"personal/wepy?store=sidecar",
		"yerk://personal/wepy",
		"yerk://personal/wepy?repository=tigris",
		"yerk://personal/wepy/main?store=sidecar",
		"yerk://personal/wepy/main/alpha?store=sidecar",
		"yerk://personal/wepy?store=sidecar&store=other",
		"yerk://personal/wepy?store=sidecar&foo=bar",
		"yerk://personal/wepy?store=",
		"yerk://personal/wepy?store=sidecar#frag",
		"yerk://personal/wepy?store=bad name",
	}
	for _, s := range bads {
		if _, err := id.ParseStoreSelector(s); err == nil {
			t.Fatalf("ParseStoreSelector(%q): expected error", s)
		}
	}
}

func TestParseStillRejectsQueryOnIdentity(t *testing.T) {
	t.Parallel()
	_, err := id.Parse("yerk://personal/wepy?store=sidecar")
	if err == nil || !strings.Contains(err.Error(), "query") {
		t.Fatalf("Parse identity should still reject query: %v", err)
	}
}

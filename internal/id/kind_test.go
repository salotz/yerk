package id_test

import (
	"testing"

	"github.com/salotz/yerk/internal/id"
)

func TestParseKindRef(t *testing.T) {
	t.Parallel()
	k, err := id.ParseKindRef("domain:personal")
	if err != nil || k.Kind != id.KindDomain || k.Name != "personal" || k.URI() != "yerk-domain:personal" {
		t.Fatalf("%+v %v", k, err)
	}
	k, err = id.ParseKindRef("yerk-tag:mool")
	if err != nil || k.Kind != id.KindTag || k.URI() != "yerk-tag:mool" {
		t.Fatalf("%+v %v", k, err)
	}
	k, err = id.ParseKindRef("yerk-domain:personal?store=private")
	if err != nil || k.Store != "private" || k.URI() != "yerk-domain:personal?store=private" {
		t.Fatalf("%+v %v", k, err)
	}
}

func TestParseKindRefRejects(t *testing.T) {
	t.Parallel()
	for _, s := range []string{"personal", "yerk://personal/yerk", "yerk-domain://personal", "yerk:personal"} {
		if _, err := id.ParseKindRef(s); err == nil {
			t.Fatalf("expected error for %q", s)
		}
	}
}

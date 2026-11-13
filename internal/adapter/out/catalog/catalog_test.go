package catalog

import (
	"testing"

	"top1logic/chat/config"
)

func TestEmbeddedCatalogIsValid(t *testing.T) {
	c, err := Parse(config.ModelsYAML)
	if err != nil {
		t.Fatal(err)
	}
	if !c.Has(c.Default()) || len(c.List()) == 0 {
		t.Fatalf("bad catalog: %+v", c.List())
	}
}

func TestParseRejectsUnknownDefault(t *testing.T) {
	if _, err := Parse([]byte("default: x\nmodels:\n  - {id: a, model: m}\n")); err == nil {
		t.Fatal("want error")
	}
}

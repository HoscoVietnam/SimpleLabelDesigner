package main

import (
	"path/filepath"
	"testing"

	"github.com/withcoresystem/sld/internal/store"
	"github.com/withcoresystem/sld/pkg/label"
)

func TestResolveCodeDataSequence(t *testing.T) {
	a := NewApp()
	db, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	a.store = db

	tpl := label.SampleTemplate()
	tpl.ID = "tpl_code_test"
	tpl.Code = &label.CodeRule{
		Pattern: "LOT-{{seq:4}}-{{check}}",
		Scope:   "template",
		Start:   1,
		Step:    1,
		Padding: 4,
	}
	data := map[string]any{"customer": "ACME"}

	peek1, err := a.resolveCodeData(tpl, data, 0, false)
	if err != nil {
		t.Fatal(err)
	}
	peek2, err := a.resolveCodeData(tpl, data, 0, false)
	if err != nil {
		t.Fatal(err)
	}
	if peek1["code"] != peek2["code"] {
		t.Fatalf("peek changed: %v -> %v", peek1["code"], peek2["code"])
	}
	if data["code"] != nil {
		t.Fatal("resolveCodeData mutated the caller map")
	}

	printed, err := a.resolveCodeData(tpl, data, 0, true)
	if err != nil {
		t.Fatal(err)
	}
	if printed["code"] != peek1["code"] {
		t.Fatalf("print code = %v, peek = %v", printed["code"], peek1["code"])
	}
	after, err := a.resolveCodeData(tpl, data, 0, false)
	if err != nil {
		t.Fatal(err)
	}
	if after["code"] == printed["code"] {
		t.Fatalf("sequence did not advance after print: %v", printed["code"])
	}
}

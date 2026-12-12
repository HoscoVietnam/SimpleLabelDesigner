package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/withcoresystem/sld/internal/store"
	"github.com/withcoresystem/sld/pkg/formatdata"
)

func TestConnectorHelpers(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "orders.csv")
	if err := os.WriteFile(src, []byte("Customer\nA\n"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	fp1, err := fileFingerprint(src)
	if err != nil || fp1 == "" {
		t.Fatalf("fingerprint = %q err=%v", fp1, err)
	}
	fp2, _ := fileFingerprint(src)
	if fp1 != fp2 {
		t.Fatalf("fingerprint not stable: %q vs %q", fp1, fp2)
	}

	seen := loadSeen(`{"abc":true}`)
	if !seen["abc"] {
		t.Fatalf("loadSeen = %#v", seen)
	}
	seen["def"] = true
	raw := writeSeen(seen)
	round := loadSeen(raw)
	if !round["abc"] || !round["def"] {
		t.Fatalf("seen round-trip = %#v", round)
	}

	target := filepath.Join(dir, "processed")
	if err := moveTo(src, target); err != nil {
		t.Fatalf("moveTo: %v", err)
	}
	if _, err := os.Stat(filepath.Join(target, "orders.csv")); err != nil {
		t.Fatalf("moved file missing: %v", err)
	}
	if _, err := os.Stat(src); !os.IsNotExist(err) {
		t.Fatalf("source still exists")
	}

	h1, _ := rowHash(map[string]any{"id": "1", "name": "A"})
	h2, _ := rowHash(map[string]any{"name": "A", "id": "1"})
	if h1 == "" || h1 != h2 {
		t.Fatalf("row hash not stable: %q vs %q", h1, h2)
	}
}

func TestSaveConnectorRejectsBadFormats(t *testing.T) {
	a := NewApp()
	db, err := store.Open(filepath.Join(t.TempDir(), "connectors.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer db.Close()
	a.store = db
	_, err = a.SaveConnector(store.Connector{
		Name: "bad format", Kind: "sql", PrinterID: "zebra-zpl-203",
		Formats: map[string]formatdata.FieldFormat{"qty": {Type: "eval"}},
	})
	if err == nil {
		t.Fatal("expected invalid format to be rejected")
	}
}

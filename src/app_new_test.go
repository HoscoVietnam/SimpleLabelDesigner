package main

import (
	"path/filepath"
	"testing"

	"github.com/withcoresystem/sld/internal/store"
	"github.com/withcoresystem/sld/pkg/label"
)

func TestNewBlankTemplate(t *testing.T) {
	a := NewApp()
	db, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer db.Close()
	a.store = db

	tpl := a.NewTemplate()
	if tpl.Name != "Untitled" {
		t.Fatalf("name = %q", tpl.Name)
	}
	if len(tpl.Elements) != 0 {
		t.Fatalf("expected blank elements, got %d", len(tpl.Elements))
	}
	if tpl.Layout == nil || tpl.Layout.Orientation != "landscape" {
		t.Fatalf("expected landscape default, got %#v", tpl.Layout)
	}
	if tpl.Size.WidthMM != 150 || tpl.Size.HeightMM != 100 {
		t.Fatalf("expected 150x100 default, got %.1fx%.1f", tpl.Size.WidthMM, tpl.Size.HeightMM)
	}
	if tpl.ID == "" || tpl.ID == label.SampleTemplate().ID {
		t.Fatalf("id = %q", tpl.ID)
	}
	stored, err := db.LoadTemplate(tpl.ID)
	if err != nil || stored == nil {
		t.Fatalf("stored template = %#v err=%v", stored, err)
	}
	if stored.Name != "Untitled" {
		t.Fatalf("stored name = %q", stored.Name)
	}
}

func TestNewAppStartsBlank(t *testing.T) {
	a := NewApp()
	tpl := a.CurrentTemplate()
	if tpl.Name != "Untitled" || len(tpl.Elements) != 0 {
		t.Fatalf("startup template = %q with %d elements", tpl.Name, len(tpl.Elements))
	}
	if tpl.Layout == nil || tpl.Layout.Orientation != "landscape" {
		t.Fatalf("startup orientation = %#v", tpl.Layout)
	}
}

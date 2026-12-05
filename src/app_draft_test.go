package main

import (
	"os"
	"testing"

	"github.com/withcoresystem/sld/pkg/label"
)

func TestDraftRoundTrip(t *testing.T) {
	a := NewApp()
	a.configDir = t.TempDir()
	tpl := &label.Template{
		SchemaVersion: 1, ID: "draft", Name: "Draft", DPI: 203,
		Size:     label.Size{WidthMM: 50, HeightMM: 30},
		Elements: []label.Element{{ID: "t", Type: label.ElementText, Text: "hello"}},
	}
	if err := a.SaveDraft(tpl); err != nil {
		t.Fatal(err)
	}
	got, err := a.LoadDraft()
	if err != nil || got == nil {
		t.Fatalf("LoadDraft = %#v, %v", got, err)
	}
	if got.Template.ID != "draft" || got.Template.Elements[0].Text != "hello" || got.SavedAt == "" {
		t.Fatalf("draft = %#v", got)
	}
	if err := a.ClearDraft(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(a.configDir + "/draft.json"); !os.IsNotExist(err) {
		t.Fatal("draft file still exists")
	}
	got, err = a.LoadDraft()
	if err != nil || got != nil {
		t.Fatalf("LoadDraft after clear = %#v, %v", got, err)
	}
}

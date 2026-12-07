package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/withcoresystem/sld/internal/shared"
	"github.com/withcoresystem/sld/pkg/label"
)

func TestTemplateLibrary(t *testing.T) {
	dir := t.TempDir()
	app := &App{configDir: dir}
	folder := filepath.Join(dir, "templates")
	if err := os.MkdirAll(folder, 0o755); err != nil {
		t.Fatal(err)
	}
	tpl := label.SampleTemplate()
	tpl.ID = "tpl_library_test"
	tpl.Name = "Library test"
	raw, err := json.Marshal(tpl)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(folder, "library-test.sld")
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatal(err)
	}

	items, err := app.ListTemplateLibrary()
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 {
		t.Fatalf("items = %d", len(items))
	}
	if items[0].ID != tpl.ID || items[0].Name != tpl.Name || items[0].Thumbnail == "" {
		t.Fatalf("unexpected item: %#v", items[0])
	}
	found, err := app.FindTemplate(tpl.ID)
	if err != nil || found == nil || found.ID != tpl.ID {
		t.Fatalf("FindTemplate: %#v %v", found, err)
	}
}

func TestTemplateLibraryAssignsID(t *testing.T) {
	dir := t.TempDir()
	tpl := label.SampleTemplate()
	tpl.ID = ""
	raw, err := json.Marshal(tpl)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "no-id.sld")
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := readTemplateFile(path)
	if err != nil {
		t.Fatal(err)
	}
	want := label.TemplateIDForPath(path)
	if got.ID != want {
		t.Fatalf("ID = %q, want %q", got.ID, want)
	}
	if got.Name != tpl.Name {
		t.Fatalf("Name = %q, want %q", got.Name, tpl.Name)
	}
}

func TestTemplateFolderShared(t *testing.T) {
	sharedDir := t.TempDir()
	t.Setenv("SLD_SHARED_DIR", sharedDir)
	folder := filepath.Join(sharedDir, "templates")
	if err := os.MkdirAll(folder, 0o755); err != nil {
		t.Fatal(err)
	}
	app := &App{configDir: t.TempDir()}
	if got := app.GetTemplateFolder(); got != folder {
		t.Fatalf("default shared folder = %q, want %q", got, folder)
	}

	custom := filepath.Join(sharedDir, "custom")
	if err := os.MkdirAll(custom, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := shared.Save(shared.Settings{TemplateFolder: custom}); err != nil {
		t.Fatal(err)
	}
	if got := app.GetTemplateFolder(); got != custom {
		t.Fatalf("shared setting = %q, want %q", got, custom)
	}
}

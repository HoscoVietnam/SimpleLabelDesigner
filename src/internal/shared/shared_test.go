package shared

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSaveLoad(t *testing.T) {
	t.Setenv("SLD_SHARED_DIR", t.TempDir())
	want := filepath.Join(t.TempDir(), "templates")
	if err := Save(Settings{TemplateFolder: want}); err != nil {
		t.Fatalf("Save: %v", err)
	}
	got, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got.TemplateFolder != want {
		t.Fatalf("TemplateFolder = %q, want %q", got.TemplateFolder, want)
	}
}

func TestLoadBOM(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("SLD_SHARED_DIR", dir)
	want := filepath.Join(dir, "templates")
	payload := append([]byte("\xef\xbb\xbf"), []byte(`{"templateFolder":"`+want+`"}`)...)
	if err := os.WriteFile(filepath.Join(dir, settingsFile), payload, 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got.TemplateFolder != want {
		t.Fatalf("TemplateFolder = %q, want %q", got.TemplateFolder, want)
	}
}

func TestLoadMissing(t *testing.T) {
	t.Setenv("SLD_SHARED_DIR", filepath.Join(t.TempDir(), "missing"))
	got, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got.TemplateFolder != "" {
		t.Fatalf("TemplateFolder = %q, want empty", got.TemplateFolder)
	}
}

func TestDefaultTemplateFolderAndWritable(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("SLD_SHARED_DIR", dir)
	folder := DefaultTemplateFolder()
	if folder != filepath.Join(dir, "templates") {
		t.Fatalf("DefaultTemplateFolder = %q", folder)
	}
	if !Writable(folder) {
		t.Fatalf("expected %s to be writable", folder)
	}
	if _, err := os.Stat(folder); err != nil {
		t.Fatalf("folder not created: %v", err)
	}
}

package main

import (
	"path/filepath"
	"testing"

	"github.com/withcoresystem/sld/pkg/label"
)

func TestTemplateFileRoundTrip(t *testing.T) {
	a := NewApp()
	path := filepath.Join(t.TempDir(), "demo.sld")
	written, err := a.ExportTemplatePath(path, label.SampleTemplate())
	if err != nil {
		t.Fatalf("ExportTemplatePath: %v", err)
	}
	loaded, err := a.OpenTemplatePath(written)
	if err != nil {
		t.Fatalf("OpenTemplatePath: %v", err)
	}
	if loaded.Name != "demo" {
		t.Fatalf("name = %q", loaded.Name)
	}
	if len(loaded.Elements) != len(label.SampleTemplate().Elements) {
		t.Fatalf("elements = %d", len(loaded.Elements))
	}
}

func TestFindSLDPath(t *testing.T) {
	if got := findSLDPath([]string{"sld", "/tmp/A.SLD"}); got != "/tmp/A.SLD" {
		t.Fatalf("got %q", got)
	}
	if got := findSLDPath([]string{"--flag", "x.txt"}); got != "" {
		t.Fatalf("got %q", got)
	}
}

func TestTemplateLayoutRoundTrip(t *testing.T) {
	a := NewApp()
	tpl := label.SampleTemplate()
	tpl.Layout = &label.Layout{
		Media:         "4x6",
		Orientation:   "portrait",
		MediaWidthMM:  101.6,
		MediaHeightMM: 152.4,
		Columns:       1,
		Rows:          1,
	}
	path := filepath.Join(t.TempDir(), "layout.sld")
	written, err := a.ExportTemplatePath(path, tpl)
	if err != nil {
		t.Fatalf("ExportTemplatePath: %v", err)
	}
	loaded, err := a.OpenTemplatePath(written)
	if err != nil {
		t.Fatalf("OpenTemplatePath: %v", err)
	}
	if loaded.Layout == nil || loaded.Layout.Media != "4x6" {
		t.Fatalf("layout = %#v", loaded.Layout)
	}
	if loaded.Layout.MediaWidthMM != 101.6 || loaded.Layout.MediaHeightMM != 152.4 {
		t.Fatalf("layout size = %#v", loaded.Layout)
	}
}

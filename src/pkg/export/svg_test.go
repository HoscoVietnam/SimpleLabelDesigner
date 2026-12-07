package export

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"strings"
	"testing"

	"github.com/withcoresystem/sld/pkg/label"
)

func TestSVG(t *testing.T) {
	tpl := label.SampleTemplate()
	out, ext, err := BytesAt(tpl, map[string]any{"asset_tag": "A-1"}, "svg", 0)
	if err != nil {
		t.Fatal(err)
	}
	if ext != "svg" {
		t.Fatalf("ext = %q", ext)
	}
	s := string(out)
	for _, want := range []string{`<?xml`, `<svg`, `</svg>`, `<text`, `<rect`} {
		if !strings.Contains(s, want) {
			t.Fatalf("SVG missing %q", want)
		}
	}
	var root struct {
		XMLName xml.Name
	}
	if err := xml.Unmarshal(out, &root); err != nil {
		t.Fatalf("SVG is not well-formed XML: %v", err)
	}
	if root.XMLName.Local != "svg" {
		t.Fatalf("root = %q", root.XMLName.Local)
	}
}

func TestSVGAllZIP(t *testing.T) {
	tpl := label.SampleTemplate()
	rows := []map[string]any{{"asset_tag": "A-1"}, {"asset_tag": "A-2"}}
	out, ext, err := BytesAll(tpl, rows, "svg", "labels")
	if err != nil {
		t.Fatal(err)
	}
	if ext != "zip" {
		t.Fatalf("ext = %q", ext)
	}
	zr, err := zip.NewReader(bytes.NewReader(out), int64(len(out)))
	if err != nil {
		t.Fatal(err)
	}
	if len(zr.File) != 2 || !strings.HasSuffix(zr.File[0].Name, ".svg") {
		t.Fatalf("unexpected zip entries: %#v", zr.File)
	}
}

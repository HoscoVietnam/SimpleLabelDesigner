package export

import (
	"archive/zip"
	"bytes"
	"strings"
	"testing"

	"github.com/withcoresystem/sld/pkg/label"
)

func TestBytesAllPDF(t *testing.T) {
	tpl := label.SampleTemplate()
	rows := []map[string]any{{"asset_tag": "A-1"}, {"asset_tag": "A-2"}}
	out, ext, err := BytesAll(tpl, rows, "pdf", "labels")
	if err != nil {
		t.Fatal(err)
	}
	if ext != "pdf" {
		t.Fatalf("ext = %q", ext)
	}
	if !bytes.HasPrefix(out, []byte("%PDF-")) || !strings.Contains(string(out), "/Count 2") || !strings.Contains(string(out), "%%EOF") {
		t.Fatalf("multi-page PDF structure incomplete")
	}
}

func TestBytesAllZIP(t *testing.T) {
	tpl := label.SampleTemplate()
	rows := []map[string]any{{"asset_tag": "A-1"}, {"asset_tag": "A-2"}}
	for _, format := range []string{"png", "jpeg"} {
		out, ext, err := BytesAll(tpl, rows, format, "labels")
		if err != nil {
			t.Fatalf("%s: %v", format, err)
		}
		if ext != "zip" {
			t.Fatalf("%s ext = %q", format, ext)
		}
		zr, err := zip.NewReader(bytes.NewReader(out), int64(len(out)))
		if err != nil {
			t.Fatalf("%s zip: %v", format, err)
		}
		if len(zr.File) != 2 {
			t.Fatalf("%s files = %d", format, len(zr.File))
		}
	}
}

func TestBytesAllFromKeepsRecordNumbers(t *testing.T) {
	tpl := label.SampleTemplate()
	rows := []map[string]any{{"asset_tag": "A-5"}, {"asset_tag": "A-6"}, {"asset_tag": "A-7"}}
	for _, format := range []string{"png", "svg", "jpeg"} {
		out, ext, err := BytesAllFrom(tpl, rows, format, "labels", 4)
		if err != nil {
			t.Fatalf("%s: %v", format, err)
		}
		if ext != "zip" {
			t.Fatalf("%s ext = %q", format, ext)
		}
		zr, err := zip.NewReader(bytes.NewReader(out), int64(len(out)))
		if err != nil {
			t.Fatalf("%s zip: %v", format, err)
		}
		if len(zr.File) != 3 {
			t.Fatalf("%s files = %d", format, len(zr.File))
		}
		extName := format
		if extName == "jpeg" {
			extName = "jpg"
		}
		want := []string{
			"labels-0005." + extName,
			"labels-0006." + extName,
			"labels-0007." + extName,
		}
		for i, w := range want {
			if zr.File[i].Name != w {
				t.Fatalf("%s file[%d] = %q, want %q", format, i, zr.File[i].Name, w)
			}
		}
	}
}

func TestPDFAllFromPageCount(t *testing.T) {
	tpl := label.SampleTemplate()
	rows := []map[string]any{{"asset_tag": "A-5"}, {"asset_tag": "A-6"}}
	out, ext, err := BytesAllFrom(tpl, rows, "pdf", "labels", 4)
	if err != nil {
		t.Fatal(err)
	}
	if ext != "pdf" {
		t.Fatalf("ext = %q", ext)
	}
	if !strings.Contains(string(out), "/Count 2") {
		t.Fatalf("PDF page count missing")
	}
}

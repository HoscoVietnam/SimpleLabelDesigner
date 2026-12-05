package export

import (
	"bytes"
	"strings"
	"testing"

	"github.com/withcoresystem/sld/pkg/label"
)

func TestExportFormats(t *testing.T) {
	tpl := label.SampleTemplate()
	for _, format := range []string{"png", "jpeg", "pdf"} {
		out, ext, err := Bytes(tpl, map[string]any{}, format)
		if err != nil {
			t.Fatalf("%s: %v", format, err)
		}
		if len(out) < 100 {
			t.Fatalf("%s payload too small: %d", format, len(out))
		}
		switch format {
		case "png":
			if !bytes.HasPrefix(out, []byte("\x89PNG")) {
				t.Fatalf("png signature missing")
			}
			if ext != "png" {
				t.Fatalf("ext = %q", ext)
			}
		case "jpeg":
			if !bytes.HasPrefix(out, []byte("\xff\xd8")) {
				t.Fatalf("jpeg signature missing")
			}
			if ext != "jpg" {
				t.Fatalf("ext = %q", ext)
			}
		case "pdf":
			if !bytes.HasPrefix(out, []byte("%PDF-1.4")) {
				t.Fatalf("pdf header missing")
			}
			if !strings.Contains(string(out), "/Subtype /Image") || !strings.Contains(string(out), "%%EOF") {
				t.Fatalf("pdf structure incomplete")
			}
			if ext != "pdf" {
				t.Fatalf("ext = %q", ext)
			}
		}
	}
}

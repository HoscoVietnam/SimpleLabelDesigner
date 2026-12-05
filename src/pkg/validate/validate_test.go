package validate

import (
	"testing"

	"github.com/withcoresystem/sld/pkg/label"
)

func TestTemplateFindsMissingOverflowAndBadBarcode(t *testing.T) {
	tpl := &label.Template{
		Size: label.Size{WidthMM: 50, HeightMM: 30}, DPI: 203,
		Elements: []label.Element{
			{ID: "missing", Type: label.ElementText, X: 1, Y: 1, W: 40, H: 6,
				Text: "Hi {{nope}}", Style: label.Style{FontSizePt: 9, Color: "#111827"}},
			{ID: "overflow", Type: label.ElementText, X: 1, Y: 8, W: 8, H: 3,
				Text: "A very long line that cannot fit", Style: label.Style{FontSizePt: 20, Color: "#111827"}},
			{ID: "bc", Type: label.ElementBarcode, X: 1, Y: 14, W: 40, H: 12,
				Barcode: &label.Barcode{Symbology: "ean13", Data: "123"},
				Style:   label.Style{Color: "#000000"}},
		},
	}
	issues := Template(tpl, map[string]any{"name": "An"}, 0)
	codes := map[string]bool{}
	for _, issue := range issues {
		codes[issue.Code] = true
	}
	for _, want := range []string{"field_missing", "text_overflow", "barcode_invalid"} {
		if !codes[want] {
			t.Fatalf("missing %s in %#v", want, issues)
		}
	}
}

func TestTemplateResolvesFieldsBeforeChecking(t *testing.T) {
	tpl := &label.Template{
		Size: label.Size{WidthMM: 50, HeightMM: 30}, DPI: 203,
		Elements: []label.Element{{
			ID: "t", Type: label.ElementText, X: 1, Y: 1, W: 48, H: 8,
			Text: "Hi {{name}}", Style: label.Style{FontSizePt: 9, Color: "#111827"},
		}},
	}
	if issues := Template(tpl, map[string]any{"name": "An"}, 0); len(issues) != 0 {
		t.Fatalf("unexpected issues: %#v", issues)
	}
}

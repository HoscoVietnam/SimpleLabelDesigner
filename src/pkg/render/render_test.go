package render

import (
	"bytes"
	"image"
	"image/png"
	"testing"

	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/oned"
	"github.com/makiuchi-d/gozxing/qrcode"
	"github.com/withcoresystem/sld/pkg/label"
)

func TestRenderSample(t *testing.T) {
	tpl := label.SampleTemplate()
	res, err := RenderPNG(tpl, Options{})
	if err != nil {
		t.Fatalf("RenderPNG: %v", err)
	}
	if res.DPI != 203 {
		t.Fatalf("dpi = %d, want 203", res.DPI)
	}
	img, err := png.Decode(bytes.NewReader(res.PNG))
	if err != nil {
		t.Fatalf("decode png: %v", err)
	}
	if got, want := img.Bounds().Dx(), 799; got != want {
		t.Fatalf("width = %d, want %d", got, want)
	}
	if got, want := img.Bounds().Dy(), 1199; got != want {
		t.Fatalf("height = %d, want %d", got, want)
	}
	if !hasInk(img) {
		t.Fatal("rendered label has no ink")
	}
}

func TestRenderDPI(t *testing.T) {
	tpl := label.SampleTemplate()
	res, err := RenderPNG(tpl, Options{DPI: 300})
	if err != nil {
		t.Fatalf("RenderPNG: %v", err)
	}
	if res.DPI != 300 {
		t.Fatalf("dpi = %d, want 300", res.DPI)
	}
	if res.WidthPx != 1181 || res.HeightPx != 1772 {
		t.Fatalf("size = %dx%d, want 1181x1772", res.WidthPx, res.HeightPx)
	}
}

func TestRenderEmptyText(t *testing.T) {
	tpl := &label.Template{
		Size: label.Size{WidthMM: 50, HeightMM: 30},
		DPI:  203,
		Elements: []label.Element{{
			ID: "t", Type: label.ElementText, X: 2, Y: 2, W: 40, H: 10, Text: "",
			Style: label.Style{FontSizePt: 10},
		}},
	}
	if _, err := RenderPNG(tpl, Options{}); err != nil {
		t.Fatalf("RenderPNG: %v", err)
	}
}

func TestRenderedBarcodesDecode(t *testing.T) {
	res, err := RenderPNG(label.SampleTemplate(), Options{})
	if err != nil {
		t.Fatalf("RenderPNG: %v", err)
	}
	img, err := png.Decode(bytes.NewReader(res.PNG))
	if err != nil {
		t.Fatalf("decode png: %v", err)
	}
	bmp, err := gozxing.NewBinaryBitmapFromImage(img)
	if err != nil {
		t.Fatalf("bitmap: %v", err)
	}
	if got, err := oned.NewCode128Reader().Decode(bmp, nil); err != nil {
		t.Fatalf("code128 decode: %v", err)
	} else if got.GetText() != "SLD-2026-000123" {
		t.Fatalf("code128 = %q", got.GetText())
	}
	if got, err := qrcode.NewQRCodeReader().Decode(bmp, nil); err != nil {
		t.Fatalf("qr decode: %v", err)
	} else if got.GetText() != "https://sld.local/o/000123" {
		t.Fatalf("qr = %q", got.GetText())
	}
}

func TestBarcodeSymbologies(t *testing.T) {
	cases := []struct {
		sym  string
		data string
	}{
		{"code128", "SLD-000123"},
		{"code39", "SLD000123"},
		{"code93", "SLD000123"},
		{"ean13", "5901234123457"},
		{"ean8", "96385074"},
		{"upca", "036000291452"},
		{"itf", "123456"},
		{"codabar", "A123456A"},
		{"qr", "https://sld.local/o/000123"},
		{"datamatrix", "SLD-000123"},
		{"pdf417", "SLD-000123"},
		{"aztec", "SLD-000123"},
	}
	for _, tc := range cases {
		t.Run(tc.sym, func(t *testing.T) {
			tpl := &label.Template{
				Size: label.Size{WidthMM: 60, HeightMM: 40},
				DPI:  203,
				Elements: []label.Element{{
					ID: "b", Type: label.ElementBarcode, X: 4, Y: 4, W: 50, H: 30,
					Barcode: &label.Barcode{Symbology: tc.sym, Data: tc.data},
					Style:   label.Style{Color: "#000000"},
				}},
			}
			if _, err := RenderPNG(tpl, Options{}); err != nil {
				t.Fatalf("RenderPNG: %v", err)
			}
		})
	}
}

func hasInk(img image.Image) bool {
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y += 3 {
		for x := b.Min.X; x < b.Max.X; x += 3 {
			r, g, bl, _ := img.At(x, y).RGBA()
			if r < 0x8000 || g < 0x8000 || bl < 0x8000 {
				return true
			}
		}
	}
	return false
}

func TestRenderSubSuperscript(t *testing.T) {
	for _, style := range []label.Style{
		{Subscript: true, FontSizePt: 12, Color: "#111827"},
		{Superscript: true, FontSizePt: 12, Color: "#111827"},
	} {
		tpl := &label.Template{
			Size: label.Size{WidthMM: 40, HeightMM: 20},
			DPI:  203,
			Elements: []label.Element{{
				ID: "t", Type: label.ElementText, X: 2, Y: 2, W: 36, H: 12,
				Text: "H2O x2", Style: style,
			}},
		}
		res, err := RenderPNG(tpl, Options{})
		if err != nil {
			t.Fatalf("RenderPNG: %v", err)
		}
		img, err := png.Decode(bytes.NewReader(res.PNG))
		if err != nil {
			t.Fatalf("decode: %v", err)
		}
		if !hasInk(img) {
			t.Fatal("script text rendered nothing")
		}
	}
}

func TestEncodeITF14(t *testing.T) {
	for _, data := range []string{"1234567890123", "12345678901231"} {
		if _, err := EncodeBarcode(&label.Barcode{Symbology: "itf14", Data: data}); err != nil {
			t.Fatalf("ITF-14 %q: %v", data, err)
		}
	}
	if _, err := EncodeBarcode(&label.Barcode{Symbology: "itf14", Data: "123"}); err == nil {
		t.Fatal("expected invalid ITF-14 length error")
	}
}

func TestRenderSmallEANAtPreviewDPI(t *testing.T) {
	tpl := &label.Template{
		Size: label.Size{WidthMM: 40, HeightMM: 30}, DPI: 203,
		Elements: []label.Element{{
			ID: "ean", Type: label.ElementBarcode, X: 2, Y: 2, W: 14, H: 14,
			Barcode: &label.Barcode{Symbology: "ean13", Data: "123456789012"},
			Style:   label.Style{Color: "#000000"},
		}},
	}
	if _, err := RenderPNG(tpl, Options{DPI: 150, Transparent: true}); err != nil {
		t.Fatalf("small EAN preview: %v", err)
	}
}

func TestQRErrorCorrectionLevels(t *testing.T) {
	for _, level := range []string{"L", "M", "Q", "H"} {
		bc, err := EncodeBarcode(&label.Barcode{
			Symbology: "qr", Data: "https://example.com/asset/000123", ErrorCorrection: level,
		})
		if err != nil {
			t.Fatalf("QR level %s: %v", level, err)
		}
		if bc.Bounds().Dx() <= 0 {
			t.Fatalf("QR level %s has empty bounds", level)
		}
	}
}

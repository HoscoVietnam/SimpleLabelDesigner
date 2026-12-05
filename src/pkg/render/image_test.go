package render

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"testing"

	"github.com/withcoresystem/sld/pkg/label"
)

func testImageDataURL(t *testing.T) string {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 20, 10))
	draw.Draw(img, img.Bounds(), &image.Uniform{C: color.RGBA{R: 10, G: 10, B: 10, A: 255}}, image.Point{}, draw.Src)
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode: %v", err)
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
}

func TestRenderImageContain(t *testing.T) {
	tpl := &label.Template{
		Size: label.Size{WidthMM: 40, HeightMM: 20},
		DPI:  203,
		Elements: []label.Element{{
			ID: "img", Type: label.ElementImage, X: 5, Y: 5, W: 10, H: 10,
			Src:   testImageDataURL(t),
			Style: label.Style{ImageFit: "contain"},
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
		t.Fatal("image not rendered")
	}
	// The 20x10 source in a 10x10 box with contain should be 10x5 and centered,
	// leaving the lower part of the element empty white.
	pxPerMM := float64(203) / 25.4
	midX := int(10 * pxPerMM)
	inkY := int(10 * pxPerMM)
	whiteY := int(14.5 * pxPerMM)
	if isWhite(img.At(midX, inkY)) {
		t.Fatal("expected contained image ink")
	}
	if !isWhite(img.At(midX, whiteY)) {
		t.Fatal("expected empty area below contained image")
	}
}

func isWhite(c color.Color) bool {
	r, g, b, _ := c.RGBA()
	return r > 0xf000 && g > 0xf000 && b > 0xf000
}

func TestRenderImageDoesNotClipFollowingElements(t *testing.T) {
	tpl := &label.Template{
		Size: label.Size{WidthMM: 40, HeightMM: 20},
		DPI:  203,
		Elements: []label.Element{
			{
				ID: "img", Type: label.ElementImage, X: 0, Y: 0, W: 10, H: 10, Z: 0,
				Src: testImageDataURL(t),
			},
			{
				ID: "box", Type: label.ElementRect, X: 25, Y: 8, W: 10, H: 8, Z: 1,
				Style: label.Style{Fill: "#000000"},
			},
		},
	}
	res, err := RenderPNG(tpl, Options{})
	if err != nil {
		t.Fatalf("RenderPNG: %v", err)
	}
	img, err := png.Decode(bytes.NewReader(res.PNG))
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	pxPerMM := float64(203) / 25.4
	if isWhite(img.At(int(30*pxPerMM), int(12*pxPerMM))) {
		t.Fatal("element after image was clipped away")
	}
}

func TestRenderImageMissingSource(t *testing.T) {
	tpl := &label.Template{
		Size: label.Size{WidthMM: 20, HeightMM: 20},
		DPI:  203,
		Elements: []label.Element{{
			ID: "img", Type: label.ElementImage, W: 10, H: 10,
		}},
	}
	if _, err := RenderPNG(tpl, Options{}); err == nil {
		t.Fatal("expected error for empty image source")
	}
}

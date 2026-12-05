package render

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"math"
	"os"
	"strings"

	"github.com/fogleman/gg"
	"github.com/withcoresystem/sld/pkg/label"
)

// drawImage draws an image element, scaling it to the element bounds according
// to Style.ImageFit (contain by default).
func drawImage(dc *gg.Context, el label.Element, x, y, w, h float64) error {
	src := strings.TrimSpace(el.Src)
	if src == "" {
		return fmt.Errorf("image source is empty")
	}
	img, err := decodeImageSource(src)
	if err != nil {
		return err
	}
	bounds := img.Bounds()
	srcW := float64(bounds.Dx())
	srcH := float64(bounds.Dy())
	if srcW <= 0 || srcH <= 0 {
		return fmt.Errorf("image has no pixels")
	}

	fit := strings.ToLower(strings.TrimSpace(el.Style.ImageFit))
	if fit == "" {
		fit = "contain"
	}

	scaleX, scaleY := w/srcW, h/srcH
	switch fit {
	case "stretch", "fill":
		// Keep independent X/Y scales.
	case "cover":
		scale := math.Max(scaleX, scaleY)
		scaleX, scaleY = scale, scale
	default: // contain
		scale := math.Min(scaleX, scaleY)
		scaleX, scaleY = scale, scale
	}

	drawW := srcW * scaleX
	drawH := srcH * scaleY
	drawX := x + (w-drawW)/2
	drawY := y + (h-drawH)/2

	dc.Push()
	dc.DrawRectangle(x, y, w, h)
	dc.Clip()
	dc.Translate(drawX, drawY)
	dc.Scale(scaleX, scaleY)
	dc.DrawImage(img, 0, 0)
	dc.Pop()
	// gg.Pop keeps the clip mask, so clear it explicitly before drawing the
	// next element.
	dc.ResetClip()
	return nil
}

func decodeImageSource(src string) (image.Image, error) {
	if strings.HasPrefix(strings.ToLower(src), "data:") {
		comma := strings.IndexByte(src, ',')
		if comma < 0 {
			return nil, fmt.Errorf("invalid data URL")
		}
		meta := src[:comma]
		payload := src[comma+1:]
		var raw []byte
		var err error
		if strings.Contains(strings.ToLower(meta), ";base64") {
			raw, err = base64.StdEncoding.DecodeString(payload)
		} else {
			raw, err = []byte(payload), nil
		}
		if err != nil {
			return nil, fmt.Errorf("decode data URL: %w", err)
		}
		img, _, err := image.Decode(bytes.NewReader(raw))
		if err != nil {
			return nil, fmt.Errorf("decode image: %w", err)
		}
		return img, nil
	}
	file, err := os.Open(src)
	if err != nil {
		return nil, fmt.Errorf("open image: %w", err)
	}
	defer file.Close()
	img, _, err := image.Decode(file)
	if err != nil {
		return nil, fmt.Errorf("decode image: %w", err)
	}
	return img, nil
}

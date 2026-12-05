package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"math"

	"github.com/srwiley/oksvg"
	"github.com/srwiley/rasterx"
	xdraw "golang.org/x/image/draw"
)

const (
	imageMaxDim    = 2000
	imageMaxPixels = 40_000_000
)

// prepareImage keeps small images untouched and downscales/re-encodes large
// photos before they are embedded in a template. This bounds both the saved
// .sld size and the decoded memory used by the renderer.
func prepareImage(data []byte, mime string) ([]byte, string, int, int, error) {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, "", 0, 0, fmt.Errorf("decode image: %w", err)
	}
	if int64(cfg.Width)*int64(cfg.Height) > imageMaxPixels {
		return nil, "", 0, 0, fmt.Errorf("image is %d×%d (%.1f MP); maximum is 40 MP — resize it first", cfg.Width, cfg.Height, float64(cfg.Width)*float64(cfg.Height)/1_000_000)
	}
	if cfg.Width <= imageMaxDim && cfg.Height <= imageMaxDim && len(data) <= 2<<20 && cfg.Width*cfg.Height <= 8_000_000 {
		return data, mime, cfg.Width, cfg.Height, nil
	}

	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, "", 0, 0, fmt.Errorf("decode image: %w", err)
	}
	w, h := cfg.Width, cfg.Height
	if w > imageMaxDim || h > imageMaxDim {
		scale := float64(imageMaxDim) / float64(max(w, h))
		w = max(1, int(float64(w)*scale))
		h = max(1, int(float64(h)*scale))
		src = resizeImage(src, w, h)
	}

	var buf bytes.Buffer
	transparent := mime == "image/png" && imageHasAlpha(src)
	if transparent {
		enc := png.Encoder{CompressionLevel: png.DefaultCompression}
		if err := enc.Encode(&buf, src); err != nil {
			return nil, "", 0, 0, err
		}
		return buf.Bytes(), "image/png", w, h, nil
	}

	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	xdraw.Draw(dst, dst.Bounds(), &image.Uniform{C: color.White}, image.Point{}, xdraw.Src)
	xdraw.Draw(dst, dst.Bounds(), src, src.Bounds().Min, xdraw.Over)
	if err := jpeg.Encode(&buf, dst, &jpeg.Options{Quality: 92}); err != nil {
		return nil, "", 0, 0, err
	}
	return buf.Bytes(), "image/jpeg", w, h, nil
}

func resizeImage(src image.Image, w, h int) *image.RGBA {
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	xdraw.CatmullRom.Scale(dst, dst.Bounds(), src, src.Bounds(), xdraw.Over, nil)
	return dst
}

func imageHasAlpha(img image.Image) bool {
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			_, _, _, a := img.At(x, y).RGBA()
			if a < 0xffff {
				return true
			}
		}
	}
	return false
}

// rasterizeSVG renders an SVG into a high-resolution transparent PNG so the
// document stays portable and the renderer keeps supporting one image format.
func rasterizeSVG(data []byte) ([]byte, int, int, error) {
	icon, err := oksvg.ReadIconStream(bytes.NewReader(data))
	if err != nil {
		return nil, 0, 0, fmt.Errorf("parse SVG: %w", err)
	}
	vb := icon.ViewBox
	if vb.W <= 0 || vb.H <= 0 {
		return nil, 0, 0, fmt.Errorf("SVG has no viewBox or size")
	}
	maxDim := float64(imageMaxDim)
	scale := maxDim / math.Max(vb.W, vb.H)
	w := int(math.Round(vb.W * scale))
	h := int(math.Round(vb.H * scale))
	if w < 1 || h < 1 {
		return nil, 0, 0, fmt.Errorf("SVG is too small")
	}
	rgba := image.NewRGBA(image.Rect(0, 0, w, h))
	scanner := rasterx.NewScannerGV(w, h, rgba, rgba.Bounds())
	raster := rasterx.NewDasher(w, h, scanner)
	icon.SetTarget(0, 0, float64(w), float64(h))
	icon.Draw(raster, 1.0)
	var buf bytes.Buffer
	if err := png.Encode(&buf, rgba); err != nil {
		return nil, 0, 0, err
	}
	return buf.Bytes(), w, h, nil
}

func looksLikeSVG(data []byte) bool {
	head := data
	if len(head) > 2048 {
		head = head[:2048]
	}
	return bytes.Contains(bytes.ToLower(head), []byte("<svg"))
}

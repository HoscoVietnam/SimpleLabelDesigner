package export

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"strings"

	xdraw "golang.org/x/image/draw"

	"github.com/withcoresystem/sld/pkg/label"
	"github.com/withcoresystem/sld/pkg/render"
)

// Bytes renders the full media page and encodes it as png, jpeg or pdf.
func Bytes(t *label.Template, data map[string]any, format string) ([]byte, string, error) {
	return BytesAt(t, data, format, 0)
}

// BytesAt is Bytes with the record index used by {{serial}}.
func BytesAt(t *label.Template, data map[string]any, format string, index int) ([]byte, string, error) {
	format = strings.ToLower(strings.TrimSpace(format))
	if format == "" {
		format = "png"
	}
	page, err := render.RenderPagePNG(t, render.PageOptions{
		DPI:        t.DPI,
		Data:       []map[string]any{data},
		Repeat:     true,
		StartIndex: index,
	})
	if err != nil {
		return nil, "", err
	}
	switch format {
	case "png":
		return page.PNG, "png", nil
	case "jpeg", "jpg":
		jpg, err := pngToJPEG(page.PNG, 92)
		if err != nil {
			return nil, "", err
		}
		return jpg, "jpg", nil
	case "pdf":
		jpg, err := pngToJPEG(page.PNG, 92)
		if err != nil {
			return nil, "", err
		}
		cfg, err := jpeg.DecodeConfig(bytes.NewReader(jpg))
		if err != nil {
			return nil, "", err
		}
		pdf, err := PDFFromJPEG(jpg, cfg.Width, cfg.Height, page.MediaWidthMM, page.MediaHeightMM)
		if err != nil {
			return nil, "", err
		}
		return pdf, "pdf", nil
	default:
		return nil, "", fmt.Errorf("unsupported export format %q", format)
	}
}

func pngToJPEG(pngBytes []byte, quality int) ([]byte, error) {
	src, err := png.Decode(bytes.NewReader(pngBytes))
	if err != nil {
		return nil, err
	}
	b := src.Bounds()
	dst := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	xdraw.Draw(dst, dst.Bounds(), &image.Uniform{C: color.White}, image.Point{}, xdraw.Src)
	xdraw.Draw(dst, dst.Bounds(), src, b.Min, xdraw.Over)
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, dst, &jpeg.Options{Quality: quality}); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// PDFFromJPEG builds a single-page PDF that fills the page with the image.
func PDFFromJPEG(jpg []byte, pxW, pxH int, widthMM, heightMM float64) ([]byte, error) {
	if len(jpg) == 0 || pxW <= 0 || pxH <= 0 {
		return nil, fmt.Errorf("invalid JPEG payload")
	}
	pageW := widthMM / 25.4 * 72
	pageH := heightMM / 25.4 * 72
	if pageW <= 0 || pageH <= 0 {
		return nil, fmt.Errorf("invalid page size")
	}

	var buf bytes.Buffer
	offsets := make([]int, 0, 5)
	obj := func(body string) {
		offsets = append(offsets, buf.Len())
		fmt.Fprintf(&buf, "%d 0 obj\n%s\nendobj\n", len(offsets), body)
	}

	buf.WriteString("%PDF-1.4\n")
	obj("<< /Type /Catalog /Pages 2 0 R >>")
	obj("<< /Type /Pages /Kids [3 0 R] /Count 1 >>")
	obj(fmt.Sprintf(
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 %.3f %.3f] /Resources << /XObject << /Im0 4 0 R >> >> /Contents 5 0 R >>",
		pageW, pageH,
	))

	offsets = append(offsets, buf.Len())
	fmt.Fprintf(&buf,
		"4 0 obj\n<< /Type /XObject /Subtype /Image /Width %d /Height %d /ColorSpace /DeviceRGB /BitsPerComponent 8 /Filter /DCTDecode /Length %d >>\nstream\n",
		pxW, pxH, len(jpg),
	)
	buf.Write(jpg)
	buf.WriteString("\nendstream\nendobj\n")

	content := fmt.Sprintf("q %.3f 0 0 %.3f 0 0 cm /Im0 Do Q", pageW, pageH)
	obj(fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(content), content))

	xref := buf.Len()
	buf.WriteString("xref\n0 6\n0000000000 65535 f \n")
	for _, off := range offsets {
		fmt.Fprintf(&buf, "%010d 00000 n \n", off)
	}
	fmt.Fprintf(&buf, "trailer\n<< /Size 6 /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", xref)
	return buf.Bytes(), nil
}

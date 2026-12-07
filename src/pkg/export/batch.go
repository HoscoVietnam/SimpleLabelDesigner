package export

import (
	"archive/zip"
	"bytes"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/withcoresystem/sld/pkg/label"
	"github.com/withcoresystem/sld/pkg/render"
)

// BytesAll renders one page per record. PDF returns a multi-page document;
// PNG and JPEG return a ZIP archive with numbered files.
func BytesAll(t *label.Template, rows []map[string]any, format, baseName string) ([]byte, string, error) {
	return BytesAllFrom(t, rows, format, baseName, 0)
}

// BytesAllFrom is BytesAll for a selection that starts at startIndex
// (zero-based). Record numbering in file names and {{serial}} keeps the
// original record positions, so exporting records 5-10 still produces
// -0005 through -0010.
func BytesAllFrom(t *label.Template, rows []map[string]any, format, baseName string, startIndex int) ([]byte, string, error) {
	if t == nil {
		return nil, "", fmt.Errorf("template is nil")
	}
	if len(rows) == 0 {
		return nil, "", fmt.Errorf("no records to export")
	}
	if startIndex < 0 {
		startIndex = 0
	}
	format = strings.ToLower(strings.TrimSpace(format))
	if format == "" {
		format = "pdf"
	}
	baseName = safeBaseName(baseName)
	if baseName == "" {
		baseName = safeBaseName(t.Name)
	}
	if baseName == "" {
		baseName = "label"
	}

	switch format {
	case "pdf":
		out, err := PDFAllFrom(t, rows, startIndex)
		if err != nil {
			return nil, "", err
		}
		return out, "pdf", nil

	case "png", "jpeg", "jpg", "svg":
		ext := format
		if ext == "jpeg" {
			ext = "jpg"
		}
		var buf bytes.Buffer
		zw := zip.NewWriter(&buf)
		for i, row := range rows {
			index := startIndex + i
			var payload []byte
			switch format {
			case "png":
				page, err := renderPage(t, row, index)
				if err != nil {
					_ = zw.Close()
					return nil, "", fmt.Errorf("record %d: %w", index+1, err)
				}
				payload = page.PNG
			case "svg":
				svg, err := SVG(t, row, index)
				if err != nil {
					_ = zw.Close()
					return nil, "", fmt.Errorf("record %d: %w", index+1, err)
				}
				payload = svg
			default:
				jpg, _, err := renderJPEGPage(t, row, index)
				if err != nil {
					_ = zw.Close()
					return nil, "", fmt.Errorf("record %d: %w", index+1, err)
				}
				payload = jpg
			}
			name := fmt.Sprintf("%s-%04d.%s", baseName, index+1, ext)
			w, err := zw.Create(name)
			if err != nil {
				_ = zw.Close()
				return nil, "", err
			}
			if _, err := w.Write(payload); err != nil {
				_ = zw.Close()
				return nil, "", err
			}
		}
		if err := zw.Close(); err != nil {
			return nil, "", err
		}
		return buf.Bytes(), "zip", nil

	default:
		return nil, "", fmt.Errorf("unsupported export format %q", format)
	}
}

func renderPage(t *label.Template, row map[string]any, index int) (*render.PageResult, error) {
	return render.RenderPagePNG(t, render.PageOptions{
		DPI:        t.DPI,
		Data:       []map[string]any{row},
		Repeat:     true,
		StartIndex: index,
	})
}

func renderJPEGPage(t *label.Template, row map[string]any, index int) ([]byte, *render.PageResult, error) {
	page, err := renderPage(t, row, index)
	if err != nil {
		return nil, nil, err
	}
	jpg, err := pngToJPEG(page.PNG, 92)
	if err != nil {
		return nil, nil, err
	}
	return jpg, page, nil
}

func safeBaseName(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return ""
	}
	name = filepath.Base(name)
	var b strings.Builder
	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_':
			b.WriteRune(r)
		case r == ' ', r == '.':
			b.WriteByte('-')
		}
	}
	return strings.Trim(b.String(), "-")
}

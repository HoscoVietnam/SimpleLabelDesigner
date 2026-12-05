package render

import (
	"bytes"
	"image/png"
	"testing"

	"github.com/withcoresystem/sld/pkg/label"
)

func TestRenderTable(t *testing.T) {
	tpl := &label.Template{
		Size: label.Size{WidthMM: 80, HeightMM: 40},
		DPI:  203,
		Elements: []label.Element{{
			ID: "t", Type: label.ElementTable, X: 5, Y: 5, W: 70, H: 30,
			Style: label.Style{FontFamily: "Noto Sans", FontSizePt: 8, Color: "#111827"},
			Table: &label.Table{
				Columns:       []float64{20, 25, 25},
				BorderColor:   "#111827",
				BorderWidthMM: 0.2,
				CellPaddingMM: 1,
				HeaderRows:    1,
				Rows: []label.TableRow{
					{HeightMM: 10, Cells: []label.TableCell{{Text: "Item", Bold: true}, {Text: "Qty", Bold: true}, {Text: "Price", Bold: true}}},
					{HeightMM: 10, Cells: []label.TableCell{{Text: "Widget"}, {Text: "2"}, {Text: "10.00"}}},
					{HeightMM: 10, Cells: []label.TableCell{{Text: "Gadget"}, {Text: "1"}, {Text: "25.00"}}},
				},
			},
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
		t.Fatal("table rendered nothing")
	}
}

func TestTableCellStylePrecedence(t *testing.T) {
	el := label.Element{
		Style: label.Style{Align: "left", VerticalAlign: "top", FontSizePt: 7},
		Table: &label.Table{
			HeaderAlign:         "center",
			HeaderVerticalAlign: "bottom",
			DataAlign:           "right",
			DataVerticalAlign:   "top",
		},
	}
	header := tableCellStyle(el, label.TableCell{Text: "H"}, true)
	if header.Align != "center" || header.VerticalAlign != "bottom" || !header.Bold {
		t.Fatalf("header style = %#v", header)
	}
	data := tableCellStyle(el, label.TableCell{Text: "D"}, false)
	if data.Align != "right" || data.VerticalAlign != "top" || data.Bold {
		t.Fatalf("data style = %#v", data)
	}
	override := tableCellStyle(el, label.TableCell{Text: "X", Align: "left", VerticalAlign: "middle", FontFamily: "DejaVu Sans", FontSizePt: 9}, false)
	if override.Align != "left" || override.VerticalAlign != "middle" || override.FontFamily != "DejaVu Sans" || override.FontSizePt != 9 {
		t.Fatalf("cell override style = %#v", override)
	}
	plain := tableCellStyle(label.Element{Style: label.Style{Align: "center"}}, label.TableCell{Text: "P"}, false)
	if plain.Align != "center" || plain.VerticalAlign != "middle" || plain.FontSizePt != 8 {
		t.Fatalf("plain style = %#v", plain)
	}
}

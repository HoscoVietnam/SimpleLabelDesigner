package main

import (
	"encoding/json"
	"os"
	"sort"
	"strings"
	"testing"

	"github.com/withcoresystem/sld/pkg/dataset"
	"github.com/withcoresystem/sld/pkg/label"
	"github.com/withcoresystem/sld/pkg/render"
	"github.com/withcoresystem/sld/pkg/validate"
)

func TestGenericExampleTemplates(t *testing.T) {
	cases := []struct {
		name        string
		template    string
		data        string
		rows        int
		widthMM     float64
		heightMM    float64
		orientation string
	}{
		{
			name:        "fixed-asset",
			template:    "examples/fixed-asset-tag-4x6/fixed-asset-tag-4x6.sld",
			data:        "examples/fixed-asset-tag-4x6/fixed-assets.csv",
			rows:        50,
			widthMM:     152.4,
			heightMM:    101.6,
			orientation: "landscape",
		},
		{
			name:        "shipping",
			template:    "examples/shipping-label-4x6/shipping-label-4x6.sld",
			data:        "examples/shipping-label-4x6/shipping-orders.xlsx",
			rows:        20,
			widthMM:     101.6,
			heightMM:    152.4,
			orientation: "portrait",
		},
		{
			name:        "product",
			template:    "examples/product-label-4x6/product-label-4x6.sld",
			data:        "examples/product-label-4x6/products.json",
			rows:        10,
			widthMM:     101.6,
			heightMM:    152.4,
			orientation: "portrait",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			raw, err := os.ReadFile(tc.template)
			if err != nil {
				t.Fatalf("read template: %v", err)
			}
			var tpl label.Template
			if err := json.Unmarshal(raw, &tpl); err != nil {
				t.Fatalf("parse template: %v", err)
			}
			if tpl.SchemaVersion < 2 {
				t.Fatalf("schemaVersion = %d", tpl.SchemaVersion)
			}
			if tpl.Size.WidthMM != tc.widthMM || tpl.Size.HeightMM != tc.heightMM {
				t.Fatalf("size = %.1f x %.1f", tpl.Size.WidthMM, tpl.Size.HeightMM)
			}
			if tpl.Layout == nil || tpl.Layout.Orientation != tc.orientation {
				t.Fatalf("layout = %#v", tpl.Layout)
			}

			table, err := dataset.LoadFile(tc.data)
			if err != nil {
				t.Fatalf("load data: %v", err)
			}
			if len(table.Rows) != tc.rows {
				t.Fatalf("rows = %d, want %d", len(table.Rows), tc.rows)
			}

			fields := genericTemplateFields(&tpl)
			for _, field := range fields {
				if _, ok := label.LookupField(table.Rows[0], field); !ok {
					t.Fatalf("template field %q missing from %s", field, tc.data)
				}
			}

			for i, row := range table.Rows {
				for _, issue := range validate.Template(&tpl, row, i) {
					t.Errorf("row %d: %s %s: %s", i+1, issue.Severity, issue.Code, issue.Message)
				}
			}

			for _, index := range []int{0, len(table.Rows) - 1} {
				resolved := label.ResolveDataAt(&tpl, table.Rows[index], label.ResolveOptions{Index: index})
				res, err := render.RenderPNG(resolved, render.Options{DPI: tpl.DPI})
				if err != nil {
					t.Fatalf("render row %d: %v", index+1, err)
				}
				if len(res.PNG) == 0 || res.WidthPx == 0 || res.HeightPx == 0 {
					t.Fatalf("empty render row %d", index+1)
				}
			}
		})
	}
}

func genericTemplateFields(tpl *label.Template) []string {
	seen := map[string]bool{}
	add := func(text string) {
		for _, field := range label.PlaceholderNames(text) {
			seen[strings.ToLower(strings.TrimSpace(field))] = true
		}
	}
	for _, el := range tpl.Elements {
		add(el.Text)
		if el.Barcode != nil {
			add(el.Barcode.Data)
		}
		for _, run := range el.Runs {
			add(run.Text)
		}
		if el.Table == nil {
			continue
		}
		for _, row := range el.Table.Rows {
			for _, cell := range row.Cells {
				add(cell.Text)
				for _, run := range cell.Runs {
					add(run.Text)
				}
			}
		}
	}
	fields := make([]string, 0, len(seen))
	for field := range seen {
		fields = append(fields, field)
	}
	sort.Strings(fields)
	return fields
}

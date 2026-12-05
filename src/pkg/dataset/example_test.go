package dataset

import (
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/withcoresystem/sld/pkg/label"
)

func TestCMDBExampleTemplate(t *testing.T) {
	rows, err := QuerySQLite(context.Background(), "../../examples/it-asset-a7/cmdb.sqlite", "SELECT * FROM cmdb_assets ORDER BY asset_tag")
	if err != nil {
		t.Fatalf("QuerySQLite: %v", err)
	}
	if len(rows.Rows) < 4 {
		t.Fatalf("expected 4 CMDB rows, got %d", len(rows.Rows))
	}
	raw, err := os.ReadFile("../../examples/it-asset-a7/it-asset-a7.sld")
	if err != nil {
		t.Fatalf("read example: %v", err)
	}
	var tpl label.Template
	if err := json.Unmarshal(raw, &tpl); err != nil {
		t.Fatalf("parse example: %v", err)
	}
	resolved := label.ResolveData(&tpl, rows.Rows[0])

	find := func(id string) *label.Element {
		return resolved.ElementByID(id)
	}
	if el := find("asset_tag"); el == nil || el.Text != "IT-0001" {
		t.Fatalf("asset_tag = %#v", el)
	}
	if el := find("notes"); el == nil || strings.Contains(el.Text, "{{") || !strings.Contains(el.Text, "Laptop") {
		t.Fatalf("notes = %q", el.Text)
	} else if len(el.Runs) != 2 || !el.Runs[0].Bold {
		t.Fatalf("notes formatting lost: %#v", el.Runs)
	}
	if el := find("specs"); el == nil || el.Table == nil {
		t.Fatalf("specs = %#v", el)
	} else if got := el.Table.Rows[1].Cells[1].Text; got != "Intel Core i7-1355U" {
		t.Fatalf("cpu cell = %q", got)
	}
	if el := find("qr"); el == nil || el.Barcode == nil || el.Barcode.Data != "IT-0001" {
		t.Fatalf("qr = %#v", el)
	}
}

package dataset

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
)

func TestParseCSV(t *testing.T) {
	tbl, err := ParseCSV(strings.NewReader("order,item,qty\nSO-1,SKU-1,12\nSO-2,SKU-2,3\n"))
	if err != nil {
		t.Fatalf("ParseCSV: %v", err)
	}
	if len(tbl.Columns) != 3 || len(tbl.Rows) != 2 {
		t.Fatalf("unexpected table: %#v", tbl)
	}
	if tbl.Rows[0]["item"] != "SKU-1" {
		t.Fatalf("row = %#v", tbl.Rows[0])
	}
}

func TestParseJSON(t *testing.T) {
	tbl, err := ParseJSON(strings.NewReader(`[{"order":"SO-1","qty":12},{"order":"SO-2","qty":3}]`))
	if err != nil {
		t.Fatalf("ParseJSON: %v", err)
	}
	if len(tbl.Rows) != 2 || len(tbl.Columns) != 2 {
		t.Fatalf("unexpected table: %#v", tbl)
	}
	if tbl.Rows[0]["order"] != "SO-1" {
		t.Fatalf("row = %#v", tbl.Rows[0])
	}
}

func TestParseExcel(t *testing.T) {
	path := filepath.Join(t.TempDir(), "orders.xlsx")
	f := excelize.NewFile()
	sheet := f.GetSheetName(0)
	rows := [][]any{
		{"order", "item", "qty"},
		{"SO-1", "SKU-1", 12},
		{"SO-2", "SKU-2", 3},
	}
	for i, row := range rows {
		cell, _ := excelize.CoordinatesToCellName(1, i+1)
		if err := f.SetSheetRow(sheet, cell, &row); err != nil {
			t.Fatalf("SetSheetRow: %v", err)
		}
	}
	if err := f.SaveAs(path); err != nil {
		t.Fatalf("SaveAs: %v", err)
	}
	tbl, err := ParseExcel(path)
	if err != nil {
		t.Fatalf("ParseExcel: %v", err)
	}
	if len(tbl.Rows) != 2 || tbl.Rows[0]["item"] != "SKU-1" {
		t.Fatalf("unexpected table: %#v", tbl)
	}
}

func TestReadOnlyGuard(t *testing.T) {
	if isReadOnlyQuery("DELETE FROM orders") {
		t.Fatal("DELETE must not be accepted")
	}
	if !isReadOnlyQuery("  select top 1 * from orders") {
		t.Fatal("SELECT should be accepted")
	}
}

package dataset

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
)

func TestLoadFileCSVQuotedUnicodeAndBOM(t *testing.T) {
	path := filepath.Join(t.TempDir(), "orders.CSV")
	body := "\ufeffOrderNo,Customer,Address,Qty,Notes\r\n" +
		"SO-1001,Nguyễn Văn A,\"123 Lê Lợi, Quận 1\",12,\"Dòng 1\nDòng 2\"\r\n" +
		"SO-1002,Trần Thị B,45 Nguyễn Huệ,4,\r\n"
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}

	tbl, err := LoadFile(path)
	if err != nil {
		t.Fatalf("LoadFile: %v", err)
	}
	if tbl.Name != "orders" {
		t.Fatalf("name = %q", tbl.Name)
	}
	if got, want := strings.Join(tbl.Columns, "|"), "OrderNo|Customer|Address|Qty|Notes"; got != want {
		t.Fatalf("columns = %q, want %q", got, want)
	}
	if len(tbl.Rows) != 2 {
		t.Fatalf("rows = %d", len(tbl.Rows))
	}
	if tbl.Rows[0]["OrderNo"] != "SO-1001" || tbl.Rows[0]["Customer"] != "Nguyễn Văn A" {
		t.Fatalf("row 0 = %#v", tbl.Rows[0])
	}
	if !strings.Contains(tbl.Rows[0]["Address"].(string), ",") {
		t.Fatalf("quoted comma was split: %#v", tbl.Rows[0]["Address"])
	}
	if !strings.Contains(tbl.Rows[0]["Notes"].(string), "\n") {
		t.Fatalf("quoted newline was lost: %#v", tbl.Rows[0]["Notes"])
	}
	if tbl.Rows[1]["Notes"] != "" {
		t.Fatalf("empty trailing field = %#v", tbl.Rows[1]["Notes"])
	}
}

func TestLoadFileJSONEnvelopeAndTypes(t *testing.T) {
	path := filepath.Join(t.TempDir(), "orders.json")
	body := `{
	  "meta": {"page": 1},
	  "data": [
	    {"OrderNo":"SO-2001","Customer":"Nguyễn Văn A","Qty":12,"Active":true,"Notes":null},
	    {"OrderNo":"SO-2002","Customer":"Trần Thị B","Qty":4,"Active":false,"Notes":"urgent"}
	  ]
	}`
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}

	tbl, err := LoadFile(path)
	if err != nil {
		t.Fatalf("LoadFile: %v", err)
	}
	if len(tbl.Rows) != 2 {
		t.Fatalf("rows = %d", len(tbl.Rows))
	}
	if got, want := strings.Join(tbl.Columns, "|"), "Active|Customer|Notes|OrderNo|Qty"; got != want {
		t.Fatalf("columns = %q, want %q", got, want)
	}
	if tbl.Rows[0]["OrderNo"] != "SO-2001" || tbl.Rows[0]["Customer"] != "Nguyễn Văn A" {
		t.Fatalf("row 0 = %#v", tbl.Rows[0])
	}
	if _, ok := tbl.Rows[0]["Qty"].(float64); !ok {
		t.Fatalf("Qty type = %T", tbl.Rows[0]["Qty"])
	}
	if tbl.Rows[0]["Active"] != true || tbl.Rows[1]["Active"] != false {
		t.Fatalf("boolean values = %#v / %#v", tbl.Rows[0]["Active"], tbl.Rows[1]["Active"])
	}
	if tbl.Rows[0]["Notes"] != nil {
		t.Fatalf("null value = %#v", tbl.Rows[0]["Notes"])
	}
}

func TestParseJSONMultipleArrays(t *testing.T) {
	preferred := `{"orders":[{"kind":"order"}],"data":[{"kind":"data"}]}`
	tbl, err := ParseJSON(strings.NewReader(preferred))
	if err != nil {
		t.Fatalf("preferred ParseJSON: %v", err)
	}
	if len(tbl.Rows) != 1 || tbl.Rows[0]["kind"] != "data" {
		t.Fatalf("preferred rows = %#v", tbl.Rows)
	}

	ambiguous := `{"customers":[{"kind":"customer"}],"orders":[{"kind":"order"}]}`
	if _, err := ParseJSON(strings.NewReader(ambiguous)); err == nil || !strings.Contains(err.Error(), "multiple object arrays") {
		t.Fatalf("ambiguous error = %v", err)
	}
}

func TestLoadFileJSONNestedObjectIsNotFlattened(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested.json")
	body := `[{"OrderNo":"SO-4001","Customer":{"Name":"Alpha"}}]`
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	tbl, err := LoadFile(path)
	if err != nil {
		t.Fatalf("LoadFile: %v", err)
	}
	if _, ok := tbl.Rows[0]["Customer"].(map[string]any); !ok {
		t.Fatalf("nested object = %T, want map[string]any", tbl.Rows[0]["Customer"])
	}
}

func TestLoadFileExcelFirstSheet(t *testing.T) {
	path := filepath.Join(t.TempDir(), "orders.xlsx")
	f := excelize.NewFile()
	sheet := f.GetSheetName(0)
	f.SetCellValue(sheet, "A1", "OrderNo")
	f.SetCellValue(sheet, "B1", "Customer")
	f.SetCellValue(sheet, "C1", "Address")
	f.SetCellValue(sheet, "D1", "Qty")
	f.SetCellValue(sheet, "E1", "Notes")
	rows := [][]any{
		{"SO-3001", "Nguyễn Văn A", "123 Lê Lợi, Quận 1", 12, ""},
		{"SO-3002", "Trần Thị B", "45 Nguyễn Huệ", 4, "urgent"},
	}
	for i, row := range rows {
		cell, _ := excelize.CoordinatesToCellName(1, i+2)
		if err := f.SetSheetRow(sheet, cell, &row); err != nil {
			t.Fatalf("SetSheetRow: %v", err)
		}
	}
	if _, err := f.NewSheet("Ignored"); err != nil {
		t.Fatalf("NewSheet: %v", err)
	}
	f.SetCellValue("Ignored", "A1", "BOGUS")
	f.SetCellValue("Ignored", "A2", "must-not-load")
	if err := f.SaveAs(path); err != nil {
		t.Fatalf("SaveAs: %v", err)
	}

	tbl, err := LoadFile(path)
	if err != nil {
		t.Fatalf("LoadFile: %v", err)
	}
	if tbl.Name != "orders" {
		t.Fatalf("name = %q", tbl.Name)
	}
	if len(tbl.Rows) != 2 {
		t.Fatalf("rows = %d", len(tbl.Rows))
	}
	if got, want := strings.Join(tbl.Columns, "|"), "OrderNo|Customer|Address|Qty|Notes"; got != want {
		t.Fatalf("columns = %q, want %q", got, want)
	}
	if tbl.Rows[0]["OrderNo"] != "SO-3001" || tbl.Rows[0]["Customer"] != "Nguyễn Văn A" {
		t.Fatalf("row 0 = %#v", tbl.Rows[0])
	}
	if tbl.Rows[0]["Qty"] != "12" {
		t.Fatalf("Qty = %#v", tbl.Rows[0]["Qty"])
	}
	if tbl.Rows[0]["Notes"] != "" || tbl.Rows[1]["Notes"] != "urgent" {
		t.Fatalf("notes = %#v / %#v", tbl.Rows[0]["Notes"], tbl.Rows[1]["Notes"])
	}

	xlsm := filepath.Join(t.TempDir(), "orders.xlsm")
	if err := f.SaveAs(xlsm); err != nil {
		t.Fatalf("SaveAs xlsm: %v", err)
	}
	tbl, err = LoadFile(xlsm)
	if err != nil {
		t.Fatalf("LoadFile xlsm: %v", err)
	}
	if len(tbl.Rows) != 2 || tbl.Rows[0]["OrderNo"] != "SO-3001" {
		t.Fatalf("xlsm table = %#v", tbl)
	}
}

func TestLoadFileRejectsUnsupportedAndEmpty(t *testing.T) {
	dir := t.TempDir()
	legacy := filepath.Join(dir, "legacy.xls")
	if err := os.WriteFile(legacy, []byte("not a workbook"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadFile(legacy); err == nil || !strings.Contains(err.Error(), "unsupported file type .xls") {
		t.Fatalf("legacy xls error = %v", err)
	}

	empty := filepath.Join(dir, "empty.csv")
	if err := os.WriteFile(empty, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadFile(empty); err == nil || !strings.Contains(err.Error(), "empty") {
		t.Fatalf("empty csv error = %v", err)
	}
}

package main

import (
	"bytes"
	"io"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/withcoresystem/sld/internal/store"
	"github.com/withcoresystem/sld/pkg/formatdata"
	"github.com/withcoresystem/sld/pkg/label"
	"github.com/xuri/excelize/v2"
)

type dataFormatCase struct {
	name     string
	filename string
	write    func(t *testing.T, path string)
	want     [][]string
}

func TestFileConnectorDataFormats(t *testing.T) {
	tpl := dataFlowTemplate()
	cases := []dataFormatCase{
		{
			name:     "csv",
			filename: "orders.csv",
			write: func(t *testing.T, path string) {
				body := "Customer,OrderNo,Qty,Barcode\nAlpha,SO-1001,12,BC-1001\nBeta,SO-1002,4,BC-1002\n"
				if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
					t.Fatal(err)
				}
			},
			want: [][]string{
				{"Alpha", "SO-1001", "12", "BC-1001"},
				{"Beta", "SO-1002", "4", "BC-1002"},
			},
		},
		{
			name:     "tsv",
			filename: "orders.tsv",
			write: func(t *testing.T, path string) {
				body := "Customer\tOrderNo\tQty\tBarcode\nAlpha\tSO-1001\t12\tBC-1001\nBeta\tSO-1002\t4\tBC-1002\n"
				if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
					t.Fatal(err)
				}
			},
			want: [][]string{
				{"Alpha", "SO-1001", "12", "BC-1001"},
				{"Beta", "SO-1002", "4", "BC-1002"},
			},
		},
		{
			name:     "json-envelope",
			filename: "orders.json",
			write: func(t *testing.T, path string) {
				body := `{"meta":{"page":1},"data":[
				  {"Customer":"Alpha","OrderNo":"SO-1001","Qty":12,"Barcode":"BC-1001"},
				  {"Customer":"Beta","OrderNo":"SO-1002","Qty":4,"Barcode":"BC-1002"}
				]}`
				if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
					t.Fatal(err)
				}
			},
			want: [][]string{
				{"Alpha", "SO-1001", "12", "BC-1001"},
				{"Beta", "SO-1002", "4", "BC-1002"},
			},
		},
		{
			name:     "excel-xlsx",
			filename: "orders.xlsx",
			write: func(t *testing.T, path string) {
				f := excelize.NewFile()
				sheet := f.GetSheetName(0)
				headers := []any{"Customer", "OrderNo", "Qty", "Barcode"}
				if err := f.SetSheetRow(sheet, "A1", &headers); err != nil {
					t.Fatal(err)
				}
				rows := [][]any{
					{"Alpha", "SO-1001", 12, "BC-1001"},
					{"Beta", "SO-1002", 4, "BC-1002"},
				}
				for i, row := range rows {
					cell, _ := excelize.CoordinatesToCellName(1, i+2)
					if err := f.SetSheetRow(sheet, cell, &row); err != nil {
						t.Fatal(err)
					}
				}
				if _, err := f.NewSheet("Ignored"); err != nil {
					t.Fatal(err)
				}
				f.SetCellValue("Ignored", "A1", "BOGUS")
				if err := f.SaveAs(path); err != nil {
					t.Fatal(err)
				}
			},
			want: [][]string{
				{"Alpha", "SO-1001", "12", "BC-1001"},
				{"Beta", "SO-1002", "4", "BC-1002"},
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			addr, jobs := startJobSink(t, len(tc.want))
			a, db := newDataFlowApp(t, tpl)
			defer db.Close()

			drop := t.TempDir()
			path := filepath.Join(drop, tc.filename)
			tc.write(t, path)

			c := store.Connector{
				ID: "conn_formats", Name: tc.name, Kind: "file", Enabled: true,
				Template: tpl.Name, PrinterID: "zebra-zpl-203", Address: addr,
				IntervalSeconds: 5, Path: drop,
			}
			status, err := a.runFileConnector(&c)
			if err != nil {
				t.Fatalf("runFileConnector: %v", err)
			}
			if status != "files=1 records=2" {
				t.Fatalf("status = %q", status)
			}

			payloads := collectJobs(t, jobs, len(tc.want))
			for i, payload := range payloads {
				for _, value := range tc.want[i] {
					if !bytes.Contains(payload, []byte(value)) {
						t.Fatalf("job %d missing %q; payload prefix: %q", i+1, value, payload[:min(len(payload), 500)])
					}
				}
			}

			if _, err := os.Stat(path); !os.IsNotExist(err) {
				t.Fatalf("source %s should have moved", tc.filename)
			}
			if _, err := os.Stat(filepath.Join(drop, "processed", tc.filename)); err != nil {
				t.Fatalf("processed file missing: %v", err)
			}
			totalBytes := 0
			for _, payload := range payloads {
				totalBytes += len(payload)
			}
			t.Logf("%s: status=%q jobs=%d bytes=%d", tc.name, status, len(payloads), totalBytes)

			status, err = a.runFileConnector(&c)
			if err != nil {
				t.Fatalf("second run: %v", err)
			}
			if status != "no new files" {
				t.Fatalf("second status = %q", status)
			}
		})
	}
}

func TestFileConnectorRejectsBadOrAmbiguousJSONAndIgnoresXLS(t *testing.T) {
	tpl := dataFlowTemplate()
	a, db := newDataFlowApp(t, tpl)
	defer db.Close()

	drop := t.TempDir()
	if err := os.WriteFile(filepath.Join(drop, "bad.json"), []byte("{not-json"), 0o644); err != nil {
		t.Fatal(err)
	}
	ambiguous := `{"customers":[{"kind":"customer"}],"orders":[{"kind":"order"}]}`
	if err := os.WriteFile(filepath.Join(drop, "ambiguous.json"), []byte(ambiguous), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(drop, "legacy.xls"), []byte("old binary excel"), 0o644); err != nil {
		t.Fatal(err)
	}

	c := store.Connector{
		ID: "conn_bad", Name: "bad", Kind: "file", Enabled: true,
		Template: tpl.Name, PrinterID: "zebra-zpl-203", Address: "127.0.0.1:1",
		IntervalSeconds: 5, Path: drop,
	}
	status, err := a.runFileConnector(&c)
	if err != nil {
		t.Fatalf("runFileConnector: %v", err)
	}
	if status != "files=2 records=0" {
		t.Fatalf("status = %q", status)
	}
	for _, name := range []string{"bad.json", "ambiguous.json"} {
		if _, err := os.Stat(filepath.Join(drop, "error", name)); err != nil {
			t.Fatalf("%s not moved to error: %v", name, err)
		}
	}
	if _, err := os.Stat(filepath.Join(drop, "legacy.xls")); err != nil {
		t.Fatalf("legacy xls should be ignored and left in place: %v", err)
	}
}

func dataFlowTemplate() *label.Template {
	return &label.Template{
		SchemaVersion: 1,
		ID:            "tpl_data_flow",
		Name:          "Data flow",
		Version:       1,
		Size:          label.Size{WidthMM: 70, HeightMM: 50},
		DPI:           203,
		Layout:        &label.Layout{Media: "label", Orientation: "portrait", Columns: 1, Rows: 1},
		Elements: []label.Element{
			{
				ID: "customer", Type: label.ElementText, X: 2, Y: 2, W: 66, H: 6, Z: 1,
				Text: "Customer", Binding: &label.Binding{Field: "Customer"},
				Style: label.Style{FontFamily: "Noto Sans", FontSizePt: 10, Color: "#111827"},
			},
			{
				ID: "order", Type: label.ElementText, X: 2, Y: 9, W: 40, H: 6, Z: 1,
				Text: "OrderNo", Binding: &label.Binding{Field: "OrderNo"},
				Style: label.Style{FontFamily: "Noto Sans", FontSizePt: 10, Bold: true, Color: "#111827"},
			},
			{
				ID: "qty", Type: label.ElementText, X: 48, Y: 9, W: 20, H: 6, Z: 1,
				Text: "Qty", Binding: &label.Binding{Field: "Qty"},
				Style: label.Style{FontFamily: "Noto Sans", FontSizePt: 10, Color: "#111827"},
			},
			{
				ID: "barcode", Type: label.ElementBarcode, X: 2, Y: 20, W: 66, H: 18, Z: 2,
				Barcode: &label.Barcode{Symbology: "code128", Data: "BC"},
				Binding: &label.Binding{Field: "Barcode"},
				Style:   label.Style{Color: "#000000"},
			},
		},
	}
}

func newDataFlowApp(t *testing.T, tpl *label.Template) (*App, *store.Store) {
	t.Helper()
	db, err := store.Open(filepath.Join(t.TempDir(), "data-flow.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	if err := db.SaveTemplate(tpl); err != nil {
		db.Close()
		t.Fatalf("save template: %v", err)
	}
	a := NewApp()
	a.template = tpl
	a.store = db
	return a, db
}

func startJobSink(t *testing.T, want int) (string, <-chan []byte) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	jobs := make(chan []byte, want)
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			_ = conn.SetReadDeadline(time.Now().Add(5 * time.Second))
			data, err := io.ReadAll(conn)
			_ = conn.Close()
			if err == nil && len(data) > 0 {
				jobs <- data
			}
		}
	}()
	return ln.Addr().String(), jobs
}

func collectJobs(t *testing.T, jobs <-chan []byte, want int) [][]byte {
	t.Helper()
	out := make([][]byte, 0, want)
	for len(out) < want {
		select {
		case job := <-jobs:
			out = append(out, job)
		case <-time.After(10 * time.Second):
			t.Fatalf("timeout waiting for job %d/%d", len(out)+1, want)
		}
	}
	return out
}

func TestFileConnectorAppliesFormats(t *testing.T) {
	tpl := dataFlowTemplate()
	addr, jobs := startJobSink(t, 1)
	a, db := newDataFlowApp(t, tpl)
	defer db.Close()

	drop := t.TempDir()
	body := "Customer,OrderNo,Qty,Barcode\n  alpha  ,SO-1001,1234,BC-1001\n"
	if err := os.WriteFile(filepath.Join(drop, "orders.csv"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	decimals := 0
	c := store.Connector{
		ID: "conn_formatted", Name: "formatted", Kind: "file", Enabled: true,
		Template: tpl.Name, PrinterID: "zebra-zpl-203", Address: addr,
		IntervalSeconds: 5, Path: drop,
		Formats: map[string]formatdata.FieldFormat{
			"Customer": {Type: "string", Trim: true, Case: "upper"},
			"Qty":      {Type: "number", Decimals: &decimals, Thousands: true},
		},
	}
	status, err := a.runFileConnector(&c)
	if err != nil {
		t.Fatalf("runFileConnector: %v", err)
	}
	if status != "files=1 records=1" {
		t.Fatalf("status = %q", status)
	}
	payloads := collectJobs(t, jobs, 1)
	if !bytes.Contains(payloads[0], []byte("ALPHA")) || !bytes.Contains(payloads[0], []byte("1,234")) {
		t.Fatalf("formatted payload missing values: %q", payloads[0][:min(len(payloads[0]), 500)])
	}
}

package main

import (
	"path/filepath"
	"testing"

	"github.com/withcoresystem/sld/internal/store"
	"github.com/withcoresystem/sld/pkg/label"
)

func TestPrintDuplicateChecks(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "print.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	a := NewApp()
	a.store = st

	tpl := &label.Template{
		SchemaVersion: 1, ID: "tpl_test", Name: "test",
		Size: label.Size{WidthMM: 60, HeightMM: 40}, DPI: 203,
		Elements: []label.Element{{
			ID: "t", Type: label.ElementText, X: 2, Y: 2, W: 56, H: 10,
			Text:  "Hi {{name}}",
			Style: label.Style{FontFamily: "Noto Sans", FontSizePt: 10, Color: "#111827"},
		}},
	}
	row := map[string]any{"name": "An"}
	check, err := a.CheckPrint(tpl, row)
	if err != nil {
		t.Fatal(err)
	}
	if check.Duplicate {
		t.Fatal("unexpected duplicate before first print")
	}
	a.recordPrint(tpl, row, "printer-1", 1, "test", 0)
	check, err = a.CheckPrint(tpl, row)
	if err != nil {
		t.Fatal(err)
	}
	if !check.Duplicate {
		t.Fatal("expected duplicate after record")
	}
	other, _ := a.CheckPrint(tpl, map[string]any{"name": "Binh"})
	if other.Duplicate {
		t.Fatal("different data should not be duplicate")
	}

	rows := []map[string]any{{"name": "An"}, {"name": "An"}, {"name": "Binh"}}
	batch, err := a.CheckPrintBatch(tpl, rows)
	if err != nil {
		t.Fatal(err)
	}
	if batch.DuplicateCount != 1 || len(batch.DuplicateRows) != 1 || batch.DuplicateRows[0] != 1 {
		t.Fatalf("batch = %#v", batch)
	}
	if batch.PrintedCount != 2 || len(batch.PrintedRows) != 2 {
		t.Fatalf("printed rows = %#v", batch)
	}
	history, err := a.GetPrintHistory()
	if err != nil || len(history) != 1 {
		t.Fatalf("history = %#v, err=%v", history, err)
	}
	if err := a.ClearPrintHistory(); err != nil {
		t.Fatal(err)
	}
	history, _ = a.GetPrintHistory()
	if len(history) != 0 {
		t.Fatalf("history after clear = %#v", history)
	}
}

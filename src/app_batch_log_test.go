package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/withcoresystem/sld/pkg/label"
	"github.com/withcoresystem/sld/pkg/print"
)

func TestAppendBatchLog(t *testing.T) {
	app := &App{configDir: t.TempDir()}
	tpl := label.SampleTemplate()
	app.appendBatchLog(tpl, print.Profile{ID: "zebra-zpl-203", Address: "127.0.0.1:9100", Protocol: "zpl"}, 1, 2, &print.BatchResult{Jobs: 2, Bytes: 123}, nil)
	raw, err := os.ReadFile(filepath.Join(app.configDir, "print-batches.log"))
	if err != nil {
		t.Fatal(err)
	}
	var entry batchLogEntry
	if err := json.Unmarshal(raw, &entry); err != nil {
		t.Fatal(err)
	}
	if entry.Template != tpl.Name || entry.Jobs != 2 || entry.Bytes != 123 {
		t.Fatalf("unexpected entry: %#v", entry)
	}
}

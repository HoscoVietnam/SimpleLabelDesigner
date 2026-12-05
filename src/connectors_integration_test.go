package main

import (
	"io"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/withcoresystem/sld/internal/store"
	"github.com/withcoresystem/sld/pkg/label"
)

func TestFileConnectorPrintsAndMoves(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer ln.Close()

	received := make(chan int, 4)
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			_ = conn.SetReadDeadline(time.Now().Add(3 * time.Second))
			data, _ := io.ReadAll(conn)
			conn.Close()
			received <- len(data)
		}
	}()

	a := NewApp()
	a.template = label.SampleTemplate()
	db, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer db.Close()
	a.store = db

	drop := t.TempDir()
	if err := os.WriteFile(filepath.Join(drop, "orders.csv"), []byte("Customer,OrderNo\nNguyen A,1\nTran B,2\n"), 0o644); err != nil {
		t.Fatalf("write csv: %v", err)
	}

	c := store.Connector{
		ID: "conn_file", Name: "drop", Kind: "file", Enabled: true,
		PrinterID: "zebra-zpl-203", Address: ln.Addr().String(), IntervalSeconds: 5, Path: drop,
	}
	status, err := a.runFileConnector(&c)
	if err != nil {
		t.Fatalf("runFileConnector: %v", err)
	}
	if status != "files=1 records=2" {
		t.Fatalf("status = %q", status)
	}
	if _, err := os.Stat(filepath.Join(drop, "orders.csv")); !os.IsNotExist(err) {
		t.Fatalf("source csv should have moved")
	}
	if _, err := os.Stat(filepath.Join(drop, "processed", "orders.csv")); err != nil {
		t.Fatalf("processed csv missing: %v", err)
	}
	for i := 0; i < 2; i++ {
		select {
		case n := <-received:
			if n == 0 {
				t.Fatalf("empty print job")
			}
		case <-time.After(4 * time.Second):
			t.Fatalf("timeout waiting for print job %d", i+1)
		}
	}

	// A second run must not reprint the same file.
	status, err = a.runFileConnector(&c)
	if err != nil {
		t.Fatalf("second run: %v", err)
	}
	if status != "no new files" {
		t.Fatalf("second status = %q", status)
	}
}

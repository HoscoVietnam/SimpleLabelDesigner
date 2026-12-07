package main

import (
	"io"
	"net"
	"path/filepath"
	"testing"
	"time"

	"github.com/withcoresystem/sld/internal/store"
	"github.com/withcoresystem/sld/pkg/label"
	"github.com/withcoresystem/sld/pkg/print"
)

func TestAppPrinterOverrides(t *testing.T) {
	a := NewApp()
	db, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer db.Close()
	a.store = db

	saved, err := a.SavePrinterProfile(print.Profile{
		ID: "zebra-zpl-203", Name: "Packing line", Address: "10.1.2.3:9100",
		DPI: 300, Darkness: 12, Speed: 6, Mode: "raster", WidthMM: 80, HeightMM: 40,
	})
	if err != nil {
		t.Fatalf("SavePrinterProfile: %v", err)
	}
	if saved.Address != "10.1.2.3:9100" || saved.Name != "Packing line" || saved.WidthMM != 80 || saved.DPI != 300 || saved.Mode != "raster" {
		t.Fatalf("saved = %#v", saved)
	}

	var merged *print.Profile
	for _, p := range a.GetPrinterProfiles() {
		if p.ID == "zebra-zpl-203" {
			copy := p
			merged = &copy
		}
	}
	if merged == nil || merged.Address != "10.1.2.3:9100" || merged.Name != "Packing line" || merged.HeightMM != 40 || merged.Darkness != 12 {
		t.Fatalf("merged = %#v", merged)
	}

	def, err := a.ResetPrinterProfile("zebra-zpl-203")
	if err != nil {
		t.Fatalf("ResetPrinterProfile: %v", err)
	}
	if def.Address != "127.0.0.1:9100" || def.DPI != 203 {
		t.Fatalf("reset = %#v", def)
	}

	if err := a.SetDefaultPrinter("xprinter-tspl-203"); err != nil {
		t.Fatalf("SetDefaultPrinter: %v", err)
	}
	if got := a.GetDefaultPrinter(); got != "xprinter-tspl-203" {
		t.Fatalf("default = %q", got)
	}
	if err := a.SetDefaultPrinter("missing"); err == nil {
		t.Fatal("expected unknown printer error")
	}
}

func TestPrintUsesSavedPrinterOverride(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer ln.Close()
	received := make(chan int, 1)
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		_ = conn.SetReadDeadline(time.Now().Add(3 * time.Second))
		data, _ := io.ReadAll(conn)
		conn.Close()
		received <- len(data)
	}()

	a := NewApp()
	a.template = label.SampleTemplate()
	db, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer db.Close()
	a.store = db

	if _, err := a.SavePrinterProfile(print.Profile{
		ID: "zebra-zpl-203", Address: ln.Addr().String(),
		DPI: 203, Darkness: 15, Speed: 4, Mode: "native",
	}); err != nil {
		t.Fatalf("SavePrinterProfile: %v", err)
	}
	res, err := a.PrintTemplate(nil, "zebra-zpl-203", "", 1, nil)
	if err != nil {
		t.Fatalf("PrintTemplate: %v", err)
	}
	if res.Address != ln.Addr().String() {
		t.Fatalf("address = %q, want %q", res.Address, ln.Addr().String())
	}
	select {
	case n := <-received:
		if n == 0 {
			t.Fatal("empty print job")
		}
	case <-time.After(4 * time.Second):
		t.Fatal("timeout waiting for print job")
	}
}

func TestAppCustomPrinterProfile(t *testing.T) {
	a := NewApp()
	db, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer db.Close()
	a.store = db

	saved, err := a.SavePrinterProfile(print.Profile{
		ID: "", Name: "Shelf label TSPL", Protocol: "tspl", Mode: "native",
		Address: "10.0.0.20:9100", DPI: 300, Darkness: 10, Speed: 5,
		WidthMM: 60, HeightMM: 40, GapMM: 2, MediaType: "gap",
	})
	if err != nil {
		t.Fatalf("SavePrinterProfile: %v", err)
	}
	if saved.ID == "" || saved.BuiltIn || saved.Protocol != "tspl" || saved.WidthMM != 60 {
		t.Fatalf("custom saved = %#v", saved)
	}

	profiles := a.GetPrinterProfiles()
	found := false
	for _, p := range profiles {
		if p.ID == saved.ID {
			found = true
			if p.Name != "Shelf label TSPL" || p.HeightMM != 40 {
				t.Fatalf("custom profile = %#v", p)
			}
		}
	}
	if !found {
		t.Fatal("custom profile not listed")
	}

	if err := a.SetDefaultPrinter(saved.ID); err != nil {
		t.Fatalf("SetDefaultPrinter(custom): %v", err)
	}
	if got := a.GetDefaultPrinter(); got != saved.ID {
		t.Fatalf("default = %q, want %q", got, saved.ID)
	}
	if got, ok := a.profileFor(saved.ID); !ok || got.WidthMM != 60 {
		t.Fatalf("profileFor(custom) = %#v, %v", got, ok)
	}

	if err := a.DeletePrinterProfile(saved.ID); err != nil {
		t.Fatalf("DeletePrinterProfile: %v", err)
	}
	if _, ok := a.profileFor(saved.ID); ok {
		t.Fatal("custom profile still resolves after delete")
	}
	if got := a.GetDefaultPrinter(); got != "" {
		t.Fatalf("default after delete = %q", got)
	}
	if err := a.DeletePrinterProfile("zebra-zpl-203"); err == nil {
		t.Fatal("expected built-in delete error")
	}
}

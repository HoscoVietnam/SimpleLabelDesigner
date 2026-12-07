package main

import (
	"path/filepath"
	"testing"

	"github.com/withcoresystem/sld/internal/store"
)

func TestAllPrinterProfilesCustom(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "sld.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if err := st.SavePrinterSettings(store.PrinterSettings{
		ProfileID: "prn_x", Name: "Custom TSPL", Protocol: "tspl", Mode: "native",
		Address: "10.0.0.1:9100", DPI: 300, WidthMM: 60, HeightMM: 40,
		Darkness: 10, Speed: 5, MediaType: "gap",
	}); err != nil {
		t.Fatal(err)
	}
	profiles := allPrinterProfiles(st)
	p, ok := findPrinterProfile(profiles, "prn_x")
	if !ok {
		t.Fatal("custom profile not listed")
	}
	if p.Protocol != "tspl" || p.WidthMM != 60 || p.HeightMM != 40 || p.Name != "Custom TSPL" {
		t.Fatalf("custom profile = %#v", p)
	}
}

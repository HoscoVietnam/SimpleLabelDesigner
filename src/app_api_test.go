package main

import (
	"path/filepath"
	"testing"

	"github.com/withcoresystem/sld/internal/store"
)

func TestIntegrationAPIDefaultOffAndToggle(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("SLD_API_ADDR", "127.0.0.1:0")
	a := NewApp()
	st, err := store.Open(filepath.Join(t.TempDir(), "workspace.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	a.store = st

	info := a.GetAPIInfo()
	if info.Enabled || info.Running {
		t.Fatalf("API should default off: %#v", info)
	}
	if err := a.SetAPIEnabled(true); err != nil {
		t.Fatal(err)
	}
	info = a.GetAPIInfo()
	if !info.Enabled || !info.Running || info.URL == "" {
		t.Fatalf("API should be running: %#v", info)
	}
	if err := a.SetAPIEnabled(false); err != nil {
		t.Fatal(err)
	}
	info = a.GetAPIInfo()
	if info.Enabled || info.Running {
		t.Fatalf("API should be stopped: %#v", info)
	}
	if value, err := st.GetSetting("integration_api_enabled"); err != nil || value != "0" {
		t.Fatalf("persisted setting = %q, err=%v", value, err)
	}
}

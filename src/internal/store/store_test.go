package store

import (
	"path/filepath"
	"testing"

	"github.com/withcoresystem/sld/pkg/formatdata"
	"github.com/withcoresystem/sld/pkg/label"
)

func TestSaveLoadTemplate(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.db")
	s, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer s.Close()

	missing, err := s.LoadTemplate("nope")
	if err != nil {
		t.Fatalf("Load missing: %v", err)
	}
	if missing != nil {
		t.Fatal("expected nil for missing template")
	}

	tpl := label.SampleTemplate()
	if err := s.SaveTemplate(tpl); err != nil {
		t.Fatalf("Save: %v", err)
	}
	got, err := s.LoadTemplate(tpl.ID)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got == nil || got.Name != tpl.Name || len(got.Elements) != len(tpl.Elements) {
		t.Fatalf("unexpected template: %#v", got)
	}

	tpl.Version = 9
	tpl.Name = "Updated"
	if err := s.SaveTemplate(tpl); err != nil {
		t.Fatalf("Save update: %v", err)
	}
	got, err = s.LoadTemplate(tpl.ID)
	if err != nil {
		t.Fatalf("Load update: %v", err)
	}
	if got.Version != 9 || got.Name != "Updated" {
		t.Fatalf("update not persisted: %#v", got)
	}

	if err := s.DeleteTemplate(tpl.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	got, err = s.LoadTemplate(tpl.ID)
	if err != nil || got != nil {
		t.Fatalf("expected deleted template, got %#v err=%v", got, err)
	}
}

func TestDataSources(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer s.Close()

	d := DataSource{
		ID: "ds_local", Name: "Local SLD", Kind: "sqlserver",
		Server: "127.0.0.1:1433", Database: "SLD_Demo",
		Username: "sld_reader", Query: "SELECT TOP 10 * FROM dbo.Orders",
		PasswordEnc: "v1:encrypted",
	}
	if err := s.SaveDataSource(d); err != nil {
		t.Fatalf("Save: %v", err)
	}
	list, err := s.ListDataSources()
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(list) != 1 || list[0].Name != d.Name || list[0].Server != d.Server {
		t.Fatalf("list = %#v", list)
	}
	if !list[0].HasPassword {
		t.Fatal("expected hasPassword=true")
	}
	one, err := s.GetDataSource(d.ID)
	if err != nil || one.PasswordEnc != d.PasswordEnc {
		t.Fatalf("GetDataSource = %#v err=%v", one, err)
	}
	if err := s.DeleteDataSource(d.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	list, _ = s.ListDataSources()
	if len(list) != 0 {
		t.Fatalf("expected empty list, got %#v", list)
	}
}

func TestConnectors(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer s.Close()

	c := Connector{
		ID: "conn_1", Name: "Drop folder", Kind: "file", Enabled: true,
		Template: "demo", PrinterID: "zebra-zpl-203", IntervalSeconds: 15,
		Path: "/tmp/drop",
		Formats: map[string]formatdata.FieldFormat{
			"Customer": {Type: "string", Trim: true, Case: "upper"},
			"Qty":      {Type: "number", Thousands: true},
		},
	}
	if err := s.SaveConnector(c); err != nil {
		t.Fatalf("Save: %v", err)
	}
	list, err := s.ListConnectors()
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(list) != 1 || list[0].Name != c.Name || !list[0].Enabled || list[0].Kind != "file" {
		t.Fatalf("list = %#v", list)
	}
	if len(list[0].Formats) != 2 || list[0].Formats["Customer"].Case != "upper" || !list[0].Formats["Qty"].Thousands {
		t.Fatalf("formats = %#v", list[0].Formats)
	}

	if err := s.UpdateConnectorState(c.ID, "2026-01-01T00:00:00Z", "rows=3", `{"h":true}`, ""); err != nil {
		t.Fatalf("UpdateState: %v", err)
	}
	one, err := s.GetConnector(c.ID)
	if err != nil || one.LastStatus != "rows=3" || one.Seen != `{"h":true}` {
		t.Fatalf("Get = %#v err=%v", one, err)
	}

	if err := s.DeleteConnector(c.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	list, _ = s.ListConnectors()
	if len(list) != 0 {
		t.Fatalf("expected empty list, got %#v", list)
	}
}

func TestPrinterAndAppSettings(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer s.Close()

	in := PrinterSettings{
		ProfileID: "zebra-zpl-203", Name: "Warehouse", Address: "10.0.0.5:9100",
		DPI: 300, Darkness: 12, Speed: 6, Mode: "raster", WidthMM: 80, HeightMM: 40,
	}
	if err := s.SavePrinterSettings(in); err != nil {
		t.Fatalf("SavePrinterSettings: %v", err)
	}
	list, err := s.ListPrinterSettings()
	if err != nil {
		t.Fatalf("ListPrinterSettings: %v", err)
	}
	got := list["zebra-zpl-203"]
	if got.Address != in.Address || got.Name != "Warehouse" || got.DPI != 300 || got.Mode != "raster" || got.WidthMM != 80 || got.HeightMM != 40 {
		t.Fatalf("settings = %#v", got)
	}
	if err := s.DeletePrinterSettings("zebra-zpl-203"); err != nil {
		t.Fatalf("DeletePrinterSettings: %v", err)
	}
	list, _ = s.ListPrinterSettings()
	if len(list) != 0 {
		t.Fatalf("expected empty printer settings, got %#v", list)
	}

	if value, _ := s.GetSetting("default_printer"); value != "" {
		t.Fatalf("unexpected setting = %q", value)
	}
	if err := s.SetSetting("default_printer", "zebra-zpl-203"); err != nil {
		t.Fatalf("SetSetting: %v", err)
	}
	if err := s.SetSetting("default_printer", "xprinter-tspl-203"); err != nil {
		t.Fatalf("SetSetting update: %v", err)
	}
	if value, _ := s.GetSetting("default_printer"); value != "xprinter-tspl-203" {
		t.Fatalf("setting = %q", value)
	}
}

func TestDataSourceEncryptRoundTrip(t *testing.T) {
	st, err := Open(filepath.Join(t.TempDir(), "ds.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	ds := DataSource{
		ID: "ds_encrypt", Name: "Encrypted", Kind: "sqlserver",
		Server: "127.0.0.1:1433", Database: "SLD_Demo", Username: "sld_reader",
		Query: "SELECT 1", Encrypt: true,
	}
	if err := st.SaveDataSource(ds); err != nil {
		t.Fatal(err)
	}
	got, err := st.GetDataSource(ds.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !got.Encrypt {
		t.Fatal("encrypt flag was not persisted")
	}
}

func TestPrintJobIdempotency(t *testing.T) {
	st, err := Open(filepath.Join(t.TempDir(), "jobs.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	job, duplicate, err := st.BeginPrintJob("key-1", "erp", "shipping", "zebra-zpl-203")
	if err != nil {
		t.Fatal(err)
	}
	if duplicate || job.ID == "" {
		t.Fatalf("unexpected first job: %#v duplicate=%v", job, duplicate)
	}
	if err := st.FinishPrintJob(job.ID, "sent", 1234, ""); err != nil {
		t.Fatal(err)
	}
	again, duplicate, err := st.BeginPrintJob("key-1", "erp", "shipping", "zebra-zpl-203")
	if err != nil {
		t.Fatal(err)
	}
	if !duplicate || again.ID != job.ID || again.Status != "sent" || again.Bytes != 1234 {
		t.Fatalf("unexpected duplicate: %#v duplicate=%v", again, duplicate)
	}

	job2, duplicate, err := st.BeginPrintJob("", "cli", "shipping", "zebra-zpl-203")
	if err != nil {
		t.Fatal(err)
	}
	if duplicate || job2.ID == "" {
		t.Fatalf("unexpected keyless job: %#v duplicate=%v", job2, duplicate)
	}
}

func TestCodeSequence(t *testing.T) {
	st, err := Open(filepath.Join(t.TempDir(), "seq.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if got, err := st.NextSequence("lot:L1", 100, 1); err != nil || got != 100 {
		t.Fatalf("first = %d, %v", got, err)
	}
	if got, err := st.PeekSequence("lot:L1", 100, 1, 0); err != nil || got != 101 {
		t.Fatalf("peek = %d, %v", got, err)
	}
	if got, err := st.NextSequence("lot:L1", 100, 1); err != nil || got != 101 {
		t.Fatalf("second = %d, %v", got, err)
	}
}

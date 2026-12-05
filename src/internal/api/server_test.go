package api

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/withcoresystem/sld/pkg/label"
	"github.com/withcoresystem/sld/pkg/print"
)

type fakeService struct {
	printed int
}

func (f *fakeService) CurrentTemplate() *label.Template { return label.SampleTemplate() }
func (f *fakeService) FindTemplate(string) (*label.Template, error) {
	return label.SampleTemplate(), nil
}
func (f *fakeService) PrintTemplate(_ *label.Template, printerID, address string, copies int, _ map[string]any) (*print.Result, error) {
	f.printed++
	return &print.Result{PrinterID: printerID, Protocol: "zpl", Address: address, Bytes: 123, Copies: copies}, nil
}
func (f *fakeService) PrintBatch(_ *label.Template, _ string, _ string, _ int, rows []map[string]any) (*print.BatchResult, error) {
	f.printed += len(rows)
	return &print.BatchResult{Jobs: len(rows), Bytes: len(rows) * 123}, nil
}
func (f *fakeService) PrinterProfiles() []print.Profile { return print.DefaultProfiles() }

func TestServerAuthAndPrint(t *testing.T) {
	svc := &fakeService{}
	s := New(svc, "127.0.0.1:0", "secret-token")
	if err := s.Start(); err != nil {
		t.Fatalf("Start: %v", err)
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = s.Stop(ctx)
	}()

	body := []byte(`{"printer":"zebra-zpl-203","data":{"customer":"A"}}`)
	req, _ := http.NewRequest(http.MethodPost, s.URL()+"/api/v1/print", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("unauthorized request: %v", err)
	}
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", resp.StatusCode)
	}
	resp.Body.Close()

	req, _ = http.NewRequest(http.MethodPost, s.URL()+"/api/v1/print", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer secret-token")
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("print request: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		data, _ := io.ReadAll(resp.Body)
		t.Fatalf("status = %d body=%s", resp.StatusCode, data)
	}
	var out map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if out["jobs"] != float64(1) || svc.printed != 1 {
		t.Fatalf("out=%#v printed=%d", out, svc.printed)
	}
}

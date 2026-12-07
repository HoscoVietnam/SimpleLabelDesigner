package api

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/withcoresystem/sld/pkg/label"
	"github.com/withcoresystem/sld/pkg/print"
)

// Service is the print/data surface exposed by the desktop app.
type Service interface {
	CurrentTemplate() *label.Template
	FindTemplate(idOrName string) (*label.Template, error)
	PrintTemplate(t *label.Template, printerID, address string, copies int, data map[string]any) (*print.Result, error)
	PrintBatch(t *label.Template, printerID, address string, copies int, rows []map[string]any) (*print.BatchResult, error)
	PrinterProfiles() []print.Profile
}

// Server is a small localhost HTTP API for integration/testing.
type idempotentService interface {
	PrintTemplateWithKey(t *label.Template, printerID, address string, copies int, data map[string]any, key string) (*print.Result, error)
	PrintBatchWithKey(t *label.Template, printerID, address string, copies int, rows []map[string]any, key string) (*print.BatchResult, error)
}

type Server struct {
	svc   Service
	token string
	addr  string

	mu   sync.Mutex
	url  string
	srv  *http.Server
	ln   net.Listener
	stop chan struct{}
}

// New creates an API server bound to addr.
func New(svc Service, addr, token string) *Server {
	return &Server{svc: svc, addr: addr, token: token, stop: make(chan struct{})}
}

// Start begins listening and serving.
func (s *Server) Start() error {
	ln, err := net.Listen("tcp", s.addr)
	if err != nil {
		return err
	}
	s.ln = ln
	s.url = "http://" + ln.Addr().String()
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", s.health)
	mux.HandleFunc("/api/v1/print", s.auth(s.print))
	mux.HandleFunc("/api/v1/printers", s.auth(s.printers))
	s.srv = &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		// Large batches can legitimately take minutes; the response must stay
		// open until every label has been sent and recorded.
		WriteTimeout: 30 * time.Minute,
		IdleTimeout:  60 * time.Second,
	}
	go func() {
		_ = s.srv.Serve(ln)
	}()
	return nil
}

// Stop shuts the server down.
func (s *Server) Stop(ctx context.Context) error {
	if s.srv == nil {
		return nil
	}
	return s.srv.Shutdown(ctx)
}

// URL returns the base URL when running.
func (s *Server) URL() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.url
}

func (s *Server) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok", "service": "sld"})
}

func (s *Server) auth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		header := strings.TrimSpace(r.Header.Get("Authorization"))
		token := strings.TrimPrefix(header, "Bearer ")
		if token == "" || subtle.ConstantTimeCompare([]byte(token), []byte(s.token)) != 1 {
			writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "valid bearer token required")
			return
		}
		next(w, r)
	}
}

type printRequest struct {
	Template       string           `json:"template"`
	Printer        string           `json:"printer"`
	Address        string           `json:"address"`
	Copies         int              `json:"copies"`
	Data           map[string]any   `json:"data"`
	Rows           []map[string]any `json:"rows"`
	IdempotencyKey string           `json:"idempotencyKey"`
}

func (s *Server) print(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "METHOD", "POST required")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4<<20)
	var req printRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", err.Error())
		return
	}
	if req.Copies < 1 {
		req.Copies = 1
	}
	if req.Copies > 99 {
		writeError(w, http.StatusBadRequest, "INVALID_COPIES", "copies must be 1..99")
		return
	}
	if req.Printer == "" {
		req.Printer = "zebra-zpl-203"
	}
	found := false
	for _, profile := range s.svc.PrinterProfiles() {
		if profile.ID == req.Printer {
			found = true
			break
		}
	}
	if !found {
		writeError(w, http.StatusBadRequest, "PRINTER_NOT_FOUND", "unknown printer "+req.Printer)
		return
	}

	tpl, err := s.template(req.Template)
	if err != nil {
		writeError(w, http.StatusNotFound, "TEMPLATE_NOT_FOUND", err.Error())
		return
	}

	key := strings.TrimSpace(req.IdempotencyKey)
	if len(req.Rows) > 0 {
		var res *print.BatchResult
		if svc, ok := s.svc.(idempotentService); ok && key != "" {
			res, err = svc.PrintBatchWithKey(tpl, req.Printer, req.Address, req.Copies, req.Rows, key)
		} else {
			res, err = s.svc.PrintBatch(tpl, req.Printer, req.Address, req.Copies, req.Rows)
		}
		if err != nil {
			writeError(w, http.StatusBadGateway, "PRINT_FAILED", err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"ok": true, "jobs": res.Jobs, "bytes": res.Bytes, "errors": res.Errors,
			"job_id": res.JobID, "duplicate": res.Duplicate,
		})
		return
	}

	var res *print.Result
	if svc, ok := s.svc.(idempotentService); ok && key != "" {
		res, err = svc.PrintTemplateWithKey(tpl, req.Printer, req.Address, req.Copies, req.Data, key)
	} else {
		res, err = s.svc.PrintTemplate(tpl, req.Printer, req.Address, req.Copies, req.Data)
	}
	if err != nil {
		writeError(w, http.StatusBadGateway, "PRINT_FAILED", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok": true, "jobs": 1, "bytes": res.Bytes,
		"protocol": res.Protocol, "address": res.Address, "copies": res.Copies,
		"job_id": res.JobID, "duplicate": res.Duplicate,
	})
}

func (s *Server) template(idOrName string) (*label.Template, error) {
	if idOrName == "" {
		return s.svc.CurrentTemplate(), nil
	}
	return s.svc.FindTemplate(idOrName)
}

func (s *Server) printers(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "METHOD", "GET required")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"printers": s.svc.PrinterProfiles()})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]any{
		"error": map[string]any{"code": code, "message": message},
	})
}

// IsRunning is a helper for tests.
func (s *Server) IsRunning() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.srv != nil
}

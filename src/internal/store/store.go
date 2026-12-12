package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/withcoresystem/sld/pkg/formatdata"
	"github.com/withcoresystem/sld/pkg/label"
	_ "modernc.org/sqlite"
)

// Store is the local SQLite workspace store.
type Store struct {
	db *sql.DB
}

// DefaultPath returns the per-user database path.
func DefaultPath() (string, error) {
	if dir := strings.TrimSpace(os.Getenv("SLD_DATA_DIR")); dir != "" {
		return filepath.Join(dir, "sld.db"), nil
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "SLD", "sld.db"), nil
}

// Open opens (and migrates) the workspace database.
func Open(path string) (*Store, error) {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("create data dir: %w", err)
	}
	if !strings.HasPrefix(path, ":memory:") {
		_ = os.Chmod(dir, 0o700)
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	for _, pragma := range []string{
		"PRAGMA journal_mode=WAL;",
		"PRAGMA synchronous=FULL;",
		"PRAGMA busy_timeout=5000;",
		"PRAGMA foreign_keys=ON;",
	} {
		if _, err := db.Exec(pragma); err != nil {
			db.Close()
			return nil, fmt.Errorf("%s: %w", pragma, err)
		}
	}
	if _, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS templates (
			id          TEXT PRIMARY KEY,
			name        TEXT NOT NULL,
			version     INTEGER NOT NULL,
			payload     TEXT NOT NULL,
			updated_at  TEXT NOT NULL
		);
		CREATE TABLE IF NOT EXISTS data_sources (
			id            TEXT PRIMARY KEY,
			name          TEXT NOT NULL,
			kind          TEXT NOT NULL,
			server        TEXT NOT NULL DEFAULT '',
			database_name TEXT NOT NULL DEFAULT '',
			username      TEXT NOT NULL DEFAULT '',
			query         TEXT NOT NULL DEFAULT '',
			password_enc  TEXT NOT NULL DEFAULT '',
			encrypt       INTEGER NOT NULL DEFAULT 0,
			updated_at    TEXT NOT NULL
		);
		CREATE TABLE IF NOT EXISTS connectors (
			id               TEXT PRIMARY KEY,
			name             TEXT NOT NULL,
			kind             TEXT NOT NULL,
			enabled          INTEGER NOT NULL DEFAULT 0,
			template_name    TEXT NOT NULL DEFAULT '',
			printer_id       TEXT NOT NULL DEFAULT '',
			address          TEXT NOT NULL DEFAULT '',
			interval_seconds INTEGER NOT NULL DEFAULT 30,
			path             TEXT NOT NULL DEFAULT '',
			source_id        TEXT NOT NULL DEFAULT '',
			query            TEXT NOT NULL DEFAULT '',
			last_run         TEXT NOT NULL DEFAULT '',
			last_status      TEXT NOT NULL DEFAULT '',
			seen             TEXT NOT NULL DEFAULT '',
			watermark_column TEXT NOT NULL DEFAULT '',
			watermark        TEXT NOT NULL DEFAULT '',
			formats_json     TEXT NOT NULL DEFAULT '{}',
			updated_at       TEXT NOT NULL
		);
		CREATE TABLE IF NOT EXISTS printer_settings (
			profile_id  TEXT PRIMARY KEY,
			name        TEXT NOT NULL DEFAULT '',
			address     TEXT NOT NULL DEFAULT '',
			dpi         INTEGER NOT NULL DEFAULT 0,
			darkness    INTEGER NOT NULL DEFAULT 0,
			speed       INTEGER NOT NULL DEFAULT 0,
			mode        TEXT NOT NULL DEFAULT '',
			protocol    TEXT NOT NULL DEFAULT '',
			width_mm    REAL NOT NULL DEFAULT 0,
			height_mm   REAL NOT NULL DEFAULT 0,
			offset_x_mm REAL NOT NULL DEFAULT 0,
			offset_y_mm REAL NOT NULL DEFAULT 0,
			gap_mm      REAL NOT NULL DEFAULT 0,
			media_type  TEXT NOT NULL DEFAULT 'gap',
			updated_at  TEXT NOT NULL
		);
		CREATE TABLE IF NOT EXISTS app_settings (
			key        TEXT PRIMARY KEY,
			value      TEXT NOT NULL,
			updated_at TEXT NOT NULL
		);
		CREATE TABLE IF NOT EXISTS print_history (
			id            INTEGER PRIMARY KEY AUTOINCREMENT,
			template_id   TEXT NOT NULL DEFAULT '',
			template_name TEXT NOT NULL DEFAULT '',
			fingerprint   TEXT NOT NULL,
			printer_id    TEXT NOT NULL DEFAULT '',
			printed_at    TEXT NOT NULL,
			copies        INTEGER NOT NULL DEFAULT 1,
			source        TEXT NOT NULL DEFAULT ''
		);
		CREATE INDEX IF NOT EXISTS idx_print_history_fingerprint ON print_history(fingerprint);
		CREATE TABLE IF NOT EXISTS print_jobs (
			id              TEXT PRIMARY KEY,
			idempotency_key TEXT NOT NULL DEFAULT '',
			source          TEXT NOT NULL DEFAULT '',
			template_name   TEXT NOT NULL DEFAULT '',
			printer_id      TEXT NOT NULL DEFAULT '',
			status          TEXT NOT NULL DEFAULT 'queued',
			bytes           INTEGER NOT NULL DEFAULT 0,
			error           TEXT NOT NULL DEFAULT '',
			created_at      TEXT NOT NULL,
			completed_at    TEXT NOT NULL DEFAULT ''
		);
		CREATE UNIQUE INDEX IF NOT EXISTS idx_print_jobs_key ON print_jobs(idempotency_key) WHERE idempotency_key <> '';
		CREATE TABLE IF NOT EXISTS code_sequences (
			scope_key TEXT PRIMARY KEY,
			value     INTEGER NOT NULL,
			updated_at TEXT NOT NULL
		);
	`); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate: %w", err)
	}
	if _, err := db.Exec(`ALTER TABLE data_sources ADD COLUMN password_enc TEXT NOT NULL DEFAULT ''`); err != nil &&
		!strings.Contains(strings.ToLower(err.Error()), "duplicate column") {
		db.Close()
		return nil, fmt.Errorf("migrate password column: %w", err)
	}
	if _, err := db.Exec(`ALTER TABLE data_sources ADD COLUMN encrypt INTEGER NOT NULL DEFAULT 0`); err != nil &&
		!strings.Contains(strings.ToLower(err.Error()), "duplicate column") {
		db.Close()
		return nil, fmt.Errorf("migrate encrypt column: %w", err)
	}
	for _, stmt := range []string{
		`ALTER TABLE printer_settings ADD COLUMN name TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE printer_settings ADD COLUMN protocol TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE printer_settings ADD COLUMN width_mm REAL NOT NULL DEFAULT 0`,
		`ALTER TABLE printer_settings ADD COLUMN height_mm REAL NOT NULL DEFAULT 0`,
		`ALTER TABLE printer_settings ADD COLUMN offset_x_mm REAL NOT NULL DEFAULT 0`,
		`ALTER TABLE printer_settings ADD COLUMN offset_y_mm REAL NOT NULL DEFAULT 0`,
		`ALTER TABLE printer_settings ADD COLUMN gap_mm REAL NOT NULL DEFAULT 0`,
		`ALTER TABLE printer_settings ADD COLUMN media_type TEXT NOT NULL DEFAULT 'gap'`,
		`ALTER TABLE connectors ADD COLUMN watermark_column TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE connectors ADD COLUMN watermark TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE connectors ADD COLUMN formats_json TEXT NOT NULL DEFAULT '{}'`,
	} {
		if _, err := db.Exec(stmt); err != nil &&
			!strings.Contains(strings.ToLower(err.Error()), "duplicate column") {
			db.Close()
			return nil, fmt.Errorf("migrate printer settings: %w", err)
		}
	}
	return &Store{db: db}, nil
}

// Close closes the database.
func (s *Store) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}

// TemplateInfo is lightweight template metadata for library/CLI listing.
type TemplateInfo struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Version   int    `json:"version"`
	UpdatedAt string `json:"updatedAt"`
}

// ListTemplates returns template metadata ordered by name.
func (s *Store) ListTemplates() ([]TemplateInfo, error) {
	if s == nil || s.db == nil {
		return nil, errors.New("store is closed")
	}
	rows, err := s.db.Query(`SELECT id, name, version, updated_at FROM templates ORDER BY name COLLATE NOCASE`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []TemplateInfo{}
	for rows.Next() {
		var t TemplateInfo
		if err := rows.Scan(&t.ID, &t.Name, &t.Version, &t.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// LoadTemplate returns nil, nil when the template does not exist.
func (s *Store) LoadTemplate(id string) (*label.Template, error) {
	if s == nil || s.db == nil {
		return nil, errors.New("store is closed")
	}
	var payload string
	err := s.db.QueryRow(`SELECT payload FROM templates WHERE id = ?`, id).Scan(&payload)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var t label.Template
	if err := json.Unmarshal([]byte(payload), &t); err != nil {
		return nil, fmt.Errorf("decode template %s: %w", id, err)
	}
	return &t, nil
}

// FindTemplate resolves a template by id or name (case-insensitive).
func (s *Store) FindTemplate(idOrName string) (*label.Template, error) {
	if s == nil || s.db == nil {
		return nil, errors.New("store is closed")
	}
	var payload string
	err := s.db.QueryRow(`
		SELECT payload FROM templates
		WHERE id = ? OR name = ? COLLATE NOCASE
		ORDER BY updated_at DESC LIMIT 1
	`, idOrName, idOrName).Scan(&payload)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var t label.Template
	if err := json.Unmarshal([]byte(payload), &t); err != nil {
		return nil, fmt.Errorf("decode template %s: %w", idOrName, err)
	}
	return &t, nil
}

// SaveTemplate inserts or updates a template.
func (s *Store) SaveTemplate(t *label.Template) error {
	if s == nil || s.db == nil {
		return errors.New("store is closed")
	}
	if t == nil || t.ID == "" {
		return errors.New("template id is required")
	}
	payload, err := json.Marshal(t)
	if err != nil {
		return err
	}
	_, err = s.db.Exec(`
		INSERT INTO templates (id, name, version, payload, updated_at)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			name = excluded.name,
			version = excluded.version,
			payload = excluded.payload,
			updated_at = excluded.updated_at
	`, t.ID, t.Name, t.Version, string(payload), time.Now().UTC().Format(time.RFC3339Nano))
	return err
}

// DeleteTemplate removes a template.
func (s *Store) DeleteTemplate(id string) error {
	if s == nil || s.db == nil {
		return errors.New("store is closed")
	}
	_, err := s.db.Exec(`DELETE FROM templates WHERE id = ?`, id)
	return err
}

// NextSequence atomically increments a persistent code sequence.
func (s *Store) NextSequence(key string, start, step int) (int, error) {
	if s == nil || s.db == nil {
		return 0, errors.New("store is closed")
	}
	key = strings.TrimSpace(key)
	if key == "" {
		return 0, errors.New("sequence key is required")
	}
	if start == 0 {
		start = 1
	}
	if step == 0 {
		step = 1
	}
	tx, err := s.db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	var current int
	err = tx.QueryRow(`SELECT value FROM code_sequences WHERE scope_key = ?`, key).Scan(&current)
	if errors.Is(err, sql.ErrNoRows) {
		current = start
		_, err = tx.Exec(`INSERT INTO code_sequences (scope_key, value, updated_at) VALUES (?, ?, ?)`,
			key, current, time.Now().UTC().Format(time.RFC3339Nano))
	} else if err == nil {
		current += step
		_, err = tx.Exec(`UPDATE code_sequences SET value = ?, updated_at = ? WHERE scope_key = ?`,
			current, time.Now().UTC().Format(time.RFC3339Nano), key)
	}
	if err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return current, nil
}

// PeekSequence returns the value NextSequence would return for the given
// zero-based record offset, without consuming the sequence.
func (s *Store) PeekSequence(key string, start, step, offset int) (int, error) {
	if s == nil || s.db == nil {
		return 0, errors.New("store is closed")
	}
	key = strings.TrimSpace(key)
	if key == "" {
		return 0, errors.New("sequence key is required")
	}
	if start == 0 {
		start = 1
	}
	if step == 0 {
		step = 1
	}
	if offset < 0 {
		offset = 0
	}
	var current int
	err := s.db.QueryRow(`SELECT value FROM code_sequences WHERE scope_key = ?`, key).Scan(&current)
	if errors.Is(err, sql.ErrNoRows) {
		return start + offset*step, nil
	}
	if err != nil {
		return 0, err
	}
	return current + (offset+1)*step, nil
}

// PrintJob is one idempotent print attempt. A non-empty IdempotencyKey is
// unique; repeating the same key returns the existing job instead of printing
// again.
type PrintJob struct {
	ID             string `json:"id"`
	IdempotencyKey string `json:"idempotencyKey,omitempty"`
	Source         string `json:"source,omitempty"`
	TemplateName   string `json:"templateName,omitempty"`
	PrinterID      string `json:"printerId,omitempty"`
	Status         string `json:"status"`
	Bytes          int    `json:"bytes,omitempty"`
	Error          string `json:"error,omitempty"`
	CreatedAt      string `json:"createdAt"`
	CompletedAt    string `json:"completedAt,omitempty"`
}

// BeginPrintJob creates a job, or returns the existing job when the
// idempotency key was already used. duplicate is true in the latter case.
func (s *Store) BeginPrintJob(key, source, template, printer string) (*PrintJob, bool, error) {
	if s == nil || s.db == nil {
		return nil, false, errors.New("store is closed")
	}
	key = strings.TrimSpace(key)
	if key != "" {
		if job, err := s.printJobByKey(key); err != nil {
			return nil, false, err
		} else if job != nil {
			if job.Status == "failed" {
				_, _ = s.db.Exec(`UPDATE print_jobs SET status = 'queued', error = '', completed_at = '' WHERE id = ?`, job.ID)
				job.Status = "queued"
				job.Error = ""
				return job, false, nil
			}
			return job, true, nil
		}
	}
	job := &PrintJob{
		ID: fmt.Sprintf("job_%d", time.Now().UnixNano()), IdempotencyKey: key,
		Source: source, TemplateName: template, PrinterID: printer,
		Status: "queued", CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}
	_, err := s.db.Exec(`
		INSERT INTO print_jobs (id, idempotency_key, source, template_name, printer_id, status, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`, job.ID, job.IdempotencyKey, job.Source, job.TemplateName, job.PrinterID, job.Status, job.CreatedAt)
	if err != nil && key != "" {
		// Another writer won the unique-key race; return its job.
		if existing, getErr := s.printJobByKey(key); getErr == nil && existing != nil {
			return existing, true, nil
		}
	}
	if err != nil {
		return nil, false, err
	}
	return job, false, nil
}

func (s *Store) printJobByKey(key string) (*PrintJob, error) {
	var job PrintJob
	err := s.db.QueryRow(`
		SELECT id, idempotency_key, source, template_name, printer_id, status, bytes, error, created_at, completed_at
		FROM print_jobs WHERE idempotency_key = ?
	`, key).Scan(&job.ID, &job.IdempotencyKey, &job.Source, &job.TemplateName, &job.PrinterID,
		&job.Status, &job.Bytes, &job.Error, &job.CreatedAt, &job.CompletedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &job, nil
}

// FinishPrintJob records the final status of a print job.
func (s *Store) FinishPrintJob(id, status string, bytes int, errText string) error {
	if s == nil || s.db == nil {
		return errors.New("store is closed")
	}
	_, err := s.db.Exec(`
		UPDATE print_jobs SET status = ?, bytes = ?, error = ?, completed_at = ? WHERE id = ?
	`, status, bytes, errText, time.Now().UTC().Format(time.RFC3339), id)
	return err
}

// PrintRecord is one successful print entry in the local history.
type PrintRecord struct {
	ID           int64  `json:"id"`
	TemplateID   string `json:"templateId"`
	TemplateName string `json:"templateName"`
	Fingerprint  string `json:"fingerprint"`
	PrinterID    string `json:"printerId"`
	PrintedAt    string `json:"printedAt"`
	Copies       int    `json:"copies"`
	Source       string `json:"source"`
}

// RecordPrint stores a successful print for duplicate detection and history.
func (s *Store) RecordPrint(record PrintRecord) error {
	if s == nil || s.db == nil {
		return errors.New("store is closed")
	}
	if record.PrintedAt == "" {
		record.PrintedAt = time.Now().UTC().Format(time.RFC3339)
	}
	if record.Copies < 1 {
		record.Copies = 1
	}
	_, err := s.db.Exec(`
		INSERT INTO print_history
			(template_id, template_name, fingerprint, printer_id, printed_at, copies, source)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`, record.TemplateID, record.TemplateName, record.Fingerprint, record.PrinterID, record.PrintedAt, record.Copies, record.Source)
	return err
}

// LatestPrint returns the most recent print for a fingerprint, or nil.
func (s *Store) LatestPrint(fingerprint string) (*PrintRecord, error) {
	if s == nil || s.db == nil {
		return nil, errors.New("store is closed")
	}
	var rec PrintRecord
	err := s.db.QueryRow(`
		SELECT id, template_id, template_name, fingerprint, printer_id, printed_at, copies, source
		FROM print_history WHERE fingerprint = ? ORDER BY printed_at DESC LIMIT 1
	`, fingerprint).Scan(
		&rec.ID, &rec.TemplateID, &rec.TemplateName, &rec.Fingerprint,
		&rec.PrinterID, &rec.PrintedAt, &rec.Copies, &rec.Source,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &rec, nil
}

// RecentPrints returns the newest print-history entries.
func (s *Store) RecentPrints(limit int) ([]PrintRecord, error) {
	if s == nil || s.db == nil {
		return nil, errors.New("store is closed")
	}
	if limit < 1 || limit > 200 {
		limit = 20
	}
	rows, err := s.db.Query(`
		SELECT id, template_id, template_name, fingerprint, printer_id, printed_at, copies, source
		FROM print_history ORDER BY id DESC LIMIT ?
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []PrintRecord{}
	for rows.Next() {
		var rec PrintRecord
		if err := rows.Scan(
			&rec.ID, &rec.TemplateID, &rec.TemplateName, &rec.Fingerprint,
			&rec.PrinterID, &rec.PrintedAt, &rec.Copies, &rec.Source,
		); err != nil {
			return nil, err
		}
		out = append(out, rec)
	}
	return out, rows.Err()
}

// ClearPrintHistory removes all print-history entries.
func (s *Store) ClearPrintHistory() error {
	if s == nil || s.db == nil {
		return errors.New("store is closed")
	}
	_, err := s.db.Exec(`DELETE FROM print_history`)
	return err
}

// DataSource is a saved SQL Server connection. Passwords are never stored.
type DataSource struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Kind        string `json:"kind"`
	Server      string `json:"server"`
	Database    string `json:"database"`
	Username    string `json:"username"`
	Query       string `json:"query"`
	PasswordEnc string `json:"-"`
	HasPassword bool   `json:"hasPassword"`
	Encrypt     bool   `json:"encrypt"`
	UpdatedAt   string `json:"updatedAt"`
}

// ListDataSources returns saved connections newest first.
func (s *Store) ListDataSources() ([]DataSource, error) {
	if s == nil || s.db == nil {
		return nil, errors.New("store is closed")
	}
	rows, err := s.db.Query(`
		SELECT id, name, kind, server, database_name, username, query, password_enc, encrypt, updated_at
		FROM data_sources ORDER BY updated_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []DataSource{}
	for rows.Next() {
		var d DataSource
		if err := rows.Scan(&d.ID, &d.Name, &d.Kind, &d.Server, &d.Database, &d.Username, &d.Query, &d.PasswordEnc, &d.Encrypt, &d.UpdatedAt); err != nil {
			return nil, err
		}
		d.HasPassword = d.PasswordEnc != ""
		out = append(out, d)
	}
	return out, rows.Err()
}

// GetDataSource returns one saved connection including its encrypted password.
func (s *Store) GetDataSource(id string) (*DataSource, error) {
	if s == nil || s.db == nil {
		return nil, errors.New("store is closed")
	}
	var d DataSource
	err := s.db.QueryRow(`
		SELECT id, name, kind, server, database_name, username, query, password_enc, encrypt, updated_at
		FROM data_sources WHERE id = ?
	`, id).Scan(&d.ID, &d.Name, &d.Kind, &d.Server, &d.Database, &d.Username, &d.Query, &d.PasswordEnc, &d.Encrypt, &d.UpdatedAt)
	if err != nil {
		return nil, err
	}
	d.HasPassword = d.PasswordEnc != ""
	return &d, nil
}

// SaveDataSource inserts or updates a saved connection.
func (s *Store) SaveDataSource(d DataSource) error {
	if s == nil || s.db == nil {
		return errors.New("store is closed")
	}
	if d.ID == "" || d.Name == "" {
		return errors.New("data source id and name are required")
	}
	_, err := s.db.Exec(`
		INSERT INTO data_sources (id, name, kind, server, database_name, username, query, password_enc, encrypt, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			name = excluded.name,
			kind = excluded.kind,
			server = excluded.server,
			database_name = excluded.database_name,
			username = excluded.username,
			query = excluded.query,
			password_enc = excluded.password_enc,
			encrypt = excluded.encrypt,
			updated_at = excluded.updated_at
	`, d.ID, d.Name, d.Kind, d.Server, d.Database, d.Username, d.Query, d.PasswordEnc, d.Encrypt, time.Now().UTC().Format(time.RFC3339Nano))
	return err
}

// DeleteDataSource removes a saved connection.
func (s *Store) DeleteDataSource(id string) error {
	if s == nil || s.db == nil {
		return errors.New("store is closed")
	}
	_, err := s.db.Exec(`DELETE FROM data_sources WHERE id = ?`, id)
	return err
}

// Connector is a saved file-watch or SQL-poll automation.
type Connector struct {
	ID              string                            `json:"id"`
	Name            string                            `json:"name"`
	Kind            string                            `json:"kind"` // file | sql
	Enabled         bool                              `json:"enabled"`
	Template        string                            `json:"template"`
	PrinterID       string                            `json:"printerId"`
	Address         string                            `json:"address"`
	IntervalSeconds int                               `json:"intervalSeconds"`
	Path            string                            `json:"path"`
	SourceID        string                            `json:"sourceId"`
	Query           string                            `json:"query"`
	LastRun         string                            `json:"lastRun"`
	LastStatus      string                            `json:"lastStatus"`
	Seen            string                            `json:"-"`
	WatermarkColumn string                            `json:"watermarkColumn"`
	Watermark       string                            `json:"watermark"`
	Formats         map[string]formatdata.FieldFormat `json:"formats,omitempty"`
}

// ListConnectors returns saved connectors.
func (s *Store) ListConnectors() ([]Connector, error) {
	if s == nil || s.db == nil {
		return nil, errors.New("store is closed")
	}
	rows, err := s.db.Query(`
		SELECT id, name, kind, enabled, template_name, printer_id, address,
		       interval_seconds, path, source_id, query, last_run, last_status, seen,
		       watermark_column, watermark, formats_json
		FROM connectors ORDER BY name
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Connector{}
	for rows.Next() {
		var c Connector
		var enabled int
		var formatsJSON string
		if err := rows.Scan(&c.ID, &c.Name, &c.Kind, &enabled, &c.Template, &c.PrinterID, &c.Address,
			&c.IntervalSeconds, &c.Path, &c.SourceID, &c.Query, &c.LastRun, &c.LastStatus, &c.Seen,
			&c.WatermarkColumn, &c.Watermark, &formatsJSON); err != nil {
			return nil, err
		}
		c.Enabled = enabled != 0
		if strings.TrimSpace(formatsJSON) != "" {
			if err := json.Unmarshal([]byte(formatsJSON), &c.Formats); err != nil {
				return nil, fmt.Errorf("decode connector formats: %w", err)
			}
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// GetConnector returns one connector.
func (s *Store) GetConnector(id string) (*Connector, error) {
	if s == nil || s.db == nil {
		return nil, errors.New("store is closed")
	}
	var c Connector
	var enabled int
	var formatsJSON string
	err := s.db.QueryRow(`
		SELECT id, name, kind, enabled, template_name, printer_id, address,
		       interval_seconds, path, source_id, query, last_run, last_status, seen,
		       watermark_column, watermark, formats_json
		FROM connectors WHERE id = ?
	`, id).Scan(&c.ID, &c.Name, &c.Kind, &enabled, &c.Template, &c.PrinterID, &c.Address,
		&c.IntervalSeconds, &c.Path, &c.SourceID, &c.Query, &c.LastRun, &c.LastStatus, &c.Seen,
		&c.WatermarkColumn, &c.Watermark, &formatsJSON)
	if err != nil {
		return nil, err
	}
	c.Enabled = enabled != 0
	if strings.TrimSpace(formatsJSON) != "" {
		if err := json.Unmarshal([]byte(formatsJSON), &c.Formats); err != nil {
			return nil, fmt.Errorf("decode connector formats: %w", err)
		}
	}
	return &c, nil
}

// SaveConnector inserts or updates a connector.
func (s *Store) SaveConnector(c Connector) error {
	if s == nil || s.db == nil {
		return errors.New("store is closed")
	}
	if c.ID == "" || c.Name == "" {
		return errors.New("connector id and name are required")
	}
	if c.IntervalSeconds < 5 {
		c.IntervalSeconds = 30
	}
	enabled := 0
	if c.Enabled {
		enabled = 1
	}
	formatsJSON := "{}"
	if len(c.Formats) > 0 {
		raw, err := json.Marshal(c.Formats)
		if err != nil {
			return fmt.Errorf("encode connector formats: %w", err)
		}
		formatsJSON = string(raw)
	}
	_, err := s.db.Exec(`
		INSERT INTO connectors
			(id, name, kind, enabled, template_name, printer_id, address, interval_seconds,
			 path, source_id, query, last_run, last_status, seen, watermark_column, watermark,
			 formats_json, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			name = excluded.name,
			kind = excluded.kind,
			enabled = excluded.enabled,
			template_name = excluded.template_name,
			printer_id = excluded.printer_id,
			address = excluded.address,
			interval_seconds = excluded.interval_seconds,
			path = excluded.path,
			source_id = excluded.source_id,
			query = excluded.query,
			watermark_column = excluded.watermark_column,
			watermark = excluded.watermark,
			formats_json = excluded.formats_json,
			updated_at = excluded.updated_at
	`, c.ID, c.Name, c.Kind, enabled, c.Template, c.PrinterID, c.Address, c.IntervalSeconds,
		c.Path, c.SourceID, c.Query, c.LastRun, c.LastStatus, c.Seen, c.WatermarkColumn, c.Watermark,
		formatsJSON, time.Now().UTC().Format(time.RFC3339Nano))
	return err
}

// UpdateConnectorState records a run result and seen hashes.
func (s *Store) UpdateConnectorState(id, lastRun, status, seen, watermark string) error {
	if s == nil || s.db == nil {
		return errors.New("store is closed")
	}
	_, err := s.db.Exec(`
		UPDATE connectors SET last_run = ?, last_status = ?, seen = ?, watermark = ?, updated_at = ?
		WHERE id = ?
	`, lastRun, status, seen, watermark, time.Now().UTC().Format(time.RFC3339Nano), id)
	return err
}

// DeleteConnector removes a connector.
func (s *Store) DeleteConnector(id string) error {
	if s == nil || s.db == nil {
		return errors.New("store is closed")
	}
	_, err := s.db.Exec(`DELETE FROM connectors WHERE id = ?`, id)
	return err
}

// PrinterSettings stores per-printer overrides on top of the built-in profile.
type PrinterSettings struct {
	ProfileID string  `json:"profileId"`
	Name      string  `json:"name"`
	Address   string  `json:"address"`
	DPI       int     `json:"dpi"`
	Darkness  int     `json:"darkness"`
	Speed     int     `json:"speed"`
	Mode      string  `json:"mode"`
	Protocol  string  `json:"protocol"`
	WidthMM   float64 `json:"widthMm"`
	HeightMM  float64 `json:"heightMm"`
	OffsetXMM float64 `json:"offsetXMm"`
	OffsetYMM float64 `json:"offsetYMm"`
	GapMM     float64 `json:"gapMm"`
	MediaType string  `json:"mediaType"`
}

// ListPrinterSettings returns all saved printer overrides.
func (s *Store) ListPrinterSettings() (map[string]PrinterSettings, error) {
	if s == nil || s.db == nil {
		return nil, errors.New("store is closed")
	}
	rows, err := s.db.Query(`SELECT profile_id, name, address, dpi, darkness, speed, mode, protocol, width_mm, height_mm, offset_x_mm, offset_y_mm, gap_mm, media_type FROM printer_settings`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]PrinterSettings{}
	for rows.Next() {
		var p PrinterSettings
		if err := rows.Scan(&p.ProfileID, &p.Name, &p.Address, &p.DPI, &p.Darkness, &p.Speed, &p.Mode, &p.Protocol, &p.WidthMM, &p.HeightMM, &p.OffsetXMM, &p.OffsetYMM, &p.GapMM, &p.MediaType); err != nil {
			return nil, err
		}
		out[p.ProfileID] = p
	}
	return out, rows.Err()
}

// SavePrinterSettings inserts or updates one printer override.
func (s *Store) SavePrinterSettings(p PrinterSettings) error {
	if s == nil || s.db == nil {
		return errors.New("store is closed")
	}
	if p.ProfileID == "" {
		return errors.New("profile id is required")
	}
	_, err := s.db.Exec(`
		INSERT INTO printer_settings (profile_id, name, address, dpi, darkness, speed, mode, protocol, width_mm, height_mm, offset_x_mm, offset_y_mm, gap_mm, media_type, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(profile_id) DO UPDATE SET
			name = excluded.name,
			address = excluded.address,
			dpi = excluded.dpi,
			darkness = excluded.darkness,
			speed = excluded.speed,
			mode = excluded.mode,
			protocol = excluded.protocol,
			width_mm = excluded.width_mm,
			height_mm = excluded.height_mm,
			offset_x_mm = excluded.offset_x_mm,
			offset_y_mm = excluded.offset_y_mm,
			gap_mm = excluded.gap_mm,
			media_type = excluded.media_type,
			updated_at = excluded.updated_at
	`, p.ProfileID, p.Name, p.Address, p.DPI, p.Darkness, p.Speed, p.Mode, p.Protocol, p.WidthMM, p.HeightMM, p.OffsetXMM, p.OffsetYMM, p.GapMM, p.MediaType, time.Now().UTC().Format(time.RFC3339Nano))
	return err
}

// DeletePrinterSettings removes overrides for one printer.
func (s *Store) DeletePrinterSettings(profileID string) error {
	if s == nil || s.db == nil {
		return errors.New("store is closed")
	}
	_, err := s.db.Exec(`DELETE FROM printer_settings WHERE profile_id = ?`, profileID)
	return err
}

// GetSetting returns a stored app setting, or "" when absent.
func (s *Store) GetSetting(key string) (string, error) {
	if s == nil || s.db == nil {
		return "", errors.New("store is closed")
	}
	var value string
	err := s.db.QueryRow(`SELECT value FROM app_settings WHERE key = ?`, key).Scan(&value)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return value, nil
}

// SetSetting stores an app setting.
func (s *Store) SetSetting(key, value string) error {
	if s == nil || s.db == nil {
		return errors.New("store is closed")
	}
	if key == "" {
		return errors.New("setting key is required")
	}
	_, err := s.db.Exec(`
		INSERT INTO app_settings (key, value, updated_at) VALUES (?, ?, ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at
	`, key, value, time.Now().UTC().Format(time.RFC3339Nano))
	return err
}

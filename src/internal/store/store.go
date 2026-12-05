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

	"github.com/withcoresystem/sld/pkg/label"
	_ "modernc.org/sqlite"
)

// Store is the local SQLite workspace store.
type Store struct {
	db *sql.DB
}

// DefaultPath returns the per-user database path.
func DefaultPath() (string, error) {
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
		`ALTER TABLE printer_settings ADD COLUMN width_mm REAL NOT NULL DEFAULT 0`,
		`ALTER TABLE printer_settings ADD COLUMN height_mm REAL NOT NULL DEFAULT 0`,
		`ALTER TABLE printer_settings ADD COLUMN offset_x_mm REAL NOT NULL DEFAULT 0`,
		`ALTER TABLE printer_settings ADD COLUMN offset_y_mm REAL NOT NULL DEFAULT 0`,
		`ALTER TABLE printer_settings ADD COLUMN gap_mm REAL NOT NULL DEFAULT 0`,
		`ALTER TABLE printer_settings ADD COLUMN media_type TEXT NOT NULL DEFAULT 'gap'`,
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
	ID              string `json:"id"`
	Name            string `json:"name"`
	Kind            string `json:"kind"` // file | sql
	Enabled         bool   `json:"enabled"`
	Template        string `json:"template"`
	PrinterID       string `json:"printerId"`
	Address         string `json:"address"`
	IntervalSeconds int    `json:"intervalSeconds"`
	Path            string `json:"path"`
	SourceID        string `json:"sourceId"`
	Query           string `json:"query"`
	LastRun         string `json:"lastRun"`
	LastStatus      string `json:"lastStatus"`
	Seen            string `json:"-"`
}

// ListConnectors returns saved connectors.
func (s *Store) ListConnectors() ([]Connector, error) {
	if s == nil || s.db == nil {
		return nil, errors.New("store is closed")
	}
	rows, err := s.db.Query(`
		SELECT id, name, kind, enabled, template_name, printer_id, address,
		       interval_seconds, path, source_id, query, last_run, last_status, seen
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
		if err := rows.Scan(&c.ID, &c.Name, &c.Kind, &enabled, &c.Template, &c.PrinterID, &c.Address,
			&c.IntervalSeconds, &c.Path, &c.SourceID, &c.Query, &c.LastRun, &c.LastStatus, &c.Seen); err != nil {
			return nil, err
		}
		c.Enabled = enabled != 0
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
	err := s.db.QueryRow(`
		SELECT id, name, kind, enabled, template_name, printer_id, address,
		       interval_seconds, path, source_id, query, last_run, last_status, seen
		FROM connectors WHERE id = ?
	`, id).Scan(&c.ID, &c.Name, &c.Kind, &enabled, &c.Template, &c.PrinterID, &c.Address,
		&c.IntervalSeconds, &c.Path, &c.SourceID, &c.Query, &c.LastRun, &c.LastStatus, &c.Seen)
	if err != nil {
		return nil, err
	}
	c.Enabled = enabled != 0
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
	_, err := s.db.Exec(`
		INSERT INTO connectors
			(id, name, kind, enabled, template_name, printer_id, address, interval_seconds,
			 path, source_id, query, last_run, last_status, seen, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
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
			updated_at = excluded.updated_at
	`, c.ID, c.Name, c.Kind, enabled, c.Template, c.PrinterID, c.Address, c.IntervalSeconds,
		c.Path, c.SourceID, c.Query, c.LastRun, c.LastStatus, c.Seen, time.Now().UTC().Format(time.RFC3339Nano))
	return err
}

// UpdateConnectorState records a run result and seen hashes.
func (s *Store) UpdateConnectorState(id, lastRun, status, seen string) error {
	if s == nil || s.db == nil {
		return errors.New("store is closed")
	}
	_, err := s.db.Exec(`
		UPDATE connectors SET last_run = ?, last_status = ?, seen = ?, updated_at = ?
		WHERE id = ?
	`, lastRun, status, seen, time.Now().UTC().Format(time.RFC3339Nano), id)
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
	rows, err := s.db.Query(`SELECT profile_id, name, address, dpi, darkness, speed, mode, width_mm, height_mm, offset_x_mm, offset_y_mm, gap_mm, media_type FROM printer_settings`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]PrinterSettings{}
	for rows.Next() {
		var p PrinterSettings
		if err := rows.Scan(&p.ProfileID, &p.Name, &p.Address, &p.DPI, &p.Darkness, &p.Speed, &p.Mode, &p.WidthMM, &p.HeightMM, &p.OffsetXMM, &p.OffsetYMM, &p.GapMM, &p.MediaType); err != nil {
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
		INSERT INTO printer_settings (profile_id, name, address, dpi, darkness, speed, mode, width_mm, height_mm, offset_x_mm, offset_y_mm, gap_mm, media_type, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(profile_id) DO UPDATE SET
			name = excluded.name,
			address = excluded.address,
			dpi = excluded.dpi,
			darkness = excluded.darkness,
			speed = excluded.speed,
			mode = excluded.mode,
			width_mm = excluded.width_mm,
			height_mm = excluded.height_mm,
			offset_x_mm = excluded.offset_x_mm,
			offset_y_mm = excluded.offset_y_mm,
			gap_mm = excluded.gap_mm,
			media_type = excluded.media_type,
			updated_at = excluded.updated_at
	`, p.ProfileID, p.Name, p.Address, p.DPI, p.Darkness, p.Speed, p.Mode, p.WidthMM, p.HeightMM, p.OffsetXMM, p.OffsetYMM, p.GapMM, p.MediaType, time.Now().UTC().Format(time.RFC3339Nano))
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

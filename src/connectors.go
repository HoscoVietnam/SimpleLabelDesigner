package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/withcoresystem/sld/internal/store"
	"github.com/withcoresystem/sld/pkg/dataset"
	"github.com/withcoresystem/sld/pkg/formatdata"
	"github.com/withcoresystem/sld/pkg/label"
)

// GetConnectors returns saved file/SQL automations.
func (a *App) GetConnectors() ([]store.Connector, error) {
	if a.store == nil {
		return nil, fmt.Errorf("workspace store is unavailable")
	}
	return a.store.ListConnectors()
}

// SaveConnector creates or updates an automation.
func (a *App) SaveConnector(c store.Connector) (*store.Connector, error) {
	if a.store == nil {
		return nil, fmt.Errorf("workspace store is unavailable")
	}
	if strings.TrimSpace(c.Name) == "" {
		return nil, fmt.Errorf("connector name is required")
	}
	if c.ID == "" {
		c.ID = fmt.Sprintf("conn_%d", time.Now().UnixNano())
	}
	if c.Kind != "file" && c.Kind != "sql" {
		return nil, fmt.Errorf("kind must be file or sql")
	}
	if c.IntervalSeconds < 5 {
		c.IntervalSeconds = 30
	}
	if c.PrinterID == "" {
		c.PrinterID = "zebra-zpl-203"
	}
	if c.Template == "" {
		if current := a.CurrentTemplate(); current != nil {
			c.Template = current.Name
		}
	}
	if err := formatdata.Validate(c.Formats); err != nil {
		return nil, err
	}
	if err := a.store.SaveConnector(c); err != nil {
		return nil, err
	}
	return a.store.GetConnector(c.ID)
}

// DeleteConnector removes an automation.
func (a *App) DeleteConnector(id string) error {
	if a.store == nil {
		return fmt.Errorf("workspace store is unavailable")
	}
	return a.store.DeleteConnector(id)
}

// RunConnectorNow runs one automation immediately.
func (a *App) RunConnectorNow(id string) (string, error) {
	if a.store == nil {
		return "", fmt.Errorf("workspace store is unavailable")
	}
	c, err := a.store.GetConnector(id)
	if err != nil {
		return "", err
	}
	return a.runConnector(*c)
}

func (a *App) connectorLoop() {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-a.connectorStop:
			return
		case <-ticker.C:
			a.tickConnectors()
		}
	}
}

func (a *App) tickConnectors() {
	if a.store == nil {
		return
	}
	list, err := a.store.ListConnectors()
	if err != nil {
		return
	}
	now := time.Now()
	for _, c := range list {
		if !c.Enabled {
			continue
		}
		if c.LastRun != "" {
			if last, err := time.Parse(time.RFC3339, c.LastRun); err == nil {
				if now.Sub(last) < time.Duration(c.IntervalSeconds)*time.Second {
					continue
				}
			}
		}
		a.connectorMu.Lock()
		if a.connectorRunning[c.ID] {
			a.connectorMu.Unlock()
			continue
		}
		a.connectorRunning[c.ID] = true
		a.connectorMu.Unlock()
		go func(c store.Connector) {
			defer func() {
				a.connectorMu.Lock()
				delete(a.connectorRunning, c.ID)
				a.connectorMu.Unlock()
			}()
			_, _ = a.runConnector(c)
		}(c)
	}
}

func (a *App) runConnector(c store.Connector) (string, error) {
	started := time.Now().UTC()
	status := ""
	var err error
	switch c.Kind {
	case "file":
		status, err = a.runFileConnector(&c)
	case "sql":
		status, err = a.runSQLConnector(&c)
	default:
		err = fmt.Errorf("unknown connector kind %q", c.Kind)
	}
	if err != nil {
		status = "error: " + err.Error()
	}
	// Idle ticks still update lastRun, but keep the last meaningful result so
	// the UI does not flip to "no new files" right after a successful print.
	recorded := status
	if status == "no new files" || status == "no new rows" {
		if c.LastStatus != "" {
			recorded = c.LastStatus
		}
	}
	if a.store != nil {
		_ = a.store.UpdateConnectorState(c.ID, started.Format(time.RFC3339), recorded, c.Seen, c.Watermark)
	}
	return status, err
}

func (a *App) templateFor(c *store.Connector) (*label.Template, error) {
	if strings.TrimSpace(c.Template) == "" {
		return a.CurrentTemplate(), nil
	}
	return a.FindTemplate(c.Template)
}

func (a *App) runFileConnector(c *store.Connector) (string, error) {
	if c.Path == "" {
		return "", fmt.Errorf("folder path is required")
	}
	info, err := os.Stat(c.Path)
	if err != nil || !info.IsDir() {
		return "", fmt.Errorf("folder not found: %s", c.Path)
	}
	seen := loadSeen(c.Seen)
	entries, err := os.ReadDir(c.Path)
	if err != nil {
		return "", err
	}
	processed := 0
	files := 0
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		ext := strings.ToLower(filepath.Ext(entry.Name()))
		if ext != ".csv" && ext != ".tsv" && ext != ".json" && ext != ".xlsx" && ext != ".xlsm" {
			continue
		}
		path := filepath.Join(c.Path, entry.Name())
		fingerprint, err := fileFingerprint(path)
		if err != nil || seen[fingerprint] {
			continue
		}
		files++
		table, err := dataset.LoadFile(path)
		if err != nil {
			seen[fingerprint] = true
			_ = moveTo(path, filepath.Join(c.Path, "error"))
			continue
		}
		rows, err := formatdata.Apply(table.Rows, c.Formats)
		if err != nil {
			seen[fingerprint] = true
			_ = moveTo(path, filepath.Join(c.Path, "error"))
			continue
		}
		tpl, err := a.templateFor(c)
		if err != nil {
			return "", err
		}
		if len(rows) > 0 {
			if _, err := a.PrintBatch(tpl, c.PrinterID, c.Address, 1, rows); err != nil {
				return "", err
			}
			processed += len(rows)
		}
		seen[fingerprint] = true
		_ = moveTo(path, filepath.Join(c.Path, "processed"))
	}
	c.Seen = writeSeen(seen)
	if files == 0 {
		return "no new files", nil
	}
	return fmt.Sprintf("files=%d records=%d", files, processed), nil
}

func (a *App) runSQLConnector(c *store.Connector) (string, error) {
	if c.SourceID == "" {
		return "", fmt.Errorf("saved SQL connection is required")
	}
	query := c.Query
	if c.WatermarkColumn != "" && strings.Contains(query, "{{watermark}}") {
		query = replaceWatermark(query, c.Watermark)
	}
	table, err := a.QuerySavedSQLServer(c.SourceID, query)
	if err != nil {
		return "", err
	}
	seen := loadSeen(c.Seen)
	newRows := make([]map[string]any, 0)
	for _, row := range table.Rows {
		hash, err := rowHash(row)
		if err != nil {
			continue
		}
		if seen[hash] {
			continue
		}
		seen[hash] = true
		newRows = append(newRows, row)
	}
	if len(newRows) == 0 {
		c.Seen = writeSeen(seen)
		return "no new rows", nil
	}
	formattedRows, err := formatdata.Apply(newRows, c.Formats)
	if err != nil {
		return "", err
	}
	tpl, err := a.templateFor(c)
	if err != nil {
		return "", err
	}
	if a.store != nil {
		for i, row := range formattedRows {
			hash, _ := rowHash(row)
			key := "automation:" + c.ID + ":" + hash
			job, duplicate, err := a.store.BeginPrintJob(key, "automation", tpl.Name, c.PrinterID)
			if err != nil {
				return "", err
			}
			if duplicate {
				seen[hash] = true
				continue
			}
			res, printErr := a.PrintTemplateAt(tpl, c.PrinterID, c.Address, 1, row, i)
			status := "sent"
			errText := ""
			bytes := 0
			if printErr != nil {
				status = "failed"
				errText = printErr.Error()
			} else if res != nil {
				bytes = res.Bytes
			}
			_ = a.store.FinishPrintJob(job.ID, status, bytes, errText)
			if printErr != nil {
				return "", printErr
			}
			seen[hash] = true
		}
	} else if _, err := a.PrintBatch(tpl, c.PrinterID, c.Address, 1, formattedRows); err != nil {
		return "", err
	}
	c.Seen = writeSeen(seen)
	if c.WatermarkColumn != "" {
		max := c.Watermark
		for _, row := range newRows {
			if value, ok := label.LookupField(row, c.WatermarkColumn); ok && value > max {
				max = value
			}
		}
		c.Watermark = max
	}
	return fmt.Sprintf("rows=%d", len(newRows)), nil
}

func sqlString(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "''") + "'"
}

// replaceWatermark substitutes {{watermark}} with a quoted SQL literal. It
// accepts both the bare placeholder and the common quoted form
// ('{{watermark}}'), so existing queries do not end up with doubled quotes.
func replaceWatermark(query, value string) string {
	quoted := sqlString(value)
	query = strings.ReplaceAll(query, "'{{watermark}}'", quoted)
	return strings.ReplaceAll(query, "{{watermark}}", quoted)
}

func fileFingerprint(path string) (string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	raw := fmt.Sprintf("%s|%d|%d", path, info.Size(), info.ModTime().UnixNano())
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:]), nil
}

func rowHash(row map[string]any) (string, error) {
	data, err := json.Marshal(row)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}

func loadSeen(raw string) map[string]bool {
	out := map[string]bool{}
	if raw != "" {
		_ = json.Unmarshal([]byte(raw), &out)
	}
	return out
}

func writeSeen(seen map[string]bool) string {
	if len(seen) > 2000 {
		trimmed := map[string]bool{}
		count := 0
		for k := range seen {
			if count >= 2000 {
				break
			}
			trimmed[k] = true
			count++
		}
		seen = trimmed
	}
	data, _ := json.Marshal(seen)
	return string(data)
}

func moveTo(path, dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	target := filepath.Join(dir, filepath.Base(path))
	if _, err := os.Stat(target); err == nil {
		ext := filepath.Ext(target)
		base := strings.TrimSuffix(filepath.Base(target), ext)
		target = filepath.Join(dir, fmt.Sprintf("%s-%d%s", base, time.Now().UnixNano(), ext))
	}
	return os.Rename(path, target)
}

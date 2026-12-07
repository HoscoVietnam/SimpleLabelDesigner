package label

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// TemplateIDForPath returns a deterministic template ID for a .sld file that
// does not contain an ID yet. The same path always produces the same ID, so
// CLI/API lookups remain stable across scans.
func TemplateIDForPath(path string) string {
	sum := sha256.Sum256([]byte(filepath.Clean(path)))
	return "tpl_" + hex.EncodeToString(sum[:8])
}

// LoadFile reads and validates a .sld template file. Missing IDs are assigned
// from the path, and a missing name falls back to the file name.
func LoadFile(path string) (*Template, error) {
	if strings.EqualFold(filepath.Ext(path), ".btw") {
		return nil, fmt.Errorf("BarTender .btw is proprietary and cannot be read; export PDF/PNG or printer code from BarTender instead")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var t Template
	if err := json.Unmarshal(data, &t); err != nil {
		return nil, fmt.Errorf("invalid .sld template: %w", err)
	}
	if t.Size.WidthMM <= 0 || t.Size.HeightMM <= 0 {
		return nil, fmt.Errorf("invalid template size")
	}
	if t.SchemaVersion == 0 {
		t.SchemaVersion = 1
	}
	if strings.TrimSpace(t.ID) == "" {
		t.ID = TemplateIDForPath(path)
	}
	EnsureLayout(&t)
	if strings.TrimSpace(t.Name) == "" {
		t.Name = strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	}
	return &t, nil
}

package dataset

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// LoadFile imports CSV, TSV, JSON, XLSX or XLSM.
func LoadFile(path string) (*Table, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var t *Table
	switch strings.ToLower(filepath.Ext(path)) {
	case ".csv":
		t, err = ParseCSV(f)
	case ".tsv":
		t, err = ParseDelimited(f, '\t')
	case ".json":
		t, err = ParseJSON(f)
	case ".xlsx", ".xlsm":
		t, err = ParseExcel(path)
	default:
		return nil, fmt.Errorf("unsupported file type %s (use CSV, TSV, JSON, XLSX, XLSM)", filepath.Ext(path))
	}
	if err != nil {
		return nil, err
	}
	if t.Name == "" {
		t.Name = strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	}
	return t, nil
}

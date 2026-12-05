package dataset

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/xuri/excelize/v2"
)

// ParseExcel reads the first worksheet; first row is the header.
func ParseExcel(path string) (*Table, error) {
	f, err := excelize.OpenFile(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	sheets := f.GetSheetList()
	if len(sheets) == 0 {
		return nil, fmt.Errorf("workbook has no sheets")
	}
	rows, err := f.GetRows(sheets[0])
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("worksheet is empty")
	}
	cols := normalizeColumns(rows[0])
	out := make([]map[string]any, 0, len(rows)-1)
	for _, rec := range rows[1:] {
		row := make(map[string]any, len(cols))
		for i, col := range cols {
			if i < len(rec) {
				row[col] = rec[i]
			} else {
				row[col] = ""
			}
		}
		out = append(out, row)
	}
	return &Table{
		Name:    strings.TrimSuffix(filepath.Base(path), filepath.Ext(path)),
		Columns: cols,
		Rows:    out,
	}, nil
}

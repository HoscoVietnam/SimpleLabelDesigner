package dataset

import (
	"encoding/csv"
	"fmt"
	"io"
	"strings"
)

// ParseCSV parses the first row as the header.
func ParseCSV(r io.Reader) (*Table, error) {
	return ParseDelimited(r, ',')
}

// ParseDelimited parses a CSV/TSV stream with the given separator.
func ParseDelimited(r io.Reader, comma rune) (*Table, error) {
	reader := csv.NewReader(r)
	reader.Comma = comma
	reader.FieldsPerRecord = -1
	reader.TrimLeadingSpace = true
	records, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}
	if len(records) == 0 {
		return nil, fmt.Errorf("csv is empty")
	}
	headers := records[0]
	if len(headers) > 0 {
		headers[0] = strings.TrimPrefix(headers[0], "\ufeff")
	}
	cols := normalizeColumns(headers)
	rows := make([]map[string]any, 0, len(records)-1)
	for _, rec := range records[1:] {
		row := make(map[string]any, len(cols))
		for i, col := range cols {
			if i < len(rec) {
				row[col] = rec[i]
			} else {
				row[col] = ""
			}
		}
		rows = append(rows, row)
	}
	return &Table{Columns: cols, Rows: rows}, nil
}

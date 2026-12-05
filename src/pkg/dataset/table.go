package dataset

import "fmt"

// Table is a simple tabular dataset used by the Data dock.
type Table struct {
	Name    string           `json:"name"`
	Columns []string         `json:"columns"`
	Rows    []map[string]any `json:"rows"`
}

// Row returns a row by index, or nil.
func (t *Table) Row(i int) map[string]any {
	if t == nil || i < 0 || i >= len(t.Rows) {
		return nil
	}
	return t.Rows[i]
}

func normalizeColumns(headers []string) []string {
	cols := make([]string, 0, len(headers))
	seen := map[string]int{}
	for i := 0; i < len(headers); i++ {
		name := headers[i]
		if name == "" {
			name = fmt.Sprintf("column_%d", i+1)
		}
		if n := seen[name]; n > 0 {
			seen[name] = n + 1
			name = fmt.Sprintf("%s_%d", name, n+1)
		} else {
			seen[name] = 1
		}
		cols = append(cols, name)
	}
	return cols
}

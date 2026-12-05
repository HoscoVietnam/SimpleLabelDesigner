package dataset

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"
)

// ParseJSON accepts an array of objects or an object containing one array of
// objects (common REST payloads). If the root object has multiple object
// arrays, common envelope keys are preferred; otherwise the input is rejected
// as ambiguous instead of choosing a random array.
type jsonCandidate struct {
	key  string
	rows []map[string]any
}

func rowsFromObject(obj map[string]json.RawMessage) ([]map[string]any, error) {
	keys := make([]string, 0, len(obj))
	for key := range obj {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	candidates := make([]jsonCandidate, 0, len(keys))
	for _, key := range keys {
		var arr []map[string]any
		if err := json.Unmarshal(obj[key], &arr); err != nil || len(arr) == 0 {
			continue
		}
		candidates = append(candidates, jsonCandidate{key: key, rows: arr})
	}
	if len(candidates) == 0 {
		return nil, fmt.Errorf("no object array found in JSON")
	}

	for _, preferred := range []string{"data", "rows", "items", "records", "results", "values"} {
		for _, candidate := range candidates {
			if strings.EqualFold(candidate.key, preferred) {
				return candidate.rows, nil
			}
		}
	}
	if len(candidates) == 1 {
		return candidates[0].rows, nil
	}

	names := make([]string, 0, len(candidates))
	for _, candidate := range candidates {
		names = append(names, candidate.key)
	}
	return nil, fmt.Errorf("multiple object arrays found (%s); use a top-level array or a data/rows/items/records/results key", strings.Join(names, ", "))
}

func ParseJSON(r io.Reader) (*Table, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}

	var rows []map[string]any
	if err := json.Unmarshal(data, &rows); err != nil {
		var obj map[string]json.RawMessage
		if err2 := json.Unmarshal(data, &obj); err2 != nil {
			return nil, fmt.Errorf("json must be an array of objects or contain an array")
		}
		rows, err = rowsFromObject(obj)
		if err != nil {
			return nil, err
		}
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("json array is empty")
	}

	seen := map[string]bool{}
	for _, row := range rows {
		for k := range row {
			seen[k] = true
		}
	}
	cols := make([]string, 0, len(seen))
	for k := range seen {
		cols = append(cols, k)
	}
	sort.Strings(cols)
	return &Table{Columns: cols, Rows: rows}, nil
}

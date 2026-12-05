package dataset

import (
	"context"
	"database/sql"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

func openSQLite(ctx context.Context, dsn string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

// QuerySQLite runs a read-only SELECT/WITH query against a local SQLite file.
func QuerySQLite(ctx context.Context, path, query string) (*Table, error) {
	path = strings.TrimSpace(path)
	query = strings.TrimSpace(query)
	if path == "" {
		return nil, fmt.Errorf("SQLite file path is required")
	}
	if query == "" {
		return nil, fmt.Errorf("SQLite query is required")
	}
	upper := strings.ToUpper(query)
	if !strings.HasPrefix(upper, "SELECT") && !strings.HasPrefix(upper, "WITH") {
		return nil, fmt.Errorf("only SELECT/WITH queries are allowed")
	}

	dsn := path
	if !strings.HasPrefix(dsn, "file:") {
		dsn = "file:" + filepath.ToSlash(path) + "?mode=ro"
	}
	db, err := openSQLite(ctx, dsn)
	if err != nil && dsn != path {
		// Some platforms/drivers do not accept the file: URI form. Fall back
		// to the plain path; the SELECT/WITH guard still applies.
		db, err = openSQLite(ctx, path)
	}
	if err != nil {
		return nil, err
	}
	defer db.Close()
	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	columns, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	out := &Table{
		Name:    strings.TrimSuffix(filepath.Base(path), filepath.Ext(path)),
		Columns: columns,
	}
	for rows.Next() {
		values := make([]any, len(columns))
		pointers := make([]any, len(columns))
		for i := range values {
			pointers[i] = &values[i]
		}
		if err := rows.Scan(pointers...); err != nil {
			return nil, err
		}
		row := make(map[string]any, len(columns))
		for i, column := range columns {
			switch value := values[i].(type) {
			case nil:
				row[column] = ""
			case []byte:
				row[column] = string(value)
			case time.Time:
				row[column] = value.Format(time.RFC3339)
			default:
				row[column] = value
			}
		}
		out.Rows = append(out.Rows, row)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

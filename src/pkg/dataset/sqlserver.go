package dataset

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"strings"
	"time"

	_ "github.com/microsoft/go-mssqldb"
)

const sqlServerMaxRows = 1000

// QuerySQLServer runs a read-only SQL Server query and returns a table.
// The query must start with SELECT or WITH.
func QuerySQLServer(ctx context.Context, server, database, user, password, query string, encrypt bool) (*Table, error) {
	if !isReadOnlyQuery(query) {
		return nil, fmt.Errorf("only SELECT/WITH queries are allowed")
	}
	if server == "" || database == "" {
		return nil, fmt.Errorf("server and database are required")
	}

	q := url.Values{}
	q.Set("database", database)
	if encrypt {
		q.Set("encrypt", "true")
	} else {
		q.Set("encrypt", "disable")
	}
	q.Set("TrustServerCertificate", "true")
	q.Set("connection timeout", "10")
	u := &url.URL{
		Scheme:   "sqlserver",
		User:     url.UserPassword(user, password),
		Host:     server,
		RawQuery: q.Encode(),
	}
	db, err := sql.Open("sqlserver", u.String())
	if err != nil {
		return nil, err
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("connect: %w", err)
	}

	// Run inside a transaction that is always rolled back. This keeps the
	// "read-only query" promise even if a CTE/multi-statement query tries to
	// write and the login happens to have write permission.
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	rows, err := tx.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	cols, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	out := &Table{Name: database, Columns: cols, Rows: []map[string]any{}}
	values := make([]any, len(cols))
	pointers := make([]any, len(cols))
	for i := range values {
		pointers[i] = &values[i]
	}
	for rows.Next() && len(out.Rows) < sqlServerMaxRows {
		if err := rows.Scan(pointers...); err != nil {
			return nil, err
		}
		row := make(map[string]any, len(cols))
		for i, col := range cols {
			row[col] = normalizeSQLValue(values[i])
		}
		out.Rows = append(out.Rows, row)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

func isReadOnlyQuery(query string) bool {
	s := strings.ToLower(strings.TrimSpace(query))
	return strings.HasPrefix(s, "select") || strings.HasPrefix(s, "with")
}

func normalizeSQLValue(v any) any {
	switch x := v.(type) {
	case nil:
		return ""
	case []byte:
		return string(x)
	case time.Time:
		return x.Format(time.RFC3339)
	case bool:
		return x
	case int64:
		return x
	case float64:
		return x
	default:
		return fmt.Sprint(x)
	}
}

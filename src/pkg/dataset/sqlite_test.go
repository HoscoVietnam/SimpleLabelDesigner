package dataset

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"
)

func TestQuerySQLite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cmdb.sqlite")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`CREATE TABLE cmdb_assets (asset_tag TEXT, hostname TEXT, ram_gb INTEGER); INSERT INTO cmdb_assets VALUES ('IT-1','PC-1',16),('IT-2','PC-2',32);`); err != nil {
		t.Fatal(err)
	}
	tbl, err := QuerySQLite(context.Background(), path, "SELECT asset_tag, hostname, ram_gb FROM cmdb_assets ORDER BY asset_tag")
	if err != nil {
		t.Fatalf("QuerySQLite: %v", err)
	}
	if len(tbl.Rows) != 2 || tbl.Rows[0]["asset_tag"] != "IT-1" || tbl.Rows[1]["ram_gb"] != int64(32) {
		t.Fatalf("table = %#v", tbl)
	}
	if _, err := QuerySQLite(context.Background(), path, "DELETE FROM cmdb_assets"); err == nil {
		t.Fatal("expected non-select query to be rejected")
	}
}

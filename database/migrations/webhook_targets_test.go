package migrations

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/nanoteck137/refinery/database"
)

func TestWebhookTargetsMigration(t *testing.T) {
	db, err := database.Open(filepath.Join(t.TempDir(), "data.db"))
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	defer db.Close()

	ctx := context.Background()
	if err := RunMigrateUp(ctx, db); err != nil {
		t.Fatalf("run migrations: %v", err)
	}

	rows, err := db.Query(ctx, database.RawQuery{
		Query: `SELECT name FROM sqlite_master
			WHERE type = 'table' AND name IN
			('webhook_targets', 'project_webhook_targets')`,
	})
	if err != nil {
		t.Fatalf("list tables: %v", err)
	}
	defer rows.Close()

	found := map[string]bool{}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatalf("scan table: %v", err)
		}
		found[name] = true
	}

	if !found["webhook_targets"] || !found["project_webhook_targets"] {
		t.Fatalf("tables = %#v", found)
	}
}

package database_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/nanoteck137/refinery/database"
	"github.com/nanoteck137/refinery/database/migrations"
)

func TestPendingJobsKeepInsertionOrder(t *testing.T) {
	ctx := context.Background()

	db, err := database.Open(filepath.Join(t.TempDir(), "data.db"))
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() {
		_ = db.Close()
	})

	if err := migrations.RunMigrateUp(ctx, db); err != nil {
		t.Fatalf("run migrations: %v", err)
	}

	var ids []string
	for i := 0; i < 10; i++ {
		id, err := db.CreateJob(ctx, database.CreateJobParams{
			Name: "test",
			Data: "{}",
		})
		if err != nil {
			t.Fatalf("create job %d: %v", i, err)
		}

		ids = append(ids, id)
	}

	jobs, err := db.GetPendingJobs(ctx, 20)
	if err != nil {
		t.Fatalf("get pending jobs: %v", err)
	}

	if len(jobs) != len(ids) {
		t.Fatalf("jobs = %d, want %d", len(jobs), len(ids))
	}

	for i, id := range ids {
		if jobs[i].Id != id {
			t.Fatalf("job %d = %s, want %s", i, jobs[i].Id, id)
		}
	}
}

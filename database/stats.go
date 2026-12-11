package database

import (
	"context"

	"github.com/doug-martin/goqu/v9"
)

type Stats struct {
	Users      int `db:"users"`
	Projects   int `db:"projects"`
	Registries int `db:"registries"`
	Builds     int `db:"builds"`

	JobsPending   int `db:"jobs_pending"`
	JobsRunning   int `db:"jobs_running"`
	JobsCompleted int `db:"jobs_completed"`
	JobsFailed    int `db:"jobs_failed"`
}

func (db DB) GetStats(ctx context.Context) (Stats, error) {
	query := dialect.From(usersTbl).
		Select(
			goqu.COUNT(usersTbl.Col("id")).As("users"),

			goqu.L(
				"(SELECT COUNT(*) FROM projects)",
			).As("projects"),

			goqu.L(
				"(SELECT COUNT(*) FROM registries)",
			).As("registries"),

			goqu.L(
				"(SELECT COUNT(*) FROM builds)",
			).As("builds"),

			goqu.L(
				"(SELECT COUNT(*) FROM jobs WHERE status = ?)",
				JobStatusPending,
			).As("jobs_pending"),
			goqu.L(
				"(SELECT COUNT(*) FROM jobs WHERE status = ?)",
				JobStatusRunning,
			).As("jobs_running"),
			goqu.L(
				"(SELECT COUNT(*) FROM jobs WHERE status = ?)",
				JobStatusCompleted,
			).As("jobs_completed"),
			goqu.L(
				"(SELECT COUNT(*) FROM jobs WHERE status = ?)",
				JobStatusFailed,
			).As("jobs_failed"),
		)

	return Single[Stats](db, ctx, query)
}

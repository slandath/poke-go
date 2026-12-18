package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createTeamsTables(ctx context.Context) error {
	if err := schema.Create(ctx, "teams", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("version")
		table.String("status").Default("active")
		table.Timestamp("enshrined_at").Nullable()
		table.String("title").Nullable()
		table.Text("notes").Nullable()
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "team_pokemon", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("team_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.Timestamps()

		table.Unique("team_id", "name")
	}); err != nil {
		return err
	}

	// One active roster per (user, version); unlimited enshrined memorials.
	_, err := db.Exec(ctx, "create unique index teams_user_version_active_unique "+
		"on teams (user_id, version) where status = 'active'")

	return err
}

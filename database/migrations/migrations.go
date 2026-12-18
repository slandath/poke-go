package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_sessions_table", Run: createSessionsTable},
	{Name: "0001_01_01_000002_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000003_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_18_000000_add_social_login_to_users_table", Run: addSocialLoginToUsersTable},
	{Name: "2026_12_18_000001_create_teams_tables", Run: createTeamsTables},
	{Name: "2026_12_18_000002_create_features_table", Run: createFeaturesTable},
}

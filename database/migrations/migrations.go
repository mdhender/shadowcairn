package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_15_000001_create_reference_tables", Run: createReferenceTables},
	{Name: "2026_12_15_000002_create_world_tables", Run: createWorldTables},
	{Name: "2026_12_15_000003_create_relation_tables", Run: createRelationTables},
	{Name: "2026_12_15_000004_create_runtime_tables", Run: createRuntimeTables},
	{Name: "2026_12_15_000005_create_organisation_tables", Run: createOrganisationTables},
	{Name: "2026_12_15_000006_add_accounting_and_move_submissions", Run: addAccountingAndMoveSubmissions},
	{Name: "2026_12_15_000007_add_simulation_and_workflow_tables", Run: addSimulationAndWorkflowTables},
	{Name: "2026_12_15_000008_create_setup_system_tables", Run: createSetupSystemTables},
	{Name: "2026_12_15_000009_create_website_tables", Run: createWebsiteTables},
	{Name: "2026_12_17_000001_add_random_seed_base", Run: addRandomSeedBase},
	{Name: "2026_12_18_000001_add_setup_character_choices", Run: addSetupCharacterChoices},
}

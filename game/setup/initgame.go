package setup

import (
	"context"
	"fmt"
	"math"
	"time"
)

// InitGameOptions configures a new game initialized from scenario tables
// (mirroring morg_generate_game_data).
type InitGameOptions struct {
	GameID           int64
	ScenarioID       int64
	GamemasterName   string
	SetupPoints      float64
	MapWidth         int
	MapHeight        int
	StarterTownName  string
	StarterEstate    string
	CloneFromGameID  int64
	Now              time.Time
}

// InitGameResult summarizes what InitializeGame created.
type InitGameResult struct {
	GameID            int64
	ScenarioID        int64
	StartingModuleDay int
	MapID             int64
	AreasCreated      int
	HabitationID      int64
	EstateID          int64
}

// HabitationCalcSize mirrors morg_generate_game_data.Habitation_Calc_Size.
func HabitationCalcSize(inhabitants int) float64 {
	if inhabitants <= 0 {
		return 0.05
	}
	return math.Round((math.Sqrt(float64(inhabitants))/100.0)*1000) / 1000
}

// HabitationCalcWallLength mirrors morg_generate_game_data.Habitation_Calc_Wall_Length.
func HabitationCalcWallLength(size float64) float64 {
	if size <= 0 {
		return 0
	}
	return math.Round(2*math.Sqrt(math.Pi*size)*100) / 100
}

// HabitationCalcNoOfTowers mirrors morg_generate_game_data.Habitation_Calc_No_of_Towers.
func HabitationCalcNoOfTowers(wallLength float64) int {
	if wallLength <= 0 {
		return 0
	}
	n := int(math.Round(wallLength * 8))
	if n < 2 {
		return 2
	}
	return n
}

// NextFreeID returns the next unused integer ID >= startID for a game-scoped table.
// Mirrors morg_generate_game_data.Get_Free_GOB_Id.
func NextFreeID(ctx context.Context, db DB, table string, gameID, startID int64) (int64, error) {
	allowed := map[string]bool{
		"characters":    true,
		"groups":        true,
		"habitations":   true,
		"estates":       true,
		"buildings":     true,
		"soldier_units": true,
		"maps":          true,
		"positions":     true,
	}
	if !allowed[table] {
		return 0, fmt.Errorf("unsupported table %q for NextFreeID", table)
	}
	var maxID int64
	if err := db.QueryRowContext(ctx,
		fmt.Sprintf(`SELECT COALESCE(MAX(id), 0) FROM %s WHERE game_id = ?`, table),
		gameID,
	).Scan(&maxID); err != nil {
		return 0, err
	}
	if maxID < startID {
		return startID, nil
	}
	return maxID + 1, nil
}

// InitializeGame creates a new playable game row and initializes its world map,
// areas, starter habitation, and starter estate from scenario reference tables.
func InitializeGame(ctx context.Context, db DB, opts InitGameOptions) (InitGameResult, error) {
	if opts.GameID <= 0 {
		return InitGameResult{}, fmt.Errorf("game_id must be positive")
	}
	if opts.ScenarioID <= 0 {
		opts.ScenarioID = 1
	}
	if opts.SetupPoints <= 0 {
		opts.SetupPoints = 100
	}
	if opts.MapWidth <= 0 {
		opts.MapWidth = 5
	}
	if opts.MapHeight <= 0 {
		opts.MapHeight = 5
	}
	if opts.StarterTownName == "" {
		opts.StarterTownName = "Crossroads"
	}
	if opts.StarterEstate == "" {
		opts.StarterEstate = "Greenfield"
	}
	if opts.Now.IsZero() {
		opts.Now = time.Now().UTC()
	}

	var startDay int
	err := db.QueryRowContext(ctx,
		`SELECT COALESCE(starting_day, 1) FROM scenarios WHERE id = ?`,
		opts.ScenarioID,
	).Scan(&startDay)
	if err != nil {
		return InitGameResult{}, fmt.Errorf("scenario #%d not found: %w", opts.ScenarioID, err)
	}
	if startDay <= 0 {
		startDay = 1
	}

	nowStr := opts.Now.UTC().Format("2006-01-02 15:04:05")
	realStart := opts.Now.UTC().Format("2006-01-02")

	if _, err := db.ExecContext(ctx,
		`INSERT INTO games (
			id, scenario_id, simulation_status_id, test_mode, real_date_start,
			scenario_date_start, current_module_date, current_module_date_updated,
			random_seed_used, last_production_module_date, accept_new_positions,
			setup_points, production_cycle, simulation_cycle, report_cycle, move_cycle,
			free_beginning_moves, move_line_cost, syntax_error_line_size, minimum_report_cost, minimum_move_cost,
			gamemaster_name, created_at, updated_at
		) VALUES (?, ?, 0, 0, ?, ?, ?, 1, 0, 0, 1, ?, 30, 1, 1, 1, 3, 0.05, 1.0, 0.50, 0.50, ?, ?, ?)`,
		opts.GameID, opts.ScenarioID, realStart, startDay, startDay, opts.SetupPoints, opts.GamemasterName, nowStr, nowStr,
	); err != nil {
		return InitGameResult{}, fmt.Errorf("insert game #%d: %w", opts.GameID, err)
	}

	res := InitGameResult{
		GameID:            opts.GameID,
		ScenarioID:        opts.ScenarioID,
		StartingModuleDay: startDay,
		MapID:             1,
	}

	// Create primary map.
	if _, err := db.ExecContext(ctx,
		`INSERT INTO maps (game_id, id, map_name, map_name_german, min_x, max_x, min_y, max_y, area_size)
		 VALUES (?, 1, 'Mainland', 'Festland', 1, ?, 1, ?, 100.0)`,
		opts.GameID, opts.MapWidth, opts.MapHeight,
	); err != nil {
		return res, fmt.Errorf("insert map: %w", err)
	}

	// Populate map areas (grassland terrain_type_id=2, fertility=1.0).
	for y := 1; y <= opts.MapHeight; y++ {
		for x := 1; x <= opts.MapWidth; x++ {
			if _, err := db.ExecContext(ctx,
				`INSERT INTO areas (game_id, map_id, x_coord_id, y_coord_id, terrain_type_id, fertility)
				 VALUES (?, 1, ?, ?, 2, 1.0)`,
				opts.GameID, x, y,
			); err != nil {
				return res, fmt.Errorf("insert area (%d,%d): %w", x, y, err)
			}
			res.AreasCreated++
		}
	}

	centerX := (opts.MapWidth + 1) / 2
	centerY := (opts.MapHeight + 1) / 2

	// Create starter habitation at map center.
	habSize := HabitationCalcSize(500)
	wallLen := HabitationCalcWallLength(habSize)
	towers := HabitationCalcNoOfTowers(wallLen)
	if _, err := db.ExecContext(ctx,
		`INSERT INTO habitations (game_id, id, habitation_name, creation_origin_id, map_id, x_coord_id, y_coord_id, size, wall_length, number_of_towers)
		 VALUES (?, 1, ?, 1, 1, ?, ?, ?, ?, ?)`,
		opts.GameID, opts.StarterTownName, centerX, centerY, habSize, wallLen, towers,
	); err != nil {
		return res, fmt.Errorf("insert starter habitation: %w", err)
	}
	res.HabitationID = 1

	// Create starter estate nearby.
	if _, err := db.ExecContext(ctx,
		`INSERT INTO estates (game_id, id, creation_origin_id, map_id, x_coord_id, y_coord_id, estate_name, tillage_type_id, size, number_of_villages)
		 VALUES (?, 1, 1, 1, ?, ?, ?, 1, 10.0, 2)`,
		opts.GameID, centerX, centerY, opts.StarterEstate,
	); err != nil {
		return res, fmt.Errorf("insert starter estate: %w", err)
	}
	res.EstateID = 1

	// Log game initialization.
	_, _ = db.ExecContext(ctx,
		`INSERT INTO simulation_logs (game_id, id, module_day, time_stamp, error, error_code, error_fixed, entry_text, procedure)
		 VALUES (?, 1, ?, ?, 0, 0, 0, ?, 'setup: InitializeGame')`,
		opts.GameID, startDay, nowStr, fmt.Sprintf("Initialized game #%d (scenario #%d, %dx%d map)", opts.GameID, opts.ScenarioID, opts.MapWidth, opts.MapHeight),
	)

	return res, nil
}

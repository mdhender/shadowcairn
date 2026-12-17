package commands

import (
	"context"
	"flag"
	"fmt"
	"path/filepath"

	"go.laravel.com/console"
	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/game/sim"
)

// SimulateDay runs one or more simulation days for a game (msim_main.Master_Process).
type SimulateDay struct {
	gameID     int64
	days       int
	seed       int64
	newBase    bool
	skipBackup bool
	skipReport bool
	backupDir  string
}

func (*SimulateDay) Name() string        { return "sim:day" }
func (*SimulateDay) Description() string { return "Simulate one or more game-world days for a game" }

func (cmd *SimulateDay) Flags(flags *flag.FlagSet) {
	flags.Int64Var(&cmd.gameID, "game", 10, "Game ID to simulate")
	flags.IntVar(&cmd.days, "days", 1, "Number of days to simulate")
	flags.Int64Var(&cmd.seed, "seed", 0, "Optional seed to use for every day instead of the derived day seeds")
	flags.BoolVar(&cmd.newBase, "new-base", false, "Replace the game's secret base seed before the first day")
	flags.BoolVar(&cmd.skipBackup, "no-backup", false, "Skip pre-day SQLite backup")
	flags.BoolVar(&cmd.skipReport, "no-reports", false, "Skip report generation")
	flags.StringVar(&cmd.backupDir, "backup-dir", filepath.Join("storage", "backups"), "Directory for pre-day SQLite backups")
}

func (cmd *SimulateDay) Run(ctx context.Context, c *console.Console) error {
	if cmd.days <= 0 {
		return fmt.Errorf("days must be at least 1")
	}
	sqlDB := db.From(ctx)
	for i := 0; i < cmd.days; i++ {
		res, err := sim.RunDay(ctx, sqlDB, sim.CycleOptions{
			GameID:             cmd.gameID,
			GenerateRandomSeed: cmd.newBase && i == 0,
			SeedOverride:       cmd.seed,
			BackupDir:          cmd.backupDir,
			SkipBackup:         cmd.skipBackup,
			SkipReports:        cmd.skipReport,
			Now:                date.Now(ctx),
		})
		if err != nil {
			return fmt.Errorf("simulate day %d/%d for game %d: %w", i+1, cmd.days, cmd.gameID, err)
		}
		c.Successf("Game %d simulated day %d (chars=%d, orders=%d, reports=%d).",
			res.GameID, res.ModuleDate, res.DayBegin.CharactersReset, res.Orders.Executed, res.ReportsGenerated)
	}
	return nil
}

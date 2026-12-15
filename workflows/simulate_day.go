package workflows

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/workflow"

	"app/game/orders"
	"app/game/sim"
)

// SimulateDay runs one game-world day as a durable, resumable workflow
// mirroring msim_main.Simulation_Cycle_Main.
type SimulateDay struct {
	GameID             int64  `json:"game_id"`
	GenerateRandomSeed bool   `json:"generate_random_seed"`
	SeedOverride       int64  `json:"seed_override"`
	BackupDir          string `json:"backup_dir"`
	SkipBackup         bool   `json:"skip_backup"`
	SkipReports        bool   `json:"skip_reports"`
}

func (SimulateDay) WorkflowName() string {
	return "sim.day"
}

func (w SimulateDay) Handle(run *workflow.Run) (sim.CycleResult, error) {
	var out sim.CycleResult
	out.GameID = w.GameID

	prep, err := run.Step("prepare", func(ctx context.Context) (sim.PrepareResult, error) {
		return sim.StepPrepare(ctx, db.From(ctx), sim.CycleOptions{
			GameID:             w.GameID,
			GenerateRandomSeed: w.GenerateRandomSeed,
			SeedOverride:       w.SeedOverride,
			BackupDir:          w.BackupDir,
			SkipBackup:         w.SkipBackup,
			Now:                date.Now(ctx),
		})
	})
	if err != nil {
		return out, err
	}
	out.ModuleDate = prep.ModuleDate
	out.RandomSeed = prep.RandomSeed
	out.BackupPath = prep.BackupPath

	compiled, err := run.Step("compile-moves", func(ctx context.Context) (int, error) {
		return sim.StepCompilePostponed(ctx, db.From(ctx), w.GameID, prep.ModuleDate, date.Now(ctx))
	})
	if err != nil {
		return out, err
	}
	out.PostponedCompiled = compiled

	dayBegin, err := run.Step("day-begin", func(ctx context.Context) (sim.DayBeginSummary, error) {
		return sim.StepDayBegin(ctx, db.From(ctx), w.GameID, prep.ModuleDate, date.Now(ctx))
	})
	if err != nil {
		return out, err
	}
	out.DayBegin = dayBegin

	ordSummary, err := run.Step("execute-orders", func(ctx context.Context) (orders.DayExecutionSummary, error) {
		return sim.StepExecuteOrders(ctx, db.From(ctx), w.GameID, prep.ModuleDate, date.Now(ctx), nil)
	})
	if err != nil {
		return out, err
	}
	out.Orders = ordSummary

	dayEnd, err := run.Step("day-end", func(ctx context.Context) (sim.DayEndSummary, error) {
		return sim.StepDayEnd(ctx, db.From(ctx), w.GameID, prep.ModuleDate, prep.RandomSeed, date.Now(ctx))
	})
	if err != nil {
		return out, err
	}
	out.DayEnd = dayEnd

	if !w.SkipReports {
		reps, err := run.Step("generate-reports", func(ctx context.Context) (int, error) {
			return sim.StepGenerateReports(ctx, db.From(ctx), w.GameID, prep.ModuleDate, date.Now(ctx), nil)
		})
		if err != nil {
			return out, err
		}
		out.ReportsGenerated = reps
	}

	if err := run.Do("finalize", func(ctx context.Context) error {
		return sim.StepFinalize(ctx, db.From(ctx), w.GameID, prep.ModuleDate, date.Now(ctx))
	}); err != nil {
		return out, err
	}

	return out, nil
}

func (w SimulateDay) Failed(ctx context.Context, err error) error {
	sqlDB := db.From(ctx)
	_ = sim.ReleaseGameLock(ctx, sqlDB, w.GameID)
	st, loadErr := sim.LoadGameStatus(ctx, sqlDB, w.GameID)
	day := 0
	if loadErr == nil {
		day = st.CurrentModuleDate
	}
	return sim.LogWarning(ctx, sqlDB, w.GameID, day, 1, "SimulateDay workflow failed: "+err.Error(), "workflows: SimulateDay.Failed", date.Now(ctx))
}

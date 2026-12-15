package commands

import (
	"context"
	"flag"
	"fmt"

	"go.laravel.com/console"
	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/game/setup"
)

// InitGame initializes a new game from scenario reference tables (morg_generate_game_data).
type InitGame struct {
	gameID     int64
	scenarioID int64
	gmName     string
	setupPts   float64
	width      int
	height     int
	town       string
	estate     string
}

func (*InitGame) Name() string        { return "game:init" }
func (*InitGame) Description() string { return "Initialize a new game world from scenario tables" }

func (cmd *InitGame) Flags(flags *flag.FlagSet) {
	flags.Int64Var(&cmd.gameID, "game", 0, "New Game ID")
	flags.Int64Var(&cmd.scenarioID, "scenario", 1, "Scenario ID")
	flags.StringVar(&cmd.gmName, "gm", "Gamemaster", "Gamemaster name")
	flags.Float64Var(&cmd.setupPts, "setup-points", 100, "Maximum setup points per position")
	flags.IntVar(&cmd.width, "width", 5, "Map width in areas")
	flags.IntVar(&cmd.height, "height", 5, "Map height in areas")
	flags.StringVar(&cmd.town, "town", "Crossroads", "Starter habitation name")
	flags.StringVar(&cmd.estate, "estate", "Greenfield", "Starter estate name")
}

func (cmd *InitGame) Run(ctx context.Context, c *console.Console) error {
	res, err := setup.InitializeGame(ctx, db.From(ctx), setup.InitGameOptions{
		GameID:          cmd.gameID,
		ScenarioID:      cmd.scenarioID,
		GamemasterName:  cmd.gmName,
		SetupPoints:     cmd.setupPts,
		MapWidth:        cmd.width,
		MapHeight:       cmd.height,
		StarterTownName: cmd.town,
		StarterEstate:   cmd.estate,
		Now:             date.Now(ctx),
	})
	if err != nil {
		return fmt.Errorf("init game: %w", err)
	}
	c.Successf("Initialized game #%d (scenario #%d, day %d, %d areas).",
		res.GameID, res.ScenarioID, res.StartingModuleDay, res.AreasCreated)
	return nil
}

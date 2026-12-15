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

// DownloadSetups imports submitted setup positions into a game (morg_download_setups).
type DownloadSetups struct {
	gameID int64
}

func (*DownloadSetups) Name() string        { return "setup:download" }
func (*DownloadSetups) Description() string { return "Import submitted setup positions into a game" }

func (cmd *DownloadSetups) Flags(flags *flag.FlagSet) {
	flags.Int64Var(&cmd.gameID, "game", 10, "Target Game ID")
}

func (cmd *DownloadSetups) Run(ctx context.Context, c *console.Console) error {
	results, err := setup.DownloadSubmittedForGame(ctx, db.From(ctx), cmd.gameID, date.Now(ctx))
	if err != nil {
		return fmt.Errorf("download setups for game %d: %w", cmd.gameID, err)
	}
	c.Successf("Imported %d setup position(s) into game #%d.", len(results), cmd.gameID)
	return nil
}

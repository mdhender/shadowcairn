// Command importgame loads one game's world, relation, and runtime rows
// (tkey_*, non-setup trel_*, tdta_*) from a bakdump SQLite export into the
// application's SQLite database, scoped by game_id.
//
//	go run ./legacy/importgame [-game 10] EXPORT.sqlite APP.sqlite
package main

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"os"

	_ "modernc.org/sqlite"
)

func main() {
	gameID := flag.Int64("game", 10, "game ID to import into")
	syncDate := flag.Bool("sync-date", true, "sync games.current_module_date from max simulation_logs.module_day")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: importgame [-game N] [-sync-date=true] EXPORT.sqlite APP.sqlite")
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() != 2 {
		flag.Usage()
		os.Exit(2)
	}
	if err := run(flag.Arg(0), flag.Arg(1), *gameID, *syncDate); err != nil {
		fmt.Fprintln(os.Stderr, "importgame:", err)
		os.Exit(1)
	}
}

func run(exportPath, appPath string, gameID int64, syncDate bool) error {
	src, err := sql.Open("sqlite", "file:"+exportPath+"?mode=ro")
	if err != nil {
		return fmt.Errorf("open export: %w", err)
	}
	defer src.Close()

	dst, err := sql.Open("sqlite", appPath)
	if err != nil {
		return fmt.Errorf("open app db: %w", err)
	}
	defer dst.Close()

	stats, err := importGame(context.Background(), src, dst, gameID, syncDate)
	if err != nil {
		return err
	}
	if stats.SyncedModuleDay > 0 {
		fmt.Printf("imported game %d: %d tables, %d rows (games.current_module_date = %d)\n", gameID, stats.Tables, stats.Rows, stats.SyncedModuleDay)
	} else {
		fmt.Printf("imported game %d: %d tables, %d rows\n", gameID, stats.Tables, stats.Rows)
	}
	return nil
}

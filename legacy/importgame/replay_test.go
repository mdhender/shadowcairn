package main

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/binary"
	"encoding/json"
	"flag"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	_ "modernc.org/sqlite"

	"app/database/seeders"
	"app/game/orders"
	"app/game/random"
	"app/game/sim"
	"app/tests"
)

var updateBaseline = flag.Bool("update-baseline", false, "rewrite testdata/busy_day_baseline.json from this run")

const (
	busyDayExport    = "../../data/myr_nm1_2004.sqlite"
	busyDayRules     = "../../data/myr_nm_2008.sqlite"
	busyDaySetup     = "../../data/myr_setup.sqlite"
	busyDayPositions = "../../channing/mysproj/Games/Game010/Positions"
	busyDayBaseline  = "testdata/busy_day_baseline.json"
	busyDayGame      = 10
	busyDayLastRun   = 140 // the backup was taken after module day 140 finished
	busyDaySeed      = 1   // legacy reset its random sequence with seed 1 on day 140
)

// busyDayResult holds category counts only, never player data. A discrepancy
// count above its baseline is a regression; one below is an improvement.
// Observations are logged when they change but never fail the test.
type busyDayResult struct {
	Discrepancies map[string]int `json:"discrepancies"`
	Observations  map[string]int `json:"observations"`
}

var statusNames = map[int]string{
	orders.StatusPending:        "pending",
	orders.StatusSystemError:    "system error",
	orders.StatusUserError:      "user error",
	orders.StatusRevoked:        "revoked",
	orders.StatusBegun:          "begun",
	orders.StatusUnsuccessful:   "unsuccessful",
	orders.StatusHalfSuccessful: "half successful",
	orders.StatusSuccessful:     "successful",
}

// TestBusyDayReplay replays module day 141 of game 10 from the January 2004
// backup with every order that legacy had run reset to pending, and compares
// each order's result with the status legacy archived for it. See
// docs/busy-day-replay.md for the starting state and how to read the baseline.
func TestBusyDayReplay(t *testing.T) {
	for _, path := range []string{busyDayExport, busyDayRules, busyDaySetup, busyDayPositions} {
		if _, err := os.Stat(path); os.IsNotExist(err) {
			t.Skipf("%s not present", path)
		}
	}
	if testing.Short() {
		t.Skip("busy-day replay skipped in -short mode")
	}

	client := tests.New(t)
	ctx := client.Context()
	dst := db.From(ctx)

	// The 2004 export lacks tfix_user_error_type, so the replay runs on the
	// app's 2008 rules tables rather than the rules of its own time.
	if err := seeders.SeedReferenceDataFrom(ctx, busyDayRules); err != nil {
		t.Fatalf("seed reference data: %v", err)
	}
	if err := seeders.SeedOrganisationFrom(ctx, busyDaySetup, busyDayGame, busyDayPositions); err != nil {
		t.Fatalf("seed organisation: %v", err)
	}
	src, err := sql.Open("sqlite", "file:"+busyDayExport+"?mode=ro")
	if err != nil {
		t.Fatal(err)
	}
	defer src.Close()
	if _, err := importGameTx(ctx, src, dst, busyDayGame, false); err != nil {
		t.Fatalf("import: %v", err)
	}

	legacy := readOrders(t, ctx, dst)
	prepareBusyDay(t, ctx, dst)

	res, err := sim.RunDay(ctx, dst, sim.CycleOptions{
		GameID:          busyDayGame,
		SeedOverride:    busyDaySeed,
		SkipBackup:      true,
		Now:             time.Date(2003, time.December, 16, 0, 0, 0, 0, time.UTC),
		RegisterActions: perLegacyDay(t, ctx),
	})
	if err != nil {
		t.Fatalf("RunDay: %v", err)
	}
	if res.ModuleDate != busyDayLastRun+1 {
		t.Fatalf("replayed module day %d, want %d", res.ModuleDate, busyDayLastRun+1)
	}

	got := categorize(t, ctx, dst, legacy, res)
	t.Logf("day %d: %d orders examined, %d executed, %d skipped on condition, %d unported, %d reports",
		res.ModuleDate, res.Orders.Examined, res.Orders.Executed, res.Orders.SkippedCondition,
		len(res.Orders.Unported), res.ReportsGenerated)

	if *updateBaseline {
		writeBaseline(t, got)
		return
	}
	compareBaseline(t, got, readBaseline(t))
}

// The time and freshness of the characters and soldier units that the
// replayed positions order, directly or through a group they lead.
const orderedStateQuery = `
	SELECT 'characters', id, COALESCE(time_left, 0), COALESCE(current_freshness, 1) FROM characters
	WHERE game_id = 10 AND (
	      ordering_game_position IN (SELECT position_id FROM scheduled_orders WHERE game_id = 10)
	   OR group_id IN (SELECT id FROM groups WHERE game_id = 10
	                   AND ordering_game_position IN (SELECT position_id FROM scheduled_orders WHERE game_id = 10)))
	UNION ALL
	SELECT 'soldier_units', id, COALESCE(time_left, 0), COALESCE(freshness, 1) FROM soldier_units
	WHERE game_id = 10 AND group_id IN (SELECT id FROM groups WHERE game_id = 10
	                   AND ordering_game_position IN (SELECT position_id FROM scheduled_orders WHERE game_id = 10))`

// legacyRunDayQuery gives the module day legacy last ran each order on: the
// day of its execution report. That is later than the order's own module day,
// the day it first came due, when legacy retried it for lack of time or it
// took several days.
const legacyRunDayQuery = `
	SELECT s.id, COALESCE(CAST(r.module_day AS INTEGER), s.module_day, 0)
	FROM scheduled_orders s
	LEFT JOIN reports r ON r.game_id = s.game_id AND r.id = s.execution_report_id
	WHERE s.game_id = 10`

type stateKey struct {
	table string
	id    int64
}

type executorState struct {
	timeLeft  float64
	freshness float64
}

// perLegacyDay registers the day's actions so that orders interact the way
// they did in legacy, which ran the archived orders over about 90 days, while
// the replay runs them all on one day (#102):
//
//   - Each legacy day keeps its own time and freshness for the ordering
//     positions' characters and soldier units, starting from day 141's day
//     begin. Orders legacy ran on the same day share them, so an executor can
//     run out of time as it did in legacy; orders from different days don't.
//     Health, places and group membership carry over, as real consequences.
//   - Each order draws from its own random sequence, seeded from the day's
//     seed and the order's ID. The port's draws never line up with legacy's,
//     so the shared sequence only made unrelated orders change whenever an
//     earlier one did. Production keeps legacy's single sequence.
func perLegacyDay(t *testing.T, ctx context.Context) func(*orders.Executor, *random.RNG) {
	return func(exec *orders.Executor, rng *random.RNG) {
		sim.RegisterAllActions(exec, rng)
		dayBegin := readOrderedState(t, ctx, exec.DB)
		runDay := readLegacyRunDays(t, ctx, exec.DB)
		saved := map[int]map[stateKey]executorState{}
		current := -1
		for code, act := range exec.Actions {
			exec.Actions[code] = func(ctx context.Context, env *orders.ExecEnv, args []orders.Value) orders.ActionResult {
				if day := runDay[env.Order.ID]; day != current {
					now := readOrderedState(t, ctx, env.Executor.DB)
					if current >= 0 {
						saved[current] = now
					}
					want, ok := saved[day]
					if !ok {
						want = dayBegin
					}
					if err := restoreState(ctx, env.Executor.DB, now, want); err != nil {
						return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
					}
					current = day
				}
				rng.Reset(float64(orderSeed(env.Order.ID)))
				return act(ctx, env, args)
			}
		}
	}
}

// orderSeed derives an order's seed from the replay's day seed and the order's
// ID, in legacy's range of 1 to 8640000.
func orderSeed(orderID int64) int64 {
	sum := sha256.Sum256(fmt.Appendf(nil, "%d/%d", busyDaySeed, orderID))
	return int64(binary.BigEndian.Uint64(sum[:8])%8640000) + 1
}

func restoreState(ctx context.Context, q orders.DBExecer, now, want map[stateKey]executorState) error {
	for k, w := range want {
		if n, ok := now[k]; ok && n == w {
			continue
		}
		column := "current_freshness"
		if k.table == "soldier_units" {
			column = "freshness"
		}
		if _, err := q.ExecContext(ctx,
			fmt.Sprintf(`UPDATE %s SET time_left = ?, %s = ? WHERE game_id = 10 AND id = ?`, k.table, column),
			w.timeLeft, w.freshness, k.id); err != nil {
			return err
		}
	}
	return nil
}

func readOrderedState(t *testing.T, ctx context.Context, q orders.DBExecer) map[stateKey]executorState {
	t.Helper()
	rows, err := q.QueryContext(ctx, orderedStateQuery)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	out := map[stateKey]executorState{}
	for rows.Next() {
		var k stateKey
		var v executorState
		if err := rows.Scan(&k.table, &k.id, &v.timeLeft, &v.freshness); err != nil {
			t.Fatal(err)
		}
		out[k] = v
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

func readLegacyRunDays(t *testing.T, ctx context.Context, q orders.DBExecer) map[int64]int {
	t.Helper()
	rows, err := q.QueryContext(ctx, legacyRunDayQuery)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	out := map[int64]int{}
	for rows.Next() {
		var id int64
		var day int
		if err := rows.Scan(&id, &day); err != nil {
			t.Fatal(err)
		}
		out[id] = day
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// prepareBusyDay turns the archived end-of-day-140 state into the start of
// day 141: positions 2 and 16, which played in 2003 but are missing from the
// 2008 setup data, get bare rows so day begin does not prune their orders;
// order lines move from legacy's stored form to the port's (see portLine);
// every order legacy had run becomes pending again; and the game resumes
// after day 140.
func prepareBusyDay(t *testing.T, ctx context.Context, dst *db.DB) {
	t.Helper()
	for _, q := range []string{
		`INSERT OR IGNORE INTO positions (id, game_id, name)
		 SELECT DISTINCT position_id, game_id, 'Position ' || position_id
		 FROM scheduled_orders WHERE game_id = ?`,
		`UPDATE scheduled_orders SET order_execution_status_id = 0, user_error_type_id = 0
		 WHERE game_id = ? AND order_execution_status_id <> 3`,
		`UPDATE games SET current_module_date = 140, current_module_date_updated = 1 WHERE id = ?`,
	} {
		if _, err := dst.ExecContext(ctx, q, busyDayGame); err != nil {
			t.Fatal(err)
		}
	}

	rows, err := dst.QueryContext(ctx, `
		SELECT id, COALESCE(order_line, ''), COALESCE(condition_line, '')
		FROM scheduled_orders WHERE game_id = ?`, busyDayGame)
	if err != nil {
		t.Fatal(err)
	}
	type lines struct {
		id               int64
		order, condition string
	}
	var all []lines
	for rows.Next() {
		var l lines
		if err := rows.Scan(&l.id, &l.order, &l.condition); err != nil {
			t.Fatal(err)
		}
		all = append(all, l)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	for _, l := range all {
		if _, err := dst.ExecContext(ctx, `
			UPDATE scheduled_orders SET order_line = ?, condition_line = ? WHERE game_id = ? AND id = ?`,
			portLine(l.order), portLine(l.condition), busyDayGame, l.id); err != nil {
			t.Fatal(err)
		}
	}
}

// portLine rewrites an order or condition line as legacy stored it, such as
// myr_MOVe('c#93012','4'), into the port's form, MOVe("c#93012","4"): it drops
// the myr_ prefix of Channing's routine names and turns strings delimited by
// single quotes, with ” for a quote (cs_STRING_DELIMITER in
// morg_player_order_compilation), into double-quoted ones.
func portLine(line string) string {
	line = strings.ReplaceAll(line, "myr_", "")
	var b strings.Builder
	inString := false
	for i := 0; i < len(line); i++ {
		switch {
		case line[i] != '\'':
			b.WriteByte(line[i])
		case inString && i+1 < len(line) && line[i+1] == '\'':
			b.WriteByte('\'')
			i++
		default:
			b.WriteByte('"')
			inString = !inString
		}
	}
	return b.String()
}

type legacyOrder struct {
	code   string
	status int
}

func readOrders(t *testing.T, ctx context.Context, dst *db.DB) map[int64]legacyOrder {
	t.Helper()
	rows, err := dst.QueryContext(ctx, `
		SELECT id, COALESCE(order_id, ''), COALESCE(order_execution_status_id, 0)
		FROM scheduled_orders WHERE game_id = ?`, busyDayGame)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	out := map[int64]legacyOrder{}
	for rows.Next() {
		var id int64
		var o legacyOrder
		if err := rows.Scan(&id, &o.code, &o.status); err != nil {
			t.Fatal(err)
		}
		out[id] = o
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

func categorize(t *testing.T, ctx context.Context, dst *db.DB, legacy map[int64]legacyOrder, res sim.CycleResult) busyDayResult {
	t.Helper()
	out := busyDayResult{Discrepancies: map[string]int{}, Observations: map[string]int{}}

	// RunDay deletes finished orders, so results come from the execution
	// summary; only orders that did not run are looked up afterwards.
	after := readOrders(t, ctx, dst)
	for id, o := range legacy {
		code, was := o.code, o.status
		result, ran := res.Orders.Results[id]
		left, kept := after[id]
		now := left.status
		switch {
		case ran && result.Status == was:
			out.Observations["orders matching their legacy status"]++
		case ran && result.Status == orders.StatusUserError:
			out.Discrepancies[fmt.Sprintf("order %s: legacy %s, port user error %d", code, statusNames[was], result.UserErrorCode)]++
		case ran:
			out.Discrepancies[fmt.Sprintf("order %s: legacy %s, port %s", code, statusNames[was], statusNames[result.Status])]++
		case was == orders.StatusRevoked && now == orders.StatusRevoked:
			out.Observations["orders revoked in legacy and not run"]++
		case !kept:
			out.Discrepancies[fmt.Sprintf("order %s: legacy %s, port deleted it unrun", code, statusNames[was])]++
		default:
			out.Discrepancies[fmt.Sprintf("order %s: legacy %s, port left it %s unrun", code, statusNames[was], statusNames[now])]++
		}
	}
	for _, u := range res.Orders.Unported {
		out.Discrepancies["unported order "+u.Code]++
	}

	countInto(t, ctx, dst, out.Discrepancies, `
		SELECT 'simulation log error: ' || COALESCE(procedure, '') || ' code ' || COALESCE(error_code, 0), COUNT(*)
		FROM simulation_logs WHERE game_id = ? AND module_day = ? AND error = 1 GROUP BY 1`,
		busyDayGame, res.ModuleDate)
	countInto(t, ctx, dst, out.Observations, `
		SELECT 'reports of type ' || report_type_id || ' on the replayed day', COUNT(*)
		FROM reports WHERE game_id = ? AND module_day = ? GROUP BY 1`,
		busyDayGame, res.ModuleDate)
	countInto(t, ctx, dst, out.Observations, `
		SELECT 'reports of type ' || report_type_id || ' on legacy day 140', COUNT(*)
		FROM reports WHERE game_id = ? AND module_day = ? GROUP BY 1`,
		busyDayGame, busyDayLastRun)
	return out
}

func countInto(t *testing.T, ctx context.Context, dst *db.DB, into map[string]int, query string, args ...any) {
	t.Helper()
	rows, err := dst.QueryContext(ctx, query, args...)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var key string
		var n int
		if err := rows.Scan(&key, &n); err != nil {
			t.Fatal(err)
		}
		into[key] += n
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
}

func compareBaseline(t *testing.T, got, want busyDayResult) {
	t.Helper()
	for _, key := range unionKeys(got.Discrepancies, want.Discrepancies) {
		g, w := got.Discrepancies[key], want.Discrepancies[key]
		switch {
		case g > w:
			t.Errorf("regression: %q: %d, baseline %d", key, g, w)
		case g < w:
			t.Logf("improvement: %q: %d, baseline %d", key, g, w)
		}
	}
	for _, key := range unionKeys(got.Observations, want.Observations) {
		if g, w := got.Observations[key], want.Observations[key]; g != w {
			t.Logf("changed: %q: %d, baseline %d", key, g, w)
		}
	}
	if !t.Failed() && !mapsEqual(got, want) {
		t.Log("rerun with -update-baseline to record these changes")
	}
}

func mapsEqual(a, b busyDayResult) bool {
	return maps.Equal(a.Discrepancies, b.Discrepancies) && maps.Equal(a.Observations, b.Observations)
}

func unionKeys(a, b map[string]int) []string {
	keys := slices.Collect(maps.Keys(a))
	for k := range b {
		if _, ok := a[k]; !ok {
			keys = append(keys, k)
		}
	}
	slices.Sort(keys)
	return keys
}

func readBaseline(t *testing.T) busyDayResult {
	t.Helper()
	data, err := os.ReadFile(busyDayBaseline)
	if err != nil {
		t.Fatalf("read baseline (create it with -update-baseline): %v", err)
	}
	var b busyDayResult
	if err := json.Unmarshal(data, &b); err != nil {
		t.Fatal(err)
	}
	return b
}

func writeBaseline(t *testing.T, b busyDayResult) {
	t.Helper()
	data, err := json.MarshalIndent(b, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(busyDayBaseline), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(busyDayBaseline, append(data, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Logf("wrote %s", busyDayBaseline)
}

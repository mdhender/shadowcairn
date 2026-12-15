package orders

import (
	"context"
	"fmt"
	"time"
)

// ReportTypeOrderCompilation matches tfix_report_type.id = 2 ("order compilation").
const ReportTypeOrderCompilation = 2

// SubmissionOutcome is the result of verifying, compiling, billing, and
// persisting a player's move submission.
type SubmissionOutcome struct {
	SubmissionID int64
	ReportID     int64
	Status       string // "compiled", "postponed", "rejected"
	Verify       VerifyResult
	Compiled     *Result
	Billed       bool
	BilledAmount float64
	NewBalance   float64
}

// CompileAndStore verifies a move's header, compiles it when ready (or records
// it as postponed/rejected), persists scheduled orders to scheduled_orders,
// stores the compilation report in reports and move_submissions, bills the
// account, and updates the position's move counters.
func CompileAndStore(
	ctx context.Context,
	db DBExecer,
	compiler *Compiler,
	rawMove string,
	mode VerifyMode,
	game GameInfo,
	pos PositionInfo,
	submitting AccountInfo,
	owner AccountInfo,
	now time.Time,
) (*SubmissionOutcome, error) {
	move, err := compiler.Catalog.ReadMove(rawMove)
	if err != nil {
		return nil, err
	}

	v := VerifyHeader(move.Header, mode, game, pos, submitting, owner, compiler.Calendar, now)
	nowStr := now.UTC().Format("2006-01-02 15:04:05")

	if !v.Allowed {
		res, err := db.ExecContext(ctx,
			`INSERT INTO move_submissions (game_id, position_id, account_id, status, compile_after_day, raw_move, rejection_reason, created_at, updated_at)
			 VALUES (?, ?, ?, 'rejected', 0, ?, ?, ?, ?)`,
			game.ID, pos.ID, submitting.ID, rawMove, v.Reason, nowStr, nowStr,
		)
		if err != nil {
			return nil, fmt.Errorf("insert rejected move submission: %w", err)
		}
		subID, _ := res.LastInsertId()
		return &SubmissionOutcome{
			SubmissionID: subID,
			Status:       "rejected",
			Verify:       v,
		}, nil
	}

	if v.CompileLater {
		res, err := db.ExecContext(ctx,
			`INSERT INTO move_submissions (game_id, position_id, account_id, status, compile_after_day, raw_move, rejection_reason, created_at, updated_at)
			 VALUES (?, ?, ?, 'postponed', ?, ?, ?, ?, ?)`,
			game.ID, pos.ID, submitting.ID, v.PostponeUntilDay, rawMove, v.Reason, nowStr, nowStr,
		)
		if err != nil {
			return nil, fmt.Errorf("insert postponed move submission: %w", err)
		}
		if v.LowBalance {
			_, _ = db.ExecContext(ctx, `UPDATE positions SET low_account_warning_sent = 1, updated_at = ? WHERE game_id = ? AND id = ?`, nowStr, game.ID, pos.ID)
		} else {
			_, _ = db.ExecContext(ctx, `UPDATE positions SET early_move_confirmed = 1, updated_at = ? WHERE game_id = ? AND id = ?`, nowStr, game.ID, pos.ID)
		}
		subID, _ := res.LastInsertId()
		return &SubmissionOutcome{
			SubmissionID: subID,
			Status:       "postponed",
			Verify:       v,
		}, nil
	}

	var nextOrderID int
	if err := db.QueryRowContext(ctx,
		`SELECT COALESCE(MAX(id), 0) + 1 FROM scheduled_orders WHERE game_id = ?`, game.ID,
	).Scan(&nextOrderID); err != nil {
		return nil, fmt.Errorf("next scheduled_orders id: %w", err)
	}

	compiled := compiler.Compile(move, Position{
		German:          pos.AlternativeLanguage,
		Today:           game.CurrentModuleDate,
		Urgent:          pos.DefaultOrderUrgency,
		Retries:         pos.DefaultRetries,
		SyntaxErrorSize: game.SyntaxErrorLineSize,
		FirstOrderID:    nextOrderID,
	})

	for _, o := range compiled.Orders {
		if _, err := db.ExecContext(ctx,
			`INSERT INTO scheduled_orders (
				id, game_id, position_id, order_id, order_execution_status_id, user_error_type_id,
				entry_date, module_day, retries_left, repeats_left, default_urgency, line_cost,
				condition_line, order_line, presentation_line, presentation_line_german,
				no_of_preparation_days, compile_on_2nd_pass, compilation_report_line_number, first_runtime_param_index
			) VALUES (?, ?, ?, ?, 0, 0, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 0, 0, ?, ?)`,
			o.ID, game.ID, pos.ID, o.Code,
			nowStr, o.Day, o.Retries, o.Repeats, o.Urgent, o.Cost,
			o.Condition, o.Order, o.Shown.English, o.Shown.German,
			o.Line, o.FirstRuntimeParam,
		); err != nil {
			return nil, fmt.Errorf("insert scheduled order #%d: %w", o.ID, err)
		}
	}

	reportEN := compiled.ReportText(false)
	reportDE := compiled.ReportText(true)

	var nextReportID int64
	if err := db.QueryRowContext(ctx,
		`SELECT COALESCE(MAX(id), 0) + 1 FROM reports WHERE game_id = ?`, game.ID,
	).Scan(&nextReportID); err != nil {
		return nil, fmt.Errorf("next report id: %w", err)
	}
	if _, err := db.ExecContext(ctx,
		`INSERT INTO reports (id, report_type_id, game_id, player_position_id, creation_date, public, module_day, text, text_german, non_proportional_font)
		 VALUES (?, ?, ?, ?, ?, 0, ?, ?, ?, 1)`,
		nextReportID, ReportTypeOrderCompilation, game.ID, pos.ID, nowStr, float64(game.CurrentModuleDate), reportEN, reportDE,
	); err != nil {
		return nil, fmt.Errorf("insert compilation report: %w", err)
	}

	billedAcct := submitting
	if v.HolidaySubstitute {
		billedAcct = owner
	}
	cost := MoveBillAmount(game, compiled.Billed)
	billed, newBalance, err := BillPosition(ctx, db, TxMoveCost, game, billedAcct, pos, cost, fmt.Sprintf("Move compiled on day %d", game.CurrentModuleDate))
	if err != nil {
		return nil, err
	}
	billedAmount := 0.0
	if billed {
		billedAmount = cost
	}

	subRes, err := db.ExecContext(ctx,
		`INSERT INTO move_submissions (
			game_id, position_id, account_id, status, compile_after_day, compiled_on_day,
			raw_move, order_count, syntax_errors, billed_orders, billed_amount,
			report_english, report_german, created_at, updated_at
		) VALUES (?, ?, ?, 'compiled', 0, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		game.ID, pos.ID, submitting.ID, game.CurrentModuleDate,
		rawMove, compiled.OrderCount, compiled.SyntaxErrors, compiled.Billed, billedAmount,
		reportEN, reportDE, nowStr, nowStr,
	)
	if err != nil {
		return nil, fmt.Errorf("insert compiled move submission: %w", err)
	}
	subID, _ := subRes.LastInsertId()

	if _, err := db.ExecContext(ctx,
		`UPDATE positions
		 SET moves_sent_in = moves_sent_in + 1,
		     last_move_game_date = ?,
		     hold_report_until_move_sent_in = 0,
		     early_move_confirmed = 0,
		     low_account_warning_sent = 0,
		     updated_at = ?
		 WHERE game_id = ? AND id = ?`,
		game.CurrentModuleDate, nowStr, game.ID, pos.ID,
	); err != nil {
		return nil, fmt.Errorf("update position counters: %w", err)
	}

	return &SubmissionOutcome{
		SubmissionID: subID,
		ReportID:     nextReportID,
		Status:       "compiled",
		Verify:       v,
		Compiled:     compiled,
		Billed:       billed,
		BilledAmount: billedAmount,
		NewBalance:   newBalance,
	}, nil
}

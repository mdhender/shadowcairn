package orders

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"strings"

	"app/game/random"
)

// Order execution statuses matching tfix_order_execution_status.
const (
	StatusPending        = 0 // pending first execution attempt
	StatusSystemError    = 1 // system error - no retries
	StatusUserError      = 2 // user error - attempt retries
	StatusRevoked        = 3 // order revoked
	StatusBegun          = 4 // execution begun - pending final execution day
	StatusUnsuccessful   = 5 // executed with negative result - attempt repeats
	StatusHalfSuccessful = 6 // executed with 50% positive result - attempt repeats
	StatusSuccessful     = 7 // executed with positive result - attempt repeats
)

// User error codes matching gci_EXE_USER_ERROR_*.
const (
	UserErrOther         = 0
	UserErrNotEnoughTime = 1
)

// Value is an evaluated runtime argument passed to an action or expression handler.
type Value struct {
	v value
}

func (val Value) IsNull() bool     { return val.v.missing() }
func (val Value) IsList() bool     { return val.v.kind == kindList }
func (val Value) String() string   { return val.v.concatText() }
func (val Value) Float64() float64 { return numberParam(val.v) }
func (val Value) Int64() int64     { return int64(math.RoundToEven(numberParam(val.v))) }
func (val Value) Bool() bool       { b, _ := val.v.toBool(); return b }

// ParseNumber returns the value as a number when VBA's IsNumeric accepts it.
func (val Value) ParseNumber() (float64, bool) { return toNumericParam(val.v) }

// ParseBool converts a number, True or False like VBA's CBool; ok is false for
// any other text.
func (val Value) ParseBool() (b bool, ok bool) {
	b, err := val.v.toBool()
	return b, err == nil
}
func (val Value) List() []Value {
	if val.v.kind != kindList {
		return nil
	}
	out := make([]Value, len(val.v.list))
	for i, item := range val.v.list {
		out[i] = Value{v: item}
	}
	return out
}

// BoolValue constructs a boolean runtime Value.
func BoolValue(b bool) Value { return Value{v: boolean(b)} }

// NumberValue constructs a numeric runtime Value.
func NumberValue(n float64) Value { return Value{v: number(n)} }

// StringValue constructs a string runtime Value.
func StringValue(s string) Value { return Value{v: text(s)} }

// NullValue constructs a null runtime Value.
func NullValue() Value { return Value{v: null} }

// ScheduledOrderRow represents one row from scheduled_orders being executed.
type ScheduledOrderRow struct {
	ID                     int64
	GameID                 int64
	PositionID             int64
	OrderCode              string
	Status                 int
	UserErrorCode          int
	ModuleDay              int
	RetriesLeft            int
	RepeatsLeft            int
	DefaultUrgency         bool
	ConditionLine          string
	OrderLine              string
	PreparationDays        float64
	FirstRuntimeParamIndex int
	FailuresNoTime         int
	ExecutionReportID      int64
	ExecutorType           int
	ExecutorID             int64
}

// Prepare implements morg_player_order_execution.Preparation_Days_Over: it
// adds today's days to the time the order has spent preparing, and returns
// that total and whether it reaches needed. An order that returns
// StatusBegun keeps the total for its next day.
func (o *ScheduledOrderRow) Prepare(today, needed float64) (float64, bool) {
	days := today
	if today > 0 {
		days += o.PreparationDays
		o.PreparationDays = days
	}
	return days, days >= needed
}

// ActionResult is returned by an action handler registered with Executor.
type ActionResult struct {
	Status        int
	UserErrorCode int
	ExecutorType  int
	ExecutorID    int64
	ReportID      int64
	Message       string
}

// ExecEnv gives action and expression handlers access to the current execution context.
type ExecEnv struct {
	Executor   *Executor
	Order      *ScheduledOrderRow
	PositionID int64
}

// ActionFunc executes one action order (e.g., MOV, REST, BUY).
// args contains the full argument list from the canonical order call;
// runtime arguments begin at env.Order.FirstRuntimeParamIndex.
type ActionFunc func(ctx context.Context, env *ExecEnv, args []Value) ActionResult

// ExprFunc evaluates one expression order (e.g., ORSU, HASI, INHA) during
// condition evaluation.
type ExprFunc func(ctx context.Context, env *ExecEnv, args []Value) (Value, error)

// UnportedOrder records an order whose action handler has not been ported yet.
type UnportedOrder struct {
	OrderID int64
	Code    string
	Message string
}

// DayExecutionSummary summarizes one day's order execution pass.
type DayExecutionSummary struct {
	Examined         int
	Executed         int
	SkippedCondition int
	Unported         []UnportedOrder
	Results          map[int64]ActionResult
}

// Executor parses and evaluates canonical conditions and orders stored in
// scheduled_orders, replacing legacy VBA Eval() in morg_player_order_execution.
type Executor struct {
	Catalog     *Catalog
	DB          DBExecer
	GameID      int64
	Day         int
	Actions     map[string]ActionFunc
	Expressions map[string]ExprFunc
	// RNG is the day's random sequence, for the checks actions share.
	RNG *random.RNG

	objectSlots map[string][]objectSlot // loaded on first use by resolveNames
}

// NewExecutor creates an Executor with built-in runtime expression handlers.
func NewExecutor(cat *Catalog, db DBExecer, gameID int64, day int) *Executor {
	return &Executor{
		Catalog:     cat,
		DB:          db,
		GameID:      gameID,
		Day:         day,
		Actions:     map[string]ActionFunc{},
		Expressions: defaultExpressions(),
	}
}

// Register registers an action handler for an order code (e.g. "MOV", "REST").
func (e *Executor) Register(code string, fn ActionFunc) {
	if e.Actions == nil {
		e.Actions = map[string]ActionFunc{}
	}
	e.Actions[strings.ToUpper(code)] = fn
}

// ExecuteDay loads all eligible scheduled_orders for GameID with module_day <= Day,
// ordered by execution_priority, module_day, id, evaluates each order's condition,
// dispatches to registered action handlers, applies retry/repeat rules, and
// persists updated execution state.
func (e *Executor) ExecuteDay(ctx context.Context) (*DayExecutionSummary, error) {
	rows, err := e.loadExecutableOrders(ctx)
	if err != nil {
		return nil, err
	}
	summary := &DayExecutionSummary{
		Examined: len(rows),
		Results:  map[int64]ActionResult{},
	}

	for i := range rows {
		ord := &rows[i]
		env := &ExecEnv{
			Executor:   e,
			Order:      ord,
			PositionID: ord.PositionID,
		}

		if strings.TrimSpace(ord.ConditionLine) != "" {
			ok, err := e.EvalCondition(ctx, env, ord.ConditionLine)
			if err != nil {
				// Legacy Is_Orders_Conditional_OK defaults to True on syntax error,
				// but for runtime errors we treat the condition as not satisfied.
				ok = false
			}
			if !ok {
				summary.SkippedCondition++
				continue
			}
		}

		// Each order's writes apply together with its new status. An order
		// that ends in a system error keeps none of its writes, but its status
		// is still recorded; the day's other orders are unaffected.
		var res ActionResult
		db := e.DB
		err := Atomically(ctx, db, func(tx DBExecer) error {
			e.DB = tx
			defer func() { e.DB = db }()
			res = e.executeSingle(ctx, env)
			if res.Status == StatusSystemError {
				return errDiscardOrder
			}
			return e.persistOrderResult(ctx, ord, res)
		})
		if err == errDiscardOrder {
			err = e.persistOrderResult(ctx, ord, res)
		}
		if err != nil {
			return summary, err
		}

		summary.Results[ord.ID] = res
		if res.Status == StatusSystemError && strings.Contains(res.Message, "not yet available") {
			summary.Unported = append(summary.Unported, UnportedOrder{
				OrderID: ord.ID,
				Code:    ord.OrderCode,
				Message: res.Message,
			})
		} else {
			summary.Executed++
		}
	}

	return summary, nil
}

// EvalCondition parses and evaluates a canonical condition expression (e.g.
// `HASI("c#123", 124) = 0 And ORSU(1)`).
func (e *Executor) EvalCondition(ctx context.Context, env *ExecEnv, condText string) (bool, error) {
	p, err := newParser(e.Catalog, false, condText)
	if err != nil {
		return false, err
	}
	n, err := p.parse(0, len(p.toks))
	if err != nil {
		return false, err
	}
	v, err := e.evalNode(ctx, env, n)
	if err != nil {
		return false, err
	}
	return v.toBool()
}

func (e *Executor) executeSingle(ctx context.Context, env *ExecEnv) ActionResult {
	p, err := newParser(e.Catalog, false, env.Order.OrderLine)
	if err != nil {
		return ActionResult{Status: StatusSystemError, Message: fmt.Sprintf("parse order %q: %v", env.Order.OrderLine, err)}
	}
	n, err := p.parse(0, len(p.toks))
	if err != nil {
		return ActionResult{Status: StatusSystemError, Message: fmt.Sprintf("parse order %q: %v", env.Order.OrderLine, err)}
	}
	c, ok := n.(*call)
	if !ok {
		return ActionResult{Status: StatusSystemError, Message: fmt.Sprintf("order line %q is not an order call", env.Order.OrderLine)}
	}

	code := strings.ToUpper(c.order.Code)
	fn, registered := e.Actions[code]
	if !registered {
		return ActionResult{
			Status:  StatusSystemError,
			Message: fmt.Sprintf("order %s (%s) is not yet available", code, c.order.Name),
		}
	}

	args := make([]Value, len(c.args))
	for i, argNode := range c.args {
		v, err := e.evalNode(ctx, env, argNode)
		if err != nil {
			return ActionResult{Status: StatusSystemError, Message: fmt.Sprintf("evaluate arg %d of %s: %v", i, code, err)}
		}
		args[i] = Value{v: v}
	}
	if err := e.resolveNames(ctx, env, code, args); err != nil {
		return ActionResult{Status: StatusSystemError, Message: fmt.Sprintf("resolve names for %s: %v", code, err)}
	}

	res := fn(ctx, env, args)
	if res.Status < StatusSystemError || res.Status > StatusSuccessful {
		res.Status = StatusSystemError
	}
	return res
}

func (e *Executor) evalNode(ctx context.Context, env *ExecEnv, n node) (value, error) {
	switch n := n.(type) {
	case lit:
		return n.v, nil
	case unaryOp:
		x, err := e.evalNode(ctx, env, n.x)
		if err != nil {
			return x, err
		}
		if n.op == "Not" {
			return not(x)
		}
		return negate(x)
	case binaryOp:
		x, err := e.evalNode(ctx, env, n.x)
		if err != nil {
			return x, err
		}
		y, err := e.evalNode(ctx, env, n.y)
		if err != nil {
			return y, err
		}
		return binary(n.op, x, y)
	case *call:
		args := make([]Value, len(n.args))
		for i, a := range n.args {
			v, err := e.evalNode(ctx, env, a)
			if err != nil {
				return v, err
			}
			args[i] = Value{v: v}
		}
		if n.order.Code == codeList {
			list := make([]value, len(args))
			for i, a := range args {
				list[i] = a.v
			}
			return value{kind: kindList, list: list}, nil
		}
		fn, ok := e.Expressions[strings.ToUpper(n.order.Code)]
		if !ok {
			return falseVal, fmt.Errorf("expression %s is not yet available", n.order.Code)
		}
		out, err := fn(ctx, env, args)
		return out.v, err
	}
	return value{}, fmt.Errorf("unexpected AST node %T", n)
}

func (e *Executor) loadExecutableOrders(ctx context.Context) ([]ScheduledOrderRow, error) {
	// Matches legacy Execute_Orders_SQL_string + Create_Order_Executable_SQL.
	const q = `
		SELECT s.id, s.game_id, COALESCE(s.position_id, 0), COALESCE(s.order_id, ''),
		       COALESCE(s.order_execution_status_id, 0), COALESCE(s.user_error_type_id, 0),
		       COALESCE(s.module_day, 0), COALESCE(s.retries_left, 0), COALESCE(s.repeats_left, 0),
		       COALESCE(s.default_urgency, 0), COALESCE(s.condition_line, ''), COALESCE(s.order_line, ''),
		       COALESCE(s.no_of_preparation_days, 0), COALESCE(s.first_runtime_param_index, 0),
		       COALESCE(s.failures_no_time, 0), COALESCE(s.execution_report_id, 0),
		       COALESCE(s.executing_game_object_type_id, 0), COALESCE(s.executing_game_object_id, 0)
		FROM scheduled_orders s
		LEFT JOIN orders o ON o.id = s.order_id
		WHERE s.game_id = ?
		  AND COALESCE(s.module_day, 0) <= ?
		  AND (
		      COALESCE(s.order_execution_status_id, 0) = 0
		      OR COALESCE(s.order_execution_status_id, 0) = 4
		      OR (COALESCE(s.order_execution_status_id, 0) = 3 AND s.order_id IN ('EXDU', 'EXID'))
		      OR (COALESCE(s.order_execution_status_id, 0) = 2 AND COALESCE(s.retries_left, 0) > 0)
		      OR (COALESCE(s.order_execution_status_id, 0) IN (5, 6, 7) AND COALESCE(s.repeats_left, 0) > 0)
		  )
		ORDER BY COALESCE(o.execution_priority, 0), COALESCE(s.module_day, 0), s.id`

	rows, err := e.DB.QueryContext(ctx, q, e.GameID, e.Day)
	if err != nil {
		return nil, fmt.Errorf("load executable orders: %w", err)
	}
	defer rows.Close()

	var out []ScheduledOrderRow
	for rows.Next() {
		var r ScheduledOrderRow
		if err := rows.Scan(
			&r.ID, &r.GameID, &r.PositionID, &r.OrderCode,
			&r.Status, &r.UserErrorCode,
			&r.ModuleDay, &r.RetriesLeft, &r.RepeatsLeft,
			&r.DefaultUrgency, &r.ConditionLine, &r.OrderLine,
			&r.PreparationDays, &r.FirstRuntimeParamIndex,
			&r.FailuresNoTime, &r.ExecutionReportID,
			&r.ExecutorType, &r.ExecutorID,
		); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (e *Executor) persistOrderResult(ctx context.Context, ord *ScheduledOrderRow, res ActionResult) error {
	retries := ord.RetriesLeft
	repeats := ord.RepeatsLeft
	failuresNoTime := ord.FailuresNoTime
	userErr := ord.UserErrorCode
	prepDays := ord.PreparationDays

	switch res.Status {
	case StatusUserError:
		userErr = res.UserErrorCode
		retries = max(0, retries-1)
		if res.UserErrorCode == UserErrNotEnoughTime {
			failuresNoTime++
			retries = max(retries, 1) // legacy Dec 2003 rule
		}
	case StatusUnsuccessful, StatusHalfSuccessful, StatusSuccessful:
		repeats = max(0, repeats-1)
	}
	if res.Status != StatusBegun {
		prepDays = 0
	}

	execType := ord.ExecutorType
	execID := ord.ExecutorID
	if res.ExecutorType > 0 && res.ExecutorID > 0 {
		execType = res.ExecutorType
		execID = res.ExecutorID
	}
	reportID := ord.ExecutionReportID
	if res.ReportID > 0 {
		reportID = res.ReportID
	}

	_, err := e.DB.ExecContext(ctx, `
		UPDATE scheduled_orders
		SET order_execution_status_id = ?,
		    user_error_type_id = ?,
		    retries_left = ?,
		    repeats_left = ?,
		    failures_no_time = ?,
		    no_of_preparation_days = ?,
		    executing_game_object_type_id = ?,
		    executing_game_object_id = ?,
		    execution_report_id = ?
		WHERE game_id = ? AND id = ?`,
		res.Status, userErr, retries, repeats, failuresNoTime, prepDays,
		execType, execID, nullableID(reportID),
		ord.GameID, ord.ID,
	)
	return err
}

// errDiscardOrder rolls back the writes of an order that ended in a system error.
var errDiscardOrder = errors.New("discard order writes")

// Atomically runs fn so that all of its writes through the DBExecer it is
// given apply, or none do. On a connection pool (a *sql.DB, or the framework's
// *db.DB outside a transaction, through its Pool) it runs fn in a new
// transaction; on anything else, such as a *sql.Tx, it runs fn in a savepoint.
func Atomically(ctx context.Context, db DBExecer, fn func(DBExecer) error) error {
	type pooled interface {
		Pool() *sql.DB
		InTransaction() bool
	}
	var pool interface {
		BeginTx(context.Context, *sql.TxOptions) (*sql.Tx, error)
	}
	switch d := db.(type) {
	case *sql.DB:
		pool = d
	case pooled:
		if !d.InTransaction() {
			pool = d.Pool()
		}
	}

	if pool != nil {
		tx, err := pool.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		if err := fn(tx); err != nil {
			if rollbackErr := tx.Rollback(); rollbackErr != nil {
				return errors.Join(err, rollbackErr)
			}
			return err
		}
		return tx.Commit()
	}

	if _, err := db.ExecContext(ctx, `SAVEPOINT atomically`); err != nil {
		return err
	}
	if err := fn(db); err != nil {
		_, rollbackErr := db.ExecContext(ctx, `ROLLBACK TO atomically`)
		_, releaseErr := db.ExecContext(ctx, `RELEASE atomically`)
		if rollbackErr != nil || releaseErr != nil {
			return errors.Join(err, rollbackErr, releaseErr)
		}
		return err
	}
	_, err := db.ExecContext(ctx, `RELEASE atomically`)
	return err
}

func nullableID(id int64) any {
	if id <= 0 {
		return sql.NullInt64{}
	}
	return id
}

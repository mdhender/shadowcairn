package orders

import (
	"context"
	"database/sql"
	"fmt"
	"math"
	"strings"
	"time"

	"app/game/calendar"
)

// Transaction types matching legacy gci_KONTOBEWEGUNGSTYP_* constants.
const (
	TxNone             = 0
	TxPayment          = 1
	TxMoveCost         = 2
	TxReportCost       = 3
	TxGamemasterAction = 4
	TxOtherCosts       = 5
	TxBonus            = 6
)

// VerifyMode controls whether legacy plaintext header credentials are checked.
type VerifyMode int

const (
	// VerifyLegacyHeader enforces legacy begin_Mys name and password checks
	// (for email or raw move-file intake).
	VerifyLegacyHeader VerifyMode = iota
	// VerifyWebAuthenticated trusts the framework session and position policy,
	// bypassing legacy plaintext header password/name verification while still
	// checking game/position/account rules, compile-later dates, and balance.
	VerifyWebAuthenticated
)

// GameInfo holds the game settings read during move verification and billing.
type GameInfo struct {
	ID                  int64
	CurrentModuleDate   int
	ScenarioDateStart   int
	MoveCycle           int
	TestMode            bool
	FreeBeginningMoves  int
	MoveLineCost        float64
	SyntaxErrorLineSize float64
	MinimumMoveCost     float64
}

// AccountInfo holds the player account fields read during verification and billing.
type AccountInfo struct {
	ID                     int64
	LoginName              string
	FirstName              string
	LastName               string
	HeaderPassword         string
	IsTestPlayer           bool
	Balance                float64
	CreditLimit            float64
	AllowHolidaySubstitute bool
	HolidayStart           string // YYYY-MM-DD, optional
	HolidayEnd             string // YYYY-MM-DD, optional
}

// PositionInfo holds the position settings read during verification and billing.
type PositionInfo struct {
	ID                         int64
	GameID                     int64
	AccountID                  int64
	HolidaySubstituteAccountID int64
	FreeMode                   bool
	AlternativeLanguage        bool
	DefaultRetries             int
	DefaultOrderUrgency        bool
	MovesSentIn                int
	LastMoveGameDate           int
	LowAccountWarningSent      bool
	EarlyMoveConfirmed         bool
}

// VerifyResult reports the outcome of verifying a move header.
type VerifyResult struct {
	Allowed           bool
	HolidaySubstitute bool
	BilledAccountID   int64
	CompileLater      bool
	PostponeUntilDay  int
	LowBalance        bool
	Reason            string
}

// AccountCanPlayPosition mirrors legacy morg_player_accounting.Account_Can_Play_Position.
// ownerAccount is the account that owns pos; submittingAccountID is the account
// sending the move.
func AccountCanPlayPosition(pos PositionInfo, ownerAccount AccountInfo, submittingAccountID int64, now time.Time) (allowed bool, holidaySub bool, reason string) {
	if pos.ID <= 0 {
		return false, false, "invalid position number"
	}
	if submittingAccountID <= 0 {
		return false, false, "invalid account number"
	}
	if submittingAccountID == pos.AccountID {
		return true, false, ""
	}
	subID, deactivated := holidaySubstitutePlayer(ownerAccount, pos, now)
	if subID > 0 && submittingAccountID == subID {
		return true, true, ""
	}
	if deactivated {
		return false, false, fmt.Sprintf("holiday substitute for account #%d is not currently active for position #%d", submittingAccountID, pos.ID)
	}
	return false, false, fmt.Sprintf("account #%d is not allowed to play position #%d", submittingAccountID, pos.ID)
}

func holidaySubstitutePlayer(owner AccountInfo, pos PositionInfo, now time.Time) (int64, bool) {
	if pos.HolidaySubstituteAccountID <= 0 {
		return 0, false
	}
	if owner.AllowHolidaySubstitute {
		return pos.HolidaySubstituteAccountID, false
	}
	today := now.UTC().Format("2006-01-02")
	if owner.HolidayStart != "" && owner.HolidayEnd != "" && today >= owner.HolidayStart && today <= owner.HolidayEnd {
		return pos.HolidaySubstituteAccountID, false
	}
	return 0, true
}

// AccountLevelOK mirrors legacy morg_player_accounting.Account_Level_OK.
func AccountLevelOK(acct AccountInfo) bool {
	return acct.Balance >= acct.CreditLimit
}

// IsFreeMove mirrors legacy morg_player_accounting.Is_Free_Move.
func IsFreeMove(game GameInfo, billedAcct AccountInfo, pos PositionInfo, countFreeBeginning bool) bool {
	if game.TestMode || billedAcct.IsTestPlayer || pos.FreeMode {
		return true
	}
	if countFreeBeginning && pos.MovesSentIn < game.FreeBeginningMoves {
		return true
	}
	return false
}

// IsFreeReport mirrors legacy morg_player_accounting.Is_Free_Report.
func IsFreeReport(game GameInfo, billedAcct AccountInfo, pos PositionInfo) bool {
	if game.TestMode || billedAcct.IsTestPlayer || pos.FreeMode {
		return true
	}
	return pos.MovesSentIn <= game.FreeBeginningMoves
}

// MoveBillAmount computes the currency cost of a compiled move, matching
// legacy Compile_Moves: max(billedOrders * move_line_cost, minimum_move_cost).
func MoveBillAmount(game GameInfo, billedOrders float64) float64 {
	cost := billedOrders * game.MoveLineCost
	if cost < game.MinimumMoveCost {
		cost = game.MinimumMoveCost
	}
	return math.Round(cost*100) / 100
}

// VerifyHeader checks a move's begin_Mys header against the game, position,
// submitting account, and owner account. It mirrors Get_Compiling_Player and
// Check_Account_during_Compilation.
func VerifyHeader(h Header, mode VerifyMode, game GameInfo, pos PositionInfo, submitting AccountInfo, owner AccountInfo, cal calendar.Calendar, now time.Time) VerifyResult {
	if submitting.ID <= 0 {
		return VerifyResult{Reason: fmt.Sprintf("account #%d does not exist", h.Account)}
	}
	if game.ID <= 0 {
		return VerifyResult{Reason: fmt.Sprintf("invalid game #%d", h.Game)}
	}
	if h.Game != 0 && int64(h.Game) != game.ID {
		return VerifyResult{Reason: fmt.Sprintf("move targets game #%d, expected game #%d", h.Game, game.ID)}
	}
	if pos.ID <= 0 || (h.Position != 0 && int64(h.Position) != pos.ID) {
		return VerifyResult{Reason: fmt.Sprintf("position #%d does not exist in game #%d", h.Position, game.ID)}
	}

	if mode == VerifyLegacyHeader {
		if !matchesAccountName(h.Name, submitting) {
			return VerifyResult{Reason: fmt.Sprintf("header name %q does not match account #%d", h.Name, submitting.ID)}
		}
		if strings.TrimSpace(h.Password) == "" {
			return VerifyResult{Reason: fmt.Sprintf("empty password for account #%d", submitting.ID)}
		}
		if !strings.EqualFold(strings.TrimSpace(h.Password), strings.TrimSpace(submitting.HeaderPassword)) {
			return VerifyResult{Reason: fmt.Sprintf("incorrect password for account #%d", submitting.ID)}
		}
	}

	allowed, holidaySub, reason := AccountCanPlayPosition(pos, owner, submitting.ID, now)
	if !allowed {
		return VerifyResult{Reason: reason}
	}

	billedAcct := submitting
	if holidaySub {
		billedAcct = owner
	}
	res := VerifyResult{
		Allowed:           true,
		HolidaySubstitute: holidaySub,
		BilledAccountID:   billedAcct.ID,
	}

	compileDay := resolveCompileDay(h, game, pos, cal)
	minNextMoveDay := pos.LastMoveGameDate + game.MoveCycle
	if game.CurrentModuleDate < compileDay || (pos.MovesSentIn > 0 && game.CurrentModuleDate < minNextMoveDay) {
		res.CompileLater = true
		res.PostponeUntilDay = max(compileDay, minNextMoveDay)
		return res
	}

	if !IsFreeMove(game, billedAcct, pos, true) && !AccountLevelOK(billedAcct) {
		res.CompileLater = true
		res.LowBalance = true
		res.PostponeUntilDay = game.CurrentModuleDate + 1
		res.Reason = fmt.Sprintf("balance %.2f is below credit limit %.2f", billedAcct.Balance, billedAcct.CreditLimit)
		return res
	}

	return res
}

func matchesAccountName(headerName string, acct AccountInfo) bool {
	got := strings.ToUpper(strings.TrimSpace(headerName))
	if got == "" {
		return false
	}
	first := strings.ToUpper(strings.TrimSpace(acct.FirstName))
	last := strings.ToUpper(strings.TrimSpace(acct.LastName))
	login := strings.ToUpper(strings.TrimSpace(acct.LoginName))
	candidates := []string{
		first,
		last,
		strings.TrimSpace(first + " " + last),
		strings.TrimSpace(last + ", " + first),
		login,
	}
	for _, c := range candidates {
		if c != "" && got == c {
			return true
		}
	}
	return false
}

func resolveCompileDay(h Header, game GameInfo, pos PositionInfo, cal calendar.Calendar) int {
	if h.CompileOn != "" {
		if d, err := cal.Parse(h.CompileOn); err == nil && d > 0 {
			return d
		}
	}
	if h.CompileAfter > 0 {
		if pos.MovesSentIn > 0 {
			return h.CompileAfter + pos.LastMoveGameDate + game.MoveCycle
		}
		return h.CompileAfter + game.ScenarioDateStart
	}
	return game.CurrentModuleDate
}

// DBExecer is the minimal database interface needed to bill accounts and
// persist compiled orders without importing the web framework.
type DBExecer interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

// BillPosition mirrors legacy morg_player_accounting.Bill_Position and Change_Account.
// Charges (TxMoveCost, TxReportCost, TxGamemasterAction, TxOtherCosts) are negated
// unless the move/report is free; credits (TxPayment, TxBonus) are positive.
func BillPosition(ctx context.Context, db DBExecer, txType int, game GameInfo, billedAcct AccountInfo, pos PositionInfo, amount float64, remark string) (billed bool, newBalance float64, err error) {
	var free bool
	switch txType {
	case TxMoveCost, TxGamemasterAction:
		free = IsFreeMove(game, billedAcct, pos, true)
	case TxReportCost:
		free = IsFreeReport(game, billedAcct, pos)
	case TxOtherCosts:
		free = IsFreeReport(game, billedAcct, pos) || IsFreeMove(game, billedAcct, pos, true)
	}

	signed := math.Abs(amount)
	switch txType {
	case TxMoveCost, TxReportCost, TxGamemasterAction, TxOtherCosts:
		signed = -signed
	}

	if free && signed <= 0 {
		return false, billedAcct.Balance, nil
	}

	newBalance = math.Round((billedAcct.Balance+signed)*100) / 100
	nowStr := time.Now().UTC().Format("2006-01-02 15:04:05")
	if _, err := db.ExecContext(ctx,
		`UPDATE accounts SET balance = ?, updated_at = ? WHERE id = ?`,
		newBalance, nowStr, billedAcct.ID,
	); err != nil {
		return false, billedAcct.Balance, fmt.Errorf("update account balance: %w", err)
	}
	if _, err := db.ExecContext(ctx,
		`INSERT INTO account_transactions (account_id, game_id, position_id, transaction_type, amount, new_balance, remark, reported, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, 0, ?, ?)`,
		billedAcct.ID, game.ID, pos.ID, txType, signed, newBalance, remark, nowStr, nowStr,
	); err != nil {
		return false, billedAcct.Balance, fmt.Errorf("insert account transaction: %w", err)
	}
	return true, newBalance, nil
}

// TransactionTypeName returns the English or German label for a legacy
// gci_KONTOBEWEGUNGSTYP_* transaction type.
func TransactionTypeName(txType int, german bool) string {
	if german {
		switch txType {
		case TxPayment:
			return "Einzahlung"
		case TxMoveCost:
			return "Zugkosten"
		case TxReportCost:
			return "Auswertungskosten"
		case TxGamemasterAction:
			return "Spielleiteraktion"
		case TxOtherCosts:
			return "Sonstige Kosten"
		case TxBonus:
			return "Bonus"
		default:
			return "Buchung"
		}
	}
	switch txType {
	case TxPayment:
		return "Payment"
	case TxMoveCost:
		return "Move cost"
	case TxReportCost:
		return "Report cost"
	case TxGamemasterAction:
		return "Gamemaster action"
	case TxOtherCosts:
		return "Other costs"
	case TxBonus:
		return "Bonus"
	default:
		return "Transaction"
	}
}

// ChangeAccount mirrors legacy morg_player_accounting.Change_Account. It applies
// signedAmount directly to the account balance and appends an account_transactions
// ledger row. gameID and positionID may be 0 when the entry is not tied to a
// specific game/position.
func ChangeAccount(ctx context.Context, db DBExecer, accountID int64, txType int, signedAmount float64, remark string, gameID, positionID int64) (float64, error) {
	var curBalance float64
	if err := db.QueryRowContext(ctx, `SELECT balance FROM accounts WHERE id = ?`, accountID).Scan(&curBalance); err != nil {
		return 0, fmt.Errorf("load account #%d balance: %w", accountID, err)
	}
	newBalance := math.Round((curBalance+signedAmount)*100) / 100
	nowStr := time.Now().UTC().Format("2006-01-02 15:04:05")
	if _, err := db.ExecContext(ctx,
		`UPDATE accounts SET balance = ?, updated_at = ? WHERE id = ?`,
		newBalance, nowStr, accountID,
	); err != nil {
		return curBalance, fmt.Errorf("update account balance: %w", err)
	}

	var gVal, pVal any
	if gameID > 0 {
		gVal = gameID
	}
	if positionID > 0 {
		pVal = positionID
	}
	if _, err := db.ExecContext(ctx,
		`INSERT INTO account_transactions (account_id, game_id, position_id, transaction_type, amount, new_balance, remark, reported, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, 0, ?, ?)`,
		accountID, gVal, pVal, txType, signedAmount, newBalance, remark, nowStr, nowStr,
	); err != nil {
		return curBalance, fmt.Errorf("insert account transaction: %w", err)
	}
	return newBalance, nil
}

// CheckAccountDuringReportGeneration mirrors legacy
// morg_player_accounting.Check_Account_during_Report_Generation.
func CheckAccountDuringReportGeneration(ctx context.Context, db DBExecer, acct AccountInfo, pos PositionInfo) (bool, error) {
	if AccountLevelOK(acct) {
		if pos.LowAccountWarningSent {
			if err := ClearLowAccountWarning(ctx, db, pos.GameID, pos.ID); err != nil {
				return true, err
			}
		}
		return true, nil
	}
	if !pos.LowAccountWarningSent {
		if _, err := db.ExecContext(ctx,
			`UPDATE positions SET low_account_warning_sent = 1 WHERE game_id = ? AND id = ?`,
			pos.GameID, pos.ID,
		); err != nil {
			return false, fmt.Errorf("flag low account warning: %w", err)
		}
	}
	return false, nil
}

// ClearLowAccountWarning mirrors Clear_Flag_Low_Account_Warning_Sent.
func ClearLowAccountWarning(ctx context.Context, db DBExecer, gameID, positionID int64) error {
	_, err := db.ExecContext(ctx,
		`UPDATE positions SET low_account_warning_sent = 0 WHERE game_id = ? AND id = ?`,
		gameID, positionID,
	)
	return err
}

// AccountReportText mirrors legacy morg_player_accounting.Account_Report_Text,
// returning a bilingual summary of the account balance, credit limit, and
// unreported transactions for the given position.
func AccountReportText(ctx context.Context, db DBExecer, acct AccountInfo, pos PositionInfo, german bool, markReported bool) (string, error) {
	rows, err := db.QueryContext(ctx,
		`SELECT transaction_type, amount, new_balance, COALESCE(remark, ''), COALESCE(created_at, '')
		 FROM account_transactions
		 WHERE account_id = ? AND reported = 0 AND (position_id = ? OR position_id IS NULL)
		 ORDER BY id DESC`,
		acct.ID, pos.ID,
	)
	if err != nil {
		return "", fmt.Errorf("query unreported transactions: %w", err)
	}
	defer rows.Close()

	var lines []string
	for rows.Next() {
		var txType int
		var amount, newBal float64
		var remark, createdAt string
		if err := rows.Scan(&txType, &amount, &newBal, &remark, &createdAt); err != nil {
			return "", fmt.Errorf("scan transaction: %w", err)
		}
		label := TransactionTypeName(txType, german)
		datePart := createdAt
		if len(datePart) > 10 {
			datePart = datePart[:10]
		}
		line := fmt.Sprintf("  %s | %-18s | %8.2f | %8.2f | %s", datePart, label, amount, newBal, remark)
		lines = append(lines, line)
	}
	if err := rows.Err(); err != nil {
		return "", err
	}

	var b strings.Builder
	if german {
		fmt.Fprintf(&b, "Kontostand für Konto #%d (Spiel %d, Position #%d): %.2f (Kreditrahmen: %.2f)\n",
			acct.ID, pos.GameID, pos.ID, acct.Balance, acct.CreditLimit)
		if len(lines) == 0 {
			b.WriteString("  - keine Umsätze -\n")
		} else {
			for _, l := range lines {
				b.WriteString(l + "\n")
			}
		}
	} else {
		fmt.Fprintf(&b, "Account statement for account #%d (Game %d, Position #%d): %.2f (Credit limit: %.2f)\n",
			acct.ID, pos.GameID, pos.ID, acct.Balance, acct.CreditLimit)
		if len(lines) == 0 {
			b.WriteString("  - no transactions -\n")
		} else {
			for _, l := range lines {
				b.WriteString(l + "\n")
			}
		}
	}

	if markReported && len(lines) > 0 {
		if _, err := db.ExecContext(ctx,
			`UPDATE account_transactions SET reported = 1
			 WHERE account_id = ? AND reported = 0 AND (position_id = ? OR position_id IS NULL)`,
			acct.ID, pos.ID,
		); err != nil {
			return "", fmt.Errorf("mark transactions reported: %w", err)
		}
	}
	return b.String(), nil
}

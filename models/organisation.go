package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

type Scenario struct {
	ID                int64      `json:"id"`
	Name              string     `json:"name"`
	NameGerman        *string    `json:"name_german"`
	Subtitle          *string    `json:"subtitle"`
	SubtitleGerman    *string    `json:"subtitle_german"`
	Text              *string    `json:"text"`
	TextGerman        *string    `json:"text_german"`
	YearName          *string    `json:"year_name"`
	YearNameGerman    *string    `json:"year_name_german"`
	DaysPerLunarCycle float64    `json:"days_per_lunar_cycle" db:",default"`
	StartingYear      int64      `json:"starting_year" db:",default"`
	StartingDay       int64      `json:"starting_day" db:",default"`
	DaysPerYear       int64      `json:"days_per_year" db:",default"`
	Author            *string    `json:"author"`
	CreatedAt         *time.Time `json:"created_at"`
	UpdatedAt         *time.Time `json:"updated_at"`
}

type Game struct {
	ID                       int64      `json:"id"`
	ScenarioID               int64      `json:"scenario_id" db:",default"`
	SimulationStatusID       int64      `json:"simulation_status_id" db:",default"`
	TestMode                 bool       `json:"test_mode" db:",default"`
	RealDateStart            *string    `json:"real_date_start"`
	ScenarioDateStart        int64      `json:"scenario_date_start" db:",default"`
	CurrentModuleDate        int64      `json:"current_module_date" db:",default"`
	CurrentModuleDateUpdated bool       `json:"current_module_date_updated" db:",default"`
	RandomSeedUsed           int64      `json:"random_seed_used" db:",default"`
	LastProductionModuleDate int64      `json:"last_production_module_date" db:",default"`
	LockedAt                 *time.Time `json:"locked_at"`
	Postclimax               bool       `json:"postclimax" db:",default"`
	AcceptNewPositions       bool       `json:"accept_new_positions" db:",default"`
	SetupPoints              float64    `json:"setup_points" db:",default"`
	ProductionCycle          int64      `json:"production_cycle" db:",default"`
	SimulationCycle          int64      `json:"simulation_cycle" db:",default"`
	ReportCycle              int64      `json:"report_cycle" db:",default"`
	MoveCycle                int64      `json:"move_cycle" db:",default"`
	FreeBeginningMoves       int64      `json:"free_beginning_moves" db:",default"`
	MoveLineCost             float64    `json:"move_line_cost" db:",default"`
	SyntaxErrorLineSize      float64    `json:"syntax_error_line_size" db:",default"`
	MinimumReportCost        float64    `json:"minimum_report_cost" db:",default"`
	MinimumMoveCost          float64    `json:"minimum_move_cost" db:",default"`
	GamemasterName           *string    `json:"gamemaster_name"`
	GlobalMessage            *string    `json:"global_message"`
	GlobalMessageGerman      *string    `json:"global_message_german"`
	CreatedAt                *time.Time `json:"created_at"`
	UpdatedAt                *time.Time `json:"updated_at"`

	Scenario *Scenario `json:"scenario,omitzero" model:"belongs_to"`
}

type Account struct {
	ID                     int64      `json:"id"`
	UserID                 *int64     `json:"user_id"`
	LoginName              string     `json:"login_name"`
	Email                  *string    `json:"email"`
	FirstName              *string    `json:"first_name"`
	LastName               *string    `json:"last_name"`
	IsTestPlayer           bool       `json:"is_test_player" db:",default"`
	IsAdmin                bool       `json:"is_admin" db:",default"`
	IsDeveloper            bool       `json:"is_developer" db:",default"`
	SetupLanguageID        int64      `json:"setup_language_id" db:",default"`
	Balance                float64    `json:"balance" db:",default"`
	CreditLimit            float64    `json:"credit_limit" db:",default"`
	HeaderPassword         *string    `json:"header_password"`
	AllowHolidaySubstitute bool       `json:"allow_holiday_substitute" db:",default"`
	HolidayStart           *string    `json:"holiday_start"`
	HolidayEnd             *string    `json:"holiday_end"`
	CreatedAt              *time.Time `json:"created_at"`
	UpdatedAt              *time.Time `json:"updated_at"`

	User *User `json:"user,omitzero" model:"belongs_to"`
}

type Position struct {
	ID                         int64      `json:"id"`
	GameID                     int64      `json:"game_id"`
	AccountID                  *int64     `json:"account_id"`
	Name                       *string    `json:"name"`
	NameGerman                 *string    `json:"name_german"`
	MainCharacterID            *int64     `json:"main_character_id"`
	FreeMode                   bool       `json:"free_mode" db:",default"`
	AlternativeLanguage        bool       `json:"alternative_language" db:",default"`
	DefaultRetries             int64      `json:"default_retries" db:",default"`
	DefaultOrderUrgency        bool       `json:"default_order_urgency" db:",default"`
	TranslateMessages          bool       `json:"translate_messages" db:",default"`
	NumericReport              bool       `json:"numeric_report" db:",default"`
	ShowCompilerReport         bool       `json:"show_compiler_report" db:",default"`
	ShowPositionData           bool       `json:"show_position_data" db:",default"`
	ShowCharacterData          bool       `json:"show_character_data" db:",default"`
	ShowBuildingData           bool       `json:"show_building_data" db:",default"`
	ShowHabitationData         bool       `json:"show_habitation_data" db:",default"`
	ShowEstateData             bool       `json:"show_estate_data" db:",default"`
	ShowGroupData              bool       `json:"show_group_data" db:",default"`
	GroupEventsByObject        bool       `json:"group_events_by_object" db:",default"`
	SortObjectsByID            bool       `json:"sort_objects_by_id" db:",default"`
	HoldReportUntilMoveSent    bool       `json:"hold_report_until_move_sent_in" db:"hold_report_until_move_sent_in,default"`
	Submitted                  bool       `json:"submitted" db:",default"`
	HolidaySubstituteAccountID *int64     `json:"holiday_substitute_account_id"`
	MovesSentIn                int64      `json:"moves_sent_in" db:",default"`
	LastMoveGameDate           int64      `json:"last_move_game_date" db:",default"`
	LowAccountWarningSent      bool       `json:"low_account_warning_sent" db:",default"`
	EarlyMoveConfirmed         bool       `json:"early_move_confirmed" db:",default"`
	CreatedAt                  *time.Time `json:"created_at"`
	UpdatedAt                  *time.Time `json:"updated_at"`

	Game    *Game    `json:"game,omitzero" model:"belongs_to"`
	Account *Account `json:"account,omitzero" model:"belongs_to"`
}

type AccountTransaction struct {
	ID              int64      `json:"id"`
	AccountID       int64      `json:"account_id"`
	GameID          *int64     `json:"game_id"`
	PositionID      *int64     `json:"position_id"`
	TransactionType int64      `json:"transaction_type"`
	Amount          float64    `json:"amount"`
	NewBalance      float64    `json:"new_balance"`
	Remark          *string    `json:"remark"`
	Reported        bool       `json:"reported" db:",default"`
	CreatedAt       *time.Time `json:"created_at"`
	UpdatedAt       *time.Time `json:"updated_at"`
}

type MoveSubmission struct {
	ID              int64      `json:"id"`
	GameID          int64      `json:"game_id"`
	PositionID      int64      `json:"position_id"`
	AccountID       int64      `json:"account_id"`
	Status          string     `json:"status"`
	CompileAfterDay int64      `json:"compile_after_day" db:",default"`
	CompiledOnDay   *int64     `json:"compiled_on_day"`
	RawMove         string     `json:"raw_move"`
	OrderCount      float64    `json:"order_count" db:",default"`
	SyntaxErrors    int64      `json:"syntax_errors" db:",default"`
	BilledOrders    float64    `json:"billed_orders" db:",default"`
	BilledAmount    float64    `json:"billed_amount" db:",default"`
	ReportEnglish   *string    `json:"report_english"`
	ReportGerman    *string    `json:"report_german"`
	RejectionReason *string    `json:"rejection_reason"`
	CreatedAt       *time.Time `json:"created_at"`
	UpdatedAt       *time.Time `json:"updated_at"`
}

// ViewPosition allows a signed-in user to view a position they own (via their
// linked Account) or any position if they have an admin account.
func ViewPosition(pos *Position) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		return allowPositionAccess(ctx, user, pos)
	}
}

// SubmitPositionOrders allows a signed-in user to submit moves for a position
// they own (via their linked Account) or any position if they are an admin.
func SubmitPositionOrders(pos *Position) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		return allowPositionAccess(ctx, user, pos)
	}
}

func allowPositionAccess(ctx context.Context, user *User, pos *Position) error {
	if user == nil || pos == nil {
		return auth.Allow(false)
	}
	accounts, err := model.Query[Account]().WhereEq("user_id", user.ID).Get(ctx)
	if err != nil {
		return err
	}
	for _, acct := range accounts {
		if acct.IsAdmin {
			return auth.Allow(true)
		}
		if pos.AccountID != nil && acct.ID == *pos.AccountID {
			return auth.Allow(true)
		}
	}
	return auth.Allow(false)
}

// ManageAccount allows a user to view or update their own linked account, or any
// account if they hold an admin account.
func ManageAccount(acct *Account) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		if user == nil || acct == nil {
			return auth.Allow(false)
		}
		if acct.UserID != nil && *acct.UserID == user.ID {
			return auth.Allow(true)
		}
		return isUserAdmin(ctx, user)
	}
}

// AdminAccess allows only users with at least one account marked is_admin.
func AdminAccess() auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		return isUserAdmin(ctx, user)
	}
}

func isUserAdmin(ctx context.Context, user *User) error {
	if user == nil {
		return auth.Allow(false)
	}
	accounts, err := model.Query[Account]().WhereEq("user_id", user.ID).Get(ctx)
	if err != nil {
		return err
	}
	for _, acct := range accounts {
		if acct.IsAdmin {
			return auth.Allow(true)
		}
	}
	return auth.Allow(false)
}

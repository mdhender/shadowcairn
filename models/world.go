package models

type Character struct {
	GameID               int64    `json:"game_id"`
	ID                   int64    `json:"id"`
	FirstName            *string  `json:"first_name"`
	FamilyName           *string  `json:"family_name"`
	NamePresented        *string  `json:"name_presented"`
	NamePresentedGerman  *string  `json:"name_presented_german"`
	CharacterClassID     *int64   `json:"character_class_id"`
	RaceID               *int64   `json:"race_id"`
	SexID                *int64   `json:"sex_id"`
	Age                  *float64 `json:"age"`
	GroupID              *int64   `json:"group_id"`
	HabitationID         *int64   `json:"habitation_id"`
	BodyMapID            *int64   `json:"body_map_id"`
	BodyXCoordID         *int64   `json:"body_x_coord_id"`
	BodyYCoordID         *int64   `json:"body_y_coord_id"`
	OrderingGamePosition *int64   `json:"ordering_game_position"`
}

type Group struct {
	GameID            int64   `json:"game_id"`
	ID                int64   `json:"id"`
	LeadingCharacter  *int64  `json:"leading_character_id" db:"leading_character_id"`
	ParentGroupID     *int64  `json:"parent_group_id"`
	HabitationID      *int64  `json:"habitation_id"`
	BuildingID        *int64  `json:"building_id"`
	MapID             *int64  `json:"map_id"`
	XCoordID          *int64  `json:"x_coord_id"`
	YCoordID          *int64  `json:"y_coord_id"`
	GroupName         *string `json:"group_name"`
}

type Habitation struct {
	GameID         int64   `json:"game_id"`
	ID             int64   `json:"id"`
	HabitationName *string `json:"habitation_name"`
	MapID          *int64  `json:"map_id"`
	XCoordID       *int64  `json:"x_coord_id"`
	YCoordID       *int64  `json:"y_coord_id"`
	Size           *int64  `json:"size"`
}

type Item struct {
	GameID           int64    `json:"game_id"`
	ID               int64    `json:"id"`
	ItemName         *string  `json:"item_name"`
	ItemNameGerman   *string  `json:"item_name_german"`
	PluralName       *string  `json:"plural_name"`
	PluralNameGerman *string  `json:"plural_name_german"`
	Unique           *bool    `json:"unique"`
	Magical          *bool    `json:"magical"`
	Weight           *float64 `json:"weight"`
	Price            *string  `json:"price"`
}

type Report struct {
	ID                  int64    `json:"id"`
	ReportTypeID        *int64   `json:"report_type_id"`
	GameID              int64    `json:"game_id"`
	PlayerPositionID    *int64   `json:"player_position_id"`
	CreationDate        *string  `json:"creation_date"`
	Public              *bool    `json:"public"`
	ModuleDay           *float64 `json:"module_day"`
	Text                *string  `json:"text"`
	TextGerman          *string  `json:"text_german"`
	NonProportionalFont *bool    `json:"non_proportional_font"`
}

type ScheduledOrder struct {
	ID                     int64    `json:"id"`
	GameID                 int64    `json:"game_id"`
	PositionID             *int64   `json:"position_id"`
	ExecutionReportID      *int64   `json:"execution_report_id"`
	OrderID                *string  `json:"order_id"`
	OrderExecutionStatusID *int64   `json:"order_execution_status_id"`
	UserErrorTypeID        *int64   `json:"user_error_type_id"`
	EntryDate              *string  `json:"entry_date"`
	ModuleDay              *int64   `json:"module_day"`
	RetriesLeft            *int64   `json:"retries_left"`
	RepeatsLeft            *int64   `json:"repeats_left"`
	DefaultUrgency         *bool    `json:"default_urgency"`
	LineCost               *float64 `json:"line_cost"`
	ConditionLine          *string  `json:"condition_line"`
	OrderLine              *string  `json:"order_line"`
	PresentationLine       *string  `json:"presentation_line"`
	PresentationLineGerman *string  `json:"presentation_line_german"`
}

package setupentities

import (
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/game/setup"
	"app/handlers/locale"
	"app/models"
)

type storeEntityForm struct {
	Kind string `json:"kind"` // character, group, soldier_unit, habitation, estate, building

	// Character fields
	IsMain           bool    `json:"is_main"`
	FirstName        string  `json:"first_name"`
	FamilyName       string  `json:"family_name"`
	RaceID           int     `json:"race_id"`
	SexID            int     `json:"sex_id"`
	AgePhaseID       int     `json:"age_phase_id"`
	PeopleID         int     `json:"people_id"`
	CharacterClassID int     `json:"character_class_id"`
	SocialClassID    int     `json:"social_class_id"`
	ClassLevel       int     `json:"class_level"`
	Strength         float64 `json:"strength"`
	Dexterity        float64 `json:"dexterity"`
	Constitution     float64 `json:"constitution"`
	Intelligence     float64 `json:"intelligence"`
	Charisma         float64 `json:"charisma"`
	Willpower        float64 `json:"willpower"`
	Perception       float64 `json:"perception"`
	Money            float64 `json:"money"`

	// Shared / entity-specific fields
	Name              string  `json:"name"`
	NameGerman        string  `json:"name_german"`
	SetupGroupID      int64   `json:"setup_group_id"`
	SoldierTypeID     int     `json:"soldier_type_id"`
	ExperienceLevelID int     `json:"experience_level_id"`
	Amount            int     `json:"amount"`
	Inhabitants       int     `json:"inhabitants"`
	IsFreeTown        bool    `json:"is_free_town"`
	HasWall           bool    `json:"has_wall"`
	HasHarbor         bool    `json:"has_harbor"`
	TillageTypeID     int     `json:"tillage_type_id"`
	SpecialProduceID  int     `json:"special_produce_id"`
	BuildingTypeID    int     `json:"building_type_id"`
	BuildingSetupCost float64 `json:"setup_cost"`
}

func (f *storeEntityForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Kind, rule.Required, rule.In("character", "group", "soldier_unit", "habitation", "estate", "building")),
	)
}

func Store(r *web.Request) *web.Response {
	setupID, draft, resp := authorizeSetup(r)
	if resp != nil {
		return resp
	}
	if draft.Submitted {
		inertia.Flash(r, "toast", locale.Text(r, "Unsubmit the position before editing entities.", "Zieh die Einreichung der Position zurück, bevor du sie bearbeitest."))
		return web.RedirectRoute("setup.show", "setup", setupID)
	}

	var form storeEntityForm
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	sqlDB := db.From(r)
	nowStr := date.Now(r).UTC().Format("2006-01-02 15:04:05")

	switch form.Kind {
	case "character":
		isMain := form.IsMain || len(draft.Characters) == 0
		raceID := defaultInt(form.RaceID, 1)
		sexID := defaultInt(form.SexID, 1)
		agePhaseID := defaultInt(form.AgePhaseID, 3)
		peopleID := defaultInt(form.PeopleID, 1)
		classID := defaultInt(form.CharacterClassID, 1)
		socialID := defaultInt(form.SocialClassID, 1)
		classLevel := defaultInt(form.ClassLevel, 1)
		if _, err := sqlDB.ExecContext(r,
			`INSERT INTO setup_characters (setup_position_id, is_main, first_name, family_name, use_first_name, use_family_name,
			 race_id, sex_id, age_phase_id, people_id, character_class_id, social_class_id, class_level,
			 strength, dexterity, constitution, intelligence, charisma, willpower, perception, money, created_at, updated_at)
			 VALUES (?, ?, ?, ?, 1, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			setupID, isMain, strings.TrimSpace(form.FirstName), strings.TrimSpace(form.FamilyName), strings.TrimSpace(form.FamilyName) != "",
			raceID, sexID, agePhaseID, peopleID, classID, socialID, classLevel,
			defaultAttr(form.Strength), defaultAttr(form.Dexterity), defaultAttr(form.Constitution),
			defaultAttr(form.Intelligence), defaultAttr(form.Charisma), defaultAttr(form.Willpower), defaultAttr(form.Perception),
			form.Money, nowStr, nowStr,
		); err != nil {
			return web.Fail(err)
		}
	case "group":
		if _, err := sqlDB.ExecContext(r,
			`INSERT INTO setup_groups (setup_position_id, name, name_german, created_at, updated_at) VALUES (?, ?, ?, ?, ?)`,
			setupID, strings.TrimSpace(form.Name), strings.TrimSpace(form.NameGerman), nowStr, nowStr,
		); err != nil {
			return web.Fail(err)
		}
	case "soldier_unit":
		if form.SetupGroupID <= 0 {
			return web.Abort(422)
		}
		amt := defaultInt(form.Amount, 5)
		if _, err := sqlDB.ExecContext(r,
			`INSERT INTO setup_soldier_units (setup_group_id, soldier_type_id, experience_level_id, amount, type_cost, level_cost, created_at, updated_at)
			 VALUES (?, ?, ?, ?, 0.5, 0.5, ?, ?)`,
			form.SetupGroupID, defaultInt(form.SoldierTypeID, 1), defaultInt(form.ExperienceLevelID, 1), amt, nowStr, nowStr,
		); err != nil {
			return web.Fail(err)
		}
	case "habitation":
		inh := defaultInt(form.Inhabitants, 200)
		if _, err := sqlDB.ExecContext(r,
			`INSERT INTO setup_habitations (setup_position_id, name, inhabitants, is_free_town, has_wall, has_harbor, created_at, updated_at)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			setupID, strings.TrimSpace(form.Name), inh, form.IsFreeTown, form.HasWall, form.HasHarbor, nowStr, nowStr,
		); err != nil {
			return web.Fail(err)
		}
	case "estate":
		inh := defaultInt(form.Inhabitants, 100)
		if _, err := sqlDB.ExecContext(r,
			`INSERT INTO setup_estates (setup_position_id, name, tillage_type_id, special_produce_id, inhabitants, created_at, updated_at)
			 VALUES (?, ?, ?, ?, ?, ?, ?)`,
			setupID, strings.TrimSpace(form.Name), defaultInt(form.TillageTypeID, 1), form.SpecialProduceID, inh, nowStr, nowStr,
		); err != nil {
			return web.Fail(err)
		}
	case "building":
		cost := form.BuildingSetupCost
		if cost <= 0 {
			cost = 10
		}
		if _, err := sqlDB.ExecContext(r,
			`INSERT INTO setup_buildings (setup_position_id, name, name_german, building_type_id, setup_cost, created_at, updated_at)
			 VALUES (?, ?, ?, ?, ?, ?, ?)`,
			setupID, strings.TrimSpace(form.Name), strings.TrimSpace(form.NameGerman), defaultInt(form.BuildingTypeID, 1), cost, nowStr, nowStr,
		); err != nil {
			return web.Fail(err)
		}
	}

	if _, err := setup.SaveRecalculatedCosts(r, sqlDB, setupID); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("setup.show", "setup", setupID)
}

func Destroy(r *web.Request) *web.Response {
	setupID, draft, resp := authorizeSetup(r)
	if resp != nil {
		return resp
	}
	if draft.Submitted {
		return web.RedirectRoute("setup.show", "setup", setupID)
	}
	kind := r.PathValue("kind")
	entityID, err := r.PathInt("entity")
	if err != nil {
		return web.Abort(404)
	}

	sqlDB := db.From(r)
	switch kind {
	case "character":
		_, _ = sqlDB.ExecContext(r, `DELETE FROM setup_characters WHERE setup_position_id = ? AND id = ?`, setupID, entityID)
	case "group":
		_, _ = sqlDB.ExecContext(r, `DELETE FROM setup_soldier_units WHERE setup_group_id = ?`, entityID)
		_, _ = sqlDB.ExecContext(r, `DELETE FROM setup_groups WHERE setup_position_id = ? AND id = ?`, setupID, entityID)
	case "soldier_unit":
		_, _ = sqlDB.ExecContext(r, `DELETE FROM setup_soldier_units WHERE id = ?`, entityID)
	case "habitation":
		_, _ = sqlDB.ExecContext(r, `DELETE FROM setup_habitations WHERE setup_position_id = ? AND id = ?`, setupID, entityID)
	case "estate":
		_, _ = sqlDB.ExecContext(r, `DELETE FROM setup_estates WHERE setup_position_id = ? AND id = ?`, setupID, entityID)
	case "building":
		_, _ = sqlDB.ExecContext(r, `DELETE FROM setup_buildings WHERE setup_position_id = ? AND id = ?`, setupID, entityID)
	default:
		return web.Abort(404)
	}

	if _, err := setup.SaveRecalculatedCosts(r, sqlDB, setupID); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("setup.show", "setup", setupID)
}

func authorizeSetup(r *web.Request) (int64, *setup.PositionDraft, *web.Response) {
	user := models.CurrentUser(r)
	if user == nil {
		return 0, nil, web.Fail(auth.ErrUnauthenticated)
	}
	setupID, err := r.PathInt("setup")
	if err != nil {
		return 0, nil, web.Abort(404)
	}
	draft, err := setup.LoadDraft(r, db.From(r), setupID)
	if err != nil {
		return 0, nil, web.Abort(404)
	}
	accounts, err := model.Query[models.Account]().WhereEq("user_id", user.ID).Get(r)
	if err != nil {
		return 0, nil, web.Fail(err)
	}
	for _, a := range accounts {
		if a.IsAdmin || a.ID == draft.AccountID {
			return setupID, draft, nil
		}
	}
	return 0, nil, web.Abort(403)
}

func defaultInt(v, fallback int) int {
	if v <= 0 {
		return fallback
	}
	return v
}

func defaultAttr(v float64) float64 {
	if v <= 0 {
		return 10
	}
	return v
}

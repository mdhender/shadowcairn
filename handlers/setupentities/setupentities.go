package setupentities

import (
	"slices"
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
	FirstName  string `json:"first_name"`
	FamilyName string `json:"family_name"`
	RaceID     int    `json:"race_id"`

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
		// Like class.myrCharacter.php create() and saveRace(), a new character
		// starts with only a race, whose standards give its attributes.
		cat, err := setup.LoadCatalog(r, sqlDB, draft.GameID)
		if err != nil {
			return web.Fail(err)
		}
		// SC-P2-08: the position's first character is its one main character.
		isMain := len(draft.Characters) == 0
		raceID := form.RaceID
		if _, ok := cat.RaceStandards[raceID]; !ok && len(cat.Races) > 0 {
			raceID = cat.Races[0].ID
		}
		controllerCharisma := 0.0
		for _, c := range draft.Characters {
			if c.IsMain && !isMain {
				controllerCharisma = c.Attributes["charisma"]
			}
		}
		attrs := setup.StandardAttributes(cat, raceID, controllerCharisma, setup.DefaultPricing())
		cols := []string{"setup_position_id", "is_main", "first_name", "family_name", "use_first_name", "use_family_name",
			"race_id", "sex_id", "age_phase_id", "people_id", "character_class_id", "social_class_id", "class_level",
			"morality", "created_at", "updated_at"}
		args := []any{setupID, isMain, strings.TrimSpace(form.FirstName), strings.TrimSpace(form.FamilyName), true, strings.TrimSpace(form.FamilyName) != "",
			raceID, 0, 0, 0, 0, 0, 0,
			cat.RaceStandards[raceID][setup.AttributeMorality], nowStr, nowStr}
		for _, name := range setup.AttributeNames {
			cols = append(cols, name)
			args = append(args, attrs[name])
		}
		if _, err := sqlDB.ExecContext(r,
			`INSERT INTO setup_characters (`+strings.Join(cols, ", ")+`) VALUES (?`+strings.Repeat(", ?", len(cols)-1)+`)`,
			args...,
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
		if !slices.ContainsFunc(draft.Groups, func(g setup.GroupDraft) bool { return g.ID == form.SetupGroupID }) {
			return web.Abort(404)
		}
		cat, err := setup.LoadCatalog(r, sqlDB, draft.GameID)
		if err != nil {
			return web.Fail(err)
		}
		unit := setup.SoldierUnitDraft{SoldierTypeID: form.SoldierTypeID, ExperienceLevelID: form.ExperienceLevelID, Amount: form.Amount}
		if !draft.CanRecruit(cat, unit) {
			return web.Abort(422)
		}
		if _, err := sqlDB.ExecContext(r,
			`INSERT INTO setup_soldier_units (setup_group_id, soldier_type_id, experience_level_id, amount, created_at, updated_at)
			 VALUES (?, ?, ?, ?, ?, ?)`,
			form.SetupGroupID, unit.SoldierTypeID, unit.ExperienceLevelID, unit.Amount, nowStr, nowStr,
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

	if _, _, err := setup.SaveRecalculatedCosts(r, sqlDB, setupID); err != nil {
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

	sqlDB, err := db.From(r).Begin(r)
	if err != nil {
		return web.Fail(err)
	}
	defer sqlDB.Rollback(r)
	switch kind {
	case "character":
		// SC-P2-09: class.myrCharacter.php offers deletion only for followers.
		if len(draft.Characters) > 1 && slices.ContainsFunc(draft.Characters, func(c setup.CharacterDraft) bool { return c.ID == entityID && c.IsMain }) {
			inertia.Flash(r, "toast", locale.Text(r, "Remove the other characters before the main character.", "Entferne zuerst die anderen Charaktere, dann den Hauptcharakter."))
			return web.RedirectRoute("setup.show", "setup", setupID)
		}
		for _, table := range []string{"setup_character_x_skills", "setup_character_x_traits", "setup_character_x_languages", "setup_character_x_spell_symbols", "setup_character_x_items"} {
			if _, err := sqlDB.ExecContext(r, `DELETE FROM `+table+` WHERE setup_character_id IN (SELECT id FROM setup_characters WHERE setup_position_id = ? AND id = ?)`, setupID, entityID); err != nil {
				return web.Fail(err)
			}
		}
		_, err = sqlDB.ExecContext(r, `DELETE FROM setup_characters WHERE setup_position_id = ? AND id = ?`, setupID, entityID)
	case "group":
		if !slices.ContainsFunc(draft.Groups, func(g setup.GroupDraft) bool { return g.ID == entityID }) {
			return web.Abort(404)
		}
		if _, err := sqlDB.ExecContext(r, `DELETE FROM setup_soldier_units WHERE setup_group_id = ?`, entityID); err != nil {
			return web.Fail(err)
		}
		_, err = sqlDB.ExecContext(r, `DELETE FROM setup_groups WHERE setup_position_id = ? AND id = ?`, setupID, entityID)
	case "soldier_unit":
		_, err = sqlDB.ExecContext(r, `DELETE FROM setup_soldier_units WHERE id = ? AND setup_group_id IN (SELECT id FROM setup_groups WHERE setup_position_id = ?)`, entityID, setupID)
	case "habitation":
		_, err = sqlDB.ExecContext(r, `DELETE FROM setup_habitations WHERE setup_position_id = ? AND id = ?`, setupID, entityID)
	case "estate":
		_, err = sqlDB.ExecContext(r, `DELETE FROM setup_estates WHERE setup_position_id = ? AND id = ?`, setupID, entityID)
	case "building":
		_, err = sqlDB.ExecContext(r, `DELETE FROM setup_buildings WHERE setup_position_id = ? AND id = ?`, setupID, entityID)
	default:
		return web.Abort(404)
	}
	if err != nil {
		return web.Fail(err)
	}
	if _, _, err := setup.SaveRecalculatedCosts(r, sqlDB, setupID); err != nil {
		return web.Fail(err)
	}
	if err := sqlDB.Commit(r); err != nil {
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
	if db.IsNotFound(err) {
		return 0, nil, web.Abort(404)
	}
	if err != nil {
		return 0, nil, web.Fail(err)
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

// Package setupcharacters edits a setup character's descriptors and
// attributes (class.myrCharacter.php saveName, saveRace, saveAttributes and
// the other descriptor saves).
package setupcharacters

import (
	"context"
	"math"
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

type updateCharacterForm struct {
	FirstName        string  `json:"first_name"`
	FamilyName       string  `json:"family_name"`
	Appellation      string  `json:"appellation"`
	UseFirstName     bool    `json:"use_first_name"`
	UseFamilyName    bool    `json:"use_family_name"`
	UseAppellation   bool    `json:"use_appellation"`
	RaceID           int     `json:"race_id"`
	SexID            int     `json:"sex_id"`
	AgePhaseID       int     `json:"age_phase_id"`
	PeopleID         int     `json:"people_id"`
	CharacterClassID int     `json:"character_class_id"`
	SocialClassID    int     `json:"social_class_id"`
	FaithID          int     `json:"faith_id"`
	Fanatic          bool    `json:"fanatic"`
	ClassLevel       float64 `json:"class_level"`
	DivineGrace      float64 `json:"divine_grace"`
	MonthlyPay       float64 `json:"monthly_pay"`
	Morality         float64 `json:"morality"`
	Size             float64 `json:"size"`
	Charisma         float64 `json:"charisma"`
	Intelligence     float64 `json:"intelligence"`
	Supernaturalism  float64 `json:"supernaturalism"`
	Willpower        float64 `json:"willpower"`
	Consistency      float64 `json:"consistency"`
	Loyalty          float64 `json:"loyalty"`
	Agility          float64 `json:"agility"`
	Beauty           float64 `json:"beauty"`
	Constitution     float64 `json:"constitution"`
	Life             float64 `json:"life"`
	Quickness        float64 `json:"quickness"`
	Strength         float64 `json:"strength"`
	Perception       float64 `json:"perception"`
}

func (f *updateCharacterForm) Rules() validation.Rules {
	p := setup.DefaultPricing()
	return validation.For(f,
		rule.Field(&f.FirstName, rule.Max(60)),
		rule.Field(&f.FamilyName, rule.Max(60)),
		rule.Field(&f.Appellation, rule.Max(60)),
		rule.Field(&f.ClassLevel, rule.Min(0), rule.When(f.ClassLevel > 0, rule.Min(1))),
		rule.Field(&f.DivineGrace, rule.Between(0, setup.MaxDivineGrace)),
		rule.Field(&f.MonthlyPay, rule.Min(0)),
		rule.Field(&f.Morality, rule.Between(p.MoralityMinimum, p.MoralityMaximum)),
	)
}

func (f *updateCharacterForm) attributes() map[string]float64 {
	return map[string]float64{
		"size": f.Size, "charisma": f.Charisma, "intelligence": f.Intelligence, "supernaturalism": f.Supernaturalism,
		"willpower": f.Willpower, "consistency": f.Consistency, "loyalty": f.Loyalty, "agility": f.Agility,
		"beauty": f.Beauty, "constitution": f.Constitution, "life": f.Life, "quickness": f.Quickness,
		"strength": f.Strength, "perception": f.Perception,
	}
}

func Update(r *web.Request) *web.Response {
	setupID, draft, resp := authorizeSetup(r)
	if resp != nil {
		return resp
	}
	if draft.Submitted {
		inertia.Flash(r, "toast", locale.Text(r, "Unsubmit the position before editing entities.", "Zieh die Einreichung der Position zurück, bevor du sie bearbeitest."))
		return web.RedirectRoute("setup.show", "setup", setupID)
	}
	characterID, err := r.PathInt("character")
	if err != nil {
		return web.Abort(404)
	}
	var c *setup.CharacterDraft
	var mainCharisma float64
	for i := range draft.Characters {
		if draft.Characters[i].ID == characterID {
			c = &draft.Characters[i]
		}
		if draft.Characters[i].IsMain {
			mainCharisma = draft.Characters[i].Attributes["charisma"]
		}
	}
	if c == nil {
		return web.Abort(404)
	}

	var form updateCharacterForm
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	sqlDB := db.From(r)
	cat, err := setup.LoadCatalog(r, sqlDB, draft.GameID)
	if err != nil {
		return web.Fail(err)
	}
	p := setup.DefaultPricing()
	controllerCharisma := mainCharisma
	if c.IsMain {
		controllerCharisma = 0
		form.MonthlyPay = 0
	}

	attrs := form.attributes()
	morality := form.Morality
	if form.RaceID != c.RaceID {
		// saveRace: a new race starts from its standards.
		attrs = setup.StandardAttributes(cat, form.RaceID, controllerCharisma, p)
		morality = cat.RaceStandards[form.RaceID][setup.AttributeMorality]
	} else if std, ok := cat.RaceStandards[c.RaceID]; ok {
		// saveAttributes: clamp to the game's range; life cannot be changed
		// and size stays within a quarter of the racial standard.
		for name, v := range attrs {
			attrs[name] = math.Min(math.Max(v, p.AttributeMinimum), setup.MaxAttribute)
		}
		attrs["life"] = std["life"]
		if c.IsMain {
			attrs["loyalty"] = std["loyalty"]
		}
		attrs["size"] = math.Min(math.Max(attrs["size"], std["size"]*setup.CharacterMinSizeFactor), std["size"]*setup.CharacterMaxSizeFactor)
	}

	sets := []string{
		"first_name = ?", "family_name = ?", "appellation = ?", "use_first_name = ?", "use_family_name = ?", "use_appellation = ?",
		"race_id = ?", "sex_id = ?", "age_phase_id = ?", "people_id = ?", "character_class_id = ?", "social_class_id = ?",
		"faith_id = ?", "fanatic = ?", "class_level = ?", "divine_grace = ?", "monthly_pay = ?", "morality = ?", "updated_at = ?",
	}
	args := []any{
		strings.TrimSpace(form.FirstName), strings.TrimSpace(form.FamilyName), strings.TrimSpace(form.Appellation),
		form.UseFirstName, form.UseFamilyName, form.UseAppellation,
		form.RaceID, form.SexID, form.AgePhaseID, form.PeopleID, form.CharacterClassID, form.SocialClassID,
		form.FaithID, form.Fanatic, form.ClassLevel, form.DivineGrace, form.MonthlyPay, morality,
		date.Now(r).UTC().Format("2006-01-02 15:04:05"),
	}
	for _, name := range setup.AttributeNames {
		sets = append(sets, name+" = ?")
		args = append(args, attrs[name])
	}
	args = append(args, characterID)
	err = db.Transaction(r, func(ctx context.Context) error {
		tx := db.From(ctx)
		if _, err := tx.ExecContext(ctx, `UPDATE setup_characters SET `+strings.Join(sets, ", ")+` WHERE id = ?`, args...); err != nil {
			return err
		}
		// class.myrCharacter.php::saveCharacterClass resets all grants, even shared basic skills.
		if form.CharacterClassID != c.CharacterClassID || form.ClassLevel == 0 {
			if _, err := tx.ExecContext(ctx, `UPDATE setup_character_x_skills SET granted_by_class_level = 0 WHERE setup_character_id = ?`, characterID); err != nil {
				return err
			}
		}

		// savePeople: a language that becomes native is no longer a purchase.
		if form.PeopleID != c.PeopleID {
			if _, err := tx.ExecContext(ctx, `DELETE FROM setup_character_x_languages WHERE setup_character_id = ? AND language_id = ?`, characterID, cat.NativeLanguage(form.PeopleID)); err != nil {
				return err
			}
		}

		// saveAttributes: followers' free loyalty follows the main character's charisma.
		if c.IsMain && attrs["charisma"] != c.Attributes["charisma"] {
			diff := (attrs["charisma"] - c.Attributes["charisma"]) * p.LoyaltyBonusFactor
			if _, err := tx.ExecContext(ctx,
				`UPDATE setup_characters SET loyalty = loyalty + ? WHERE setup_position_id = ? AND id != ?`,
				diff, setupID, characterID); err != nil {
				return err
			}
		}

		_, _, err := setup.SaveRecalculatedCosts(ctx, tx, setupID)
		return err
	})
	if err != nil {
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

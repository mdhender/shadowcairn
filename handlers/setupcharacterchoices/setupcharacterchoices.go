// Package setupcharacterchoices adds, edits and removes a setup character's
// skills, traits, languages, spell symbols and items (class.myrCharacter.php
// saveSkills, saveTraits, saveLanguages, saveSpellSymbols, saveItem and their
// delete counterparts).
package setupcharacterchoices

import (
	"math"
	"slices"

	"go.laravel.com/auth"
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

var kinds = []string{"skill", "trait", "language", "spell_symbol", "item"}

var tables = map[string]string{
	"skill":        "setup_character_x_skills",
	"trait":        "setup_character_x_traits",
	"language":     "setup_character_x_languages",
	"spell_symbol": "setup_character_x_spell_symbols",
	"item":         "setup_character_x_items",
}

type choiceForm struct {
	Kind                string  `json:"kind"`
	ChoiceID            int     `json:"choice_id"`
	Level               float64 `json:"level"`
	GrantedByClassLevel bool    `json:"granted_by_class_level"`
	Fluent              bool    `json:"fluent"`
	Amount              float64 `json:"amount"`
}

func (f *choiceForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Kind, rule.Required, rule.In(kinds...)),
		rule.Field(&f.ChoiceID, rule.Required),
		rule.Field(&f.Level, rule.When(f.Kind == "skill", rule.Between(1, setup.MaxSkillLevel))),
		rule.Field(&f.Amount, rule.Min(0)),
	)
}

type updateChoiceForm struct {
	Level               float64 `json:"level"`
	GrantedByClassLevel bool    `json:"granted_by_class_level"`
	Fluent              bool    `json:"fluent"`
	Amount              float64 `json:"amount"`
}

func (f *updateChoiceForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Amount, rule.Min(0)),
	)
}

func Store(r *web.Request) *web.Response {
	ch, resp := authorizeCharacter(r)
	if resp != nil {
		return resp
	}
	var form choiceForm
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}
	c := ch.character
	sqlDB := db.From(r)

	switch form.Kind {
	case "skill":
		skill, ok := find(ch.cat.Skills, form.ChoiceID)
		if !ok {
			return web.Abort(422)
		}
		if hasSkill(c, skill.ID) {
			break
		}
		if _, err := sqlDB.ExecContext(r,
			`INSERT INTO setup_character_x_skills (setup_character_id, skill_id, level, granted_by_class_level) VALUES (?, ?, ?, ?)`,
			c.ID, skill.ID, form.Level, ch.grantable(skill.ID) && form.GrantedByClassLevel); err != nil {
			return web.Fail(err)
		}
		// saveSkills: a skill that needs literacy brings literacy along.
		if skill.LiteracyNeeded && !hasSkill(c, setup.LiteracySkillID) {
			if _, err := sqlDB.ExecContext(r,
				`INSERT INTO setup_character_x_skills (setup_character_id, skill_id, level) VALUES (?, ?, 1)`,
				c.ID, setup.LiteracySkillID); err != nil {
				return web.Fail(err)
			}
		}
	case "trait":
		trait, ok := find(ch.cat.Traits, form.ChoiceID)
		if !ok {
			return web.Abort(422)
		}
		if slices.ContainsFunc(c.Traits, func(t setup.CharacterTrait) bool { return t.TraitID == trait.ID }) {
			break
		}
		// A character has at most one trait of each pair: the new one replaces its opposite.
		if _, err := sqlDB.ExecContext(r,
			`DELETE FROM setup_character_x_traits WHERE setup_character_id = ? AND character_trait_id = ?`,
			c.ID, trait.OppositeID); err != nil {
			return web.Fail(err)
		}
		if _, err := sqlDB.ExecContext(r,
			`INSERT INTO setup_character_x_traits (setup_character_id, character_trait_id) VALUES (?, ?)`,
			c.ID, trait.ID); err != nil {
			return web.Fail(err)
		}
	case "language":
		language, ok := find(ch.cat.Languages, form.ChoiceID)
		if !ok {
			return web.Abort(422)
		}
		people, _ := find(ch.cat.Peoples, c.PeopleID)
		if language.ID == people.LanguageID ||
			slices.ContainsFunc(c.Languages, func(l setup.CharacterLanguage) bool { return l.LanguageID == language.ID }) {
			break
		}
		if _, err := sqlDB.ExecContext(r,
			`INSERT INTO setup_character_x_languages (setup_character_id, language_id, fluent) VALUES (?, ?, ?)`,
			c.ID, language.ID, form.Fluent); err != nil {
			return web.Fail(err)
		}
	case "spell_symbol":
		symbol, ok := find(ch.cat.SpellSymbols, form.ChoiceID)
		if !ok {
			return web.Abort(422)
		}
		if !hasSkill(c, symbol.SkillID) {
			inertia.Flash(r, "toast", locale.Text(r,
				"A character can only learn spell symbols of a skill they have.",
				"Ein Charakter kann nur Zaubersymbole einer Fertigkeit lernen, die er beherrscht."))
			break
		}
		if slices.ContainsFunc(c.SpellSymbols, func(s setup.CharacterSpellSymbol) bool { return s.SpellSymbolID == symbol.ID }) {
			break
		}
		if _, err := sqlDB.ExecContext(r,
			`INSERT INTO setup_character_x_spell_symbols (setup_character_id, spell_symbol_id) VALUES (?, ?)`,
			c.ID, symbol.ID); err != nil {
			return web.Fail(err)
		}
	case "item":
		item, ok := find(ch.cat.Items, form.ChoiceID)
		if !ok {
			return web.Abort(422)
		}
		amount := itemAmount(item, form.Amount)
		if i := slices.IndexFunc(c.Items, func(it setup.CharacterItem) bool { return it.ItemID == item.ID }); i >= 0 {
			if _, err := sqlDB.ExecContext(r, `UPDATE setup_character_x_items SET amount = ? WHERE id = ?`, amount, c.Items[i].ID); err != nil {
				return web.Fail(err)
			}
			break
		}
		if _, err := sqlDB.ExecContext(r,
			`INSERT INTO setup_character_x_items (setup_character_id, item_id, amount) VALUES (?, ?, ?)`,
			c.ID, item.ID, amount); err != nil {
			return web.Fail(err)
		}
	}
	return ch.recalculate(r)
}

func Update(r *web.Request) *web.Response {
	ch, resp := authorizeCharacter(r)
	if resp != nil {
		return resp
	}
	kind, choiceID, resp := choicePath(r)
	if resp != nil {
		return resp
	}
	var form updateChoiceForm
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}
	c := ch.character
	sqlDB := db.From(r)

	var err error
	switch kind {
	case "skill":
		i := slices.IndexFunc(c.Skills, func(s setup.CharacterSkill) bool { return s.ID == choiceID })
		if i < 0 {
			return web.Abort(404)
		}
		// saveSkillLevels clamps levels to 1–10.
		level := math.Min(math.Max(form.Level, 1), setup.MaxSkillLevel)
		_, err = sqlDB.ExecContext(r, `UPDATE setup_character_x_skills SET level = ?, granted_by_class_level = ? WHERE id = ?`,
			level, ch.grantable(c.Skills[i].SkillID) && form.GrantedByClassLevel, choiceID)
	case "language":
		_, err = sqlDB.ExecContext(r, `UPDATE setup_character_x_languages SET fluent = ? WHERE id = ? AND setup_character_id = ?`,
			form.Fluent, choiceID, c.ID)
	case "item":
		i := slices.IndexFunc(c.Items, func(it setup.CharacterItem) bool { return it.ID == choiceID })
		if i < 0 {
			return web.Abort(404)
		}
		item, _ := find(ch.cat.Items, c.Items[i].ItemID)
		_, err = sqlDB.ExecContext(r, `UPDATE setup_character_x_items SET amount = ? WHERE id = ?`, itemAmount(item, form.Amount), choiceID)
	default:
		return web.Abort(404)
	}
	if err != nil {
		return web.Fail(err)
	}
	return ch.recalculate(r)
}

func Destroy(r *web.Request) *web.Response {
	ch, resp := authorizeCharacter(r)
	if resp != nil {
		return resp
	}
	kind, choiceID, resp := choicePath(r)
	if resp != nil {
		return resp
	}
	c := ch.character
	if kind == "skill" {
		i := slices.IndexFunc(c.Skills, func(s setup.CharacterSkill) bool { return s.ID == choiceID })
		if i >= 0 && c.Skills[i].SkillID == setup.LiteracySkillID && ch.needsLiteracy() {
			inertia.Flash(r, "toast", locale.Text(r,
				"Literacy stays while another skill needs it.",
				"Lesen und Schreiben bleibt, solange eine andere Fertigkeit es braucht."))
			return web.RedirectRoute("setup.show", "setup", ch.setupID)
		}
	}
	if _, err := db.From(r).ExecContext(r,
		`DELETE FROM `+tables[kind]+` WHERE id = ? AND setup_character_id = ?`, choiceID, c.ID); err != nil {
		return web.Fail(err)
	}
	return ch.recalculate(r)
}

// itemAmount mirrors saveItems: no negative amounts, and whole units of
// items that cannot be divided.
func itemAmount(item setup.Choice, amount float64) float64 {
	amount = math.Max(amount, 0)
	if !item.Divisible {
		amount = math.Round(amount)
	}
	return amount
}

func hasSkill(c *setup.CharacterDraft, skillID int) bool {
	return slices.ContainsFunc(c.Skills, func(s setup.CharacterSkill) bool { return s.SkillID == skillID })
}

func choicePath(r *web.Request) (string, int64, *web.Response) {
	kind := r.PathValue("kind")
	if _, ok := tables[kind]; !ok {
		return "", 0, web.Abort(404)
	}
	id, err := r.PathInt("choice")
	if err != nil {
		return "", 0, web.Abort(404)
	}
	return kind, id, nil
}

type characterRequest struct {
	setupID   int64
	draft     *setup.PositionDraft
	character *setup.CharacterDraft
	cat       *setup.Catalog
}

func find(list []setup.Choice, id int) (setup.Choice, bool) {
	i := slices.IndexFunc(list, func(c setup.Choice) bool { return c.ID == id })
	if i < 0 {
		return setup.Choice{}, false
	}
	return list[i], true
}

// grantable mirrors makeSkills: only basic skills of the character's class
// can be granted, and only with a class level.
func (ch characterRequest) grantable(skillID int) bool {
	c := ch.character
	return c.ClassLevel > 0 && ch.cat.SkillRelation(c.CharacterClassID, skillID) == setup.SkillRelationBasic
}

func (ch characterRequest) needsLiteracy() bool {
	return slices.ContainsFunc(ch.character.Skills, func(s setup.CharacterSkill) bool {
		skill, _ := find(ch.cat.Skills, s.SkillID)
		return skill.LiteracyNeeded
	})
}

func (ch characterRequest) recalculate(r *web.Request) *web.Response {
	if _, _, err := setup.SaveRecalculatedCosts(r, db.From(r), ch.setupID); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("setup.show", "setup", ch.setupID)
}

func authorizeCharacter(r *web.Request) (characterRequest, *web.Response) {
	user := models.CurrentUser(r)
	if user == nil {
		return characterRequest{}, web.Fail(auth.ErrUnauthenticated)
	}
	setupID, err := r.PathInt("setup")
	if err != nil {
		return characterRequest{}, web.Abort(404)
	}
	characterID, err := r.PathInt("character")
	if err != nil {
		return characterRequest{}, web.Abort(404)
	}
	draft, err := setup.LoadDraft(r, db.From(r), setupID)
	if db.IsNotFound(err) {
		return characterRequest{}, web.Abort(404)
	}
	if err != nil {
		return characterRequest{}, web.Fail(err)
	}
	accounts, err := model.Query[models.Account]().WhereEq("user_id", user.ID).Get(r)
	if err != nil {
		return characterRequest{}, web.Fail(err)
	}
	if !slices.ContainsFunc(accounts, func(a models.Account) bool { return a.IsAdmin || a.ID == draft.AccountID }) {
		return characterRequest{}, web.Abort(403)
	}
	if draft.Submitted {
		inertia.Flash(r, "toast", locale.Text(r, "Unsubmit the position before editing entities.", "Zieh die Einreichung der Position zurück, bevor du sie bearbeitest."))
		return characterRequest{}, web.RedirectRoute("setup.show", "setup", setupID)
	}
	i := slices.IndexFunc(draft.Characters, func(c setup.CharacterDraft) bool { return c.ID == characterID })
	if i < 0 {
		return characterRequest{}, web.Abort(404)
	}
	cat, err := setup.LoadCatalog(r, db.From(r), draft.GameID)
	if err != nil {
		return characterRequest{}, web.Fail(err)
	}
	return characterRequest{setupID: setupID, draft: draft, character: &draft.Characters[i], cat: cat}, nil
}

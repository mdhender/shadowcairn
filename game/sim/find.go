package sim

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"

	"app/game/calendar"
	"app/game/objects"
	"app/game/orders"
	"app/game/random"
	"app/game/text"
)

// findCase is a result of msim_find.Check_Trivial_Cases (ci_SIMPLE_CASE_*).
type findCase int

const (
	findNotGiven         findCase = iota // a real search is needed
	findFound                            // found without searching
	findImpossible                       // cannot be found, though the searchers don't know it
	findKnownImpossible                  // cannot be found, and the searchers know it
	findParentPlaceKnown                 // a searcher knows the place around the target
)

// findCheck is the Ensure_Correct_Action_Parameters call that opens Find_Main.
var findCheck = ActionCheck{Acting: StatusCheck{Imprisoned: CheckMustBeFalse, Hospitalized: CheckMustBeFalse, Dead: CheckMustBeFalse, Enslaved: CheckMustBeFalse, EmptyGroup: CheckMustBeFalse}, SkipFind: true}

// The types Find_Main searches with and searches for.
var (
	findSearchers = []objects.Type{objects.Group, objects.Character, objects.SoldierUnit}
	findTargets   = []objects.Type{objects.Habitation, objects.Building, objects.Dungeon, objects.Group, objects.Character, objects.SoldierUnit}
)

// checkSamePhysicalLocation implements
// mstd_character_actions_check.Check_Same_Physical_Location: the actor
// searches for its target with all its time left, as legacy's actions pass
// it, and is charged the time the search takes; then both must be in the
// same place, or the actor inside the target.
//
// SIMPLIFIED: legacy then moves an actor in the countryside to the target's
// subarea; the port has no subareas yet.
func checkSamePhysicalLocation(ctx context.Context, db DB, gameID int64, exec *orders.Executor, acting, target objects.Object) (bool, error) {
	if exec == nil || exec.RNG == nil {
		return false, errors.New("searching for a target needs the day's random sequence")
	}
	days, err := GetGOBTimeLeft(ctx, db, gameID, int(acting.Type), acting.ID)
	if err != nil {
		return false, err
	}
	found, left, err := findMain(ctx, db, gameID, exec.RNG, exec.Day, acting, target, days, searchOutside, nil)
	if err != nil {
		return false, err
	}
	if err := ReduceGOBTimeLeft(ctx, db, gameID, int(acting.Type), acting.ID, days-left); err != nil || !found {
		return false, err
	}
	actingPlace, err := physicalLocationOf(ctx, db, gameID, acting, true)
	if err != nil {
		return false, err
	}
	targetPlace, err := physicalLocationOf(ctx, db, gameID, target, true)
	if err != nil {
		return false, err
	}
	return actingPlace.Equal(targetPlace) || actingPlace.Equal(target), nil
}

// Constants of msim_find.Find_Main.
const (
	imprisonmentHiddenness    = 1.0 // cd_AMOUNT_OF_HIDDENESS_ADDED_BY_IMPRISONMENT
	spiritSpaceSearchModifier = 5.0 // cd_MODIFIER_FOR_SEARCHING_FROM_SPIRIT_SPACE
	tooMuchSearchTimeExponent = 0.5 // cd_EXPONENT_REDUCE_TIME_MODIFIER_IF_TOO_MUCH_TIME_GIVEN
	searchWorkingHoursPerDay  = 10.0
	searchHoursPerDay         = 24.0
)

// findMain implements msim_find.Find_Main. The searchers spend up to days
// on the search, looking into the closed places inside allows, and it
// returns whether they found the target and the days they have left. A
// search that needs luck rolls it against the searchers' skill, the
// target's hiddenness and the time they give it; what they find they
// remember, and searching teaches them. With a report, as FIND passes one,
// it collects the texts Find_Main adds, including those it adds only when
// asked to tell of targets that are not hidden.
//
// SIMPLIFIED: it does not look for a dungeon's entry (v_found_entry), which
// neither FIND nor Check_Same_Physical_Location asks for.
func findMain(ctx context.Context, db DB, gameID int64, rng *random.RNG, date int, searching, sought objects.Object, days float64, inside searchInside, report *findReport) (bool, float64, error) {
	if !slices.Contains(findSearchers, searching.Type) || !slices.Contains(findTargets, sought.Type) {
		return false, days, nil
	}
	if res, ok := checkActionParameters(ctx, db, gameID, searching, sought, findCheck, nil); !ok {
		if res.Status == orders.StatusSystemError {
			return false, days, errors.New(res.Message)
		}
		return false, days, nil
	}
	searchers, err := ablePersons(ctx, db, gameID, searching)
	if err != nil {
		return false, days, err
	}
	if len(searchers) == 0 {
		return false, days, report.add(ctx, db, gameID, rng, textNooneAbleToSearch, nil, nil)
	}
	sitMain, err := situationOf(ctx, db, gameID, searching)
	if err != nil {
		return false, days, err
	}
	sitTarget, err := situationOf(ctx, db, gameID, sought)
	if err != nil {
		return false, days, err
	}
	skill, err := searchingSkill(ctx, db, gameID, searchers, sought, sitTarget)
	if err != nil {
		return false, days, err
	}
	location, err := physicalLocationOf(ctx, db, gameID, searching, false)
	if err != nil {
		return false, days, err
	}
	test, err := challengeLevel(ctx, db, gameID, rng, searching, sought, location, inside)
	if err != nil {
		return false, days, err
	}
	if sought.Type == objects.Character {
		var imprisoned bool
		err := db.QueryRowContext(ctx, `SELECT COALESCE(imprisoned, 0) <> 0 FROM characters WHERE game_id = ? AND id = ?`, gameID, sought.ID).Scan(&imprisoned)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return false, days, err
		}
		if imprisoned {
			test += imprisonmentHiddenness
		}
	}
	if sitMain.spirit && !sitTarget.spirit {
		test *= spiritSpaceSearchModifier
	}
	c, knower, err := trivialFindCase(ctx, db, gameID, searching, sought, inside)
	if err != nil {
		return false, days, err
	}
	if c == findKnownImpossible && knower > 0 {
		if err := report.addNamed(ctx, db, gameID, rng, textKnowsTargetIsElsewhere, objects.New(objects.Character, knower)); err != nil {
			return false, days, err
		}
	}

	timeModifier, searched := 1.0, searchTime{open: searchNearlyTrivialTime, closed: searchNearlyTrivialTime}
	if test > 0 && (c == findImpossible || c == findNotGiven || c == findParentPlaceKnown) {
		if searched, err = totalSearchTime(ctx, db, gameID, searching, sought, location, inside); err != nil {
			return false, days, err
		}
		if timeModifier, err = searchTimeFactor(ctx, db, gameID, searchers, searched, days); err != nil {
			return false, days, err
		}
	}

	found, chance := false, 1.0
	switch {
	case c == findFound:
		days -= searchNearlyTrivialTime
		found = true
	case c == findKnownImpossible:
		days -= searchNearlyTrivialTime
	case c == findImpossible:
		days = 0
	case test > 0 && searched.open+searched.closed > 0:
		chance = UnopposedSkillTestProb(skill, test)
		if isPerson(sought) {
			chance = OpposedSkillTestProb(skill, test)
		}
		chance *= timeModifier * skill / test
		cal, err := calendar.LoadForGame(ctx, db, gameID)
		if err != nil {
			return false, days, err
		}
		found = personalLuck(rng, cal, date) <= chance
		switch {
		case !found, timeModifier <= 1:
			days = 0
		default:
			// INTENT: legacy sets the days left to days / timeModifier, the
			// time the search needed, so the more time searchers gave a
			// search, the less they kept. Its comment says to "reduce only
			// needed time", as its other cases subtract what they used.
			days -= days / timeModifier
		}
	default:
		days -= searchNearlyTrivialTime
		found = true
	}

	if c != findFound && c != findKnownImpossible {
		if err := report.searched(ctx, db, gameID, rng, searching, sought, found, test, chance, timeModifier); err != nil {
			return false, days, err
		}
	}
	if found {
		if err := saveKnowledgeOfLocation(ctx, db, gameID, searching, sought); err != nil {
			return false, days, err
		}
	}
	if c != findFound && c != findKnownImpossible && isCharacterOrGroup(searching) && test > 0 {
		var skills []expSkill
		for _, w := range searchSkills(sitTarget) {
			skills = append(skills, expSkill{w.skill, w.weight})
		}
		for _, p := range searchers {
			if p.Type != objects.Character {
				continue
			}
			if _, err := multipleTrySkillExperience(ctx, db, gameID, rng, p.ID, test, isPerson(sought), true, skills...); err != nil {
				return false, days, err
			}
		}
	}
	return found, days, nil
}

// Find_Main's report texts (cl_TEXT_*), each a pair to pick from.
var (
	textNooneAbleToSearch       = [2]int64{9000, 9001}
	textKnowsTargetIsElsewhere  = [2]int64{9004, 9005}
	textDidntFindSearchedPart   = [2]int64{9006, 9007}
	textDidntFindSearchedXTimes = [2]int64{9008, 9009}
	textTargetFound             = [2]int64{9010, 9011}
	textStartingToSearch        = [2]int64{9016, 9017}
)

const standardTextLevels = 5 // ci_STANDARD_NUMBER_OF_TEXT_LEVELS

// findReport collects the texts Find_Main adds to the searchers' orders
// report. A nil report collects nothing.
type findReport struct {
	lines []text.TextList
}

// add picks one of a pair of texts with the day's random sequence, as
// Random_Select(Rnd, ...) does, and fills its template.
func (r *findReport) add(ctx context.Context, db DB, gameID int64, rng *random.RNG, pair [2]int64, argsEN, argsDE []any) error {
	if r == nil {
		return nil
	}
	id, _ := random.RandomSelect(rng.Rnd64(), pair[:]...)
	tmpl, err := text.GetText(ctx, db, gameID, id)
	if err != nil {
		return fmt.Errorf("find report text %d: %w", id, err)
	}
	r.lines = append(r.lines, text.FillTemplateList(tmpl, &text.TemplateOptions{RNG: rng}, argsEN, argsDE))
	return nil
}

// addNamed adds a text that names objs.
func (r *findReport) addNamed(ctx context.Context, db DB, gameID int64, rng *random.RNG, pair [2]int64, objs ...objects.Object) error {
	if r == nil {
		return nil
	}
	names, err := objects.LoadResolver(ctx, db, gameID)
	if err != nil {
		return err
	}
	var en, de []any
	for _, obj := range objs {
		nameEN, err := names.NameOf(ctx, obj, text.English, false)
		if err != nil {
			return err
		}
		nameDE, err := names.NameOf(ctx, obj, text.German, false)
		if err != nil {
			return err
		}
		en, de = append(en, nameEN), append(de, nameDE)
	}
	return r.add(ctx, db, gameID, rng, pair, en, de)
}

// searched adds the texts Find_Main tells of a search: that it began, and
// how easily the searchers found the target, or how much of the region
// they searched, or how often, without finding it.
func (r *findReport) searched(ctx context.Context, db DB, gameID int64, rng *random.RNG, searching, sought objects.Object, found bool, test, chance, timeModifier float64) error {
	if r == nil {
		return nil
	}
	if err := r.addNamed(ctx, db, gameID, rng, textStartingToSearch, searching, sought); err != nil {
		return err
	}
	var how text.TextList
	pair := textDidntFindSearchedPart
	switch {
	case found && test == 0:
		how, pair = text.TextList{EN: "no problem", DE: "kein Problem"}, textTargetFound
	case found:
		// INTENT: legacy's texts read "difficult"/"easy" and "no too
		// difficult"; the German "easy" for "difficult" and the English
		// "no" are slips.
		how = text.LevelsAsText(chance,
			text.TextList{EN: "difficult", DE: "schwierig"}, text.TextList{EN: "not too difficult", DE: "nicht sehr schwer"},
			text.TextList{EN: "easy", DE: "einfach"}, text.TextList{EN: "very", DE: "sehr"}, text.TextList{EN: "very", DE: "sehr"},
			0, 1, standardTextLevels)
		pair = textTargetFound
	case timeModifier > 1:
		n := math.Floor(timeModifier)
		how = text.TextList{EN: text.NumberDescription(n, text.English, "", ""), DE: text.NumberDescription(n, text.German, "", "ein")}
		pair = textDidntFindSearchedXTimes
	case timeModifier < 0.25:
		how = text.TextList{EN: "a fourth of the region", DE: "ein Viertel des Geländes"}
	case timeModifier < 0.5:
		how = text.TextList{EN: "half of the region", DE: "die Hälfte des Geländes"}
	case timeModifier < 0.75:
		how = text.TextList{EN: "three fourth of the region", DE: "drei Viertel des Geländes"}
	default:
		how = text.TextList{EN: "the whole region", DE: "die ganze Gegend"}
	}
	return r.add(ctx, db, gameID, rng, pair, []any{how.EN}, []any{how.DE})
}

func isPerson(obj objects.Object) bool {
	return obj.Type == objects.Character || obj.Type == objects.Group || obj.Type == objects.SoldierUnit
}

// searchTimeFactor is Find_Main's time modifier: how many times over the
// searchers could search the place in days, the open part at their speed
// with flying and the closed part without. A search that takes more than
// a working day's hours stretches over whole days, and time beyond what the
// search needs helps only by its square root.
func searchTimeFactor(ctx context.Context, db DB, gameID int64, searchers objects.List, t searchTime, days float64) (float64, error) {
	if math.IsInf(t.open, 1) {
		return 0, nil
	}
	if total := t.open + t.closed; total*searchHoursPerDay > searchWorkingHoursPerDay {
		stretch := searchHoursPerDay / searchWorkingHoursPerDay
		t.open *= stretch
		t.closed *= stretch
	}
	open, err := searchTimeModifier(ctx, db, gameID, searchers, true)
	if err != nil {
		return 0, err
	}
	closed, err := searchTimeModifier(ctx, db, gameID, searchers, false)
	if err != nil {
		return 0, err
	}
	total := t.open + t.closed
	m := days * (t.open/total*open + t.closed/total*closed) / total
	if m > 1 {
		m = math.Pow(m, tooMuchSearchTimeExponent)
	}
	return m, nil
}

// saveKnowledgeOfLocation implements msim_find.Save_Knowledge_Of_Location
// for a search that did not look for an entry: each searching character
// learns the hidden habitations, buildings and dungeons from the target out
// to the place the searchers are in, that it has been there and where they
// lie, and for each but the outermost, the place around it.
func saveKnowledgeOfLocation(ctx context.Context, db DB, gameID int64, searching, sought objects.Object) error {
	persons := objects.List{searching}
	if searching.Type == objects.Group {
		var err error
		if persons, err = groupPersons(ctx, db, gameID, searching.ID); err != nil {
			return err
		}
	}
	home, err := locationOf(ctx, db, gameID, searching)
	if err != nil {
		return err
	}
	place := sought
	for range 100 {
		finished := place.Equal(home)
		if column := map[objects.Type]string{objects.Habitation: "habitation_id", objects.Building: "building_id", objects.Dungeon: "dungeon_id"}[place.Type]; column != "" {
			ids := map[string]int64{"habitation_id": 0, "building_id": 0, "dungeon_id": 0}
			ids[column] = place.ID
			for _, p := range persons {
				if p.Type != objects.Character {
					continue
				}
				if _, err := db.ExecContext(ctx, `
					INSERT INTO character_knows_hidden_places (game_id, character_id, building_id, dungeon_id, habitation_id,
					    has_actually_been_there, also_knows_an_entry, also_knows_parent_place, also_knows_coordinates)
					VALUES (?, ?, ?, ?, ?, 1, 0, ?, 1)
					ON CONFLICT (game_id, character_id, building_id, dungeon_id, habitation_id) DO UPDATE SET
					    has_actually_been_there = 1, also_knows_coordinates = 1,
					    also_knows_parent_place = MAX(COALESCE(also_knows_parent_place, 0), excluded.also_knows_parent_place)`,
					gameID, p.ID, ids["building_id"], ids["dungeon_id"], ids["habitation_id"], !finished); err != nil {
					return err
				}
			}
		}
		if finished {
			return nil
		}
		if place, err = locationOf(ctx, db, gameID, place); err != nil {
			return err
		}
		if place.Type == objects.Map || place.Type == objects.None {
			return nil
		}
	}
	return nil
}

// ableToSearch implements Check_For_Ableness for Find_Main: someone among
// the searchers is neither hospitalized nor imprisoned, or a soldier unit
// holds no prisoners. The port's ableness is never negative, so legacy's
// Current_Ableness < 0 test drops out.
func ableToSearch(ctx context.Context, db DB, gameID int64, searching objects.Object) (bool, error) {
	persons, err := objects.Persons(ctx, db, gameID, searching)
	if err != nil {
		return false, err
	}
	for _, p := range persons {
		query := `SELECT COALESCE(hospitalized, 0) = 0 AND COALESCE(imprisoned, 0) = 0 FROM characters WHERE game_id = ? AND id = ?`
		if p.Type == objects.SoldierUnit {
			query = `SELECT COALESCE(prisoners, 0) = 0 FROM soldier_units WHERE game_id = ? AND id = ?`
		}
		var able bool
		err := db.QueryRowContext(ctx, query, gameID, p.ID).Scan(&able)
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil || able {
			return able, err
		}
	}
	return false, nil
}

// trivialFindCase implements msim_find.Check_Trivial_Cases. A target is
// impossible to find from where the searchers stand when it lies in a
// closed place that inside does not let them search. For a target a
// searcher knows is elsewhere, it also returns that searcher's character.
func trivialFindCase(ctx context.Context, db DB, gameID int64, searching, sought objects.Object, inside searchInside) (findCase, int64, error) {
	targetInSpirit, err := inSpiritSpace(ctx, db, gameID, sought)
	if err != nil {
		return 0, 0, err
	}
	if targetInSpirit {
		searcherInSpirit, err := inSpiritSpace(ctx, db, gameID, searching)
		if err != nil || !searcherInSpirit {
			return findKnownImpossible, 0, err
		}
	}
	around, err := locationOf(ctx, db, gameID, searching)
	if err != nil || around.Equal(sought) {
		return findFound, 0, err
	}
	same, err := samePosition(ctx, db, gameID, searching, sought)
	if err != nil || same {
		return findFound, 0, err
	}
	if c, knower, err := knownHiddenPlace(ctx, db, gameID, searching, sought); err != nil || c != findNotGiven {
		return c, knower, err
	}
	start, err := physicalLocationOf(ctx, db, gameID, searching, false)
	if err != nil {
		return 0, 0, err
	}
	place := sought
	for range 100 {
		if place, err = locationOf(ctx, db, gameID, place); err != nil {
			return 0, 0, err
		}
		if place.Equal(start) {
			return findNotGiven, 0, nil
		}
		if place.Type == objects.Map || place.Type == objects.None || !inside.allows(place.Type) {
			return findImpossible, 0, nil
		}
	}
	return findImpossible, 0, nil
}

// searchInside holds Find_Main's b_search_inside_* flags: the closed places
// a search may look into for its target.
type searchInside struct {
	habitations, dungeons, buildings bool
}

// The flags of the two callers of Find_Main: Check_Same_Physical_Location
// looks only around the actor; FIND looks everywhere unless told otherwise.
var (
	searchOutside    = searchInside{}
	searchEverywhere = searchInside{habitations: true, dungeons: true, buildings: true}
)

func (s searchInside) allows(t objects.Type) bool {
	switch t {
	case objects.Habitation:
		return s.habitations
	case objects.Dungeon:
		return s.dungeons
	case objects.Building:
		return s.buildings
	}
	return true
}

// knownHiddenPlace implements Check_Trivial_Cases's reading of
// trel_character_knows_hidden_place and of stories that lead to a
// habitation, building or dungeon.
func knownHiddenPlace(ctx context.Context, db DB, gameID int64, searching, sought objects.Object) (findCase, int64, error) {
	column := map[objects.Type]string{objects.Habitation: "habitation_id", objects.Building: "building_id", objects.Dungeon: "dungeon_id"}[sought.Type]
	if column == "" || !isCharacterOrGroup(searching) {
		return findNotGiven, 0, nil
	}
	knowers, knowerArgs := `character_id = ?`, []any{searching.ID}
	if searching.Type == objects.Group {
		knowers = `character_id IN (SELECT c.id FROM characters c JOIN groups g ON g.game_id = c.game_id AND g.id = c.soul_in_group_id
			WHERE c.game_id = ? AND (g.id = ? OR g.parent_group_id = ?))`
		knowerArgs = []any{gameID, searching.ID, searching.ID}
	}
	var rows, knowsParent int
	var beenThere, knowsCoords int64
	err := db.QueryRowContext(ctx, fmt.Sprintf(`
		SELECT COUNT(*), COALESCE(MIN(CASE WHEN COALESCE(has_actually_been_there, 0) <> 0 THEN character_id END), 0),
		       COALESCE(MIN(CASE WHEN COALESCE(also_knows_coordinates, 0) <> 0 THEN character_id END), 0),
		       COALESCE(SUM(COALESCE(also_knows_parent_place, 0) <> 0), 0)
		FROM character_knows_hidden_places WHERE game_id = ? AND %s = ? AND %s`, column, knowers),
		append([]any{gameID, sought.ID}, knowerArgs...)...).Scan(&rows, &beenThere, &knowsCoords, &knowsParent)
	if err != nil || rows == 0 {
		return findNotGiven, 0, err
	}
	if beenThere > 0 {
		searcherArea, err := locationOfUntil(ctx, db, gameID, searching, objects.Area)
		if err != nil {
			return 0, 0, err
		}
		targetArea, err := locationOfUntil(ctx, db, gameID, sought, objects.Area)
		if err != nil || searcherArea.Equal(targetArea) {
			return findFound, beenThere, err
		}
		return findKnownImpossible, beenThere, nil
	}
	if knowsCoords > 0 {
		home, err := locationOf(ctx, db, gameID, searching)
		if err != nil {
			return 0, 0, err
		}
		place := sought
		for range 100 {
			if place, err = locationOf(ctx, db, gameID, place); err != nil {
				return 0, 0, err
			}
			if place.Equal(home) || place.Type == objects.Map || place.Type == objects.None {
				break
			}
		}
		if !place.Equal(home) {
			return findKnownImpossible, knowsCoords, nil
		}
	}
	if knowsParent > 0 {
		return findParentPlaceKnown, 0, nil
	}
	var stories int
	err = db.QueryRowContext(ctx, fmt.Sprintf(`
		SELECT COUNT(*) FROM stories s JOIN character_x_stories x ON x.game_id = s.game_id AND x.story_id = s.id
		WHERE s.game_id = ? AND s.find_hidden_%s = ? AND COALESCE(x.momentarily_forgotten, 0) = 0 AND x.%s`, column, knowers),
		append([]any{gameID, sought.ID}, knowerArgs...)...).Scan(&stories)
	if err != nil || stories == 0 {
		return findNotGiven, 0, err
	}
	return findParentPlaceKnown, 0, nil
}

// soulOr picks a character's soul column when its soul is separated.
func soulOr(soul, body string) string {
	return fmt.Sprintf("CASE WHEN COALESCE(separated_soul, 0) <> 0 THEN %s ELSE %s END", soul, body)
}

func locationSelect(columns ...string) string {
	for i, c := range columns {
		if c != "0" {
			columns[i] = "COALESCE(" + c + ", 0)"
		}
	}
	return strings.Join(columns, ", ")
}

// locationColumns select, for each type Location_Of reads from a table, its
// parent group, map, x, y, habitation, building, dungeon, dungeon level,
// estate and group.
var locationColumns = map[objects.Type]struct{ table, columns string }{
	objects.Character: {"characters", locationSelect("0", soulOr("soul_map_id", "body_map_id"), soulOr("soul_x_coord_id", "body_x_coord_id"), soulOr("soul_y_coord_id", "body_y_coord_id"),
		soulOr("soul_in_habitation_id", "habitation_id"), soulOr("soul_in_building_id", "building_id"), soulOr("soul_in_dungeon_id", "dungeon_id"),
		soulOr("soul_in_dungeon_level_id", "dungeon_level_id"), "0", soulOr("soul_in_group_id", "group_id"))},
	objects.Group:       {"groups", locationSelect("parent_group_id", "map_id", "x_coord_id", "y_coord_id", "habitation_id", "building_id", "dungeon_id", "dungeon_level_id", "0", "0")},
	objects.Building:    {"buildings", locationSelect("0", "map_id", "x_coord_id", "y_coord_id", "habitation_id", "0", "0", "0", "estate_id", "0")},
	objects.Dungeon:     {"dungeons", locationSelect("0", "map_id", "x_coord_id", "y_coord_id", "habitation_id", "building_id", "0", "0", "0", "0")},
	objects.Estate:      {"estates", locationSelect("0", "map_id", "x_coord_id", "y_coord_id", "0", "0", "0", "0", "0", "0")},
	objects.Habitation:  {"habitations", locationSelect("0", "map_id", "x_coord_id", "y_coord_id", "0", "0", "0", "0", "0", "0")},
	objects.SoldierUnit: {"soldier_units", locationSelect("0", "0", "0", "0", "0", "0", "0", "0", "0", "group_id")},
}

// locationOf implements mstd_game_object.Location_Of with its defaults, for
// the types a search passes through: the place obj is in, or the zero object.
// A character is where its soul is when the soul is separated.
//
// SIMPLIFIED: legacy rows hold one place, so the order Location_Of tries them in does not
// matter there. The port's own moves also keep a habitation's map
// coordinates, so the innermost place wins.
func locationOf(ctx context.Context, db DB, gameID int64, obj objects.Object) (objects.Object, error) {
	if obj.Type == objects.Area {
		return objects.New(objects.Map, obj.ID), nil
	}
	lc, ok := locationColumns[obj.Type]
	if !ok {
		return objects.Object{}, nil
	}
	var parent, mapID, x, y, hab, bld, dungeon, level, estate, group int64
	err := db.QueryRowContext(ctx, fmt.Sprintf(`SELECT %s FROM %s WHERE game_id = ? AND id = ?`, lc.columns, lc.table), gameID, obj.ID).
		Scan(&parent, &mapID, &x, &y, &hab, &bld, &dungeon, &level, &estate, &group)
	if errors.Is(err, sql.ErrNoRows) {
		return objects.Object{}, nil
	}
	switch {
	case err != nil:
		return objects.Object{}, err
	case parent > 0:
		return objects.New(objects.Group, parent), nil
	case group > 0:
		return objects.New(objects.Group, group), nil
	case dungeon > 0:
		return objects.Object{Type: objects.Dungeon, ID: dungeon, ID2: level}, nil
	case bld > 0:
		return objects.New(objects.Building, bld), nil
	case hab > 0:
		return objects.New(objects.Habitation, hab), nil
	case estate > 0:
		return objects.New(objects.Estate, estate), nil
	case mapID > 0:
		return objects.NewArea(mapID, x, y), nil
	}
	return objects.Object{}, nil
}

// locationOfUntil implements mstd_game_object.Location_Of_Until: obj or the
// first place around it of one of the types, else the map it ends on.
func locationOfUntil(ctx context.Context, db DB, gameID int64, obj objects.Object, types ...objects.Type) (objects.Object, error) {
	for range 100 {
		if obj.Type == objects.None || obj.Type == objects.Map || obj.Type == objects.Plane || slices.Contains(types, obj.Type) {
			break
		}
		next, err := locationOf(ctx, db, gameID, obj)
		if err != nil {
			return objects.Object{}, err
		}
		obj = next
	}
	return obj, nil
}

// physicalLocationOf implements mstd_game_object.Physical_Location_Of,
// ignoring estates: the area, habitation, building or dungeon obj is in.
// With oneLevel, obj itself never counts.
func physicalLocationOf(ctx context.Context, db DB, gameID int64, obj objects.Object, oneLevel bool) (objects.Object, error) {
	if oneLevel {
		var err error
		if obj, err = locationOf(ctx, db, gameID, obj); err != nil {
			return objects.Object{}, err
		}
	}
	return locationOfUntil(ctx, db, gameID, obj, objects.Area, objects.Habitation, objects.Building, objects.Dungeon)
}

// inSpiritSpace implements Situation_Of(obj).in_spirit_space: a character
// whose soul is separated and not materializing; anything else on a map of a
// plane that is not material; on a material plane, a soldier unit whose
// soldiers' souls are separated and not materializing, and a group as
// Group_Inside_Spirit_Space finds it.
func inSpiritSpace(ctx context.Context, db DB, gameID int64, obj objects.Object) (bool, error) {
	if obj.Type == objects.Character {
		return spiritQuery(ctx, db, `SELECT COALESCE(separated_soul, 0) <> 0 AND COALESCE(soul_materializing, 0) = 0
			FROM characters WHERE game_id = ? AND id = ?`, gameID, obj.ID)
	}
	material, err := onMaterialPlane(ctx, db, gameID, obj)
	if err != nil || !material {
		return !material, err
	}
	switch obj.Type {
	case objects.SoldierUnit:
		return spiritQuery(ctx, db, `SELECT COALESCE(t.separated_soul, 0) <> 0 AND COALESCE(su.soul_materializing, 0) = 0 FROM soldier_units su
			LEFT JOIN soldier_types t ON t.game_id = su.game_id AND t.id = su.soldier_type_id
			WHERE su.game_id = ? AND su.id = ?`, gameID, obj.ID)
	case objects.Group:
		// Group_Inside_Spirit_Space reads the first body, then the first
		// soul, then the first soldier unit in the group's parent group.
		top := obj.ID
		around, err := locationOf(ctx, db, gameID, obj)
		if err != nil {
			return false, err
		}
		if around.Type == objects.Group {
			top = around.ID
		}
		for _, query := range []string{
			`SELECT COALESCE(c.separated_soul, 0) <> 0 AND COALESCE(c.soul_materializing, 0) = 0 FROM characters c
			 JOIN groups g ON g.game_id = c.game_id AND g.id = c.group_id
			 WHERE c.game_id = ? AND (g.id = ? OR g.parent_group_id = ?) ORDER BY c.id LIMIT 1`,
			`SELECT COALESCE(c.separated_soul, 0) <> 0 AND COALESCE(c.soul_materializing, 0) = 0 FROM characters c
			 JOIN groups g ON g.game_id = c.game_id AND g.id = c.soul_in_group_id
			 WHERE c.game_id = ? AND (g.id = ? OR g.parent_group_id = ?) ORDER BY c.id LIMIT 1`,
			`SELECT COALESCE(t.separated_soul, 0) <> 0 AND COALESCE(su.soul_materializing, 0) = 0 FROM soldier_units su
			 JOIN groups g ON g.game_id = su.game_id AND g.id = su.group_id
			 LEFT JOIN soldier_types t ON t.game_id = su.game_id AND t.id = su.soldier_type_id
			 WHERE su.game_id = ? AND (g.id = ? OR g.parent_group_id = ?) ORDER BY su.id LIMIT 1`,
		} {
			var spirit bool
			err := db.QueryRowContext(ctx, query, gameID, top, top).Scan(&spirit)
			if !errors.Is(err, sql.ErrNoRows) {
				return spirit, err
			}
		}
	}
	return false, nil
}

func spiritQuery(ctx context.Context, db DB, query string, args ...any) (bool, error) {
	var spirit bool
	err := db.QueryRowContext(ctx, query, args...).Scan(&spirit)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return spirit, err
}

// onMaterialPlane implements Area_on_Material_Plane(Coords_Of(obj)). An
// object with no area, or on a map without a plane, counts as material.
func onMaterialPlane(ctx context.Context, db DB, gameID int64, obj objects.Object) (bool, error) {
	area, err := locationOfUntil(ctx, db, gameID, obj, objects.Area)
	if err != nil || area.Type != objects.Area {
		return true, err
	}
	var material bool
	err = db.QueryRowContext(ctx, `
		SELECT COALESCE(p.material, 0) <> 0 FROM maps m JOIN planes p ON p.game_id = m.game_id AND p.id = m.plane_id
		WHERE m.game_id = ? AND m.id = ?`, gameID, area.ID).Scan(&material)
	if errors.Is(err, sql.ErrNoRows) {
		return true, nil
	}
	return material, err
}

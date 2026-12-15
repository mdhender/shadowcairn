// Package objects represents Mysticora game objects (characters, groups,
// habitations, buildings, areas, items, skills, etc.) and provides reference
// parsing ("c#93011", "ar#1/12/34"), name lookup (GOB_by_Name), existence and
// position checks, and report display formatting.
//
// Ported from the lookup/display subset of mstd_game_object,
// mstd_game_object_list, and morg_player_order_execution.GOB_by_Name.
package objects

import (
	"fmt"
	"strconv"
	"strings"
)

// Type identifies a kind of game object, matching tfix_game_object.id_game_object.
type Type int

const (
	None           Type = 0  // gci_NO_GAME_OBJECT
	Advancement    Type = 1  // gci_ADVANCEMENT
	Ailment        Type = 2  // gci_AILMENT
	Alliance       Type = 3  // gci_ALLIANCE
	Area           Type = 4  // gci_AREA
	Building       Type = 5  // gci_BUILDING
	Character      Type = 6  // gci_CHARACTER
	Civilization   Type = 7  // gci_CIVILIZATION
	Dungeon        Type = 8  // gci_DUNGEON
	Duty           Type = 9  // gci_DUTY
	Estate         Type = 10 // gci_ESTATE
	Faith          Type = 11 // gci_FAITH
	Group          Type = 12 // gci_GROUP
	Habitation     Type = 13 // gci_HABITATION
	Item           Type = 14 // gci_ITEM
	Map            Type = 15 // gci_MAP
	Mutation       Type = 16 // gci_MUTATION
	People         Type = 17 // gci_PEOPLE
	Plane          Type = 18 // gci_PLANE
	Position       Type = 19 // gci_POSITION
	Race           Type = 20 // gci_RACE
	Realm          Type = 21 // gci_REALM
	Region         Type = 22 // gci_REGION
	Rumor          Type = 23 // gci_RUMOR
	RuralPopGroup  Type = 24 // gci_RURAL_POP_GROUP
	SoldierUnit    Type = 25 // gci_SOLDIER_UNIT
	SpellSymbol    Type = 26 // gci_SPELL_SYMBOL
	Story          Type = 27 // gci_STORY
	Title          Type = 28 // gci_TITLE
	UrbanPopGroup  Type = 29 // gci_URBAN_POP_GROUP
	Deed           Type = 30 // gci_DEED
	Skill          Type = 31 // gci_SKILL
	Language       Type = 32 // gci_LANGUAGE
	Trap           Type = 33 // gci_TRAP
	CharacterClass Type = 34 // gci_CHARACTER_CLASS
	SpecialAttack  Type = 35 // gci_SPECIAL_ATTACK
	SpecialAbility Type = 36 // gci_SPECIAL_ABILITY
	CharacterTrait Type = 37 // gci_CHARACTER_TRAIT
	Daytime        Type = 38 // gci_DAYTIME
	PhysicalAttack Type = 39 // gci_PHYSICAL_ATTACK

	MaxType Type = PhysicalAttack
)

// Object is a typed game-object handle (VBA Type Game_Object).
// For Area objects, ID is map_id, ID2 is x_coord_id, and ID3 is y_coord_id.
type Object struct {
	Type Type
	ID   int64
	ID2  int64
	ID3  int64
}

// New constructs a game object (Cvt_Gobject).
func New(t Type, id int64) Object {
	return Object{Type: t, ID: id}
}

// NewArea constructs an Area game object from map, x, and y coordinates.
func NewArea(mapID, x, y int64) Object {
	return Object{Type: Area, ID: mapID, ID2: x, ID3: y}
}

// IsZero reports whether o is an empty / no-game-object value.
func (o Object) IsZero() bool {
	return o.Type == None
}

// IsProper implements mstd_game_object.Is_Proper_Game_Object.
func (o Object) IsProper(idZeroValid bool) bool {
	if o.Type <= None || o.Type > MaxType {
		return false
	}
	if o.ID < 0 {
		return false
	}
	if o.ID == 0 && !idZeroValid {
		return false
	}
	return true
}

// Equal implements mstd_game_object.Is_Same_GObject.
func (o Object) Equal(other Object) bool {
	if o.Type != other.Type {
		return false
	}
	if o.Type == None {
		return true
	}
	return o.ID == other.ID && o.ID2 == other.ID2 && o.ID3 == other.ID3
}

// ParseCoordinate implements mstd_string_and_text.Parse_Coordinate_String.
// Accepts "map/x/y", "(map/x/y)", "x/y", or "(x/y)" (using defaultMap when
// only one "/" delimiter is present).
func ParseCoordinate(raw string, defaultMap int64) (Object, bool) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return Object{}, false
	}
	s = strings.ReplaceAll(s, "(", "")
	s = strings.ReplaceAll(s, ")", "")

	parts := strings.Split(s, "/")
	var mapID, x, y int64
	switch len(parts) {
	case 2:
		if defaultMap <= 0 {
			return Object{}, false
		}
		var err1, err2 error
		mapID = defaultMap
		x, err1 = strconv.ParseInt(strings.TrimSpace(parts[0]), 10, 64)
		y, err2 = strconv.ParseInt(strings.TrimSpace(parts[1]), 10, 64)
		if err1 != nil || err2 != nil {
			return Object{}, false
		}
	case 3:
		var err1, err2, err3 error
		mapID, err1 = strconv.ParseInt(strings.TrimSpace(parts[0]), 10, 64)
		x, err2 = strconv.ParseInt(strings.TrimSpace(parts[1]), 10, 64)
		y, err3 = strconv.ParseInt(strings.TrimSpace(parts[2]), 10, 64)
		if err1 != nil || err2 != nil || err3 != nil {
			return Object{}, false
		}
	default:
		return Object{}, false
	}

	if mapID < 0 || x < 0 || y < 0 {
		return Object{}, false
	}
	return NewArea(mapID, x, y), true
}

// FormatCoordinate formats an Area object as "map/x/y" (or "x/y" if omitMap).
func FormatCoordinate(o Object, omitMap bool) string {
	if omitMap {
		return fmt.Sprintf("%d/%d", o.ID2, o.ID3)
	}
	return fmt.Sprintf("%d/%d/%d", o.ID, o.ID2, o.ID3)
}

// List is a set-like slice of game objects (VBA Type Game_Object_List).
type List []Object

// Contains reports whether target is in l.
func (l List) Contains(target Object) bool {
	for _, o := range l {
		if o.Equal(target) {
			return true
		}
	}
	return false
}

// Combine implements mstd_game_object_list.Combine_GObject_List, returning a
// new deduplicated list containing all elements of l followed by those of other.
func (l List) Combine(other List) List {
	out := make(List, 0, len(l)+len(other))
	for _, o := range l {
		if !o.IsZero() && !out.Contains(o) {
			out = append(out, o)
		}
	}
	for _, o := range other {
		if !o.IsZero() && !out.Contains(o) {
			out = append(out, o)
		}
	}
	return out
}

// Remove implements mstd_game_object_list.Remove_GOB_from_GOL.
func (l List) Remove(target Object) List {
	out := make(List, 0, len(l))
	for _, o := range l {
		if !o.Equal(target) {
			out = append(out, o)
		}
	}
	return out
}

// FilterType returns all elements in l of the given Type (e.g. Characters_Of_GOL,
// Soldiers_Of_GOL).
func (l List) FilterType(t Type) List {
	var out List
	for _, o := range l {
		if o.Type == t {
			out = append(out, o)
		}
	}
	return out
}

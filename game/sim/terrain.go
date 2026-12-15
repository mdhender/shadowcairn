package sim

import (
	"context"
	"fmt"
	"math"
	"strings"

	"app/game/random"
)

// Direction constants matching mstd_global_constants.gci_DIRECTION_*.
const (
	DirNone      = 0
	DirNorth     = 1
	DirNorthEast = 2
	DirEast      = 3
	DirSouthEast = 4
	DirSouth     = 5
	DirSouthWest = 6
	DirWest      = 7
	DirNorthWest = 8
)

// Terrain category constants matching tfix_terrain_type_category.
const (
	TerrainCatLand  = 1
	TerrainCatOcean = 2
	TerrainCatLake  = 3
)

// AreaInfo holds an area's terrain, road, and river data (mstd_terrain_and_area & mstd_river).
type AreaInfo struct {
	MapID             int64
	X                 int64
	Y                 int64
	TerrainTypeID     int
	TerrainCategoryID int
	TerrainNameEN     string
	TerrainNameDE     string
	MovementCost      int
	RegionID          int64
	RiverEntries      byte
	RiverExits        byte
	RiverSides        byte
	RiverNavigable    bool
	Fords             byte
	Roads             byte
}

// NeighborCoords implements mstd_terrain_and_area.Get_Neighbor_Coords.
func NeighborCoords(x, y int64, dir int) (int64, int64) {
	switch dir {
	case DirNorth:
		return x, y - 1
	case DirNorthEast:
		return x + 1, y - 1
	case DirEast:
		return x + 1, y
	case DirSouthEast:
		return x + 1, y + 1
	case DirSouth:
		return x, y + 1
	case DirSouthWest:
		return x - 1, y + 1
	case DirWest:
		return x - 1, y
	case DirNorthWest:
		return x - 1, y - 1
	default:
		return x, y
	}
}

// OppositeDirection implements mstd_terrain_and_area.Opposite_Direction.
func OppositeDirection(dir int) int {
	if dir < 1 || dir > 8 {
		return DirNone
	}
	return (dir+3)%8 + 1
}

// DirectionTowards implements mstd_terrain_and_area.Direction_Towards (y increases southward).
func DirectionTowards(x1, y1, x2, y2 int64) int {
	if x1 == x2 && y1 == y2 {
		return DirNone
	}
	dx := float64(x2 - x1)
	dy := float64(y1 - y2) // invert y because y increases south
	angle := math.Atan2(dx, dy) * 180 / math.Pi
	if angle < 0 {
		angle += 360
	}
	switch {
	case angle < 22.5 || angle >= 337.5:
		return DirNorth
	case angle < 67.5:
		return DirNorthEast
	case angle < 112.5:
		return DirEast
	case angle < 157.5:
		return DirSouthEast
	case angle < 202.5:
		return DirSouth
	case angle < 247.5:
		return DirSouthWest
	case angle < 292.5:
		return DirWest
	default:
		return DirNorthWest
	}
}

// ParseDirections parses a movement direction string in English (N, NE, E, SE, S, SW, W, NW),
// German (N, NO, O, SO, S, SW, W, NW), or numeric (1-8) form.
func ParseDirections(raw string) ([]int, error) {
	s := strings.ToUpper(strings.TrimSpace(raw))
	if s == "" {
		return nil, fmt.Errorf("empty direction string")
	}
	// Replace common separators with spaces.
	replacer := strings.NewReplacer(",", " ", ";", " ", "-", " ", "/", " ")
	fields := strings.Fields(replacer.Replace(s))

	var dirs []int
	for _, tok := range fields {
		if d, ok := parseSingleDirToken(tok); ok {
			dirs = append(dirs, d)
			continue
		}
		// Support concatenated direction letters or digits (e.g. "NNE" or "123").
		for i := 0; i < len(tok); {
			if i+2 <= len(tok) {
				if d, ok := parseSingleDirToken(tok[i : i+2]); ok {
					dirs = append(dirs, d)
					i += 2
					continue
				}
			}
			if d, ok := parseSingleDirToken(tok[i : i+1]); ok {
				dirs = append(dirs, d)
				i++
				continue
			}
			return nil, fmt.Errorf("invalid direction token %q in %q", tok, raw)
		}
	}
	if len(dirs) == 0 {
		return nil, fmt.Errorf("no valid directions in %q", raw)
	}
	return dirs, nil
}

func parseSingleDirToken(tok string) (int, bool) {
	switch tok {
	case "N", "1":
		return DirNorth, true
	case "NE", "NO", "2":
		return DirNorthEast, true
	case "E", "O", "3":
		return DirEast, true
	case "SE", "SO", "4":
		return DirSouthEast, true
	case "S", "5":
		return DirSouth, true
	case "SW", "6":
		return DirSouthWest, true
	case "W", "7":
		return DirWest, true
	case "NW", "8":
		return DirNorthWest, true
	default:
		return DirNone, false
	}
}

// DirectionName returns the English and German abbreviation for a direction 1-8.
func DirectionName(dir int) (en, de string) {
	switch dir {
	case DirNorth:
		return "N", "N"
	case DirNorthEast:
		return "NE", "NO"
	case DirEast:
		return "E", "O"
	case DirSouthEast:
		return "SE", "SO"
	case DirSouth:
		return "S", "S"
	case DirSouthWest:
		return "SW", "SW"
	case DirWest:
		return "W", "W"
	case DirNorthWest:
		return "NW", "NW"
	default:
		return "?", "?"
	}
}

// LoadArea loads an area and its terrain metadata from the database.
func LoadArea(ctx context.Context, db DB, gameID, mapID, x, y int64) (AreaInfo, error) {
	var a AreaInfo
	var rEnt, rEx, rSid, rNav, fords, roads int
	err := db.QueryRowContext(ctx, `
		SELECT a.map_id, a.x_coord_id, a.y_coord_id,
		       COALESCE(a.terrain_type_id, 0),
		       COALESCE(tt.terrain_type_category_id, 1),
		       COALESCE(tt.terrain_type_name, ''),
		       COALESCE(tt.terrain_type_name_german, ''),
		       COALESCE(tt.movement_cost, 0),
		       COALESCE(a.region_id, 0),
		       COALESCE(a.river_entries, 0),
		       COALESCE(a.river_exits, 0),
		       COALESCE(a.river_sides, 0),
		       COALESCE(a.river_navigable, 0),
		       COALESCE(a.fords, 0),
		       COALESCE(a.roads, 0)
		FROM areas a
		LEFT JOIN terrain_types tt ON tt.id = a.terrain_type_id
		WHERE a.game_id = ? AND a.map_id = ? AND a.x_coord_id = ? AND a.y_coord_id = ?
	`, gameID, mapID, x, y).Scan(
		&a.MapID, &a.X, &a.Y,
		&a.TerrainTypeID, &a.TerrainCategoryID, &a.TerrainNameEN, &a.TerrainNameDE,
		&a.MovementCost, &a.RegionID,
		&rEnt, &rEx, &rSid, &rNav, &fords, &roads,
	)
	if err != nil {
		return AreaInfo{}, err
	}
	a.RiverEntries = byte(rEnt)
	a.RiverExits = byte(rEx)
	a.RiverSides = byte(rSid)
	a.RiverNavigable = rNav != 0
	a.Fords = byte(fords)
	a.Roads = byte(roads)
	return a, nil
}

// IsLand reports whether the area is passable land terrain (mstd_terrain_and_area.Is_Land_Terrain).
func (a AreaInfo) IsLand() bool {
	return a.TerrainCategoryID != TerrainCatOcean && a.TerrainCategoryID != TerrainCatLake && a.TerrainTypeID != 1 && a.TerrainTypeID != 13
}

// IsWater reports whether the area is ocean or lake terrain.
func (a AreaInfo) IsWater() bool {
	return !a.IsLand()
}

// RiverStructureByte combines river sides, entries, and exits into a single 8-bit mask
// (mstd_terrain_and_area.River_Structure_into_Single_Byte).
func (a AreaInfo) RiverStructureByte() byte {
	return a.RiverSides | a.RiverEntries | a.RiverExits
}

// HasRoad reports whether a road exits this area in direction dir (1-8).
func (a AreaInfo) HasRoad(dir int) bool {
	return random.BitCheck(a.Roads, dir-1)
}

// HasFord reports whether a ford crosses a river in direction dir (1-8).
func (a AreaInfo) HasFord(dir int) bool {
	return random.BitCheck(a.Fords, dir-1)
}

// HasRiverEdge reports whether a river runs along or crosses edge dir (1-8).
func (a AreaInfo) HasRiverEdge(dir int) bool {
	return random.BitCheck(a.RiverStructureByte(), dir-1)
}

// StepTimeCost returns the travel time in days to step from area `from` into
// adjacent area `to` along direction `dir` (1-8).
func StepTimeCost(from, to AreaInfo, dir int, useRoads bool) float64 {
	// Base cost: ~0.5 day per orthogonal area on flat grassland (movement_cost = 0).
	base := 0.5
	if dir == DirNorthEast || dir == DirSouthEast || dir == DirSouthWest || dir == DirNorthWest {
		base *= random.RootOf2
	}
	// terrain_types.movement_cost is negative for harder terrain (e.g. -2 forest, -6 mountains).
	terrainPenalty := 1.0 + math.Max(0, float64(-to.MovementCost))*0.15
	cost := base * terrainPenalty

	// Road bonus if both areas connect by road along this edge.
	opp := OppositeDirection(dir)
	if useRoads && (from.HasRoad(dir) || to.HasRoad(opp)) {
		cost *= 0.7
	}

	// River crossing penalty when crossing a river edge without a ford or road.
	if (from.HasRiverEdge(dir) || to.HasRiverEdge(opp)) && !from.HasFord(dir) && !to.HasFord(opp) && !(useRoads && (from.HasRoad(dir) || to.HasRoad(opp))) {
		cost += 0.25
	}

	return cost
}

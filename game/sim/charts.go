package sim

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"strings"

	"app/game/objects"
	"app/game/orders"
)

// ChartCell represents one tile in a rendered area chart (msim_chart / mod_map_routines).
type ChartCell struct {
	X             int64
	Y             int64
	TerrainTypeID int
	Symbol        rune
	Exists        bool
}

// RenderAreaChart loads a (2*radius+1) x (2*radius+1) grid centered on (centerX, centerY)
// and returns both the structured cells and a compact ASCII map representation.
func RenderAreaChart(ctx context.Context, db DB, gameID, mapID, centerX, centerY int64, radius int) ([][]ChartCell, string, error) {
	if radius < 0 {
		radius = 0
	}
	size := 2*radius + 1
	grid := make([][]ChartCell, size)
	var b strings.Builder

	for dy := -radius; dy <= radius; dy++ {
		row := make([]ChartCell, size)
		for dx := -radius; dx <= radius; dx++ {
			ax := centerX + int64(dx)
			ay := centerY + int64(dy)
			cell := ChartCell{X: ax, Y: ay, Symbol: ' '}
			a, err := LoadArea(ctx, db, gameID, mapID, ax, ay)
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				return nil, "", err
			}
			if err == nil {
				cell.Exists = true
				cell.TerrainTypeID = a.TerrainTypeID
				cell.Symbol = terrainSymbol(a.TerrainTypeID, a.IsWater())
			}
			row[dx+radius] = cell
			b.WriteRune(cell.Symbol) // strings.Builder writes never fail
		}
		grid[dy+radius] = row
		if dy < radius {
			b.WriteByte('\n') // strings.Builder writes never fail
		}
	}
	return grid, b.String(), nil
}

func terrainSymbol(terrainID int, water bool) rune {
	if water {
		return '~'
	}
	switch terrainID {
	case 2: // grassland
		return '.'
	case 3, 14: // forest, dense forest
		return 'T'
	case 4, 15: // hills, forest hills
		return '^'
	case 5, 11: // mountains, alpine
		return 'M'
	case 6: // marsh
		return '%'
	case 8: // desert
		return ':'
	case 9: // jungle
		return 'J'
	default:
		return ','
	}
}

// ActionChart implements myr_CHaRT (CHRT) / msim_chart.
// Runtime args: [0]=charter (char/group), [1]=days (optional).
func ActionChart(ctx context.Context, env *orders.ExecEnv, args []orders.Value) orders.ActionResult {
	idx := env.Order.FirstRuntimeParamIndex
	if len(args) <= idx {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "CHRT missing charter"}
	}
	db := env.Executor.DB
	gameID := env.Executor.GameID

	objType, objID := parseObjectArg(args[idx], int(objects.Character))
	ownerPos, err := gobPositionID(ctx, db, gameID, objType, objID)
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if objID <= 0 || ownerPos != env.PositionID {
		return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: objType, ExecutorID: objID, Message: "invalid CHRT executor"}
	}
	avail, err := GetGOBTimeLeft(ctx, db, gameID, objType, objID)
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if avail <= 0 {
		return orders.ActionResult{Status: orders.StatusUserError, UserErrorCode: orders.UserErrNotEnoughTime, ExecutorType: objType, ExecutorID: objID, Message: "not enough time left"}
	}
	// INTENT: Chart passes no location (Empty_Game_Object) but allows only an
	// area, so from 2003 legacy refused every CHRT with "you forgot to
	// ascertain a location" (order 1324, day 131). The order has no location
	// parameter, and the rules table says it is done in an area, so the
	// charter's own location must be an area, as in Movement_Main.
	charter := objects.Object{Type: objects.Type(objType), ID: objID}
	location, err := locationOf(ctx, db, gameID, charter)
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if res, ok := checkActionParameters(ctx, db, gameID, charter, objects.Object{}, chartCheck.at(location), env.Executor); !ok {
		return res
	}
	days := 0.5
	if len(args) > idx+1 && !args[idx+1].IsNull() && args[idx+1].Float64() > 0 {
		days = args[idx+1].Float64()
	}
	if days > avail {
		days = avail
	}

	mapID, x, y, err := moverCoords(ctx, db, gameID, objType, objID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) && !errors.Is(err, errBadTarget) {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if err != nil || mapID <= 0 {
		return orders.ActionResult{Status: orders.StatusUnsuccessful, ExecutorType: objType, ExecutorID: objID, Message: "no valid coordinates to chart"}
	}

	grid, ascii, err := RenderAreaChart(ctx, db, gameID, mapID, x, y, 2)
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	charted := 0
	for _, row := range grid {
		for _, cell := range row {
			if cell.Exists {
				charted++
			}
		}
	}

	if err := ReduceGOBTimeLeft(ctx, db, gameID, objType, objID, math.Min(avail, days)); err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if objType == int(objects.Character) {
		c, err := LoadCharacterState(ctx, db, gameID, objID)
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if err := insertCharacterEventReport(ctx, db, gameID, objID, env.Executor.Day,
			fmt.Sprintf("%s charted %d area(s) around (%d/%d):\n%s", c.NameEN, charted, x, y, ascii),
			fmt.Sprintf("%s kartografierte %d Gebiet(e) um (%d/%d):\n%s", c.NameDE, charted, x, y, ascii),
		); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
	}
	return orders.ActionResult{Status: orders.StatusSuccessful, ExecutorType: objType, ExecutorID: objID}
}

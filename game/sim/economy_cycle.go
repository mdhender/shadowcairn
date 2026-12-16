package sim

import (
	"context"
	"errors"
	"fmt"
	"math"

	"app/game/random"
)

const (
	marketMaxFoodPerInhabitant    = 0.3
	marketFoodGrowthPerInhabitant = 0.01
)

// EconomyCycleSummary records markets and item rows updated during a production cycle.
type EconomyCycleSummary struct {
	CyclesRun    int
	ItemsUpdated int
}

// RunEconomyCycle implements msim_day_end.Execute_Economy & msim_economy.Economy_Main
// for all maps/markets in gameID whenever last_production_module_date + production_cycle <= moduleDate.
func RunEconomyCycle(ctx context.Context, db DB, gameID int64, moduleDate int) (EconomyCycleSummary, error) {
	var summary EconomyCycleSummary

	st, err := LoadGameStatus(ctx, db, gameID)
	if err != nil {
		return summary, err
	}
	cycle := st.ProductionCycle
	if cycle <= 0 {
		cycle = 3
	}
	lastProd := st.LastProductionModuleDate
	if lastProd < st.ScenarioDateStart-1 {
		lastProd = st.ScenarioDateStart - 1
	}
	if lastProd == 0 && moduleDate > cycle {
		// Initialize baseline for legacy snapshots where last_production_module_date was not yet tracked.
		lastProd = moduleDate - cycle
	}

	for lastProd+cycle <= moduleDate {
		updated, err := stepMarketsOnce(ctx, db, gameID, float64(cycle))
		if err != nil {
			return summary, fmt.Errorf("economy cycle at day %d: %w", lastProd+cycle, err)
		}
		summary.CyclesRun++
		summary.ItemsUpdated += updated
		lastProd += cycle
		if _, err := db.ExecContext(ctx, `UPDATE games SET last_production_module_date = ? WHERE id = ?`, lastProd, gameID); err != nil {
			return summary, err
		}
	}

	return summary, nil
}

func stepMarketsOnce(ctx context.Context, db DB, gameID int64, cycleDays float64) (int, error) {
	// 1) Update market_x_items stock based on net (production_capacity - consumption) * cycleDays.
	res, err := db.ExecContext(ctx, `
		UPDATE market_x_items
		SET amount_stored = MIN(
				CASE WHEN COALESCE(maximum_limit, 0) > 0 THEN maximum_limit ELSE 1000000 END,
				MAX(
					COALESCE(minimum_limit, 0),
					COALESCE(amount_stored, 0) + (COALESCE(production_capacity, 0) - COALESCE(consumption, 0)) * ?
				)
			)
		WHERE game_id = ?
		  AND (COALESCE(production_capacity, 0) != 0 OR COALESCE(consumption, 0) != 0)
	`, cycleDays, gameID)
	if err != nil {
		return 0, err
	}
	n1, err := res.RowsAffected()
	if err != nil {
		return 0, err
	}

	// 2) Habitation food baseline regrowth (msim_day_end: min(inhabitants*0.3, old + inhabitants*0.01)).
	res2, err := db.ExecContext(ctx, `
		UPDATE market_x_items
		SET amount_stored = MIN(
			h.inhabitants * ?,
			COALESCE(market_x_items.amount_stored, 0) + h.inhabitants * ? * ?
		)
		FROM habitations h
		WHERE market_x_items.game_id = ?
		  AND market_x_items.item_id = ?
		  AND h.game_id = market_x_items.game_id
		  AND h.id = market_x_items.market_id
		  AND COALESCE(h.inhabitants, 0) > 0
		  AND COALESCE(market_x_items.amount_stored, 0) < h.inhabitants * ?
	`, marketMaxFoodPerInhabitant, marketFoodGrowthPerInhabitant, cycleDays, gameID, ItemFood, marketMaxFoodPerInhabitant)
	if err != nil {
		return int(n1), err
	}
	n2, err := res2.RowsAffected()
	if err != nil {
		return int(n1), err
	}

	// 3) Recompute scarcity-adjusted sale/buy prices for markets with defined limits.
	rows, err := db.QueryContext(ctx, `
		SELECT m.market_id, m.item_id, COALESCE(m.amount_stored, 0),
		       COALESCE(m.minimum_limit, 0), COALESCE(m.maximum_limit, 0),
		       COALESCE(m.local_price_factor, 1.0),
		       COALESCE(i.price, 0), COALESCE(i.min_price_factor, 0.5), COALESCE(i.max_price_factor, 2.0)
		FROM market_x_items m
		JOIN items i ON i.game_id = m.game_id AND i.id = m.item_id
		WHERE m.game_id = ? AND COALESCE(m.maximum_limit, 0) > COALESCE(m.minimum_limit, 0) AND COALESCE(i.price, 0) > 0
	`, gameID)
	if err != nil {
		return int(n1 + n2), err
	}
	type priceUpdate struct {
		marketID  int64
		itemID    int64
		salePrice float64
		buyPrice  float64
	}
	var updates []priceUpdate
	for rows.Next() {
		var mid, iid int64
		var stored, minL, maxL, localF, baseP, minF, maxF float64
		if err := rows.Scan(&mid, &iid, &stored, &minL, &maxL, &localF, &baseP, &minF, &maxF); err != nil {
			rows.Close() // the scan error is the one to report
			return int(n1 + n2), err
		}
		if localF <= 0 {
			localF = 1.0
		}
		if minF <= 0 {
			minF = 0.5
		}
		if maxF < minF {
			maxF = 2.0
		}
		// Fill ratio in [0, 1]: scarce stock -> higher price, abundant stock -> lower price.
		ratio := random.Clamp((stored-minL)/(maxL-minL), 0, 1)
		factor := maxF - ratio*(maxF-minF)
		midPrice := math.Round(baseP*localF*factor*100) / 100
		updates = append(updates, priceUpdate{
			marketID:  mid,
			itemID:    iid,
			salePrice: math.Round(midPrice*1.1*100) / 100,
			buyPrice:  math.Round(midPrice*0.9*100) / 100,
		})
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return int(n1 + n2), err
	}

	for _, u := range updates {
		if _, err := db.ExecContext(ctx, `
			UPDATE market_x_items SET sale_price = ?, buy_price = ?
			WHERE game_id = ? AND market_id = ? AND item_id = ?
		`, u.salePrice, u.buyPrice, gameID, u.marketID, u.itemID); err != nil {
			return int(n1 + n2), fmt.Errorf("update prices for market %d item %d: %w", u.marketID, u.itemID, err)
		}
	}

	return int(n1 + n2), nil
}

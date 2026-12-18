package home

import (
	"database/sql"
	"errors"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/game/calendar"
	"app/game/text"
	"app/models"
)

type gameDate struct {
	EN string `json:"en"`
	DE string `json:"de"`
}

type activeGame struct {
	ID                 int64    `json:"id"`
	Name               string   `json:"name"`
	NameGerman         string   `json:"name_german"`
	Trial              bool     `json:"trial"`
	AcceptNewPositions bool     `json:"accept_new_positions"`
	Date               gameDate `json:"date"`
}

type moveNewsItem struct {
	GameID       int64    `json:"game_id"`
	Date         gameDate `json:"date"`
	MovesSentOut int      `json:"moves_sent_out"`
	CreatedAt    string   `json:"created_at"`
}

// calendars loads each game's calendar once and writes its day numbers as
// fancy in-game dates, as the legacy move news did with ds_game_date_text.
type calendars struct {
	r     *web.Request
	byGID map[int64]calendar.Calendar
}

func (c *calendars) date(gameID int64, day int) (gameDate, error) {
	cal, ok := c.byGID[gameID]
	if !ok {
		var err error
		cal, err = calendar.LoadForGame(c.r, db.From(c.r), gameID)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return gameDate{}, err
		}
		c.byGID[gameID] = cal
	}
	if len(cal.Months) == 0 || day < 1 {
		return gameDate{}, nil
	}
	return gameDate{
		EN: cal.FormatFancy(day, text.English, true),
		DE: cal.FormatFancy(day, text.German, true),
	}, nil
}

func Show(r *web.Request) *web.Response {
	cals := &calendars{r: r, byGID: map[int64]calendar.Calendar{}}

	games, err := model.Query[models.Game]().With("scenario").Where("current_module_date", ">", 0).OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	active := make([]activeGame, 0, len(games))
	for _, g := range games {
		d, err := cals.date(g.ID, int(g.CurrentModuleDate))
		if err != nil {
			return web.Fail(err)
		}
		v := activeGame{ID: g.ID, Trial: g.TestMode, AcceptNewPositions: g.AcceptNewPositions, Date: d}
		if g.Scenario != nil {
			v.Name = g.Scenario.Name
			if g.Scenario.NameGerman != nil {
				v.NameGerman = *g.Scenario.NameGerman
			}
		}
		active = append(active, v)
	}

	posts, err := model.Query[models.NewsPost]().OrderByDesc("id").Limit(2).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	moveNews, err := latestMoveNews(r, cals)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Home", inertia.Props{
		"active_games": active,
		"news":         posts,
		"move_news":    moveNews,
	})
}

func latestMoveNews(r *web.Request, cals *calendars) ([]moveNewsItem, error) {
	rows, err := db.From(r).QueryContext(r,
		`SELECT game_id, game_date, moves_sent_out, COALESCE(created_at, '')
		 FROM game_move_logs ORDER BY id DESC LIMIT 5`,
	)
	if err != nil {
		return nil, err
	}
	news := make([]moveNewsItem, 0)
	var days []int
	for rows.Next() {
		var m moveNewsItem
		var day int
		if err := rows.Scan(&m.GameID, &day, &m.MovesSentOut, &m.CreatedAt); err != nil {
			rows.Close()
			return nil, err
		}
		news = append(news, m)
		days = append(days, day)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	for i := range news {
		if news[i].Date, err = cals.date(news[i].GameID, days[i]); err != nil {
			return nil, err
		}
	}
	return news, nil
}

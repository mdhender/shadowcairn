package news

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

	"app/handlers/locale"
	"app/models"
)

type moveNewsItem struct {
	GameID       int64  `json:"game_id"`
	GameDate     int    `json:"game_date"`
	MovesSentOut int    `json:"moves_sent_out"`
	CreatedAt    string `json:"created_at"`
}

type storeNewsForm struct {
	Title       string `json:"title"`
	TitleGerman string `json:"title_german"`
	Body        string `json:"body"`
	BodyGerman  string `json:"body_german"`
	Category    string `json:"category"`
	GameID      int64  `json:"game_id"`
}

func (f *storeNewsForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(200)),
		rule.Field(&f.Body, rule.Required),
	)
}

func Index(r *web.Request) *web.Response {
	posts, err := model.Query[models.NewsPost]().OrderByDesc("id").Limit(30).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	rows, err := db.From(r).QueryContext(r,
		`SELECT game_id, game_date, moves_sent_out, COALESCE(created_at, '')
		 FROM game_move_logs ORDER BY game_date DESC, id DESC LIMIT 20`,
	)
	if err != nil {
		return web.Fail(err)
	}
	defer rows.Close()

	moveNews := make([]moveNewsItem, 0)
	for rows.Next() {
		var m moveNewsItem
		if err := rows.Scan(&m.GameID, &m.GameDate, &m.MovesSentOut, &m.CreatedAt); err != nil {
			return web.Fail(err)
		}
		moveNews = append(moveNews, m)
	}

	return inertia.Render("News/Index", inertia.Props{
		"posts":     posts,
		"move_news": moveNews,
	})
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.AdminAccess()); err != nil {
		return web.Fail(err)
	}

	var form storeNewsForm
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	cat := strings.TrimSpace(form.Category)
	if cat == "" {
		cat = "news"
	}
	now := date.Now(r)
	post := models.NewsPost{
		Title:       strings.TrimSpace(form.Title),
		TitleGerman: strings.TrimSpace(form.TitleGerman),
		Body:        strings.TrimSpace(form.Body),
		BodyGerman:  strings.TrimSpace(form.BodyGerman),
		Category:    cat,
		PublishedAt: &now,
	}
	if form.GameID > 0 {
		gid := form.GameID
		post.GameID = &gid
	}
	if err := model.Create(r, &post); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", locale.Text(r, "News post published.", "Neuigkeit veröffentlicht."))
	return web.RedirectRoute("news.index")
}

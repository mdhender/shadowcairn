package rss

import (
	"encoding/xml"
	"fmt"
	"net/http"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/urls"
	"go.laravel.com/web"

	"app/models"
)

type rssFeed struct {
	XMLName xml.Name   `xml:"rss"`
	Version string     `xml:"version,attr"`
	Channel rssChannel `xml:"channel"`
}

type rssChannel struct {
	Title       string    `xml:"title"`
	Link        string    `xml:"link"`
	Description string    `xml:"description"`
	Items       []rssItem `xml:"item"`
}

type rssItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate,omitempty"`
	GUID        string `xml:"guid"`
}

// Index generates the Mysticora RSS 2.0 feed (mod_generate_RSS_feed),
// combining published news posts and game move logs.
func Index(r *web.Request) *web.Response {
	newsURL, err := urls.Route(r, "news.index")
	if err != nil {
		return web.Fail(err)
	}

	posts, err := model.Query[models.NewsPost]().OrderByDesc("id").Limit(25).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	items := make([]rssItem, 0, len(posts)+10)
	for _, p := range posts {
		pubDate := ""
		if p.PublishedAt != nil {
			pubDate = p.PublishedAt.UTC().Format(time.RFC1123Z)
		} else if p.CreatedAt != nil {
			pubDate = p.CreatedAt.UTC().Format(time.RFC1123Z)
		}
		title := p.Title
		if title == "" {
			title = fmt.Sprintf("Mysticora news #%d", p.ID)
		}
		items = append(items, rssItem{
			Title:       title,
			Link:        newsURL,
			Description: p.Body,
			PubDate:     pubDate,
			GUID:        fmt.Sprintf("news-%d", p.ID),
		})
	}

	rows, err := db.From(r).QueryContext(r,
		`SELECT id, game_id, game_date, moves_sent_out, COALESCE(created_at, '')
		 FROM game_move_logs ORDER BY game_date DESC, id DESC LIMIT 15`,
	)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var id, gameID int64
			var gameDate, moves int
			var created string
			if err := rows.Scan(&id, &gameID, &gameDate, &moves, &created); err == nil {
				items = append(items, rssItem{
					Title:       fmt.Sprintf("Game #%d — Day %d simulated", gameID, gameDate),
					Link:        newsURL,
					Description: fmt.Sprintf("Game #%d completed day %d with %d move(s) processed.", gameID, gameDate, moves),
					GUID:        fmt.Sprintf("movelog-%d", id),
				})
			}
		}
	}

	feed := rssFeed{
		Version: "2.0",
		Channel: rssChannel{
			Title:       "Mysticora News & Move Updates",
			Link:        newsURL,
			Description: "Latest announcements and daily simulation updates for Mysticora.",
			Items:       items,
		},
	}

	payload, err := xml.MarshalIndent(feed, "", "  ")
	if err != nil {
		return web.Fail(err)
	}
	body := append([]byte(xml.Header), payload...)
	return &web.Response{
		Status: http.StatusOK,
		Header: http.Header{"Content-Type": {"application/rss+xml; charset=utf-8"}},
		Body:   body,
	}
}

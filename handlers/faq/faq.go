package faq

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type faqItem struct {
	ID             int64  `json:"id"`
	Category       string `json:"category"`
	Question       string `json:"question"`
	QuestionGerman string `json:"question_german"`
	Answer         string `json:"answer"`
	AnswerGerman   string `json:"answer_german"`
}

var defaultFAQs = []faqItem{
	{
		ID:             1,
		Category:       "getting_started",
		Question:       "How do I start playing Mysticora?",
		QuestionGerman: "Wie fange ich an, Mysticora zu spielen?",
		Answer:         "Register a player account, create a starting position in the Setup System, submit it for import, and then submit daily orders from the Moves page.",
		AnswerGerman:   "Registriere ein Spielerkonto, erstelle eine Startposition im Setup-System, reiche sie ein und sende dann tägliche Befehle über die Zug-Seite.",
	},
	{
		ID:             2,
		Category:       "orders",
		Question:       "Can I submit orders in English or German?",
		QuestionGerman: "Kann ich Befehle auf Englisch oder Deutsch einreichen?",
		Answer:         "Yes. Both the order compiler and turn reports support English and German natively.",
		AnswerGerman:   "Ja. Sowohl der Befehls-Compiler als auch die Auswertungen unterstützen Englisch und Deutsch.",
	},
	{
		ID:             3,
		Category:       "accounts",
		Question:       "How do holiday substitutes work?",
		QuestionGerman: "Wie funktioniert die Urlaubsvertretung?",
		Answer:         "In your Account settings, set a holiday date window or permanent substitute toggle, and assign a substitute account number to each position.",
		AnswerGerman:   "In deinen Kontoeinstellungen kannst du einen Urlaubszeitraum oder eine dauerhafte Vertretung aktivieren und jeder Position ein Vertretungskonto zuweisen.",
	},
}

func Index(r *web.Request) *web.Response {
	entries, err := model.Query[models.FaqEntry]().OrderBy("sort_order").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	items := make([]faqItem, 0, len(entries))
	for _, e := range entries {
		items = append(items, faqItem{
			ID:             e.ID,
			Category:       e.Category,
			Question:       e.Question,
			QuestionGerman: e.QuestionGerman,
			Answer:         e.Answer,
			AnswerGerman:   e.AnswerGerman,
		})
	}
	if len(items) == 0 {
		items = defaultFAQs
	}

	return inertia.Render("Faq/Index", inertia.Props{
		"entries": items,
	})
}

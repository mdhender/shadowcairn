package bugs

import (
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/locale"
	"app/models"
)

type storeBugForm struct {
	GameID      int64  `json:"game_id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Category    string `json:"category"`
	Severity    string `json:"severity"`
}

func (f *storeBugForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(200)),
		rule.Field(&f.Description, rule.Required, rule.Max(4000)),
		rule.Field(&f.Severity, rule.In("", "low", "medium", "high")),
	)
}

type updateBugForm struct {
	Status          string `json:"status"`
	ResolutionNotes string `json:"resolution_notes"`
}

func (f *updateBugForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Status, rule.Required, rule.In("open", "in_progress", "resolved", "closed")),
		rule.Field(&f.ResolutionNotes, rule.Max(2000)),
	)
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return web.Fail(auth.ErrUnauthenticated)
	}

	bugs, err := model.Query[models.BugReport]().OrderByDesc("id").Limit(100).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	isAdmin, _ := auth.Can(r, models.AdminAccess())

	return inertia.Render("Bugs/Index", inertia.Props{
		"bugs":            bugs,
		"current_user_id": user.ID,
		"is_admin":        isAdmin,
	})
}

func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return web.Fail(auth.ErrUnauthenticated)
	}

	var form storeBugForm
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	category := strings.TrimSpace(form.Category)
	if category == "" {
		category = "gameplay"
	}
	severity := strings.TrimSpace(form.Severity)
	if severity == "" {
		severity = "medium"
	}

	bug := models.BugReport{
		UserID:      user.ID,
		Title:       strings.TrimSpace(form.Title),
		Description: strings.TrimSpace(form.Description),
		Category:    category,
		Severity:    severity,
		Status:      "open",
	}
	if form.GameID > 0 {
		gid := form.GameID
		bug.GameID = &gid
	}
	if err := model.Create(r, &bug); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", locale.Text(r, "Bug report submitted.", "Fehlerbericht eingereicht."))
	return web.RedirectRoute("bugs.index")
}

func Update(r *web.Request) *web.Response {
	bug, err := model.FromRoute[models.BugReport](r, "bug")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.UpdateBugReport(&bug)); err != nil {
		return web.Fail(err)
	}

	var form updateBugForm
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	bug.Status = form.Status
	bug.ResolutionNotes = strings.TrimSpace(form.ResolutionNotes)
	if err := model.Save(r, &bug); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", locale.Text(r, "Bug report updated.", "Fehlerbericht aktualisiert."))
	return web.RedirectRoute("bugs.index")
}

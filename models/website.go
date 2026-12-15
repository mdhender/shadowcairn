package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

type NewsPost struct {
	ID          int64      `json:"id"`
	Title       string     `json:"title"`
	TitleGerman string     `json:"title_german" db:",default"`
	Body        string     `json:"body"`
	BodyGerman  string     `json:"body_german" db:",default"`
	Category    string     `json:"category" db:",default"`
	GameID      *int64     `json:"game_id"`
	PublishedAt *time.Time `json:"published_at"`
	CreatedAt   *time.Time `json:"created_at"`
	UpdatedAt   *time.Time `json:"updated_at"`
}

type FaqEntry struct {
	ID             int64      `json:"id"`
	Category       string     `json:"category" db:",default"`
	Question       string     `json:"question"`
	QuestionGerman string     `json:"question_german" db:",default"`
	Answer         string     `json:"answer"`
	AnswerGerman   string     `json:"answer_german" db:",default"`
	SortOrder      int64      `json:"sort_order" db:",default"`
	CreatedAt      *time.Time `json:"created_at"`
	UpdatedAt      *time.Time `json:"updated_at"`
}

type BugReport struct {
	ID              int64      `json:"id"`
	UserID          int64      `json:"user_id"`
	GameID          *int64     `json:"game_id"`
	Title           string     `json:"title"`
	Description     string     `json:"description"`
	Category        string     `json:"category" db:",default"`
	Severity        string     `json:"severity" db:",default"`
	Status          string     `json:"status" db:",default"`
	ResolutionNotes string     `json:"resolution_notes" db:",default"`
	CreatedAt       *time.Time `json:"created_at"`
	UpdatedAt       *time.Time `json:"updated_at"`
}

func UpdateBugReport(bug *BugReport) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		if user == nil || bug == nil {
			return auth.Allow(false)
		}
		if bug.UserID == user.ID {
			return auth.Allow(true)
		}
		return isUserAdmin(ctx, user)
	}
}

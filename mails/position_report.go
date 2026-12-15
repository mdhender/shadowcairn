package mails

import (
	"fmt"

	"go.laravel.com/mail"

	"app/game/reports"
)

// PositionReport emails a player's generated turn report as plain text.
type PositionReport struct {
	Report *reports.PositionReport
}

func (m PositionReport) Build() mail.Message {
	if m.Report == nil {
		return mail.Message{
			Subject: "Mysticora Turn Report",
			Text:    "",
		}
	}

	var subject string
	if m.Report.Lang.IsGerman() {
		subject = fmt.Sprintf("Mysticora Auswertung — Spiel %d, Position %d (%s)",
			m.Report.GameID, m.Report.PositionID, m.Report.ReportDateFancy)
	} else {
		subject = fmt.Sprintf("Mysticora Turn Report — Game %d, Position %d (%s)",
			m.Report.GameID, m.Report.PositionID, m.Report.ReportDateFancy)
	}

	return mail.Message{
		Subject: subject,
		Text:    m.Report.RenderText(),
	}
}

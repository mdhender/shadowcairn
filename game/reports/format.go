package reports

import (
	"fmt"
	"math"
	"strings"
	"unicode/utf8"

	"app/game/objects"
	"app/game/text"
)

const defaultLineWidth = 78

// ReportRound implements mstd_report.Report_Round, rounding val to decimals
// places (default 2).
func ReportRound(val float64, decimals int) float64 {
	if decimals < 0 {
		decimals = 0
	}
	pow := math.Pow(10, float64(decimals))
	return math.Round(val*pow) / pow
}

// HorizontalRule implements mstd_report.Horizontal_Rule.
func HorizontalRule(width int) string {
	if width <= 0 {
		width = defaultLineWidth
	}
	return strings.Repeat("-", width)
}

// CentrifyText implements mstd_report.Centrify_Text, centering s within width
// characters using leading spaces.
func CentrifyText(s string, width int) string {
	if width <= 0 {
		width = defaultLineWidth
	}
	n := utf8.RuneCountInString(s)
	if n >= width {
		return s
	}
	pad := (width - n) / 2
	return strings.Repeat(" ", pad) + s
}

// FormatOrderExecutionStatus implements morg_player_report_std.Show_Player_Order_Execution_Status
// and Shorten_Player_Order_Execution_Status.
func FormatOrderExecutionStatus(status, userError string) string {
	if strings.TrimSpace(userError) != "" {
		return strings.TrimSpace(userError)
	}
	s := strings.TrimSpace(status)
	if idx := strings.Index(s, " ("); idx > 0 {
		return strings.TrimSpace(s[:idx])
	}
	return s
}

// IntroductoryReportLine implements mstd_report.Introductory_Report_Line.
func IntroductoryReportLine(actingName, actionVerb, fancyDate string, lang text.Lang) string {
	if lang.IsGerman() {
		return fmt.Sprintf("Am %s %s %s.", fancyDate, actionVerb, actingName)
	}
	return fmt.Sprintf("On %s %s %s.", fancyDate, actingName, actionVerb)
}

// FormatEventLetter implements mstd_report.Player_Event_Report_As_Letter.
func FormatEventLetter(body, signature, fancyDate string, lang text.Lang) string {
	var b strings.Builder
	if fancyDate != "" {
		b.WriteString(fancyDate)
		b.WriteString("\n\n")
	}
	b.WriteString(strings.TrimSpace(body))
	if signature != "" {
		b.WriteString("\n\n")
		if lang.IsGerman() {
			b.WriteString("Gezeichnet, ")
		} else {
			b.WriteString("Signed, ")
		}
		b.WriteString(signature)
	}
	return b.String()
}

// ReportTypeForObject implements mstd_report.Report_Type_for_GOB, mapping a
// game object type to its legacy tfix_report_type ID.
func ReportTypeForObject(t objects.Type) int {
	switch t {
	case objects.Character:
		return 1
	case objects.Group:
		return 2
	case objects.Building:
		return 3
	case objects.Habitation:
		return 4
	case objects.Estate:
		return 5
	default:
		return 0
	}
}

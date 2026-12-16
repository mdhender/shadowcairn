package reports

import (
	"fmt"
	"math"
	"strings"
	"unicode/utf8"

	"app/game/objects"
	"app/game/random"
	"app/game/text"
)

const defaultLineWidth = 78

// AttributeExactness is cn_PLAYER_REPORT_ATTRIBUTE_EXACTNESS, the exactness
// of attributes, skill levels and morale: two leading digits and a third in
// steps of 5, so 2.9466667 shows as 2.95.
const AttributeExactness = 2.2

// ReportRound implements mstd_report.Report_Round: it keeps the leading digits
// of val. A fraction in digits keeps one more digit in steps of 5 (about .3)
// or 2 (about .7), and the result never drops below val's leading power of ten.
func ReportRound(val, digits float64) float64 {
	if val == 0 {
		return 0
	}
	digits = max(digits, 0)
	order := math.Floor(math.Log10(math.Abs(val))) + 1
	whole := math.Trunc(digits)
	switch f := random.Frac(digits); {
	case f < math.Log10(2)/2:
		digits = whole
	case f < (math.Log10(2)+math.Log10(5))/2:
		digits = whole + math.Log10(2)
	case f < math.Log10(5)+(1-math.Log10(5))/2:
		digits = whole + math.Log10(5)
	default:
		digits = whole + 1
	}
	result := max(random.Round(math.Abs(val), digits-order), math.Pow(10, order-1))
	return math.Copysign(random.Round(result, 12), val)
}

// FormatPercent shows a fraction as the legacy reports show health and
// freshness: a percentage with two decimals, such as 96.44%.
func FormatPercent(fraction float64, lang text.Lang) string {
	return text.FormatNumber(fraction*100, lang, 2, false) + "%"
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

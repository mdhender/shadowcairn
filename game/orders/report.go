package orders

import (
	"fmt"
	"math"
	"strings"
	"unicode/utf8"
)

// Text is a message in both report languages.
type Text struct {
	English string
	German  string
}

func (t Text) in(german bool) string {
	if german {
		return t.German
	}
	return t.English
}

func (t Text) empty() bool { return t.English == "" && t.German == "" }

// then joins two texts with sep, as the legacy compiler built its results.
func (t Text) then(sep string, u Text) Text {
	return Text{t.English + sep + u.English, t.German + sep + u.German}
}

func both(s string) Text { return Text{s, s} }

// The compilation report is laid out for a fixed-width font: each line number
// and order, then the compiler's comment in a right-hand column, or on the next
// line when it does not fit.
const (
	pageWidth   = 90
	rightMargin = 0.25
	commentCol  = 67 // int(pageWidth * (1 - rightMargin))
	indent      = "     "
)

func reportLine(n int, line, comment string) string {
	s := fmt.Sprintf("%03d: %s", n, line)
	ls, lc := utf8.RuneCountInString(s), utf8.RuneCountInString(comment)
	if ls+lc >= pageWidth || float64(lc) > pageWidth*rightMargin || ls >= commentCol {
		return s + "\n" + strings.Repeat(" ", strings.IndexByte(s, ' ')+1) + comment
	}
	return s + strings.Repeat(" ", commentCol-ls) + comment
}

func rule(width int) string { return strings.Repeat("-", width) }

func centered(s string) string {
	return strings.Repeat(" ", max(0, pageWidth-utf8.RuneCountInString(s))/2) + s
}

// decimal formats x with the given number of decimals in the report language.
func decimal(x float64, places int, german bool) string {
	s := fmt.Sprintf("%.*f", places, x)
	if german {
		s = strings.Replace(s, ".", ",", 1)
	}
	return s
}

// orderCount formats a line's billed orders: "1", or "0.10" when fractional.
func orderCount(x float64, german bool) string {
	x = math.Round(x*100) / 100
	if x != math.Trunc(x) {
		return decimal(x, 2, german)
	}
	return decimal(x, 0, german)
}

func ordinal(n int, german bool) string {
	if german {
		return fmt.Sprintf("%d.", n)
	}
	suffix := "th"
	if n%100 < 11 || n%100 > 13 {
		switch n % 10 {
		case 1:
			suffix = "st"
		case 2:
			suffix = "nd"
		case 3:
			suffix = "rd"
		}
	}
	return fmt.Sprintf("%d%s", n, suffix)
}

// Messages, worded as in the legacy reports.
var (
	msgOK                = both("OK")
	msgSyntax            = Text{"syntax error: ", "Syntaxfehler: "}
	msgUnknownConstant   = Text{"syntax error: unknown order constant", "Syntaxfehler: unbekannte Befehlskonstante"}
	msgOrderParameters   = Text{"syntax error in order parameters", "Syntaxfehler in Befehlsparametern"}
	msgExprParameters    = Text{"syntax error in expression parameters", "Syntaxfehler in Ausdruckparametern"}
	msgNoOrder           = Text{"syntax error: unknown or no order called", "Syntaxfehler: unbekannter oder kein Befehl aufgerufen"}
	msgCondition         = Text{"syntax error in order line conditional", "Syntaxfehler in Bedingung für Befehlszeile"}
	msgNotCompiled       = Text{indent + "Line was not compiled because of ", indent + "Zeile wurde nicht kompiliert wegen "}
	msgWaiting           = Text{"waiting for 2nd pass", "warte auf 2. Durchlauf"}
	msgDuplicateTag      = Text{"duplicate tag found - not recorded", "doppelte Markierung gefunden - nicht gespeichert"}
	msgWrongDate         = Text{"wrong date number or format", "falsche Datumszahl oder -format"}
	msgMultipleOrders    = Text{"only one action order is allowed per line", "nur ein Aktionsbefehl pro Zeile ist erlaubt"}
	msgSecondPassStart   = Text{"\nStarting 2nd compilation pass:", "\nBeginne 2. Kompilierungsdurchlauf:"}
	msgSecondPassEnd     = Text{"2nd compilation pass done.\n", "2. Kompilierungsdurchlauf beendet.\n"}
	msgSeeFirstPass      = Text{"(see line in 1st pass)", "(siehe Zeile im 1. Durchlauf)"}
	msgSyntaxErrorsTotal = Text{
		"Number of syntax errors = %d, counting as %s orders for billing.\nTotal of successfully compiled lines count as %s orders for billing.\nSum of orders for billing = %s",
		"Anzahl der Syntaxfehler = %d, zählen als %s Befehle für Rechnungszwecke.\nDie Gesamtmenge der erfolgreich kompilierten Zeilen zählen als %s Befehle für Rechnungszwecke.\nGesamtsumme der Befehle für Rechnungszwecke = %s",
	}
)

func msgUnknownOrder(name string) Text {
	return Text{"unknown order named '" + name + "'", "unbekannter Befehl mit Namen '" + name + "'"}
}

func msgTagRecorded(label string) Text {
	return Text{"tag recorded (" + label + ")", "Markierung gespeichert (" + label + ")"}
}

func msgTagNotFound(label string) Text {
	return Text{"syntax error: tag (" + label + ") not found", "Syntaxfehler: Markierung (" + label + ") nicht gefunden"}
}

func msgNoExecutor(o *Order, n int) Text {
	return Text{
		fmt.Sprintf("The player order '%s' needs a proper name or id for the %s parameter in order to determine its executor.", o.Name, ordinal(n, false)),
		fmt.Sprintf("Der Spielerbefehl '%s' braucht einen bestimmenden Namen oder Nummer in seinem %s Parameter um das ausführende Objekt zu bestimmten.", o.NameDE, ordinal(n, true)),
	}
}

func msgCount(x float64) Text {
	return Text{"no. of orders=" + orderCount(x, false), "Befehlsanzahl=" + orderCount(x, true)}
}

func msgResult(v value) Text {
	if v.kind == kindBool || v.missing() {
		if v.num != 0 {
			return Text{"OK result=YES", "OK Ergebnis=JA"}
		}
		return Text{"OK result=NO", "OK Ergebnis=NEIN"}
	}
	return Text{"OK result=" + v.format(false), "OK Ergebnis=" + v.format(true)}
}

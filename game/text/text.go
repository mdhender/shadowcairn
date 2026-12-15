package text

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// TextList holds a bilingual English/German string pair (VBA Type Text_List).
type TextList struct {
	EN string
	DE string
}

// New constructs a TextList from English and German strings.
func New(en, de string) TextList {
	return TextList{EN: en, DE: de}
}

// IsEmpty reports whether both English and German texts are empty.
func (t TextList) IsEmpty() bool {
	return t.EN == "" && t.DE == ""
}

// Choose returns the German text when lang is German, and the English text otherwise.
func (t TextList) Choose(lang Lang) string {
	if lang.IsGerman() {
		return t.DE
	}
	return t.EN
}

// Concat implements mstd_string_and_text.Concat_Texts.
func Concat(a, b TextList, capitalize bool, sep string) TextList {
	if capitalize {
		return TextList{
			EN: ConcatSentences(Capitalize(a.EN)+sep, Capitalize(b.EN)),
			DE: ConcatSentences(Capitalize(a.DE)+sep, Capitalize(b.DE)),
		}
	}
	return TextList{
		EN: ConcatSentences(a.EN+sep, b.EN),
		DE: ConcatSentences(a.DE+sep, b.DE),
	}
}

// ConcatNonEmpty implements mstd_string_and_text.Concat_Texts_Empty.
func ConcatNonEmpty(a, b TextList, capitalize bool, sep string) TextList {
	if a.IsEmpty() {
		return b
	}
	if b.IsEmpty() {
		return a
	}
	return Concat(a, b, capitalize, sep)
}

// ConcatSentences implements mstd_string_and_text.Concat_Sentences.
func ConcatSentences(s1, s2 string) string {
	trimmed := strings.TrimRight(s1, " ")
	if trimmed == "" {
		return s1 + s2
	}
	last := trimmed[len(trimmed)-1]
	switch last {
	case '.', ';', ':', ',', '!', '?', '\'', '"':
		return trimmed + " " + strings.TrimLeft(s2, " ")
	case ')':
		right := strings.TrimLeft(s2, " ")
		if right != "" && strings.ContainsRune(".;:,)!?'\"", rune(right[0])) {
			return trimmed + right
		}
		return trimmed + " " + right
	default:
		return s1 + s2
	}
}

// InsertCR implements mstd_string_and_text.Text_List_Insert_CR.
func InsertCR(t TextList, count int) TextList {
	for range count {
		t = Concat(t, TextList{EN: "\r\n", DE: "\r\n"}, false, "")
	}
	return t
}

// FullStop implements mstd_string_and_text.Text_List_Full_Stop.
func FullStop(t TextList) TextList {
	if !strings.HasSuffix(t.EN, ".") {
		t.EN += "."
	}
	if !strings.HasSuffix(t.DE, ".") {
		t.DE += "."
	}
	return t
}

// Capitalize implements mstd_string_and_text.Capitalize, uppercasing the first
// rune if it is a lowercase ASCII letter or German umlaut (ä, ö, ü).
func Capitalize(s string) string {
	if s == "" {
		return ""
	}
	r, size := utf8.DecodeRuneInString(s)
	if (r >= 'a' && r <= 'z') || r == 'ä' || r == 'ö' || r == 'ü' {
		return string(unicode.ToUpper(r)) + s[size:]
	}
	return s
}

// CapitalizeTextList implements mstd_string_and_text.Capitalize_Text_List.
func CapitalizeTextList(t TextList) TextList {
	return TextList{
		EN: Capitalize(t.EN),
		DE: Capitalize(t.DE),
	}
}

// InBrackets implements mstd_string_and_text.String_In_Brackets.
func InBrackets(s string) string {
	return "(" + s + ")"
}

// StandardString implements mstd_string_and_text.Create_Standard_String:
// trims whitespace, collapses repeated spaces, and uppercases.
func StandardString(s string) string {
	s = strings.TrimSpace(s)
	for strings.Contains(s, "  ") {
		s = strings.ReplaceAll(s, "  ", " ")
	}
	return strings.ToUpper(s)
}

// Convert7BitUmlauts implements mstd_string_and_text.Convert_7Bit_Encoding_Umlauts.
func Convert7BitUmlauts(s string) string {
	replacer := strings.NewReplacer(
		"=DF", "ß",
		"=FC", "ü",
		"=DC", "Ü",
		"=F6", "ö",
		"=D6", "Ö",
		"=E4", "ä",
		"=C4", "Ä",
		"=A7", "§",
	)
	return replacer.Replace(s)
}

// FormatNumber formats a number using English (`.` decimal, `,` thousands) or
// German (`,` decimal, `.` thousands) separators. Pass decimals < 0 to format
// with the shortest non-exponential representation.
func FormatNumber(n float64, lang Lang, decimals int, thousands bool) string {
	if math.IsNaN(n) || math.IsInf(n, 0) {
		return "?"
	}
	var raw string
	if decimals < 0 {
		raw = strconv.FormatFloat(n, 'f', -1, 64)
	} else {
		raw = strconv.FormatFloat(n, 'f', decimals, 64)
	}
	neg := strings.HasPrefix(raw, "-")
	if neg {
		raw = raw[1:]
	}
	intPart, fracPart, hasFrac := strings.Cut(raw, ".")

	decSep := "."
	thouSep := ","
	if lang.IsGerman() {
		decSep = ","
		thouSep = "."
	}
	if thousands && len(intPart) > 3 {
		var b strings.Builder
		rem := len(intPart) % 3
		if rem > 0 {
			b.WriteString(intPart[:rem])
		}
		for i := rem; i < len(intPart); i += 3 {
			if b.Len() > 0 {
				b.WriteString(thouSep)
			}
			b.WriteString(intPart[i : i+3])
		}
		intPart = b.String()
	}

	var out strings.Builder
	if neg {
		out.WriteByte('-')
	}
	out.WriteString(intPart)
	if hasFrac {
		out.WriteString(decSep)
		out.WriteString(fracPart)
	}
	return out.String()
}

// FractionalLiteral implements mstd_string_and_text.Fractional_Part_Literal_Description.
func FractionalLiteral(fraction float64) string {
	f := math.Abs(fraction - math.Trunc(fraction))
	bestErr := f
	best := ""
	denoms := []int{2, 3, 4, 5, 6, 8, 10, 12}
	for _, d := range denoms {
		for num := 1; num < d; num++ {
			err := math.Abs(f - float64(num)/float64(d))
			if err < bestErr {
				bestErr = err
				best = fmt.Sprintf(" %d/%d", num, d)
			}
		}
	}
	return best
}

// NumberDescription implements mstd_string_and_text.Number_Description.
// Pass empty zeroWord or oneWord to use the legacy defaults ("no"/"kein", "one"/"ein").
func NumberDescription(n float64, lang Lang, zeroWord, oneWord string) string {
	if math.IsNaN(n) || math.IsInf(n, 0) {
		return "?"
	}
	if zeroWord == "" {
		if lang.IsGerman() {
			zeroWord = "kein"
		} else {
			zeroWord = "no"
		}
	}
	if oneWord == "" {
		if lang.IsGerman() {
			oneWord = "ein"
		} else {
			oneWord = "one"
		}
	}

	if n < 0 {
		return FormatNumber(n, lang, -1, false)
	}
	if n == 0 {
		return zeroWord
	}

	fracDesc := ""
	if n != math.Trunc(n) {
		fracDesc = FractionalLiteral(n)
	}
	whole := int64(math.Trunc(n))
	var intDesc string
	if fracDesc != "" {
		if whole != 0 {
			intDesc = strconv.FormatInt(whole, 10)
		}
	} else {
		intDesc = wholeNumberWord(whole, lang, oneWord)
	}
	return strings.TrimLeft(intDesc+fracDesc, " ")
}

// NumberDescriptionTextList implements mstd_string_and_text.Number_Description_Text_List.
func NumberDescriptionTextList(n float64, zeroEN, zeroDE, oneEN, oneDE string) TextList {
	return TextList{
		EN: NumberDescription(n, English, zeroEN, oneEN),
		DE: NumberDescription(n, German, zeroDE, oneDE),
	}
}

func wholeNumberWord(n int64, lang Lang, oneWord string) string {
	if n == 1 {
		return oneWord
	}
	en := []string{"", "", "two", "three", "four", "five", "six", "seven", "eight", "nine", "ten", "eleven", "twelve"}
	de := []string{"", "", "zwei", "drei", "vier", "fünf", "sechs", "sieben", "acht", "neun", "zehn", "elf", "zwölf"}
	if n >= 2 && n <= 12 {
		if lang.IsGerman() {
			return de[n]
		}
		return en[n]
	}
	return strconv.FormatInt(n, 10)
}

// OrdinalityAppend implements mstd_string_and_text.Ordinality_Append.
func OrdinalityAppend(n int, lang Lang) string {
	if lang.IsGerman() {
		return "."
	}
	if n < 0 {
		n = -n
	}
	switch n % 100 {
	case 11, 12, 13:
		return "th"
	}
	switch n % 10 {
	case 1:
		return "st"
	case 2:
		return "nd"
	case 3:
		return "rd"
	default:
		return "th"
	}
}

// NameList accumulates bilingual names and quantities for natural-language
// enumeration ("A, two B and C" / "A, zwei B und C"), matching VBA Name_List.
type NameList struct {
	entries []nameListEntry
}

type nameListEntry struct {
	name   TextList
	amount int
}

// Add appends name with the given amount (must be > 0 and non-empty).
func (nl *NameList) Add(name TextList, amount int) {
	if name.IsEmpty() || amount <= 0 {
		return
	}
	nl.entries = append(nl.entries, nameListEntry{name: name, amount: amount})
}

// Count returns the number of entries added to the list.
func (nl *NameList) Count() int {
	return len(nl.entries)
}

// Output implements mstd_string_and_text.Name_List_Output, collapsing duplicate
// names in the target language by summing their amounts.
func (nl *NameList) Output(lang Lang) string {
	if len(nl.entries) == 0 {
		return ""
	}
	type item struct {
		label  string
		amount int
	}
	var merged []item
	indexByLabel := make(map[string]int, len(nl.entries))
	for _, e := range nl.entries {
		label := e.name.Choose(lang)
		if idx, ok := indexByLabel[label]; ok {
			merged[idx].amount += e.amount
		} else {
			indexByLabel[label] = len(merged)
			merged = append(merged, item{label: label, amount: e.amount})
		}
	}

	conj := " and "
	if lang.IsGerman() {
		conj = " und "
	}

	var b strings.Builder
	for i, it := range merged {
		if i > 0 {
			if i == len(merged)-1 {
				b.WriteString(conj)
			} else {
				b.WriteString(", ")
			}
		}
		if it.amount > 1 {
			b.WriteString(NumberDescription(float64(it.amount), lang, "", ""))
			b.WriteByte(' ')
		}
		b.WriteString(it.label)
	}
	return b.String()
}

// LevelSet selects one of the standard qualitative scales in LevelsAsStandardText.
type LevelSet int

const (
	LevelsABitToALot   LevelSet = 1 // gci_TEXT_LEVELS_A_BIT_TO_A_LOT
	LevelsFewToMany    LevelSet = 2 // gci_TEXT_LEVELS_FEW_TO_MANY
	LevelsSmallToLarge LevelSet = 3 // gci_TEXT_LEVELS_SMALL_TO_LARGE
	LevelsBadToGood    LevelSet = 4 // gci_TEXT_LEVELS_BAD_TO_GOOD
)

// LevelsAsStandardText implements mstd_string_and_text.Levels_as_Standard_Text.
// Pass numTexts <= 0 to use the legacy default (5).
func LevelsAsStandardText(level float64, set LevelSet, minLevel, maxLevel float64, numTexts int) TextList {
	if numTexts <= 0 {
		numTexts = 5
	}
	var lower, middle, upper, decWord, incWord TextList
	switch set {
	case LevelsABitToALot:
		lower = TextList{EN: "a bit", DE: "ein bißchen"}
		middle = TextList{EN: "somewhat", DE: "etwas"}
		upper = TextList{EN: "a lot", DE: "viel"}
		decWord = TextList{EN: "hardly", DE: "kaum"}
		incWord = TextList{EN: "quite", DE: "sehr"}
	case LevelsFewToMany:
		lower = TextList{EN: "few", DE: "wenig"}
		middle = TextList{EN: "some", DE: "etwas"}
		upper = TextList{EN: "many", DE: "viel"}
		decWord = TextList{EN: "very", DE: "sehr"}
		incWord = TextList{EN: "very", DE: "sehr"}
	case LevelsSmallToLarge:
		lower = TextList{EN: "small", DE: "klein"}
		middle = TextList{EN: "", DE: ""}
		upper = TextList{EN: "large", DE: "groß"}
		decWord = TextList{EN: "very", DE: "sehr"}
		incWord = TextList{EN: "very", DE: "sehr"}
	case LevelsBadToGood:
		lower = TextList{EN: "bad", DE: "schlecht"}
		middle = TextList{EN: "medium", DE: "mittelmäßig"}
		upper = TextList{EN: "good", DE: "gut"}
		decWord = TextList{EN: "quite", DE: "sehr"}
		incWord = TextList{EN: "quite", DE: "sehr"}
	default:
		return TextList{}
	}
	return LevelsAsText(level, lower, middle, upper, decWord, incWord, minLevel, maxLevel, numTexts)
}

// LevelsAsText implements mstd_string_and_text.Levels_as_Text.
func LevelsAsText(level float64, lower, middle, upper, decWord, incWord TextList, minLevel, maxLevel float64, numTexts int) TextList {
	if level > maxLevel {
		level = maxLevel
	}
	if level < minLevel {
		level = minLevel
	}
	rel := float32((level - minLevel) / (maxLevel - minLevel))
	whole := int(math.Floor(float64(rel*float32(numTexts)))) + 1
	if whole < 1 {
		whole = 1
	} else if whole > numTexts {
		whole = numTexts
	}

	prepend := func(base, mod TextList, times int) TextList {
		out := base
		for range times {
			out.EN = strings.TrimSpace(strings.TrimRight(mod.EN, " ") + " " + out.EN)
			out.DE = strings.TrimSpace(strings.TrimRight(mod.DE, " ") + " " + out.DE)
		}
		return out
	}

	if numTexts%2 == 0 {
		half := numTexts / 2
		if whole <= half {
			return prepend(lower, decWord, half-whole)
		}
		return prepend(upper, incWord, whole-(half+1))
	}

	mid := (numTexts + 1) / 2
	if whole == mid {
		return middle
	}
	if whole < mid {
		return prepend(lower, decWord, mid-whole-1)
	}
	return prepend(upper, incWord, whole-mid-1)
}

// Levenshtein implements mstd_string_and_text.Levenstein_Metric (case-insensitive
// edit distance with optional early abort when maxErr >= 0).
func Levenshtein(s1, s2 string, maxErr int) int {
	r1 := []rune(strings.ToUpper(s1))
	r2 := []rune(strings.ToUpper(s2))
	if len(r1) == 0 {
		return len(r2)
	}
	if len(r2) == 0 {
		return len(r1)
	}

	prev := make([]int, len(r1)+1)
	curr := make([]int, len(r1)+1)
	for i := range prev {
		prev[i] = i
	}
	for j := 1; j <= len(r2); j++ {
		curr[0] = j
		rowMin := j
		for i := 1; i <= len(r1); i++ {
			cost := 0
			if r1[i-1] != r2[j-1] {
				cost = 1
			}
			v := min(curr[i-1]+1, prev[i]+1, prev[i-1]+cost)
			curr[i] = v
			if v < rowMin {
				rowMin = v
			}
		}
		if maxErr >= 0 && rowMin > maxErr {
			return rowMin
		}
		prev, curr = curr, prev
	}
	return prev[len(r1)]
}

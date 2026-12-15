package text

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"app/game/random"
)

const (
	templateLeft  = "<#"
	templateRight = ">"
)

// TemplateOptions configures template expansion (FillTemplate / FillTemplateList).
type TemplateOptions struct {
	RNG             *random.RNG
	CapitalizeFirst *bool // defaults to true (matching VBA)
	MoneySingular   TextList
	MoneyPlural     TextList
}

func (o *TemplateOptions) capitalizeFirst() bool {
	if o == nil || o.CapitalizeFirst == nil {
		return true
	}
	return *o.CapitalizeFirst
}

func (o *TemplateOptions) moneyName(lang Lang, plural bool) string {
	if o != nil {
		if plural && !o.MoneyPlural.IsEmpty() {
			return o.MoneyPlural.Choose(lang)
		}
		if !plural && !o.MoneySingular.IsEmpty() {
			return o.MoneySingular.Choose(lang)
		}
	}
	if lang.IsGerman() {
		if plural {
			return "Schillinge"
		}
		return "Schilling"
	}
	if plural {
		return "shillings"
	}
	return "shilling"
}

func (o *TemplateOptions) draw() float64 {
	if o != nil && o.RNG != nil {
		return o.RNG.Rnd64()
	}
	return 0
}

// FillTemplate implements mstd_string_and_text.Fill_Template_String and
// Fill_Special_Templates.
func FillTemplate(tmpl string, lang Lang, opts *TemplateOptions, args ...any) string {
	out := tmpl

	// Pass 1: standard positional placeholders <#1>, <#2>, ...
	for i, arg := range args {
		marker := fmt.Sprintf("%s%d%s", templateLeft, i+1, templateRight)
		if !strings.Contains(out, marker) || arg == nil {
			continue
		}
		out = strings.ReplaceAll(out, marker, formatTemplateArg(arg, lang))
	}

	// Pass 2: special templates (<#1 a, b>, <#R a, b>, <#R1 a, b>, <#MONEY>, <#1+MONEY>, <#1+POSSESSIVE>, <#1+ID>)
	out = fillSpecialTemplates(out, lang, opts, args)

	// Pass 3: sentence capitalization (matching Fill_Template_String).
	if strings.Contains(out, ".") {
		if opts.capitalizeFirst() {
			out = Capitalize(out)
		}
		out = capitalizeAfterPeriods(out)
	}

	// Clean up double commas as VBA does.
	for strings.Contains(out, ",,") {
		out = strings.ReplaceAll(out, ",,", ",")
	}
	return out
}

// FillTemplateList implements mstd_string_and_text.Fill_Template_Text_List.
func FillTemplateList(tmpl TextList, opts *TemplateOptions, argsEN, argsDE []any) TextList {
	return TextList{
		EN: FillTemplate(tmpl.EN, English, opts, argsEN...),
		DE: FillTemplate(tmpl.DE, German, opts, argsDE...),
	}
}

func formatTemplateArg(arg any, lang Lang) string {
	switch v := arg.(type) {
	case string:
		return v
	case int:
		return strconv.Itoa(v)
	case int64:
		return strconv.FormatInt(v, 10)
	case float32:
		return FormatNumber(float64(v), lang, -1, false)
	case float64:
		return FormatNumber(v, lang, -1, false)
	case fmt.Stringer:
		return v.String()
	default:
		return fmt.Sprint(v)
	}
}

func asNumber(arg any) (float64, bool) {
	switch v := arg.(type) {
	case int:
		return float64(v), true
	case int64:
		return float64(v), true
	case float32:
		return float64(v), true
	case float64:
		return v, true
	case string:
		f, err := strconv.ParseFloat(strings.TrimSpace(v), 64)
		return f, err == nil
	default:
		return 0, false
	}
}

func fillSpecialTemplates(s string, lang Lang, opts *TemplateOptions, args []any) string {
	fixedRand := make(map[int]float64)

	for {
		start := strings.Index(s, templateLeft)
		if start < 0 {
			break
		}
		afterLeft := start + len(templateLeft)
		classEnd := findClassifierEnd(s, afterLeft)
		classifier := strings.TrimSpace(s[afterLeft:classEnd])
		end := findRightEnd(s, classEnd)
		rawList := s[classEnd:end]
		if end < len(s) && s[end] == '>' {
			end++
		}

		filling := evalSpecialTemplate(classifier, rawList, lang, opts, args, fixedRand)
		token := s[start:end]
		s = strings.ReplaceAll(s, token, filling)
	}
	return s
}

func findClassifierEnd(s string, from int) int {
	for i := from; i < len(s); i++ {
		if s[i] == ' ' || s[i] == '"' || s[i] == '>' {
			return i
		}
	}
	return len(s)
}

func findRightEnd(s string, from int) int {
	inQuotes := false
	for i := from; i < len(s); i++ {
		if s[i] == '"' {
			inQuotes = !inQuotes
			continue
		}
		if !inQuotes && s[i] == '>' {
			return i
		}
	}
	return len(s)
}

func evalSpecialTemplate(classifier, rawList string, lang Lang, opts *TemplateOptions, args []any, fixedRand map[int]float64) string {
	upper := strings.ToUpper(classifier)

	// <#MONEY>
	if upper == "MONEY" {
		return opts.moneyName(lang, false)
	}

	// <#1+MONEY>
	if strings.HasSuffix(upper, "+MONEY") {
		idx, ok := parseParamPrefix(upper, "+MONEY")
		if !ok || idx < 0 || idx >= len(args) || args[idx] == nil {
			return ""
		}
		if num, isNum := asNumber(args[idx]); isNum {
			return formatTemplateArg(args[idx], lang) + " " + opts.moneyName(lang, num != 1)
		}
		str := fmt.Sprint(args[idx])
		singular := false
		if lang.IsGerman() {
			singular = strings.HasPrefix(strings.ToLower(str), "ein")
		} else {
			low := strings.ToLower(str)
			singular = strings.HasPrefix(low, "one") || low == "a" || strings.HasPrefix(low, "a ")
		}
		return str + " " + opts.moneyName(lang, !singular)
	}

	// <#1+POSSESSIVE>
	if strings.HasSuffix(upper, "+POSSESSIVE") {
		idx, ok := parseParamPrefix(upper, "+POSSESSIVE")
		if !ok || idx < 0 || idx >= len(args) || args[idx] == nil {
			return ""
		}
		return PossessiveFormOfNoun(fmt.Sprint(args[idx]), lang)
	}

	// <#1+ID>
	if strings.HasSuffix(upper, "+ID") {
		idx, ok := parseParamPrefix(upper, "+ID")
		if !ok || idx < 0 || idx >= len(args) || args[idx] == nil {
			return ""
		}
		if num, isNum := asNumber(args[idx]); isNum {
			return ReportIDFormat(int64(num), lang, "", true)
		}
		return ""
	}

	// <#R ...>
	if upper == "R" {
		items := ParseSelectionList(rawList)
		if len(items) == 0 {
			return ""
		}
		return items[selectRandomIndex(opts.draw(), len(items))]
	}

	// <#R0 ...> .. <#R9 ...>
	if len(upper) == 2 && upper[0] == 'R' && upper[1] >= '0' && upper[1] <= '9' {
		slot := int(upper[1] - '0')
		r, exists := fixedRand[slot]
		if !exists {
			r = opts.draw()
			fixedRand[slot] = r
		}
		items := ParseSelectionList(rawList)
		if len(items) == 0 {
			return ""
		}
		return items[selectRandomIndex(r, len(items))]
	}

	// Numeric selector <#1 a, b, c>
	if paramNum, err := strconv.Atoi(classifier); err == nil && paramNum >= 1 {
		idx := paramNum - 1
		items := ParseSelectionList(rawList)
		if idx < len(args) && args[idx] != nil {
			if num, isNum := asNumber(args[idx]); isNum && len(items) > 0 {
				sel := int(math.Trunc(num+0.5)) - 1
				if sel < 0 {
					sel = 0
				} else if sel >= len(items) {
					sel = len(items) - 1
				}
				return items[sel]
			}
			return formatTemplateArg(args[idx], lang)
		}
		if len(items) > 0 {
			return items[selectRandomIndex(opts.draw(), len(items))]
		}
	}

	return ""
}

func parseParamPrefix(upper, suffix string) (int, bool) {
	prefix := strings.TrimSuffix(upper, suffix)
	n, err := strconv.Atoi(prefix)
	if err != nil || n < 1 {
		return 0, false
	}
	return n - 1, true
}

func selectRandomIndex(r float64, n int) int {
	idx := int(math.Floor(r * float64(n)))
	if idx < 0 {
		return 0
	}
	if idx >= n {
		return n - 1
	}
	return idx
}

// ParseSelectionList implements mstd_string_and_text.Parse_Selection_List.
func ParseSelectionList(s string) []string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	var out []string
	i := 0
	for i < len(s) {
		for i < len(s) && s[i] == ' ' {
			i++
		}
		if i >= len(s) {
			break
		}
		if s[i] == '"' {
			i++ // skip opening quote
			var b strings.Builder
			for i < len(s) {
				if s[i] == '"' {
					if i+1 < len(s) && s[i+1] == '"' {
						b.WriteByte('"')
						i += 2
						continue
					}
					i++ // skip closing quote
					break
				}
				b.WriteByte(s[i])
				i++
			}
			out = append(out, b.String())
			// Advance past next comma
			for i < len(s) && s[i] != ',' {
				i++
			}
			if i < len(s) && s[i] == ',' {
				i++
			}
		} else {
			start := i
			for i < len(s) && s[i] != ',' {
				i++
			}
			out = append(out, strings.TrimSpace(s[start:i]))
			if i < len(s) && s[i] == ',' {
				i++
			}
		}
	}
	return out
}

func capitalizeAfterPeriods(s string) string {
	// Match VBA: after ". " when the character immediately before "." is a
	// lowercase letter, capitalize the character immediately following ". ".
	runes := []rune(s)
	for i := 1; i+2 < len(runes); i++ {
		if runes[i] == '.' && runes[i+1] == ' ' {
			prev := runes[i-1]
			if unicode.IsLower(prev) {
				next := runes[i+2]
				if (next >= 'a' && next <= 'z') || next == 'ä' || next == 'ö' || next == 'ü' {
					runes[i+2] = unicode.ToUpper(next)
				}
			}
		}
	}
	// Ensure valid UTF-8 round-trip
	if !utf8.ValidString(string(runes)) {
		return s
	}
	return string(runes)
}

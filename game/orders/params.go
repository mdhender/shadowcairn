package orders

import (
	"math"
	"strconv"
	"strings"
)

type paramKind uint8

const (
	paramAny paramKind = iota
	paramDouble
	paramLong
	paramBool
	paramString
	paramDate
	paramGOB
)

type paramCheck struct {
	offset    int
	kind      paramKind
	missingOK bool
	zeroOK    bool
	negOK     bool
	required  bool // for GOB_by_Name where missing/empty fails (e.g. SWPG)
}

type orderParamSpec struct {
	fixed       []paramCheck
	repeatStart int
	repeat      []paramCheck
}

// checkActionParams validates an action order's runtime parameters against the
// compile-mode rules ported from morg_player_order_code.
func (s *session) checkActionParams(o *Order, args []value, first int, r *run) {
	if !r.syntaxOK {
		return
	}
	switch o.Code {
	case "CASP":
		s.checkCASP(args, first, r)
		return
	case "CAIS":
		s.checkCAIS(args, first, r)
		return
	}
	spec, ok := generatedParamSpecs[o.Code]
	if !ok {
		return
	}
	for _, chk := range spec.fixed {
		if !s.checkParam(args, first+chk.offset, chk) {
			r.syntaxOK = false
			return
		}
	}
	if len(spec.repeat) > 0 {
		step := len(spec.repeat)
		for base := first + spec.repeatStart; base < len(args); base += step {
			for _, chk := range spec.repeat {
				idx := base + chk.offset
				if idx >= len(args) {
					if !chk.missingOK {
						r.syntaxOK = false
						return
					}
					continue
				}
				if !s.checkParam(args, idx, chk) {
					r.syntaxOK = false
					return
				}
			}
		}
	}
}

func (s *session) checkParam(args []value, idx int, chk paramCheck) bool {
	if idx < 0 || idx >= len(args) || args[idx].missing() {
		if chk.kind == paramGOB {
			return !chk.required
		}
		return chk.missingOK
	}
	v := args[idx]
	if v.kind == kindList {
		return false
	}

	switch chk.kind {
	case paramGOB:
		if chk.required && strings.TrimSpace(v.concatText()) == "" {
			return false
		}
		return s.Catalog.validObjectOpt(v, chk.zeroOK)

	case paramString:
		return true

	case paramBool:
		return isValidBoolParam(v)

	case paramDate:
		switch {
		case v.kind == kindString:
			if strings.TrimSpace(v.str) == "" {
				return true
			}
			d, err := s.Calendar.Parse(strings.TrimLeft(v.str, " "))
			if err != nil {
				return false
			}
			return checkNumberBounds(float64(d), chk.zeroOK, chk.negOK)
		case v.numeric():
			n, err := v.toLong()
			if err != nil {
				return false
			}
			return checkNumberBounds(float64(s.pos.Today+n), chk.zeroOK, chk.negOK)
		default:
			return false
		}

	case paramDouble, paramLong:
		if v.kind == kindString && strings.TrimSpace(v.str) == "" {
			return true
		}
		n := numberParam(v)
		if chk.kind == paramLong {
			n = math.RoundToEven(n) // CLng
		}
		return checkNumberBounds(n, chk.zeroOK, chk.negOK)

	case paramAny:
		if v.kind == kindString && strings.TrimSpace(v.str) == "" {
			return true
		}
		if n, ok := toNumericParam(v); ok {
			return checkNumberBounds(n, chk.zeroOK, chk.negOK)
		}
		return true
	}
	return true
}

func checkNumberBounds(n float64, zeroOK, negOK bool) bool {
	if !zeroOK && n == 0 {
		return false
	}
	if !negOK && n < 0 {
		return false
	}
	return true
}

// numberParam reads a number parameter as Get_Optional_Parameters does: as a
// number when IsNumeric accepts it, otherwise with Val, which reads only the
// number at the start of the text, so "10*2" is 10 and "five" is 0.
func numberParam(v value) float64 {
	if n, ok := toNumericParam(v); ok || v.kind != kindString {
		return n
	}
	return vbaVal(v.str)
}

// vbaVal implements VBA's Val: it ignores blanks anywhere and reads a sign,
// digits, a decimal point and an exponent with E or D, up to the first other
// character. It does not read Val's &H and &O prefixes.
func vbaVal(s string) float64 {
	s = strings.Map(func(r rune) rune {
		if r == ' ' || r == '\t' || r == '\n' || r == '\r' {
			return -1
		}
		return r
	}, s)
	digits := func(i int) int {
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
		}
		return i
	}
	i := 0
	if i < len(s) && (s[i] == '+' || s[i] == '-') {
		i++
	}
	i = digits(i)
	if i < len(s) && s[i] == '.' {
		i = digits(i + 1)
	}
	number := s[:i]
	if i < len(s) && strings.ContainsRune("eEdD", rune(s[i])) {
		j := i + 1
		if j < len(s) && (s[j] == '+' || s[j] == '-') {
			j++
		}
		if k := digits(j); k > j {
			number += "e" + s[i+1:k]
		}
	}
	f, _ := strconv.ParseFloat(number, 64)
	return f
}

func toNumericParam(v value) (float64, bool) {
	switch v.kind {
	case kindNumber, kindBool:
		return v.num, true
	case kindString:
		n, err := strconv.ParseFloat(strings.TrimSpace(v.str), 64)
		return n, err == nil
	default:
		return 0, false
	}
}

func isValidBoolParam(v value) bool {
	switch v.kind {
	case kindBool, kindNumber:
		return true
	case kindString:
		switch strings.ToLower(strings.TrimSpace(v.str)) {
		case "", "yes", "true", "on", "ja", "wahr", "an",
			"no", "false", "off", "nein", "falsch", "aus":
			return true
		}
		_, err := strconv.ParseFloat(strings.TrimSpace(v.str), 64)
		return err == nil
	default:
		return false
	}
}

func (c *Catalog) validObjectOpt(v value, zeroOK bool) bool {
	switch v.kind {
	case kindEmpty, kindNull:
		return true
	case kindList:
		return false
	}
	ref := strings.TrimSpace(v.concatText())
	if ref == "" || ref == "0" {
		return true
	}
	letters, name, found := strings.Cut(ref, "#")
	if !found {
		letters, name = "", ref
	}
	if name == "" {
		return false
	}
	if n, err := strconv.ParseFloat(name, 64); err == nil && n <= 0 {
		return zeroOK && n == 0
	}
	return letters == "" || c.objectLetter[fold(letters)]
}

// checkCASP validates myr_CASt_sPell parameters.
func (s *session) checkCASP(args []value, first int, r *run) {
	if !s.checkParam(args, first, paramCheck{kind: paramGOB, missingOK: true}) ||
		!s.checkParam(args, first+1, paramCheck{kind: paramString, missingOK: false}) ||
		!s.checkParam(args, first+2, paramCheck{kind: paramDouble, missingOK: true, zeroOK: true}) {
		r.syntaxOK = false
		return
	}
	if first+3 >= len(args) {
		return
	}
	if args[first+3].kind != kindList {
		for i := first + 3; i < len(args); i++ {
			if !s.checkSpellTarget(args[i]) {
				r.syntaxOK = false
				return
			}
		}
		return
	}
	for _, t := range args[first+3].list {
		if !s.checkSpellTarget(t) {
			r.syntaxOK = false
			return
		}
	}
	if !s.checkParam(args, first+4, paramCheck{kind: paramGOB, missingOK: true}) {
		r.syntaxOK = false
		return
	}
	if first+5 >= len(args) {
		return
	}
	if args[first+5].kind != kindList {
		if !s.checkSpellIngredients(args[first+5:]) {
			r.syntaxOK = false
		}
		return
	}
	if !s.checkSpellIngredients(args[first+5].list) {
		r.syntaxOK = false
		return
	}
	tail := []paramCheck{
		{offset: 6, kind: paramDouble, missingOK: true},
		{offset: 7, kind: paramBool, missingOK: true},
		{offset: 8, kind: paramBool, missingOK: true},
		{offset: 9, kind: paramDouble, missingOK: true, zeroOK: true},
	}
	for _, chk := range tail {
		if !s.checkParam(args, first+chk.offset, chk) {
			r.syntaxOK = false
			return
		}
	}
}

// checkCAIS validates myr_CAst_Item_Spell parameters.
func (s *session) checkCAIS(args []value, first int, r *run) {
	if !s.checkParam(args, first, paramCheck{kind: paramGOB, missingOK: true}) ||
		!s.checkParam(args, first+1, paramCheck{kind: paramGOB, missingOK: true}) {
		r.syntaxOK = false
		return
	}
	if first+2 >= len(args) {
		return
	}
	if args[first+2].kind != kindList {
		for i := first + 2; i < len(args); i++ {
			if !s.checkSpellTarget(args[i]) {
				r.syntaxOK = false
				return
			}
		}
		return
	}
	for _, t := range args[first+2].list {
		if !s.checkSpellTarget(t) {
			r.syntaxOK = false
			return
		}
	}
	if !s.checkParam(args, first+3, paramCheck{kind: paramBool, missingOK: true}) {
		r.syntaxOK = false
	}
}

func (s *session) checkSpellTarget(v value) bool {
	if v.missing() {
		return true
	}
	if v.kind == kindList {
		return false
	}
	// Generic spell targets are positive integers; GOB references are also valid.
	if n, ok := toNumericParam(v); ok && n > 0 {
		return true
	}
	return s.Catalog.validObject(v)
}

func (s *session) checkSpellIngredients(items []value) bool {
	for i := 0; i < len(items); {
		v := items[i]
		if v.missing() {
			i++
			continue
		}
		if n, ok := toNumericParam(v); ok && i+1 < len(items) {
			if n <= 0 || !s.Catalog.validObject(items[i+1]) {
				return false
			}
			i += 2
			continue
		}
		if !s.Catalog.validObject(v) {
			return false
		}
		i++
	}
	return true
}

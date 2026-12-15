package orders

import (
	"errors"
	"math"
	"strconv"
	"strings"
)

// valueKind follows the VBA Variant subtypes the legacy compiler relied on.
type valueKind uint8

const (
	kindEmpty valueKind = iota // a parameter that was not given at all
	kindNull                   // a parameter left blank, as in move(,,"c#1")
	kindBool                   // stored in num as -1 or 0, as VBA does
	kindNumber
	kindString
	kindList
)

type value struct {
	kind valueKind
	num  float64
	str  string
	list []value
}

var (
	null      = value{kind: kindNull}
	falseVal  = value{kind: kindBool}
	trueVal   = value{kind: kindBool, num: -1}
	errType   = errors.New("type mismatch")
	errDivide = errors.New("division by zero")
)

func number(f float64) value { return value{kind: kindNumber, num: f} }
func text(s string) value    { return value{kind: kindString, str: s} }

func boolean(b bool) value {
	if b {
		return trueVal
	}
	return falseVal
}

// missing reports whether the parameter was left out or blank.
func (v value) missing() bool { return v.kind == kindEmpty || v.kind == kindNull }

// numeric reports whether VBA's IsNumeric would accept the value as a number.
func (v value) numeric() bool { return v.kind == kindNumber || v.kind == kindBool }

// literal parses a constant's value: True, False or a number.
func literal(s string) (value, bool) {
	switch fold(strings.TrimSpace(s)) {
	case "true":
		return trueVal, true
	case "false":
		return falseVal, true
	case "null":
		return null, true
	}
	f, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	return number(f), err == nil
}

func (v value) toNumber() (float64, error) {
	switch v.kind {
	case kindNumber, kindBool:
		return v.num, nil
	case kindEmpty:
		return 0, nil
	case kindString:
		if f, err := strconv.ParseFloat(strings.TrimSpace(v.str), 64); err == nil {
			return f, nil
		}
	}
	return 0, errType
}

// toLong converts like VBA's CLng, which rounds half to even.
func (v value) toLong() (int, error) {
	f, err := v.toNumber()
	return int(math.RoundToEven(f)), err
}

func (v value) toBool() (bool, error) {
	if v.kind == kindString {
		switch fold(strings.TrimSpace(v.str)) {
		case "true":
			return true, nil
		case "false":
			return false, nil
		}
	}
	f, err := v.toNumber()
	return f != 0, err
}

// format writes the value as the compilation report shows a line's result.
func (v value) format(german bool) string {
	switch v.kind {
	case kindNumber:
		s := strconv.FormatFloat(v.num, 'f', -1, 64)
		if german {
			s = strings.ReplaceAll(s, ".", ",")
		}
		return s
	case kindString:
		return v.str
	}
	return ""
}

func (v value) concatText() string {
	switch v.kind {
	case kindString:
		return v.str
	case kindBool:
		if v.num != 0 {
			return "True"
		}
		return "False"
	case kindNumber:
		return strconv.FormatFloat(v.num, 'f', -1, 64)
	}
	return ""
}

// binary applies an operator with VBA semantics close enough for compile-time
// checking: Null propagates, + joins two strings, comparisons ignore case.
func binary(op string, a, b value) (value, error) {
	if a.kind == kindList || b.kind == kindList {
		return value{}, errType
	}
	switch op {
	case "&":
		if a.kind == kindNull && b.kind == kindNull {
			return null, nil
		}
		return text(a.concatText() + b.concatText()), nil
	case "And", "Or", "Xor":
		return logical(op, a, b)
	}
	if a.kind == kindNull || b.kind == kindNull {
		return null, nil
	}
	switch op {
	case "=", "<>", "<", ">", "<=", ">=":
		c, err := compare(a, b)
		if err != nil {
			return value{}, err
		}
		return boolean(map[string]bool{
			"=": c == 0, "<>": c != 0, "<": c < 0, ">": c > 0, "<=": c <= 0, ">=": c >= 0,
		}[op]), nil
	case "+":
		if a.kind == kindString && b.kind == kindString {
			return text(a.str + b.str), nil
		}
	}
	x, err := a.toNumber()
	if err != nil {
		return value{}, err
	}
	y, err := b.toNumber()
	if err != nil {
		return value{}, err
	}
	switch op {
	case "+":
		return number(x + y), nil
	case "-":
		return number(x - y), nil
	case "*":
		return number(x * y), nil
	case "/":
		if y == 0 {
			return value{}, errDivide
		}
		return number(x / y), nil
	case "\\":
		d := math.RoundToEven(y)
		if d == 0 {
			return value{}, errDivide
		}
		return number(math.Trunc(math.RoundToEven(x) / d)), nil
	case "^":
		return number(math.Pow(x, y)), nil
	}
	return value{}, errors.New("unknown operator " + op)
}

func compare(a, b value) (int, error) {
	if a.kind == kindString && b.kind == kindString {
		return strings.Compare(fold(a.str), fold(b.str)), nil
	}
	x, err := a.toNumber()
	if err != nil {
		return 0, err
	}
	y, err := b.toNumber()
	if err != nil {
		return 0, err
	}
	switch {
	case x < y:
		return -1, nil
	case x > y:
		return 1, nil
	}
	return 0, nil
}

// logical implements And, Or and Xor: logical on booleans, bitwise on numbers,
// and three-valued with Null.
func logical(op string, a, b value) (value, error) {
	if a.kind == kindNull || b.kind == kindNull {
		other := a
		if a.kind == kindNull {
			other = b
		}
		if other.kind != kindNull {
			f, err := other.toNumber()
			if err != nil {
				return value{}, err
			}
			if op == "And" && f == 0 {
				return falseVal, nil
			}
			if op == "Or" && f != 0 {
				return other, nil
			}
		}
		return null, nil
	}
	x, err := a.toLong()
	if err != nil {
		return value{}, err
	}
	y, err := b.toLong()
	if err != nil {
		return value{}, err
	}
	var r int
	switch op {
	case "And":
		r = x & y
	case "Or":
		r = x | y
	default:
		r = x ^ y
	}
	if a.kind == kindBool && b.kind == kindBool {
		return boolean(r != 0), nil
	}
	return number(float64(r)), nil
}

func not(a value) (value, error) {
	if a.kind == kindNull {
		return null, nil
	}
	x, err := a.toLong()
	if err != nil {
		return value{}, err
	}
	if a.kind == kindBool {
		return boolean(x == 0), nil
	}
	return number(float64(^x)), nil
}

func negate(a value) (value, error) {
	if a.kind == kindNull {
		return null, nil
	}
	x, err := a.toNumber()
	return number(-x), err
}

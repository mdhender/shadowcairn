package orders

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"app/game/calendar"
)

// Evaluation in compile mode. The legacy compiler ran each line through Eval()
// with every order routine switched to "compile" behaviour: check parameters,
// note the order's date, retries and repeats, and add its cost. The routines
// return dummy values (False, 0), except set_date, which returns the date.

var errArity = errors.New("wrong number of arguments")

func (s *session) eval(n node, r *run) (value, error) {
	switch n := n.(type) {
	case lit:
		return n.v, nil
	case unaryOp:
		x, err := s.eval(n.x, r)
		if err != nil {
			return x, err
		}
		if n.op == "Not" {
			return not(x)
		}
		return negate(x)
	case binaryOp:
		x, err := s.eval(n.x, r)
		if err != nil {
			return x, err
		}
		y, err := s.eval(n.y, r)
		if err != nil {
			return y, err
		}
		return binary(n.op, x, y)
	case *call:
		return s.call(n, r)
	}
	return value{}, fmt.Errorf("unexpected node %T", n)
}

// expressionArity gives the parameters the expression orders take, and how many
// of the leading ones name game objects. Orders missing here take any
// parameters unchecked.
var expressionArity = map[string]struct{ min, max, objects int }{
	"INSA":   {2, 2, 2}, // in_same_area
	"ISFO":   {1, 1, 1}, // is_my_follower
	"INBU":   {2, 3, 2}, // inside_building
	"INHA":   {2, 4, 2}, // inside_habitation
	"INGR":   {2, 2, 2}, // inside_group
	"HAST":   {1, 1, 1}, // has_time_left
	"HASA":   {1, 1, 1}, // has_ableness
	"HASI":   {2, 2, 1}, // has_item
	codeOrSu: {1, 2, 0},
	codeDate: {0, 1, 0},
	codeUrge: {1, 1, 0},
}

// numericExpressions return numbers rather than truth values.
var numericExpressions = map[string]bool{"HAST": true, "HASA": true, "HASI": true}

func (s *session) call(c *call, r *run) (value, error) {
	args := make([]value, len(c.args))
	for i, a := range c.args {
		v, err := s.eval(a, r)
		if err != nil {
			return v, err
		}
		args[i] = v
	}
	o := c.order
	if o.Code == codeList {
		return value{kind: kindList, list: args}, nil
	}
	if o.isAction() {
		s.action(o, args, r)
		return falseVal, nil
	}
	if a, ok := expressionArity[o.Code]; ok {
		if len(args) < a.min || len(args) > a.max {
			return value{}, errArity
		}
		for _, v := range args[:a.objects] {
			if !s.Catalog.validObject(v) {
				r.syntaxOK = false
			}
		}
	}
	r.entered = true
	switch o.Code {
	case codeDate:
		return s.setDate(o, args, r), nil
	case codeUrge:
		u, err := args[0].toBool()
		if err != nil || args[0].missing() {
			r.syntaxOK = false
			return falseVal, nil
		}
		s.urgent = u
		r.cost += o.LineCost
		return boolean(u), nil
	case codeOrSu:
		switch v := args[0]; {
		case v.kind == kindString:
			r.refs = append(r.refs, c) // a tag, resolved once the compiler knows its order
		case v.kind == kindList:
			r.syntaxOK = false
		case v.numeric():
			if n, _ := v.toLong(); n <= 0 {
				r.syntaxOK = false
			}
		}
	}
	r.cost += o.LineCost
	if numericExpressions[o.Code] {
		return number(0), nil
	}
	return falseVal, nil
}

// setDate changes the default date for the orders that follow: to a date, or
// by a number of days. It returns the new date.
func (s *session) setDate(o *Order, args []value, r *run) value {
	date := s.date
	if len(args) == 1 && !args[0].missing() {
		switch v := args[0]; {
		case v.kind == kindString:
			date, _ = s.Calendar.Parse(v.str)
		case v.numeric():
			n, _ := v.toLong()
			date += n
		default:
			r.syntaxOK = false
			return number(float64(date))
		}
		if date <= 0 {
			r.syntaxOK = false
			r.problem = msgWrongDate
		} else {
			s.date = date
		}
	}
	r.cost += o.LineCost
	return number(float64(date))
}

// action checks an action order's compile-time parameters: the optional date,
// retries and repeats that precede its runtime parameters, and the executor.
// Ported from Get_Compiletime_Params.
func (s *session) action(o *Order, args []value, r *run) {
	defer func() { r.action, r.entered = true, true }()
	if !r.syntaxOK {
		return
	}
	if r.action {
		r.problem = joinSentences(r.problem, msgMultipleOrders)
		r.syntaxOK = false
		return
	}
	// The legacy code read at least five parameters, missing ones as Empty.
	p := append(args, make([]value, max(0, 5-len(args)))...)
	first, i := -1, 0

	day := s.pos.Today
	if o.HasDate {
		switch v := p[i]; {
		case v.missing():
			day = s.date
		case v.kind == kindString:
			if !calendar.LooksLikeDate(v.str) {
				day, first = s.date, i // not a date, so the runtime parameters start here
				break
			}
			d, err := s.Calendar.Parse(strings.TrimLeft(v.str, " "))
			if err != nil {
				r.syntaxOK = false
				r.problem = joinSentences(r.problem, msgWrongDate)
				return
			}
			day = d
		case v.numeric():
			n, _ := v.toLong()
			day = s.date + n
		default:
			r.syntaxOK = false
			return
		}
		i++
	}

	retries := 0
	if o.HasRetries {
		retries = min(maxRetries, s.pos.Retries)
		switch v := p[i]; {
		case first >= 0 || v.missing():
		case v.kind == kindString:
			first = i
		case v.numeric():
			n, _ := v.toLong()
			retries = min(maxRetries, n)
		default:
			r.syntaxOK = false
			return
		}
		i++
	}

	repeats := 0
	if o.HasRepeats {
		switch v := p[i]; {
		case first >= 0 || v.missing():
		case v.kind == kindString:
			first = i
		case v.numeric():
			n, _ := v.toLong()
			repeats = max(0, min(maxRepeats, n))
		default:
			r.syntaxOK = false
			return
		}
		i++
	}

	if first < 0 {
		first = i
	}
	r.order, r.firstRuntime = o, first
	r.day, r.retries, r.repeats = day, retries, repeats

	if o.HasExecutor {
		v := p[first]
		var named bool
		switch {
		case v.kind == kindString:
			named = v.str != ""
		case v.numeric():
			n, _ := v.toLong()
			named = n > 0
		}
		if !named {
			r.syntaxOK = false
			r.problem = joinSentences(r.problem, msgNoExecutor(o, first+1))
			return
		}
		if !s.Catalog.validObject(v) {
			r.syntaxOK = false
		}
	}
	s.checkActionParams(o, args, first, r)
	r.cost += float64(repeats+1) * o.LineCost
}

func joinSentences(a, b Text) Text {
	if a.empty() {
		return b
	}
	return a.then(" ", b)
}

// validObject checks the form of a game object reference: a name or id,
// optionally prefixed with an object type's letters and "#", as in "c#93011".
// Whether the object exists is a question for execution time.
func (c *Catalog) validObject(v value) bool {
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
		return false
	}
	return letters == "" || c.objectLetter[fold(letters)]
}

package orders

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strings"

	"app/game/calendar"
)

// Compiler checks a player's move and turns its lines into scheduled orders.
// Ported from the legacy module morg_player_order_compilation.
type Compiler struct {
	Catalog  *Catalog
	Calendar calendar.Calendar
}

// Position is what the compiler needs to know about the position whose move it
// compiles, and about the game.
type Position struct {
	German          bool    // the position's preferred language
	Today           int     // the current game day, and the initial default order date
	Urgent          bool    // whether orders are urgent unless set_urgency says otherwise
	Retries         int     // default retries for orders that take them
	SyntaxErrorSize float64 // how many orders a line with a syntax error is billed as
	FirstOrderID    int     // the ID to give the first scheduled order; 1 if zero
}

// Scheduled is an action order ready for execution: the legacy
// tdta_order_to_be_executed record.
type Scheduled struct {
	ID                int
	Line              int    // the move line it came from
	Code              string // the order's code
	Day               int    // the game day to carry it out
	Retries           int
	Repeats           int
	Urgent            bool
	Condition         string  // canonical text of the "if" condition, if any
	Order             string  // canonical text of the order call
	Cost              float64 // orders billed
	FirstRuntimeParam int     // index of the first parameter after date, retries and repeats
	Tag               string  // the line's label, if it was recorded
	Shown             Text    // the line as the report shows it

	cond, body node
	refs       []*call // order_successful calls that name a tag
}

// Result is a compiled move.
type Result struct {
	Orders       []*Scheduled
	SyntaxErrors int
	OrderCount   float64 // orders billed for the lines that compiled
	Billed       float64 // OrderCount plus the syntax errors' share
	Report       []Text  // the compilation report, line by line
}

// ReportText returns the compilation report in one language.
func (r *Result) ReportText(german bool) string {
	var b strings.Builder
	for _, t := range r.Report {
		b.WriteString(t.in(german))
		b.WriteString("\n")
	}
	return b.String()
}

// Legacy limits on compile-time parameters.
const (
	maxRetries = 30
	maxRepeats = 90
)

// session holds the state of compiling one move, which the legacy code kept in
// globals.
type session struct {
	*Compiler
	pos    Position
	date   int  // default order date; set_date changes it
	urgent bool // set_urgency changes it
	count  float64
	errors int
	nextID int
	tags   map[string]int // label -> order ID
	orders []*Scheduled
	report []Text
}

// run holds the flags of evaluating one line or condition.
type run struct {
	syntaxOK     bool
	entered      bool // an order was called
	action       bool // an action order was called
	firstRuntime int
	order        *Order
	day          int
	retries      int
	repeats      int
	cost         float64
	problem      Text // detail for the syntax error message
	refs         []*call
}

// Compile compiles a move for a position whose sender the caller has verified.
func (c *Compiler) Compile(m *Move, pos Position) *Result {
	s := &session{
		Compiler: c,
		pos:      pos,
		date:     pos.Today,
		urgent:   pos.Urgent,
		nextID:   cmp.Or(pos.FirstOrderID, 1),
		tags:     map[string]int{},
	}
	today := Text{c.Calendar.Format(pos.Today, false), c.Calendar.Format(pos.Today, true)}
	s.add(both(rule(pageWidth)))
	s.add(Text{
		centered("+++ Results of Orders Compiled on " + today.English + " +++"),
		centered("+++ Resultate der Befehlskompilierung am " + today.German + " +++"),
	})
	end := len(m.begin.text)
	s.add(Text{
		reportLine(0, m.begin.present(0, end, false), "OK default date="+today.English),
		reportLine(0, m.begin.present(0, end, true), "OK Standarddatum="+today.German),
	})
	for _, l := range m.Lines {
		s.compileLine(l)
	}
	s.secondPass()
	endOrder := c.Catalog.byCode[codeEnd]
	s.add(Text{
		reportLine(m.End, endOrder.Name+"()", msgOK.English),
		reportLine(m.End, endOrder.NameDE+"()", msgOK.German),
	})

	syntaxCost := float64(s.errors) * pos.SyntaxErrorSize
	r := &Result{Orders: s.orders, SyntaxErrors: s.errors, OrderCount: s.count, Billed: syntaxCost + s.count}
	s.add(both(rule(pageWidth / 2)))
	s.add(Text{
		fmt.Sprintf(msgSyntaxErrorsTotal.English, s.errors, decimal(syntaxCost, 2, false), decimal(s.count, 2, false), decimal(r.Billed, 2, false)),
		fmt.Sprintf(msgSyntaxErrorsTotal.German, s.errors, decimal(syntaxCost, 2, true), decimal(s.count, 2, true), decimal(r.Billed, 2, true)),
	})
	r.Report = s.report
	for _, o := range r.Orders {
		o.Order = o.body.String()
		if o.cond != nil {
			o.Condition = o.cond.String()
		}
	}
	return r
}

func (s *session) add(t Text) { s.report = append(s.report, t) }

// parsedLine is an order line split into its parts:
// [label:] [if condition then [label:]] order.
type parsedLine struct {
	p          *parser
	label      string
	hasCond    bool
	cond, body [2]int // token ranges
	condNode   node
	bodyNode   node
	condErr    error
	bodyErr    error
}

func (s *session) parseLine(text string) parsedLine {
	p, err := newParser(s.Catalog, s.pos.German, prepare(text, s.pos.German))
	if err != nil {
		p = &parser{cat: s.Catalog, src: source{text: text}}
		return parsedLine{p: p, bodyErr: err, body: [2]int{0, 0}}
	}
	pl := parsedLine{p: p}
	i := 0
	pl.label, i = p.label(i)
	if p.keywordAt(i) == codeIf {
		j := i + 1
		for depth := 0; j < len(p.toks); j++ {
			if t := p.toks[j]; t.is("(") {
				depth++
			} else if t.is(")") {
				depth--
			} else if depth == 0 && p.keywordAt(j) == codeThen {
				break
			}
		}
		if j < len(p.toks) {
			pl.hasCond, pl.cond = true, [2]int{i + 1, j}
			label, k := p.label(j + 1)
			pl.label, i = cmp.Or(pl.label, label), k
		}
	}
	pl.body = [2]int{i, len(p.toks)}
	pl.bodyNode, pl.bodyErr = p.parse(pl.body[0], pl.body[1])
	if pl.hasCond {
		p.badConstant = ""
		pl.condNode, pl.condErr = p.parse(pl.cond[0], pl.cond[1])
	}
	return pl
}

// label reads a "label:" at toks[i], returning the label and the index after it.
func (p *parser) label(i int) (string, int) {
	const maxLabel = 30
	if i+1 < len(p.toks) && (p.toks[i].kind == tokWord || p.toks[i].kind == tokNumber) &&
		p.toks[i+1].is(":") && len([]rune(p.toks[i].text)) <= maxLabel {
		return p.toks[i].text, i + 2
	}
	return "", i
}

func (pl parsedLine) present(german bool) string {
	if len(pl.p.toks) == 0 {
		return strings.TrimSpace(pl.p.src.text)
	}
	part := func(r [2]int) string {
		start, end := pl.p.span(r[0], r[1])
		return strings.TrimSpace(pl.p.src.present(start, end, german))
	}
	body := part(pl.body)
	if !pl.hasCond {
		return body
	}
	if german {
		return "Wenn " + part(pl.cond) + " dann " + body
	}
	return "If " + part(pl.cond) + " then " + body
}

var sevenBit = strings.NewReplacer("=DF", "ß", "=FC", "ü", "=DC", "Ü", "=F6", "ö", "=D6", "Ö", "=E4", "ä", "=C4", "Ä", "=A7", "§")

// prepare corrects common slips: curly quotation marks, square brackets copied
// from the order syntax, and German letters mangled by e-mail.
func prepare(s string, german bool) string {
	if !strings.Contains(s, `"`) {
		s = strings.NewReplacer("“", `"`, "”", `"`).Replace(s)
	}
	var b strings.Builder
	quoted := false
	for _, r := range s {
		switch {
		case r == '"':
			quoted = !quoted
		case !quoted && (r == '[' || r == ']'):
			continue
		}
		b.WriteRune(r)
	}
	s = b.String()
	if german {
		s = sevenBit.Replace(s)
	}
	return s
}

func (s *session) compileLine(l Line) {
	pl := s.parseLine(l.Text)
	r := &run{syntaxOK: true, firstRuntime: -1}
	var (
		result  Text
		ok      bool
		pending bool
		refs    []*call
	)

	var unknownOrder *unknownOrderError
	switch err := pl.bodyErr; {
	case errors.As(err, &unknownOrder):
		result = msgSyntax.then("", msgUnknownOrder(unknownOrder.name))
	case errors.As(err, new(*unknownConstantError)):
		result = msgUnknownConstant
	default:
		var v value
		if err == nil {
			v, err = s.eval(pl.bodyNode, r)
		}
		if err != nil {
			r.syntaxOK = false
		}
		ok = r.syntaxOK && r.entered && (!r.action || r.firstRuntime >= 0)
		if ok {
			pending = s.resolve(r.refs)
			refs = r.refs
		}
		switch {
		case r.action && ok:
			result = msgOK
		case r.action:
			result = msgOrderParameters
			if !r.problem.empty() {
				result = result.then(": ", r.problem)
			}
		case ok:
			result = msgResult(v)
		case r.entered:
			result = msgExprParameters
		default:
			result = msgNoOrder
		}
	}

	if ok && pl.hasCond {
		r.syntaxOK, r.entered, r.refs, r.problem = true, false, nil, Text{}
		savedDate := s.date
		if errors.As(pl.condErr, &unknownOrder) {
			ok = false
			result = msgCondition.then(": ", msgUnknownOrder(unknownOrder.name))
		} else {
			err := pl.condErr
			if err == nil {
				_, err = s.eval(pl.condNode, r)
			}
			ok = err == nil && r.syntaxOK && r.entered
			if ok {
				pending = s.resolve(r.refs) || pending
				refs = append(refs, r.refs...)
			} else {
				result = msgCondition
				if !r.problem.empty() {
					result = result.then(": ", r.problem)
				}
			}
		}
		if !ok {
			s.add(msgNotCompiled.then("", result))
		}
		s.date = savedDate
	}

	if ok {
		if pending {
			result = result.then("; ", msgWaiting)
		} else {
			result = result.then("; ", msgCount(r.cost))
		}
	}
	shown := Text{pl.present(false), pl.present(true)}

	switch {
	case !ok:
		s.errors++
	case r.action:
		s.count += r.cost
		o := &Scheduled{
			ID:                s.nextID,
			Line:              l.Number,
			Code:              r.order.Code,
			Day:               max(r.day, 0),
			Retries:           max(r.retries, 0),
			Repeats:           max(r.repeats, 0),
			Urgent:            s.urgent,
			Cost:              r.cost,
			FirstRuntimeParam: r.firstRuntime,
			Shown:             shown,
			cond:              pl.condNode,
			body:              pl.bodyNode,
			refs:              refs,
		}
		s.nextID++
		s.orders = append(s.orders, o)
		if label := strings.TrimSpace(pl.label); label != "" {
			if _, dup := s.tags[fold(label)]; dup {
				result = result.then("; ", msgDuplicateTag)
			} else {
				s.tags[fold(label)] = o.ID
				o.Tag = label
				result = result.then("; ", msgTagRecorded(label))
			}
		}
	default:
		s.count += r.cost
	}
	s.add(Text{
		reportLine(l.Number, shown.English, result.English),
		reportLine(l.Number, shown.German, result.German),
	})
}

// resolve replaces tags named in order_successful calls with the IDs of the
// orders they label. It reports whether any tag is still unknown, which defers
// the line to the second pass.
func (s *session) resolve(refs []*call) (pending bool) {
	for _, c := range refs {
		arg, ok := c.args[0].(lit)
		if !ok || arg.v.kind != kindString {
			continue
		}
		if id, found := s.tags[fold(tagName(arg.v.str))]; found {
			c.args[0] = lit{number(float64(id))}
		} else {
			pending = true
		}
	}
	return pending
}

func tagName(s string) string {
	return strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(s), ":"))
}

// secondPass resolves tags that were used before the line defining them.
func (s *session) secondPass() {
	var waiting []*Scheduled
	for _, o := range s.orders {
		if slices.ContainsFunc(o.refs, func(c *call) bool { a, ok := c.args[0].(lit); return ok && a.v.kind == kindString }) {
			waiting = append(waiting, o)
		}
	}
	if len(waiting) == 0 {
		return
	}
	s.add(msgSecondPassStart)
	for _, o := range waiting {
		s.resolve(o.refs)
		var missing string
		for _, c := range o.refs {
			if a, ok := c.args[0].(lit); ok && a.v.kind == kindString {
				missing = tagName(a.v.str)
			}
		}
		result := msgOK.then("; ", msgCount(o.Cost))
		if missing != "" {
			result = msgTagNotFound(missing)
			s.errors++
			s.count -= o.Cost
			s.orders = slices.DeleteFunc(s.orders, func(x *Scheduled) bool { return x == o })
		}
		s.add(Text{
			reportLine(o.Line, msgSeeFirstPass.English, result.English),
			reportLine(o.Line, msgSeeFirstPass.German, result.German),
		})
	}
	s.add(msgSecondPassEnd)
}

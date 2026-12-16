package orders

import (
	"cmp"
	"errors"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// The legacy compiler rewrote each player line into a VBA expression and ran it
// through Access's Eval(). This file replaces that with a parser for the same
// language: calls to orders, Null for blank parameters, $CONSTANTS, operators,
// "label:" tags and "if ... then ..." conditions.

type tokenKind uint8

const (
	tokWord     tokenKind = iota // names, bare words and object ids such as c#93011
	tokNumber                    // 12 or 2.5
	tokString                    // "..." (text holds the contents)
	tokConstant                  // $NAME (text holds NAME)
	tokOp                        // punctuation and operators
	tokOther                     // anything else; only valid inside unquoted text
)

type token struct {
	kind       tokenKind
	text       string
	start, end int // byte offsets in the source
}

func (t token) is(op string) bool { return t.kind == tokOp && t.text == op }

var errUnterminated = errors.New("unterminated string")

func isWordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' || r == '#'
}

func lex(src string) ([]token, error) {
	var toks []token
	for i := 0; i < len(src); {
		r, size := utf8.DecodeRuneInString(src[i:])
		start := i
		switch {
		case r == ' ' || r == '\t':
			i += size
			continue
		case r == '"':
			end := strings.IndexByte(src[i+1:], '"')
			if end < 0 {
				return nil, errUnterminated
			}
			i += end + 2
			toks = append(toks, token{tokString, src[start+1 : i-1], start, i})
			continue
		case r == '$':
			i++
			for i < len(src) {
				r, size := utf8.DecodeRuneInString(src[i:])
				if !isWordRune(r) {
					break
				}
				i += size
			}
			if i == start+1 {
				toks = append(toks, token{tokOther, "$", start, i})
			} else {
				toks = append(toks, token{tokConstant, src[start+1 : i], start, i})
			}
			continue
		case unicode.IsDigit(r):
			for i < len(src) && src[i] >= '0' && src[i] <= '9' {
				i++
			}
			if i+1 < len(src) && src[i] == '.' && src[i+1] >= '0' && src[i+1] <= '9' {
				for i++; i < len(src) && src[i] >= '0' && src[i] <= '9'; i++ {
				}
			}
			if r, _ := utf8.DecodeRuneInString(src[i:]); i == len(src) || !isWordRune(r) {
				toks = append(toks, token{tokNumber, src[start:i], start, i})
				continue
			}
			fallthrough // digits running into letters, as in "2nd": a word
		case isWordRune(r):
			for i < len(src) {
				r, size := utf8.DecodeRuneInString(src[i:])
				if !isWordRune(r) {
					break
				}
				i += size
			}
			toks = append(toks, token{tokWord, src[start:i], start, i})
			continue
		}
		if op := operatorAt(src[i:]); op != "" {
			i += len(op)
			toks = append(toks, token{tokOp, op, start, i})
			continue
		}
		i += size
		toks = append(toks, token{tokOther, src[start:i], start, i})
	}
	return toks, nil
}

func operatorAt(s string) string {
	for _, op := range []string{"<=", ">=", "<>"} {
		if strings.HasPrefix(s, op) {
			return op
		}
	}
	if strings.ContainsRune("(),:%+-*/\\^&=<>", rune(s[0])) {
		return s[:1]
	}
	return ""
}

// Syntax tree. Each node's String is its canonical text, which is what the
// compiler stores for execution: order codes, resolved constants, Null for
// blank parameters.
type node interface{ String() string }

type lit struct{ v value }

type call struct {
	order *Order
	args  []node
	spans [][2]int // byte offsets of each argument's text
}

type unaryOp struct {
	op string
	x  node
}

type binaryOp struct {
	op   string
	x, y node
}

func (n lit) String() string {
	switch n.v.kind {
	case kindNumber:
		return strconv.FormatFloat(n.v.num, 'f', -1, 64)
	case kindString:
		return `"` + n.v.str + `"`
	case kindBool:
		return n.v.concatText()
	}
	return "Null"
}

func (n *call) String() string {
	args := make([]string, len(n.args))
	for i, a := range n.args {
		args[i] = a.String()
	}
	return n.order.Code + "(" + strings.Join(args, ", ") + ")"
}

func (n unaryOp) String() string {
	if n.op == "Not" {
		return "Not " + operand(n.x)
	}
	return n.op + operand(n.x)
}

func (n binaryOp) String() string {
	return operand(n.x) + " " + n.op + " " + operand(n.y)
}

func operand(n node) string {
	switch n.(type) {
	case unaryOp, binaryOp:
		return "(" + n.String() + ")"
	}
	return n.String()
}

// edit is a change the report's presentation of a line makes to what the
// player wrote: an order name shown in the reader's language, or unquoted text
// shown quoted.
type edit struct {
	start, end int
	order      *Order // replace with the order's name
	text       string // or with this text
}

// source is a line as the player wrote it, with the edits for presenting it.
type source struct {
	text  string
	edits []edit
}

func (s source) present(start, end int, german bool) string {
	edits := slices.SortedFunc(slices.Values(s.edits), func(a, b edit) int { return cmp.Compare(a.start, b.start) })
	var b strings.Builder
	at := start
	for _, e := range edits {
		if e.start < start || e.end > end {
			continue
		}
		b.WriteString(s.text[at:e.start])
		if e.order != nil {
			b.WriteString(e.order.name(german))
		} else {
			b.WriteString(e.text)
		}
		at = e.end
	}
	b.WriteString(s.text[at:end])
	return b.String()
}

// Errors the parser reports. The compiler words its messages by kind.
var errSyntax = errors.New("syntax error")

type unknownOrderError struct{ name string }

func (e *unknownOrderError) Error() string { return "unknown order " + e.name }

type unknownConstantError struct{ name string }

func (e *unknownConstantError) Error() string { return "unknown constant $" + e.name }

type parser struct {
	cat         *Catalog
	german      bool
	src         source
	toks        []token
	pos         int
	end         int
	badConstant string // the first unknown constant, reported only if nothing worse is found
	header      bool   // parsing a begin_Mys line
}

func newParser(cat *Catalog, german bool, text string) (*parser, error) {
	toks, err := lex(text)
	if err != nil {
		return nil, err
	}
	return &parser{cat: cat, german: german, src: source{text: text}, toks: toks}, nil
}

func (p *parser) peek() token {
	if p.pos >= p.end {
		return token{kind: tokOp, text: ""}
	}
	return p.toks[p.pos]
}

func (p *parser) keywordAt(i int) string {
	if i < len(p.toks) && p.toks[i].kind == tokWord {
		return p.cat.keyword(p.toks[i].text)
	}
	return ""
}

// parse parses toks[from:to] as one expression.
func (p *parser) parse(from, to int) (node, error) {
	savePos, saveEnd := p.pos, p.end
	defer func() { p.pos, p.end = savePos, saveEnd }()
	p.pos, p.end = from, to
	n, err := p.expr()
	if err == nil && p.pos != to {
		err = errSyntax
	}
	if err == nil && p.badConstant != "" {
		err = &unknownConstantError{p.badConstant}
	}
	return n, err
}

// span returns the byte offsets of toks[from:to].
func (p *parser) span(from, to int) (int, int) {
	if from >= to {
		if from < len(p.toks) {
			return p.toks[from].start, p.toks[from].start
		}
		return len(p.src.text), len(p.src.text)
	}
	return p.toks[from].start, p.toks[to-1].end
}

// Precedence follows VBA, loosest first: Xor, Or, And, Not, comparisons, &,
// + and -, \, * and /, unary minus, ^.

func (p *parser) expr() (node, error) { return p.leftAssoc(p.or, codeXor) }

func (p *parser) or() (node, error) { return p.leftAssoc(p.and, codeOr) }

func (p *parser) and() (node, error) { return p.leftAssoc(p.not, codeAnd) }

func (p *parser) leftAssoc(next func() (node, error), keyword string) (node, error) {
	x, err := next()
	for err == nil && p.pos < p.end && p.keywordAt(p.pos) == keyword {
		p.pos++
		var y node
		if y, err = next(); err == nil {
			x = binaryOp{map[string]string{codeXor: "Xor", codeOr: "Or", codeAnd: "And"}[keyword], x, y}
		}
	}
	return x, err
}

func (p *parser) not() (node, error) {
	if p.pos < p.end && p.keywordAt(p.pos) == codeNot {
		p.pos++
		x, err := p.not()
		return unaryOp{"Not", x}, err
	}
	return p.binaryLevel(p.concat, "=", "<>", "<", ">", "<=", ">=")
}

func (p *parser) concat() (node, error) { return p.binaryLevel(p.add, "&") }
func (p *parser) add() (node, error)    { return p.binaryLevel(p.intDiv, "+", "-") }
func (p *parser) intDiv() (node, error) { return p.binaryLevel(p.mul, "\\") }
func (p *parser) mul() (node, error)    { return p.binaryLevel(p.negate, "*", "/") }

func (p *parser) binaryLevel(next func() (node, error), ops ...string) (node, error) {
	x, err := next()
	for err == nil {
		t := p.peek()
		if t.kind != tokOp || !slices.Contains(ops, t.text) {
			break
		}
		p.pos++
		var y node
		if y, err = next(); err == nil {
			x = binaryOp{t.text, x, y}
		}
	}
	return x, err
}

func (p *parser) negate() (node, error) {
	if t := p.peek(); t.is("-") || t.is("+") {
		p.pos++
		x, err := p.negate()
		if t.text == "+" {
			return x, err
		}
		return unaryOp{"-", x}, err
	}
	return p.power()
}

func (p *parser) power() (node, error) {
	x, err := p.percent()
	for err == nil && p.peek().is("^") {
		p.pos++
		var y node
		if y, err = p.percent(); err == nil {
			x = binaryOp{"^", x, y}
		}
	}
	return x, err
}

// percent lets players write 50% for 0.5.
func (p *parser) percent() (node, error) {
	x, err := p.primary()
	if err == nil && p.peek().is("%") {
		p.pos++
		x = binaryOp{"/", x, lit{number(100)}}
	}
	return x, err
}

func (p *parser) primary() (node, error) {
	t := p.peek()
	switch t.kind {
	case tokNumber:
		p.pos++
		f, _ := strconv.ParseFloat(t.text, 64)
		return lit{number(f)}, nil
	case tokString:
		p.pos++
		return lit{text(t.text)}, nil
	case tokConstant:
		p.pos++
		v, ok := p.cat.constant(t.text, p.german)
		if !ok && p.badConstant == "" {
			p.badConstant = t.text
		}
		return lit{v}, nil
	case tokOp:
		if t.is("(") {
			// Enclose_Parameters_In_Quotation_Marks quoted what is inside
			// parentheses like an argument, so (10*2) is the text "10*2".
			if closing := p.closingParen(p.pos); closing > p.pos+1 {
				if x, ok := p.bareText(p.pos+1, closing); ok {
					p.pos = closing + 1
					return x, nil
				}
			}
			p.pos++
			x, err := p.expr()
			if err != nil {
				return nil, err
			}
			if !p.peek().is(")") {
				return nil, errSyntax
			}
			p.pos++
			return x, nil
		}
	case tokWord:
		if p.keywordAt(p.pos) != "" {
			return nil, errSyntax
		}
		if v, ok := wordLiteral(t.text); ok {
			p.pos++
			return lit{v}, nil
		}
		i := p.pos
		for i < p.end && p.toks[i].kind == tokWord && p.keywordAt(i) == "" {
			i++
		}
		if i < p.end && p.toks[i].is("(") {
			return p.call(p.pos, i)
		}
	}
	return nil, errSyntax
}

// call parses an order call whose name is toks[from:paren].
func (p *parser) call(from, paren int) (node, error) {
	words := make([]string, paren-from)
	for i := range words {
		words[i] = p.toks[from+i].text
	}
	var o *Order
	if len(words) == 1 {
		o = p.cat.lookup(words[0], p.german)
	} else if found, n := p.cat.lookupWords(words, p.german); n == len(words) {
		o = found
	}
	if o == nil {
		last := words[len(words)-1]
		if strings.ContainsFunc(last, unicode.IsDigit) {
			return nil, errSyntax // not an order name; the legacy compiler let Eval reject it
		}
		return nil, &unknownOrderError{last}
	}
	if !o.callable() && !(p.header && o.Code == codeBegin) {
		return nil, errSyntax
	}
	start, end := p.span(from, paren)
	p.src.edits = append(p.src.edits, edit{start: start, end: end, order: o})

	c := &call{order: o}
	p.pos = paren + 1
	if p.peek().is(")") {
		p.pos++
		return c, nil
	}
	for {
		segEnd, err := p.argumentEnd()
		if err != nil {
			return nil, err
		}
		arg, err := p.argument(p.pos, segEnd)
		if err != nil {
			return nil, err
		}
		s, e := p.span(p.pos, segEnd)
		c.args = append(c.args, arg)
		c.spans = append(c.spans, [2]int{s, e})
		p.pos = segEnd + 1
		if p.toks[segEnd].is(")") {
			return c, nil
		}
	}
}

func (o *Order) callable() bool {
	if o.Routine == "" {
		return false
	}
	switch o.Kind {
	case Expression, CharacterAction, OrganizationalAction:
		return true
	}
	return o.Code == codeList || o.Code == codeDate || o.Code == codeUrge
}

// argumentEnd finds the "," or ")" that ends the argument starting at p.pos.
func (p *parser) argumentEnd() (int, error) {
	depth := 0
	for i := p.pos; i < p.end; i++ {
		switch t := p.toks[i]; {
		case t.is("("):
			depth++
		case t.is(")") && depth > 0:
			depth--
		case (t.is(")") || t.is(",")) && depth == 0:
			return i, nil
		}
	}
	return 0, errSyntax
}

var tenDigits = regexp.MustCompile(`[0-9]{10}`)

// argument parses toks[from:to] as an order argument.
func (p *parser) argument(from, to int) (node, error) {
	if from == to {
		return lit{null}, nil
	}
	if x, ok := p.bareText(from, to); ok {
		return x, nil
	}
	return p.parse(from, to)
}

// bareText reads toks[from:to] as Enclose_Parameters_In_Quotation_Marks did.
// Players often leave text unquoted, as in move(c#93011, 8), so the legacy
// compiler quoted anything without quotation marks, constants or parentheses
// that was not a number: calculations of numbers alone, such as 10*2, became
// text too. ok is false for what is parsed as written.
func (p *parser) bareText(from, to int) (x node, ok bool) {
	for _, t := range p.toks[from:to] {
		if t.kind == tokString || t.kind == tokConstant || t.is("(") || t.is(")") || t.is(",") {
			return nil, false
		}
	}
	start, end := p.span(from, to)
	raw := p.src.text[start:end]
	if to-from == 1 && p.toks[from].kind == tokWord {
		if v, ok := wordLiteral(raw); ok {
			return lit{v}, true
		}
	}
	if isNumber(p.toks[from:to]) && !tenDigits.MatchString(raw) {
		return nil, false
	}
	p.src.edits = append(p.src.edits, edit{start: start, end: end, text: `"` + raw + `"`})
	return lit{text(raw)}, true
}

// closingParen returns the index of the ")" that closes the "(" at open, or -1.
func (p *parser) closingParen(open int) int {
	depth := 0
	for i := open + 1; i < p.end; i++ {
		switch t := p.toks[i]; {
		case t.is("("):
			depth++
		case t.is(")") && depth == 0:
			return i
		case t.is(")"):
			depth--
		}
	}
	return -1
}

// isNumber reports whether toks are a signed number, optionally a percentage.
func isNumber(toks []token) bool {
	if len(toks) > 0 && (toks[0].is("-") || toks[0].is("+")) {
		toks = toks[1:]
	}
	if len(toks) > 0 && toks[len(toks)-1].is("%") {
		toks = toks[:len(toks)-1]
	}
	return len(toks) == 1 && toks[0].kind == tokNumber
}

// wordLiteral recognizes the words True, False and Null.
func wordLiteral(s string) (value, bool) {
	switch fold(s) {
	case "true":
		return trueVal, true
	case "false":
		return falseVal, true
	case "null":
		return null, true
	}
	return value{}, false
}

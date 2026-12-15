package orders

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// Move is a player's move file: the begin_Mys header and the order lines up to
// end_Mys.
type Move struct {
	Header Header
	Lines  []Line
	End    int // number of the end_Mys line

	begin source // the header line, for the report
}

// Line is one order line. Numbers count non-blank lines from begin_Mys, which
// is line 0; a line continued over several file lines takes the number of the
// last one.
type Line struct {
	Number int
	Text   string
}

// Header is the begin_Mys(game, position, name, account, password[, compile
// date]) line that identifies the sender. Checking it against the accounts is
// the caller's job.
type Header struct {
	Game     int
	Position int
	Name     string
	Account  int
	Password string

	// The player may hold the move back: until a game date, given as text, or
	// for a number of days.
	CompileOn    string
	CompileAfter int
}

var (
	ErrNoBegin = errors.New("orders: move has no begin line")
	ErrHeader  = errors.New("orders: malformed begin line")
)

// maxLines bounds the order lines read from one move.
const maxLines = 10000

// ReadMove splits a move file into its header and order lines. Text before the
// begin line and after the end line is ignored, as is everything after a ";"
// on a line. A line that does not end with ")" continues on the next one; a
// trailing "_" joins the two without a space.
func (c *Catalog) ReadMove(text string) (*Move, error) {
	begin, end := c.byCode[codeBegin], c.byCode[codeEnd]
	var (
		m         Move
		count     = -1
		compiling bool
		pending   string
	)
	for raw := range strings.Lines(text) {
		line := cleanLine(raw)
		if line == "" {
			continue
		}
		if !compiling {
			i := indexFold(line, begin.Name, begin.NameDE)
			if i < 0 {
				continue
			}
			j := strings.IndexByte(line[i:], ')')
			if j < 0 {
				return nil, fmt.Errorf("%w: %q", ErrHeader, line)
			}
			h, src, err := c.readHeader(line[i : i+j+1])
			if err != nil {
				return nil, err
			}
			m.Header, m.begin = h, src
			count, compiling = 0, true
			continue
		}
		count++
		if count > maxLines {
			break
		}
		if indexFold(line, end.Name, end.NameDE) >= 0 {
			if pending != "" {
				m.Lines = append(m.Lines, Line{count, strings.TrimSpace(pending)})
				count++
			}
			break
		}
		line = pending + line
		if !strings.HasSuffix(line, ")") {
			if s, ok := strings.CutSuffix(line, "_"); ok {
				pending = s
			} else {
				pending = line + " "
			}
			continue
		}
		pending = ""
		m.Lines = append(m.Lines, Line{count, line})
	}
	if !compiling {
		return nil, ErrNoBegin
	}
	m.End = count
	return &m, nil
}

// cleanLine drops a ";" comment and control characters.
func cleanLine(s string) string {
	s, _, _ = strings.Cut(s, ";")
	s = strings.Map(func(r rune) rune {
		if r < ' ' {
			return ' '
		}
		return r
	}, s)
	return strings.TrimSpace(s)
}

// indexFold returns the offset of the first of names found in s, ignoring case.
func indexFold(s string, names ...string) int {
	for _, name := range names {
		for i := 0; name != "" && i+len(name) <= len(s); i++ {
			if strings.EqualFold(s[i:i+len(name)], name) {
				return i
			}
		}
	}
	return -1
}

func (c *Catalog) readHeader(text string) (Header, source, error) {
	var h Header
	fail := func() (Header, source, error) { return h, source{}, fmt.Errorf("%w: %q", ErrHeader, text) }
	p, err := newParser(c, false, text)
	if err != nil {
		return fail()
	}
	p.header = true
	n, err := p.parse(0, len(p.toks))
	cl, ok := n.(*call)
	if err != nil || !ok || cl.order.Code != codeBegin || len(cl.args) < 5 || len(cl.args) > 6 {
		return fail()
	}
	args := make([]value, len(cl.args))
	for i, a := range cl.args {
		if args[i], err = constantValue(a); err != nil {
			return fail()
		}
	}
	ints := []*int{&h.Game, &h.Position, nil, &h.Account}
	for i, dst := range ints {
		if dst == nil {
			continue
		}
		if *dst, err = args[i].toLong(); err != nil {
			return fail()
		}
	}
	h.Name, h.Password = args[2].concatText(), args[4].concatText()
	if len(args) == 6 {
		switch d := args[5]; {
		case d.kind == kindString:
			h.CompileOn = d.str
		case d.numeric():
			h.CompileAfter, _ = d.toLong()
		}
	}

	// Never show the password in a report.
	pw := cl.spans[4]
	src := p.src
	src.edits = slices.DeleteFunc(src.edits, func(e edit) bool { return e.start < pw[1] && e.end > pw[0] })
	src.edits = append(src.edits, edit{start: pw[0], end: pw[1], text: `"***"`})
	return h, src, nil
}

// constantValue evaluates an expression that calls no orders.
func constantValue(n node) (value, error) {
	switch n := n.(type) {
	case lit:
		return n.v, nil
	case unaryOp:
		x, err := constantValue(n.x)
		if err != nil {
			return x, err
		}
		if n.op == "Not" {
			return not(x)
		}
		return negate(x)
	case binaryOp:
		x, err := constantValue(n.x)
		if err != nil {
			return x, err
		}
		y, err := constantValue(n.y)
		if err != nil {
			return y, err
		}
		return binary(n.op, x, y)
	}
	return value{}, errType
}

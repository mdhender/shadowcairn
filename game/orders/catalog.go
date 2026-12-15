package orders

import (
	"fmt"
	"strings"
)

// Kind classifies orders; the values are the legacy tfix_order_type ids.
type Kind int

const (
	CompilerControl      Kind = 1 // framing, keywords and compile-time settings
	PlayControl          Kind = 2
	Expression           Kind = 3 // queries used in conditions, e.g. has_item
	CharacterAction      Kind = 4
	OrganizationalAction Kind = 5
)

// Order defines one order of the player order language.
type Order struct {
	Code     string // e.g. "MOV"; stored in compiled orders
	CodeDE   string
	Name     string // e.g. "move"
	NameDE   string
	Kind     Kind
	Routine  string  // the legacy VBA routine; empty if the order was never implemented
	LineCost float64 // orders billed per use

	// Compile-time parameters that precede an action's runtime parameters.
	HasDate     bool
	HasRetries  bool
	HasRepeats  bool
	HasExecutor bool // the first runtime parameter names who carries the order out
}

// name returns the order's name in the given language.
func (o *Order) name(german bool) string {
	if german {
		return o.NameDE
	}
	return o.Name
}

func (o *Order) isAction() bool {
	return o.Kind == CharacterAction || o.Kind == OrganizationalAction
}

// Synonym is an alternative name players may use for an order.
type Synonym struct {
	Name string
	Code string
}

// Constant is a named value players write as $NAME, such as $YES.
type Constant struct {
	Name   string
	NameDE string
	Value  string // a literal: a number, True or False
}

// ObjectType is a kind of game object; players prefix object names and ids with
// its letters, as in "c#93011" for a character.
type ObjectType struct {
	ID        int
	Letters   string
	LettersDE string
}

// Definitions are the language's tables: orders, synonyms, constants and object types.
type Definitions struct {
	Orders      []Order
	Synonyms    []Synonym
	Constants   []Constant
	ObjectTypes []ObjectType
}

// Catalog answers name lookups for the compiler. Names are matched without
// regard to case, as the legacy Access database did.
type Catalog struct {
	byCode       map[string]*Order
	names        [2]map[string]*Order // [english, german]: codes and names
	synonyms     map[string]*Order
	constants    [2]map[string]value
	objectLetter map[string]bool
	keywords     map[string]string // spelling -> keyword code (IF, THEN, AND, OR, NOT, XOR)
}

// The order codes of the language's keywords and framing orders.
const (
	codeBegin = "BMYS"
	codeEnd   = "EMYS"
	codeIf    = "IF"
	codeThen  = "THEN"
	codeAnd   = "AND"
	codeOr    = "OR"
	codeNot   = "NOT"
	codeXor   = "XOR"
	codeList  = "LIST"
	codeDate  = "SD"
	codeUrge  = "SU"
	codeOrSu  = "ORSU"
)

// NewCatalog indexes the definitions.
func NewCatalog(d Definitions) (*Catalog, error) {
	c := &Catalog{
		byCode:       map[string]*Order{},
		names:        [2]map[string]*Order{{}, {}},
		synonyms:     map[string]*Order{},
		constants:    [2]map[string]value{{}, {}},
		objectLetter: map[string]bool{},
		keywords:     map[string]string{},
	}
	for i := range d.Orders {
		o := &d.Orders[i]
		c.byCode[o.Code] = o
		switch o.Code {
		case codeIf, codeThen, codeAnd, codeOr, codeNot, codeXor:
			for _, s := range []string{o.Code, o.CodeDE, o.Name, o.NameDE} {
				c.keywords[fold(s)] = o.Code
			}
			continue
		}
		for lang, spellings := range [2][2]string{{o.Code, o.Name}, {o.CodeDE, o.NameDE}} {
			for _, s := range spellings {
				if s == "" {
					continue
				}
				if _, dup := c.names[lang][fold(s)]; !dup {
					c.names[lang][fold(s)] = o
				}
			}
		}
	}
	for _, code := range []string{codeBegin, codeEnd, codeIf, codeThen} {
		if c.byCode[code] == nil {
			return nil, fmt.Errorf("orders: catalog lacks the %s order", code)
		}
	}
	for _, s := range d.Synonyms {
		o := c.byCode[s.Code]
		if o == nil {
			return nil, fmt.Errorf("orders: synonym %q names unknown order %q", s.Name, s.Code)
		}
		c.synonyms[fold(s.Name)] = o
	}
	for _, k := range d.Constants {
		v, ok := literal(k.Value)
		if !ok {
			return nil, fmt.Errorf("orders: constant %s has value %q, not a literal", k.Name, k.Value)
		}
		c.constants[0][fold(k.Name)] = v
		c.constants[1][fold(k.NameDE)] = v
	}
	for _, t := range d.ObjectTypes {
		for _, s := range []string{t.Letters, t.LettersDE} {
			if s != "" {
				c.objectLetter[fold(s)] = true
			}
		}
	}
	return c, nil
}

// Order returns the order with the given code.
func (c *Catalog) Order(code string) *Order {
	return c.byCode[code]
}

// lookup finds an order by code or name, preferring the player's language, then
// by synonym.
func (c *Catalog) lookup(name string, german bool) *Order {
	first, second := 0, 1
	if german {
		first, second = 1, 0
	}
	k := fold(name)
	if o := c.names[first][k]; o != nil {
		return o
	}
	if o := c.names[second][k]; o != nil {
		return o
	}
	return c.synonyms[k]
}

// lookupWords finds an order whose name a player wrote with spaces instead of
// underscores, such as "join group". It returns the order and how many of the
// trailing words its name covers.
func (c *Catalog) lookupWords(words []string, german bool) (*Order, int) {
	for n := len(words); n > 1; n-- {
		name := strings.Join(words[len(words)-n:], "_")
		if o := c.lookup(name, german); o != nil && (fold(name) == fold(o.Name) || fold(name) == fold(o.NameDE)) {
			return o, n
		}
	}
	return nil, 0
}

func (c *Catalog) constant(name string, german bool) (value, bool) {
	first, second := 0, 1
	if german {
		first, second = 1, 0
	}
	if v, ok := c.constants[first][fold(name)]; ok {
		return v, true
	}
	v, ok := c.constants[second][fold(name)]
	return v, ok
}

func (c *Catalog) keyword(word string) string {
	return c.keywords[fold(word)]
}

func fold(s string) string {
	return strings.ToLower(s)
}
